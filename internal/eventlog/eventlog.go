// Package eventlog keeps a permanent record of every decision, one JSON line each,
// so a ticket's surprising move can be explained after the run that made it.
package eventlog

import (
	"encoding/json"
	"os"
	"time"

	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
)

type event struct {
	Time    string `json:"time"`
	Ticket  string `json:"ticket"`
	Stage   string `json:"stage,omitempty"`
	Outcome string `json:"outcome,omitempty"`
	Matched string `json:"matched,omitempty"`
	Reason  string `json:"reason,omitempty"`
	Column  string `json:"column,omitempty"`
}

// Append adds one line for each decision. With no decisions it creates no file.
func Append(path string, at time.Time, stages []config.Stage, decisions []engine.Decision) error {
	if len(decisions) == 0 {
		return nil
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	for _, decision := range decisions {
		line := event{
			Time: at.UTC().Format(time.RFC3339), Ticket: decision.TicketID, Stage: decision.From,
			Outcome: decision.Outcome, Matched: decision.Matched, Reason: decision.Reason, Column: decision.TargetColumn(stages),
		}
		if err := encoder.Encode(line); err != nil {
			file.Close()
			return err
		}
	}
	return file.Close()
}
