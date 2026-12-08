package router

import (
	"github.com/gin-gonic/gin"
	v2 "github.com/qq563778000-lgtm/zhi-ops/agent/app/api/v2"
)

type HostNginxRouter struct{}

func (r *HostNginxRouter) InitRouter(Router *gin.RouterGroup) {
	baseApi := v2.ApiGroupApp.BaseApi
	groupRouter := Router.Group("host-nginx")
	{
		groupRouter.GET("/overview", baseApi.GetHostNginxOverview)
		groupRouter.POST("/profile", baseApi.SaveHostNginxProfile)
		groupRouter.POST("/install", baseApi.InstallHostNginx)
		groupRouter.POST("/operate", baseApi.OperateHostNginx)
		groupRouter.GET("/config", baseApi.GetHostNginxMainConfig)
		groupRouter.POST("/config", baseApi.SaveHostNginxMainConfig)
		groupRouter.GET("/perf", baseApi.GetHostNginxPerfConfig)
		groupRouter.POST("/perf", baseApi.SaveHostNginxPerfConfig)
		groupRouter.GET("/sites", baseApi.ListHostNginxSites)
		groupRouter.POST("/sites/preview", baseApi.PreviewHostNginxSite)
		groupRouter.POST("/sites", baseApi.SaveHostNginxSite)
		groupRouter.POST("/sites/toggle", baseApi.ToggleHostNginxSite)
		groupRouter.POST("/sites/del", baseApi.DeleteHostNginxSite)
		groupRouter.POST("/stub-status/enable", baseApi.EnableHostNginxStubStatus)
		groupRouter.GET("/snapshots", baseApi.ListHostNginxSnapshots)
		groupRouter.POST("/snapshots", baseApi.CreateHostNginxSnapshot)
		groupRouter.POST("/snapshots/restore", baseApi.RestoreHostNginxSnapshot)
		groupRouter.POST("/snapshots/del", baseApi.DeleteHostNginxSnapshot)
		groupRouter.POST("/logs", baseApi.TailHostNginxLogs)
	}
}
