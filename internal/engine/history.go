package engine

type Counts struct {
	Attempts       int `json:"attempts"`
	FailuresInARow int `json:"failuresInARow"`
	// RunsSincePerson counts runs of the stage since a person last decided for the ticket. The attempt limit reads it.
	RunsSincePerson int `json:"runsSincePerson"`
}

// History holds the counts for each ticket and stage: ticket id, then stage id.
type History map[string]map[string]Counts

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
