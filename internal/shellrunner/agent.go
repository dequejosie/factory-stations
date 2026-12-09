package shellrunner

import (
	"fmt"
	"strings"

	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
)

// AgentRunner runs an agent stage: the configured AI command, with a prompt in STATIONS_PROMPT.
// It runs like a script stage, so no AI tool is built in.
type AgentRunner struct {
	Command string
}

func (r AgentRunner) Run(request engine.RunRequest) (engine.Result, error) {
	return runCommand(request, r.Command, []string{"STATIONS_PROMPT=" + promptFor(request)})
}

// The skill names are only text: what a skill is, and where it is found, belongs to the AI tool.
func promptFor(request engine.RunRequest) string {
	return fmt.Sprintf(
		"Work on ticket %s at stage %s. Use these skills: %s.\n"+
			"When you finish, write %s in the current folder: JSON with an \"outcome\" (such as \"%s\" or \"%s\"), "+
			"a short \"reason\", a list of \"links\", and your \"cost\" in dollars.",
		request.TicketID, request.Stage.ID, strings.Join(request.Stage.Skills, ", "), resultFileName, config.OutcomeSucceeded, config.OutcomeFailed)
}
