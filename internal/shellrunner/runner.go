// Package shellrunner runs script and agent stages as shell commands. It owns everything a stage command sees,
// the STATIONS_* variables and the result and settings files, so the engine never learns them.
package shellrunner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
)

const (
	resultFileName     = "stage-result.json"
	resultFileVariable = "STATIONS_RESULT_FILE"
	settingsFileName   = "stage-settings.json"
	pipeCloseWait      = time.Second
	maxOutputInError   = 2000
)

// Runner runs a stage's `run` command and reads the stage-result.json file the command writes
// to the path in STATIONS_RESULT_FILE.
type Runner struct {
	// ConfigDir is the folder that holds the config file. Commands get it in STATIONS_CONFIG_DIR, so a factory finds its own scripts.
	ConfigDir string
}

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

func (r Runner) Run(request engine.RunRequest) (engine.Result, error) {
	return runCommand(request, request.Stage.Run, r.ConfigDir, nil)
}

// runCommand is shared with AgentRunner, which differs only in the command and in what it adds to the environment.
func runCommand(request engine.RunRequest, shellCommand, configDir string, extraEnv func(resultPath string) []string) (engine.Result, error) {
	stage := request.Stage
	if shellCommand == "" {
		return engine.Result{}, fmt.Errorf("stage %q has no run command", stage.ID)
	}
	// The result and settings files get a folder of their own, so they never land in a repo checkout.
	filesDir, err := os.MkdirTemp("", "stations-files-")
	if err != nil {
		return engine.Result{}, err
	}
	defer os.RemoveAll(filesDir)
	workDir := request.WorkDir
	if workDir == "" {
		workDir, err = os.MkdirTemp("", "stations-run-")
		if err != nil {
			return engine.Result{}, err
		}
		defer os.RemoveAll(workDir)
	}

	ctx := context.Background()
	if request.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, request.Timeout)
		defer cancel()
	}
	command := exec.CommandContext(ctx, "sh", "-c", shellCommand)
	command.Dir = workDir
	attemptID := fmt.Sprintf("%s/%s/%d", request.TicketID, stage.ID, request.Attempt)
	settingsPath := filepath.Join(filesDir, settingsFileName)
	resultPath := filepath.Join(filesDir, resultFileName)
	if err := writeSettings(settingsPath, settingsFile{AttemptID: attemptID, Settings: stage.Settings}); err != nil {
		return engine.Result{}, err
	}
	command.Env = append(os.Environ(),
		"STATIONS_TICKET_ID="+request.TicketID,
		"STATIONS_STAGE_ID="+stage.ID,
		"STATIONS_ATTEMPT_ID="+attemptID,
		"STATIONS_SETTINGS_FILE="+settingsPath,
		"STATIONS_CONFIG_DIR="+configDir,
		resultFileVariable+"="+resultPath)
	for _, repo := range sortedRepoNames(request.RepoPaths) {
		command.Env = append(command.Env, config.RepoPathVariable(repo)+"="+request.RepoPaths[repo])
	}
	if extraEnv != nil {
		command.Env = append(command.Env, extraEnv(resultPath)...)
	}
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
		return engine.Result{}, fmt.Errorf("command failed: %w: %s", err, endOf(output))
	}
	return readResult(resultPath)
}

func sortedRepoNames(repoPaths map[string]string) []string {
	return slices.Sorted(maps.Keys(repoPaths))
}

// endOf keeps the last bytes of a command's output, where its reason for failing usually is.
func endOf(output []byte) []byte {
	if len(output) <= maxOutputInError {
		return output
	}
	return append([]byte("..."), output[len(output)-maxOutputInError:]...)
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
		return engine.Result{}, fmt.Errorf("command wrote no %s to $%s", resultFileName, resultFileVariable)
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
