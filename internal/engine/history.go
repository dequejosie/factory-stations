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
}

// History holds the counts for each ticket and stage: ticket id, then stage id.
type History map[string]map[string]Counts

// LoadHistory reads saved counts. A missing file means nothing has run yet, so the history is empty.
func LoadHistory(path string) (History, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return History{}, nil
	}
	if err != nil {
		return nil, err
	}
	history := History{}
	if err := json.Unmarshal(data, &history); err != nil {
		return nil, err
	}
	return history, nil
}

func (h History) Save(path string) error {
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(data, '\n'))
}

func (h History) record(ticketID, stageID string, failed bool) Counts {
	counts := h[ticketID][stageID]
	counts.Attempts++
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
// and gives every stage of the ticket its failed tries back, because the person has stepped in to fix what was failing.
func (h History) recordPersonDecision(ticketID, stageID string) Counts {
	counts := h.record(ticketID, stageID, false)
	h.forgetFailures(ticketID)
	return counts
}

func (h History) forgetFailures(ticketID string) {
	for stageID, counts := range h[ticketID] {
		counts.FailuresInARow = 0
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
