// Package historyfile keeps the engine's counts between runs in a file. It is the one home for that file's format,
// so the engine only holds counts and never learns where or how they are stored.
package historyfile

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/dequejosie/factory-stations/internal/atomicfile"
	"github.com/dequejosie/factory-stations/internal/engine"
)

// Saved is everything the history file holds: the counts, and the fingerprint of the config that produced them.
type Saved struct {
	ConfigFingerprint string         `json:"configFingerprint"`
	Counts            engine.History `json:"counts"`
}

// ConfigChanged is true when tickets have already run under a different config.
// An empty history, or an older file that stored no fingerprint, accepts any config.
func (s Saved) ConfigChanged(fingerprint string) bool {
	return len(s.Counts) > 0 && s.ConfigFingerprint != "" && s.ConfigFingerprint != fingerprint
}

// Load reads the history file. A missing file means nothing has run yet, so it is empty.
func Load(path string) (Saved, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Saved{Counts: engine.History{}}, nil
	}
	if err != nil {
		return Saved{}, err
	}
	var saved Saved
	if err := json.Unmarshal(data, &saved); err != nil {
		return Saved{}, err
	}
	if saved.Counts == nil && saved.ConfigFingerprint == "" {
		return loadOlderFile(data)
	}
	if saved.Counts == nil {
		saved.Counts = engine.History{}
	}
	return saved, nil
}

// loadOlderFile reads the first file format, which held only the counts.
func loadOlderFile(data []byte) (Saved, error) {
	counts := engine.History{}
	if err := json.Unmarshal(data, &counts); err != nil {
		return Saved{}, err
	}
	return Saved{Counts: counts}, nil
}

func (s Saved) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(data, '\n'))
}
