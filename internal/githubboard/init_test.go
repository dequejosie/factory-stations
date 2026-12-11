package githubboard

import (
	"github.com/dequejosie/factory-stations/internal/githubboard/githubtest"
	"slices"
	"strings"
	"testing"
)

func TestInitAddsTheMissingStatusOptionsAndTheOutcomeField(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.StatusFieldJSON, "", false, "")}}

	added, err := Init(client, testRef, Needs{Columns: []string{"Write", "Review", "Done"}}, false)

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

	added, err := Init(client, testRef, Needs{Columns: []string{"Write", "Review"}}, false)

	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 0 || len(client.Mutations()) != 0 {
		t.Errorf("added = %v, mutations = %d, want nothing", added, len(client.Mutations()))
	}
}

func TestInitDryRunListsChangesAndSendsNone(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.StatusFieldJSON, "", false, "")}}

	added, err := Init(client, testRef, Needs{Columns: []string{"Write", "Review", "Done"}}, true)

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

	_, err := Init(client, testRef, Needs{Columns: []string{"Write", "Review"}}, false)

	if err == nil || !strings.Contains(err.Error(), "refused") {
		t.Errorf("err = %v, want the client's error", err)
	}
}

func TestInitNeedsAStatusFieldAlready(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.OutcomeFieldJSON, "", false, "")}}

	_, err := Init(client, testRef, Needs{Columns: []string{"Write"}}, false)

	if err == nil || !strings.Contains(err.Error(), StatusField) {
		t.Errorf("err = %v, want it to say the project has no Status field", err)
	}
}

func TestInitAddsOptionsWhileItemsHaveAStatusAndSendsTheExistingOptionsWithTheirIds(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.BothFieldsJSON, githubtest.IssueItem("I-1", 1, "Write", ""), false, "")}}

	added, err := Init(client, testRef, Needs{Columns: []string{"Write", "Review", "Done"}}, false)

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

func TestInitCreatesTheStageAndFactoryFieldsWithTheirOptions(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.BothFieldsJSON, "", false, "")}}
	needs := Needs{Columns: []string{"Write", "Working", "Working"}, Stages: []string{"Fix", "Check"}, Factory: "bug-fix"}

	added, err := Init(client, testRef, needs, false)

	if err != nil {
		t.Fatal(err)
	}
	want := []string{`Status option "Working"`, "Stage field", `Stage option "Fix"`, `Stage option "Check"`, "Factory field", `Factory option "bug-fix"`}
	if !slices.Equal(added, want) {
		t.Errorf("added = %v, want %v", added, want)
	}
	mutations := client.Mutations()
	if len(mutations) != 3 {
		t.Fatalf("got %d mutations, want 3", len(mutations))
	}
	for i, field := range []string{StageField, FactoryField} {
		created := mutations[i+1]
		if created.Variables["name"] != field || !strings.Contains(created.Query, "SINGLE_SELECT") {
			t.Errorf("mutation %d = %+v, want one that creates the single-select field %s", i+2, created, field)
		}
	}
	stageOptions := mutations[1].Variables["options"].([]map[string]any)
	if len(stageOptions) != 2 || stageOptions[0]["name"] != "Fix" || stageOptions[1]["name"] != "Check" {
		t.Errorf("Stage options sent = %v, want Fix and Check", stageOptions)
	}
}

func TestInitAddsOnlyTheMissingStageAndFactoryOptions(t *testing.T) {
	fields := githubtest.BothFieldsJSON + "," + githubtest.StageFieldJSON + "," + githubtest.FactoryFieldJSON
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(fields, "", false, "")}}

	added, err := Init(client, testRef, Needs{Columns: []string{"Write"}, Stages: []string{"Fix", "Check"}, Factory: "triage"}, false)

	if err != nil {
		t.Fatal(err)
	}
	if want := []string{`Stage option "Check"`, `Factory option "triage"`}; !slices.Equal(added, want) {
		t.Errorf("added = %v, want %v", added, want)
	}
	mutations := client.Mutations()
	if len(mutations) != 2 || mutations[0].Variables["field"] != "F-stage" || mutations[1].Variables["field"] != "F-factory" {
		t.Fatalf("mutations = %+v, want one option update each for Stage and Factory", mutations)
	}
	if options := mutations[0].Variables["options"].([]map[string]any); options[0]["id"] != "O-fix" {
		t.Errorf("the existing Stage option was sent without its id: %v", options)
	}
}

func TestInitAddsNothingWhenTheSharedBoardFieldsAreThere(t *testing.T) {
	fields := githubtest.BothFieldsJSON + "," + githubtest.StageFieldJSON + "," + githubtest.FactoryFieldJSON
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(fields, "", false, "")}}

	added, err := Init(client, testRef, Needs{Columns: []string{"Write"}, Stages: []string{"Fix"}, Factory: "bug-fix"}, false)

	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 0 || len(client.Mutations()) != 0 {
		t.Errorf("added = %v, mutations = %d, want nothing", added, len(client.Mutations()))
	}
}

func TestInitDryRunListsTheSharedBoardFieldsAndSendsNoChange(t *testing.T) {
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.BothFieldsJSON, "", false, "")}}

	added, err := Init(client, testRef, Needs{Columns: []string{"Write"}, Stages: []string{"Fix"}, Factory: "bug-fix"}, true)

	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Stage field", `Stage option "Fix"`, "Factory field", `Factory option "bug-fix"`}; !slices.Equal(added, want) {
		t.Errorf("added = %v, want %v", added, want)
	}
	if len(client.Mutations()) != 0 {
		t.Error("a dry run sent a change to GitHub")
	}
}
