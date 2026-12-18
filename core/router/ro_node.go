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
	}
}
