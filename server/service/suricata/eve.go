package suricata

import (
	"bufio"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
)

// ReadAlerts tails eve.json and returns newest alert events first.
func ReadAlerts(logDir string, limit int, st *Store) ([]suricataModel.Alert, error) {
	path := filepath.Join(logDir, "eve.json")
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []suricataModel.Alert{}, nil
		}
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	const window = 800_000
	if info.Size() > window {
		if _, err := f.Seek(info.Size()-window, io.SeekStart); err == nil {
			br := bufio.NewReader(f)
			_, _ = br.ReadString('\n')
			return scanAlerts(br, limit, st)
		}
	}
	return scanAlerts(bufio.NewReader(f), limit, st)
}

func scanAlerts(r *bufio.Reader, limit int, st *Store) ([]suricataModel.Alert, error) {
	var all []suricataModel.Alert
	triage := map[string]TriageRecord{}
	if st != nil {
		triage = st.AllTriage()
	}
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 0 {
			if !bytesHasAlert(line) {
				if err == io.EOF {
					break
				}
				continue
			}
			var raw map[string]any
			if json.Unmarshal(line, &raw) != nil {
				if err == io.EOF {
					break
				}
				continue
			}
			if raw["event_type"] != "alert" {
				if err == io.EOF {
					break
				}
				continue
			}
			a := normalizeAlert(raw)
			if rec, ok := triage[a.ID]; ok {
				a.Action = rec.Action
				a.Note = rec.Note
			} else {
				a.Action = "open"
			}
			all = append(all, a)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return all, err
		}
	}
	if limit <= 0 || limit > len(all) {
		limit = len(all)
	}
	start := len(all) - limit
	if start < 0 {
		start = 0
	}
	chunk := all[start:]
	// newest first
	for i, j := 0, len(chunk)-1; i < j; i, j = i+1, j-1 {
		chunk[i], chunk[j] = chunk[j], chunk[i]
	}
	return chunk, nil
}

func bytesHasAlert(b []byte) bool {
	s := string(b)
	return strings.Contains(s, `"event_type":"alert"`) || strings.Contains(s, `"event_type": "alert"`)
}

func normalizeAlert(raw map[string]any) suricataModel.Alert {
	alert, _ := raw["alert"].(map[string]any)
	a := suricataModel.Alert{
		Time:      asString(raw["timestamp"]),
		Src:       asString(raw["src_ip"]),
		Sport:     raw["src_port"],
		Dst:       asString(raw["dest_ip"]),
		Dport:     raw["dest_port"],
		Proto:     asString(raw["proto"]),
		Signature: asString(alert["signature"]),
		Severity:  asInt(alert["severity"]),
		Category:  asString(alert["category"]),
		SID:       asInt(alert["signature_id"]),
	}
	sum := sha1.Sum([]byte(fmt.Sprintf("%s|%s|%v|%s|%v|%d|%s", a.Time, a.Src, a.Sport, a.Dst, a.Dport, a.SID, a.Signature)))
	a.ID = hex.EncodeToString(sum[:8])
	return a
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%.0f", t)
	case nil:
		return ""
	default:
		return fmt.Sprint(t)
	}
}

func asInt(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case json.Number:
		n, _ := t.Int64()
		return int(n)
	default:
		return 0
	}
}
