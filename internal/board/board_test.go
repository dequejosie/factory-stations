package board

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMemoryBoardMovesATicketToAColumn(t *testing.T) {
	b := NewMemory([]Ticket{{ID: "T-1", Column: "Draft"}, {ID: "T-2", Column: "Review"}})

	b.Move("T-1", "Review", "Review")

	got := mustList(t, b)
	if got[0].Column != "Review" || got[1].Column != "Review" {
		t.Errorf("Tickets() = %+v, want both tickets in Review", got)
	}
}

func TestMemoryBoardRefusesToMoveAnUnknownTicket(t *testing.T) {
	b := NewMemory([]Ticket{{ID: "T-1", Column: "Draft"}})

	err := b.Move("T-9", "Review", "Review")

	if err == nil {
		t.Error("Move() of an unknown ticket returned no error")
	}
	if got := mustList(t, b); len(got) != 1 || got[0].Column != "Draft" {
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

	b.Move("T-1", "Done", "Done")

	if got := mustList(t, b)[0]; got.Outcome != "" {
		t.Errorf("Outcome = %q after Move, want it cleared", got.Outcome)
	}
}

func TestMemoryBoardSetOutcomeKeepsTheTicketInItsColumn(t *testing.T) {
	b := NewMemory([]Ticket{{ID: "T-1", Column: "Review"}})

	b.SetOutcome("T-1", "approved")

	if got := mustList(t, b)[0]; got != (Ticket{ID: "T-1", Column: "Review", Outcome: "approved"}) {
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

func writeBoardFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "board.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFileBoardSavesEveryMoveToDisk(t *testing.T) {
	path := writeBoardFile(t, `{"tickets":[{"id":"T-1","column":"Review","outcome":"approved"},{"id":"T-2","column":"Draft"}]}`)
	b, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := b.Move("T-1", "Done", "Done"); err != nil {
		t.Fatal(err)
	}

	reopened, err := LoadTickets(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []Ticket{{ID: "T-1", Column: "Done", Stage: "Done"}, {ID: "T-2", Column: "Draft"}}
	if len(reopened) != 2 || reopened[0] != want[0] || reopened[1] != want[1] {
		t.Errorf("file holds %+v, want %+v", reopened, want)
	}
}

func TestFileBoardLeavesNoTemporaryFilesBehind(t *testing.T) {
	path := writeBoardFile(t, `{"tickets":[{"id":"T-1","column":"Draft"}]}`)
	b, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := b.Move("T-1", "Review", "Review"); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("folder holds %d files, want only the board file", len(entries))
	}
}

func TestFileBoardRefusesToMoveAnUnknownTicketAndLeavesTheFileAlone(t *testing.T) {
	content := `{"tickets":[{"id":"T-1","column":"Draft"}]}`
	path := writeBoardFile(t, content)
	b, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := b.Move("T-9", "Review", "Review"); err == nil {
		t.Error("Move() of an unknown ticket returned no error")
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != content {
		t.Errorf("file changed to %q", after)
	}
}

func TestOpenFileFailsForAMissingFile(t *testing.T) {
	if _, err := OpenFile(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Error("OpenFile() of a missing file returned no error")
	}
}

func TestFileBoardDoesNotWriteEmptyOutcomes(t *testing.T) {
	path := writeBoardFile(t, `{"tickets":[{"id":"T-1","column":"Draft"}]}`)
	b, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := b.Move("T-1", "Review", "Review"); err != nil {
		t.Fatal(err)
	}

	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(saved), "outcome") {
		t.Errorf("saved board mentions an outcome nobody set:\n%s", saved)
	}
}

func TestFileBoardOffersNoWayToChangeATicketWithoutSaving(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	if err := os.WriteFile(path, []byte(`{"tickets":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	fileBoard, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}

	type outcomeSetter interface {
		SetOutcome(ticketID, outcome string)
	}
	if _, unsaved := any(fileBoard).(outcomeSetter); unsaved {
		t.Error("File has SetOutcome, which would change a ticket without saving it")
	}
}

func TestMemoryBoardMoveSetsTheStageAndTheColumnAndClearsTheOutcome(t *testing.T) {
	b := NewMemory([]Ticket{{ID: "T-1", Column: "Working", Stage: "Check", Factory: "bug-fix", Outcome: "approved"}})

	if err := b.Move("T-1", "Fix", "Working"); err != nil {
		t.Fatal(err)
	}

	want := Ticket{ID: "T-1", Column: "Working", Stage: "Fix", Factory: "bug-fix"}
	if got := mustList(t, b)[0]; got != want {
		t.Errorf("Tickets()[0] = %+v, want %+v", got, want)
	}
}

func TestFileBoardSavesTheStageAndKeepsEachTicketsFactory(t *testing.T) {
	path := writeBoardFile(t, `{"tickets":[
		{"id":"T-1","column":"Working","stage":"Check","factory":"bug-fix","outcome":"approved"},
		{"id":"T-2","column":"Working","stage":"Fix","factory":"triage"}]}`)
	b, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := b.Move("T-1", "Fix", "Working"); err != nil {
		t.Fatal(err)
	}

	reopened, err := LoadTickets(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []Ticket{
		{ID: "T-1", Column: "Working", Stage: "Fix", Factory: "bug-fix"},
		{ID: "T-2", Column: "Working", Stage: "Fix", Factory: "triage"},
	}
	if len(reopened) != 2 || reopened[0] != want[0] || reopened[1] != want[1] {
		t.Errorf("file holds %+v, want %+v", reopened, want)
	}
}

func mustList(t *testing.T, b Board) []Ticket {
	t.Helper()
	tickets, err := b.Tickets()
	if err != nil {
		t.Fatal(err)
	}
	return tickets
}
