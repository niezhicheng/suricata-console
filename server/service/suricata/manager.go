package suricata

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/niezhicheng/suricata-console/server/global"
	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
)

// Manager controls a Dockerized Suricata instance via the docker CLI.
// Using the CLI keeps dependencies light and is easy to audit for open source.
type Manager struct {
	store *Store
	mu    sync.Mutex
	busy  bool
}

// NewManager builds a docker-CLI-backed Suricata manager.
func NewManager(st *Store) (*Manager, error) {
	if _, err := exec.LookPath("docker"); err != nil {
		return nil, fmt.Errorf("找不到 docker 命令: %w", err)
	}
	return &Manager{store: st}, nil
}

// Close is a no-op for CLI mode.
func (m *Manager) Close() error { return nil }

func (m *Manager) docker(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	out := strings.TrimSpace(stdout.String())
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = out
		}
		if msg == "" {
			msg = err.Error()
		}
		return out, fmt.Errorf("%s", msg)
	}
	return out, nil
}

// Status returns console + engine status.
func (m *Manager) Status(ctx context.Context) (suricataModel.Status, error) {
	ifaces, _ := ListInterfaces()
	state := m.store.GetState()
	capture := asStateString(state["capture_iface"], asStateString(state["iface"], DefaultIface(ifaces)))
	st := suricataModel.Status{
		Phase:         asStateString(state["phase"], "idle"),
		Step:          asStateString(state["step"], "还没安装"),
		Error:         asStateString(state["error"], ""),
		Iface:         capture,
		CaptureIface:  capture,
		BlockIface:    asStateString(state["block_iface"], ""),
		HomeNet:       asStateString(state["home_net"], "192.168.1.0/24"),
		Mode:          asStateString(state["mode"], "ids"),
		CaptureMethod: asStateString(state["capture_method"], "af-packet"),
		RulesNote:     asStateString(state["rules"], ""),
		Interfaces:    ifaces,
		Container:     "absent",
		CPU:           HostCPUInfo(),
		Affinity:      m.store.GetAffinity(),
		DPDK:          ProbeDPDK(),
	}

	cstatus, tail := m.containerStatus(ctx)
	st.Container = cstatus
	if st.Phase != "installing" {
		switch {
		case cstatus == "running" && st.Phase != "running":
			st.Phase = "running"
			if st.Step == "" || st.Step == "还没安装" {
				st.Step = "检测已启动"
			}
		case cstatus == "absent" && st.Phase == "running":
			st.Phase = "idle"
			st.Step = "已停止"
		}
	}
	if st.Phase == "error" {
		st.LogTail = trimTail(tail, 800)
	}
	return st, nil
}

func asStateString(v any, fallback string) string {
	if s, ok := v.(string); ok && s != "" {
		return s
	}
	return fallback
}

func (m *Manager) containerStatus(ctx context.Context) (string, string) {
	out, err := m.docker(ctx, "inspect", "-f", "{{.State.Status}}", global.GVA_CONFIG.Suricata.Container)
	if err != nil {
		return "absent", ""
	}
	logs, _ := m.docker(ctx, "logs", "--tail", "30", global.GVA_CONFIG.Suricata.Container)
	return out, logs
}

// StartAsync launches Suricata with the given capture / block settings.
func (m *Manager) StartAsync(capture, block, homeNet, mode, captureMethod string, affinity *suricataModel.AffinityConfig) error {
	if captureMethod == "" {
		captureMethod = "af-packet"
	}
	if captureMethod != "af-packet" && captureMethod != "dpdk" {
		return fmt.Errorf("采集方式只能是 af-packet 或 dpdk")
	}
	if captureMethod == "dpdk" {
		if !ValidPCI(capture) {
			return fmt.Errorf("DPDK 采集口请填 PCI 地址，例如 0000:00:12.0")
		}
		if block != "" && !ValidPCI(block) {
			return fmt.Errorf("DPDK 阻断口请填 PCI 地址")
		}
	} else {
		if !ValidIface(capture) {
			return fmt.Errorf("采集口网卡名不合法")
		}
		if block != "" && !ValidIface(block) {
			return fmt.Errorf("阻断口网卡名不合法")
		}
	}
	if !ValidCIDR(homeNet) {
		return fmt.Errorf("内网网段要写成 192.168.1.0/24")
	}
	if mode == "" {
		mode = "ids"
	}
	if mode != "ids" && mode != "ips" {
		return fmt.Errorf("模式只能是 ids 或 ips")
	}
	if mode == "ips" {
		if block == "" {
			return fmt.Errorf("IPS 模式请设置阻断口")
		}
		if block == capture {
			return fmt.Errorf("阻断口不能和采集口相同")
		}
	}
	if captureMethod == "dpdk" {
		probe := ProbeDPDK()
		if !probe.ImageSupport {
			return fmt.Errorf("当前镜像不支持 DPDK")
		}
		if probe.Hugepages.Total2M+probe.Hugepages.Total1G == 0 {
			return fmt.Errorf("尚未分配巨页：请先「立即分配 2M 巨页」或配置 GRUB 后重启")
		}
	}
	hostCPU := HostCPUInfo()
	aff := m.store.GetAffinity()
	if affinity != nil {
		aff = *affinity
	}
	if err := validateAffinity(aff, hostCPU); err != nil {
		return err
	}
	if err := m.store.SetAffinity(aff); err != nil {
		return err
	}

	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return fmt.Errorf("正在执行其他操作")
	}
	m.busy = true
	m.mu.Unlock()

	go func() {
		defer func() {
			m.mu.Lock()
			m.busy = false
			m.mu.Unlock()
		}()
		ctx := context.Background()
		_ = m.store.PatchState(map[string]any{
			"phase": "installing", "step": "正在准备", "error": "",
			"iface": capture, "capture_iface": capture, "block_iface": block,
			"home_net": homeNet, "mode": mode, "capture_method": captureMethod,
		})
		if err := m.start(ctx, capture, block, homeNet, mode, captureMethod); err != nil {
			_ = m.store.PatchState(map[string]any{
				"phase": "error", "step": "启动失败", "error": err.Error(),
			})
			return
		}
		step := "检测已启动"
		if captureMethod == "dpdk" {
			step = "DPDK 检测已启动"
		}
		if mode == "ips" {
			step = "防护已启动（采集口+阻断口）"
			if captureMethod == "dpdk" {
				step = "DPDK IPS 已启动"
			}
		}
		_ = m.store.PatchState(map[string]any{
			"phase": "running", "step": step, "error": "",
		})
	}()
	return nil
}

func (m *Manager) start(ctx context.Context, capture, block, homeNet, mode, captureMethod string) error {
	_ = m.store.PatchState(map[string]any{"step": "检查镜像"})
	if _, err := m.docker(ctx, "image", "inspect", global.GVA_CONFIG.Suricata.Image); err != nil {
		_ = m.store.PatchState(map[string]any{"step": "拉取镜像"})
		if _, err := m.docker(ctx, "pull", global.GVA_CONFIG.Suricata.Image); err != nil {
			return err
		}
	}
	_ = os.MkdirAll(global.GVA_CONFIG.Suricata.LibDir, 0o755)
	_ = os.MkdirAll(global.GVA_CONFIG.Suricata.LogDir, 0o755)
	_ = EnsureThresholdFile()
	_ = os.MkdirAll(filepath.Join(global.GVA_CONFIG.Suricata.LibDir, "rules"), 0o755)
	_ = rebuildLocalRules()

	rulesNote := "镜像自带规则"
	_ = m.store.PatchState(map[string]any{"step": "准备规则"})
	if err := m.ensureBundledRules(ctx); err != nil {
		return err
	}
	if note, err := m.refreshRules(ctx); err != nil {
		rulesNote = "在线更新失败，使用本地规则：" + err.Error()
	} else {
		rulesNote = note
	}

	_ = m.store.PatchState(map[string]any{"step": "写入引擎配置"})
	if err := seedSuricataYAML(func(args ...string) (string, error) {
		return m.docker(ctx, args...)
	}); err != nil {
		return fmt.Errorf("准备 Suricata 配置失败: %w", err)
	}
	aff := m.store.GetAffinity()
	cpuset, err := writeAffinityOverlay(aff)
	if err != nil {
		return fmt.Errorf("写入 CPU 亲和失败: %w", err)
	}
	if captureMethod == "dpdk" {
		workers := len(aff.Worker)
		if workers <= 0 {
			workers = 4
		}
		if err := writeDPDKOverlay(capture, block, mode, workers); err != nil {
			return fmt.Errorf("写入 DPDK 配置失败: %w", err)
		}
		_ = disableAFPacketOverlay()
	} else if mode == "ips" {
		if err := writeAFPacketOverlay(capture, block, mode); err != nil {
			return fmt.Errorf("写入网卡配置失败: %w", err)
		}
	}
	_ = ensureLocalRulesInConfig()

	_ = m.store.PatchState(map[string]any{"rules": rulesNote, "step": "正在启动检测"})

	_, _ = m.docker(ctx, "rm", "-f", global.GVA_CONFIG.Suricata.Container)
	args := []string{
		"run", "-d",
		"--name", global.GVA_CONFIG.Suricata.Container,
		"--network", "host",
		"--cap-add", "NET_ADMIN",
		"--cap-add", "NET_RAW",
		"--cap-add", "SYS_NICE",
		"--cap-add", "IPC_LOCK",
		"--restart", "unless-stopped",
		"-v", global.GVA_CONFIG.Suricata.LibDir + ":/var/lib/suricata:z",
		"-v", global.GVA_CONFIG.Suricata.LogDir + ":/var/log/suricata:z",
		"-v", filepath.Join(global.GVA_CONFIG.Suricata.LibDir, "suricata.yaml") + ":/etc/suricata/suricata.yaml:ro",
	}
	if captureMethod == "dpdk" {
		args = append(args, dpdkDockerArgs(capture, block)...)
	}
	if cpuset != "" {
		args = append(args, "--cpuset-cpus", cpuset)
	}
	args = append(args, global.GVA_CONFIG.Suricata.Image)
	if captureMethod == "dpdk" {
		args = append(args, "--dpdk")
	} else if mode != "ips" {
		// IDS AF_PACKET：命令行 -i；IPS：走 yaml af-packet 双口
		args = append(args, "-i", capture)
	}
	args = append(args,
		"--set", "vars.address-groups.HOME_NET="+homeNet,
		"--set", "stream.checksum-validation=no",
		"--set", "threshold-file=/var/lib/suricata/threshold.config",
	)
	if _, err := m.docker(ctx, args...); err != nil {
		return err
	}

	deadline := time.Now().Add(120 * time.Second)
	for time.Now().Before(deadline) {
		status, logs := m.containerStatus(ctx)
		if strings.Contains(strings.ToLower(logs), "engine started") {
			return nil
		}
		if status == "exited" || status == "dead" {
			return fmt.Errorf("Suricata 启动后退出了: %s", trimTail(logs, 800))
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("等待 Suricata 启动超时")
}

func (m *Manager) ensureBundledRules(ctx context.Context) error {
	rules := filepath.Join(global.GVA_CONFIG.Suricata.LibDir, "rules", "suricata.rules")
	if st, err := os.Stat(rules); err == nil && st.Size() > 1000 {
		return nil
	}
	_, _ = m.docker(ctx, "rm", "-f", "suricata-seed-rules")
	_, err := m.docker(ctx, "run", "--rm",
		"--name", "suricata-seed-rules",
		"-v", global.GVA_CONFIG.Suricata.LibDir+":/out:z",
		"--entrypoint", "sh",
		global.GVA_CONFIG.Suricata.Image,
		"-c", "cp -a /var/lib/suricata/. /out/",
	)
	return err
}

func (m *Manager) refreshRules(ctx context.Context) (string, error) {
	_, _ = m.docker(ctx, "rm", "-f", "suricata-update")
	ctxTimeout, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	_, err := m.docker(ctxTimeout, "run", "--rm",
		"--name", "suricata-update",
		"-v", global.GVA_CONFIG.Suricata.LibDir+":/var/lib/suricata:z",
		"--entrypoint", "suricata-update",
		global.GVA_CONFIG.Suricata.Image,
	)
	if err != nil {
		return "", err
	}
	return "已更新 Emerging Threats Open 规则", nil
}

// Stop removes the Suricata container.
func (m *Manager) Stop(ctx context.Context) error {
	_, _ = m.docker(ctx, "rm", "-f", global.GVA_CONFIG.Suricata.Container)
	return m.store.PatchState(map[string]any{
		"phase": "idle", "step": "已停止", "error": "",
	})
}

// RuleInfo returns current rule file summary.
func (m *Manager) RuleInfo() (suricataModel.RuleSummary, error) {
	path := filepath.Join(global.GVA_CONFIG.Suricata.LibDir, "rules", "suricata.rules")
	st, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return suricataModel.RuleSummary{File: path, CountHint: "尚未下载规则"}, nil
		}
		return suricataModel.RuleSummary{}, err
	}
	return suricataModel.RuleSummary{
		File:      path,
		SizeBytes: st.Size(),
		UpdatedAt: st.ModTime().Format(time.RFC3339),
		CountHint: fmt.Sprintf("%.1f MB", float64(st.Size())/1024/1024),
	}, nil
}

// Logs returns recent docker logs for the Suricata container.
func (m *Manager) Logs(ctx context.Context, lines int) (suricataModel.LogsResult, error) {
	if lines <= 0 || lines > 500 {
		lines = 200
	}
	out, err := m.docker(ctx, "logs", "--tail", fmt.Sprintf("%d", lines), global.GVA_CONFIG.Suricata.Container)
	if err != nil {
		// also try host log file as fallback
		path := filepath.Join(global.GVA_CONFIG.Suricata.LogDir, "suricata.log")
		b, readErr := os.ReadFile(path)
		if readErr != nil {
			return suricataModel.LogsResult{Source: "docker", Text: err.Error()}, nil
		}
		text := string(b)
		if len(text) > 40_000 {
			text = text[len(text)-40_000:]
		}
		return suricataModel.LogsResult{Source: "suricata.log", Text: text}, nil
	}
	return suricataModel.LogsResult{Source: "docker", Text: out}, nil
}

// ReloadRules reloads detect rules when container is running; otherwise no-op.
func (m *Manager) ReloadRules() error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	status, _ := m.containerStatus(ctx)
	if status != "running" {
		return nil
	}
	// Prefer suricatasc; fall back to container restart with same settings.
	if _, err := m.docker(ctx, "exec", global.GVA_CONFIG.Suricata.Container, "suricatasc", "-c", "reload-rules"); err == nil {
		_ = m.store.PatchState(map[string]any{"step": "规则已热加载"})
		return nil
	}
	state := m.store.GetState()
	iface := asStateString(state["iface"], "")
	home := asStateString(state["home_net"], "192.168.1.0/24")
	if iface == "" {
		return fmt.Errorf("规则已保存，但引擎未运行，下次启动生效")
	}
	block := asStateString(state["block_iface"], "")
	mode := asStateString(state["mode"], "ids")
	method := asStateString(state["capture_method"], "af-packet")
	return m.StartAsync(iface, block, home, mode, method, nil)
}

// RefreshRulesAsync updates ET Open rules in background.
func (m *Manager) RefreshRulesAsync() error {
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return fmt.Errorf("正在执行其他操作")
	}
	m.busy = true
	m.mu.Unlock()
	go func() {
		defer func() {
			m.mu.Lock()
			m.busy = false
			m.mu.Unlock()
		}()
		ctx := context.Background()
		_ = m.store.PatchState(map[string]any{"step": "正在更新规则"})
		note, err := m.refreshRules(ctx)
		if err != nil {
			_ = m.store.PatchState(map[string]any{"step": "规则更新失败", "error": err.Error()})
			return
		}
		_ = m.store.PatchState(map[string]any{"rules": note, "step": "规则已更新", "error": ""})
	}()
	return nil
}

func trimTail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
