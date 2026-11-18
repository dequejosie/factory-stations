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

	got := Plan(testStages(), tickets).String()

	for _, want := range []string{
		"T-1 in \"Draft\" (stage draft, script)\n  would run: write\n  if outcome == 'succeeded' -> move to \"Review\"\n  on error -> move to \"Needs attention\"\n",
		"T-2 in \"Review\" (stage review, human)\n  waits for a person\n",
		"T-3 in \"Done\" (stage done, done)\n  finished\n",
		"T-4 in \"Mystery\"\n  no stage uses this column\n",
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

	got := Plan(stages, tickets).String()

	for _, want := range []string{
		"T-1 in \"Review\" (stage review, human)\n  person set outcome \"approved\" -> move to \"Done\"\n",
		"T-2 in \"Review\" (stage review, human)\n  person set outcome \"maybe\" -> stays: no transition matches outcome \"maybe\" (stage has no onError, so the ticket stays)\n",
		"T-3 in \"Needs attention\" (stage needs-attention, human)\n  person set outcome \"retry\" -> move to \"Draft\"\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("plan is missing:\n%s\nfull plan:\n%s", want, got)
		}
	}
}
