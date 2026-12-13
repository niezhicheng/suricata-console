package suricata

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/niezhicheng/suricata-console/server/global"
	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
)

var (
	reSID       = regexp.MustCompile(`(?i)\bsid\s*:\s*(\d+)\s*;`)
	reMsg       = regexp.MustCompile(`(?i)\bmsg\s*:\s*"([^"]*)"`)
	reClasstype = regexp.MustCompile(`(?i)\bclasstype\s*:\s*([^;]+)\s*;`)
	reAction    = regexp.MustCompile(`^(alert|drop|reject|pass)\b`)
)

// ListRules pages through suricata.rules with optional keyword filter.
func ListRules(query string, page, pageSize int, enabledOnly *bool) (suricataModel.RuleListResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}
	path := filepath.Join(global.GVA_CONFIG.Suricata.LibDir, "rules", "suricata.rules")
	disabled := GetStore().DisabledSIDs()
	out := suricataModel.RuleListResult{
		Page:     page,
		PageSize: pageSize,
		Disabled: len(disabled),
		Items:    []suricataModel.RuleItem{},
	}

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return out, err
	}
	defer f.Close()

	query = strings.ToLower(strings.TrimSpace(query))
	matched := make([]suricataModel.RuleItem, 0, pageSize)
	sc := bufio.NewScanner(f)
	buf := make([]byte, 0, 1024*1024)
	sc.Buffer(buf, 2*1024*1024)

	skip := (page - 1) * pageSize
	total := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		item, ok := parseRuleLine(line)
		if !ok {
			continue
		}
		if _, off := disabled[item.SID]; off {
			item.Enabled = false
		} else {
			item.Enabled = !strings.HasPrefix(line, "#")
		}
		if enabledOnly != nil {
			if *enabledOnly && !item.Enabled {
				continue
			}
			if !*enabledOnly && item.Enabled {
				continue
			}
		}
		if query != "" {
			hay := strings.ToLower(fmt.Sprintf("%d %s %s %s", item.SID, item.Msg, item.Classtype, item.Action))
			if !strings.Contains(hay, query) {
				continue
			}
		}
		total++
		if total <= skip {
			continue
		}
		if len(matched) < pageSize {
			matched = append(matched, item)
		}
	}
	if err := sc.Err(); err != nil {
		return out, err
	}
	out.Total = total
	out.Items = matched
	return out, nil
}

func parseRuleLine(line string) (suricataModel.RuleItem, bool) {
	raw := line
	trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "#"))
	if trimmed == "" {
		return suricataModel.RuleItem{}, false
	}
	m := reSID.FindStringSubmatch(trimmed)
	if len(m) < 2 {
		return suricataModel.RuleItem{}, false
	}
	sid, _ := strconv.Atoi(m[1])
	item := suricataModel.RuleItem{
		SID:    sid,
		Action: "alert",
		Raw:    raw,
	}
	if am := reAction.FindStringSubmatch(trimmed); len(am) > 1 {
		item.Action = am[1]
	}
	if mm := reMsg.FindStringSubmatch(trimmed); len(mm) > 1 {
		item.Msg = mm[1]
	}
	if cm := reClasstype.FindStringSubmatch(trimmed); len(cm) > 1 {
		item.Classtype = strings.TrimSpace(cm[1])
	}
	return item, true
}

// ToggleRule enables/disables a SID via threshold suppress + optional reload.
func ToggleRule(sid int, enabled bool) error {
	if sid <= 0 {
		return fmt.Errorf("无效 SID")
	}
	if err := GetStore().SetSIDDisabled(sid, !enabled); err != nil {
		return err
	}
	if err := writeThresholdFile(GetStore().DisabledSIDs()); err != nil {
		return err
	}
	return GetManager().ReloadRules()
}

func writeThresholdFile(disabled map[int]bool) error {
	dir := global.GVA_CONFIG.Suricata.LibDir
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, "threshold.config")
	var b strings.Builder
	b.WriteString("# managed by suricata-console\n")
	sids := make([]int, 0, len(disabled))
	for sid, off := range disabled {
		if off {
			sids = append(sids, sid)
		}
	}
	// stable-ish order
	for i := 0; i < len(sids); i++ {
		for j := i + 1; j < len(sids); j++ {
			if sids[j] < sids[i] {
				sids[i], sids[j] = sids[j], sids[i]
			}
		}
	}
	for _, sid := range sids {
		b.WriteString(fmt.Sprintf("suppress gen_id 1, sig_id %d\n", sid))
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// EnsureThresholdFile writes current disabled SIDs before engine start.
func EnsureThresholdFile() error {
	return writeThresholdFile(GetStore().DisabledSIDs())
}
