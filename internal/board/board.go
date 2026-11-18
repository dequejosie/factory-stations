// Package board is how the engine sees where tickets are. The engine depends only on the Board interface,
// so a real tracker can replace the in-memory board without touching the engine.
package board

import (
	"encoding/json"
	"os"
)

type Ticket struct {
	ID      string `json:"id"`
	Column  string `json:"column"`
	Outcome string `json:"outcome"`
}

// Outcome is empty until a person ends a human stage by setting it.
type Board interface {
	Tickets() []Ticket
	// Move also clears the ticket's outcome, so a person's decision is used only once.
	Move(ticketID, column string)
}

type Memory struct {
	tickets []Ticket
}

func NewMemory(tickets []Ticket) *Memory {
	return &Memory{tickets: append([]Ticket(nil), tickets...)}
}

func (m *Memory) Tickets() []Ticket {
	return append([]Ticket(nil), m.tickets...)
}

func (m *Memory) Move(ticketID, column string) {
	for i := range m.tickets {
		if m.tickets[i].ID == ticketID {
			m.tickets[i].Column = column
			m.tickets[i].Outcome = ""
			return
		}
	}
}

func (m *Memory) SetOutcome(ticketID, outcome string) {
	for i := range m.tickets {
		if m.tickets[i].ID == ticketID {
			m.tickets[i].Outcome = outcome
			return
		}
	}
}

func LoadTickets(path string) ([]Ticket, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file struct {
		Tickets []Ticket `json:"tickets"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	return file.Tickets, nil
}
