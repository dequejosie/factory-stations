package eventlog

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
)

var stages = []config.Stage{{ID: "draft", Column: "Draft"}, {ID: "review", Column: "Review"}}

func readEvents(t *testing.T, path string) []map[string]any {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var events []map[string]any
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var event map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			t.Fatalf("line %q is not JSON: %v", scanner.Text(), err)
		}
		events = append(events, event)
	}
	return events
}

func TestAppendWritesOneJSONLinePerDecision(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.events.jsonl")
	at := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	decisions := []engine.Decision{
		{TicketID: "T-1", From: "draft", To: "review", Outcome: "succeeded", Matched: "outcome == 'succeeded'"},
		{TicketID: "T-2", From: "draft", Outcome: "failed", Reason: "no transition matches"},
	}

	if err := Append(path, at, stages, decisions); err != nil {
		t.Fatal(err)
	}
	events := readEvents(t, path)

	if len(events) != 2 {
		t.Fatalf("got %d lines, want 2", len(events))
	}
	first := events[0]
	if first["ticket"] != "T-1" || first["stage"] != "draft" || first["outcome"] != "succeeded" ||
		first["matched"] != "outcome == 'succeeded'" || first["column"] != "Review" || first["time"] != "2026-12-09T10:00:00Z" {
		t.Errorf("first event = %v", first)
	}
	if _, hasColumn := events[1]["column"]; events[1]["reason"] != "no transition matches" || hasColumn {
		t.Errorf("second event = %v, want the reason and no column, because the ticket did not move", events[1])
	}
}

func TestAppendKeepsEarlierLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.events.jsonl")
	decision := []engine.Decision{{TicketID: "T-1", From: "draft"}}

	if err := Append(path, time.Now(), stages, decision); err != nil {
		t.Fatal(err)
	}
	if err := Append(path, time.Now(), stages, decision); err != nil {
		t.Fatal(err)
	}

	if got := len(readEvents(t, path)); got != 2 {
		t.Errorf("got %d lines after two appends, want 2", got)
	}
}

func TestAppendOfNoDecisionsCreatesNoFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.events.jsonl")

	if err := Append(path, time.Now(), stages, nil); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); err == nil {
		t.Error("a file was created for no decisions")
	}
}
