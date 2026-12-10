package shellrunner

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
)

func scriptStage(command string) config.Stage {
	return config.Stage{ID: "write", Kind: config.KindScript, Run: command}
}

func TestRunnerReadsTheStageResultFile(t *testing.T) {
	command := `echo '{"outcome":"succeeded","reason":"all good","links":["https://example.com/1"],"cost":1.5}' > "$STATIONS_RESULT_FILE"`

	result, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(command), TicketID: "T-1"})

	if err != nil {
		t.Fatal(err)
	}
	if result.Outcome != "succeeded" || result.Reason != "all good" || result.Cost != 1.5 ||
		len(result.Links) != 1 || result.Links[0] != "https://example.com/1" {
		t.Errorf("result = %+v", result)
	}
}

func TestRunnerPassesTheTicketAndStageToTheCommand(t *testing.T) {
	command := `printf '{"outcome":"%s-%s"}' "$STATIONS_TICKET_ID" "$STATIONS_STAGE_ID" > "$STATIONS_RESULT_FILE"`

	result, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(command), TicketID: "T-7"})

	if err != nil {
		t.Fatal(err)
	}
	if result.Outcome != "T-7-write" {
		t.Errorf("outcome = %q, want T-7-write", result.Outcome)
	}
}

func TestRunnerFailsWhenTheCommandExitsNonZero(t *testing.T) {
	_, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(`echo boom >&2; exit 3`), TicketID: "T-1"})

	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("err = %v, want an error that includes the command's output", err)
	}
}

func TestRunnerFailsWhenNoResultIsWritten(t *testing.T) {
	_, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(`true`), TicketID: "T-1"})

	if err == nil || !strings.Contains(err.Error(), "stage-result.json") {
		t.Errorf("err = %v, want an error naming stage-result.json", err)
	}
}

func TestRunnerFailsWhenTheResultHasNoOutcome(t *testing.T) {
	_, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(`echo '{"reason":"hm"}' > "$STATIONS_RESULT_FILE"`), TicketID: "T-1"})

	if err == nil || !strings.Contains(err.Error(), "outcome") {
		t.Errorf("err = %v, want an error about the missing outcome", err)
	}
}

func TestRunnerFailsWhenTheStageHasNoCommand(t *testing.T) {
	_, err := Runner{}.Run(engine.RunRequest{Stage: config.Stage{ID: "think", Kind: config.KindAgent}, TicketID: "T-1"})

	if err == nil || !strings.Contains(err.Error(), "run") {
		t.Errorf("err = %v, want an error saying the stage has no run command", err)
	}
}

func TestRunnerStopsACommandThatRunsPastItsTimeout(t *testing.T) {
	started := time.Now()

	_, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage("sleep 30"), TicketID: "T-1", Timeout: 300 * time.Millisecond})

	if !errors.Is(err, engine.ErrTimeout) {
		t.Fatalf("err = %v, want a timeout error", err)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Errorf("took %v to stop a command with a 300ms limit", elapsed)
	}
}

func TestRunnerLetsACommandThatFinishesInTimeWork(t *testing.T) {
	command := `echo '{"outcome":"succeeded"}' > "$STATIONS_RESULT_FILE"`

	result, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(command), TicketID: "T-1", Timeout: 10 * time.Second})

	if err != nil || result.Outcome != "succeeded" {
		t.Errorf("Run() = %+v, %v, want succeeded", result, err)
	}
}

func TestRunnerStopsProcessesTheCommandStartedAndDoesNotHang(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "background.pid")
	command := "sleep 30 & echo $! > " + pidFile + "; wait"
	started := time.Now()

	_, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(command), TicketID: "T-1", Timeout: 500 * time.Millisecond})

	if !errors.Is(err, engine.ErrTimeout) {
		t.Fatalf("err = %v, want a timeout error", err)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Errorf("took %v, the call hung on the background process", elapsed)
	}
	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	if !processEnds(pid) {
		t.Errorf("background process %d is still running", pid)
	}
}

func processEnds(pid int) bool {
	for range 40 {
		if syscall.Kill(pid, 0) != nil {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

func TestRunnerGivesTheCommandAnAttemptIdThatChangesWithTheAttempt(t *testing.T) {
	command := `printf '{"outcome":"%s"}' "$STATIONS_ATTEMPT_ID" > "$STATIONS_RESULT_FILE"`

	first, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(command), TicketID: "T-1", Attempt: 1})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(command), TicketID: "T-1", Attempt: 2})
	if err != nil {
		t.Fatal(err)
	}

	if first.Outcome != "T-1/write/1" || second.Outcome != "T-1/write/2" {
		t.Errorf("attempt ids = %q and %q, want T-1/write/1 and T-1/write/2", first.Outcome, second.Outcome)
	}
}

func TestRunnerWritesTheStageSettingsAndAttemptIdToAFileTheCommandCanFind(t *testing.T) {
	copyPath := filepath.Join(t.TempDir(), "settings-copy.json")
	stage := scriptStage(`cp "$STATIONS_SETTINGS_FILE" ` + copyPath + `; echo '{"outcome":"succeeded"}' > "$STATIONS_RESULT_FILE"`)
	stage.Settings = map[string]json.RawMessage{"threshold": json.RawMessage(`3`)}

	if _, err := (Runner{}).Run(engine.RunRequest{Stage: stage, TicketID: "T-1", Attempt: 2}); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(copyPath)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		AttemptID string                     `json:"attemptId"`
		Settings  map[string]json.RawMessage `json:"settings"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.AttemptID != "T-1/write/2" || string(got.Settings["threshold"]) != "3" {
		t.Errorf("settings file = %s, want attemptId T-1/write/2 and threshold 3", data)
	}
}

func TestRunnerRunsTheCommandInTheGivenWorkDir(t *testing.T) {
	workDir := t.TempDir()
	command := `pwd -P > where; echo '{"outcome":"succeeded"}' > "$STATIONS_RESULT_FILE"`

	if _, err := (Runner{}).Run(engine.RunRequest{Stage: scriptStage(command), TicketID: "T-1", WorkDir: workDir}); err != nil {
		t.Fatal(err)
	}

	where, err := os.ReadFile(filepath.Join(workDir, "where"))
	if err != nil {
		t.Fatalf("the command did not run in the work folder: %v", err)
	}
	if want := realPath(t, workDir); strings.TrimSpace(string(where)) != want {
		t.Errorf("ran in %q, want %q", where, want)
	}
}

func TestRunnerKeepsTheResultAndSettingsFilesOutOfTheWorkDir(t *testing.T) {
	workDir := t.TempDir()
	paths := filepath.Join(t.TempDir(), "paths")
	command := `printf '%s\n%s\n' "$STATIONS_RESULT_FILE" "$STATIONS_SETTINGS_FILE" > ` + paths + `; echo '{"outcome":"from-the-variable"}' > "$STATIONS_RESULT_FILE"`

	result, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(command), TicketID: "T-1", WorkDir: workDir})

	if err != nil || result.Outcome != "from-the-variable" {
		t.Fatalf("Run() = %+v, %v, want the result read from STATIONS_RESULT_FILE", result, err)
	}
	data, err := os.ReadFile(paths)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range strings.Fields(string(data)) {
		if strings.HasPrefix(path, workDir) || strings.HasPrefix(path, realPath(t, workDir)) {
			t.Errorf("%s is inside the work folder %s", path, workDir)
		}
	}
	if entries, _ := os.ReadDir(workDir); len(entries) != 0 {
		t.Errorf("the work folder holds %v, want nothing", entries)
	}
}

func TestRunnerGivesTheCommandThePathOfEachRepo(t *testing.T) {
	command := `printf '{"outcome":"succeeded","reason":"%s %s"}' "$STATIONS_REPO_PATH_APP" "$STATIONS_REPO_PATH_MY_WEB_APP" > "$STATIONS_RESULT_FILE"`

	result, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(command), TicketID: "T-1",
		RepoPaths: map[string]string{"app": "/work/T-1/app", "my-web-app": "/work/T-1/my-web-app"}})

	if err != nil || result.Reason != "/work/T-1/app /work/T-1/my-web-app" {
		t.Errorf("Run() = %+v, %v, want both repo paths", result, err)
	}
}

func realPath(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

func TestScriptAndAgentCommandsGetTheConfigFolder(t *testing.T) {
	command := `printf '{"outcome":"%s"}' "$STATIONS_CONFIG_DIR" > "$STATIONS_RESULT_FILE"`
	agentStage := config.Stage{ID: "think", Kind: config.KindAgent}

	script, scriptErr := Runner{ConfigDir: "/factories/one"}.Run(engine.RunRequest{Stage: scriptStage(command), TicketID: "T-1"})
	agent, agentErr := AgentRunner{Command: command, ConfigDir: "/factories/one"}.Run(engine.RunRequest{Stage: agentStage, TicketID: "T-1"})

	if scriptErr != nil || agentErr != nil {
		t.Fatal(scriptErr, agentErr)
	}
	if script.Outcome != "/factories/one" || agent.Outcome != "/factories/one" {
		t.Errorf("script saw %q, agent saw %q, want /factories/one for both", script.Outcome, agent.Outcome)
	}
}
