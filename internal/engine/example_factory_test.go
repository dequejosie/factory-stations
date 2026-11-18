package engine

import (
	"testing"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
)

func TestEngineMovesATicketThroughTheContentFactoryExample(t *testing.T) {
	stages, err := config.Load("../../examples/three-stage.json")
	if err != nil {
		t.Fatal(err)
	}
	b := board.NewMemory([]board.Ticket{{ID: "post-1", Column: "Write"}, {ID: "post-2", Column: "Review"}})

	New(stages, b, CommandRunner{}).Dispatch()

	if got := columnOf(t, b, "post-1"); got != "Review" {
		t.Errorf("post-1 is in %q, want Review", got)
	}
	if got := columnOf(t, b, "post-2"); got != "Review" {
		t.Errorf("post-2 is in %q, want it left in Review, waiting for a person", got)
	}
}
