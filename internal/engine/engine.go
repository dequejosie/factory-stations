// Package engine picks the next stage for each ticket. It never learns what a stage does:
// a Runner runs the stage, and only the engine moves tickets on the board.
package engine

import (
	"fmt"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/expr"
)

const failedOutcome = "failed"

type Result struct {
	Outcome string   `json:"outcome"`
	Reason  string   `json:"reason"`
	Links   []string `json:"links"`
	Cost    float64  `json:"cost"`
}

type Runner interface {
	Run(stage config.Stage, ticketID string) (Result, error)
}

type RunnerFunc func(stage config.Stage, ticketID string) (Result, error)

func (f RunnerFunc) Run(stage config.Stage, ticketID string) (Result, error) {
	return f(stage, ticketID)
}

// Decision is what one dispatch did with one ticket. An empty To means the ticket was not moved, and Reason says why.
type Decision struct {
	TicketID string
	From     string
	To       string
	Outcome  string
	Reason   string
}

type runKey struct {
	ticketID string
	stageID  string
}

type runCounts struct {
	attempts       int
	failuresInARow int
}

type Engine struct {
	stages []config.Stage
	board  board.Board
	runner Runner
	counts map[runKey]runCounts
}

func New(stages []config.Stage, b board.Board, runner Runner) *Engine {
	return &Engine{stages: stages, board: b, runner: runner, counts: map[runKey]runCounts{}}
}

func (e *Engine) Dispatch() []Decision {
	var decisions []Decision
	for _, ticket := range e.board.Tickets() {
		stage, found := stageInColumn(e.stages, ticket.Column)
		if !found {
			decisions = append(decisions, Decision{TicketID: ticket.ID, Reason: fmt.Sprintf("no stage uses column %q", ticket.Column)})
			continue
		}
		switch role, _ := stage.Role(); role {
		case config.RunsByItself:
			decisions = append(decisions, e.runStage(ticket, stage))
		case config.WaitsForPerson:
			if ticket.Outcome != "" {
				decisions = append(decisions, e.resumeAfterPerson(ticket, stage))
			}
		}
	}
	return decisions
}

func (e *Engine) runStage(ticket board.Ticket, stage config.Stage) Decision {
	result, runErr := e.runner.Run(stage, ticket.ID)
	counts := e.recordRun(runKey{ticket.ID, stage.ID}, runErr != nil || result.Outcome == failedOutcome)
	return e.route(ticket, stage, result, runErr, counts)
}

// resumeAfterPerson treats a person's outcome like a stage result. It also gives every stage of the ticket
// its failed tries back, because the person has stepped in to fix what was failing.
func (e *Engine) resumeAfterPerson(ticket board.Ticket, stage config.Stage) Decision {
	counts := e.recordRun(runKey{ticket.ID, stage.ID}, false)
	e.forgetFailures(ticket.ID)
	return e.route(ticket, stage, Result{Outcome: ticket.Outcome}, nil, counts)
}

func (e *Engine) route(ticket board.Ticket, stage config.Stage, result Result, runErr error, counts runCounts) Decision {
	target, reason := chooseTarget(stage, result, runErr, counts)
	decision := Decision{TicketID: ticket.ID, From: stage.ID, Outcome: result.Outcome, Reason: reason}

	targetStage, found := stageByID(e.stages, target)
	if !found {
		if target != "" {
			decision.Reason = fmt.Sprintf("unknown stage %q", target)
		}
		return decision
	}
	e.board.Move(ticket.ID, targetStage.Column)
	decision.To = targetStage.ID
	return decision
}

func (e *Engine) forgetFailures(ticketID string) {
	for key, counts := range e.counts {
		if key.ticketID == ticketID {
			counts.failuresInARow = 0
			e.counts[key] = counts
		}
	}
}

func (e *Engine) recordRun(key runKey, failed bool) runCounts {
	counts := e.counts[key]
	counts.attempts++
	if failed {
		counts.failuresInARow++
	} else {
		counts.failuresInARow = 0
	}
	e.counts[key] = counts
	return counts
}

// chooseTarget returns the stage to move to, or "" with a reason when the ticket must stay put.
// The reason is also set when the target is the onError stage, so a person can see why.
func chooseTarget(stage config.Stage, result Result, runErr error, counts runCounts) (target, reason string) {
	if runErr != nil {
		return onErrorTarget(stage, runErr.Error())
	}
	env := expr.Env{Outcome: result.Outcome, Attempts: counts.attempts, FailuresInARow: counts.failuresInARow}
	for _, transition := range stage.Transitions {
		condition, err := expr.Parse(transition.When)
		if err != nil {
			return onErrorTarget(stage, fmt.Sprintf("invalid condition %q: %v", transition.When, err))
		}
		if condition.Eval(env) {
			return transition.To, ""
		}
	}
	return onErrorTarget(stage, fmt.Sprintf("no transition matches outcome %q", result.Outcome))
}

func onErrorTarget(stage config.Stage, reason string) (target, why string) {
	if stage.OnError == "" {
		return "", reason + " (stage has no onError, so the ticket stays)"
	}
	return stage.OnError, reason
}

func stageInColumn(stages []config.Stage, column string) (config.Stage, bool) {
	for _, stage := range stages {
		if stage.Column == column {
			return stage, true
		}
	}
	return config.Stage{}, false
}

func stageByID(stages []config.Stage, id string) (config.Stage, bool) {
	for _, stage := range stages {
		if stage.ID == id {
			return stage, true
		}
	}
	return config.Stage{}, false
}
