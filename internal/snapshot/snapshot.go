// Package snapshot writes the engine's ticket status as one JSON document for adapters to read.
// It knows the format and no rules: every value comes from the engine or the caller.
package snapshot

import (
	"encoding/json"
	"io"
	"time"

	"github.com/dequejosie/factory-stations/internal/engine"
)

// version is the only promise to adapters. Raise it when a field is removed or renamed, not when one is added.
const version = 1

const (
	stateBusy = "busy"
	stateIdle = "idle"
)

type Factory struct {
	Busy          bool
	ConfigChanged bool
}

type document struct {
	Version     int           `json:"version"`
	GeneratedAt string        `json:"generatedAt"`
	Factory     factoryHeader `json:"factory"`
	Tickets     []ticket      `json:"tickets"`
}

type factoryHeader struct {
	State         string `json:"state"`
	ConfigChanged bool   `json:"configChanged"`
}

type ticket struct {
	ID     string `json:"id"`
	Stage  string `json:"stage,omitempty"`
	Column string `json:"column,omitempty"`
	Status string `json:"status"`
	Reason string `json:"reason"`
	Folder string `json:"folder,omitempty"`
}

// Write knows no folder rules: a ticket shows the folder folderOf gives it, or none.
func Write(w io.Writer, generatedAt time.Time, factory Factory, statuses []engine.TicketStatus, folderOf map[string]string) error {
	state := stateIdle
	if factory.Busy {
		state = stateBusy
	}
	// An empty list, not null, so an adapter can always read tickets as a list.
	tickets := make([]ticket, 0, len(statuses))
	for _, status := range statuses {
		tickets = append(tickets, ticket{
			ID: status.TicketID, Stage: status.StageID, Column: status.Column,
			Status: string(status.Status), Reason: status.Reason, Folder: folderOf[status.TicketID],
		})
	}
	encoder := json.NewEncoder(w)
	// Reasons hold arrows such as "review -> done", which would otherwise print as \u003e.
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(document{
		Version:     version,
		GeneratedAt: generatedAt.UTC().Format(time.RFC3339),
		Factory:     factoryHeader{State: state, ConfigChanged: factory.ConfigChanged},
		Tickets:     tickets,
	})
}
