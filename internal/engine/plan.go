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
func Plan(stages []config.Stage, tickets []board.Ticket) DryRun {
	plan := make(DryRun, 0, len(tickets))
	for _, ticket := range tickets {
		plan = append(plan, planTicket(stages, ticket))
	}
	return plan
}

func planTicket(stages []config.Stage, ticket board.Ticket) PlannedTicket {
	stage, found := stageInColumn(stages, ticket.Column)
	if !found {
		return PlannedTicket{
			Heading: fmt.Sprintf("%s in %q", ticket.ID, ticket.Column),
			Details: []string{"no stage uses this column"},
		}
	}
	planned := PlannedTicket{Heading: fmt.Sprintf("%s in %q (stage %s, %s)", ticket.ID, ticket.Column, stage.ID, stage.Kind)}
	switch role, _ := stage.Role(); role {
	case config.WaitsForPerson:
		planned.Details = plannedWait(stages, stage, ticket.Outcome)
	case config.Finishes:
		planned.Details = []string{"finished"}
	default:
		planned.Details = plannedRun(stages, stage)
	}
	return planned
}

// A person's outcome needs no run, so the dry run can give the one real answer using the same rules as Dispatch.
// Counts start as in a fresh process: this would be the stage's first decision.
func plannedWait(stages []config.Stage, stage config.Stage, outcome string) []string {
	if outcome == "" {
		return []string{"waits for a person"}
	}
	target, reason := chooseTarget(stage, Result{Outcome: outcome}, nil, runCounts{attempts: 1})
	targetStage, found := stageByID(stages, target)
	if !found {
		return []string{fmt.Sprintf("person set outcome %q -> stays: %s", outcome, reason)}
	}
	line := fmt.Sprintf("person set outcome %q -> move to %q", outcome, targetStage.Column)
	if reason != "" {
		line += " (" + reason + ")"
	}
	return []string{line}
}

func plannedRun(stages []config.Stage, stage config.Stage) []string {
	details := []string{"would run: " + stage.Run}
	for _, transition := range stage.Transitions {
		details = append(details, fmt.Sprintf("if %s -> %s", transition.When, plannedMove(stages, transition.To)))
	}
	if stage.OnError != "" {
		details = append(details, "on error -> "+plannedMove(stages, stage.OnError))
	}
	return details
}

func plannedMove(stages []config.Stage, targetID string) string {
	target, found := stageByID(stages, targetID)
	if !found {
		return fmt.Sprintf("move to unknown stage %q", targetID)
	}
	return fmt.Sprintf("move to %q", target.Column)
}
