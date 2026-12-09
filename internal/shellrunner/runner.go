// Package shellrunner runs a stage by running its `run` command in a shell.
package shellrunner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/dequejosie/factory-stations/internal/engine"
)

const (
	resultFileName   = "stage-result.json"
	settingsFileName = "stage-settings.json"
	pipeCloseWait    = time.Second
)

// Runner runs a stage's `run` command in an empty temporary folder
// and reads the stage-result.json file the command writes there.
type Runner struct{}

// settingsFile is the format of stage-settings.json. The command reads it; the engine never does.
type settingsFile struct {
	AttemptID string                     `json:"attemptId"`
	Settings  map[string]json.RawMessage `json:"settings"`
}

// resultFile is the format of stage-result.json. It is kept here so the engine never learns it.
type resultFile struct {
	Outcome string   `json:"outcome"`
	Reason  string   `json:"reason"`
	Links   []string `json:"links"`
	Cost    float64  `json:"cost"`
}

func (Runner) Run(request engine.RunRequest) (engine.Result, error) {
	stage := request.Stage
	if stage.Run == "" {
		return engine.Result{}, fmt.Errorf("stage %q has no run command", stage.ID)
	}
	workDir, err := os.MkdirTemp("", "stations-run-")
	if err != nil {
		return engine.Result{}, err
	}
	defer os.RemoveAll(workDir)

	ctx := context.Background()
	if request.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, request.Timeout)
		defer cancel()
	}
	command := exec.CommandContext(ctx, "sh", "-c", stage.Run)
	command.Dir = workDir
	attemptID := fmt.Sprintf("%s/%s/%d", request.TicketID, stage.ID, request.Attempt)
	settingsPath := filepath.Join(workDir, settingsFileName)
	if err := writeSettings(settingsPath, settingsFile{AttemptID: attemptID, Settings: stage.Settings}); err != nil {
		return engine.Result{}, err
	}
	command.Env = append(os.Environ(),
		"STATIONS_TICKET_ID="+request.TicketID,
		"STATIONS_STAGE_ID="+stage.ID,
		"STATIONS_ATTEMPT_ID="+attemptID,
		"STATIONS_SETTINGS_FILE="+settingsPath)
	// Killing only the shell would leave the commands it started running, so the command gets its own process group and the whole group is killed.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	// A process that left the group could hold the output pipe open for ever; this stops the wait for it.
	command.WaitDelay = pipeCloseWait
	output, err := command.CombinedOutput()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return engine.Result{}, fmt.Errorf("%w after %s", engine.ErrTimeout, request.Timeout)
	}
	if err != nil {
		return engine.Result{}, fmt.Errorf("command failed: %w: %s", err, output)
	}
	return readResult(filepath.Join(workDir, resultFileName))
}

func writeSettings(path string, settings settingsFile) error {
	data, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func readResult(path string) (engine.Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return engine.Result{}, fmt.Errorf("command wrote no %s", resultFileName)
	}
	var result resultFile
	if err := json.Unmarshal(data, &result); err != nil {
		return engine.Result{}, fmt.Errorf("%s is not valid JSON: %w", resultFileName, err)
	}
	if result.Outcome == "" {
		return engine.Result{}, fmt.Errorf("%s has no outcome", resultFileName)
	}
	return engine.Result(result), nil
}
