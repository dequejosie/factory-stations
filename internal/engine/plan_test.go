package engine

import (
	"strings"
	"testing"

	"github.com/dequejosie/factory-stations/internal/board"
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
