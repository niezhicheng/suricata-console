package initialize

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/niezhicheng/suricata-console/server/global"
	"github.com/niezhicheng/suricata-console/server/middleware"
	"github.com/niezhicheng/suricata-console/server/router"
)

func Routers() *gin.Engine {
	Router := gin.New()
	Router.Use(gin.Recovery())
	Router.Use(gin.Logger())
	Router.Use(middleware.Cors())

	Router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true, "name": "suricata-console"})
	})

	systemRouter := router.RouterGroupApp.System
	suricataRouter := router.RouterGroupApp.Suricata

	PublicGroup := Router.Group(global.GVA_CONFIG.System.RouterPrefix)
	PrivateGroup := Router.Group(global.GVA_CONFIG.System.RouterPrefix)
	apiGroup := PublicGroup.Group("api")
	{
		systemRouter.InitAuthRouter(apiGroup)
		suricataRouter.InitEngineRouter(apiGroup)
	}
	_ = PrivateGroup

	mountWeb(Router)

	global.GVA_LOG.Info("router register success")
	return Router
}

func mountWeb(r *gin.Engine) {
	webDir := global.GVA_CONFIG.System.WebDir
	if webDir == "" {
		webDir = "web"
	}
	if st, err := os.Stat(webDir); err != nil || !st.IsDir() {
		global.GVA_LOG.Sugar().Warnf("web dir not found: %s (API only)", webDir)
		return
	}
	index := filepath.Join(webDir, "index.html")
	r.Static("/assets", filepath.Join(webDir, "assets"))
	// vite may emit other top-level static files
	r.StaticFile("/favicon.ico", filepath.Join(webDir, "favicon.ico"))
	r.GET("/", func(c *gin.Context) {
		c.File(index)
	})
	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api") || p == "/health" {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "not found"})
			return
		}
		// try exact file under web dir first
		candidate := filepath.Join(webDir, filepath.Clean("/"+p))
		if strings.HasPrefix(candidate, filepath.Clean(webDir)) {
			if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
				c.File(candidate)
				return
			}
		}
		c.File(index)
	})
}
