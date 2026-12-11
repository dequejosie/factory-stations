// Package board is how the engine sees where tickets are. The engine depends only on the Board interface,
// so a real tracker can replace the in-memory board without touching the engine.
package board

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/dequejosie/factory-stations/internal/atomicfile"
)

type Ticket struct {
	ID     string `json:"id"`
	Column string `json:"column"`
	// Stage is the name of the ticket's stage. It is empty on a board that keeps only columns,
	// and for a new ticket that has not entered a stage yet.
	Stage string `json:"stage,omitempty"`
	// Factory is empty on a board that only one factory uses.
	Factory string `json:"factory,omitempty"`
	// Outcome is empty until a person ends a human stage by setting it.
	Outcome string `json:"outcome,omitempty"`
}

type Board interface {
	// Tickets can fail because a real board is listed over the network.
	Tickets() ([]Ticket, error)
	// Move also clears the ticket's outcome, so a person's decision is used only once.
	Move(ticketID, stage, column string) error
}

type Memory struct {
	tickets []Ticket
}

func NewMemory(tickets []Ticket) *Memory {
	return &Memory{tickets: append([]Ticket(nil), tickets...)}
}

func (m *Memory) Tickets() ([]Ticket, error) {
	return append([]Ticket(nil), m.tickets...), nil
}

func (m *Memory) Move(ticketID, stage, column string) error {
	for i := range m.tickets {
		if m.tickets[i].ID == ticketID {
			m.tickets[i].Column = column
			m.tickets[i].Stage = stage
			m.tickets[i].Outcome = ""
			return nil
		}
	}
	return fmt.Errorf("ticket %q is not on the board", ticketID)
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

// File is a board kept in a JSON file. Every move is saved at once, so a crash loses nothing.
type File struct {
	memory *Memory
	path   string
}

func OpenFile(path string) (*File, error) {
	tickets, err := LoadTickets(path)
	if err != nil {
		return nil, err
	}
	return &File{memory: NewMemory(tickets), path: path}, nil
}

func (f *File) Tickets() ([]Ticket, error) {
	return f.memory.Tickets()
}

func (f *File) Move(ticketID, stage, column string) error {
	if err := f.memory.Move(ticketID, stage, column); err != nil {
		return err
	}
	return f.save()
}

func (f *File) save() error {
	data, err := json.MarshalIndent(struct {
		Tickets []Ticket `json:"tickets"`
	}{f.memory.tickets}, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(f.path, append(data, '\n'))
}
