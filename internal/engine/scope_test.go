package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
)

// sharedColumnStages puts every stage that works on a ticket in one column, as a team board does.
func sharedColumnStages() []config.Stage {
	return []config.Stage{
		{ID: "fix", Name: "Fix", Kind: config.KindScript, Column: "Working", Run: "fix",
			Transitions: []config.Transition{{When: "outcome == 'succeeded'", To: "check"}}, OnError: "help"},
		{ID: "check", Name: "Check", Kind: config.KindScript, Column: "Working", Run: "check",
			Transitions: []config.Transition{{When: "outcome == 'succeeded'", To: "done"}}, OnError: "help"},
		{ID: "help", Name: "Help", Kind: config.KindHuman, Column: "Working",
			Transitions: []config.Transition{{When: "outcome == 'retry'", To: "fix"}}},
		{ID: "done", Name: "Done", Kind: config.KindDone, Column: "Done"},
	}
}

func recordingStages(ran *[]string) Runner {
	return RunnerFunc(func(request RunRequest) (Result, error) {
		*ran = append(*ran, request.TicketID+" "+request.Stage.ID)
		return Result{Outcome: "succeeded"}, nil
	})
}

func dispatchIn(t *testing.T, scope Scope, b board.Board, runner Runner) []Decision {
	t.Helper()
	e := New(sharedColumnStages(), b, runner)
	e.WorkIn(scope)
	return mustDispatch(t, e)
}

func TestATicketWithAStageRunsThatStageWhenOthersShareItsColumn(t *testing.T) {
	var ran []string
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Working", Stage: "Check"}})

	dispatchIn(t, Scope{}, b, recordingStages(&ran))

	if !slices.Equal(ran, []string{"T-1 check"}) {
		t.Errorf("ran %v, want the check stage for T-1", ran)
	}
}

func TestANewTicketInTheIntakeColumnEntersTheFirstStage(t *testing.T) {
	var ran []string
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Ready"}})

	decisions := dispatchIn(t, Scope{IntakeColumn: "Ready"}, b, recordingStages(&ran))

	if !slices.Equal(ran, []string{"T-1 fix"}) {
		t.Errorf("ran %v, want the first stage for T-1", ran)
	}
	if got := ticketOf(t, b, "T-1"); got.Stage != "Check" || got.Column != "Working" {
		t.Errorf("T-1 = %+v, want stage Check in column Working", got)
	}
	if len(decisions) != 1 || decisions[0].Column != "Working" {
		t.Errorf("decisions = %+v, want one that names the column Working", decisions)
	}
}

func TestATicketWithNoStageInASharedColumnDoesNotRun(t *testing.T) {
	var ran []string
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Working"}})

	decisions := dispatchIn(t, Scope{IntakeColumn: "Ready"}, b, recordingStages(&ran))

	if len(ran) != 0 {
		t.Errorf("ran %v, want nothing", ran)
	}
	if len(decisions) != 1 || decisions[0].To != "" || !strings.Contains(decisions[0].Reason, `no stage`) ||
		!strings.Contains(decisions[0].Reason, `"Working"`) {
		t.Errorf("decisions = %+v, want one that says the ticket has no stage and names the column", decisions)
	}
}

func TestATicketWithAStageNameNoStageHasDoesNotRun(t *testing.T) {
	var ran []string
	b := board.NewMemory([]board.Ticket{{ID: "T-1", Column: "Working", Stage: "Polish"}})

	decisions := dispatchIn(t, Scope{}, b, recordingStages(&ran))

	if len(ran) != 0 {
		t.Errorf("ran %v, want nothing", ran)
	}
	if len(decisions) != 1 || !strings.Contains(decisions[0].Reason, `"Polish"`) {
		t.Errorf("decisions = %+v, want one that names the stage Polish", decisions)
	}
}

func ticketsOfThreeFactories() []board.Ticket {
	return []board.Ticket{
		{ID: "mine", Column: "Working", Stage: "Fix", Factory: "bug-fix"},
		{ID: "theirs", Column: "Working", Stage: "Fix", Factory: "triage"},
		{ID: "nobodys", Column: "Working", Stage: "Fix"},
	}
}

func TestAFactorySkipsTicketsOfOtherFactoriesWithoutALine(t *testing.T) {
	var ran []string
	b := board.NewMemory(ticketsOfThreeFactories())

	decisions := dispatchIn(t, Scope{Factory: "bug-fix"}, b, recordingStages(&ran))

	if !slices.Equal(ran, []string{"mine fix"}) {
		t.Errorf("ran %v, want only the bug-fix ticket", ran)
	}
	if len(decisions) != 1 || decisions[0].TicketID != "mine" {
		t.Errorf("decisions = %+v, want one, for the bug-fix ticket", decisions)
	}
}

func TestWithoutAFactoryEveryTicketIsHandled(t *testing.T) {
	var ran []string
	b := board.NewMemory(ticketsOfThreeFactories())

	dispatchIn(t, Scope{}, b, recordingStages(&ran))

	if len(ran) != 3 {
		t.Errorf("ran %v, want all three tickets", ran)
	}
}

func TestPlanUsesTheSameFactoryFilterAndStageLookupAsDispatch(t *testing.T) {
	tickets := append(ticketsOfThreeFactories(),
		board.Ticket{ID: "lost", Column: "Working", Factory: "bug-fix"},
		board.Ticket{ID: "renamed", Column: "Working", Stage: "Polish", Factory: "bug-fix"})

	plan := Plan(sharedColumnStages(), Scope{Factory: "bug-fix", IntakeColumn: "Ready"}, tickets, History{}).String()

	for _, want := range []string{"mine in \"Working\" (stage fix, script)\n  would run: fix\n", `"Working"`, `"Polish"`} {
		if !strings.Contains(plan, want) {
			t.Errorf("plan is missing %q:\n%s", want, plan)
		}
	}
	for _, skipped := range []string{"theirs", "nobodys"} {
		if strings.Contains(plan, skipped) {
			t.Errorf("plan lists %s, a ticket of another factory:\n%s", skipped, plan)
		}
	}
}

func TestScopeOwnsOnlyItsFactorysTicketsOrEveryTicketWithoutAFactory(t *testing.T) {
	scoped := Scope{Factory: "bug-fix"}
	if !scoped.Owns(board.Ticket{Factory: "bug-fix"}) || scoped.Owns(board.Ticket{Factory: "triage"}) || scoped.Owns(board.Ticket{}) {
		t.Error("a scope with a factory must own only tickets that carry that factory")
	}
	if !(Scope{}).Owns(board.Ticket{Factory: "triage"}) || !(Scope{}).Owns(board.Ticket{}) {
		t.Error("a scope with no factory must own every ticket")
	}
}
