package engine

import (
	"errors"
	"slices"
	"testing"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
)

func testStages() []config.Stage {
	return []config.Stage{
		{ID: "draft", Name: "Draft", Kind: config.KindScript, Column: "Draft", Run: "write",
			Transitions: []config.Transition{{When: "outcome == 'succeeded'", To: "review"}},
			OnError:     "needs-attention"},
		{ID: "review", Name: "Review", Kind: config.KindHuman, Column: "Review"},
		{ID: "needs-attention", Name: "Needs attention", Kind: config.KindHuman, Column: "Needs attention"},
		{ID: "done", Name: "Done", Kind: config.KindDone, Column: "Done"},
	}
}

func reporting(outcome string) Runner {
	return RunnerFunc(func(config.Stage, string) (Result, error) {
		return Result{Outcome: outcome}, nil
	})
}

func columnOf(t *testing.T, b board.Board, ticketID string) string {
	t.Helper()
	for _, ticket := range b.Tickets() {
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
	runner := RunnerFunc(func(stage config.Stage, ticketID string) (Result, error) {
		ranStages = append(ranStages, stage.ID)
		ranTickets = append(ranTickets, ticketID)
		return Result{Outcome: "succeeded"}, nil
	})

	decisions := New(testStages(), b, runner).Dispatch()

	if !slices.Equal(ranStages, []string{"draft"}) || !slices.Equal(ranTickets, []string{"T-1"}) {
		t.Errorf("ran stages %v for tickets %v, want draft for T-1", ranStages, ranTickets)
	}
	if got := columnOf(t, b, "T-1"); got != "Review" {
		t.Errorf("T-1 is in %q, want Review", got)
	}
	want := Decision{TicketID: "T-1", From: "draft", To: "review", Outcome: "succeeded"}
	if len(decisions) != 1 || decisions[0] != want {
		t.Errorf("decisions = %+v, want [%+v]", decisions, want)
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

	decisions := New(testStages(), b, reporting("something-odd")).Dispatch()

	if got := columnOf(t, b, "T-1"); got != "Needs attention" {
		t.Errorf("T-1 is in %q, want Needs attention", got)
	}
	if decisions[0].Reason == "" {
		t.Error("decision has no reason, want one saying no transition matched")
	}
}

func TestDispatchSendsTheTicketToOnErrorWhenTheRunnerFails(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})
	failing := RunnerFunc(func(config.Stage, string) (Result, error) {
		return Result{}, errors.New("exit status 1")
	})

	decisions := New(testStages(), b, failing).Dispatch()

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

	decisions := New(stages, b, reporting("something-odd")).Dispatch()

	if got := columnOf(t, b, "T-1"); got != "Draft" {
		t.Errorf("T-1 is in %q, want Draft", got)
	}
	if decisions[0].To != "" || decisions[0].Reason == "" {
		t.Errorf("decision = %+v, want no move and a reason", decisions[0])
	}
}

func TestDispatchSkipsHumanAndDoneStages(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Review"}, {ID: "T-2", Column: "Done"}})
	runner := RunnerFunc(func(config.Stage, string) (Result, error) {
		t.Error("runner was called for a ticket that waits for a person or is finished")
		return Result{}, nil
	})

	decisions := New(testStages(), b, runner).Dispatch()

	if len(decisions) != 0 {
		t.Errorf("decisions = %+v, want none", decisions)
	}
}

func TestDispatchReportsATicketInAColumnNoStageOwns(t *testing.T) {
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Mystery"}})

	decisions := New(testStages(), b, reporting("succeeded")).Dispatch()

	if len(decisions) != 1 || decisions[0].To != "" || decisions[0].Reason == "" {
		t.Errorf("decisions = %+v, want one decision with a reason and no move", decisions)
	}
	if got := columnOf(t, b, "T-1"); got != "Mystery" {
		t.Errorf("T-1 is in %q, want it left in Mystery", got)
	}
}

func TestDispatchCountsAttemptsAndFailuresInARowPerTicketPerStage(t *testing.T) {
	stages := testStages()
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
	runner := RunnerFunc(func(_ config.Stage, ticketID string) (Result, error) {
		outcome := outcomes[ticketID][seen[ticketID]]
		seen[ticketID]++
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

func (r *movesRecorder) Move(ticketID, column string) {
	r.moves = append(r.moves, ticketID+"->"+column)
	r.Memory.Move(ticketID, column)
}

func TestOnlyTheEngineMovesTickets(t *testing.T) {
	b := &movesRecorder{Memory: board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Draft"}})}

	New(testStages(), b, reporting("succeeded")).Dispatch()

	if !slices.Equal(b.moves, []string{"T-1->Review"}) {
		t.Errorf("moves = %v, want exactly one move made by the engine", b.moves)
	}
}
