package expr

import (
	"strings"
	"testing"
)

func TestEval(t *testing.T) {
	tests := []struct {
		name string
		src  string
		env  Env
		want bool
	}{
		{"outcome equals", "outcome == 'succeeded'", Env{Outcome: "succeeded"}, true},
		{"outcome differs", "outcome == 'succeeded'", Env{Outcome: "failed"}, false},
		{"not equal", "outcome != 'failed'", Env{Outcome: "approved"}, true},
		{"number greater or equal", "failuresInARow >= 3", Env{FailuresInARow: 3}, true},
		{"number less than", "attempts < 2", Env{Attempts: 2}, false},
		{"and", "outcome == 'failed' && failuresInARow >= 3", Env{Outcome: "failed", FailuresInARow: 3}, true},
		{"and with one false side", "outcome == 'failed' && failuresInARow >= 3", Env{Outcome: "failed", FailuresInARow: 1}, false},
		{"or", "outcome == 'approved' || outcome == 'skipped'", Env{Outcome: "skipped"}, true},
		{"and binds tighter than or", "outcome == 'a' || outcome == 'b' && attempts > 5", Env{Outcome: "a"}, true},
		{"parentheses", "(outcome == 'a' || outcome == 'b') && attempts > 5", Env{Outcome: "a", Attempts: 1}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := Parse(tt.src)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.src, err)
			}
			if got := parsed.Eval(tt.env); got != tt.want {
				t.Errorf("Eval(%q, %+v) = %v, want %v", tt.src, tt.env, got, tt.want)
			}
		})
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
			_, err := Parse(tt.src)
			if err == nil {
				t.Fatalf("Parse(%q) succeeded, want error containing %q", tt.src, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Parse(%q) error = %q, want it to contain %q", tt.src, err, tt.wantErr)
			}
		})
	}
}
