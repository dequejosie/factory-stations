// Package githubtest is a fake GitHub for tests. It answers GraphQL requests with queued replies and records them.
package githubtest

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

type Call struct {
	Query     string
	Variables map[string]any
}

func (c Call) IsMutation() bool {
	return strings.HasPrefix(strings.TrimSpace(c.Query), "mutation")
}

// Client answers each request with the next queued reply and records every call.
type Client struct {
	Replies       []string
	Calls         []Call
	FailMutations bool
	FailQueries   bool
}

func (c *Client) Query(query string, variables map[string]any) (json.RawMessage, error) {
	call := Call{Query: query, Variables: variables}
	c.Calls = append(c.Calls, call)
	if call.IsMutation() && c.FailMutations {
		return nil, errors.New("github refused the change")
	}
	if !call.IsMutation() && c.FailQueries {
		return nil, errors.New("github is down")
	}
	if len(c.Replies) == 0 {
		return json.RawMessage(`{}`), nil
	}
	reply := c.Replies[0]
	c.Replies = c.Replies[1:]
	return json.RawMessage(reply), nil
}

func (c *Client) Mutations() []Call {
	var out []Call
	for _, call := range c.Calls {
		if call.IsMutation() {
			out = append(out, call)
		}
	}
	return out
}

const (
	StatusFieldJSON  = `{"id":"F-status","name":"Status","options":[{"id":"O-write","name":"Write","color":"GRAY","description":""},{"id":"O-review","name":"Review","color":"BLUE","description":"look at it"}]}`
	OutcomeFieldJSON = `{"id":"F-outcome","name":"Outcome"}`
	BothFieldsJSON   = StatusFieldJSON + "," + OutcomeFieldJSON
)

func ProjectReply(fields, items string, hasNext bool, cursor string) string {
	return `{"repositoryOwner":{"projectV2":{"id":"P-1","fields":{"nodes":[` + fields + `]},` +
		`"items":{"pageInfo":{"hasNextPage":` + strconv.FormatBool(hasNext) + `,"endCursor":"` + cursor + `"},"nodes":[` + items + `]}}}}`
}

// IssueItem is an issue of acme/app on the project. An empty status or outcome means the field is not set.
func IssueItem(itemID string, number int, status, outcome string) string {
	item := `{"id":"` + itemID + `","content":{"__typename":"Issue","number":` + strconv.Itoa(number) + `,"repository":{"nameWithOwner":"acme/app"}}`
	if status != "" {
		item += `,"status":{"name":"` + status + `"}`
	}
	if outcome != "" {
		item += `,"outcome":{"text":"` + outcome + `"}`
	}
	return item + `}`
}
