package system

import (
	"github.com/gin-gonic/gin"
	"github.com/niezhicheng/suricata-console/server/model/common/response"
)

// 对齐 Art Design Pro 的登录/用户信息接口，一期做简化鉴权。
type AuthApi struct{}

type loginReq struct {
	UserName string `json:"userName"`
	Password string `json:"password"`
}

func (a *AuthApi) Login(c *gin.Context) {
	var req loginReq
	_ = c.ShouldBindJSON(&req)
	if req.UserName == "" {
		req.UserName = "admin"
	}
	response.OkWithData(gin.H{
		"token":        "suricata-console-token",
		"refreshToken": "suricata-console-refresh",
	}, c)
}

func (a *AuthApi) UserInfo(c *gin.Context) {
	response.OkWithData(gin.H{
		"buttons":  []string{"*"},
		"roles":    []string{"R_SUPER"},
		"userId":   1,
		"userName": "admin",
		"email":    "admin@suricata.local",
		"avatar":   "",
	}, c)
}
