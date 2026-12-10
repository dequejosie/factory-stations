package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
	"github.com/dequejosie/factory-stations/internal/lockfile"
)

func runCommand(args ...string) (exitCode int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	exitCode = run(args, &out, &errOut)
	return exitCode, out.String(), errOut.String()
}

func TestValidatePrintsOkForGoodConfig(t *testing.T) {
	code, stdout, stderr := runCommand("validate", "../../testdata/good.json")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if strings.TrimSpace(stdout) != "ok" {
		t.Errorf("stdout = %q, want %q", stdout, "ok")
	}
}

func TestValidatePrintsEachErrorOnItsOwnLine(t *testing.T) {
	code, _, stderr := runCommand("validate", "../../testdata/invalid/two-mistakes.json")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d error lines, want 2: %q", len(lines), stderr)
	}
}

func TestUnknownCommandExitsWithUsageError(t *testing.T) {
	code, _, stderr := runCommand("fly")

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "usage:") {
		t.Errorf("stderr = %q, want a usage message", stderr)
	}
}

func TestGraphPrintsMermaidText(t *testing.T) {
	code, stdout, stderr := runCommand("graph", "../../testdata/good.json")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if !strings.HasPrefix(stdout, "flowchart TD\n") {
		t.Errorf("stdout = %q, want Mermaid text starting with %q", stdout, "flowchart TD")
	}
}

func TestGraphRefusesAnInvalidConfig(t *testing.T) {
	code, stdout, _ := runCommand("graph", "../../testdata/invalid/unknown-kind.json")

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
}

func TestDispatchDryRunPrintsDecisionsForTheExampleFactory(t *testing.T) {
	code, stdout, stderr := runCommand("dispatch", "--dry-run", "../../examples/three-stage.json", "../../examples/three-stage.board.json")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	for _, want := range []string{
		"post-1 in \"Write\" (stage write, script)\n",
		"  if outcome == 'succeeded' -> review\n",
		"  on error -> needs-attention\n",
		"post-2 in \"Review\" (stage review, human)\n  waits for a person\n",
		"post-3 in \"Published\" (stage published, done)\n  finished\n",
		"post-5 in \"Review\" (stage review, human)\n  post-5: review -> write (outcome \"changes-requested\")\n",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout is missing %q:\n%s", want, stdout)
		}
	}
}

func TestDispatchDryRunChangesNothing(t *testing.T) {
	const boardFile = "../../examples/three-stage.board.json"
	before, err := os.ReadFile(boardFile)
	if err != nil {
		t.Fatal(err)
	}

	runCommand("dispatch", "--dry-run", "../../examples/three-stage.json", boardFile)

	after, err := os.ReadFile(boardFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("the board file changed during a dry run")
	}
}

func TestDispatchDryRunRefusesAnInvalidConfig(t *testing.T) {
	code, _, _ := runCommand("dispatch", "--dry-run", "../../testdata/invalid/unknown-kind.json", "../../examples/three-stage.board.json")

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
}

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func copyOfExampleFactory(t *testing.T, boardJSON string) (configPath, boardPath string) {
	t.Helper()
	config, err := os.ReadFile("../../examples/three-stage.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	return writeFile(t, dir, "factory.json", string(config)), writeFile(t, dir, "board.json", boardJSON)
}

func columnsOnBoard(t *testing.T, boardPath string) map[string]string {
	t.Helper()
	tickets, err := board.LoadTickets(boardPath)
	if err != nil {
		t.Fatal(err)
	}
	columns := map[string]string{}
	for _, ticket := range tickets {
		columns[ticket.ID] = ticket.Column
	}
	return columns
}

func TestDispatchRunsStagesMovesTicketsAndSavesTheBoardAndCounts(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, `{"tickets":[
		{"id":"post-1","column":"Write"},
		{"id":"post-2","column":"Review","outcome":"approved"},
		{"id":"post-3","column":"Review"}]}`)

	code, stdout, stderr := runCommand("dispatch", configPath, boardPath)

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	for _, want := range []string{
		`post-1: write -> review (outcome "succeeded")`,
		`post-2: review -> published (outcome "approved")`,
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout is missing %q:\n%s", want, stdout)
		}
	}
	columns := columnsOnBoard(t, boardPath)
	if columns["post-1"] != "Review" || columns["post-2"] != "Published" || columns["post-3"] != "Review" {
		t.Errorf("columns on the saved board = %v", columns)
	}
	history, err := engine.LoadSaved(filepath.Join(filepath.Dir(boardPath), "board.history.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := history.Counts["post-1"]["write"].Attempts; got != 1 {
		t.Errorf("saved attempts for post-1 in write = %d, want 1", got)
	}
}

func TestDispatchUsesTheCountsSavedByTheRunBefore(t *testing.T) {
	dir := t.TempDir()
	configPath := writeFile(t, dir, "factory.json", `{"stages":[
		{"id":"flaky","name":"Flaky","kind":"script","column":"Flaky",
		 "run":"echo '{\"outcome\":\"failed\"}' > \"$STATIONS_RESULT_FILE\"",
		 "transitions":[
		   {"when":"outcome == 'failed' && failuresInARow >= 3","to":"help"},
		   {"when":"outcome == 'failed'","to":"flaky"}],
		 "onError":"help"},
		{"id":"help","name":"Help","kind":"human","column":"Help"}]}`)
	boardPath := writeFile(t, dir, "board.json", `{"tickets":[{"id":"T-1","column":"Flaky"}]}`)

	for run := 1; run <= 3; run++ {
		if code, _, stderr := runCommand("dispatch", configPath, boardPath); code != 0 {
			t.Fatalf("run %d: exit code = %d (stderr: %q)", run, code, stderr)
		}
	}

	if got := columnsOnBoard(t, boardPath)["T-1"]; got != "Help" {
		t.Errorf("T-1 is in %q after three separate runs that each failed, want Help", got)
	}
}

func TestDispatchSaysWhenThereIsNothingToDo(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, `{"tickets":[{"id":"post-3","column":"Review"}]}`)

	code, stdout, _ := runCommand("dispatch", configPath, boardPath)

	if code != 0 || !strings.Contains(stdout, "nothing to do") {
		t.Errorf("exit code = %d, stdout = %q, want 0 and %q", code, stdout, "nothing to do")
	}
}

func TestDispatchRefusesAnInvalidConfigAndTouchesNothing(t *testing.T) {
	dir := t.TempDir()
	configPath := writeFile(t, dir, "factory.json", `{"stages":[]}`)
	boardPath := writeFile(t, dir, "board.json", `{"tickets":[{"id":"T-1","column":"Write"}]}`)

	code, _, _ := runCommand("dispatch", configPath, boardPath)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "board.history.json")); err == nil {
		t.Error("a history file was written for an invalid config")
	}
}

func TestDispatchFailsForAMissingBoardFile(t *testing.T) {
	configPath, _ := copyOfExampleFactory(t, `{"tickets":[]}`)

	code, _, _ := runCommand("dispatch", configPath, filepath.Join(t.TempDir(), "none.json"))

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
}

func TestDryRunWritesNoHistoryFile(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, `{"tickets":[{"id":"post-1","column":"Write"}]}`)

	runCommand("dispatch", "--dry-run", configPath, boardPath)

	if _, err := os.Stat(filepath.Join(filepath.Dir(boardPath), "board.history.json")); err == nil {
		t.Error("a dry run wrote a history file")
	}
}

func TestDryRunUsesTheSavedCounts(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, `{"tickets":[{"id":"post-1","column":"Review","outcome":"approved"}]}`)
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	needsThirdAttempt := strings.Replace(string(config), "outcome == 'approved'", "outcome == 'approved' && attempts >= 3", 1)
	writeFile(t, filepath.Dir(configPath), "factory.json", needsThirdAttempt)
	writeFile(t, filepath.Dir(boardPath), "board.history.json", `{"post-1":{"review":{"attempts":2,"failuresInARow":0}}}`)

	_, stdout, _ := runCommand("dispatch", "--dry-run", configPath, boardPath)

	if !strings.Contains(stdout, "post-1: review -> published") {
		t.Errorf("dry run ignored the saved counts:\n%s", stdout)
	}
}

const oneTicketInWrite = `{"tickets":[{"id":"post-1","column":"Write"}]}`

func holdLockFor(t *testing.T, boardPath string) {
	t.Helper()
	lock, err := lockfile.Acquire(strings.TrimSuffix(boardPath, ".json") + ".lock")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lock.Release() })
}

func TestDispatchRefusesToRunWhileAnotherRunHoldsTheLock(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	holdLockFor(t, boardPath)

	code, stdout, stderr := runCommand("dispatch", configPath, boardPath)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "another dispatch is running") {
		t.Errorf("stderr = %q, want it to say another dispatch is running", stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
	if got := columnsOnBoard(t, boardPath)["post-1"]; got != "Write" {
		t.Errorf("post-1 is in %q, want it left in Write", got)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(boardPath), "board.history.json")); err == nil {
		t.Error("a refused run wrote a history file")
	}
}

func TestDispatchDryRunIgnoresTheLock(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	holdLockFor(t, boardPath)

	code, _, stderr := runCommand("dispatch", "--dry-run", configPath, boardPath)

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
}

func TestDispatchReleasesTheLockAfterARun(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)

	runCommand("dispatch", configPath, boardPath)

	if _, err := os.Stat(filepath.Join(filepath.Dir(boardPath), "board.lock")); err == nil {
		t.Error("the lock file is still there after the run")
	}
}

func TestDispatchReleasesTheLockWhenTheRunFails(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, `not json`)

	code, _, _ := runCommand("dispatch", configPath, boardPath)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(boardPath), "board.lock")); err == nil {
		t.Error("the lock file is still there after a failed run")
	}
}

func changeOneCondition(t *testing.T, configPath string) {
	t.Helper()
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Dir(configPath), "factory.json",
		strings.Replace(string(config), "outcome == 'approved'", "outcome == 'accepted'", 1))
}

func TestDispatchStoresTheConfigFingerprintAndKeepsGoingWhenItIsTheSame(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)

	runCommand("dispatch", configPath, boardPath)
	code, _, stderr := runCommand("dispatch", configPath, boardPath)

	if code != 0 {
		t.Fatalf("second run: exit code = %d (stderr: %q)", code, stderr)
	}
	saved, err := engine.LoadSaved(filepath.Join(filepath.Dir(boardPath), "board.history.json"))
	if err != nil || saved.ConfigFingerprint == "" {
		t.Errorf("saved = %+v, %v, want a stored fingerprint", saved, err)
	}
}

func TestDispatchRefusesAChangedConfigAndChangesNothing(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	runCommand("dispatch", configPath, boardPath)
	changeOneCondition(t, configPath)
	columnsBefore := columnsOnBoard(t, boardPath)

	code, _, stderr := runCommand("dispatch", configPath, boardPath)

	if code != 1 || !strings.Contains(stderr, "config changed") || !strings.Contains(stderr, "--accept-config") {
		t.Errorf("exit code = %d, stderr = %q, want 1 and a message about the changed config", code, stderr)
	}
	if got := columnsOnBoard(t, boardPath)["post-1"]; got != columnsBefore["post-1"] {
		t.Errorf("post-1 moved to %q although the run was refused", got)
	}
}

func TestDispatchWithAcceptConfigGoesOnAndStoresTheNewFingerprint(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	runCommand("dispatch", configPath, boardPath)
	changeOneCondition(t, configPath)

	code, _, stderr := runCommand("dispatch", "--accept-config", configPath, boardPath)
	again, _, _ := runCommand("dispatch", configPath, boardPath)

	if code != 0 || again != 0 {
		t.Errorf("exit codes = %d, %d, want 0 and 0 (stderr: %q)", code, again, stderr)
	}
}

func TestDispatchAcceptsAnyConfigWhenNothingHasRunYet(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, `{"tickets":[]}`)
	runCommand("dispatch", configPath, boardPath)
	changeOneCondition(t, configPath)

	if code, _, stderr := runCommand("dispatch", configPath, boardPath); code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
}

func TestDryRunReportsAChangedConfigExitsZeroAndWritesNothing(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	runCommand("dispatch", configPath, boardPath)
	changeOneCondition(t, configPath)
	historyPath := filepath.Join(filepath.Dir(boardPath), "board.history.json")
	before, _ := os.ReadFile(historyPath)

	code, stdout, _ := runCommand("dispatch", "--dry-run", configPath, boardPath)

	if code != 0 || !strings.Contains(stdout, "config changed") {
		t.Errorf("exit code = %d, stdout = %q, want 0 and a note about the changed config", code, stdout)
	}
	if after, _ := os.ReadFile(historyPath); string(after) != string(before) {
		t.Error("the dry run changed the history file")
	}
}

func TestDispatchLogsEachDecisionWithTheConditionThatMatched(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)

	runCommand("dispatch", configPath, boardPath)

	log, err := os.ReadFile(filepath.Join(filepath.Dir(boardPath), "board.events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], `"matched":"outcome == 'succeeded'"`) || !strings.Contains(lines[0], `"column":"Review"`) {
		t.Errorf("event log = %q, want one line naming the matched condition and the column", log)
	}
}

func TestDryRunWritesNoEventLog(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)

	runCommand("dispatch", "--dry-run", configPath, boardPath)

	if _, err := os.Stat(filepath.Join(filepath.Dir(boardPath), "board.events.jsonl")); err == nil {
		t.Error("a dry run wrote an event log")
	}
}

func TestDispatchStopsAStageThatAlwaysLoopsAfterTheAttemptLimit(t *testing.T) {
	dir := t.TempDir()
	configPath := writeFile(t, dir, "factory.json", `{"stages":[
		{"id":"loop","name":"Loop","kind":"script","column":"Loop","run":"echo '{\"outcome\":\"succeeded\"}' > \"$STATIONS_RESULT_FILE\"",
		 "maxAttempts":2,"transitions":[{"when":"outcome == 'succeeded'","to":"loop"}],"onError":"help"},
		{"id":"help","name":"Help","kind":"human","column":"Help"}]}`)
	boardPath := writeFile(t, dir, "board.json", `{"tickets":[{"id":"T-1","column":"Loop"}]}`)

	for run := 1; run <= 3; run++ {
		if code, _, stderr := runCommand("dispatch", configPath, boardPath); code != 0 {
			t.Fatalf("run %d: exit code = %d (stderr: %q)", run, code, stderr)
		}
	}

	if got := columnsOnBoard(t, boardPath)["T-1"]; got != "Help" {
		t.Errorf("T-1 is in %q after three separate runs, want Help once the limit of 2 was reached", got)
	}
}

func TestDispatchMovesATimedOutTicketToTheOnTimeoutStageQuickly(t *testing.T) {
	dir := t.TempDir()
	configPath := writeFile(t, dir, "factory.json", `{"stages":[
		{"id":"slow","name":"Slow","kind":"script","column":"Slow","run":"sleep 30","timeout":"1s",
		 "transitions":[{"when":"outcome == 'succeeded'","to":"help"}],"onTimeout":"too-slow","onError":"help"},
		{"id":"too-slow","name":"Too slow","kind":"human","column":"Too slow"},
		{"id":"help","name":"Help","kind":"human","column":"Help"}]}`)
	boardPath := writeFile(t, dir, "board.json", `{"tickets":[{"id":"T-1","column":"Slow"}]}`)
	started := time.Now()

	code, stdout, stderr := runCommand("dispatch", configPath, boardPath)

	if code != 0 {
		t.Fatalf("exit code = %d (stderr: %q)", code, stderr)
	}
	if got := columnsOnBoard(t, boardPath)["T-1"]; got != "Too slow" {
		t.Errorf("T-1 is in %q, want Too slow\n%s", got, stdout)
	}
	if elapsed := time.Since(started); elapsed > 10*time.Second {
		t.Errorf("dispatch took %v for a 1s limit", elapsed)
	}
}

func TestRouterSendsEachKindToItsOwnRunner(t *testing.T) {
	var ranOn []string
	runnerNamed := func(name string) engine.Runner {
		return engine.RunnerFunc(func(engine.RunRequest) (engine.Result, error) {
			ranOn = append(ranOn, name)
			return engine.Result{}, nil
		})
	}
	router := routeByKind(map[config.Kind]engine.Runner{
		config.KindScript: runnerNamed("script runner"),
		config.KindAgent:  runnerNamed("agent runner"),
	})

	router.Run(engine.RunRequest{Stage: config.Stage{Kind: config.KindAgent}})
	router.Run(engine.RunRequest{Stage: config.Stage{Kind: config.KindScript}})

	if !slices.Equal(ranOn, []string{"agent runner", "script runner"}) {
		t.Errorf("ran on %v, want the agent runner and then the script runner", ranOn)
	}
}

func TestRouterReturnsAnErrorForAKindWithNoRunner(t *testing.T) {
	router := routeByKind(map[config.Kind]engine.Runner{})

	_, err := router.Run(engine.RunRequest{Stage: config.Stage{ID: "gate", Kind: config.KindHuman}})

	if err == nil || !strings.Contains(err.Error(), "human") {
		t.Errorf("err = %v, want an error naming the kind human", err)
	}
}

func TestDispatchMovesATicketThroughAnAgentStageRunByTheConfiguredCommand(t *testing.T) {
	dir := t.TempDir()
	configPath := writeFile(t, dir, "factory.json", `{
	  "agentCommand": "echo '{\"outcome\":\"succeeded\",\"cost\":0.25}' > \"$STATIONS_RESULT_FILE\"",
	  "stages": [
	    { "id": "think", "name": "Think", "kind": "agent", "column": "Think", "skills": ["small-skill"], "timeout": "1m",
	      "transitions": [ { "when": "outcome == 'succeeded'", "to": "review" } ], "onError": "review" },
	    { "id": "review", "name": "Review", "kind": "human", "column": "Review" }
	  ]}`)
	boardPath := writeFile(t, dir, "board.json", `{"tickets":[{"id":"T-1","column":"Think"}]}`)

	code, stdout, stderr := runCommand("dispatch", configPath, boardPath)

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if want := `T-1: think -> review (outcome "succeeded")`; !strings.Contains(stdout, want) {
		t.Errorf("stdout is missing %q:\n%s", want, stdout)
	}
	if got := columnsOnBoard(t, boardPath)["T-1"]; got != "Review" {
		t.Errorf("T-1 is in %q, want Review", got)
	}
}
