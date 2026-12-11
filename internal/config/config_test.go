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
	loaded, err := Load("../../testdata/good.json")
	if err != nil {
		t.Fatalf("failed to load stages: %v", err)
	}
	stages := loaded.Stages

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
		{"duplicate name", "duplicate-name.json", `stage "help": name "Gate" is already used by stage "gate"`},
		{"missing name", "missing-name.json", `stage "help": name is required`},
		{"max attempts of zero", "max-attempts-zero.json", `stage "gate": maxAttempts must be 1 or more`},
		{"max attempts on a human stage", "max-attempts-on-human.json", `stage "help": maxAttempts does nothing on a human stage`},
		{"timeout that is not a duration", "timeout-not-a-duration.json", `stage "gate": timeout "ten minutes" is not a duration such as "10m"`},
		{"timeout of zero", "timeout-zero.json", `stage "gate": timeout must be above zero`},
		{"onTimeout without a timeout", "on-timeout-without-timeout.json", `stage "gate": onTimeout needs a timeout, or it can never run`},
		{"agent stage without an agentCommand", "agent-without-command.json", `stage "gate": kind agent needs agentCommand`},
		{"agent stage without a timeout", "agent-without-timeout.json", `stage "gate": kind agent needs a timeout`},
		{"agent stage straight to done", "agent-straight-to-done.json", `stage "gate": an agent's success cannot go straight to done stage "done"`},
		{"repos without reposDir", "repos-without-repos-dir.json", `repos needs reposDir`},
		{"repos without workRoot", "repos-without-work-root.json", `repos needs workRoot`},
		{"a repo listed twice", "repeated-repo.json", `repo "app" is listed twice`},
		{"two repos with the same variable", "repos-with-the-same-variable.json", `repos "web-app" and "web_app" both give the variable STATIONS_REPO_PATH_WEB_APP`},
		{"a repo name that is not a folder name", "repo-name-not-a-folder-name.json", `repo "../app": a repo name must be a single folder name`},
		{"a factory name that cannot be part of a file name", "bad-factory-name.json", `factory "bug fix/1": a factory name may use only letters, digits, - and _`},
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
	for _, want := range []string{`unknown kind "scirpt"`, `name "Gate" is already used`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("got error %q, want it to also contain %q", err, want)
		}
	}
}

func TestStagesMayShareAColumn(t *testing.T) {
	config := Config{Stages: []Stage{
		{ID: "gate", Name: "Gate", Kind: KindScript, Column: "Working", Run: "true", Transitions: []Transition{{When: "outcome == 'succeeded'", To: "help"}}},
		{ID: "help", Name: "Help", Kind: KindHuman, Column: "Working"},
	}}

	if err := Validate(config); err != nil {
		t.Errorf("Validate() = %v, want no error", err)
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

func fingerprintConfig() Config {
	return Config{Stages: fingerprintStages()}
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
	if Fingerprint(fingerprintConfig()) != Fingerprint(fingerprintConfig()) {
		t.Error("the same stages gave two different fingerprints")
	}
}

func TestFingerprintOfAFixedConfigNeverChanges(t *testing.T) {
	const savedInEveryHistoryFile = "95d3b740214d93dff753b9c72af9ff4279c6020d112c650bf703e4ff74264700"
	if got := Fingerprint(fingerprintConfig()); got != savedInEveryHistoryFile {
		t.Errorf("Fingerprint() = %s, want %s. The stage encoding changed, so every saved history would refuse its config. "+
			"Give a new optional field omitempty", got, savedInEveryHistoryFile)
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
	original := Fingerprint(fingerprintConfig())
	for name, change := range changes {
		changed := fingerprintConfig()
		change(changed.Stages)
		if Fingerprint(changed) == original {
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

func TestTimeoutLimitParsesTheDuration(t *testing.T) {
	limit, err := (Stage{Timeout: "90s"}).TimeoutLimit()
	if err != nil || limit != 90*time.Second {
		t.Errorf("TimeoutLimit() = %v, %v, want 90s", limit, err)
	}
	if limit, err := (Stage{}).TimeoutLimit(); err != nil || limit != 0 {
		t.Errorf("TimeoutLimit() with none set = %v, %v, want 0 (no limit)", limit, err)
	}
}

func TestFingerprintChangesWhenTheAgentCommandChanges(t *testing.T) {
	withCommand := fingerprintConfig()
	withCommand.AgentCommand = "claude -p \"$STATIONS_PROMPT\""

	if Fingerprint(withCommand) == Fingerprint(fingerprintConfig()) {
		t.Error("adding an agentCommand did not change the fingerprint")
	}
}

func TestFingerprintChangesWhenTheRepoFieldsChange(t *testing.T) {
	withRepos := func() Config {
		config := fingerprintConfig()
		config.Repos, config.ReposDir, config.WorkRoot = []string{"app", "web"}, "/clones", "/work"
		return config
	}
	changes := map[string]func(config *Config){
		"repos":    func(c *Config) { c.Repos = []string{"app"} },
		"reposDir": func(c *Config) { c.ReposDir = "/other-clones" },
		"workRoot": func(c *Config) { c.WorkRoot = "/other-work" },
	}
	if Fingerprint(withRepos()) == Fingerprint(fingerprintConfig()) {
		t.Error("adding repos did not change the fingerprint")
	}
	for name, change := range changes {
		changed := withRepos()
		change(&changed)
		if Fingerprint(changed) == Fingerprint(withRepos()) {
			t.Errorf("changing %s did not change the fingerprint", name)
		}
	}
}

func TestFingerprintOfAFixedConfigWithReposNeverChanges(t *testing.T) {
	const savedInHistoryFilesWithRepos = "32b1ea9c00e508220b7814863a2680772dbf0a6f1c3b2f80e42bd08b64c9c743"
	config := fingerprintConfig()
	config.Repos, config.ReposDir, config.WorkRoot = []string{"app", "web"}, "/clones", "/work"

	if got := Fingerprint(config); got != savedInHistoryFilesWithRepos {
		t.Errorf("Fingerprint() = %s, want %s. A config with repos now hashes differently, so its saved history would refuse it", got, savedInHistoryFilesWithRepos)
	}
}

func TestFingerprintChangesWhenTheFactoryOrTheIntakeColumnIsSet(t *testing.T) {
	withFactory := fingerprintConfig()
	withFactory.Factory = "bug-fix"
	withIntake := fingerprintConfig()
	withIntake.IntakeColumn = "Ready"
	otherFactory := fingerprintConfig()
	otherFactory.Factory = "triage"

	original := Fingerprint(fingerprintConfig())
	if Fingerprint(withFactory) == original || Fingerprint(withIntake) == original {
		t.Error("setting factory or intakeColumn did not change the fingerprint")
	}
	if Fingerprint(withFactory) == Fingerprint(otherFactory) {
		t.Error("two factory names gave the same fingerprint")
	}
}

func TestAConfigUsesTheStageFieldWhenItNamesAFactoryOrStagesShareAColumn(t *testing.T) {
	sharing := fingerprintConfig()
	sharing.Stages[1].Column = sharing.Stages[0].Column
	named := fingerprintConfig()
	named.Factory = "bug-fix"

	if fingerprintConfig().UsesStageField() {
		t.Error("a config with one column per stage and no factory uses the Stage field")
	}
	if !sharing.UsesStageField() {
		t.Error("a config whose stages share a column does not use the Stage field")
	}
	if !named.UsesStageField() {
		t.Error("a config with a factory does not use the Stage field")
	}
}

func TestRepoPathVariableIsTheNameInCapitalsWithDashesAsUnderscores(t *testing.T) {
	if got := RepoPathVariable("my-web-app"); got != "STATIONS_REPO_PATH_MY_WEB_APP" {
		t.Errorf("RepoPathVariable(my-web-app) = %q", got)
	}
}

func TestAConfigWithReposIsValid(t *testing.T) {
	config := Config{Repos: []string{"app", "web-app"}, ReposDir: "/clones", WorkRoot: "/work", Stages: []Stage{
		{ID: "gate", Name: "Gate", Kind: KindScript, Column: "Gate", Run: "true", Transitions: []Transition{{When: "outcome == 'succeeded'", To: "help"}}},
		{ID: "help", Name: "Help", Kind: KindHuman, Column: "Help"},
	}}

	if err := Validate(config); err != nil {
		t.Errorf("Validate() = %v, want no error", err)
	}
}

func TestAnAgentStageMayGoToDoneThroughAScriptStage(t *testing.T) {
	config := Config{AgentCommand: "ai", Stages: []Stage{
		{ID: "gate", Name: "Gate", Kind: KindAgent, Column: "Gate", Skills: []string{"check"}, Timeout: "10m", OnError: "help",
			Transitions: []Transition{{When: "outcome == 'succeeded'", To: "verify"}}},
		{ID: "verify", Name: "Verify", Kind: KindScript, Column: "Verify", Run: "true", OnError: "help",
			Transitions: []Transition{{When: "outcome == 'succeeded'", To: "done"}}},
		{ID: "help", Name: "Help", Kind: KindHuman, Column: "Help"},
		{ID: "done", Name: "Done", Kind: KindDone, Column: "Done"},
	}}

	if err := Validate(config); err != nil {
		t.Errorf("Validate() = %v, want no error", err)
	}
}

func TestConditionEnvFillsEveryVariableAWhenMayUse(t *testing.T) {
	condition, err := Transition{When: "outcome == 'failed' && attempts == 2 && failuresInARow == 1"}.Condition()
	if err != nil {
		t.Fatal(err)
	}

	if !condition.Eval(ConditionEnv(OutcomeFailed, 2, 1)) {
		t.Error("ConditionEnv(failed, 2, 1) did not satisfy a condition on all three variables")
	}
}

func TestConditionEnvHasAValueForEveryVariableInTheSchema(t *testing.T) {
	env := ConditionEnv(OutcomeSucceeded, 1, 0)

	for name := range conditionVariables {
		if _, filled := env[name]; !filled {
			t.Errorf("ConditionEnv leaves the variable %q empty", name)
		}
	}
}
