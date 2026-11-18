package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func runCommand(args ...string) (exitCode int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	exitCode = run(args, &out, &errOut)
	return exitCode, out.String(), errOut.String()
}

func TestValidatePrintsOkForGoodConfig(t *testing.T) {
	code, stdout, stderr := runCommand("validate", "../../testdata/good.json")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if strings.TrimSpace(stdout) != "ok" {
		t.Errorf("stdout = %q, want %q", stdout, "ok")
	}
}

func TestValidatePrintsEachErrorOnItsOwnLine(t *testing.T) {
	code, _, stderr := runCommand("validate", "../../testdata/invalid/two-mistakes.json")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d error lines, want 2: %q", len(lines), stderr)
	}
}

func TestUnknownCommandExitsWithUsageError(t *testing.T) {
	code, _, stderr := runCommand("fly")

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "usage:") {
		t.Errorf("stderr = %q, want a usage message", stderr)
	}
}

func TestGraphPrintsMermaidText(t *testing.T) {
	code, stdout, stderr := runCommand("graph", "../../testdata/good.json")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if !strings.HasPrefix(stdout, "flowchart TD\n") {
		t.Errorf("stdout = %q, want Mermaid text starting with %q", stdout, "flowchart TD")
	}
}

func TestGraphRefusesAnInvalidConfig(t *testing.T) {
	code, stdout, _ := runCommand("graph", "../../testdata/invalid/unknown-kind.json")

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
}

func TestDispatchDryRunPrintsDecisionsForTheExampleFactory(t *testing.T) {
	code, stdout, stderr := runCommand("dispatch", "--dry-run", "../../examples/three-stage.json", "../../examples/three-stage.board.json")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	for _, want := range []string{
		"post-1 in \"Write\" (stage write, script)\n",
		"  if outcome == 'succeeded' -> move to \"Review\"\n",
		"  on error -> move to \"Needs attention\"\n",
		"post-2 in \"Review\" (stage review, human)\n  waits for a person\n",
		"post-3 in \"Published\" (stage published, done)\n  finished\n",
		"post-5 in \"Review\" (stage review, human)\n  person set outcome \"changes-requested\" -> move to \"Write\"\n",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout is missing %q:\n%s", want, stdout)
		}
	}
}

func TestDispatchDryRunChangesNothing(t *testing.T) {
	const boardFile = "../../examples/three-stage.board.json"
	before, err := os.ReadFile(boardFile)
	if err != nil {
		t.Fatal(err)
	}

	runCommand("dispatch", "--dry-run", "../../examples/three-stage.json", boardFile)

	after, err := os.ReadFile(boardFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("the board file changed during a dry run")
	}
}

func TestDispatchWithoutDryRunIsNotSupportedYet(t *testing.T) {
	code, _, stderr := runCommand("dispatch", "../../examples/three-stage.json", "../../examples/three-stage.board.json")

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "usage:") {
		t.Errorf("stderr = %q, want a usage message", stderr)
	}
}

func TestDispatchDryRunRefusesAnInvalidConfig(t *testing.T) {
	code, _, _ := runCommand("dispatch", "--dry-run", "../../testdata/invalid/unknown-kind.json", "../../examples/three-stage.board.json")

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
}
