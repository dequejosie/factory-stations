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
	StageFieldJSON   = `{"id":"F-stage","name":"Stage","options":[{"id":"O-fix","name":"Fix","color":"GRAY","description":""}]}`
	FactoryFieldJSON = `{"id":"F-factory","name":"Factory","options":[{"id":"O-bug-fix","name":"bug-fix","color":"GRAY","description":""}]}`
)

func ProjectReply(fields, items string, hasNext bool, cursor string) string {
	return `{"repositoryOwner":{"projectV2":{"id":"P-1","fields":{"nodes":[` + fields + `]},` +
		`"items":{"pageInfo":{"hasNextPage":` + strconv.FormatBool(hasNext) + `,"endCursor":"` + cursor + `"},"nodes":[` + items + `]}}}}`
}

// IssueItem is an issue of acme/app on the project. An empty status or outcome means the field is not set.
func IssueItem(itemID string, number int, status, outcome string) string {
	return Item{ID: itemID, Number: number, Status: status, Outcome: outcome}.JSON()
}

// Item is an issue of acme/app on the project. An empty field value means the field is not set.
type Item struct {
	ID                              string
	Number                          int
	Status, Outcome, Stage, Factory string
}

func (i Item) JSON() string {
	item := `{"id":"` + i.ID + `","content":{"__typename":"Issue","number":` + strconv.Itoa(i.Number) + `,"repository":{"nameWithOwner":"acme/app"}}`
	for _, value := range []struct{ alias, key, value string }{
		{"status", "name", i.Status}, {"outcome", "text", i.Outcome}, {"stage", "name", i.Stage}, {"factory", "name", i.Factory},
	} {
		if value.value != "" {
			item += `,"` + value.alias + `":{"` + value.key + `":"` + value.value + `"}`
		}
	}
	return item + `}`
}
