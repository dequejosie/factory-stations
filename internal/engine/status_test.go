package engine

import (
	"strings"
	"testing"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
)

func onlyStatus(t *testing.T, stages []config.Stage, scope Scope, ticket board.Ticket, history History) TicketStatus {
	t.Helper()
	statuses := Status(stages, scope, []board.Ticket{ticket}, history)
	if len(statuses) != 1 {
		t.Fatalf("got %d statuses, want 1: %+v", len(statuses), statuses)
	}
	return statuses[0]
}

func draftAtItsLimit(onError string) ([]config.Stage, History) {
	stages := testStages()
	stages[0].MaxAttempts = attemptLimit(2)
	stages[0].OnError = onError
	return stages, History{"T-1": {"draft": Counts{Attempts: 2, RunsSincePerson: 2}}}
}

func TestStatusSaysWhatTheNextDispatchWouldDoWithEachTicket(t *testing.T) {
	agentDraft := testStages()
	agentDraft[0].Kind = config.KindAgent
	limitWithOnError, historyAtLimit := draftAtItsLimit("needs-attention")
	limitWithoutOnError, _ := draftAtItsLimit("")

	cases := []struct {
		name       string
		stages     []config.Stage
		scope      Scope
		ticket     board.Ticket
		history    History
		wantStatus StatusWord
		wantReason []string
	}{
		{"an agent stage under its limit", agentDraft, Scope{},
			board.Ticket{ID: "T-1", Column: "Draft"}, History{},
			StatusQueued, []string{"would run stage draft"}},
		{"a human stage with an outcome a transition matches", testStages(), Scope{},
			board.Ticket{ID: "T-1", Column: "Review", Outcome: "approved"}, History{},
			StatusQueued, []string{`review -> done (outcome "approved") in column "Done"`}},
		{"a limit reached on a stage with onError", limitWithOnError, Scope{},
			board.Ticket{ID: "T-1", Column: "Draft"}, historyAtLimit,
			StatusQueued, []string{"draft -> needs-attention", "attempt limit reached"}},
		{"a human stage with no outcome", testStages(), Scope{},
			board.Ticket{ID: "T-1", Column: "Review"}, History{},
			StatusWaiting, []string{"waits for a person in review"}},
		{"a human stage whose outcome matches nothing and has no onError", testStages(), Scope{},
			board.Ticket{ID: "T-1", Column: "Review", Outcome: "maybe"}, History{},
			StatusStuck, []string{`no transition matches outcome "maybe"`}},
		{"a limit reached with no onError", limitWithoutOnError, Scope{},
			board.Ticket{ID: "T-1", Column: "Draft"}, historyAtLimit,
			StatusStuck, []string{"stays in draft", "attempt limit reached"}},
		{"an unknown stage name", sharedColumnStages(), Scope{},
			board.Ticket{ID: "T-1", Column: "Working", Stage: "Polish"}, History{},
			StatusStuck, []string{`no stage is named "Polish"`}},
		{"no stage in a column two stages share", sharedColumnStages(), Scope{IntakeColumn: "Ready"},
			board.Ticket{ID: "T-1", Column: "Working"}, History{},
			StatusStuck, []string{`several stages use column "Working"`}},
		{"a done stage named by the Stage field in a working column", sharedColumnStages(), Scope{},
			board.Ticket{ID: "T-1", Column: "Working", Stage: "Done"}, History{},
			StatusDone, []string{"finished"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := onlyStatus(t, c.stages, c.scope, c.ticket, c.history)

			if got.TicketID != c.ticket.ID || got.Status != c.wantStatus {
				t.Errorf("status = %+v, want %s for %s", got, c.wantStatus, c.ticket.ID)
			}
			for _, want := range c.wantReason {
				if !strings.Contains(got.Reason, want) {
					t.Errorf("reason = %q, want it to contain %q", got.Reason, want)
				}
			}
		})
	}
}

func TestStatusListsOnlyThisFactorysTickets(t *testing.T) {
	statuses := Status(sharedColumnStages(), Scope{Factory: "bug-fix"}, ticketsOfThreeFactories(), History{})

	if len(statuses) != 1 || statuses[0].TicketID != "mine" {
		t.Errorf("statuses = %+v, want one, for the bug-fix ticket", statuses)
	}
}

func TestStatusNamesTheStageTheEngineFoundAndTheBoardColumn(t *testing.T) {
	statuses := Status(sharedColumnStages(), Scope{IntakeColumn: "Ready"}, []board.Ticket{
		{ID: "finished", Column: "Working", Stage: "Done"},
		{ID: "unplaced", Column: "Working"},
	}, History{})

	if len(statuses) != 2 {
		t.Fatalf("got %d statuses, want 2: %+v", len(statuses), statuses)
	}
	if got := statuses[0]; got.StageID != "done" || got.Column != "Working" {
		t.Errorf("finished = %+v, want stage done in column Working", got)
	}
	if got := statuses[1]; got.StageID != "" || got.Column != "Working" {
		t.Errorf("unplaced = %+v, want no stage in column Working", got)
	}
}

func TestStatusReadsAsOneLine(t *testing.T) {
	status := TicketStatus{TicketID: "T-1", Status: StatusWaiting, Reason: "waits for a person in review"}

	if got, want := status.String(), "T-1 waiting: waits for a person in review"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestStatusLeavesTheSavedCountsAlone(t *testing.T) {
	history := History{"T-1": {"review": Counts{Attempts: 1, RunsSincePerson: 1}}}

	Status(testStages(), Scope{}, []board.Ticket{{ID: "T-1", Column: "Review", Outcome: "approved"}}, history)

	if got := history["T-1"]["review"]; got != (Counts{Attempts: 1, RunsSincePerson: 1}) {
		t.Errorf("counts = %+v, want them unchanged", got)
	}
}
