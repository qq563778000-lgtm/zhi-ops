package router

import (
	v2 "github.com/qq563778000-lgtm/zhi-ops/agent/app/api/v2"
	"github.com/gin-gonic/gin"
)

type SettingRouter struct{}

func (s *SettingRouter) InitRouter(Router *gin.RouterGroup) {
	settingRouter := Router.Group("settings")
	baseApi := v2.ApiGroupApp.BaseApi
	{
		settingRouter.POST("/search", baseApi.GetSettingInfo)
		settingRouter.POST("/terminal/ai/search", baseApi.GetTerminalAISettingInfo)
		settingRouter.POST("/files/ai/search", baseApi.GetFileManageAISettingInfo)
		settingRouter.POST("/file-history/search", baseApi.GetFileHistorySettingInfo)
		settingRouter.GET("/website/dir", baseApi.LoadWebsiteDir)
		settingRouter.GET("/search/available", baseApi.GetSystemAvailable)
		settingRouter.POST("/update", baseApi.UpdateSetting)
		settingRouter.POST("/terminal/ai/update", baseApi.UpdateTerminalAISetting)
		settingRouter.POST("/files/ai/update", baseApi.UpdateFileManageAISetting)
		settingRouter.POST("/file-history/update", baseApi.UpdateFileHistorySetting)

		settingRouter.POST("/description/save", baseApi.SaveDescription)

		settingRouter.GET("/snapshot/load", baseApi.LoadSnapshotData)
		settingRouter.POST("/snapshot", baseApi.CreateSnapshot)
		settingRouter.POST("/snapshot/recreate", baseApi.RecreateSnapshot)
		settingRouter.POST("/snapshot/search", baseApi.SearchSnapshot)
		settingRouter.POST("/snapshot/import", baseApi.ImportSnapshot)
		settingRouter.POST("/snapshot/del", baseApi.DeleteSnapshot)
		settingRouter.POST("/snapshot/recover", baseApi.RecoverSnapshot)
		settingRouter.POST("/snapshot/rollback", baseApi.RollbackSnapshot)
		settingRouter.POST("/snapshot/description/update", baseApi.UpdateSnapDescription)

		settingRouter.GET("/basedir", baseApi.LoadBaseDir)

		settingRouter.POST("/ssh/check", baseApi.CheckLocalConn)
		settingRouter.GET("/ssh/conn", baseApi.LoadLocalConn)
		settingRouter.POST("/ssh/default", baseApi.SetDefaultIsConn)
		settingRouter.POST("/ssh", baseApi.SaveLocalConn)
		settingRouter.POST("/ssh/check/info", baseApi.CheckLocalConnByInfo)

		// 受控节点远程升级与批量命令执行
		settingRouter.GET("/upgrade/status", baseApi.GetAgentUpgradeStatus)
		settingRouter.POST("/upgrade/direct", baseApi.TriggerAgentDirectUpgrade)
		settingRouter.POST("/upgrade/upload", baseApi.UploadAndUpgradeAgent)
		settingRouter.POST("/upgrade/rollback", baseApi.RollbackAgentUpgrade)
		settingRouter.POST("/node/exec", baseApi.ExecNodeCommand)
	}
}
