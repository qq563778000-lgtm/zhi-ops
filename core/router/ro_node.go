package router

import (
	v2 "github.com/qq563778000-lgtm/zhi-ops/core/app/api/v2"
	"github.com/qq563778000-lgtm/zhi-ops/core/middleware"
	"github.com/gin-gonic/gin"
)

type NodeRouter struct{}

func (n *NodeRouter) InitRouter(Router *gin.RouterGroup) {
	nodeRouter := Router.Group("nodes").
		Use(middleware.SessionAuth()).
		Use(middleware.PasswordExpired())
	baseApi := v2.ApiGroupApp.BaseApi
	{
		nodeRouter.POST("/search", baseApi.SearchNodes)
		nodeRouter.POST("/list", baseApi.ListNodeOptions)
		nodeRouter.GET("/simple/all", baseApi.ListSimpleNodes)
		nodeRouter.POST("", baseApi.CreateNode)
		nodeRouter.PUT("", baseApi.UpdateNode)
		nodeRouter.POST("/del", baseApi.DeleteNodes)
		nodeRouter.POST("/favorite", baseApi.ToggleNodeFavorite)
		nodeRouter.POST("/test", baseApi.TestNodeConnection)
		nodeRouter.POST("/check", baseApi.CheckNodesHealth)
		nodeRouter.POST("/install-script", baseApi.GetNodeInstallScript)

		// 集群巡检大盘与历史趋势
		nodeRouter.GET("/overview", baseApi.GetClusterOverview)
		nodeRouter.POST("/metrics/history", baseApi.GetNodeMetricHistory)
		nodeRouter.POST("/monitor/trigger", baseApi.TriggerNodeMonitorCollect)
		nodeRouter.GET("/monitor/config", baseApi.GetNodeMonitorConfig)
		nodeRouter.POST("/monitor/config", baseApi.UpdateNodeMonitorConfig)

		// 集群原生告警渠道与事件中心
		nodeRouter.GET("/alerts/channels", baseApi.ListNodeAlertChannels)
		nodeRouter.POST("/alerts/channels", baseApi.CreateNodeAlertChannel)
		nodeRouter.PUT("/alerts/channels", baseApi.UpdateNodeAlertChannel)
		nodeRouter.POST("/alerts/channels/del", baseApi.DeleteNodeAlertChannels)
		nodeRouter.POST("/alerts/channels/test", baseApi.TestNodeAlertChannel)
		nodeRouter.POST("/alerts/events/search", baseApi.SearchNodeAlertEvents)
		nodeRouter.POST("/alerts/events/ack", baseApi.AckNodeAlertEvents)
		nodeRouter.POST("/alerts/events/clean", baseApi.CleanNodeAlertEvents)

		// 远程 Agent 双模批量升级与批量命令执行
		nodeRouter.POST("/upgrade/status", baseApi.GetNodesUpgradeStatus)
		nodeRouter.POST("/upgrade/batch", baseApi.BatchUpgradeNodes)
		nodeRouter.POST("/upgrade/rollback", baseApi.RollbackRemoteNode)
		nodeRouter.POST("/exec/batch", baseApi.BatchExecNodes)
	}
}
