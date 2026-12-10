package shellrunner

import (
	"os"
	"path/filepath"
	"reflect"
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
	command := `printf %s "$STATIONS_PROMPT" > ` + promptCopy + `; echo '{"outcome":"succeeded"}' > "$STATIONS_RESULT_FILE"`

	_, err := AgentRunner{Command: command}.Run(engine.RunRequest{Stage: agentStage("write-draft", "check-links"), TicketID: "T-9"})

	if err != nil {
		t.Fatal(err)
	}
	prompt, err := os.ReadFile(promptCopy)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"T-9", "write-draft", "check-links", "STATIONS_RESULT_FILE"} {
		if !strings.Contains(string(prompt), want) {
			t.Errorf("prompt %q does not mention %q", prompt, want)
		}
	}
}

func TestAgentRunnerRunsTheCommandInAnEmptyFolder(t *testing.T) {
	command := `test -z "$(ls -A)" && echo '{"outcome":"succeeded"}' > "$STATIONS_RESULT_FILE"`

	result, err := AgentRunner{Command: command}.Run(engine.RunRequest{Stage: agentStage("a"), TicketID: "T-1"})

	if err != nil || result.Outcome != "succeeded" {
		t.Errorf("Run() = %+v, %v, want succeeded from an empty folder", result, err)
	}
}

func TestAgentRunnerReadsTheResultFileIncludingTheCost(t *testing.T) {
	command := `echo '{"outcome":"succeeded","reason":"done","cost":0.42}' > "$STATIONS_RESULT_FILE"`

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

func TestPromptNamesEveryFieldOfTheResultFile(t *testing.T) {
	prompt := promptFor(engine.RunRequest{Stage: agentStage("a"), TicketID: "T-1"}, "/files/stage-result.json")

	resultType := reflect.TypeOf(resultFile{})
	for i := range resultType.NumField() {
		field := strings.Split(resultType.Field(i).Tag.Get("json"), ",")[0]
		if !strings.Contains(prompt, `"`+field+`"`) {
			t.Errorf("prompt does not describe the result field %q", field)
		}
	}
}

func TestPromptNamesTheReservedOutcomes(t *testing.T) {
	prompt := promptFor(engine.RunRequest{Stage: agentStage("a"), TicketID: "T-1"}, "/files/stage-result.json")

	for _, outcome := range []string{config.OutcomeSucceeded, config.OutcomeFailed} {
		if !strings.Contains(prompt, outcome) {
			t.Errorf("prompt does not mention the outcome %q", outcome)
		}
	}
}

func TestPromptListsTheRepoPaths(t *testing.T) {
	prompt := promptFor(engine.RunRequest{Stage: agentStage("a"), TicketID: "T-1",
		RepoPaths: map[string]string{"my-web-app": "/work/T-1/my-web-app"}}, "/files/stage-result.json")

	for _, want := range []string{"my-web-app", "/work/T-1/my-web-app", "STATIONS_REPO_PATH_MY_WEB_APP"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt %q does not mention %q", prompt, want)
		}
	}
}

func TestAgentPromptHoldsTheResultFilePathItself(t *testing.T) {
	folder := t.TempDir()
	promptCopy := filepath.Join(folder, "prompt.txt")
	pathCopy := filepath.Join(folder, "result-path.txt")
	command := `printf %s "$STATIONS_PROMPT" > ` + promptCopy + `; printf %s "$STATIONS_RESULT_FILE" > ` + pathCopy +
		`; echo '{"outcome":"succeeded"}' > "$STATIONS_RESULT_FILE"`

	if _, err := (AgentRunner{Command: command}).Run(engine.RunRequest{Stage: agentStage("a"), TicketID: "T-1"}); err != nil {
		t.Fatal(err)
	}

	prompt, _ := os.ReadFile(promptCopy)
	resultPath, _ := os.ReadFile(pathCopy)
	if len(resultPath) == 0 || !strings.Contains(string(prompt), string(resultPath)) {
		t.Errorf("prompt %q does not hold the result file path %q, so an agent with no shell cannot find it", prompt, resultPath)
	}
}
