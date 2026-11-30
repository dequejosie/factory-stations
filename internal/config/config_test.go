package config

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadReturnsStagesInOrder(t *testing.T) {
	stages, err := Load("../../testdata/good.json")
	if err != nil {
		t.Fatalf("failed to load stages: %v", err)
	}

	wantIDs := []string{"draft", "review", "needs-attention", "done"}
	if len(stages) != len(wantIDs) {
		t.Fatalf("got %d stages, want %d", len(stages), len(wantIDs))
	}
	for i, wantID := range wantIDs {
		if stages[i].ID != wantID {
			t.Errorf("stage %d: got id %q, want %q", i+1, stages[i].ID, wantID)
		}
	}
}

func TestLoadRejectsInvalidConfigs(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr string
	}{
		{"unknown kind", "unknown-kind.json", `stage "gate": unknown kind "scirpt"`},
		{"unknown transition target", "unknown-target.json", `stage "gate", transition 2: unknown target "reveiw"`},
		{"unknown onError target", "unknown-on-error-target.json", `stage "gate": unknown onError target "nowhere"`},
		{"duplicate id", "duplicate-id.json", `stage "gate": duplicate id`},
		{"missing id", "missing-id.json", `stage 4: id is required`},
		{"unreachable stage", "unreachable-stage.json", `stage "orphan": cannot be reached from the first stage`},
		{"no path to a human stage", "no-path-to-human.json", `stage "sink": no path to a human stage`},
		{"manual entry from a script stage", "manual-entry.json", `stage "gate", transition 1: "approve" is manual-entry, so only a person can move a ticket there`},
		{"agent without skills", "agent-without-skills.json", `stage "gate": kind agent needs skills`},
		{"script without run", "script-without-run.json", `stage "gate": kind script needs run`},
		{"condition that does not parse", "bad-condition.json", `stage "gate", transition 1: invalid condition`},
		{"duplicate column", "duplicate-column.json", `stage "help": column "Gate" is already used by stage "gate"`},
		{"no stages", "no-stages.json", `no stages`},
		{"misspelled key", "unknown-key.json", `unknown field "transitons"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(filepath.Join("../../testdata/invalid", tt.file))
			if err == nil {
				t.Fatalf("got no error, want one containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got error %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadReportsEveryError(t *testing.T) {
	_, err := Load("../../testdata/invalid/two-mistakes.json")
	if err == nil {
		t.Fatal("got no error")
	}
	for _, want := range []string{`unknown kind "scirpt"`, `column "Gate" is already used`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("got error %q, want it to also contain %q", err, want)
		}
	}
}

func TestExitsListTransitionsThenErrorThenTimeout(t *testing.T) {
	stage := Stage{
		Transitions: []Transition{{When: "outcome == 'a'", To: "x"}, {When: "outcome == 'b'", To: "y"}},
		OnError:     "e",
		OnTimeout:   "t",
	}

	got := stage.Exits()

	want := []Exit{
		{Label: "outcome == 'a'", To: "x"},
		{Label: "outcome == 'b'", To: "y"},
		{Label: "error", To: "e", IsFallback: true},
		{Label: "timeout", To: "t", IsFallback: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Exits() = %+v, want %+v", got, want)
	}
}

func TestExitsSkipsFallbacksThatAreNotSet(t *testing.T) {
	if got := (Stage{}).Exits(); len(got) != 0 {
		t.Errorf("Exits() = %+v, want none", got)
	}
}

func TestTransitionConditionKnowsTheVariablesAWhenMayUse(t *testing.T) {
	if _, err := (Transition{When: "outcome == 'failed' && failuresInARow >= attempts"}).Condition(); err != nil {
		t.Errorf("Condition() = %v, want no error", err)
	}
	if _, err := (Transition{When: "priority > 1"}).Condition(); err == nil {
		t.Error("Condition() accepted a variable no stage result provides")
	}
}
