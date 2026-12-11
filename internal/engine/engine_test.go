package engine

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
)

func testStages() []config.Stage {
	return []config.Stage{
		{ID: "draft", Name: "Draft", Kind: config.KindScript, Column: "Draft", Run: "write",
			Transitions: []config.Transition{{When: "outcome == 'succeeded'", To: "review"}},
			OnError:     "needs-attention"},
		{ID: "review", Name: "Review", Kind: config.KindHuman, Column: "Review",
			Transitions: []config.Transition{
				{When: "outcome == 'approved'", To: "done"},
				{When: "outcome == 'retry'", To: "draft"},
			}},
		{ID: "needs-attention", Name: "Needs attention", Kind: config.KindHuman, Column: "Needs attention"},
		{ID: "done", Name: "Done", Kind: config.KindDone, Column: "Done"},
	}
}

func reporting(outcome string) Runner {
	return RunnerFunc(func(RunRequest) (Result, error) {
		return Result{Outcome: outcome}, nil
	})
}

func mustList(t *testing.T, b board.Board) []board.Ticket {
	t.Helper()
	tickets, err := b.Tickets()
	if err != nil {
		t.Fatal(err)
	}
	return tickets
}

func mustDispatch(t *testing.T, e *Engine) []Decision {
	t.Helper()
	decisions, err := e.Dispatch()
	if err != nil {
		t.Fatal(err)
	}
	return decisions
}

func ticketOf(t *testing.T, b board.Board, ticketID string) board.Ticket {
	t.Helper()
	for _, ticket := range mustList(t, b) {
		if ticket.ID == ticketID {
			return ticket
		}
	}
	t.Fatalf("ticket %q not on the board", ticketID)
	return board.Ticket{}
}

func columnOf(t *testing.T, b board.Board, ticketID string) string {
	t.Helper()
	for _, ticket := range mustList(t, b) {
		if ticket.ID == ticketID {
			return ticket.Column
		}
	}
	t.Fatalf("ticket %q not on the board", ticketID)
	return ""
}

func TestDispatchRunsTheStageCommandAndMovesTheTicketOnSuccess(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	var ranStages, ranTickets []string
	runner := RunnerFunc(func(request RunRequest) (Result, error) {
		ranStages = append(ranStages, request.Stage.ID)
		ranTickets = append(ranTickets, request.TicketID)
		return Result{Outcome: "succeeded"}, nil
	})

	decisions := mustDispatch(t, New(testStages(), b, runner))

	if !slices.Equal(ranStages, []string{"draft"}) || !slices.Equal(ranTickets, []string{"T-1"}) {
		t.Errorf("ran stages %v for tickets %v, want draft for T-1", ranStages, ranTickets)
	}
	if got := columnOf(t, b, "T-1"); got != "Review" {
		t.Errorf("T-1 is in %q, want Review", got)
	}
	want := Decision{TicketID: "T-1", From: "draft", To: "review", Column: "Review", Outcome: "succeeded", Matched: "outcome == 'succeeded'"}
	if len(decisions) != 1 || decisions[0] != want {
		t.Errorf("decisions = %+v, want [%+v]", decisions, want)
	}
}

func TestDispatchMovesTheTicketToTheTargetStagesNameAndColumn(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})

	mustDispatch(t, New(testStages(), b, reporting("succeeded")))

	if got := ticketOf(t, b, "T-1"); got.Stage != "Review" || got.Column != "Review" {
		t.Errorf("T-1 = %+v, want stage Review in column Review", got)
	}
}

func TestDispatchTakesTheFirstMatchingTransition(t *testing.T) {
	stages := testStages()
	stages[0].Transitions = []config.Transition{
		{When: "outcome == 'succeeded'", To: "done"},
		{When: "outcome == 'succeeded'", To: "review"},
	}
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})

	New(stages, b, reporting("succeeded")).Dispatch()

	if got := columnOf(t, b, "T-1"); got != "Done" {
		t.Errorf("T-1 is in %q, want Done (the first match)", got)
	}
}

func TestDispatchSendsTheTicketToOnErrorWhenNoTransitionMatches(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})

	decisions := mustDispatch(t, New(testStages(), b, reporting("something-odd")))

	if got := columnOf(t, b, "T-1"); got != "Needs attention" {
		t.Errorf("T-1 is in %q, want Needs attention", got)
	}
	if decisions[0].Reason == "" {
		t.Error("decision has no reason, want one saying no transition matched")
	}
}

func TestDispatchSendsTheTicketToOnErrorWhenTheRunnerFails(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	failing := RunnerFunc(func(RunRequest) (Result, error) {
		return Result{}, errors.New("exit status 1")
	})

	decisions := mustDispatch(t, New(testStages(), b, failing))

	if got := columnOf(t, b, "T-1"); got != "Needs attention" {
		t.Errorf("T-1 is in %q, want Needs attention", got)
	}
	if decisions[0].Reason != "exit status 1" {
		t.Errorf("reason = %q, want the runner's error", decisions[0].Reason)
	}
}

func TestDispatchLeavesTheTicketAloneWhenThereIsNoOnError(t *testing.T) {
	stages := testStages()
	stages[0].OnError = ""
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})

	decisions := mustDispatch(t, New(stages, b, reporting("something-odd")))

	if got := columnOf(t, b, "T-1"); got != "Draft" {
		t.Errorf("T-1 is in %q, want Draft", got)
	}
	if decisions[0].To != "" || decisions[0].Reason == "" {
		t.Errorf("decision = %+v, want no move and a reason", decisions[0])
	}
}

func TestDispatchSkipsHumanAndDoneStages(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Review"}, {ID: "T-2", Column: "Done"}})
	runner := RunnerFunc(func(RunRequest) (Result, error) {
		t.Error("runner was called for a ticket that waits for a person or is finished")
		return Result{}, nil
	})

	decisions := mustDispatch(t, New(testStages(), b, runner))

	if len(decisions) != 0 {
		t.Errorf("decisions = %+v, want none", decisions)
	}
}

func TestDispatchReportsATicketInAColumnNoStageOwns(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Mystery"}})

	decisions := mustDispatch(t, New(testStages(), b, reporting("succeeded")))

	if len(decisions) != 1 || decisions[0].To != "" || decisions[0].Reason == "" {
		t.Errorf("decisions = %+v, want one decision with a reason and no move", decisions)
	}
	if got := columnOf(t, b, "T-1"); got != "Mystery" {
		t.Errorf("T-1 is in %q, want it left in Mystery", got)
	}
}

func TestDispatchCountsAttemptsAndFailuresInARowPerTicketPerStage(t *testing.T) {
	stages := testStages()
	stages[0].MaxAttempts = attemptLimit(10)
	stages[0].Transitions = []config.Transition{
		{When: "outcome == 'failed' && failuresInARow >= 3", To: "needs-attention"},
		{When: "outcome == 'failed'", To: "draft"},
		{When: "outcome == 'succeeded' && attempts >= 4", To: "done"},
		{When: "outcome == 'succeeded'", To: "draft"},
	}
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}, {ID: "T-2", Column: "Draft"}})
	outcomes := map[string][]string{
		"T-1": {"failed", "failed", "failed"},
		"T-2": {"failed", "succeeded", "succeeded", "succeeded"},
	}
	seen := map[string]int{}
	runner := RunnerFunc(func(request RunRequest) (Result, error) {
		outcome := outcomes[request.TicketID][seen[request.TicketID]]
		seen[request.TicketID]++
		return Result{Outcome: outcome}, nil
	})
	e := New(stages, b, runner)

	for range 4 {
		e.Dispatch()
	}

	if got := columnOf(t, b, "T-1"); got != "Needs attention" {
		t.Errorf("T-1 is in %q, want Needs attention after 3 failures in a row", got)
	}
	if got := columnOf(t, b, "T-2"); got != "Done" {
		t.Errorf("T-2 is in %q, want Done on its 4th attempt (its failure count was reset by a success)", got)
	}
}

type movesRecorder struct {
	*board.Memory
	moves []string
}

func (r *movesRecorder) Move(ticketID, stage, column string) error {
	r.moves = append(r.moves, ticketID+"->"+column)
	return r.Memory.Move(ticketID, stage, column)
}

func TestOnlyTheEngineMovesTickets(t *testing.T) {
	b := &movesRecorder{Memory: board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})}

	New(testStages(), b, reporting("succeeded")).Dispatch()

	if !slices.Equal(b.moves, []string{"T-1->Review"}) {
		t.Errorf("moves = %v, want exactly one move made by the engine", b.moves)
	}
}

func TestDispatchRunsOnlyTheKindsThatRunByThemselves(t *testing.T) {
	for _, kind := range config.Kinds() {
		t.Run(string(kind), func(t *testing.T) {
			info, _ := kind.Info()
			stages := []config.Stage{{ID: "only", Kind: kind, Column: "Only", Run: "x", Skills: []string{"x"}}}
			b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Only"}})
			ran := false
			runner := RunnerFunc(func(RunRequest) (Result, error) {
				ran = true
				return Result{Outcome: "succeeded"}, nil
			})

			New(stages, b, runner).Dispatch()

			if wantRan := info.Role == config.RunsByItself; ran != wantRan {
				t.Errorf("runner called = %v, want %v for a %s stage", ran, wantRan, kind)
			}
		})
	}
}

func neverRuns(t *testing.T) Runner {
	return RunnerFunc(func(RunRequest) (Result, error) {
		t.Error("runner was called for a human stage")
		return Result{}, nil
	})
}

func TestDispatchFollowsAPersonsOutcomeOnAHumanStage(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Review", Outcome: "approved"}})

	decisions := mustDispatch(t, New(testStages(), b, neverRuns(t)))

	got := ticketOf(t, b, "T-1")
	if got.Column != "Done" || got.Outcome != "" {
		t.Errorf("T-1 = %+v, want it in Done with the outcome cleared", got)
	}
	want := Decision{TicketID: "T-1", From: "review", To: "done", Column: "Done", Outcome: "approved", Matched: "outcome == 'approved'"}
	if len(decisions) != 1 || decisions[0] != want {
		t.Errorf("decisions = %+v, want [%+v]", decisions, want)
	}
}

func TestDispatchSendsAnUnmatchedPersonsOutcomeToOnError(t *testing.T) {
	stages := testStages()
	stages[1].OnError = "needs-attention"
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Review", Outcome: "maybe"}})

	New(stages, b, neverRuns(t)).Dispatch()

	if got := columnOf(t, b, "T-1"); got != "Needs attention" {
		t.Errorf("T-1 is in %q, want Needs attention", got)
	}
}

func TestDispatchKeepsAnUnmatchedOutcomeVisibleWhenThereIsNoOnError(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Review", Outcome: "maybe"}})

	decisions := mustDispatch(t, New(testStages(), b, neverRuns(t)))

	got := ticketOf(t, b, "T-1")
	if got.Column != "Review" || got.Outcome != "maybe" {
		t.Errorf("T-1 = %+v, want it left in Review with its outcome", got)
	}
	if decisions[0].To != "" || decisions[0].Reason == "" {
		t.Errorf("decision = %+v, want no move and a reason", decisions[0])
	}
}

func TestDispatchLeavesAHumanStageAloneUntilAPersonDecides(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Review"}})

	decisions := mustDispatch(t, New(testStages(), b, neverRuns(t)))

	if len(decisions) != 0 {
		t.Errorf("decisions = %+v, want none", decisions)
	}
}

func TestAPersonsDecisionCountsAsAnAttempt(t *testing.T) {
	stages := testStages()
	stages[1].Transitions = []config.Transition{
		{When: "outcome == 'retry' && attempts >= 2", To: "done"},
		{When: "outcome == 'retry'", To: "draft"},
	}
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Review", Outcome: "retry"}})
	e := New(stages, b, neverRuns(t))

	e.Dispatch()
	b.Move("T-1", "Review", "Review")
	b.SetOutcome("T-1", "retry")
	e.Dispatch()

	if got := columnOf(t, b, "T-1"); got != "Done" {
		t.Errorf("T-1 is in %q, want Done on the second decision", got)
	}
}

func TestAPersonsDecisionGivesTheStageItsTriesBack(t *testing.T) {
	stages := testStages()
	stages[0].Transitions = []config.Transition{
		{When: "outcome == 'failed' && failuresInARow >= 2", To: "needs-attention"},
		{When: "outcome == 'failed'", To: "draft"},
	}
	stages[2].Transitions = []config.Transition{{When: "outcome == 'retry'", To: "draft"}}
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	e := New(stages, b, reporting("failed"))

	e.Dispatch()
	e.Dispatch()
	if got := columnOf(t, b, "T-1"); got != "Needs attention" {
		t.Fatalf("T-1 is in %q after two failures, want Needs attention", got)
	}
	b.SetOutcome("T-1", "retry")
	e.Dispatch()
	e.Dispatch()

	if got := columnOf(t, b, "T-1"); got != "Draft" {
		t.Errorf("T-1 is in %q after one new failure, want Draft (a person's fix resets the failure count)", got)
	}
}

type boardThatCannotMove struct {
	*board.Memory
	stuckTicket string
}

func (b boardThatCannotMove) Move(ticketID, stage, column string) error {
	if ticketID == b.stuckTicket {
		return errors.New("disk is full")
	}
	return b.Memory.Move(ticketID, stage, column)
}

func TestDispatchReportsAFailedMoveAndCarriesOn(t *testing.T) {
	b := boardThatCannotMove{
		Memory:      board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}, {ID: "T-2", Column: "Draft"}}),
		stuckTicket: "T-1",
	}

	decisions := mustDispatch(t, New(testStages(), b, reporting("succeeded")))

	if decisions[0].To != "" || decisions[0].Column != "" || !strings.Contains(decisions[0].Reason, "disk is full") {
		t.Errorf("T-1 decision = %+v, want no move, no target column and the board's error as the reason", decisions[0])
	}
	if got := columnOf(t, b, "T-2"); got != "Review" {
		t.Errorf("T-2 is in %q, want Review (one failed move must not stop the others)", got)
	}
}

func TestCountsSavedFromOneEngineAreUsedByTheNext(t *testing.T) {
	stages := testStages()
	stages[0].Transitions = []config.Transition{
		{When: "outcome == 'failed' && failuresInARow >= 3", To: "needs-attention"},
		{When: "outcome == 'failed'", To: "draft"},
	}
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	first := New(stages, b, reporting("failed"))
	first.Dispatch()
	first.Dispatch()

	second := New(stages, b, reporting("failed"))
	second.Restore(first.History())
	second.Dispatch()

	if got := columnOf(t, b, "T-1"); got != "Needs attention" {
		t.Errorf("T-1 is in %q, want Needs attention on the third failure in a row across two engines", got)
	}
}

func TestHistoryReturnedByAnEngineIsACopy(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	e := New(testStages(), b, reporting("succeeded"))
	e.Dispatch()

	history := e.History()
	history["T-1"]["draft"] = Counts{Attempts: 99}

	if got := e.History()["T-1"]["draft"].Attempts; got != 1 {
		t.Errorf("attempts = %d, want 1 (changing a returned history must not change the engine)", got)
	}
}

func TestDecisionReadsAsOneLine(t *testing.T) {
	tests := []struct {
		name     string
		decision Decision
		want     string
	}{
		{"moved", Decision{TicketID: "T-1", From: "draft", To: "review", Outcome: "succeeded", Matched: "outcome == 'succeeded'"},
			`T-1: draft -> review (outcome "succeeded")`},
		{"moved with a reason", Decision{TicketID: "T-1", From: "draft", To: "needs-attention", Outcome: "odd", Reason: "no transition matches"},
			`T-1: draft -> needs-attention (outcome "odd"): no transition matches`},
		{"stayed in a stage", Decision{TicketID: "T-1", From: "draft", Outcome: "odd", Reason: "no onError"},
			`T-1: stays in draft (outcome "odd"): no onError`},
		{"no stage for the column", Decision{TicketID: "T-1", Reason: `no stage uses column "Mystery"`},
			`T-1: stays: no stage uses column "Mystery"`},
		{"moved within a shared column", Decision{TicketID: "T-1", From: "fix", To: "check", Column: "Working", Outcome: "succeeded"},
			`T-1: fix -> check (outcome "succeeded") in column "Working"`},
		{"moved with a reason, naming the column", Decision{TicketID: "T-1", From: "fix", To: "help", Column: "Working", Reason: "exit status 1"},
			`T-1: fix -> help in column "Working": exit status 1`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.decision.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

type unlistableBoard struct{ board.Board }

func (unlistableBoard) Tickets() ([]board.Ticket, error) {
	return nil, errors.New("github is down")
}

func TestDispatchDoesNothingAndReportsAFailedListing(t *testing.T) {
	ran := false
	runner := RunnerFunc(func(RunRequest) (Result, error) {
		ran = true
		return Result{Outcome: "succeeded"}, nil
	})

	decisions, err := New(testStages(), unlistableBoard{}, runner).Dispatch()

	if err == nil || !strings.Contains(err.Error(), "github is down") {
		t.Errorf("err = %v, want the listing error", err)
	}
	if len(decisions) != 0 || ran {
		t.Errorf("decisions = %v, ran = %v, want nothing done", decisions, ran)
	}
}

func TestDecisionNamesTheConditionThatMatchedAndTheTargetColumn(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})

	decisions := mustDispatch(t, New(testStages(), b, reporting("succeeded")))

	if decisions[0].Matched != "outcome == 'succeeded'" || decisions[0].Column != "Review" {
		t.Errorf("decision = %+v, want matched condition and column Review", decisions[0])
	}
}

func TestDecisionToOnErrorHasNoMatchedConditionButAReason(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})

	decisions := mustDispatch(t, New(testStages(), b, reporting("surprise")))

	if decisions[0].Matched != "" || decisions[0].Reason == "" || decisions[0].Column != "Needs attention" {
		t.Errorf("decision = %+v, want a reason, no matched condition, column Needs attention", decisions[0])
	}
}

func attemptLimit(n int) *int { return &n }

func loopingStages(limit *int) []config.Stage {
	stages := testStages()
	stages[0].Transitions = []config.Transition{{When: "outcome == 'succeeded'", To: "draft"}}
	stages[0].MaxAttempts = limit
	stages[2].Transitions = []config.Transition{{When: "outcome == 'retry'", To: "draft"}}
	return stages
}

func countingRuns(runs *int) Runner {
	return RunnerFunc(func(RunRequest) (Result, error) {
		*runs++
		return Result{Outcome: "succeeded"}, nil
	})
}

func dispatchTimes(e *Engine, times int) {
	for range times {
		e.Dispatch()
	}
}

func TestAStageThatLoopsStopsAfterItsAttemptLimitAndGoesToOnError(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	runs := 0
	e := New(loopingStages(attemptLimit(2)), b, countingRuns(&runs))

	dispatchTimes(e, 2)
	decisions := mustDispatch(t, e)

	if runs != 2 {
		t.Errorf("stage ran %d times, want 2", runs)
	}
	if got := columnOf(t, b, "T-1"); got != "Needs attention" {
		t.Errorf("T-1 is in %q, want Needs attention", got)
	}
	if !strings.Contains(decisions[0].Reason, "attempt limit") {
		t.Errorf("reason = %q, want it to name the attempt limit", decisions[0].Reason)
	}
}

func TestAStageWithoutMaxAttemptsUsesTheDefaultLimit(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	runs := 0

	dispatchTimes(New(loopingStages(nil), b, countingRuns(&runs)), 6)

	if runs != config.DefaultMaxAttempts {
		t.Errorf("stage ran %d times, want %d", runs, config.DefaultMaxAttempts)
	}
}

func TestAPersonsDecisionStartsTheAttemptCountAgain(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	runs := 0
	e := New(loopingStages(attemptLimit(1)), b, countingRuns(&runs))
	dispatchTimes(e, 2)
	b.SetOutcome("T-1", "retry")

	dispatchTimes(e, 2)

	if runs != 2 {
		t.Errorf("stage ran %d times, want 2 (once before and once after the person's decision)", runs)
	}
}

func TestATicketStaysAtTheLimitWhenTheStageHasNoOnError(t *testing.T) {
	stages := loopingStages(attemptLimit(1))
	stages[0].OnError = ""
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	runs := 0
	e := New(stages, b, countingRuns(&runs))

	dispatchTimes(e, 1)
	decisions := mustDispatch(t, e)

	if decisions[0].To != "" || !strings.Contains(decisions[0].Reason, "attempt limit") {
		t.Errorf("decision = %+v, want no move and a reason naming the attempt limit", decisions[0])
	}
	if got := columnOf(t, b, "T-1"); got != "Draft" {
		t.Errorf("T-1 is in %q, want it left in Draft", got)
	}
}

func TestAStageThatFinishesBeforeTheLimitIsNotAffected(t *testing.T) {
	stages := testStages()
	stages[0].MaxAttempts = attemptLimit(2)
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})

	decisions := mustDispatch(t, New(stages, b, reporting("succeeded")))

	if got := columnOf(t, b, "T-1"); got != "Review" || decisions[0].Reason != "" {
		t.Errorf("T-1 is in %q with reason %q, want Review and no reason", got, decisions[0].Reason)
	}
}

func timingOut() Runner {
	return RunnerFunc(func(RunRequest) (Result, error) {
		return Result{}, fmt.Errorf("%w after 1s", ErrTimeout)
	})
}

func TestATimedOutStageSendsTheTicketToOnTimeout(t *testing.T) {
	stages := testStages()
	stages[0].OnTimeout = "done"
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})

	decisions := mustDispatch(t, New(stages, b, timingOut()))

	if got := columnOf(t, b, "T-1"); got != "Done" {
		t.Errorf("T-1 is in %q, want Done (the onTimeout stage)", got)
	}
	if !strings.Contains(decisions[0].Reason, "timed out") {
		t.Errorf("reason = %q, want it to say the stage timed out", decisions[0].Reason)
	}
}

func TestATimedOutStageFallsBackToOnErrorWithoutOnTimeout(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})

	mustDispatch(t, New(testStages(), b, timingOut()))

	if got := columnOf(t, b, "T-1"); got != "Needs attention" {
		t.Errorf("T-1 is in %q, want Needs attention (the onError stage)", got)
	}
}

func TestATimeoutCountsAsAFailureInARow(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	e := New(testStages(), b, timingOut())

	e.Dispatch()

	if got := e.History()["T-1"]["draft"].FailuresInARow; got != 1 {
		t.Errorf("failuresInARow = %d, want 1", got)
	}
}

func TestTheRunnerIsGivenTheStagesTimeout(t *testing.T) {
	stages := testStages()
	stages[0].Timeout = "90s"
	var given time.Duration
	runner := RunnerFunc(func(request RunRequest) (Result, error) {
		given = request.Timeout
		return Result{Outcome: "succeeded"}, nil
	})

	mustDispatch(t, New(stages, board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}}), runner))

	if given != 90*time.Second {
		t.Errorf("runner was given %v, want 90s", given)
	}
}

func TestDispatchTellsTheRunnerWhichAttemptItIs(t *testing.T) {
	stages := testStages()
	stages[0].Transitions = []config.Transition{{When: "outcome == 'failed'", To: "draft"}}
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	var attempts []int
	runner := RunnerFunc(func(request RunRequest) (Result, error) {
		attempts = append(attempts, request.Attempt)
		return Result{Outcome: "failed"}, nil
	})
	e := New(stages, b, runner)

	for range 3 {
		mustDispatch(t, e)
	}

	if !slices.Equal(attempts, []int{1, 2, 3}) {
		t.Errorf("attempts = %v, want [1 2 3]", attempts)
	}
}

type cleanerRecorder struct {
	cleaned []string
	err     error
}

func (c *cleanerRecorder) CleanUp(ticketID string) error {
	c.cleaned = append(c.cleaned, ticketID)
	return c.err
}

func TestDispatchCleansUpATicketFoundInADoneStage(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Review"}, {ID: "T-2", Column: "Done"}})
	cleaner := &cleanerRecorder{}
	e := New(testStages(), b, neverRuns(t))
	e.CleanUpWith(cleaner)

	decisions := mustDispatch(t, e)

	if !slices.Equal(cleaner.cleaned, []string{"T-2"}) {
		t.Errorf("cleaned up %v, want only T-2", cleaner.cleaned)
	}
	if len(decisions) != 0 {
		t.Errorf("decisions = %+v, want none for a cleanup that worked", decisions)
	}
}

func TestDispatchCleansUpATicketItMovesToDone(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Review", Outcome: "approved"}})
	cleaner := &cleanerRecorder{}
	e := New(testStages(), b, neverRuns(t))
	e.CleanUpWith(cleaner)

	mustDispatch(t, e)

	if !slices.Equal(cleaner.cleaned, []string{"T-1"}) {
		t.Errorf("cleaned up %v, want T-1 right after it moved to done", cleaner.cleaned)
	}
}

func TestAFailedCleanupIsReportedTheTicketStaysInDoneAndTheNextDispatchTriesAgain(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Done"}})
	cleaner := &cleanerRecorder{err: errors.New("repo \"app\": kept it\nrepo \"web\": kept it too")}
	e := New(testStages(), b, neverRuns(t))
	e.CleanUpWith(cleaner)

	decisions := mustDispatch(t, e)

	if len(decisions) != 1 || decisions[0].To != "" || decisions[0].From != "done" ||
		!strings.Contains(decisions[0].Reason, `repo "app": kept it; repo "web": kept it too`) {
		t.Fatalf("decisions = %+v, want one that stays in done and gives the cleanup error on one line", decisions)
	}
	if got := columnOf(t, b, "T-1"); got != "Done" {
		t.Errorf("T-1 is in %q, want Done", got)
	}
	cleaner.err = nil
	if decisions := mustDispatch(t, e); len(decisions) != 0 || len(cleaner.cleaned) != 2 {
		t.Errorf("second dispatch: decisions = %+v, cleaned %v, want a second try and no decision", decisions, cleaner.cleaned)
	}
}

func TestAFailedCleanupAfterAMoveToDoneIsAddedToTheMovesReason(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Review", Outcome: "approved"}})
	e := New(testStages(), b, neverRuns(t))
	e.CleanUpWith(&cleanerRecorder{err: errors.New("kept branch")})

	decisions := mustDispatch(t, e)

	if len(decisions) != 1 || decisions[0].To != "done" || !strings.Contains(decisions[0].Reason, "kept branch") {
		t.Errorf("decisions = %+v, want the move to done with the cleanup error as its reason", decisions)
	}
}
