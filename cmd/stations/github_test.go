package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dequejosie/factory-stations/internal/githubboard/githubtest"
	"github.com/dequejosie/factory-stations/internal/lockfile"
)

func runCommandOnGitHub(client *githubtest.Client, args ...string) (exitCode int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	exitCode = runWith(args, &out, &errOut, client)
	return exitCode, out.String(), errOut.String()
}

func useDataFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("STATIONS_HOME", dir)
	return dir
}

func projectWithOneTicketInWrite() *githubtest.Client {
	return &githubtest.Client{Replies: []string{
		githubtest.ProjectReply(githubtest.BothFieldsJSON, githubtest.IssueItem("I-7", 7, "Write", ""), false, ""),
	}}
}

func exampleFactoryConfig(t *testing.T) string {
	t.Helper()
	configPath, _ := copyOfExampleFactory(t, `{"tickets":[]}`)
	return configPath
}

func TestDispatchOnAGitHubBoardMovesTheTicketAndSavesCountsInTheDataFolder(t *testing.T) {
	dataFolder := useDataFolder(t)
	client := projectWithOneTicketInWrite()

	code, stdout, stderr := runCommandOnGitHub(client, "dispatch", exampleFactoryConfig(t), "github:acme/4")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if want := `acme/app#7: write -> review (outcome "succeeded")`; !strings.Contains(stdout, want) {
		t.Errorf("stdout is missing %q:\n%s", want, stdout)
	}
	mutations := client.Mutations()
	if len(mutations) != 1 || mutations[0].Variables["option"] != "O-review" {
		t.Errorf("mutations = %+v, want one move to the Review option", mutations)
	}
	if _, err := os.Stat(filepath.Join(dataFolder, "github-acme-4.history.json")); err != nil {
		t.Errorf("no history file in the data folder: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dataFolder, "github-acme-4.lock")); err == nil {
		t.Error("the lock file is still there after the run")
	}
}

func TestDispatchDryRunOnAGitHubBoardSendsNoChangeToGitHub(t *testing.T) {
	dataFolder := useDataFolder(t)
	client := projectWithOneTicketInWrite()

	code, stdout, stderr := runCommandOnGitHub(client, "dispatch", "--dry-run", exampleFactoryConfig(t), "github:acme/4")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if !strings.Contains(stdout, "acme/app#7") {
		t.Errorf("stdout = %q, want it to list the ticket", stdout)
	}
	if len(client.Mutations()) != 0 {
		t.Errorf("a dry run sent %d changes to GitHub", len(client.Mutations()))
	}
	if entries, _ := os.ReadDir(dataFolder); len(entries) != 0 {
		t.Errorf("a dry run wrote files: %v", entries)
	}
}

func TestDispatchOnAGitHubBoardThatCannotBeListedDoesNothing(t *testing.T) {
	dataFolder := useDataFolder(t)
	client := &githubtest.Client{FailQueries: true}

	code, stdout, stderr := runCommandOnGitHub(client, "dispatch", exampleFactoryConfig(t), "github:acme/4")

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "github is down") {
		t.Errorf("stderr = %q, want the listing error", stderr)
	}
	if stdout != "" || len(client.Mutations()) != 0 {
		t.Errorf("stdout = %q, mutations = %d, want nothing done", stdout, len(client.Mutations()))
	}
	if _, err := os.Stat(filepath.Join(dataFolder, "github-acme-4.history.json")); err == nil {
		t.Error("a failed run wrote a history file")
	}
}

func TestDispatchRefusesABoardNameThatIsNotAProject(t *testing.T) {
	useDataFolder(t)
	for _, name := range []string{"github:acme", "github:acme/x", "github:/4", "github:../etc/4", "github:acme/0"} {
		code, _, stderr := runCommandOnGitHub(&githubtest.Client{}, "dispatch", "--dry-run", exampleFactoryConfig(t), name)

		if code != 1 || !strings.Contains(stderr, "github:<owner>/<project-number>") {
			t.Errorf("%s: exit code = %d, stderr = %q, want 1 and the expected form", name, code, stderr)
		}
	}
}

func projectMissingDoneAndOutcome() *githubtest.Client {
	return &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.StatusFieldJSON, "", false, "")}}
}

func TestInitAddsWhatTheFactoryNeeds(t *testing.T) {
	client := projectMissingDoneAndOutcome()

	code, stdout, stderr := runCommandOnGitHub(client, "init", exampleFactoryConfig(t), "github:acme/4")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	for _, want := range []string{`added Status option "Needs attention"`, `added Status option "Published"`, "added Outcome field"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout is missing %q:\n%s", want, stdout)
		}
	}
	if len(client.Mutations()) != 2 {
		t.Errorf("got %d mutations, want 2", len(client.Mutations()))
	}
}

func TestInitDryRunListsChangesAndSendsNone(t *testing.T) {
	client := projectMissingDoneAndOutcome()

	code, stdout, _ := runCommandOnGitHub(client, "init", "--dry-run", exampleFactoryConfig(t), "github:acme/4")

	if code != 0 || !strings.Contains(stdout, `would add Status option "Published"`) {
		t.Errorf("exit code = %d, stdout = %q, want a list of what would be added", code, stdout)
	}
	if len(client.Mutations()) != 0 {
		t.Error("a dry run sent a change to GitHub")
	}
}

func TestInitSaysWhenThereIsNothingToAdd(t *testing.T) {
	allColumns := `{"id":"F-status","name":"Status","options":[
		{"id":"1","name":"Write","color":"GRAY","description":""},{"id":"2","name":"Review","color":"GRAY","description":""},
		{"id":"3","name":"Needs attention","color":"GRAY","description":""},{"id":"4","name":"Published","color":"GRAY","description":""}]}`
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(allColumns+","+githubtest.OutcomeFieldJSON, "", false, "")}}

	code, stdout, _ := runCommandOnGitHub(client, "init", exampleFactoryConfig(t), "github:acme/4")

	if code != 0 || !strings.Contains(stdout, "nothing to add") {
		t.Errorf("exit code = %d, stdout = %q, want %q", code, stdout, "nothing to add")
	}
	if len(client.Mutations()) != 0 {
		t.Error("init changed a project that was complete")
	}
}

func TestInitRefusesAFileBoard(t *testing.T) {
	code, _, stderr := runCommandOnGitHub(&githubtest.Client{}, "init", exampleFactoryConfig(t), "board.json")

	if code != 1 || !strings.Contains(stderr, "github:<owner>/<project-number>") {
		t.Errorf("exit code = %d, stderr = %q, want 1 and the expected form", code, stderr)
	}
}

func TestInitRefusesAnInvalidConfig(t *testing.T) {
	client := &githubtest.Client{}

	code, _, _ := runCommandOnGitHub(client, "init", "../../testdata/invalid/unknown-kind.json", "github:acme/4")

	if code != 1 || len(client.Calls) != 0 {
		t.Errorf("exit code = %d, calls = %d, want 1 and no request to GitHub", code, len(client.Calls))
	}
}

func TestInitAddsTheStageAndFactoryFieldsForAFactoryOnASharedBoard(t *testing.T) {
	configPath, _ := copyOfExampleFactoryOnASharedBoard(t, `{"tickets":[]}`)
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Dir(configPath), filepath.Base(configPath), strings.Replace(string(config), "{", `{ "intakeColumn": "Ready",`, 1))
	client := &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.BothFieldsJSON, "", false, "")}}

	code, stdout, stderr := runCommandOnGitHub(client, "init", configPath, "github:acme/4")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	for _, want := range []string{
		`added Status option "Ready"`, "added Stage field", `added Stage option "Write"`, `added Stage option "Review"`,
		`added Stage option "Needs attention"`, `added Stage option "Published"`, "added Factory field", `added Factory option "blog"`,
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout is missing %q:\n%s", want, stdout)
		}
	}
	if strings.Count(stdout, `Status option "Write"`) != 0 {
		t.Errorf("init added a Status option the project already has:\n%s", stdout)
	}
}

func exampleFactoryNamed(t *testing.T, factory string) string {
	t.Helper()
	configPath, _ := copyOfExampleFactory(t, `{"tickets":[]}`)
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	return writeFile(t, filepath.Dir(configPath), "factory.json", strings.Replace(string(config), "{", `{ "factory": "`+factory+`",`, 1))
}

func projectWithOneTicketOf(factory string) *githubtest.Client {
	item := githubtest.Item{ID: "I-7", Number: 7, Status: "Write", Factory: factory}.JSON()
	return &githubtest.Client{Replies: []string{githubtest.ProjectReply(githubtest.BothFieldsJSON, item, false, "")}}
}

func TestTwoFactoriesOnOneProjectKeepTheirOwnHistoryAndLock(t *testing.T) {
	dataFolder := useDataFolder(t)
	blogLock, err := lockfile.Acquire(filepath.Join(dataFolder, "github-acme-4.blog.lock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { blogLock.Release() })

	podcastCode, _, podcastErr := runCommandOnGitHub(projectWithOneTicketOf("podcast"), "dispatch", exampleFactoryNamed(t, "podcast"), "github:acme/4")
	blogCode, _, blogErr := runCommandOnGitHub(projectWithOneTicketOf("blog"), "dispatch", exampleFactoryNamed(t, "blog"), "github:acme/4")

	if podcastCode != 0 {
		t.Errorf("the podcast factory could not run while the blog factory held its lock: exit code %d, stderr %q", podcastCode, podcastErr)
	}
	if _, err := os.Stat(filepath.Join(dataFolder, "github-acme-4.podcast.history.json")); err != nil {
		t.Errorf("no history file named after the podcast factory: %v", err)
	}
	if blogCode != 3 || !strings.Contains(blogErr, "another dispatch is running") {
		t.Errorf("blog factory: exit code = %d, stderr = %q, want 3 because its own lock is held", blogCode, blogErr)
	}
	if _, err := os.Stat(filepath.Join(dataFolder, "github-acme-4.history.json")); err == nil {
		t.Error("a factory with a name wrote the history file of a factory without one")
	}
}

func TestStatusOnAGitHubBoardSendsNoChangeAndWritesNothing(t *testing.T) {
	dataFolder := useDataFolder(t)
	client := projectWithOneTicketInWrite()

	code, stdout, stderr := runCommandOnGitHub(client, "status", exampleFactoryConfig(t), "github:acme/4")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if !strings.Contains(stdout, "acme/app#7 queued: would run stage write") {
		t.Errorf("stdout = %q, want the ticket queued in write", stdout)
	}
	if len(client.Mutations()) != 0 {
		t.Errorf("status sent %d changes to GitHub", len(client.Mutations()))
	}
	if entries, _ := os.ReadDir(dataFolder); len(entries) != 0 {
		t.Errorf("status wrote files: %v", entries)
	}
}
