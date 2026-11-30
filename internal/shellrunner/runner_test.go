package shellrunner

import (
	"strings"
	"testing"

	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
)

func scriptStage(command string) config.Stage {
	return config.Stage{ID: "write", Kind: config.KindScript, Run: command}
}

func TestRunnerReadsTheStageResultFile(t *testing.T) {
	command := `echo '{"outcome":"succeeded","reason":"all good","links":["https://example.com/1"],"cost":1.5}' > stage-result.json`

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
	command := `printf '{"outcome":"%s-%s"}' "$STATIONS_TICKET_ID" "$STATIONS_STAGE_ID" > stage-result.json`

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
	_, err := Runner{}.Run(engine.RunRequest{Stage: scriptStage(`echo '{"reason":"hm"}' > stage-result.json`), TicketID: "T-1"})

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
