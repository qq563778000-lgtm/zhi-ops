package v2

import (
	"github.com/gin-gonic/gin"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/api/v2/helper"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/request"
)

func (b *BaseApi) ListJavaEnvs(c *gin.Context) {
	items, err := javaEnvService.List()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, items)
}

func (b *BaseApi) ValidateJavaEnv(c *gin.Context) {
	var req request.JavaEnvValidateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := javaEnvService.Validate(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) CreateJavaEnv(c *gin.Context) {
	var req request.JavaEnvCreate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := javaEnvService.Create(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) UpdateJavaEnv(c *gin.Context) {
	var req request.JavaEnvUpdate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := javaEnvService.Update(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) DeleteJavaEnv(c *gin.Context) {
	var req request.JavaEnvOperateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaEnvService.Delete(req.ID); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) SetDefaultJavaEnv(c *gin.Context) {
	var req request.JavaEnvOperateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaEnvService.SetDefault(req.ID); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) ScanJavaEnvs(c *gin.Context) {
	items, err := javaEnvService.Scan()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, items)
}

func (b *BaseApi) ImportScannedJavaEnvs(c *gin.Context) {
	var req request.JavaEnvScanImportReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	count, err := javaEnvService.ScanImport(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, count)
}

func (b *BaseApi) InstallJavaEnv(c *gin.Context) {
	var req request.JavaEnvInstallReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaEnvService.Install(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) GetJavaGlobalEnv(c *gin.Context) {
	res, err := javaEnvService.GetGlobalEnv()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) UpdateJavaGlobalEnv(c *gin.Context) {
	var req request.JavaGlobalEnvUpdateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaEnvService.UpdateGlobalEnv(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) SearchJavaApps(c *gin.Context) {
	var req request.JavaAppSearch
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, items, err := javaAppService.Page(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{
		Total: total,
		Items: items,
	})
}

func (b *BaseApi) ListAllJavaApps(c *gin.Context) {
	items, err := javaAppService.ListAll()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, items)
}

func (b *BaseApi) GetJavaApp(c *gin.Context) {
	id, err := helper.GetIntParamByKey(c, "id")
	if err != nil {
		helper.BadRequest(c, err)
		return
	}
	res, err := javaAppService.Get(id)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) CreateJavaApp(c *gin.Context) {
	var req request.JavaAppCreate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := javaAppService.Create(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) UpdateJavaApp(c *gin.Context) {
	var req request.JavaAppUpdate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := javaAppService.Update(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) DeleteJavaApp(c *gin.Context) {
	var req request.JavaAppDeleteReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaAppService.Delete(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) OperateJavaApp(c *gin.Context) {
	var req request.JavaAppOperateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaAppService.Operate(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) SwitchJavaAppMode(c *gin.Context) {
	var req request.JavaAppSwitchModeReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaAppService.SwitchMode(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) UpgradeJavaApp(c *gin.Context) {
	var req request.JavaAppUpgradeReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaAppService.Upgrade(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) ListJavaAppBackups(c *gin.Context) {
	id, err := helper.GetIntParamByKey(c, "id")
	if err != nil {
		helper.BadRequest(c, err)
		return
	}
	res, err := javaAppService.ListBackups(id)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) RollbackJavaApp(c *gin.Context) {
	var req request.JavaAppRollbackReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaAppService.Rollback(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) DeleteJavaAppBackup(c *gin.Context) {
	var req request.JavaAppDeleteBackupReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaAppService.DeleteBackup(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) GetJavaAppLogs(c *gin.Context) {
	var req request.JavaAppLogReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := javaAppService.Logs(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) PreviewJavaAppScripts(c *gin.Context) {
	id, err := helper.GetIntParamByKey(c, "id")
	if err != nil {
		helper.BadRequest(c, err)
		return
	}
	res, err := javaAppService.Preview(id)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) BatchOperateJavaApps(c *gin.Context) {
	var req request.JavaAppBatchOperateReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaAppService.BatchOperate(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) CheckJavaAppHealth(c *gin.Context) {
	id, err := helper.GetIntParamByKey(c, "id")
	if err != nil {
		helper.BadRequest(c, err)
		return
	}
	res, err := javaAppService.HealthCheck(id)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) ScanJavaApps(c *gin.Context) {
	items, err := javaAppService.Scan()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, items)
}

func (b *BaseApi) AdoptJavaApp(c *gin.Context) {
	var req request.JavaAppAdoptReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := javaAppService.Adopt(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) GetJavaAppPipeline(c *gin.Context) {
	id, err := helper.GetIntParamByKey(c, "id")
	if err != nil {
		helper.BadRequest(c, err)
		return
	}
	res, err := javaAppService.GetPipelineConfig(id)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) SaveJavaAppPipeline(c *gin.Context) {
	var req request.JavaAppPipelineSaveReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := javaAppService.SavePipelineConfig(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) RotateJavaAppPipelineToken(c *gin.Context) {
	id, err := helper.GetIntParamByKey(c, "id")
	if err != nil {
		helper.BadRequest(c, err)
		return
	}
	res, err := javaAppService.RotatePipelineToken(id)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) TriggerJavaAppPipeline(c *gin.Context) {
	var req request.JavaAppPipelineTriggerReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := javaAppService.TriggerPipeline(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

