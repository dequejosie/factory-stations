package config

import (
	"slices"
	"testing"
)

func TestKindInfoDescribesEachKind(t *testing.T) {
	tests := []struct {
		kind Kind
		want KindInfo
	}{
		{KindAgent, KindInfo{Role: RunsByItself, NeedsSkills: true, NeedsAgentCommand: true, NeedsTimeout: true, NeedsCheckBeforeDone: true}},
		{KindScript, KindInfo{Role: RunsByItself, NeedsRun: true}},
		{KindHuman, KindInfo{Role: WaitsForPerson}},
		{KindDone, KindInfo{Role: Finishes}},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			got, known := tt.kind.Info()
			if !known || got != tt.want {
				t.Errorf("Info() = %+v, %v, want %+v, true", got, known, tt.want)
			}
		})
	}
}

func TestKindInfoReportsUnknownKinds(t *testing.T) {
	if _, known := Kind("scirpt").Info(); known {
		t.Error(`Info() reported "scirpt" as known`)
	}
}

func TestKindsListsEveryKnownKindInOrder(t *testing.T) {
	want := []Kind{KindAgent, KindScript, KindHuman, KindDone}

	if got := Kinds(); !slices.Equal(got, want) {
		t.Errorf("Kinds() = %v, want %v", got, want)
	}
}
