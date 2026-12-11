package workdir

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/dequejosie/factory-stations/internal/workdir/gittest"
)

const ticket = "owner/repo#12"

type setup struct {
	reposDir string
	workRoot string
	folders  *Folders
}

func newSetup(t *testing.T, repos []string, boardTicketIDs ...string) setup {
	t.Helper()
	gittest.Isolate(t)
	reposDir := filepath.Join(t.TempDir(), "clones")
	for _, repo := range repos {
		gittest.Clone(t, reposDir, repo)
	}
	workRoot := filepath.Join(t.TempDir(), "work")
	folders, err := New(Layout{Repos: repos, ReposDir: reposDir, WorkRoot: workRoot}, boardTicketIDs)
	if err != nil {
		t.Fatal(err)
	}
	return setup{reposDir: reposDir, workRoot: workRoot, folders: folders}
}

func mustPrepare(t *testing.T, folders *Folders, ticketID string) Folder {
	t.Helper()
	folder, err := folders.Prepare(ticketID)
	if err != nil {
		t.Fatal(err)
	}
	return folder
}

func writeIn(t *testing.T, dir, name, content string) {
	t.Helper()
	if dir == "" {
		t.Fatalf("no folder to write %s in", name)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func wantErrorNaming(t *testing.T, err error, wants ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("got no error, want one naming %q", wants)
	}
	for _, want := range wants {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestSafeNameTurnsATicketIDIntoAFolderAndBranchName(t *testing.T) {
	if got, err := SafeName("owner/repo#12"); err != nil || got != "owner-repo-12" {
		t.Errorf("SafeName(owner/repo#12) = %q, %v, want owner-repo-12", got, err)
	}
}

func TestSafeNameRejectsIDsThatCannotBeMadeSafe(t *testing.T) {
	for _, id := range []string{"..", "", "/", "#"} {
		if got, err := SafeName(id); err == nil {
			t.Errorf("SafeName(%q) = %q, want an error", id, got)
		}
	}
}

func TestTwoTicketsOnTheBoardWithTheSameSafeNameAreRejected(t *testing.T) {
	s := newSetup(t, []string{"app"}, "owner/repo#12", "owner-repo-12")

	_, err := s.folders.Prepare("owner/repo#12")

	wantErrorNaming(t, err, "owner/repo#12", "owner-repo-12")
	if entries, _ := os.ReadDir(s.workRoot); len(entries) != 0 {
		t.Errorf("work folder holds %v, want nothing made", entries)
	}
}

func TestPrepareMakesAWorktreeForEachRepoOnABranchNamedByTheSafeName(t *testing.T) {
	s := newSetup(t, []string{"app", "web-app"}, ticket)

	folder := mustPrepare(t, s.folders, ticket)

	if want := filepath.Join(s.workRoot, "owner-repo-12"); folder.Path != want {
		t.Errorf("folder = %s, want %s", folder.Path, want)
	}
	for _, repo := range []string{"app", "web-app"} {
		checkout := filepath.Join(folder.Path, repo)
		if folder.RepoPaths[repo] != checkout {
			t.Errorf("RepoPaths[%s] = %q, want %q", repo, folder.RepoPaths[repo], checkout)
		}
		if got := gittest.Run(t, checkout, "branch", "--show-current"); got != "owner-repo-12" {
			t.Errorf("%s is on branch %q, want owner-repo-12", repo, got)
		}
		if !exists(filepath.Join(checkout, "README.md")) {
			t.Errorf("%s has no README.md, want the origin's files", repo)
		}
	}
}

func TestPrepareReusesTheFolderWithoutFetchingAgain(t *testing.T) {
	s := newSetup(t, []string{"app"}, ticket)
	first := mustPrepare(t, s.folders, ticket)
	writeIn(t, first.RepoPaths["app"], "from-the-first-stage.txt", "hello")
	gittest.Run(t, filepath.Join(s.reposDir, "app"), "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))

	second := mustPrepare(t, s.folders, ticket)

	if !exists(filepath.Join(second.RepoPaths["app"], "from-the-first-stage.txt")) {
		t.Error("the second stage does not see the first stage's file")
	}
}

func TestAHalfMadeFolderIsFinishedOnTheNextRunOnceTheCloneExists(t *testing.T) {
	s := newSetup(t, []string{"app"}, ticket)
	folders, err := New(Layout{Repos: []string{"app", "web"}, ReposDir: s.reposDir, WorkRoot: s.workRoot}, []string{ticket})
	if err != nil {
		t.Fatal(err)
	}
	_, err = folders.Prepare(ticket)
	wantErrorNaming(t, err, `repo "web"`)
	appCheckout := filepath.Join(s.workRoot, "owner-repo-12", "app")
	writeIn(t, appCheckout, "kept.txt", "still here")
	gittest.Clone(t, s.reposDir, "web")

	folder := mustPrepare(t, folders, ticket)

	if !exists(filepath.Join(folder.RepoPaths["app"], "kept.txt")) {
		t.Error("the repo made on the first run was not reused")
	}
	if got := gittest.Run(t, folder.RepoPaths["web"], "branch", "--show-current"); got != "owner-repo-12" {
		t.Errorf("web is on branch %q, want owner-repo-12", got)
	}
}

func TestPrepareNamesTheRepoWhenItsCloneIsMissing(t *testing.T) {
	s := newSetup(t, nil, ticket)
	folders, err := New(Layout{Repos: []string{"web"}, ReposDir: s.reposDir, WorkRoot: s.workRoot}, []string{ticket})
	if err != nil {
		t.Fatal(err)
	}

	_, err = folders.Prepare(ticket)

	wantErrorNaming(t, err, `repo "web"`, "no clone")
}

func TestPrepareNamesTheRepoWhenTheBranchExistsWithoutItsWorktree(t *testing.T) {
	s := newSetup(t, []string{"app", "web"}, ticket)
	gittest.Run(t, filepath.Join(s.reposDir, "web"), "branch", "owner-repo-12")

	_, err := s.folders.Prepare(ticket)

	wantErrorNaming(t, err, `repo "web"`, `branch "owner-repo-12"`)
}

func TestPrepareNamesTheRepoAndTheFixWhenOriginHeadIsNotSet(t *testing.T) {
	s := newSetup(t, []string{"web"}, ticket)
	gittest.Run(t, filepath.Join(s.reposDir, "web"), "remote", "set-head", "origin", "--delete")

	_, err := s.folders.Prepare(ticket)

	wantErrorNaming(t, err, `repo "web"`, "git remote set-head origin -a")
}

func TestPrepareNamesTheRepoWhenTheFetchFails(t *testing.T) {
	s := newSetup(t, []string{"web"}, ticket)
	gittest.Run(t, filepath.Join(s.reposDir, "web"), "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))

	_, err := s.folders.Prepare(ticket)

	wantErrorNaming(t, err, `repo "web"`, "fetch")
}

func TestPrepareForSeveralTicketsAtOnceRunsGitOneAtATime(t *testing.T) {
	tickets := []string{"T-1", "T-2", "T-3", "T-4"}
	s := newSetup(t, []string{"app"}, tickets...)
	var wg sync.WaitGroup
	errs := make([]error, len(tickets))

	for i, id := range tickets {
		wg.Go(func() { _, errs[i] = s.folders.Prepare(id) })
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Errorf("Prepare(%s) = %v", tickets[i], err)
		}
	}
}

func TestPathOfIsTheFolderPrepareMakes(t *testing.T) {
	s := newSetup(t, []string{"app"}, ticket)
	folder := mustPrepare(t, s.folders, ticket)

	got, err := s.folders.PathOf(ticket)

	if err != nil || got != folder.Path {
		t.Errorf("PathOf(%s) = %q, %v, want %q", ticket, got, err, folder.Path)
	}
}

func TestPathOfRejectsAnIDThatCannotBeMadeSafe(t *testing.T) {
	s := newSetup(t, nil, "..")

	if got, err := s.folders.PathOf(".."); err == nil {
		t.Errorf("PathOf(..) = %q, want an error", got)
	}
}

func TestPathOfRejectsTwoTicketsOnTheBoardWithTheSameSafeName(t *testing.T) {
	s := newSetup(t, nil, "owner/repo#12", "owner-repo-12")

	_, err := s.folders.PathOf("owner/repo#12")

	wantErrorNaming(t, err, "owner/repo#12", "owner-repo-12")
}

func TestCleanUpRemovesTheWorktreesTheBranchesAndTheFolder(t *testing.T) {
	s := newSetup(t, []string{"app", "web"}, ticket)
	folder := mustPrepare(t, s.folders, ticket)

	if err := s.folders.CleanUp(ticket); err != nil {
		t.Fatal(err)
	}

	if exists(folder.Path) {
		t.Errorf("%s is still there", folder.Path)
	}
	for _, repo := range []string{"app", "web"} {
		if gittest.BranchExists(t, filepath.Join(s.reposDir, repo), "owner-repo-12") {
			t.Errorf("branch owner-repo-12 is still in %s", repo)
		}
	}
}

func TestCleanUpOfATicketWithNoFolderDoesNothing(t *testing.T) {
	s := newSetup(t, []string{"app"}, ticket)

	if err := s.folders.CleanUp(ticket); err != nil {
		t.Errorf("CleanUp() = %v, want no error", err)
	}
}

func TestCleanUpKeepsAWorktreeWithUncommittedChangesUntilTheyAreGone(t *testing.T) {
	s := newSetup(t, []string{"app", "web"}, ticket)
	folder := mustPrepare(t, s.folders, ticket)
	writeIn(t, folder.RepoPaths["web"], "notes.txt", "not committed")

	err := s.folders.CleanUp(ticket)

	wantErrorNaming(t, err, `repo "web"`, "uncommitted changes")
	if !exists(filepath.Join(folder.RepoPaths["web"], "notes.txt")) {
		t.Fatal("the uncommitted file was removed")
	}
	if err := os.Remove(filepath.Join(folder.RepoPaths["web"], "notes.txt")); err != nil {
		t.Fatal(err)
	}
	if err := s.folders.CleanUp(ticket); err != nil {
		t.Fatalf("second CleanUp() = %v, want it to finish once the change is gone", err)
	}
	if exists(folder.Path) {
		t.Errorf("%s is still there", folder.Path)
	}
}

func TestCleanUpKeepsABranchWithUnpushedCommitsUntilTheyArePushed(t *testing.T) {
	s := newSetup(t, []string{"app"}, ticket)
	folder := mustPrepare(t, s.folders, ticket)
	checkout := folder.RepoPaths["app"]
	writeIn(t, checkout, "change.txt", "work")
	gittest.Run(t, checkout, "add", "change.txt")
	gittest.Run(t, checkout, "commit", "--quiet", "-m", "work")
	clone := filepath.Join(s.reposDir, "app")

	err := s.folders.CleanUp(ticket)

	wantErrorNaming(t, err, `repo "app"`, "not pushed")
	if !gittest.BranchExists(t, clone, "owner-repo-12") {
		t.Fatal("the branch with unpushed commits was deleted")
	}
	gittest.Run(t, clone, "push", "--quiet", "origin", "owner-repo-12")
	if err := s.folders.CleanUp(ticket); err != nil {
		t.Fatalf("second CleanUp() = %v, want it to finish once the commits are pushed", err)
	}
	if gittest.BranchExists(t, clone, "owner-repo-12") || exists(folder.Path) {
		t.Error("the branch or the folder is still there after the push")
	}
}

func TestNewReadsATildeAsTheHomeFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	folders, err := New(Layout{Repos: []string{"app"}, ReposDir: "~/clones", WorkRoot: "~/work"}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if folders.reposDir != filepath.Join(home, "clones") || folders.workRoot != filepath.Join(home, "work") {
		t.Errorf("reposDir = %s, workRoot = %s, want both inside %s", folders.reposDir, folders.workRoot, home)
	}
}
