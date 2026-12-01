package githubboard

import (
	"github.com/dequejosie/factory-stations/internal/githubboard/githubtest"
	"slices"
	"strings"
	"testing"
)

func TestInitAddsTheMissingStatusOptionsAndTheOutcomeField(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.StatusFieldJSON, "", false, "")}}

	added, err := Init(client, testRef, []string{"Write", "Review", "Done"}, false)

	if err != nil {
		t.Fatal(err)
	}
	want := []string{`Status option "Done"`, "Outcome field"}
	if !slices.Equal(added, want) {
		t.Errorf("added = %v, want %v", added, want)
	}
	mutations := client.Mutations()
	if len(mutations) != 2 {
		t.Fatalf("got %d mutations, want 2", len(mutations))
	}
	options := mutations[0].Variables["options"].([]map[string]any)
	names := make([]string, len(options))
	for i, option := range options {
		names[i] = option["name"].(string)
	}
	if !slices.Equal(names, []string{"Write", "Review", "Done"}) {
		t.Errorf("option names sent = %v, want the old ones in order, then the new one", names)
	}
	if options[0]["id"] != "O-write" || options[1]["id"] != "O-review" {
		t.Errorf("existing options were sent without their ids: %v", options)
	}
	if _, hasID := options[2]["id"]; hasID {
		t.Errorf("the new option should have no id: %v", options[2])
	}
	if mutations[1].Variables["name"] != OutcomeField {
		t.Errorf("created field = %v, want %s", mutations[1].Variables["name"], OutcomeField)
	}
}

func TestInitAddsNothingWhenEverythingIsThere(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(fieldsJSON(), githubtest.IssueItem("I-1", 1, "Write", ""), false, "")}}

	added, err := Init(client, testRef, []string{"Write", "Review"}, false)

	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 0 || len(client.Mutations()) != 0 {
		t.Errorf("added = %v, mutations = %d, want nothing", added, len(client.Mutations()))
	}
}

func TestInitDryRunListsChangesAndSendsNone(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.StatusFieldJSON, "", false, "")}}

	added, err := Init(client, testRef, []string{"Write", "Review", "Done"}, true)

	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 2 {
		t.Errorf("added = %v, want 2 entries", added)
	}
	if len(client.Mutations()) != 0 {
		t.Error("a dry run sent a change to GitHub")
	}
}

func TestInitReturnsTheErrorWhenGitHubRefusesAChange(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.StatusFieldJSON, "", false, "")}, FailMutations: true}

	_, err := Init(client, testRef, []string{"Write", "Review"}, false)

	if err == nil || !strings.Contains(err.Error(), "refused") {
		t.Errorf("err = %v, want the client's error", err)
	}
}

func TestInitNeedsAStatusFieldAlready(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.OutcomeFieldJSON, "", false, "")}}

	_, err := Init(client, testRef, []string{"Write"}, false)

	if err == nil || !strings.Contains(err.Error(), StatusField) {
		t.Errorf("err = %v, want it to say the project has no Status field", err)
	}
}

func TestInitAddsOptionsWhileItemsHaveAStatusAndSendsTheExistingOptionsWithTheirIds(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.BothFieldsJSON, githubtest.IssueItem("I-1", 1, "Write", ""), false, "")}}

	added, err := Init(client, testRef, []string{"Write", "Review", "Done"}, false)

	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(added, []string{`Status option "Done"`}) {
		t.Errorf("added = %v, want the Done option", added)
	}
	options := client.Mutations()[0].Variables["options"].([]map[string]any)
	if options[0]["id"] != "O-write" || options[1]["id"] != "O-review" {
		t.Errorf("existing options were sent without their ids, so GitHub could clear item statuses: %v", options)
	}
}
