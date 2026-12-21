package v2

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/api/v2/helper"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/auth"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/rbac"
)

func currentTeamUserID(c *gin.Context) uint {
	if c == nil || global.SESSION == nil {
		return 0
	}
	su, err := global.SESSION.Get(c)
	if err != nil || su.ID == "" {
		return 0
	}
	uid, ok := auth.ParseTeamUserID(su.ID)
	if !ok {
		return 0
	}
	return uid
}

func (b *BaseApi) SearchUsers(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.UserSearchReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, items, err := userService.Search(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{Items: items, Total: total})
}

func (b *BaseApi) CreateUser(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.UserCreateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := userService.Create(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) UpdateUser(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.UserUpdateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if selfID := currentTeamUserID(c); selfID != 0 && req.ID == selfID {
		if req.Status != "enabled" || req.Role != rbac.RoleSuperAdmin {
			helper.BadRequest(c, errors.New("cannot disable or downgrade the currently logged-in super administrator"))
			return
		}
	}
	if err := userService.Update(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) DeleteUsers(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.NodeIDsReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if selfID := currentTeamUserID(c); selfID != 0 {
		for _, id := range req.IDs {
			if id == selfID {
				helper.BadRequest(c, errors.New("cannot delete the currently logged-in user"))
				return
			}
		}
	}
	if err := userService.Delete(req.IDs); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) ResetUserPassword(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.UserResetPasswordReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := userService.ResetPassword(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) UpdateUserStatus(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.UserStatusReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if selfID := currentTeamUserID(c); selfID != 0 && req.ID == selfID && req.Status != "enabled" {
		helper.BadRequest(c, errors.New("cannot disable the currently logged-in user"))
		return
	}
	if err := userService.UpdateStatus(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) GetUserRolesMeta(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	helper.SuccessWithData(c, userService.GetRolesMeta())
}

func (b *BaseApi) ListSSOProviders(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	res, err := userService.ListSSOProviders()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) SaveSSOProvider(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.SSOProviderSaveReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := userService.SaveSSOProvider(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}
