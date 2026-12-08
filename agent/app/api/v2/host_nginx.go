package v2

import (
	"github.com/gin-gonic/gin"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/api/v2/helper"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/request"
)

func (b *BaseApi) GetHostNginxOverview(c *gin.Context) {
	res, err := hostNginxService.GetOverview()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) SaveHostNginxProfile(c *gin.Context) {
	var req request.HostNginxProfileReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := hostNginxService.SaveProfile(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) InstallHostNginx(c *gin.Context) {
	var req request.HostNginxInstallReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := hostNginxService.Install(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) OperateHostNginx(c *gin.Context) {
	var req request.HostNginxOperateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := hostNginxService.Operate(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) GetHostNginxMainConfig(c *gin.Context) {
	content, err := hostNginxService.GetMainConfig()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, content)
}

func (b *BaseApi) SaveHostNginxMainConfig(c *gin.Context) {
	var req request.HostNginxConfUpdateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := hostNginxService.SaveMainConfig(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) GetHostNginxPerfConfig(c *gin.Context) {
	res, err := hostNginxService.GetPerfConfig()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) SaveHostNginxPerfConfig(c *gin.Context) {
	var req request.HostNginxPerfUpdateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := hostNginxService.SavePerfConfig(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) ListHostNginxSites(c *gin.Context) {
	items, err := hostNginxService.ListSites()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, items)
}

func (b *BaseApi) PreviewHostNginxSite(c *gin.Context) {
	var req request.HostNginxSiteSaveReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	content, err := hostNginxService.PreviewSite(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, content)
}

func (b *BaseApi) EnableHostNginxStubStatus(c *gin.Context) {
	res, err := hostNginxService.EnableStubStatus()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) SaveHostNginxSite(c *gin.Context) {
	var req request.HostNginxSiteSaveReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := hostNginxService.SaveSite(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) ToggleHostNginxSite(c *gin.Context) {
	var req request.HostNginxSiteToggleReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := hostNginxService.ToggleSite(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) DeleteHostNginxSite(c *gin.Context) {
	var req request.HostNginxSiteDeleteReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := hostNginxService.DeleteSite(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) ListHostNginxSnapshots(c *gin.Context) {
	items, err := hostNginxService.ListSnapshots()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, items)
}

func (b *BaseApi) CreateHostNginxSnapshot(c *gin.Context) {
	var req request.HostNginxSnapshotCreateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	item, err := hostNginxService.CreateSnapshot(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, item)
}

func (b *BaseApi) RestoreHostNginxSnapshot(c *gin.Context) {
	var req request.HostNginxSnapshotReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := hostNginxService.RestoreSnapshot(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) DeleteHostNginxSnapshot(c *gin.Context) {
	var req request.HostNginxSnapshotReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := hostNginxService.DeleteSnapshot(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) TailHostNginxLogs(c *gin.Context) {
	var req request.HostNginxLogReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := hostNginxService.TailLogs(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}
