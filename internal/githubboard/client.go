// Package githubboard is a board kept on a GitHub project. All talk to GitHub goes through Client,
// so tests use a fake and the real one can be replaced without touching the board.
package githubboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Client sends one GraphQL request and returns the "data" part of the answer.
// A GraphQL error in the answer must come back as an error.
type Client interface {
	Query(query string, variables map[string]any) (json.RawMessage, error)
}

// GH sends requests through the GitHub command line tool, so this repo never handles a token.
type GH struct{}

func (GH) Query(query string, variables map[string]any) (json.RawMessage, error) {
	body, err := json.Marshal(struct {
		Query     string         `json:"query"`
		Variables map[string]any `json:"variables,omitempty"`
	}{query, variables})
	if err != nil {
		return nil, err
	}

	command := exec.Command("gh", "api", "graphql", "--input", "-")
	command.Stdin = bytes.NewReader(body)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	stdout, runErr := command.Output()

	if answerErr := graphQLError(stdout); answerErr != nil {
		return nil, answerErr
	}
	if runErr != nil {
		return nil, fmt.Errorf("gh api graphql failed: %w: %s", runErr, strings.TrimSpace(stderr.String()))
	}
	var answer struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(stdout, &answer); err != nil {
		return nil, fmt.Errorf("gh api graphql gave an answer that is not JSON: %w", err)
	}
	return answer.Data, nil
}

func graphQLError(answer []byte) error {
	var parsed struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if json.Unmarshal(answer, &parsed) != nil || len(parsed.Errors) == 0 {
		return nil
	}
	messages := make([]string, len(parsed.Errors))
	for i, e := range parsed.Errors {
		messages[i] = e.Message
	}
	return errors.New("GitHub returned an error: " + strings.Join(messages, "; "))
}
