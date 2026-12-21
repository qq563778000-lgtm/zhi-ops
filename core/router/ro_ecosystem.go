package router

import (
	"github.com/gin-gonic/gin"
	v2 "github.com/qq563778000-lgtm/zhi-ops/core/app/api/v2"
	"github.com/qq563778000-lgtm/zhi-ops/core/middleware"
)

type EcosystemRouter struct{}

func (e *EcosystemRouter) InitRouter(Router *gin.RouterGroup) {
	ecoRouter := Router.Group("ecosystem").
		Use(middleware.SessionAuth()).
		Use(middleware.PasswordExpired())
	baseApi := v2.ApiGroupApp.BaseApi
	{
		ecoRouter.GET("/catalog", baseApi.GetEcosystemCatalog)
		ecoRouter.POST("/suites", baseApi.SaveEcosystemCustomSuite)
		ecoRouter.POST("/suites/del", baseApi.DeleteEcosystemCustomSuite)
		ecoRouter.POST("/sources", baseApi.SaveEcosystemRemoteSource)
		ecoRouter.POST("/sources/del", baseApi.DeleteEcosystemRemoteSource)
	}
}
