package router

import (
	"github.com/gin-gonic/gin"
	v2 "github.com/qq563778000-lgtm/zhi-ops/agent/app/api/v2"
)

type JavaOpsRouter struct{}

func (r *JavaOpsRouter) InitRouter(Router *gin.RouterGroup) {
	baseApi := v2.ApiGroupApp.BaseApi

	envGroup := Router.Group("java/envs")
	{
		envGroup.GET("", baseApi.ListJavaEnvs)
		envGroup.POST("/validate", baseApi.ValidateJavaEnv)
		envGroup.POST("", baseApi.CreateJavaEnv)
		envGroup.POST("/update", baseApi.UpdateJavaEnv)
		envGroup.POST("/del", baseApi.DeleteJavaEnv)
		envGroup.POST("/default", baseApi.SetDefaultJavaEnv)
		envGroup.GET("/scan", baseApi.ScanJavaEnvs)
		envGroup.POST("/scan/import", baseApi.ImportScannedJavaEnvs)
		envGroup.POST("/install", baseApi.InstallJavaEnv)
		envGroup.GET("/global", baseApi.GetJavaGlobalEnv)
		envGroup.POST("/global", baseApi.UpdateJavaGlobalEnv)
	}

	appGroup := Router.Group("java/apps")
	{
		appGroup.POST("/search", baseApi.SearchJavaApps)
		appGroup.GET("/all", baseApi.ListAllJavaApps)
		appGroup.GET("/scan", baseApi.ScanJavaApps)
		appGroup.POST("/adopt", baseApi.AdoptJavaApp)
		appGroup.GET("/:id", baseApi.GetJavaApp)
		appGroup.POST("", baseApi.CreateJavaApp)
		appGroup.POST("/update", baseApi.UpdateJavaApp)
		appGroup.POST("/del", baseApi.DeleteJavaApp)
		appGroup.POST("/operate", baseApi.OperateJavaApp)
		appGroup.POST("/mode", baseApi.SwitchJavaAppMode)
		appGroup.POST("/upgrade", baseApi.UpgradeJavaApp)
		appGroup.GET("/:id/backups", baseApi.ListJavaAppBackups)
		appGroup.POST("/rollback", baseApi.RollbackJavaApp)
		appGroup.POST("/backup/del", baseApi.DeleteJavaAppBackup)
		appGroup.POST("/logs", baseApi.GetJavaAppLogs)
		appGroup.GET("/:id/preview", baseApi.PreviewJavaAppScripts)
		appGroup.POST("/batch-operate", baseApi.BatchOperateJavaApps)
		appGroup.GET("/:id/health", baseApi.CheckJavaAppHealth)
		appGroup.GET("/:id/pipeline", baseApi.GetJavaAppPipeline)
		appGroup.POST("/pipeline", baseApi.SaveJavaAppPipeline)
		appGroup.POST("/:id/pipeline/rotate", baseApi.RotateJavaAppPipelineToken)
		appGroup.POST("/pipeline/trigger", baseApi.TriggerJavaAppPipeline)
	}
}
