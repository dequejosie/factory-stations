// Package workdir gives each ticket its own folder, with one git worktree per repo on a branch named after the ticket.
package workdir

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type Layout struct {
	Repos []string
	// ReposDir holds one clone per repo, named after the repo.
	ReposDir string
	// WorkRoot holds one folder per ticket.
	WorkRoot string
}

type Folders struct {
	repos    []string
	reposDir string
	workRoot string
	// boardIDsByName finds two tickets on the board that would share a folder and a branch.
	boardIDsByName map[string][]string
	// Git locks its files while it works, so a second git command on the same clone fails.
	// One lock around all setup and cleanup is the simplest way to never run two at once.
	gitLock sync.Mutex
}

type Folder struct {
	Path      string
	RepoPaths map[string]string
}

const (
	homePrefix   = "~/"
	originHead   = "refs/remotes/origin/HEAD"
	branchPrefix = "refs/heads/"
)

var unsafeCharacters = regexp.MustCompile(`[^A-Za-z0-9_]+`)

// SafeName is the one rule that turns a ticket id into the name of its folder and its branches.
func SafeName(ticketID string) (string, error) {
	name := strings.Trim(unsafeCharacters.ReplaceAllString(ticketID, "-"), "-")
	if name == "" {
		return "", fmt.Errorf("ticket id %q cannot be made into a folder and branch name", ticketID)
	}
	return name, nil
}

// New takes the ids of every ticket on the board, so two tickets that would share a folder are refused.
func New(layout Layout, boardTicketIDs []string) (*Folders, error) {
	reposDir, err := absolute(layout.ReposDir)
	if err != nil {
		return nil, err
	}
	workRoot, err := absolute(layout.WorkRoot)
	if err != nil {
		return nil, err
	}
	boardIDsByName := map[string][]string{}
	for _, id := range boardTicketIDs {
		if name, err := SafeName(id); err == nil {
			boardIDsByName[name] = append(boardIDsByName[name], id)
		}
	}
	return &Folders{repos: layout.Repos, reposDir: reposDir, workRoot: workRoot, boardIDsByName: boardIDsByName}, nil
}

// absolute also reads a leading ~/ as the home folder, and makes the path absolute because git
// reads a relative worktree path from inside the clone.
func absolute(path string) (string, error) {
	if rest, found := strings.CutPrefix(path, homePrefix); found {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, rest)
	}
	return filepath.Abs(path)
}

func (f *Folders) nameFor(ticketID string) (string, error) {
	name, err := SafeName(ticketID)
	if err != nil {
		return "", err
	}
	for _, other := range f.boardIDsByName[name] {
		if other != ticketID {
			return "", fmt.Errorf("tickets %q and %q both give the folder and branch name %q", ticketID, other, name)
		}
	}
	return name, nil
}

// PathOf fails for every id that Prepare refuses, so a caller never shows a folder that cannot exist.
func (f *Folders) PathOf(ticketID string) (string, error) {
	_, path, err := f.nameAndPath(ticketID)
	return path, err
}

func (f *Folders) nameAndPath(ticketID string) (name, path string, err error) {
	name, err = f.nameFor(ticketID)
	if err != nil {
		return "", "", err
	}
	return name, filepath.Join(f.workRoot, name), nil
}

// Prepare makes the ticket's folder, or finishes or reuses one made before.
func (f *Folders) Prepare(ticketID string) (Folder, error) {
	branch, folderPath, err := f.nameAndPath(ticketID)
	if err != nil {
		return Folder{}, err
	}
	f.gitLock.Lock()
	defer f.gitLock.Unlock()

	folder := Folder{Path: folderPath, RepoPaths: map[string]string{}}
	if err := os.MkdirAll(folder.Path, 0o755); err != nil {
		return Folder{}, err
	}
	for _, repo := range f.repos {
		checkout := filepath.Join(folder.Path, repo)
		if err := f.addWorktree(repo, branch, checkout); err != nil {
			return Folder{}, fmt.Errorf("repo %q: %w", repo, err)
		}
		folder.RepoPaths[repo] = checkout
	}
	return folder, nil
}

func (f *Folders) addWorktree(repo, branch, checkout string) error {
	if isDir(checkout) {
		return nil
	}
	clone := filepath.Join(f.reposDir, repo)
	if !isDir(clone) {
		return fmt.Errorf("no clone at %s", clone)
	}
	if branchExists(clone, branch) {
		return fmt.Errorf("branch %q exists but has no worktree at %s; delete the branch or make the worktree by hand", branch, checkout)
	}
	if _, err := git(clone, "fetch", "--quiet", "origin"); err != nil {
		return err
	}
	if _, err := git(clone, "rev-parse", "--verify", "--quiet", originHead); err != nil {
		return fmt.Errorf("origin/HEAD is not set, so there is no branch to start from; run `git remote set-head origin -a` in %s", clone)
	}
	// --no-track: the new branch must not push to the branch it started from.
	_, err := git(clone, "worktree", "add", "--quiet", "--no-track", "-b", branch, checkout, originHead)
	return err
}

// CleanUp removes the ticket's worktrees, branches and folder. It keeps a worktree with uncommitted
// changes and a branch with commits that are not pushed, and says so in its error. A later call
// finishes the job once they are fixed.
func (f *Folders) CleanUp(ticketID string) error {
	branch, folderPath, err := f.nameAndPath(ticketID)
	if err != nil {
		return err
	}
	// The folder is removed last, so without it there is nothing left to clean up.
	if !isDir(folderPath) {
		return nil
	}
	f.gitLock.Lock()
	defer f.gitLock.Unlock()

	var kept []error
	for _, repo := range f.repos {
		if err := f.removeWorktree(repo, branch, filepath.Join(folderPath, repo)); err != nil {
			kept = append(kept, fmt.Errorf("repo %q: %w", repo, err))
		}
	}
	if len(kept) > 0 {
		return errors.Join(kept...)
	}
	return os.RemoveAll(folderPath)
}

func (f *Folders) removeWorktree(repo, branch, checkout string) error {
	clone := filepath.Join(f.reposDir, repo)
	if isDir(checkout) {
		changes, err := git(checkout, "status", "--porcelain")
		if err != nil {
			return err
		}
		if changes != "" {
			return fmt.Errorf("kept %s, it has uncommitted changes", checkout)
		}
		if _, err := git(clone, "worktree", "remove", checkout); err != nil {
			return err
		}
	}
	if !branchExists(clone, branch) {
		return nil
	}
	unpushed, err := git(clone, "rev-list", branchPrefix+branch, "--not", "--remotes")
	if err != nil {
		return err
	}
	if unpushed != "" {
		return fmt.Errorf("kept branch %q, it has commits that are not pushed", branch)
	}
	_, err = git(clone, "branch", "--quiet", "-D", branch)
	return err
}

func branchExists(clone, branch string) bool {
	_, err := git(clone, "show-ref", "--verify", "--quiet", branchPrefix+branch)
	return err == nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func git(dir string, args ...string) (string, error) {
	command := exec.Command("git", append([]string{"-C", dir}, args...)...)
	// A dispatch runs unattended, so git must fail instead of waiting for a password.
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("git %s failed: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(output)), nil
}
