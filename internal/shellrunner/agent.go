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
	Command   string
	ConfigDir string
}

func (r AgentRunner) Run(request engine.RunRequest) (engine.Result, error) {
	return runCommand(request, r.Command, r.ConfigDir, func(resultPath string) []string {
		return []string{"STATIONS_PROMPT=" + promptFor(request, resultPath)}
	})
}

// The skill names are only text: what a skill is, and where it is found, belongs to the AI tool.
func promptFor(request engine.RunRequest, resultPath string) string {
	var prompt strings.Builder
	fmt.Fprintf(&prompt, "Work on ticket %s at stage %s. Use these skills: %s.\n",
		request.TicketID, request.Stage.ID, strings.Join(request.Stage.Skills, ", "))
	if len(request.RepoPaths) > 0 {
		prompt.WriteString("The repos are checked out on this ticket's branch here:\n")
		for _, repo := range sortedRepoNames(request.RepoPaths) {
			fmt.Fprintf(&prompt, "- %s: %s (also in $%s)\n", repo, request.RepoPaths[repo], config.RepoPathVariable(repo))
		}
	}
	fmt.Fprintf(&prompt, "When you finish, write %s to %s (also in $%s): JSON with an \"outcome\" (such as \"%s\" or \"%s\"), "+
		"a short \"reason\", a list of \"links\", and your \"cost\" in dollars.",
		resultFileName, resultPath, resultFileVariable, config.OutcomeSucceeded, config.OutcomeFailed)
	return prompt.String()
}
