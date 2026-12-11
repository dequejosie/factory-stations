package engine

import (
	"fmt"
	"strings"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
)

type PlannedTicket struct {
	Heading string
	Details []string
}

type DryRun []PlannedTicket

func (d DryRun) String() string {
	var out strings.Builder
	for _, planned := range d {
		fmt.Fprintln(&out, planned.Heading)
		for _, detail := range planned.Details {
			fmt.Fprintf(&out, "  %s\n", detail)
		}
	}
	return out.String()
}

// Plan describes what a dispatch would do. It takes no Runner and no Board, so it cannot run or move anything.
// The real outcome is only known after a stage runs, so each possible move is listed.
func Plan(stages []config.Stage, scope Scope, tickets []board.Ticket, history History) DryRun {
	placed := scope.place(stages, tickets)
	plan := make(DryRun, 0, len(placed))
	for _, ticket := range placed {
		plan = append(plan, planTicket(stages, ticket, history))
	}
	return plan
}

func planTicket(stages []config.Stage, placed placedTicket, history History) PlannedTicket {
	ticket, stage := placed.Ticket, placed.stage
	if placed.noStage != "" {
		return PlannedTicket{
			Heading: fmt.Sprintf("%s in %q", ticket.ID, ticket.Column),
			Details: []string{placed.noStage},
		}
	}
	planned := PlannedTicket{Heading: fmt.Sprintf("%s in %q (stage %s, %s)", ticket.ID, ticket.Column, stage.ID, stage.Kind)}
	switch role, _ := stage.Role(); role {
	case config.WaitsForPerson:
		planned.Details = plannedWait(stages, ticket, stage, history)
	case config.Finishes:
		planned.Details = []string{"finished"}
	default:
		planned.Details = plannedRun(stages, ticket, stage, history)
	}
	return planned
}

// A person's outcome needs no run, so the dry run can give the one real answer, in the line Dispatch reports.
func plannedWait(stages []config.Stage, ticket board.Ticket, stage config.Stage, history History) []string {
	if ticket.Outcome == "" {
		return []string{"waits for a person"}
	}
	counts := history.clone().recordPersonDecision(ticket.ID, stage.ID)
	decision := decide(stages, ticket, stage, Result{Outcome: ticket.Outcome}, nil, counts)
	return []string{decision.String()}
}

func plannedRun(stages []config.Stage, ticket board.Ticket, stage config.Stage, history History) []string {
	counts := history[ticket.ID][stage.ID]
	if limitErr := attemptLimitReached(stage, counts); limitErr != nil {
		return []string{decide(stages, ticket, stage, Result{}, limitErr, counts).String()}
	}
	wouldRun := "would run: " + stage.Run
	if stage.Timeout != "" {
		wouldRun += " (timeout " + stage.Timeout + ")"
	}
	details := []string{wouldRun}
	for _, exit := range stage.Exits() {
		condition := "if"
		if exit.IsFallback {
			condition = "on"
		}
		details = append(details, fmt.Sprintf("%s %s -> %s", condition, exit.Label, plannedMove(stages, exit.To)))
	}
	return details
}

func plannedMove(stages []config.Stage, targetID string) string {
	if _, found := stageByID(stages, targetID); !found {
		return fmt.Sprintf("unknown stage %q", targetID)
	}
	return targetID
}
