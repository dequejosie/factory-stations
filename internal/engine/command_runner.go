package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/dequejosie/factory-stations/internal/config"
)

const resultFileName = "stage-result.json"

// CommandRunner runs a stage's `run` command in an empty temporary folder
// and reads the stage-result.json file the command writes there.
type CommandRunner struct{}

func (CommandRunner) Run(stage config.Stage, ticketID string) (Result, error) {
	if stage.Run == "" {
		return Result{}, fmt.Errorf("stage %q has no run command", stage.ID)
	}
	workDir, err := os.MkdirTemp("", "stations-run-")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(workDir)

	command := exec.Command("sh", "-c", stage.Run)
	command.Dir = workDir
	command.Env = append(os.Environ(), "STATIONS_TICKET_ID="+ticketID, "STATIONS_STAGE_ID="+stage.ID)
	if output, err := command.CombinedOutput(); err != nil {
		return Result{}, fmt.Errorf("command failed: %w: %s", err, output)
	}
	return readResult(filepath.Join(workDir, resultFileName))
}

func readResult(path string) (Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Result{}, fmt.Errorf("command wrote no %s", resultFileName)
	}
	var result Result
	if err := json.Unmarshal(data, &result); err != nil {
		return Result{}, fmt.Errorf("%s is not valid JSON: %w", resultFileName, err)
	}
	if result.Outcome == "" {
		return Result{}, fmt.Errorf("%s has no outcome", resultFileName)
	}
	return result, nil
}
