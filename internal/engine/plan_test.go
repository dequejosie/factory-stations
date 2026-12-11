package engine

import (
	"strings"
	"testing"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
)

func TestPlanDescribesWhatEachTicketWouldDo(t *testing.T) {
	tickets := []board.Ticket{
		{ID: "T-1", Column: "Draft"},
		{ID: "T-2", Column: "Review"},
		{ID: "T-3", Column: "Done"},
		{ID: "T-4", Column: "Mystery"},
	}

	got := Plan(testStages(), Scope{}, tickets, History{}).String()

	for _, want := range []string{
		"T-1 in \"Draft\" (stage draft, script)\n  would run: write\n  if outcome == 'succeeded' -> review\n  on error -> needs-attention\n",
		"T-2 in \"Review\" (stage review, human)\n  waits for a person\n",
		"T-3 in \"Done\" (stage done, done)\n  finished\n",
		"T-4 in \"Mystery\"\n  no stage uses column \"Mystery\"\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("plan is missing:\n%s\nfull plan:\n%s", want, got)
		}
	}
}

func TestPlanShowsWhatAPersonsOutcomeWouldDo(t *testing.T) {
	stages := testStages()
	tickets := []board.Ticket{
		{ID: "T-1", Column: "Review", Outcome: "approved"},
		{ID: "T-2", Column: "Review", Outcome: "maybe"},
		{ID: "T-3", Column: "Needs attention", Outcome: "retry"},
	}
	stages[2].Transitions = []config.Transition{{When: "outcome == 'retry'", To: "draft"}}

	got := Plan(stages, Scope{}, tickets, History{}).String()

	for _, want := range []string{
		"T-1 in \"Review\" (stage review, human)\n  T-1: review -> done (outcome \"approved\") in column \"Done\"\n",
		"T-2 in \"Review\" (stage review, human)\n  T-2: stays in review (outcome \"maybe\"): no transition matches outcome \"maybe\" (stage has no onError, so the ticket stays)\n",
		"T-3 in \"Needs attention\" (stage needs-attention, human)\n  T-3: needs-attention -> draft (outcome \"retry\") in column \"Draft\"\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("plan is missing:\n%s\nfull plan:\n%s", want, got)
		}
	}
}

func TestPlanUsesSavedCountsForAPersonsOutcome(t *testing.T) {
	stages := testStages()
	stages[1].Transitions = []config.Transition{{When: "outcome == 'retry' && attempts >= 3", To: "done"}}
	tickets := []board.Ticket{{ID: "T-1", Column: "Review", Outcome: "retry"}}
	history := History{"T-1": {"review": Counts{Attempts: 2}}}

	got := Plan(stages, Scope{}, tickets, history).String()

	want := "T-1: review -> done (outcome \"retry\") in column \"Done\"\n"
	if !strings.Contains(got, want) {
		t.Errorf("plan is missing:\n%s\nfull plan:\n%s", want, got)
	}
}

func TestPlanShowsTheOnTimeoutMove(t *testing.T) {
	stages := testStages()
	stages[0].OnTimeout = "needs-attention"

	got := Plan(stages, Scope{}, []board.Ticket{{ID: "T-1", Column: "Draft"}}, History{}).String()

	want := "  on timeout -> needs-attention\n"
	if !strings.Contains(got, want) {
		t.Errorf("plan is missing:\n%s\nfull plan:\n%s", want, got)
	}
}

func TestPlanPrintsTheSameLineDispatchReportsForAPersonsOutcome(t *testing.T) {
	tickets := []board.Ticket{
		{ID: "T-1", Column: "Review", Outcome: "approved"},
		{ID: "T-2", Column: "Review", Outcome: "maybe"},
	}
	plan := Plan(testStages(), Scope{}, tickets, History{}).String()
	neverRuns := RunnerFunc(func(RunRequest) (Result, error) {
		t.Error("a person's outcome must not run a stage")
		return Result{}, nil
	})

	decisions := mustDispatch(t, New(testStages(), board.NewMemory(tickets), neverRuns))

	for _, decision := range decisions {
		if !strings.Contains(plan, decision.String()) {
			t.Errorf("plan does not contain the line Dispatch reports:\n%s\nfull plan:\n%s", decision, plan)
		}
	}
	if len(decisions) != 2 {
		t.Errorf("got %d decisions, want 2", len(decisions))
	}
}

func TestPlanSaysWhyWhenAPersonsOutcomePointsAtAMissingStage(t *testing.T) {
	stages := testStages()
	stages[1].Transitions = []config.Transition{{When: "outcome == 'approved'", To: "nowhere"}}

	got := Plan(stages, Scope{}, []board.Ticket{{ID: "T-1", Column: "Review", Outcome: "approved"}}, History{}).String()

	want := "T-1: stays in review (outcome \"approved\"): unknown stage \"nowhere\"\n"
	if !strings.Contains(got, want) {
		t.Errorf("plan is missing:\n%s\nfull plan:\n%s", want, got)
	}
}

func TestPlanSaysWhenATicketHasReachedTheAttemptLimit(t *testing.T) {
	stages := testStages()
	stages[0].MaxAttempts = attemptLimit(2)
	tickets := []board.Ticket{{ID: "T-1", Column: "Draft"}}
	history := History{"T-1": {"draft": Counts{Attempts: 2, RunsSincePerson: 2}}}

	plan := Plan(stages, Scope{}, tickets, history).String()

	if !strings.Contains(plan, "attempt limit") || strings.Contains(plan, "would run") {
		t.Errorf("plan = %q, want it to say the limit is reached and not that the stage would run", plan)
	}
}

func TestPlanShowsTheTimeoutNextToWouldRun(t *testing.T) {
	stages := testStages()
	stages[0].Timeout = "10m"

	plan := Plan(stages, Scope{}, []board.Ticket{{ID: "T-1", Column: "Draft"}}, History{}).String()

	if !strings.Contains(plan, "would run: write (timeout 10m)") {
		t.Errorf("plan = %q, want the timeout next to would run", plan)
	}
}
