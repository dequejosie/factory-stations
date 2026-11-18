package engine

import (
	"strings"
	"testing"

	"github.com/dequejosie/factory-stations/internal/config"
)

func scriptStage(command string) config.Stage {
	return config.Stage{ID: "write", Kind: config.KindScript, Run: command}
}

func TestCommandRunnerReadsTheStageResultFile(t *testing.T) {
	command := `echo '{"outcome":"succeeded","reason":"all good","links":["https://example.com/1"],"cost":1.5}' > stage-result.json`

	result, err := CommandRunner{}.Run(scriptStage(command), "T-1")

	if err != nil {
		t.Fatal(err)
	}
	if result.Outcome != "succeeded" || result.Reason != "all good" || result.Cost != 1.5 ||
		len(result.Links) != 1 || result.Links[0] != "https://example.com/1" {
		t.Errorf("result = %+v", result)
	}
}

func TestCommandRunnerPassesTheTicketAndStageToTheCommand(t *testing.T) {
	command := `printf '{"outcome":"%s-%s"}' "$STATIONS_TICKET_ID" "$STATIONS_STAGE_ID" > stage-result.json`

	result, err := CommandRunner{}.Run(scriptStage(command), "T-7")

	if err != nil {
		t.Fatal(err)
	}
	if result.Outcome != "T-7-write" {
		t.Errorf("outcome = %q, want T-7-write", result.Outcome)
	}
}

func TestCommandRunnerFailsWhenTheCommandExitsNonZero(t *testing.T) {
	_, err := CommandRunner{}.Run(scriptStage(`echo boom >&2; exit 3`), "T-1")

	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("err = %v, want an error that includes the command's output", err)
	}
}

func TestCommandRunnerFailsWhenNoResultIsWritten(t *testing.T) {
	_, err := CommandRunner{}.Run(scriptStage(`true`), "T-1")

	if err == nil || !strings.Contains(err.Error(), "stage-result.json") {
		t.Errorf("err = %v, want an error naming stage-result.json", err)
	}
}

func TestCommandRunnerFailsWhenTheResultHasNoOutcome(t *testing.T) {
	_, err := CommandRunner{}.Run(scriptStage(`echo '{"reason":"hm"}' > stage-result.json`), "T-1")

	if err == nil || !strings.Contains(err.Error(), "outcome") {
		t.Errorf("err = %v, want an error about the missing outcome", err)
	}
}

func TestCommandRunnerFailsWhenTheStageHasNoCommand(t *testing.T) {
	_, err := CommandRunner{}.Run(config.Stage{ID: "think", Kind: config.KindAgent}, "T-1")

	if err == nil || !strings.Contains(err.Error(), "run") {
		t.Errorf("err = %v, want an error saying the stage has no run command", err)
	}
}
