package githubboard

import (
	"fmt"
	"github.com/dequejosie/factory-stations/internal/githubboard/githubtest"
	"slices"
	"strings"
	"testing"

	"github.com/dequejosie/factory-stations/internal/board"
)

var testRef = Ref{Owner: "acme", Number: 4}

func fieldsJSON() string { return githubtest.BothFieldsJSON }

func TestTicketsTurnItemsIntoTicketsWithIdColumnAndOutcome(t *testing.T) {
	pullRequest := `{"id":"I-pr","content":{"__typename":"PullRequest","number":9,"repository":{"nameWithOwner":"acme/web"}},"status":{"name":"Review"},"outcome":{"text":"approved"}}`
	draft := `{"id":"I-draft","content":{"__typename":"DraftIssue"},"status":{"name":"Write"}}`
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(fieldsJSON(), githubtest.IssueItem("I-1", 7, "Write", "")+","+pullRequest+","+draft, false, "")}}

	tickets, err := Open(client, testRef).Tickets()

	if err != nil {
		t.Fatal(err)
	}
	want := []board.Ticket{
		{ID: "acme/app#7", Column: "Write"},
		{ID: "acme/web#9", Column: "Review", Outcome: "approved"},
	}
	if !slices.Equal(tickets, want) {
		t.Errorf("tickets = %+v, want %+v", tickets, want)
	}
}

func TestTicketsReadsAProjectOfTwoHundredFiftyItemsInFull(t *testing.T) {
	pageOf := func(from, to int) string {
		var items []string
		for n := from; n < to; n++ {
			items = append(items, githubtest.IssueItem(fmt.Sprintf("I-%d", n), n, "Write", ""))
		}
		return strings.Join(items, ",")
	}
	client := &githubtest.Client{Replies: []string{
		githubtest.ProjectReply(fieldsJSON(), pageOf(0, 100), true, "cursor-1"),
		githubtest.ProjectReply(fieldsJSON(), pageOf(100, 200), true, "cursor-2"),
		githubtest.ProjectReply(fieldsJSON(), pageOf(200, 250), false, ""),
	}}

	tickets, err := Open(client, testRef).Tickets()

	if err != nil {
		t.Fatal(err)
	}
	if len(tickets) != 250 {
		t.Errorf("got %d tickets, want 250", len(tickets))
	}
	if len(client.Calls) != 3 {
		t.Fatalf("got %d requests, want 3", len(client.Calls))
	}
	if after := client.Calls[1].Variables["after"]; after != "cursor-1" {
		t.Errorf("second request after = %v, want cursor-1", after)
	}
	if after := client.Calls[2].Variables["after"]; after != "cursor-2" {
		t.Errorf("third request after = %v, want cursor-2", after)
	}
}

func TestTicketsReturnsTheErrorWhenGitHubFails(t *testing.T) {
	client := &githubtest.Client{FailQueries: true}

	_, err := Open(client, testRef).Tickets()

	if err == nil || !strings.Contains(err.Error(), "github is down") {
		t.Errorf("err = %v, want the client's error", err)
	}
}

func TestTicketsExplainsAMissingProject(t *testing.T) {
	client := &githubtest.Client{Replies: []string{`{"repositoryOwner":{"projectV2":null}}`}}

	_, err := Open(client, testRef).Tickets()

	if err == nil || !strings.Contains(err.Error(), "acme/4") {
		t.Errorf("err = %v, want it to name the project acme/4", err)
	}
}

func TestTicketsAsksForStationsInitWhenTheOutcomeFieldIsMissing(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.StatusFieldJSON, "", false, "")}}

	_, err := Open(client, testRef).Tickets()

	if err == nil || !strings.Contains(err.Error(), "stations init") {
		t.Errorf("err = %v, want it to say to run stations init", err)
	}
}

func TestMoveSetsStatusAndClearsOutcomeInOneRequest(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(fieldsJSON(), githubtest.IssueItem("I-1", 7, "Review", "approved"), false, "")}}
	b := Open(client, testRef)
	if _, err := b.Tickets(); err != nil {
		t.Fatal(err)
	}

	if err := b.Move("acme/app#7", "Write", "Write"); err != nil {
		t.Fatal(err)
	}

	mutations := client.Mutations()
	if len(mutations) != 1 {
		t.Fatalf("got %d mutations, want 1", len(mutations))
	}
	wantVariables := map[string]any{
		"project": "P-1", "item": "I-1", "statusField": "F-status", "option": "O-write", "outcomeField": "F-outcome",
	}
	for name, want := range wantVariables {
		if got := mutations[0].Variables[name]; got != want {
			t.Errorf("variable %s = %v, want %v", name, got, want)
		}
	}
	if !strings.Contains(mutations[0].Query, "clearProjectV2ItemFieldValue") {
		t.Errorf("mutation does not clear the outcome: %s", mutations[0].Query)
	}
}

func TestMoveReturnsAnErrorWhenGitHubRefuses(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(fieldsJSON(), githubtest.IssueItem("I-1", 7, "Review", ""), false, "")}, FailMutations: true}
	b := Open(client, testRef)
	if _, err := b.Tickets(); err != nil {
		t.Fatal(err)
	}

	err := b.Move("acme/app#7", "Write", "Write")

	if err == nil || !strings.Contains(err.Error(), "refused") {
		t.Errorf("err = %v, want the client's error", err)
	}
}

func TestMoveRefusesAnUnknownTicketOrColumn(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(fieldsJSON(), githubtest.IssueItem("I-1", 7, "Review", ""), false, "")}}
	b := Open(client, testRef)
	if _, err := b.Tickets(); err != nil {
		t.Fatal(err)
	}

	if err := b.Move("acme/app#99", "Write", "Write"); err == nil {
		t.Error("Move of an unknown ticket returned no error")
	}
	if err := b.Move("acme/app#7", "Nowhere", "Nowhere"); err == nil || !strings.Contains(err.Error(), "stations init") {
		t.Errorf("err = %v, want an unknown column to point to stations init", err)
	}
	if len(client.Mutations()) != 0 {
		t.Error("a refused move still sent a change to GitHub")
	}
}

func TestMoveLoadsTheProjectItselfWhenNobodyListedFirst(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(fieldsJSON(), githubtest.IssueItem("I-1", 7, "Review", ""), false, "")}}

	if err := Open(client, testRef).Move("acme/app#7", "Write", "Write"); err != nil {
		t.Fatal(err)
	}

	if len(client.Mutations()) != 1 {
		t.Errorf("got %d mutations, want 1", len(client.Mutations()))
	}
}

func sharedBoardFields() string {
	return githubtest.BothFieldsJSON + "," + githubtest.StageFieldJSON + "," + githubtest.FactoryFieldJSON
}

func TestTicketsReadTheStageAndTheFactory(t *testing.T) {
	item := githubtest.Item{ID: "I-1", Number: 7, Status: "Write", Stage: "Fix", Factory: "bug-fix"}.JSON()
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(sharedBoardFields(), item, false, "")}}

	tickets, err := Open(client, testRef).Tickets()

	if err != nil {
		t.Fatal(err)
	}
	want := []board.Ticket{{ID: "acme/app#7", Column: "Write", Stage: "Fix", Factory: "bug-fix"}}
	if !slices.Equal(tickets, want) {
		t.Errorf("tickets = %+v, want %+v", tickets, want)
	}
}

func TestMoveSetsStatusAndStageAndClearsOutcomeInOneRequest(t *testing.T) {
	item := githubtest.Item{ID: "I-1", Number: 7, Status: "Review", Outcome: "approved", Stage: "Check"}.JSON()
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(sharedBoardFields(), item, false, "")}}

	if err := Open(client, testRef).Move("acme/app#7", "Fix", "Write"); err != nil {
		t.Fatal(err)
	}

	mutations := client.Mutations()
	if len(mutations) != 1 {
		t.Fatalf("got %d mutations, want 1", len(mutations))
	}
	wantVariables := map[string]any{
		"project": "P-1", "item": "I-1", "statusField": "F-status", "option": "O-write", "outcomeField": "F-outcome",
		"stageField": "F-stage", "stageOption": "O-fix",
	}
	for name, want := range wantVariables {
		if got := mutations[0].Variables[name]; got != want {
			t.Errorf("variable %s = %v, want %v", name, got, want)
		}
	}
	if strings.Count(mutations[0].Query, "updateProjectV2ItemFieldValue") != 2 || !strings.Contains(mutations[0].Query, "clearProjectV2ItemFieldValue") {
		t.Errorf("mutation does not set Status and Stage and clear Outcome: %s", mutations[0].Query)
	}
}

func TestMoveSetsOnlyStatusOnAProjectWithNoStageField(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(fieldsJSON(), githubtest.IssueItem("I-1", 7, "Review", ""), false, "")}}

	if err := Open(client, testRef).Move("acme/app#7", "Write", "Write"); err != nil {
		t.Fatal(err)
	}

	mutations := client.Mutations()
	if len(mutations) != 1 || strings.Count(mutations[0].Query, "updateProjectV2ItemFieldValue") != 1 {
		t.Errorf("mutations = %+v, want one that sets Status only", mutations)
	}
}

func TestMoveToAStageWithNoOptionAsksForStationsInit(t *testing.T) {
	item := githubtest.Item{ID: "I-1", Number: 7, Status: "Review", Stage: "Fix"}.JSON()
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(sharedBoardFields(), item, false, "")}}

	err := Open(client, testRef).Move("acme/app#7", "Polish", "Write")

	if err == nil || !strings.Contains(err.Error(), "stations init") || !strings.Contains(err.Error(), `"Polish"`) {
		t.Errorf("err = %v, want it to name the stage and say to run stations init", err)
	}
	if len(client.Mutations()) != 0 {
		t.Error("a refused move still sent a change to GitHub")
	}
}
