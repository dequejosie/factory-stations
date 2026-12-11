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
	next := foresee(stages, placed, history)
	if next.kind == stepNoStage {
		return PlannedTicket{
			Heading: fmt.Sprintf("%s in %q", ticket.ID, ticket.Column),
			Details: []string{placed.noStage},
		}
	}
	planned := PlannedTicket{Heading: fmt.Sprintf("%s in %q (stage %s, %s)", ticket.ID, ticket.Column, stage.ID, stage.Kind)}
	switch next.kind {
	case stepWait:
		planned.Details = []string{"waits for a person"}
	case stepFinish:
		planned.Details = []string{"finished"}
	case stepDecide:
		planned.Details = []string{next.decision.String()}
	case stepRun:
		planned.Details = plannedRun(stages, stage)
	}
	return planned
}

type stepKind int

const (
	stepNoStage stepKind = iota
	stepWait
	stepFinish
	stepRun
	stepDecide
)

// nextStep is what the next dispatch would do with one ticket. decision is set only for stepDecide.
type nextStep struct {
	kind     stepKind
	decision Decision
}

// foresee works out the next step from the saved counts without running or moving anything.
// Plan and Status both read it, so the dry run and the status never disagree.
// A person's outcome and a reached attempt limit need no run, so for those it gives the one real decision.
func foresee(stages []config.Stage, placed placedTicket, history History) nextStep {
	if placed.noStage != "" {
		return nextStep{kind: stepNoStage}
	}
	ticket, stage := placed.Ticket, placed.stage
	switch role, _ := stage.Role(); role {
	case config.WaitsForPerson:
		if ticket.Outcome == "" {
			return nextStep{kind: stepWait}
		}
		counts := history.clone().recordPersonDecision(ticket.ID, stage.ID)
		return nextStep{kind: stepDecide, decision: decide(stages, ticket, stage, Result{Outcome: ticket.Outcome}, nil, counts)}
	case config.Finishes:
		return nextStep{kind: stepFinish}
	default:
		counts := history[ticket.ID][stage.ID]
		if limitErr := attemptLimitReached(stage, counts); limitErr != nil {
			return nextStep{kind: stepDecide, decision: decide(stages, ticket, stage, Result{}, limitErr, counts)}
		}
		return nextStep{kind: stepRun}
	}
}

func plannedRun(stages []config.Stage, stage config.Stage) []string {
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
