package shellrunner

import (
	"testing"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
)

func TestEngineMovesATicketThroughTheContentFactoryExample(t *testing.T) {
	loaded, err := config.Load("../../examples/three-stage.json")
	if err != nil {
		t.Fatal(err)
	}
	b := board.NewMemory([]board.Ticket{{ID: "post-1", Column: "Write"}, {ID: "post-2", Column: "Review"}})

	engine.New(loaded.Stages, b, Runner{}).Dispatch()

	if got := columnOf(t, b, "post-1"); got != "Review" {
		t.Errorf("post-1 is in %q, want Review", got)
	}
	if got := columnOf(t, b, "post-2"); got != "Review" {
		t.Errorf("post-2 is in %q, want it left in Review, waiting for a person", got)
	}
}

func columnOf(t *testing.T, b board.Board, ticketID string) string {
	t.Helper()
	tickets, err := b.Tickets()
	if err != nil {
		t.Fatal(err)
	}
	for _, ticket := range tickets {
		if ticket.ID == ticketID {
			return ticket.Column
		}
	}
	t.Fatalf("ticket %q not on the board", ticketID)
	return ""
}
