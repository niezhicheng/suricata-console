package system

import (
	"github.com/gin-gonic/gin"
	api "github.com/niezhicheng/suricata-console/server/api/v1"
)

type AuthRouter struct{}

func (r *AuthRouter) InitAuthRouter(Router *gin.RouterGroup) {
	authApi := api.ApiGroupApp.SystemApiGroup.AuthApi
	Router.POST("auth/login", authApi.Login)
	Router.GET("user/info", authApi.UserInfo)
}
