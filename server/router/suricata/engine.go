package suricata

import (
	"github.com/gin-gonic/gin"
	api "github.com/niezhicheng/suricata-console/server/api/v1"
)

type EngineRouter struct{}

func (r *EngineRouter) InitEngineRouter(Router *gin.RouterGroup) {
	engineApi := api.ApiGroupApp.SuricataApiGroup.EngineApi
	g := Router.Group("suricata")
	{
		g.GET("status", engineApi.Status)
		g.POST("start", engineApi.Start)
		g.POST("stop", engineApi.Stop)
		g.GET("alerts", engineApi.Alerts)
		g.GET("rules", engineApi.Rules)
		g.GET("rules/list", engineApi.RuleList)
		g.GET("rules/imports", engineApi.ListImports)
		g.POST("rules/import", engineApi.ImportRules)
		g.POST("rules/import-url", engineApi.ImportRulesURL)
		g.DELETE("rules/imports/:name", engineApi.DeleteImport)
		g.POST("rules/update", engineApi.UpdateRules)
		g.POST("rules/toggle", engineApi.ToggleRule)
		g.POST("triage", engineApi.Triage)
		g.POST("test", engineApi.Test)
		g.GET("overview", engineApi.Overview)
		g.GET("logs", engineApi.Logs)
		g.GET("dpdk", engineApi.DPDKStatus)
		g.POST("dpdk/hugepages", engineApi.AllocateHugepages)
		g.POST("dpdk/grub", engineApi.ApplyGRUB)
		g.POST("dpdk/pci", engineApi.BindPCI)
	}
}
