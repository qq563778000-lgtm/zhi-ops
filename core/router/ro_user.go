package router

import (
	"github.com/gin-gonic/gin"
	v2 "github.com/qq563778000-lgtm/zhi-ops/core/app/api/v2"
	"github.com/qq563778000-lgtm/zhi-ops/core/middleware"
)

type UserRouter struct{}

func (u *UserRouter) InitRouter(Router *gin.RouterGroup) {
	userRouter := Router.Group("users").
		Use(middleware.SessionAuth()).
		Use(middleware.PasswordExpired())
	baseApi := v2.ApiGroupApp.BaseApi
	{
		userRouter.POST("/search", baseApi.SearchUsers)
		userRouter.POST("", baseApi.CreateUser)
		userRouter.PUT("", baseApi.UpdateUser)
		userRouter.POST("/del", baseApi.DeleteUsers)
		userRouter.POST("/reset-password", baseApi.ResetUserPassword)
		userRouter.POST("/status", baseApi.UpdateUserStatus)
		userRouter.GET("/roles", baseApi.GetUserRolesMeta)
		userRouter.GET("/sso", baseApi.ListSSOProviders)
		userRouter.POST("/sso", baseApi.SaveSSOProvider)
	}
}
