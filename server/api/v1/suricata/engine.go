package suricata

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/niezhicheng/suricata-console/server/model/common/response"
	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
	"github.com/niezhicheng/suricata-console/server/service"
)

type EngineApi struct{}

var engineService = service.ServiceGroupApp.SuricataServiceGroup.EngineService

func (a *EngineApi) Status(c *gin.Context) {
	data, err := engineService.Status(c.Request.Context())
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

func (a *EngineApi) Start(c *gin.Context) {
	var req suricataModel.StartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := engineService.Start(req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已开始启动", c)
}

func (a *EngineApi) Stop(c *gin.Context) {
	if err := engineService.Stop(c.Request.Context()); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已停止", c)
}

func (a *EngineApi) Alerts(c *gin.Context) {
	list, err := engineService.Alerts()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"alerts": list}, c)
}

func (a *EngineApi) Rules(c *gin.Context) {
	info, err := engineService.Rules()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(info, c)
}

func (a *EngineApi) UpdateRules(c *gin.Context) {
	if err := engineService.UpdateRules(); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("规则更新已开始", c)
}

func (a *EngineApi) Triage(c *gin.Context) {
	var req suricataModel.TriageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	switch req.Action {
	case "open", "fp", "handled":
	default:
		response.FailWithMessage("action 只能是 open/fp/handled", c)
		return
	}
	if req.ID == "" {
		response.FailWithMessage("缺少告警 id", c)
		return
	}
	if err := engineService.Triage(req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("研判已保存", c)
}

func (a *EngineApi) Test(c *gin.Context) {
	if err := engineService.TestTraffic(); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(gin.H{"detail": "测试流量已发出，几秒后刷新告警"}, "成功", c)
}

func (a *EngineApi) Overview(c *gin.Context) {
	data, err := engineService.Overview()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

func (a *EngineApi) Logs(c *gin.Context) {
	lines := 200
	if v := c.Query("lines"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			lines = n
		}
	}
	data, err := engineService.Logs(c.Request.Context(), lines)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

func (a *EngineApi) RuleList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	query := c.Query("q")
	var enabledOnly *bool
	switch c.Query("enabled") {
	case "1", "true":
		v := true
		enabledOnly = &v
	case "0", "false":
		v := false
		enabledOnly = &v
	}
	data, err := engineService.RuleList(query, page, pageSize, enabledOnly)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

func (a *EngineApi) ToggleRule(c *gin.Context) {
	var req suricataModel.RuleToggleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if req.SID <= 0 {
		response.FailWithMessage("缺少 sid", c)
		return
	}
	if err := engineService.ToggleRule(req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("规则状态已更新", c)
}

func (a *EngineApi) ListImports(c *gin.Context) {
	list, err := engineService.ListImports()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"items": list}, c)
}

func (a *EngineApi) ImportRules(c *gin.Context) {
	var req suricataModel.RuleImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	item, err := engineService.ImportRules(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(item, "规则已导入", c)
}

func (a *EngineApi) ImportRulesURL(c *gin.Context) {
	var req suricataModel.RuleImportURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	item, err := engineService.ImportRulesURL(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(item, "规则已从 URL 导入", c)
}

func (a *EngineApi) DeleteImport(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		response.FailWithMessage("缺少规则名", c)
		return
	}
	if err := engineService.DeleteImport(name); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除导入规则", c)
}

func (a *EngineApi) DPDKStatus(c *gin.Context) {
	response.OkWithData(engineService.DPDKStatus(), c)
}

func (a *EngineApi) AllocateHugepages(c *gin.Context) {
	var req suricataModel.HugepageRequest
	_ = c.ShouldBindJSON(&req)
	if err := engineService.AllocateHugepages(req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(engineService.DPDKStatus(), "巨页已分配", c)
}

func (a *EngineApi) ApplyGRUB(c *gin.Context) {
	var req suricataModel.GRUBApplyRequest
	_ = c.ShouldBindJSON(&req)
	info, err := engineService.ApplyGRUB(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(info, "GRUB 已写入，重启后生效", c)
}

func (a *EngineApi) BindPCI(c *gin.Context) {
	var req suricataModel.PCIBindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := engineService.BindPCI(req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(engineService.DPDKStatus(), "PCI 操作完成", c)
}
