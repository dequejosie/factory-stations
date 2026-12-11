package engine

import (
	"fmt"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
)

// Scope is this factory's part of a board that several factories may share. The zero Scope takes every ticket.
type Scope struct {
	// Factory limits the engine to tickets that carry this factory name. Empty takes every ticket.
	Factory string
	// IntakeColumn is where a ticket with no stage enters the first stage. Empty means the first stage's column.
	IntakeColumn string
}

func (s Scope) Owns(ticket board.Ticket) bool {
	return s.Factory == "" || ticket.Factory == s.Factory
}

type placedTicket struct {
	board.Ticket
	stage config.Stage
	// noStage says why the ticket has no stage. It is empty when stage is set.
	noStage string
}

// place is the one lookup Dispatch and Plan share, so a dry run sees the same tickets in the same stages as a real run.
func (s Scope) place(stages []config.Stage, tickets []board.Ticket) []placedTicket {
	var placed []placedTicket
	for _, ticket := range tickets {
		if !s.Owns(ticket) {
			continue
		}
		stage, noStage := s.stageOf(stages, ticket)
		placed = append(placed, placedTicket{Ticket: ticket, stage: stage, noStage: noStage})
	}
	return placed
}

// stageOf trusts the ticket's Stage over its column, because stages may share a column.
func (s Scope) stageOf(stages []config.Stage, ticket board.Ticket) (stage config.Stage, noStage string) {
	if ticket.Stage != "" {
		if named, found := stageNamed(stages, ticket.Stage); found {
			return named, ""
		}
		return config.Stage{}, fmt.Sprintf("no stage is named %q", ticket.Stage)
	}
	if ticket.Column == s.intakeColumn(stages) {
		return stages[0], ""
	}
	inColumn := stagesInColumn(stages, ticket.Column)
	switch len(inColumn) {
	case 1:
		return inColumn[0], ""
	case 0:
		return config.Stage{}, fmt.Sprintf("no stage uses column %q", ticket.Column)
	default:
		return config.Stage{}, fmt.Sprintf("the ticket has no stage, and several stages use column %q", ticket.Column)
	}
}

func (s Scope) intakeColumn(stages []config.Stage) string {
	if s.IntakeColumn != "" {
		return s.IntakeColumn
	}
	return stages[0].Column
}
