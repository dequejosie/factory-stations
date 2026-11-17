package config

import "testing"

func TestLoadReturnsStagesInOrder(t *testing.T) {
	stages, err := Load("../../testdata/good.json")
	if err != nil {
		t.Fatalf("failed to load stages: %v", err)
	}

	wantIDs := []string{"draft", "review", "needs-attention", "done"}
	if len(stages) != len(wantIDs) {
		t.Fatalf("got %d stages, want %d", len(stages), len(wantIDs))
	}
	for i, wantID := range wantIDs {
		if stages[i].ID != wantID {
			t.Errorf("stage %d: got id %q, want %q", i+1, stages[i].ID, wantID)
		}
	}
}
