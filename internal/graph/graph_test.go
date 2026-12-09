package graph

import (
	"os"
	"strings"
	"testing"

	"github.com/dequejosie/factory-stations/internal/config"
)

func TestMermaidMatchesGoldenFile(t *testing.T) {
	loaded, err := config.Load("../../testdata/good.json")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../testdata/good.mmd")
	if err != nil {
		t.Fatal(err)
	}

	if got := Mermaid(loaded.Stages); got != string(want) {
		t.Errorf("Mermaid() =\n%s\nwant\n%s", got, want)
	}
}

func TestMermaidDrawsEachKindWithItsOwnShape(t *testing.T) {
	stages := []config.Stage{
		{ID: "a", Name: "A", Kind: config.KindAgent},
		{ID: "s", Name: "S", Kind: config.KindScript},
		{ID: "h", Name: "H", Kind: config.KindHuman},
		{ID: "d", Name: "D", Kind: config.KindDone},
	}

	got := Mermaid(stages)

	for _, wantLine := range []string{`  a["A"]`, `  s["S"]`, `  h(["H"])`, `  d(("D"))`} {
		if !strings.Contains(got, wantLine+"\n") {
			t.Errorf("diagram is missing line %q:\n%s", wantLine, got)
		}
	}
}

func TestMermaidLabelsTimeoutAndEscapesQuotes(t *testing.T) {
	stages := []config.Stage{
		{ID: "a", Name: `Say "hi"`, Kind: config.KindScript, OnTimeout: "b"},
		{ID: "b", Name: "B", Kind: config.KindHuman},
	}

	got := Mermaid(stages)

	for _, want := range []string{`a["Say #quot;hi#quot;"]`, `a -.->|"timeout"| b`} {
		if !strings.Contains(got, want) {
			t.Errorf("diagram is missing %q:\n%s", want, got)
		}
	}
}
