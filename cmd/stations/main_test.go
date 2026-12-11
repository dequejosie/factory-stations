package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
	"github.com/dequejosie/factory-stations/internal/historyfile"
	"github.com/dequejosie/factory-stations/internal/lockfile"
	"github.com/dequejosie/factory-stations/internal/workdir/gittest"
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
		"post-5 in \"Review\" (stage review, human)\n  post-5: review -> write (outcome \"changes-requested\") in column \"Write\"\n",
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
	history, err := historyfile.Load(filepath.Join(filepath.Dir(boardPath), "board.history.json"))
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

func lockPathOfBoard(boardPath string) string {
	return strings.TrimSuffix(boardPath, ".json") + ".lock"
}

func holdLockFor(t *testing.T, boardPath string) {
	t.Helper()
	lock, err := lockfile.Acquire(lockPathOfBoard(boardPath))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lock.Release() })
}

func TestDispatchRefusesToRunWhileAnotherRunHoldsTheLock(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	holdLockFor(t, boardPath)

	code, stdout, stderr := runCommand("dispatch", configPath, boardPath)

	if code != 3 {
		t.Errorf("exit code = %d, want 3", code)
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

// A script retries on exit 3, so a lock that cannot be taken for another reason must not look held.
// A non-empty folder at the lock path is such a reason: it cannot be read or removed.
func TestDispatchExitsOneWhenTheLockFileCannotBeTaken(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	if err := os.MkdirAll(filepath.Join(lockPathOfBoard(boardPath), "x"), 0o755); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runCommand("dispatch", configPath, boardPath)

	if code != 1 || strings.Contains(stderr, "another dispatch is running") {
		t.Errorf("exit code = %d, stderr = %q, want 1 and no word of another dispatch", code, stderr)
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
	saved, err := historyfile.Load(filepath.Join(filepath.Dir(boardPath), "board.history.json"))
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

	if code != 4 || !strings.Contains(stderr, "config changed") || !strings.Contains(stderr, "--accept-config") {
		t.Errorf("exit code = %d, stderr = %q, want 4 and a message about the changed config", code, stderr)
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

type repoFactory struct {
	configPath, boardPath, reposDir, workRoot string
}

// newRepoFactory makes two throwaway repos and a factory whose first stage commits an edit in each,
// and whose second stage checks both edits from the ticket's folder and pushes the branches.
func newRepoFactory(t *testing.T, boardJSON string) repoFactory {
	t.Helper()
	gittest.Isolate(t)
	dir := t.TempDir()
	reposDir, workRoot := filepath.Join(dir, "clones"), filepath.Join(dir, "work")
	gittest.Clone(t, reposDir, "app")
	gittest.Clone(t, reposDir, "web-app")
	configPath := writeFile(t, dir, "factory.json", `{
	  "repos": ["app", "web-app"], "reposDir": "`+reposDir+`", "workRoot": "`+workRoot+`",
	  "stages": [
	    { "id": "edit", "name": "Edit", "kind": "script", "column": "Edit",
	      "run": "for repo in \"$STATIONS_REPO_PATH_APP\" \"$STATIONS_REPO_PATH_WEB_APP\"; do echo edited >> \"$repo/README.md\" && git -C \"$repo\" commit -qam edit || exit 1; done; echo '{\"outcome\":\"succeeded\"}' > \"$STATIONS_RESULT_FILE\"",
	      "transitions": [ { "when": "outcome == 'succeeded'", "to": "check" } ], "onError": "help" },
	    { "id": "check", "name": "Check", "kind": "script", "column": "Check",
	      "run": "grep -q edited app/README.md && grep -q edited web-app/README.md && git -C app push -q origin HEAD && git -C web-app push -q origin HEAD && echo '{\"outcome\":\"succeeded\"}' > \"$STATIONS_RESULT_FILE\"",
	      "transitions": [ { "when": "outcome == 'succeeded'", "to": "review" } ], "onError": "help" },
	    { "id": "review", "name": "Review", "kind": "human", "column": "Review",
	      "transitions": [ { "when": "outcome == 'approved'", "to": "done" } ] },
	    { "id": "help", "name": "Help", "kind": "human", "column": "Help" },
	    { "id": "done", "name": "Done", "kind": "done", "column": "Done" }
	  ]}`)
	return repoFactory{configPath: configPath, boardPath: writeFile(t, dir, "board.json", boardJSON), reposDir: reposDir, workRoot: workRoot}
}

func mustDispatchOK(t *testing.T, args ...string) string {
	t.Helper()
	code, stdout, stderr := runCommand(append([]string{"dispatch"}, args...)...)
	if code != 0 {
		t.Fatalf("dispatch %v: exit code = %d (stderr: %q, stdout: %q)", args, code, stderr, stdout)
	}
	return stdout
}

func (f repoFactory) branchesLeft(t *testing.T, branch string) []string {
	t.Helper()
	var left []string
	for _, repo := range []string{"app", "web-app"} {
		if gittest.BranchExists(t, filepath.Join(f.reposDir, repo), branch) {
			left = append(left, repo)
		}
	}
	return left
}

func TestDispatchRunsStagesInTheTicketsFolderAndCleansItUpAtDone(t *testing.T) {
	f := newRepoFactory(t, `{"tickets":[{"id":"owner/repo#12","column":"Edit"}]}`)
	ticketFolder := filepath.Join(f.workRoot, "owner-repo-12")

	mustDispatchOK(t, f.configPath, f.boardPath)
	stdout := mustDispatchOK(t, f.configPath, f.boardPath)

	if got := columnsOnBoard(t, f.boardPath)["owner/repo#12"]; got != "Review" {
		t.Fatalf("the ticket is in %q, want Review after the edit and check stages\n%s", got, stdout)
	}
	if left := f.branchesLeft(t, "owner-repo-12"); len(left) != 2 {
		t.Errorf("the ticket's branch is in %v, want both repos while it waits for a person", left)
	}
	if _, err := os.Stat(ticketFolder); err != nil {
		t.Errorf("the ticket folder is gone while the ticket waits for a person: %v", err)
	}

	writeFile(t, filepath.Dir(f.boardPath), "board.json", `{"tickets":[{"id":"owner/repo#12","column":"Review","outcome":"approved"}]}`)
	stdout = mustDispatchOK(t, f.configPath, f.boardPath)

	if _, err := os.Stat(ticketFolder); err == nil {
		t.Errorf("the ticket folder is still there after done\n%s", stdout)
	}
	if left := f.branchesLeft(t, "owner-repo-12"); len(left) != 0 {
		t.Errorf("the ticket's branch is still in %v after done", left)
	}
}

func TestDispatchDryRunLeavesTheWorkFolderAndClonesAsTheyWere(t *testing.T) {
	f := newRepoFactory(t, `{"tickets":[{"id":"T-1","column":"Edit"}]}`)
	mustDispatchOK(t, f.configPath, f.boardPath)
	writeFile(t, filepath.Dir(f.boardPath), "board.json", `{"tickets":[{"id":"T-1","column":"Done"},{"id":"T-2","column":"Edit"}]}`)
	before := f.snapshot(t)

	mustDispatchOK(t, "--dry-run", f.configPath, f.boardPath)

	if after := f.snapshot(t); after != before {
		t.Errorf("the dry run changed the work folder or the clones:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestDispatchCleansUpATicketAPersonMovedToDone(t *testing.T) {
	f := newRepoFactory(t, `{"tickets":[{"id":"T-1","column":"Edit"}]}`)
	mustDispatchOK(t, f.configPath, f.boardPath)
	gittest.Run(t, filepath.Join(f.reposDir, "app"), "push", "-q", "origin", "T-1")
	gittest.Run(t, filepath.Join(f.reposDir, "web-app"), "push", "-q", "origin", "T-1")
	writeFile(t, filepath.Dir(f.boardPath), "board.json", `{"tickets":[{"id":"T-1","column":"Done"}]}`)

	stdout := mustDispatchOK(t, f.configPath, f.boardPath)

	if _, err := os.Stat(filepath.Join(f.workRoot, "T-1")); err == nil {
		t.Errorf("the ticket folder is still there\n%s", stdout)
	}
	if left := f.branchesLeft(t, "T-1"); len(left) != 0 {
		t.Errorf("the ticket's branch is still in %v", left)
	}
}

// snapshot lists every file in the work folder, and each clone's refs, worktrees and last fetch.
func (f repoFactory) snapshot(t *testing.T) string {
	t.Helper()
	var out strings.Builder
	filepath.WalkDir(f.workRoot, func(path string, _ os.DirEntry, _ error) error {
		fmt.Fprintln(&out, path)
		return nil
	})
	for _, repo := range []string{"app", "web-app"} {
		clone := filepath.Join(f.reposDir, repo)
		fmt.Fprintln(&out, gittest.Run(t, clone, "for-each-ref"))
		fmt.Fprintln(&out, gittest.Run(t, clone, "worktree", "list", "--porcelain"))
		if info, err := os.Stat(filepath.Join(clone, ".git", "FETCH_HEAD")); err == nil {
			fmt.Fprintln(&out, "fetched at", info.ModTime())
		}
	}
	return out.String()
}

func TestDispatchTellsStageCommandsWhereTheConfigIs(t *testing.T) {
	dir := t.TempDir()
	seenCopy := filepath.Join(dir, "config-dir-seen.txt")
	configPath := writeFile(t, dir, "factory.json", `{"stages":[
		{"id":"look","name":"Look","kind":"script","column":"Look",
		 "run":"printf %s \"$STATIONS_CONFIG_DIR\" > `+seenCopy+`; echo '{\"outcome\":\"succeeded\"}' > \"$STATIONS_RESULT_FILE\"",
		 "transitions":[{"when":"outcome == 'succeeded'","to":"help"}]},
		{"id":"help","name":"Help","kind":"human","column":"Help"}]}`)
	boardPath := writeFile(t, dir, "board.json", `{"tickets":[{"id":"T-1","column":"Look"}]}`)

	code, _, stderr := runCommand("dispatch", configPath, boardPath)

	if code != 0 {
		t.Fatalf("exit code = %d (stderr: %q)", code, stderr)
	}
	seen, err := os.ReadFile(seenCopy)
	if err != nil {
		t.Fatal(err)
	}
	wantDir, _ := filepath.EvalSymlinks(dir)
	gotDir, _ := filepath.EvalSymlinks(string(seen))
	if gotDir != wantDir {
		t.Errorf("STATIONS_CONFIG_DIR = %q, want %q", seen, dir)
	}
}

// copyOfExampleFactoryOnASharedBoard gives the example a factory name, and puts its human Review stage in the Write column.
func copyOfExampleFactoryOnASharedBoard(t *testing.T, boardJSON string) (configPath, boardPath string) {
	t.Helper()
	example, err := os.ReadFile("../../examples/three-stage.json")
	if err != nil {
		t.Fatal(err)
	}
	shared := strings.Replace(string(example), `"column": "Review"`, `"column": "Write"`, 1)
	shared = strings.Replace(shared, "{", `{ "factory": "blog",`, 1)
	dir := t.TempDir()
	return writeFile(t, dir, "factory.json", shared), writeFile(t, dir, "board.json", boardJSON)
}

const ticketsOfTwoFactoriesAndNone = `{"tickets":[
	{"id":"post-1","column":"Write","factory":"blog"},
	{"id":"post-2","column":"Write","factory":"podcast"},
	{"id":"post-3","column":"Write"},
	{"id":"post-4","column":"Write","stage":"Review","factory":"blog","outcome":"approved"}]}`

func TestDispatchWithAFactoryRunsOnlyTheTicketsThatCarryIt(t *testing.T) {
	configPath, boardPath := copyOfExampleFactoryOnASharedBoard(t, ticketsOfTwoFactoriesAndNone)

	stdout := mustDispatchOK(t, configPath, boardPath)

	for _, want := range []string{
		`post-1: write -> review (outcome "succeeded") in column "Write"`,
		`post-4: review -> published (outcome "approved") in column "Published"`,
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout is missing %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "post-2") || strings.Contains(stdout, "post-3") {
		t.Errorf("stdout names a ticket that is not the blog factory's:\n%s", stdout)
	}
	tickets, err := board.LoadTickets(boardPath)
	if err != nil {
		t.Fatal(err)
	}
	want := []board.Ticket{
		{ID: "post-1", Column: "Write", Stage: "Review", Factory: "blog"},
		{ID: "post-2", Column: "Write", Factory: "podcast"},
		{ID: "post-3", Column: "Write"},
		{ID: "post-4", Column: "Published", Stage: "Published", Factory: "blog"},
	}
	if !slices.Equal(tickets, want) {
		t.Errorf("saved board = %+v, want %+v", tickets, want)
	}
}

func TestDispatchDryRunWithAFactoryListsOnlyTheTicketsThatCarryIt(t *testing.T) {
	configPath, boardPath := copyOfExampleFactoryOnASharedBoard(t, ticketsOfTwoFactoriesAndNone)

	stdout := mustDispatchOK(t, "--dry-run", configPath, boardPath)

	if !strings.Contains(stdout, `post-1 in "Write" (stage write, script)`) || !strings.Contains(stdout, `post-4 in "Write" (stage review, human)`) {
		t.Errorf("the dry run does not list the blog tickets in their stages:\n%s", stdout)
	}
	if strings.Contains(stdout, "post-2") || strings.Contains(stdout, "post-3") {
		t.Errorf("the dry run lists a ticket that is not the blog factory's:\n%s", stdout)
	}
}

func TestDispatchChecksTicketFolderNamesOnlyAmongItsOwnFactorysTickets(t *testing.T) {
	f := newRepoFactory(t, `{"tickets":[
		{"id":"a/b#1","column":"Edit","factory":"mine"},
		{"id":"a-b#1","column":"Edit","factory":"theirs"}]}`)
	config, err := os.ReadFile(f.configPath)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Dir(f.configPath), filepath.Base(f.configPath), strings.Replace(string(config), "{", `{ "factory": "mine",`, 1))

	stdout := mustDispatchOK(t, f.configPath, f.boardPath)

	if got := columnsOnBoard(t, f.boardPath)["a/b#1"]; got != "Check" {
		t.Errorf("a/b#1 is in %q, want Check: another factory's ticket a-b#1 must not block its folder\n%s", got, stdout)
	}
}

func TestStatusPrintsTheFactoryStateAndOneLinePerTicketForTheExampleFactory(t *testing.T) {
	code, stdout, stderr := runCommand("status", "../../examples/three-stage.json", "../../examples/three-stage.board.json")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	want := `factory is idle
post-1 queued: would run stage write
post-2 waiting: waits for a person in review
post-3 done: finished
post-4 waiting: waits for a person in needs-attention
post-5 queued: review -> write (outcome "changes-requested") in column "Write"
`
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
}

// filesIn reads every file in a folder, so a test can tell that a command changed nothing there.
func filesIn(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(data)
	}
	return files
}

func TestStatusWorksWhileADispatchHoldsTheLockAndChangesNothing(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	mustDispatchOK(t, configPath, boardPath)
	holdLockFor(t, boardPath)
	before := filesIn(t, filepath.Dir(boardPath))

	code, stdout, stderr := runCommand("status", configPath, boardPath)

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	busy := fmt.Sprintf("factory is busy: a dispatch is running (process %d)\n", os.Getpid())
	if !strings.HasPrefix(stdout, busy) || !strings.Contains(stdout, "post-1 waiting: waits for a person in review\n") {
		t.Errorf("stdout = %q, want the busy factory and post-1 waiting in review", stdout)
	}
	if after := filesIn(t, filepath.Dir(boardPath)); !maps.Equal(before, after) {
		t.Errorf("files changed during status:\nbefore %v\nafter  %v", before, after)
	}
}

func TestStatusNotesAChangedConfig(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	mustDispatchOK(t, configPath, boardPath)
	changeOneCondition(t, configPath)

	code, stdout, _ := runCommand("status", configPath, boardPath)

	if code != 0 || !strings.Contains(stdout, "config changed") {
		t.Errorf("exit code = %d, stdout = %q, want 0 and a note about the changed config", code, stdout)
	}
}

func TestStatusWithAFactoryListsOnlyTheTicketsThatCarryIt(t *testing.T) {
	configPath, boardPath := copyOfExampleFactoryOnASharedBoard(t, ticketsOfTwoFactoriesAndNone)

	code, stdout, stderr := runCommand("status", configPath, boardPath)

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if !strings.Contains(stdout, "post-1 queued:") || !strings.Contains(stdout, "post-4 queued:") {
		t.Errorf("status does not list the blog tickets:\n%s", stdout)
	}
	if strings.Contains(stdout, "post-2") || strings.Contains(stdout, "post-3") {
		t.Errorf("status lists a ticket that is not the blog factory's:\n%s", stdout)
	}
}

func TestStatusRefusesAnInvalidConfig(t *testing.T) {
	code, stdout, _ := runCommand("status", "../../testdata/invalid/unknown-kind.json", "../../examples/three-stage.board.json")

	if code != 1 || stdout != "" {
		t.Errorf("exit code = %d, stdout = %q, want 1 and nothing", code, stdout)
	}
}

func TestStatusWithoutABoardPrintsUsageThatNamesIt(t *testing.T) {
	code, _, stderr := runCommand("status", "../../examples/three-stage.json")

	if code != 2 || !strings.Contains(stderr, "stations status [--json] <config-file>") {
		t.Errorf("exit code = %d, stderr = %q, want 2 and a usage line for status", code, stderr)
	}
}

type jsonTicket struct {
	ID, Stage, Column, Status, Reason string
	// A pointer, so a test can tell a missing folder from an empty one.
	Folder *string
}

type jsonSnapshot struct {
	Version     int
	GeneratedAt string
	Factory     struct {
		State         string
		ConfigChanged bool
	}
	Tickets []jsonTicket
}

func mustStatusJSON(t *testing.T, configPath, boardPath string) jsonSnapshot {
	t.Helper()
	code, stdout, stderr := runCommand("status", "--json", configPath, boardPath)
	if code != 0 {
		t.Fatalf("status --json: exit code = %d (stderr: %q, stdout: %q)", code, stderr, stdout)
	}
	var snapshot jsonSnapshot
	if err := json.Unmarshal([]byte(stdout), &snapshot); err != nil {
		t.Fatalf("status --json printed something that is not JSON: %v\n%s", err, stdout)
	}
	return snapshot
}

func (s jsonSnapshot) ticket(t *testing.T, id string) jsonTicket {
	t.Helper()
	for _, ticket := range s.Tickets {
		if ticket.ID == id {
			return ticket
		}
	}
	t.Fatalf("no ticket %q in the snapshot: %+v", id, s.Tickets)
	return jsonTicket{}
}

func TestStatusJSONGivesTheFactoryStateAndEachTicketForTheExampleFactory(t *testing.T) {
	snapshot := mustStatusJSON(t, "../../examples/three-stage.json", "../../examples/three-stage.board.json")

	if snapshot.Version != 1 || snapshot.Factory.State != "idle" || snapshot.Factory.ConfigChanged {
		t.Errorf("snapshot = %+v, want version 1 and an idle factory with no config change", snapshot)
	}
	if _, err := time.Parse(time.RFC3339, snapshot.GeneratedAt); err != nil {
		t.Errorf("generatedAt = %q, want an RFC 3339 time: %v", snapshot.GeneratedAt, err)
	}
	var got []string
	for _, ticket := range snapshot.Tickets {
		got = append(got, fmt.Sprintf("%s %s %q %s", ticket.ID, ticket.Stage, ticket.Column, ticket.Status))
		if ticket.Folder != nil {
			t.Errorf("%s has folder %q, want none in a config without repos", ticket.ID, *ticket.Folder)
		}
	}
	want := []string{
		`post-1 write "Write" queued`,
		`post-2 review "Review" waiting`,
		`post-3 published "Published" done`,
		`post-4 needs-attention "Needs attention" waiting`,
		`post-5 review "Review" queued`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("tickets =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestStatusJSONSaysBusyWhileADispatchHoldsTheLock(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	holdLockFor(t, boardPath)

	if got := mustStatusJSON(t, configPath, boardPath).Factory.State; got != "busy" {
		t.Errorf("factory state = %q, want busy", got)
	}
}

func TestStatusJSONNotesAChangedConfig(t *testing.T) {
	configPath, boardPath := copyOfExampleFactory(t, oneTicketInWrite)
	mustDispatchOK(t, configPath, boardPath)
	changeOneCondition(t, configPath)

	if !mustStatusJSON(t, configPath, boardPath).Factory.ConfigChanged {
		t.Error("configChanged = false after a config edit, want true")
	}
}

func TestStatusJSONGivesTheTicketFolderOnlyOnceTheFirstStageMadeIt(t *testing.T) {
	f := newRepoFactory(t, `{"tickets":[{"id":"owner/repo#12","column":"Edit"}]}`)

	if folder := mustStatusJSON(t, f.configPath, f.boardPath).ticket(t, "owner/repo#12").Folder; folder != nil {
		t.Errorf("folder = %q before any stage ran, want none", *folder)
	}

	mustDispatchOK(t, f.configPath, f.boardPath)

	folder := mustStatusJSON(t, f.configPath, f.boardPath).ticket(t, "owner/repo#12").Folder
	if want := filepath.Join(f.workRoot, "owner-repo-12"); folder == nil || *folder != want {
		t.Errorf("folder = %v, want %q, where the first stage made it", folder, want)
	}
}

func TestStatusJSONGivesNoFolderToTwoTicketsThatGiveTheSameName(t *testing.T) {
	f := newRepoFactory(t, `{"tickets":[{"id":"a/b#1","column":"Edit"}]}`)
	mustDispatchOK(t, f.configPath, f.boardPath)
	writeFile(t, filepath.Dir(f.boardPath), "board.json", `{"tickets":[
		{"id":"a/b#1","column":"Check"},
		{"id":"a-b#1","column":"Edit"}]}`)

	snapshot := mustStatusJSON(t, f.configPath, f.boardPath)

	for _, id := range []string{"a/b#1", "a-b#1"} {
		if folder := snapshot.ticket(t, id).Folder; folder != nil {
			t.Errorf("%s has folder %q, want none while another ticket gives the same name", id, *folder)
		}
	}
}

func TestStatusJSONWithoutABoardPrintsUsage(t *testing.T) {
	code, _, stderr := runCommand("status", "--json", "../../examples/three-stage.json")

	if code != 2 || !strings.Contains(stderr, "stations status [--json] <config-file>") {
		t.Errorf("exit code = %d, stderr = %q, want 2 and a usage line for status", code, stderr)
	}
}
