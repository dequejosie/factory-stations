package githubboard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// putFakeGhOnPath installs a gh script that saves its arguments and standard input, then runs the given shell body.
func putFakeGhOnPath(t *testing.T, body string) (argsFile, stdinFile string) {
	t.Helper()
	dir := t.TempDir()
	argsFile, stdinFile = filepath.Join(dir, "args"), filepath.Join(dir, "stdin")
	script := "#!/bin/sh\necho \"$@\" > " + argsFile + "\ncat > " + stdinFile + "\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return argsFile, stdinFile
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestGHRunsGhApiGraphqlWithTheQueryAndReturnsTheData(t *testing.T) {
	argsFile, stdinFile := putFakeGhOnPath(t, `echo '{"data":{"answer":42}}'`)

	data, err := GH{}.Query("query { viewer { login } }", map[string]any{"owner": "acme"})

	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"answer":42}` {
		t.Errorf("data = %s, want the data part of the answer", data)
	}
	if args := strings.TrimSpace(readFile(t, argsFile)); args != "api graphql --input -" {
		t.Errorf("gh was run with %q, want %q", args, "api graphql --input -")
	}
	stdin := readFile(t, stdinFile)
	for _, want := range []string{"query { viewer { login } }", `"owner":"acme"`} {
		if !strings.Contains(stdin, want) {
			t.Errorf("gh stdin %q does not contain %q", stdin, want)
		}
	}
}

func TestGHReturnsGraphQLErrorsFromTheAnswer(t *testing.T) {
	putFakeGhOnPath(t, `echo '{"errors":[{"message":"Could not resolve to a ProjectV2"}]}'; exit 1`)

	_, err := GH{}.Query("query { x }", nil)

	if err == nil || !strings.Contains(err.Error(), "Could not resolve to a ProjectV2") {
		t.Errorf("err = %v, want GitHub's message", err)
	}
}

func TestGHReturnsWhatGhSaidWhenItFails(t *testing.T) {
	putFakeGhOnPath(t, `echo 'gh: not logged in' >&2; exit 4`)

	_, err := GH{}.Query("query { x }", nil)

	if err == nil || !strings.Contains(err.Error(), "not logged in") {
		t.Errorf("err = %v, want gh's own message", err)
	}
}
