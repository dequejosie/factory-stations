// Package graph draws the stage list as a Mermaid diagram, so the diagram is never drawn by hand.
package graph

import (
	"fmt"
	"strings"

	"github.com/dequejosie/factory-stations/internal/config"
)

func Mermaid(stages []config.Stage) string {
	var out strings.Builder
	out.WriteString("flowchart TD\n")
	for _, stage := range stages {
		fmt.Fprintf(&out, "  %s\n", node(stage))
	}
	for _, stage := range stages {
		for _, transition := range stage.Transitions {
			fmt.Fprintf(&out, "  %s\n", edge(stage.ID, "-->", transition.When, transition.To))
		}
		if stage.OnError != "" {
			fmt.Fprintf(&out, "  %s\n", edge(stage.ID, "-.->", "error", stage.OnError))
		}
		if stage.OnTimeout != "" {
			fmt.Fprintf(&out, "  %s\n", edge(stage.ID, "-.->", "timeout", stage.OnTimeout))
		}
	}
	return out.String()
}

func node(stage config.Stage) string {
	label := quoted(displayName(stage))
	id := nodeID(stage.ID)
	switch role, _ := stage.Role(); role {
	case config.WaitsForPerson:
		return fmt.Sprintf("%s([%s])", id, label)
	case config.Finishes:
		return fmt.Sprintf("%s((%s))", id, label)
	default:
		return fmt.Sprintf("%s[%s]", id, label)
	}
}

func edge(from, arrow, label, to string) string {
	return fmt.Sprintf("%s %s|%s| %s", nodeID(from), arrow, quoted(label), nodeID(to))
}

func displayName(stage config.Stage) string {
	if stage.Name != "" {
		return stage.Name
	}
	return stage.ID
}

// A hyphen in a node id can be mistaken for arrow syntax, so ids use underscores.
func nodeID(id string) string {
	return strings.ReplaceAll(id, "-", "_")
}

func quoted(text string) string {
	return `"` + strings.ReplaceAll(text, `"`, "#quot;") + `"`
}
