package config

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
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
		{"max attempts of zero", "max-attempts-zero.json", `stage "gate": maxAttempts must be 1 or more`},
		{"max attempts on a human stage", "max-attempts-on-human.json", `stage "help": maxAttempts does nothing on a human stage`},
		{"timeout that is not a duration", "timeout-not-a-duration.json", `stage "gate": timeout "ten minutes" is not a duration such as "10m"`},
		{"timeout of zero", "timeout-zero.json", `stage "gate": timeout must be above zero`},
		{"onTimeout without a timeout", "on-timeout-without-timeout.json", `stage "gate": onTimeout needs a timeout, or it can never run`},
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

func fingerprintStages() []Stage {
	return []Stage{
		{ID: "draft", Kind: KindScript, Column: "Draft", Run: "write",
			Skills:      []string{"write-draft"},
			Settings:    map[string]json.RawMessage{"threshold": json.RawMessage(`3`)},
			Transitions: []Transition{{When: "outcome == 'succeeded'", To: "done"}}},
		{ID: "done", Kind: KindDone, Column: "Done"},
	}
}

func TestFingerprintIsTheSameForTheSameStages(t *testing.T) {
	if Fingerprint(fingerprintStages()) != Fingerprint(fingerprintStages()) {
		t.Error("the same stages gave two different fingerprints")
	}
}

func TestFingerprintChangesWhenAnyPartOfAStageChanges(t *testing.T) {
	changes := map[string]func(stages []Stage){
		"a transition":    func(s []Stage) { s[0].Transitions[0].When = "outcome == 'failed'" },
		"a skill name":    func(s []Stage) { s[0].Skills = []string{"other-skill"} },
		"a setting":       func(s []Stage) { s[0].Settings["threshold"] = json.RawMessage(`4`) },
		"a column":        func(s []Stage) { s[1].Column = "Finished" },
		"the stage order": func(s []Stage) { s[0], s[1] = s[1], s[0] },
	}
	original := Fingerprint(fingerprintStages())
	for name, change := range changes {
		stages := fingerprintStages()
		change(stages)
		if Fingerprint(stages) == original {
			t.Errorf("changing %s did not change the fingerprint", name)
		}
	}
}

func TestAttemptLimitIsTheStagesOwnOrTheDefault(t *testing.T) {
	two := 2
	if got := (Stage{MaxAttempts: &two}).AttemptLimit(); got != 2 {
		t.Errorf("limit with maxAttempts 2 = %d, want 2", got)
	}
	if got := (Stage{}).AttemptLimit(); got != DefaultMaxAttempts || DefaultMaxAttempts != 3 {
		t.Errorf("limit with none set = %d, want the default of 3", got)
	}
}

func TestAStageWithoutMaxAttemptsKeepsItsFingerprint(t *testing.T) {
	encoded, err := json.Marshal(Stage{ID: "draft"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "maxAttempts") {
		t.Errorf("encoded stage %s names maxAttempts, which would change every saved fingerprint", encoded)
	}
}

func TestTimeoutLimitParsesTheDuration(t *testing.T) {
	limit, err := (Stage{Timeout: "90s"}).TimeoutLimit()
	if err != nil || limit != 90*time.Second {
		t.Errorf("TimeoutLimit() = %v, %v, want 90s", limit, err)
	}
	if limit, err := (Stage{}).TimeoutLimit(); err != nil || limit != 0 {
		t.Errorf("TimeoutLimit() with none set = %v, %v, want 0 (no limit)", limit, err)
	}
}

func TestAStageWithoutTimeoutKeepsItsFingerprint(t *testing.T) {
	encoded, err := json.Marshal(Stage{ID: "draft"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "timeout") {
		t.Errorf("encoded stage %s names timeout, which would change every saved fingerprint", encoded)
	}
}
