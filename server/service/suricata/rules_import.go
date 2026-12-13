package suricata

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/niezhicheng/suricata-console/server/global"
	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
)

var safeImportName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

func importsDir() string {
	return filepath.Join(global.GVA_CONFIG.Suricata.LibDir, "rules", "imports")
}

func localRulesPath() string {
	return filepath.Join(global.GVA_CONFIG.Suricata.LibDir, "rules", "console-local.rules")
}

func normalizeImportName(name string) (string, error) {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(name, ".rules")
	if name == "" {
		name = "import-" + time.Now().Format("20060102-150405")
	}
	if !safeImportName.MatchString(name) {
		return "", fmt.Errorf("规则名只能用字母数字._-")
	}
	return name, nil
}

// ListImportedRules returns dynamically imported rule files.
func ListImportedRules() ([]suricataModel.ImportedRuleFile, error) {
	dir := importsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []suricataModel.ImportedRuleFile{}, nil
		}
		return nil, err
	}
	out := make([]suricataModel.ImportedRuleFile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".rules") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		path := filepath.Join(dir, e.Name())
		out = append(out, suricataModel.ImportedRuleFile{
			Name:      strings.TrimSuffix(e.Name(), ".rules"),
			SizeBytes: info.Size(),
			UpdatedAt: info.ModTime().Format(time.RFC3339),
			Lines:     countNonEmptyLines(path),
		})
	}
	return out, nil
}

func countNonEmptyLines(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	buf := make([]byte, 0, 1024*64)
	sc.Buffer(buf, 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		n++
	}
	return n
}

// ImportRulesContent saves a named ruleset and rebuilds console-local.rules.
func ImportRulesContent(name, content string) (suricataModel.ImportedRuleFile, error) {
	name, err := normalizeImportName(name)
	if err != nil {
		return suricataModel.ImportedRuleFile{}, err
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return suricataModel.ImportedRuleFile{}, fmt.Errorf("规则内容为空")
	}
	if !strings.Contains(strings.ToLower(content), "sid:") {
		return suricataModel.ImportedRuleFile{}, fmt.Errorf("内容不像 Suricata 规则（未发现 sid）")
	}
	if err := os.MkdirAll(importsDir(), 0o755); err != nil {
		return suricataModel.ImportedRuleFile{}, err
	}
	path := filepath.Join(importsDir(), name+".rules")
	header := fmt.Sprintf("# imported by suricata-console at %s\n", time.Now().Format(time.RFC3339))
	if err := os.WriteFile(path, []byte(header+content+"\n"), 0o644); err != nil {
		return suricataModel.ImportedRuleFile{}, err
	}
	if err := rebuildLocalRules(); err != nil {
		return suricataModel.ImportedRuleFile{}, err
	}
	if err := ensureLocalRulesInConfig(); err != nil {
		return suricataModel.ImportedRuleFile{}, err
	}
	_ = GetManager().ReloadRules()
	st, _ := os.Stat(path)
	size := int64(0)
	mod := time.Now()
	if st != nil {
		size = st.Size()
		mod = st.ModTime()
	}
	return suricataModel.ImportedRuleFile{
		Name:      name,
		SizeBytes: size,
		UpdatedAt: mod.Format(time.RFC3339),
		Lines:     countNonEmptyLines(path),
	}, nil
}

// ImportRulesURL downloads rules from url and imports.
func ImportRulesURL(name, rawURL string) (suricataModel.ImportedRuleFile, error) {
	rawURL = strings.TrimSpace(rawURL)
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		return suricataModel.ImportedRuleFile{}, fmt.Errorf("只支持 http/https 规则地址")
	}
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get(rawURL)
	if err != nil {
		return suricataModel.ImportedRuleFile{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return suricataModel.ImportedRuleFile{}, fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return suricataModel.ImportedRuleFile{}, err
	}
	if name == "" {
		base := filepath.Base(strings.Split(rawURL, "?")[0])
		name = strings.TrimSuffix(base, ".rules")
	}
	return ImportRulesContent(name, string(b))
}

// DeleteImportedRules removes one imported ruleset.
func DeleteImportedRules(name string) error {
	name, err := normalizeImportName(name)
	if err != nil {
		return err
	}
	path := filepath.Join(importsDir(), name+".rules")
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := rebuildLocalRules(); err != nil {
		return err
	}
	return GetManager().ReloadRules()
}

func rebuildLocalRules() error {
	dir := importsDir()
	_ = os.MkdirAll(filepath.Join(global.GVA_CONFIG.Suricata.LibDir, "rules"), 0o755)
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var b strings.Builder
	b.WriteString("# managed by suricata-console — do not edit manually\n")
	if err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".rules") {
				continue
			}
			path := filepath.Join(dir, e.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			b.WriteString("\n# ---- " + e.Name() + " ----\n")
			b.Write(data)
			if !strings.HasSuffix(string(data), "\n") {
				b.WriteByte('\n')
			}
		}
	}
	tmp := localRulesPath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, localRulesPath())
}

func ensureLocalRulesInConfig() error {
	yamlPath := filepath.Join(global.GVA_CONFIG.Suricata.LibDir, suricataYAMLName)
	b, err := os.ReadFile(yamlPath)
	if err != nil {
		return nil
	}
	text := string(b)
	if strings.Contains(text, "console-local.rules") {
		return nil
	}
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines)+3)
	injected := false
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		out = append(out, line)
		if injected {
			continue
		}
		trim := strings.TrimSpace(line)
		if trim != "rule-files:" && !strings.HasPrefix(trim, "rule-files:") {
			continue
		}
		// peek following list items; inject after the block header / first items
		j := i + 1
		for j < len(lines) {
			next := lines[j]
			nt := strings.TrimSpace(next)
			if nt == "" || strings.HasPrefix(nt, "#") || strings.HasPrefix(nt, "-") {
				out = append(out, next)
				j++
				if strings.HasPrefix(nt, "-") {
					// inject once after first rule file entry
					out = append(out, "  - console-local.rules")
					injected = true
					i = j - 1
					break
				}
				continue
			}
			break
		}
		if !injected {
			out = append(out, "  - console-local.rules")
			injected = true
			i = j - 1
		}
	}
	if !injected {
		out = append(out, "", "# suricata-console local imports", "rule-files:", "  - suricata.rules", "  - console-local.rules")
	}
	tmp := yamlPath + ".tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(out, "\n")), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, yamlPath)
}
