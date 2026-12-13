package suricata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// TriageRecord is analyst judgment for one alert id.
type TriageRecord struct {
	Action string `json:"action"`
	Note   string `json:"note"`
}

// Store persists lightweight console state as JSON files.
type Store struct {
	mu       sync.RWMutex
	dir      string
	triage   map[string]TriageRecord
	state    map[string]any
	disabled map[int]bool
}

// Open creates or loads a store under dir.
func OpenStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{
		dir:      dir,
		triage:   map[string]TriageRecord{},
		state:    map[string]any{},
		disabled: map[int]bool{},
	}
	_ = s.loadJSON("triage.json", &s.triage)
	_ = s.loadJSON("state.json", &s.state)
	_ = s.loadDisabled()
	if s.triage == nil {
		s.triage = map[string]TriageRecord{}
	}
	if s.state == nil {
		s.state = map[string]any{}
	}
	if s.disabled == nil {
		s.disabled = map[int]bool{}
	}
	return s, nil
}

func (s *Store) loadDisabled() error {
	type fileShape struct {
		SIDs []int `json:"sids"`
	}
	var raw fileShape
	if err := s.loadJSON("disabled_sids.json", &raw); err != nil {
		return err
	}
	s.disabled = map[int]bool{}
	for _, sid := range raw.SIDs {
		s.disabled[sid] = true
	}
	return nil
}

func (s *Store) saveDisabled() error {
	sids := make([]int, 0, len(s.disabled))
	for sid, off := range s.disabled {
		if off {
			sids = append(sids, sid)
		}
	}
	return s.saveJSON("disabled_sids.json", map[string]any{"sids": sids})
}

// DisabledSIDs returns a copy of disabled SID map.
func (s *Store) DisabledSIDs() map[int]bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[int]bool, len(s.disabled))
	for k, v := range s.disabled {
		out[k] = v
	}
	return out
}

// SetSIDDisabled marks a SID as disabled or restores it.
func (s *Store) SetSIDDisabled(sid int, disabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if disabled {
		s.disabled[sid] = true
	} else {
		delete(s.disabled, sid)
	}
	return s.saveDisabled()
}

func (s *Store) loadJSON(name string, dest any) error {
	b, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(b, dest)
}

func (s *Store) saveJSON(name string, src any) error {
	b, err := json.MarshalIndent(src, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.dir, name+".tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(s.dir, name))
}

// GetTriage returns judgment for an alert id.
func (s *Store) GetTriage(id string) (TriageRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.triage[id]
	return v, ok
}

// SetTriage stores judgment for an alert id.
func (s *Store) SetTriage(id string, rec TriageRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.triage[id] = rec
	return s.saveJSON("triage.json", s.triage)
}

// AllTriage returns a copy of triage map.
func (s *Store) AllTriage() map[string]TriageRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]TriageRecord, len(s.triage))
	for k, v := range s.triage {
		out[k] = v
	}
	return out
}

// GetState returns console state blob.
func (s *Store) GetState() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]any, len(s.state))
	for k, v := range s.state {
		out[k] = v
	}
	return out
}

// PatchState merges keys into console state.
func (s *Store) PatchState(patch map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range patch {
		s.state[k] = v
	}
	return s.saveJSON("state.json", s.state)
}
