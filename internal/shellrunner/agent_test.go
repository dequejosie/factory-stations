package shellrunner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
)

func agentStage(skills ...string) config.Stage {
	return config.Stage{ID: "think", Kind: config.KindAgent, Skills: skills}
}

func TestAgentRunnerGivesTheCommandAPromptNamingTheTicketAndEverySkill(t *testing.T) {
	promptCopy := filepath.Join(t.TempDir(), "prompt.txt")
	command := `printf %s "$STATIONS_PROMPT" > ` + promptCopy + `; echo '{"outcome":"succeeded"}' > stage-result.json`

	_, err := AgentRunner{Command: command}.Run(engine.RunRequest{Stage: agentStage("write-draft", "check-links"), TicketID: "T-9"})

	if err != nil {
		t.Fatal(err)
	}
	prompt, err := os.ReadFile(promptCopy)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"T-9", "write-draft", "check-links", "stage-result.json"} {
		if !strings.Contains(string(prompt), want) {
			t.Errorf("prompt %q does not mention %q", prompt, want)
		}
	}
}

func TestAgentRunnerRunsTheCommandInAnEmptyFolder(t *testing.T) {
	command := `test "$(ls -A)" = "stage-settings.json" && echo '{"outcome":"succeeded"}' > stage-result.json`

	result, err := AgentRunner{Command: command}.Run(engine.RunRequest{Stage: agentStage("a"), TicketID: "T-1"})

	if err != nil || result.Outcome != "succeeded" {
		t.Errorf("Run() = %+v, %v, want succeeded from a folder holding only stage-settings.json", result, err)
	}
}

func TestAgentRunnerReadsTheResultFileIncludingTheCost(t *testing.T) {
	command := `echo '{"outcome":"succeeded","reason":"done","cost":0.42}' > stage-result.json`

	result, err := AgentRunner{Command: command}.Run(engine.RunRequest{Stage: agentStage("a"), TicketID: "T-1"})

	if err != nil || result.Outcome != "succeeded" || result.Cost != 0.42 {
		t.Errorf("Run() = %+v, %v, want succeeded with cost 0.42", result, err)
	}
}

func TestAgentRunnerFailsWhenTheCommandWritesNoResult(t *testing.T) {
	_, err := AgentRunner{Command: `true`}.Run(engine.RunRequest{Stage: agentStage("a"), TicketID: "T-1"})

	if err == nil || !strings.Contains(err.Error(), "stage-result.json") {
		t.Errorf("err = %v, want an error naming stage-result.json", err)
	}
}

func TestAgentRunnerKeepsTheEndOfALongOutputWhenTheCommandFails(t *testing.T) {
	command := `yes chatter | head -c 20000; echo THE-REAL-REASON; exit 1`

	_, err := AgentRunner{Command: command}.Run(engine.RunRequest{Stage: agentStage("a"), TicketID: "T-1"})

	if err == nil || !strings.Contains(err.Error(), "THE-REAL-REASON") {
		t.Fatalf("err = %v, want the end of the output", err)
	}
	if len(err.Error()) > 5000 {
		t.Errorf("error is %d bytes long, want the output cut down", len(err.Error()))
	}
}

func TestAgentRunnerNamesACommandThatIsNotFound(t *testing.T) {
	_, err := AgentRunner{Command: `no-such-ai-tool -p "$STATIONS_PROMPT"`}.Run(engine.RunRequest{Stage: agentStage("a"), TicketID: "T-1"})

	if err == nil || !strings.Contains(err.Error(), "no-such-ai-tool") {
		t.Errorf("err = %v, want an error naming no-such-ai-tool", err)
	}
}
