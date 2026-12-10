// Package gittest makes throwaway git repos for tests, each a clone of its own local origin.
package gittest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const defaultBranch = "main"

// Isolate keeps the machine's git config out of the test, so a test passes on any computer.
func Isolate(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
}

// Clone makes reposDir/name, a clone of a new origin repo with one commit holding README.md.
// It returns the clone's path. Call Isolate first.
func Clone(t *testing.T, reposDir, name string) string {
	t.Helper()
	scratch := t.TempDir()
	seed := filepath.Join(scratch, name+"-seed")
	Run(t, scratch, "init", "--quiet", "-b", defaultBranch, seed)
	if err := os.WriteFile(filepath.Join(seed, "README.md"), []byte("# "+name+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	Run(t, seed, "add", "README.md")
	Run(t, seed, "commit", "--quiet", "-m", "first commit")
	origin := filepath.Join(scratch, name+".git")
	Run(t, scratch, "clone", "--quiet", "--bare", seed, origin)
	clone := filepath.Join(reposDir, name)
	Run(t, scratch, "clone", "--quiet", origin, clone)
	return clone
}

// Run runs git in dir and returns its trimmed output.
func Run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	// An empty dir would make git work on the repo the tests run in.
	if dir == "" {
		t.Fatalf("git %s: no folder given", strings.Join(args, " "))
	}
	args = append([]string{"-C", dir}, args...)
	output, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

func BranchExists(t *testing.T, clone, branch string) bool {
	t.Helper()
	return exec.Command("git", "-C", clone, "show-ref", "--verify", "--quiet", "refs/heads/"+branch).Run() == nil
}
