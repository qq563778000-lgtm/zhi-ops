package service

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/qq563778000-lgtm/zhi-ops/core/app/auth"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/core/buserr"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/encrypt"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/rbac"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/sso"
	"gorm.io/gorm"
)

type UserService struct{}

type IUserService interface {
	Search(req dto.UserSearchReq) (int64, []dto.UserInfo, error)
	Create(req dto.UserCreateReq) (*dto.UserInfo, error)
	Update(req dto.UserUpdateReq) error
	Delete(ids []uint) error
	ResetPassword(req dto.UserResetPasswordReq) error
	UpdateStatus(req dto.UserStatusReq) error
	GetRolesMeta() dto.UserRolesMetaRes
	ListSSOProviders() ([]dto.SSOProviderInfo, error)
	SaveSSOProvider(req dto.SSOProviderSaveReq) error
}

func NewIUserService() IUserService {
	return &UserService{}
}

var userRepo = repo.NewIUserRepo()

func (s *UserService) loadNodeGroupMap() map[uint]string {
	return (&NodeService{}).loadGroupMap()
}

func toUserInfo(u model.User, groupMap map[uint]string) dto.UserInfo {
	groupIDs := auth.ParseUintSliceJSON(u.NodeGroupIDs)
	groupNames := make([]string, 0, len(groupIDs))
	for _, gid := range groupIDs {
		if name, ok := groupMap[gid]; ok {
			groupNames = append(groupNames, name)
		}
	}
	lastLogin := ""
	if u.LastLoginAt != nil && !u.LastLoginAt.IsZero() {
		lastLogin = u.LastLoginAt.Format("2006-01-02 15:04:05")
	}
	return dto.UserInfo{
		ID:             u.ID,
		Username:       u.Username,
		DisplayName:    u.DisplayName,
		Email:          u.Email,
		Role:           u.Role,
		Status:         u.Status,
		AllowAllNodes:  u.AllowAllNodes,
		AllowLocalNode: u.AllowLocalNode,
		NodeGroupIDs:   groupIDs,
		NodeGroupNames: groupNames,
		ExtraModules:   auth.ParseStringSliceJSON(u.ExtraModules),
		AuthSource:     u.AuthSource,
		LastLoginAt:    lastLogin,
		Description:    u.Description,
		CreatedAt:      u.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *UserService) Search(req dto.UserSearchReq) (int64, []dto.UserInfo, error) {
	var opts []global.DBOption
	if kw := strings.TrimSpace(req.Info); kw != "" {
		like := "%" + kw + "%"
		opts = append(opts, func(g *gorm.DB) *gorm.DB {
			return g.Where("username LIKE ? OR display_name LIKE ? OR email LIKE ? OR description LIKE ?", like, like, like, like)
		})
	}
	if role := strings.TrimSpace(req.Role); role != "" {
		opts = append(opts, func(g *gorm.DB) *gorm.DB {
			return g.Where("role = ?", role)
		})
	}
	if status := strings.TrimSpace(req.Status); status != "" {
		opts = append(opts, func(g *gorm.DB) *gorm.DB {
			return g.Where("status = ?", status)
		})
	}
	total, rows, err := userRepo.Page(req.Page, req.PageSize, opts...)
	if err != nil {
		return 0, nil, err
	}
	groupMap := s.loadNodeGroupMap()
	items := make([]dto.UserInfo, 0, len(rows))
	for _, u := range rows {
		items = append(items, toUserInfo(u, groupMap))
	}
	return total, items, nil
}

func (s *UserService) Create(req dto.UserCreateReq) (*dto.UserInfo, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" {
		return nil, buserr.New("ErrInvalidParams")
	}
	if masterName, err := settingRepo.GetValueByKey("UserName"); err == nil && strings.EqualFold(username, strings.TrimSpace(masterName)) {
		return nil, errors.New("username conflicts with primary super administrator")
	}
	if existing, _ := userRepo.GetByUsername(username); existing.ID != 0 {
		return nil, buserr.New("ErrRecordExist")
	}
	if !rbac.IsValidRole(req.Role) {
		return nil, buserr.New("ErrInvalidParams")
	}
	hashed, err := auth.HashUserPassword(req.Password)
	if err != nil {
		return nil, err
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "enabled"
	}
	groupJSON, _ := json.Marshal(nonNilUintSlice(req.NodeGroupIDs))
	moduleJSON, _ := json.Marshal(nonNilStringSlice(req.ExtraModules))
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = username
	}

	user := &model.User{
		Username:       username,
		DisplayName:    displayName,
		Email:          strings.TrimSpace(req.Email),
		PasswordHash:   hashed,
		Role:           strings.ToLower(strings.TrimSpace(req.Role)),
		Status:         status,
		AllowAllNodes:  req.AllowAllNodes || req.Role == rbac.RoleSuperAdmin,
		AllowLocalNode: req.AllowLocalNode || req.AllowAllNodes || req.Role == rbac.RoleSuperAdmin,
		NodeGroupIDs:   string(groupJSON),
		ExtraModules:   string(moduleJSON),
		AuthSource:     "local",
		Description:    strings.TrimSpace(req.Description),
	}
	if err := userRepo.Create(user); err != nil {
		return nil, err
	}
	info := toUserInfo(*user, s.loadNodeGroupMap())
	return &info, nil
}

func (s *UserService) Update(req dto.UserUpdateReq) error {
	existing, err := userRepo.GetByID(req.ID)
	if err != nil || existing.ID == 0 {
		return buserr.New("ErrRecordNotFound")
	}
	if !rbac.IsValidRole(req.Role) {
		return buserr.New("ErrInvalidParams")
	}
	groupJSON, _ := json.Marshal(nonNilUintSlice(req.NodeGroupIDs))
	moduleJSON, _ := json.Marshal(nonNilStringSlice(req.ExtraModules))
	role := strings.ToLower(strings.TrimSpace(req.Role))
	return userRepo.Update(existing.ID, map[string]interface{}{
		"display_name":     strings.TrimSpace(req.DisplayName),
		"email":            strings.TrimSpace(req.Email),
		"role":             role,
		"status":           req.Status,
		"allow_all_nodes":  req.AllowAllNodes || role == rbac.RoleSuperAdmin,
		"allow_local_node": req.AllowLocalNode || req.AllowAllNodes || role == rbac.RoleSuperAdmin,
		"node_group_ids":   string(groupJSON),
		"extra_modules":    string(moduleJSON),
		"description":      strings.TrimSpace(req.Description),
	})
}

func (s *UserService) Delete(ids []uint) error {
	return userRepo.Delete(ids)
}

func (s *UserService) ResetPassword(req dto.UserResetPasswordReq) error {
	existing, err := userRepo.GetByID(req.ID)
	if err != nil || existing.ID == 0 {
		return buserr.New("ErrRecordNotFound")
	}
	hashed, err := auth.HashUserPassword(req.Password)
	if err != nil {
		return err
	}
	return userRepo.Update(existing.ID, map[string]interface{}{"password_hash": hashed})
}

func (s *UserService) UpdateStatus(req dto.UserStatusReq) error {
	existing, err := userRepo.GetByID(req.ID)
	if err != nil || existing.ID == 0 {
		return buserr.New("ErrRecordNotFound")
	}
	return userRepo.Update(existing.ID, map[string]interface{}{"status": req.Status})
}

func (s *UserService) GetRolesMeta() dto.UserRolesMetaRes {
	return dto.UserRolesMetaRes{
		Roles:   rbac.ListBuiltinRoles(),
		Modules: rbac.ListSelectableModules(),
	}
}

func (s *UserService) ListSSOProviders() ([]dto.SSOProviderInfo, error) {
	stored, err := userRepo.ListSSOProviders()
	if err != nil {
		return nil, err
	}
	byType := make(map[string]model.SSOProvider, len(stored))
	for _, p := range stored {
		byType[p.Provider] = p
	}
	defaults := []struct {
		code string
		name string
	}{
		{sso.ProviderOIDC, "OIDC / OAuth 2.0"},
		{sso.ProviderLDAP, "LDAP / Active Directory"},
		{sso.ProviderWeCom, "企业微信 (WeCom)"},
		{sso.ProviderFeiShu, "飞书 (FeiShu / Lark)"},
	}
	res := make([]dto.SSOProviderInfo, 0, len(defaults))
	for _, d := range defaults {
		if item, ok := byType[d.code]; ok {
			res = append(res, dto.SSOProviderInfo{
				Provider:        item.Provider,
				DisplayName:     item.DisplayName,
				Enabled:         item.Enabled,
				IssuerURL:       item.IssuerURL,
				ClientID:        item.ClientID,
				HasClientSecret: strings.TrimSpace(item.ClientSecret) != "",
				RedirectURI:     item.RedirectURI,
				Scopes:          item.Scopes,
				DefaultRole:     item.DefaultRole,
				ExtraJSON:       item.ExtraJSON,
			})
		} else {
			res = append(res, dto.SSOProviderInfo{
				Provider:    d.code,
				DisplayName: d.name,
				Enabled:     false,
				DefaultRole: rbac.RoleDeveloper,
			})
		}
	}
	return res, nil
}

func (s *UserService) SaveSSOProvider(req dto.SSOProviderSaveReq) error {
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if err := sso.ValidateProviderConfig(sso.ProviderConfig{
		Provider:    provider,
		DisplayName: req.DisplayName,
		Enabled:     req.Enabled,
		IssuerURL:   req.IssuerURL,
		ClientID:    req.ClientID,
		RedirectURI: req.RedirectURI,
		Scopes:      req.Scopes,
		DefaultRole: req.DefaultRole,
		ExtraJSON:   req.ExtraJSON,
	}); err != nil {
		return err
	}

	existing, _ := userRepo.GetSSOProvider(provider)
	encSecret := existing.ClientSecret
	if req.ClearClientSecret {
		encSecret = ""
	} else if strings.TrimSpace(req.ClientSecret) != "" {
		var err error
		encSecret, err = encrypt.StringEncrypt(strings.TrimSpace(req.ClientSecret))
		if err != nil {
			return err
		}
	}

	defaultRole := strings.ToLower(strings.TrimSpace(req.DefaultRole))
	if !rbac.IsValidRole(defaultRole) {
		defaultRole = rbac.RoleDeveloper
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = strings.ToUpper(provider)
	}

	item := &model.SSOProvider{
		Provider:     provider,
		DisplayName:  displayName,
		Enabled:      req.Enabled,
		IssuerURL:    strings.TrimSpace(req.IssuerURL),
		ClientID:     strings.TrimSpace(req.ClientID),
		ClientSecret: encSecret,
		RedirectURI:  strings.TrimSpace(req.RedirectURI),
		Scopes:       strings.TrimSpace(req.Scopes),
		DefaultRole:  defaultRole,
		ExtraJSON:    strings.TrimSpace(req.ExtraJSON),
	}
	return userRepo.SaveSSOProvider(item)
}

func nonNilUintSlice(s []uint) []uint {
	if s == nil {
		return []uint{}
	}
	return s
}

func nonNilStringSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
