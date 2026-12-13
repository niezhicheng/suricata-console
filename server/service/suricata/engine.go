package suricata

import (
	"context"

	"github.com/niezhicheng/suricata-console/server/global"
	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
)

func (s *EngineService) Status(ctx context.Context) (suricataModel.Status, error) {
	return GetManager().Status(ctx)
}

func (s *EngineService) Start(req suricataModel.StartRequest) error {
	capture := req.CaptureIface
	if capture == "" {
		capture = req.Iface
	}
	method := req.CaptureMethod
	if method == "" {
		method = "af-packet"
	}
	return GetManager().StartAsync(capture, req.BlockIface, req.HomeNet, req.Mode, method, req.Affinity)
}

func (s *EngineService) DPDKStatus() suricataModel.DPDKStatus {
	return ProbeDPDK()
}

func (s *EngineService) AllocateHugepages(req suricataModel.HugepageRequest) error {
	count := req.Count2M
	if count <= 0 {
		count = 1024
	}
	return AllocateHugepages2M(count)
}

func (s *EngineService) ApplyGRUB(req suricataModel.GRUBApplyRequest) (suricataModel.GRUBInfo, error) {
	return ApplyGRUBDPDK(req)
}

func (s *EngineService) BindPCI(req suricataModel.PCIBindRequest) error {
	return BindPCI(req)
}

func (s *EngineService) ListImports() ([]suricataModel.ImportedRuleFile, error) {
	return ListImportedRules()
}

func (s *EngineService) ImportRules(req suricataModel.RuleImportRequest) (suricataModel.ImportedRuleFile, error) {
	return ImportRulesContent(req.Name, req.Content)
}

func (s *EngineService) ImportRulesURL(req suricataModel.RuleImportURLRequest) (suricataModel.ImportedRuleFile, error) {
	return ImportRulesURL(req.Name, req.URL)
}

func (s *EngineService) DeleteImport(name string) error {
	return DeleteImportedRules(name)
}

func (s *EngineService) Stop(ctx context.Context) error {
	return GetManager().Stop(ctx)
}

func (s *EngineService) Alerts() ([]suricataModel.Alert, error) {
	return ReadAlerts(global.GVA_CONFIG.Suricata.LogDir, 200, GetStore())
}

func (s *EngineService) Rules() (suricataModel.RuleSummary, error) {
	return GetManager().RuleInfo()
}

func (s *EngineService) UpdateRules() error {
	return GetManager().RefreshRulesAsync()
}

func (s *EngineService) Triage(req suricataModel.TriageRequest) error {
	return GetStore().SetTriage(req.ID, TriageRecord{Action: req.Action, Note: req.Note})
}

func (s *EngineService) TestTraffic() error {
	return testTraffic()
}

func (s *EngineService) Overview() (suricataModel.OverviewStats, error) {
	return BuildOverview(GetStore())
}

func (s *EngineService) Logs(ctx context.Context, lines int) (suricataModel.LogsResult, error) {
	return GetManager().Logs(ctx, lines)
}

func (s *EngineService) RuleList(query string, page, pageSize int, enabledOnly *bool) (suricataModel.RuleListResult, error) {
	return ListRules(query, page, pageSize, enabledOnly)
}

func (s *EngineService) ToggleRule(req suricataModel.RuleToggleRequest) error {
	return ToggleRule(req.SID, req.Enabled)
}
