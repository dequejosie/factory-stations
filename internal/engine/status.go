package engine

import (
	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
)

// StatusWord is the one-word answer to "what happens to this ticket next".
type StatusWord string

const (
	StatusQueued  StatusWord = "queued"
	StatusWaiting StatusWord = "waiting"
	StatusStuck   StatusWord = "stuck"
	StatusDone    StatusWord = "done"
)

type TicketStatus struct {
	TicketID string
	// StageID is the stage the engine found for the ticket. It is empty when it found none.
	StageID string
	// Column is where the board shows the ticket, which may be a column several stages share.
	Column string
	Status StatusWord
	Reason string
}

func (s TicketStatus) String() string {
	return s.TicketID + " " + string(s.Status) + ": " + s.Reason
}

// Status gives each of this factory's tickets its status. Like Plan, it takes no Runner and no Board,
// so it cannot run or move anything, and it reads the same next step Plan does.
func Status(stages []config.Stage, scope Scope, tickets []board.Ticket, history History) []TicketStatus {
	placed := scope.place(stages, tickets)
	statuses := make([]TicketStatus, 0, len(placed))
	for _, ticket := range placed {
		statuses = append(statuses, statusOf(ticket, foresee(stages, ticket, history)))
	}
	return statuses
}

func statusOf(placed placedTicket, next nextStep) TicketStatus {
	status := TicketStatus{TicketID: placed.ID, StageID: placed.stage.ID, Column: placed.Column}
	switch next.kind {
	case stepNoStage:
		status.Status, status.Reason = StatusStuck, placed.noStage
	case stepWait:
		status.Status, status.Reason = StatusWaiting, "waits for a person in "+placed.stage.ID
	case stepFinish:
		status.Status, status.Reason = StatusDone, "finished"
	case stepRun:
		status.Status, status.Reason = StatusQueued, "would run stage "+placed.stage.ID
	case stepDecide:
		status.Status, status.Reason = StatusQueued, next.decision.whatHappens()
		if next.decision.To == "" {
			status.Status = StatusStuck
		}
	}
	return status
}
