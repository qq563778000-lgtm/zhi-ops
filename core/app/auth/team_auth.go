package auth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/core/buserr"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/init/session/psession"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/rbac"
	"golang.org/x/crypto/bcrypt"
)

const TeamUserIDPrefix = "user:"

func ParseTeamUserID(sessionUserID string) (uint, bool) {
	if !strings.HasPrefix(sessionUserID, TeamUserIDPrefix) {
		return 0, false
	}
	raw := strings.TrimPrefix(sessionUserID, TeamUserIDPrefix)
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func FormatTeamUserID(id uint) string {
	return TeamUserIDPrefix + strconv.FormatUint(uint64(id), 10)
}

func ParseUintSliceJSON(raw string) []uint {
	var out []uint
	if strings.TrimSpace(raw) == "" {
		return []uint{}
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []uint{}
	}
	return out
}

func ParseStringSliceJSON(raw string) []string {
	var out []string
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func HashUserPassword(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func VerifyUserPasswordHash(plain, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

func LoginWithTeamSupport(c *gin.Context, info dto.Login, entrance string) (*dto.UserLoginInfo, string, error) {
	settingRepo := repo.NewISettingRepo()
	nameSetting, err := settingRepo.Get(repo.WithByKey("UserName"))
	if err != nil {
		return nil, "", buserr.New("ErrRecordNotFound")
	}
	// 优先走存量超级管理员登录（完全兼容既有 MFA / 安全入口 / 密码加密体系）
	if info.Name == nameSetting.Value {
		return Login(c, info, entrance)
	}

	if err := CheckEntrance(entrance); err != nil {
		return nil, "ErrEntrance", err
	}
	user, err := repo.NewIUserRepo().GetByUsername(strings.TrimSpace(info.Name))
	if err != nil || user.ID == 0 {
		return nil, "ErrAuth", buserr.New("ErrAuth")
	}
	if user.Status != "enabled" {
		return nil, "ErrAuth", errors.New("account is disabled")
	}

	priKey, _ := settingRepo.Get(repo.WithByKey("PASSWORD_PRIVATE_KEY"))
	loginPassword, err := DecryptLoginPassword(priKey.Value, info.Password)
	if err != nil {
		return nil, "ErrAuth", buserr.New("ErrAuth")
	}
	if !VerifyUserPasswordHash(loginPassword, user.PasswordHash) {
		return nil, "ErrAuth", buserr.New("ErrAuth")
	}

	now := time.Now()
	_ = repo.NewIUserRepo().Update(user.ID, map[string]interface{}{"last_login_at": &now})

	sessionUser := psession.SessionUser{
		ID:   FormatTeamUserID(user.ID),
		Name: user.Username,
		Role: rbac.SessionRoleFor(user.Role),
	}
	res, err := GenerateSession(c, sessionUser)
	if err != nil {
		return nil, "", err
	}
	if entrance != "" {
		SetSecurityEntranceCookie(c, entrance)
	}
	return res, "", nil
}

func ResolvePrincipalFromSession(user psession.SessionUser) (rbac.Principal, bool) {
	if user.ID == "" {
		return rbac.Principal{}, false
	}
	if user.ID == psession.SuperAdminSessionUserID {
		return rbac.BuildPrincipal(user.ID, user.Name, rbac.RoleSuperAdmin, true, true, nil, nil), true
	}
	uid, ok := ParseTeamUserID(user.ID)
	if !ok {
		if strings.EqualFold(user.Role, "ADMIN") {
			return rbac.BuildPrincipal(user.ID, user.Name, rbac.RoleSuperAdmin, true, true, nil, nil), true
		}
		return rbac.Principal{}, false
	}
	u, err := repo.NewIUserRepo().GetByID(uid)
	if err != nil || u.ID == 0 || u.Status != "enabled" {
		return rbac.Principal{}, false
	}
	return rbac.BuildPrincipal(
		user.ID,
		u.Username,
		u.Role,
		u.AllowAllNodes,
		u.AllowLocalNode,
		ParseUintSliceJSON(u.NodeGroupIDs),
		ParseStringSliceJSON(u.ExtraModules),
	), true
}

func ResolvePrincipalFromContext(c *gin.Context) (rbac.Principal, bool) {
	if c == nil {
		return rbac.Principal{}, false
	}
	if raw, ok := c.Get(psession.GinContextSessionUserKey); ok {
		if su, ok := raw.(psession.SessionUser); ok && su.ID != "" {
			return ResolvePrincipalFromSession(su)
		}
	}
	if global.SESSION != nil {
		if su, err := global.SESSION.Get(c); err == nil && su.ID != "" {
			return ResolvePrincipalFromSession(su)
		}
	}
	return rbac.Principal{}, false
}

func GetCurrentUserInfoForContext(c *gin.Context) (*dto.CurrentUserInfo, error) {
	if c != nil && global.SESSION != nil {
		if su, err := global.SESSION.Get(c); err == nil && su.ID != "" && su.ID != psession.SuperAdminSessionUserID {
			if uid, ok := ParseTeamUserID(su.ID); ok {
				return buildTeamCurrentUserInfo(uid)
			}
		}
	}
	info, err := GetCurrentUserInfo()
	if err != nil {
		return nil, err
	}
	info.Permissions = rbac.EffectivePermissions(rbac.RoleSuperAdmin, nil)
	return info, nil
}

func buildTeamCurrentUserInfo(uid uint) (*dto.CurrentUserInfo, error) {
	u, err := repo.NewIUserRepo().GetByID(uid)
	if err != nil || u.ID == 0 {
		return nil, buserr.New("ErrRecordNotFound")
	}
	extra := ParseStringSliceJSON(u.ExtraModules)
	perms := rbac.EffectivePermissions(u.Role, extra)
	roleMeta, _ := rbac.GetRoleMeta(u.Role)
	principal := rbac.BuildPrincipal(
		FormatTeamUserID(u.ID),
		u.Username,
		u.Role,
		u.AllowAllNodes,
		u.AllowLocalNode,
		ParseUintSliceJSON(u.NodeGroupIDs),
		extra,
	)

	nodeRoles := make([]dto.CurrentUserNodeRole, 0)
	if roleMeta.NodeAdmin {
		if principal.CanAccessNode("local", 0) {
			nodeRoles = append(nodeRoles, dto.CurrentUserNodeRole{
				NodeID:   0,
				NodeName: "local",
				RoleID:   1,
				RoleName: "Node Admin",
			})
		}
		if nodes, nErr := repo.NewINodeRepo().GetList(); nErr == nil {
			for _, n := range nodes {
				if principal.CanAccessNode(n.Name, n.GroupID) {
					nodeRoles = append(nodeRoles, dto.CurrentUserNodeRole{
						NodeID:   n.ID,
						NodeName: n.Name,
						RoleID:   1,
						RoleName: "Node Admin",
					})
				}
			}
		}
	}

	complexity, _ := repo.NewISettingRepo().GetValueByKey("ComplexityVerification")
	return &dto.CurrentUserInfo{
		Name:              u.Username,
		MFAStatus:         "Disable",
		ComplexitySetting: complexity,
		AuthSource:        u.AuthSource,
		AuthSourceStatus:  "active",
		Role:              rbac.SessionRoleFor(u.Role),
		Permissions:       perms,
		NodeRoles:         nodeRoles,
	}, nil
}

func UpdateCurrentUserInfoForContext(c *gin.Context, req dto.CurrentUserUpdate) error {
	if c != nil && global.SESSION != nil {
		if su, err := global.SESSION.Get(c); err == nil && su.ID != "" && su.ID != psession.SuperAdminSessionUserID {
			if uid, ok := ParseTeamUserID(su.ID); ok {
				return updateTeamCurrentUserPassword(c, uid, req)
			}
		}
	}
	return UpdateCurrentUserInfo(c, req)
}

func updateTeamCurrentUserPassword(c *gin.Context, uid uint, req dto.CurrentUserUpdate) error {
	u, err := repo.NewIUserRepo().GetByID(uid)
	if err != nil || u.ID == 0 {
		return buserr.New("ErrRecordNotFound")
	}
	if len(req.Password) == 0 {
		return nil
	}
	if len(req.OldPassword) == 0 {
		return buserr.New("ErrInitialPassword")
	}
	oldPassword, err := base64.StdEncoding.DecodeString(req.OldPassword)
	if err != nil {
		return err
	}
	newPassword, err := base64.StdEncoding.DecodeString(req.Password)
	if err != nil {
		return err
	}
	if !VerifyUserPasswordHash(string(oldPassword), u.PasswordHash) {
		return buserr.New("ErrInitialPassword")
	}
	hashed, err := HashUserPassword(string(newPassword))
	if err != nil {
		return err
	}
	if err := repo.NewIUserRepo().Update(u.ID, map[string]interface{}{"password_hash": hashed}); err != nil {
		return err
	}
	deleteCurrentSession(c)
	return nil
}

// TeamRBACMiddleware enforces built-in 4-role module permissions, read-only auditor locks,
// and node-group authorization for authenticated team sessions.
func TeamRBACMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqPath := c.Request.URL.Path
		if !strings.HasPrefix(reqPath, "/api/v2/") {
			c.Next()
			return
		}
		if c.GetBool("API_AUTH") {
			c.Next()
			return
		}
		if global.SESSION == nil {
			c.Next()
			return
		}
		sessionUser, err := global.SESSION.Get(c)
		if err != nil || sessionUser.ID == "" {
			c.Next()
			return
		}
		c.Set(psession.GinContextSessionUserKey, sessionUser)

		principal, ok := ResolvePrincipalFromSession(sessionUser)
		if !ok {
			c.JSON(http.StatusForbidden, dto.Response{
				Code:    http.StatusForbidden,
				Message: "account disabled or unauthorized",
			})
			c.Abort()
			return
		}
		if principal.IsSuperAdmin() {
			c.Next()
			return
		}

		targetNode := "local"
		var targetNodeGroupID uint
		if rawNode := c.GetHeader("CurrentNode"); rawNode != "" {
			if decoded, decErr := url.QueryUnescape(rawNode); decErr == nil && strings.TrimSpace(decoded) != "" {
				targetNode = strings.TrimSpace(decoded)
			}
		}
		if targetNode != "local" && global.DB != nil {
			var node model.Node
			if err := global.DB.Where("name = ?", targetNode).First(&node).Error; err == nil {
				targetNodeGroupID = node.GroupID
			}
		}

		if allowed, reason := rbac.AuthorizeRequest(principal, c.Request.Method, reqPath, targetNode, targetNodeGroupID); !allowed {
			c.JSON(http.StatusForbidden, dto.Response{
				Code:    http.StatusForbidden,
				Message: reason,
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
