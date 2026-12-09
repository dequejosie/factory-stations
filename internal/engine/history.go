package engine

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/dequejosie/factory-stations/internal/atomicfile"
)

type Counts struct {
	Attempts       int `json:"attempts"`
	FailuresInARow int `json:"failuresInARow"`
	// RunsSincePerson counts runs of the stage since a person last decided for the ticket. The attempt limit reads it.
	RunsSincePerson int `json:"runsSincePerson"`
}

// History holds the counts for each ticket and stage: ticket id, then stage id.
type History map[string]map[string]Counts

// Saved is everything the history file holds: the counts, and the fingerprint of the config that produced them.
type Saved struct {
	ConfigFingerprint string  `json:"configFingerprint"`
	Counts            History `json:"counts"`
}

// ConfigChanged is true when tickets have already run under a different config.
// An empty history, or an older file that stored no fingerprint, accepts any config.
func (s Saved) ConfigChanged(fingerprint string) bool {
	return len(s.Counts) > 0 && s.ConfigFingerprint != "" && s.ConfigFingerprint != fingerprint
}

// LoadSaved reads the history file. A missing file means nothing has run yet, so it is empty.
func LoadSaved(path string) (Saved, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Saved{Counts: History{}}, nil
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
		saved.Counts = History{}
	}
	return saved, nil
}

// loadOlderFile reads the first file format, which held only the counts.
func loadOlderFile(data []byte) (Saved, error) {
	counts := History{}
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

func (h History) record(ticketID, stageID string, failed bool) Counts {
	counts := h[ticketID][stageID]
	counts.Attempts++
	counts.RunsSincePerson++
	if failed {
		counts.FailuresInARow++
	} else {
		counts.FailuresInARow = 0
	}
	if h[ticketID] == nil {
		h[ticketID] = map[string]Counts{}
	}
	h[ticketID][stageID] = counts
	return counts
}

// recordPersonDecision counts a person's decision as an attempt of the human stage
// and gives every stage of the ticket its tries back, because the person has stepped in to fix what was failing.
func (h History) recordPersonDecision(ticketID, stageID string) Counts {
	counts := h.record(ticketID, stageID, false)
	h.giveTriesBack(ticketID)
	return counts
}

func (h History) giveTriesBack(ticketID string) {
	for stageID, counts := range h[ticketID] {
		counts.FailuresInARow = 0
		counts.RunsSincePerson = 0
		h[ticketID][stageID] = counts
	}
}

func (h History) clone() History {
	copied := make(History, len(h))
	for ticketID, stages := range h {
		copied[ticketID] = make(map[string]Counts, len(stages))
		for stageID, counts := range stages {
			copied[ticketID][stageID] = counts
		}
	}
	return copied
}
