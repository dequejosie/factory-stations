// Package engine picks the next stage for each ticket. It never learns what a stage does:
// a Runner runs the stage, and only the engine moves tickets on the board.
package engine

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
)

// ErrTimeout is what a Runner returns, wrapped, when it stopped a stage for running past its limit.
var ErrTimeout = errors.New("timed out")

type Result struct {
	Outcome string
	Reason  string
	Links   []string
	Cost    float64
}

// RunRequest is everything a Runner is given. Adding a field here does not break existing runners.
type RunRequest struct {
	Stage    config.Stage
	TicketID string
	// Attempt counts the runs of this stage for this ticket, starting at 1.
	Attempt int
	// Timeout is how long the Runner may take. Zero means no limit.
	Timeout time.Duration
	// WorkDir is the folder the stage command runs in. Empty means a new empty folder.
	// The engine never fills it or RepoPaths, so it stays free of how a folder is made.
	WorkDir string
	// RepoPaths maps a repo name to its checkout inside WorkDir.
	RepoPaths map[string]string
}

type Runner interface {
	Run(request RunRequest) (Result, error)
}

type RunnerFunc func(request RunRequest) (Result, error)

func (f RunnerFunc) Run(request RunRequest) (Result, error) {
	return f(request)
}

// Decision is what one dispatch did with one ticket. An empty To means the ticket was not moved, and Reason says why.
type Decision struct {
	TicketID string
	From     string
	To       string
	// Column is To's column. Stages may share a column, so To alone does not tell a person where the ticket is.
	Column  string
	Outcome string
	Reason  string
	// Matched is the `when` that chose the target. It is empty when a fallback (onError or onTimeout) or nothing did.
	Matched string
}

func (d Decision) String() string {
	return d.TicketID + ": " + d.whatHappens()
}

func (d Decision) whatHappens() string {
	where := "stays"
	switch {
	case d.To != "":
		where = d.From + " -> " + d.To
	case d.From != "":
		where = "stays in " + d.From
	}
	line := where
	if d.Outcome != "" {
		line += fmt.Sprintf(" (outcome %q)", d.Outcome)
	}
	if d.Column != "" {
		line += fmt.Sprintf(" in column %q", d.Column)
	}
	if d.Reason != "" {
		line += ": " + d.Reason
	}
	return line
}

type Engine struct {
	stages  []config.Stage
	board   board.Board
	runner  Runner
	history History
	cleaner Cleaner
	scope   Scope
}

func New(stages []config.Stage, b board.Board, runner Runner) *Engine {
	return &Engine{stages: stages, board: b, runner: runner, history: History{}}
}

// History returns a copy of the counts, so they can be saved and given to a later engine with Restore.
func (e *Engine) History() History {
	return e.history.clone()
}

// Cleaner removes what was set up outside the board for a finished ticket. It is called on every
// dispatch for every finished ticket until it succeeds, so it must be cheap when nothing is left.
type Cleaner interface {
	CleanUp(ticketID string) error
}

// CleanUpWith makes Dispatch clean up each ticket in a finishing stage. Without it nothing is cleaned up.
func (e *Engine) CleanUpWith(cleaner Cleaner) {
	e.cleaner = cleaner
}

// WorkIn limits Dispatch to this factory's tickets and sets where new tickets enter. Without it Dispatch takes every ticket.
func (e *Engine) WorkIn(scope Scope) {
	e.scope = scope
}

func (e *Engine) Restore(history History) {
	e.history = history.clone()
}

// Dispatch does nothing and returns the error when the board cannot be listed.
func (e *Engine) Dispatch() ([]Decision, error) {
	tickets, err := e.board.Tickets()
	if err != nil {
		return nil, fmt.Errorf("could not list tickets: %w", err)
	}
	var decisions []Decision
	for _, placed := range e.scope.place(e.stages, tickets) {
		ticket, stage := placed.Ticket, placed.stage
		if placed.noStage != "" {
			decisions = append(decisions, Decision{TicketID: ticket.ID, Reason: placed.noStage})
			continue
		}
		switch role, _ := stage.Role(); role {
		case config.RunsByItself:
			decisions = append(decisions, e.cleanUpIfMovedToFinish(e.runStage(ticket, stage)))
		case config.WaitsForPerson:
			if ticket.Outcome != "" {
				decisions = append(decisions, e.cleanUpIfMovedToFinish(e.resumeAfterPerson(ticket, stage)))
			}
		case config.Finishes:
			if err := e.cleanUp(ticket.ID); err != nil {
				decisions = append(decisions, Decision{TicketID: ticket.ID, From: stage.ID, Reason: cleanupFailure(err)})
			}
		}
	}
	return decisions, nil
}

// A failed cleanup never moves the ticket back: its work is finished, only the cleanup is stuck.
func (e *Engine) cleanUpIfMovedToFinish(decision Decision) Decision {
	target, found := stageByID(e.stages, decision.To)
	if role, _ := target.Role(); !found || role != config.Finishes {
		return decision
	}
	if err := e.cleanUp(decision.TicketID); err != nil {
		decision.Reason = strings.TrimPrefix(decision.Reason+"; "+cleanupFailure(err), "; ")
	}
	return decision
}

func (e *Engine) cleanUp(ticketID string) error {
	if e.cleaner == nil {
		return nil
	}
	return e.cleaner.CleanUp(ticketID)
}

// A decision is printed and logged as one line.
func cleanupFailure(err error) string {
	return "could not clean up: " + strings.ReplaceAll(err.Error(), "\n", "; ")
}

func (e *Engine) runStage(ticket board.Ticket, stage config.Stage) Decision {
	if limitErr := attemptLimitReached(stage, e.history[ticket.ID][stage.ID]); limitErr != nil {
		return e.route(ticket, stage, Result{}, limitErr, e.history[ticket.ID][stage.ID])
	}
	timeout, _ := stage.TimeoutLimit() // validate has already rejected a bad timeout
	result, runErr := e.runner.Run(RunRequest{Stage: stage, TicketID: ticket.ID, Attempt: e.history[ticket.ID][stage.ID].Attempts + 1, Timeout: timeout})
	counts := e.history.record(ticket.ID, stage.ID, runErr != nil || result.Outcome == config.OutcomeFailed)
	return e.route(ticket, stage, result, runErr, counts)
}

// attemptLimitReached returns an error, to be routed like a failed run, when the stage has run its limit for this ticket.
func attemptLimitReached(stage config.Stage, counts Counts) error {
	limit := stage.AttemptLimit()
	if counts.RunsSincePerson < limit {
		return nil
	}
	return fmt.Errorf("attempt limit reached: ran %d times without a person deciding (limit %d)", counts.RunsSincePerson, limit)
}

// resumeAfterPerson treats a person's outcome like a stage result.
func (e *Engine) resumeAfterPerson(ticket board.Ticket, stage config.Stage) Decision {
	counts := e.history.recordPersonDecision(ticket.ID, stage.ID)
	return e.route(ticket, stage, Result{Outcome: ticket.Outcome}, nil, counts)
}

func (e *Engine) route(ticket board.Ticket, stage config.Stage, result Result, runErr error, counts Counts) Decision {
	decision := decide(e.stages, ticket, stage, result, runErr, counts)
	if decision.To == "" {
		return decision
	}
	targetStage, _ := stageByID(e.stages, decision.To)
	if err := e.board.Move(ticket.ID, targetStage.Name, targetStage.Column); err != nil {
		decision.To, decision.Column = "", ""
		decision.Reason = fmt.Sprintf("could not move to %q: %v", targetStage.Column, err)
	}
	return decision
}

// decide says where a ticket would go. It moves nothing, so the dry run can use it too.
func decide(stages []config.Stage, ticket board.Ticket, stage config.Stage, result Result, runErr error, counts Counts) Decision {
	target, matched, reason := chooseTarget(stage, result, runErr, counts)
	decision := Decision{TicketID: ticket.ID, From: stage.ID, Outcome: result.Outcome, Reason: reason, Matched: matched}
	if target == "" {
		return decision
	}
	targetStage, found := stageByID(stages, target)
	if !found {
		decision.Reason = fmt.Sprintf("unknown stage %q", target)
		return decision
	}
	decision.To, decision.Column = targetStage.ID, targetStage.Column
	return decision
}

// chooseTarget returns the stage to move to, or "" with a reason when the ticket must stay put.
// matched is the `when` that chose the target. The reason is set instead when the target is the onError or onTimeout stage, so a person can see why.
func chooseTarget(stage config.Stage, result Result, runErr error, counts Counts) (target, matched, reason string) {
	if errors.Is(runErr, ErrTimeout) && stage.OnTimeout != "" {
		return stage.OnTimeout, "", runErr.Error()
	}
	if runErr != nil {
		target, reason = onErrorTarget(stage, runErr.Error())
		return target, "", reason
	}
	env := config.ConditionEnv(result.Outcome, counts.Attempts, counts.FailuresInARow)
	for _, transition := range stage.Transitions {
		condition, err := transition.Condition()
		if err != nil {
			target, reason = onErrorTarget(stage, fmt.Sprintf("invalid condition %q: %v", transition.When, err))
			return target, "", reason
		}
		if condition.Eval(env) {
			return transition.To, transition.When, ""
		}
	}
	target, reason = onErrorTarget(stage, fmt.Sprintf("no transition matches outcome %q", result.Outcome))
	return target, "", reason
}

func onErrorTarget(stage config.Stage, reason string) (target, why string) {
	if stage.OnError == "" {
		return "", reason + " (stage has no onError, so the ticket stays)"
	}
	return stage.OnError, reason
}

func stagesInColumn(stages []config.Stage, column string) []config.Stage {
	var inColumn []config.Stage
	for _, stage := range stages {
		if stage.Column == column {
			inColumn = append(inColumn, stage)
		}
	}
	return inColumn
}

func stageNamed(stages []config.Stage, name string) (config.Stage, bool) {
	for _, stage := range stages {
		if stage.Name == name {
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
