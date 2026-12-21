package v2

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/api/v2/helper"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/buserr"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/init/session/psession"
)

func requireUpgradeAdmin(c *gin.Context) bool {
	user, err := global.SESSION.Get(c)
	if err != nil || user.ID == "" {
		helper.BadAuth(c, "ErrNotLogin", buserr.New("ErrNotLogin"))
		return false
	}
	if user.ID == psession.SuperAdminSessionUserID || strings.EqualFold(user.Role, "ADMIN") {
		return true
	}
	c.JSON(http.StatusForbidden, dto.Response{
		Code:    http.StatusForbidden,
		Message: "only administrator can perform system upgrade",
	})
	return false
}

// @Tags System Setting
// @Summary Load upgrade info
// @Success 200 {object} dto.UpgradeInfo
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/upgrade [get]
func (b *BaseApi) GetUpgradeInfo(c *gin.Context) {
	info, err := upgradeService.SearchUpgrade()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, info)
}

// @Tags System Setting
// @Summary Load upgrade notes
// @Success 200 {array} dto.ReleasesNotes
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/upgrade/releases [get]
func (b *BaseApi) LoadRelease(c *gin.Context) {
	notes, err := upgradeService.LoadRelease()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, notes)
}

// @Tags System Setting
// @Summary Load release notes by version
// @Accept json
// @Param request body dto.Upgrade true "request"
// @Success 200 {string} notes
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/upgrade/notes [post]
func (b *BaseApi) GetNotesByVersion(c *gin.Context) {
	var req dto.Upgrade
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}

	notes, err := upgradeService.LoadNotes(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, notes)
}

// @Tags System Setting
// @Summary Load upgrade status and history
// @Success 200 {object} dto.UpgradeStatusResp
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/upgrade/status [get]
func (b *BaseApi) GetUpgradeStatus(c *gin.Context) {
	status, err := upgradeService.GetUpgradeStatus()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, status)
}

// @Tags System Setting
// @Summary Upgrade
// @Accept json
// @Param request body dto.Upgrade true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/upgrade [post]
// @x-panel-log {"bodyKeys":["version"],"paramKeys":[],"BeforeFunctions":[],"formatZH":"更新系统 => [version]","formatEN":"upgrade system => [version]"}
func (b *BaseApi) Upgrade(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.Upgrade
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}

	if err := upgradeService.Upgrade(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags System Setting
// @Summary Rollback system upgrade
// @Accept json
// @Param request body dto.UpgradeRollbackReq true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/upgrade/rollback [post]
// @x-panel-log {"bodyKeys":["id"],"paramKeys":[],"BeforeFunctions":[],"formatZH":"回滚系统升级 => [id]","formatEN":"rollback system upgrade => [id]"}
func (b *BaseApi) RollbackUpgrade(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.UpgradeRollbackReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := upgradeService.Rollback(dto.OperateByID{ID: req.ID}); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}
