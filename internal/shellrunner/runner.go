// Package shellrunner runs a stage by running its `run` command in a shell.
package shellrunner

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/dequejosie/factory-stations/internal/engine"
)

const resultFileName = "stage-result.json"

// Runner runs a stage's `run` command in an empty temporary folder
// and reads the stage-result.json file the command writes there.
type Runner struct{}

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

	command := exec.Command("sh", "-c", stage.Run)
	command.Dir = workDir
	command.Env = append(os.Environ(), "STATIONS_TICKET_ID="+request.TicketID, "STATIONS_STAGE_ID="+stage.ID)
	if output, err := command.CombinedOutput(); err != nil {
		return engine.Result{}, fmt.Errorf("command failed: %w: %s", err, output)
	}
	return readResult(filepath.Join(workDir, resultFileName))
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
