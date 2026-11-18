package board

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMemoryBoardMovesATicketToAColumn(t *testing.T) {
	b := NewMemory([]Ticket{{ID: "T-1", Column: "Draft"}, {ID: "T-2", Column: "Review"}})

	b.Move("T-1", "Review")

	got := b.Tickets()
	if got[0].Column != "Review" || got[1].Column != "Review" {
		t.Errorf("Tickets() = %+v, want both tickets in Review", got)
	}
}

func TestMemoryBoardIgnoresMovesOfUnknownTickets(t *testing.T) {
	b := NewMemory([]Ticket{{ID: "T-1", Column: "Draft"}})

	b.Move("T-9", "Review")

	if got := b.Tickets(); len(got) != 1 || got[0].Column != "Draft" {
		t.Errorf("Tickets() = %+v, want T-1 still in Draft", got)
	}
}

func TestLoadTicketsReadsABoardFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	content := `{"tickets":[{"id":"T-1","column":"Draft"}]}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	tickets, err := LoadTickets(path)

	if err != nil {
		t.Fatal(err)
	}
	if len(tickets) != 1 || tickets[0] != (Ticket{ID: "T-1", Column: "Draft"}) {
		t.Errorf("LoadTickets() = %+v", tickets)
	}
}

func TestMemoryBoardMoveClearsThePersonsOutcome(t *testing.T) {
	b := NewMemory([]Ticket{{ID: "T-1", Column: "Review", Outcome: "approved"}})

	b.Move("T-1", "Done")

	if got := b.Tickets()[0]; got.Outcome != "" {
		t.Errorf("Outcome = %q after Move, want it cleared", got.Outcome)
	}
}

func TestMemoryBoardSetOutcomeKeepsTheTicketInItsColumn(t *testing.T) {
	b := NewMemory([]Ticket{{ID: "T-1", Column: "Review"}})

	b.SetOutcome("T-1", "approved")

	if got := b.Tickets()[0]; got != (Ticket{ID: "T-1", Column: "Review", Outcome: "approved"}) {
		t.Errorf("Tickets()[0] = %+v", got)
	}
}

func TestLoadTicketsReadsAPersonsOutcome(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	content := `{"tickets":[{"id":"T-1","column":"Review","outcome":"approved"}]}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	tickets, err := LoadTickets(path)

	if err != nil {
		t.Fatal(err)
	}
	if tickets[0].Outcome != "approved" {
		t.Errorf("Outcome = %q, want approved", tickets[0].Outcome)
	}
}
