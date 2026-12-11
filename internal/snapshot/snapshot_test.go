package snapshot

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/dequejosie/factory-stations/internal/engine"
)

func mustWrite(t *testing.T, factory Factory, tickets []engine.TicketStatus, folderOf map[string]string) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := Write(&out, time.Date(2026, 12, 2, 19, 30, 0, 0, time.UTC), factory, tickets, folderOf); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// The golden file is the format adapters read, so a renamed field must fail here before it reaches them.
func TestWriteMatchesGoldenFile(t *testing.T) {
	tickets := []engine.TicketStatus{
		{TicketID: "T-1", StageID: "review", Column: "Review", Status: engine.StatusQueued, Reason: `review -> done (outcome "approved") in column "Done"`},
		{TicketID: "T-2", StageID: "", Column: "Working", Status: engine.StatusStuck, Reason: `no stage uses column "Working"`},
	}
	want, err := os.ReadFile("testdata/snapshot.golden.json")
	if err != nil {
		t.Fatal(err)
	}

	got := mustWrite(t, Factory{Busy: true, ConfigChanged: true}, tickets, map[string]string{"T-1": "/work/T-1"})

	if !bytes.Equal(got, want) {
		t.Errorf("Write() =\n%s\nwant\n%s", got, want)
	}
}

func TestWriteSaysIdleAndListsNoTicketsAsAnEmptyList(t *testing.T) {
	var got struct {
		Factory struct{ State string } `json:"factory"`
		Tickets []any                  `json:"tickets"`
	}
	if err := json.Unmarshal(mustWrite(t, Factory{}, nil, nil), &got); err != nil {
		t.Fatal(err)
	}

	if got.Factory.State != "idle" || got.Tickets == nil || len(got.Tickets) != 0 {
		t.Errorf("snapshot = %+v, want an idle factory and an empty ticket list", got)
	}
}

// A GitHub item with no Status has an empty column, and the design says a field with no value is left out.
func TestWriteLeavesOutAColumnTheTicketDoesNotHave(t *testing.T) {
	tickets := []engine.TicketStatus{{TicketID: "T-1", Status: engine.StatusStuck, Reason: "ticket has no stage"}}
	var got struct {
		Tickets []map[string]any `json:"tickets"`
	}
	if err := json.Unmarshal(mustWrite(t, Factory{}, tickets, nil), &got); err != nil {
		t.Fatal(err)
	}

	if _, present := got.Tickets[0]["column"]; present {
		t.Errorf("ticket = %v, want no column key", got.Tickets[0])
	}
}
