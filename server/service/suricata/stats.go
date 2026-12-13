package suricata

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/niezhicheng/suricata-console/server/global"
	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
)

// BuildOverview aggregates recent eve alerts into dashboard stats.
func BuildOverview(st *Store) (suricataModel.OverviewStats, error) {
	status, _ := GetManager().Status(context.Background())
	out := suricataModel.OverviewStats{
		Phase:     status.Phase,
		Container: status.Container,
		Mode:      status.Mode,
		RulesNote: status.RulesNote,
		Iface:     status.Iface,
		HomeNet:   status.HomeNet,
		Timeline:  make([]suricataModel.TrafficPoint, 0, 24),
		TopRules:  []suricataModel.TopSignature{},
	}

	alerts, err := ReadAlerts(global.GVA_CONFIG.Suricata.LogDir, 2000, st)
	if err != nil {
		return out, err
	}

	hourBuckets := map[string]int{}
	sigCount := map[string]*suricataModel.TopSignature{}
	now := time.Now().UTC()
	for i := 23; i >= 0; i-- {
		key := now.Add(-time.Duration(i) * time.Hour).Format("01-02 15:00")
		hourBuckets[key] = 0
	}

	for _, a := range alerts {
		out.Total++
		switch a.Action {
		case "fp":
			out.FP++
		case "handled":
			out.Handled++
		default:
			out.Open++
		}
		switch a.Severity {
		case 1:
			out.High++
		case 2:
			out.Medium++
		default:
			out.Low++
		}
		if t, ok := parseEveTime(a.Time); ok {
			key := t.UTC().Truncate(time.Hour).Format("01-02 15:00")
			if _, exists := hourBuckets[key]; exists {
				hourBuckets[key]++
			}
		}
		sigKey := a.Signature
		if sigKey == "" {
			sigKey = "unknown"
		}
		if cur, ok := sigCount[sigKey]; ok {
			cur.Count++
		} else {
			sigCount[sigKey] = &suricataModel.TopSignature{
				SID:       a.SID,
				Signature: sigKey,
				Count:     1,
			}
		}
	}

	keys := make([]string, 0, len(hourBuckets))
	for k := range hourBuckets {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		out.Timeline = append(out.Timeline, suricataModel.TrafficPoint{Time: k, Alerts: hourBuckets[k]})
	}

	tops := make([]suricataModel.TopSignature, 0, len(sigCount))
	for _, v := range sigCount {
		tops = append(tops, *v)
	}
	sort.Slice(tops, func(i, j int) bool { return tops[i].Count > tops[j].Count })
	if len(tops) > 8 {
		tops = tops[:8]
	}
	out.TopRules = tops
	return out, nil
}

func parseEveTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999-0700",
		"2006-01-02T15:04:05.999999+0000",
		"2006-01-02T15:04:05-0700",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// CountEveEvents is a lightweight eve line counter (alerts only window).
func CountEveEvents(logDir string) (int, error) {
	path := filepath.Join(logDir, "eve.json")
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	const window = 800_000
	if info.Size() > window {
		if _, err := f.Seek(info.Size()-window, io.SeekStart); err == nil {
			br := bufio.NewReader(f)
			_, _ = br.ReadString('\n')
			return countAlertLines(br)
		}
	}
	return countAlertLines(bufio.NewReader(f))
}

func countAlertLines(r *bufio.Reader) (int, error) {
	n := 0
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 0 && bytesHasAlert(line) {
			var raw map[string]any
			if json.Unmarshal(line, &raw) == nil && raw["event_type"] == "alert" {
				n++
			}
		}
		if err == io.EOF {
			return n, nil
		}
		if err != nil {
			return n, err
		}
	}
}
