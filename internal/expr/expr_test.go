package expr

import (
	"strings"
	"testing"
)

var testSchema = Schema{"outcome": TextType, "attempts": NumberType, "failuresInARow": NumberType}

func testEnv(outcome string, attempts, failuresInARow int) Env {
	return Env{"outcome": Text(outcome), "attempts": Number(attempts), "failuresInARow": Number(failuresInARow)}
}

func TestEval(t *testing.T) {
	tests := []struct {
		name string
		src  string
		env  Env
		want bool
	}{
		{"outcome equals", "outcome == 'succeeded'", testEnv("succeeded", 0, 0), true},
		{"outcome differs", "outcome == 'succeeded'", testEnv("failed", 0, 0), false},
		{"not equal", "outcome != 'failed'", testEnv("approved", 0, 0), true},
		{"number greater or equal", "failuresInARow >= 3", testEnv("", 0, 3), true},
		{"number less than", "attempts < 2", testEnv("", 2, 0), false},
		{"and", "outcome == 'failed' && failuresInARow >= 3", testEnv("failed", 0, 3), true},
		{"and with one false side", "outcome == 'failed' && failuresInARow >= 3", testEnv("failed", 0, 1), false},
		{"or", "outcome == 'approved' || outcome == 'skipped'", testEnv("skipped", 0, 0), true},
		{"and binds tighter than or", "outcome == 'a' || outcome == 'b' && attempts > 5", testEnv("a", 0, 0), true},
		{"parentheses", "(outcome == 'a' || outcome == 'b') && attempts > 5", testEnv("a", 1, 0), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := Parse(tt.src, testSchema)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.src, err)
			}
			if got := parsed.Eval(tt.env); got != tt.want {
				t.Errorf("Eval(%q, %+v) = %v, want %v", tt.src, tt.env, got, tt.want)
			}
		})
	}
}

func TestEvalUsesVariablesTheCallerDefines(t *testing.T) {
	schema := Schema{"priority": NumberType, "team": TextType}
	parsed, err := Parse("priority >= 2 && team == 'blue'", schema)
	if err != nil {
		t.Fatal(err)
	}

	if !parsed.Eval(Env{"priority": Number(3), "team": Text("blue")}) {
		t.Error("condition was false, want true")
	}
	if parsed.Eval(Env{"priority": Number(1), "team": Text("blue")}) {
		t.Error("condition was true, want false")
	}
}

func TestParseRejectsAVariableTheSchemaDoesNotHave(t *testing.T) {
	_, err := Parse("priority >= 2", testSchema)

	if err == nil || !strings.Contains(err.Error(), `unknown name "priority"`) {
		t.Errorf("error = %v, want one naming the unknown variable", err)
	}
}

func TestParseRejectsBadConditions(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		wantErr string
	}{
		{"empty", "", "empty condition"},
		{"unknown name", "outcom == 'x'", `unknown name "outcom"`},
		{"missing right side", "outcome ==", "unexpected end"},
		{"missing operator", "outcome 'x'", `expected a comparison operator`},
		{"unterminated string", "outcome == 'x", "unterminated string"},
		{"text compared with number", "outcome == 3", "cannot compare"},
		{"order on text", "outcome > 'a'", "needs numbers"},
		{"unclosed parenthesis", "(outcome == 'x'", `expected ")"`},
		{"trailing words", "outcome == 'x' extra", `unexpected "extra"`},
		{"bad character", "outcome = 'x'", `unexpected character "="`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.src, testSchema)
			if err == nil {
				t.Fatalf("Parse(%q) succeeded, want error containing %q", tt.src, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Parse(%q) error = %q, want it to contain %q", tt.src, err, tt.wantErr)
			}
		})
	}
}
