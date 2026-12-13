package suricata

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/niezhicheng/suricata-console/server/global"
	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
)

const suricataYAMLName = "suricata.yaml"

// HostCPUInfo returns logical CPU indexes available on the host.
func HostCPUInfo() suricataModel.HostCPU {
	nodes := HostNUMANodes()
	if list := readOnlineCPUs(); len(list) > 0 {
		return suricataModel.HostCPU{Count: len(list), List: list, NUMANodes: nodes}
	}
	n := runtime.NumCPU()
	if n <= 0 {
		n = 1
	}
	out := make([]int, n)
	for i := 0; i < n; i++ {
		out[i] = i
	}
	return suricataModel.HostCPU{Count: n, List: out, NUMANodes: nodes}
}

func readOnlineCPUs() []int {
	b, err := os.ReadFile("/sys/devices/system/cpu/online")
	if err != nil {
		return nil
	}
	return parseCPUList(strings.TrimSpace(string(b)))
}

func parseCPUList(s string) []int {
	var out []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "-") {
			ab := strings.SplitN(part, "-", 2)
			if len(ab) != 2 {
				continue
			}
			a, err1 := strconv.Atoi(strings.TrimSpace(ab[0]))
			b, err2 := strconv.Atoi(strings.TrimSpace(ab[1]))
			if err1 != nil || err2 != nil || b < a {
				continue
			}
			for i := a; i <= b; i++ {
				out = append(out, i)
			}
			continue
		}
		n, err := strconv.Atoi(part)
		if err == nil {
			out = append(out, n)
		}
	}
	sort.Ints(out)
	return out
}

func formatCPUList(cpus []int) string {
	if len(cpus) == 0 {
		return ""
	}
	uniq := uniqueSorted(cpus)
	var parts []string
	start, prev := uniq[0], uniq[0]
	flush := func() {
		if start == prev {
			parts = append(parts, strconv.Itoa(start))
		} else {
			parts = append(parts, fmt.Sprintf("%d-%d", start, prev))
		}
	}
	for i := 1; i < len(uniq); i++ {
		if uniq[i] == prev+1 {
			prev = uniq[i]
			continue
		}
		flush()
		start, prev = uniq[i], uniq[i]
	}
	flush()
	return strings.Join(parts, ",")
}

func uniqueSorted(in []int) []int {
	seen := map[int]bool{}
	var out []int
	for _, v := range in {
		if seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

func defaultAffinity(cpu suricataModel.HostCPU) suricataModel.AffinityConfig {
	if cpu.Count <= 0 || len(cpu.List) == 0 {
		return suricataModel.AffinityConfig{Enabled: false}
	}
	list := append([]int{}, cpu.List...)
	sort.Ints(list)
	cfg := suricataModel.AffinityConfig{Enabled: true, Management: []int{list[0]}, Receive: []int{list[0]}}
	if len(list) == 1 {
		cfg.Worker = []int{list[0]}
		return cfg
	}
	if len(list) == 2 {
		cfg.Worker = []int{list[1]}
		return cfg
	}
	cfg.Worker = append([]int{}, list[1:]...)
	return cfg
}

func (s *Store) GetAffinity() suricataModel.AffinityConfig {
	s.mu.RLock()
	raw, ok := s.state["affinity"]
	var cfg suricataModel.AffinityConfig
	found := false
	if ok {
		if m, ok := raw.(map[string]any); ok {
			cfg = suricataModel.AffinityConfig{
				Enabled:    asBool(m["enabled"]),
				Management: asIntSlice(m["management"]),
				Receive:    asIntSlice(m["receive"]),
				Worker:     asIntSlice(m["worker"]),
			}
			found = true
		}
	}
	s.mu.RUnlock()
	if found {
		return cfg
	}
	return defaultAffinity(HostCPUInfo())
}

func (s *Store) SetAffinity(cfg suricataModel.AffinityConfig) error {
	cfg.Management = uniqueSorted(cfg.Management)
	cfg.Receive = uniqueSorted(cfg.Receive)
	cfg.Worker = uniqueSorted(cfg.Worker)
	return s.PatchState(map[string]any{
		"affinity": map[string]any{
			"enabled":    cfg.Enabled,
			"management": cfg.Management,
			"receive":    cfg.Receive,
			"worker":     cfg.Worker,
		},
	})
}

func asBool(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1"
	default:
		return false
	}
}

func asIntSlice(v any) []int {
	switch t := v.(type) {
	case []int:
		return uniqueSorted(t)
	case []any:
		out := make([]int, 0, len(t))
		for _, x := range t {
			switch n := x.(type) {
			case float64:
				out = append(out, int(n))
			case int:
				out = append(out, n)
			case int64:
				out = append(out, int(n))
			case string:
				if i, err := strconv.Atoi(n); err == nil {
					out = append(out, i)
				}
			}
		}
		return uniqueSorted(out)
	default:
		return nil
	}
}

func validateAffinity(cfg suricataModel.AffinityConfig, host suricataModel.HostCPU) error {
	if !cfg.Enabled {
		return nil
	}
	allowed := map[int]bool{}
	for _, c := range host.List {
		allowed[c] = true
	}
	check := func(name string, cpus []int) error {
		if len(cpus) == 0 {
			return fmt.Errorf("%s 至少选择 1 个 CPU", name)
		}
		for _, c := range cpus {
			if !allowed[c] {
				return fmt.Errorf("%s 含非法 CPU: %d", name, c)
			}
		}
		return nil
	}
	if err := check("管理核", cfg.Management); err != nil {
		return err
	}
	if err := check("收包核", cfg.Receive); err != nil {
		return err
	}
	if err := check("工作核", cfg.Worker); err != nil {
		return err
	}
	return nil
}

func cpuYAMLList(cpus []int) string {
	parts := make([]string, 0, len(cpus))
	for _, c := range uniqueSorted(cpus) {
		parts = append(parts, strconv.Itoa(c))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// writeAffinityOverlay patches the threading section in the seeded suricata.yaml.
// Returns docker --cpuset-cpus value (empty when affinity disabled).
func writeAffinityOverlay(cfg suricataModel.AffinityConfig) (string, error) {
	dir := global.GVA_CONFIG.Suricata.LibDir
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	mainYAML := filepath.Join(dir, suricataYAMLName)

	var block strings.Builder
	block.WriteString("threading:\n")
	block.WriteString("  # managed by suricata-console\n")
	if !cfg.Enabled {
		block.WriteString("  set-cpu-affinity: no\n")
		block.WriteString("  detect-thread-ratio: 1.0\n")
	} else {
		block.WriteString("  set-cpu-affinity: yes\n")
		block.WriteString("  detect-thread-ratio: 1.0\n")
		block.WriteString("  cpu-affinity:\n")
		block.WriteString("    - management-cpu-set:\n")
		block.WriteString("        cpu: " + cpuYAMLList(cfg.Management) + "\n")
		block.WriteString("    - receive-cpu-set:\n")
		block.WriteString("        cpu: " + cpuYAMLList(cfg.Receive) + "\n")
		block.WriteString("    - worker-cpu-set:\n")
		block.WriteString("        cpu: " + cpuYAMLList(cfg.Worker) + "\n")
		block.WriteString("        mode: \"exclusive\"\n")
		block.WriteString("        prio:\n")
		block.WriteString("          default: \"high\"\n")
	}
	if err := replaceYAMLTopKey(mainYAML, "threading", block.String()); err != nil {
		return "", err
	}
	if !cfg.Enabled {
		return "", nil
	}
	all := uniqueSorted(append(append(append([]int{}, cfg.Management...), cfg.Receive...), cfg.Worker...))
	return formatCPUList(all), nil
}

// replaceYAMLTopKey replaces a top-level YAML key block in-place (textually).
func replaceYAMLTopKey(path, key, newBlock string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	start := -1
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == key+":" || strings.HasPrefix(trim, key+":") {
			// only top-level (no indent)
			if len(line) > 0 && (line[0] == ' ' || line[0] == '\t') {
				continue
			}
			start = i
			break
		}
	}
	if !strings.HasSuffix(newBlock, "\n") {
		newBlock += "\n"
	}
	if start < 0 {
		out := string(b)
		if !strings.HasSuffix(out, "\n") {
			out += "\n"
		}
		out += "\n" + newBlock
		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, []byte(out), 0o644); err != nil {
			return err
		}
		return os.Rename(tmp, path)
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		line := lines[i]
		if line == "" {
			continue
		}
		if line[0] != ' ' && line[0] != '\t' && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			end = i
			break
		}
	}
	var out strings.Builder
	for i := 0; i < start; i++ {
		out.WriteString(lines[i])
		out.WriteByte('\n')
	}
	out.WriteString(newBlock)
	if !strings.HasSuffix(newBlock, "\n") {
		out.WriteByte('\n')
	}
	for i := end; i < len(lines); i++ {
		out.WriteString(lines[i])
		if i != len(lines)-1 {
			out.WriteByte('\n')
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(out.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func seedSuricataYAML(dockerFn func(args ...string) (string, error)) error {
	path := filepath.Join(global.GVA_CONFIG.Suricata.LibDir, suricataYAMLName)
	if st, err := os.Stat(path); err == nil && st.Size() > 1000 {
		return nil
	}
	_ = os.MkdirAll(global.GVA_CONFIG.Suricata.LibDir, 0o755)
	_, _ = dockerFn("rm", "-f", "suricata-seed-yaml")
	_, err := dockerFn("run", "--rm",
		"--name", "suricata-seed-yaml",
		"-v", global.GVA_CONFIG.Suricata.LibDir+":/out:z",
		"--entrypoint", "sh",
		global.GVA_CONFIG.Suricata.Image,
		"-c", "cp /etc/suricata/suricata.yaml /out/suricata.yaml",
	)
	return err
}
