package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadHistoryOfAMissingFileIsEmpty(t *testing.T) {
	history, err := LoadHistory(filepath.Join(t.TempDir(), "none.history.json"))

	if err != nil || len(history) != 0 {
		t.Errorf("LoadHistory() = %v, %v, want empty and no error", history, err)
	}
}

func TestHistoryCanBeSavedAndLoadedAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.history.json")
	history := History{"T-1": {"draft": Counts{Attempts: 3, FailuresInARow: 2}}}

	if err := history.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadHistory(path)

	if err != nil {
		t.Fatal(err)
	}
	if got := loaded["T-1"]["draft"]; got != (Counts{Attempts: 3, FailuresInARow: 2}) {
		t.Errorf("loaded counts = %+v", got)
	}
}

func TestLoadHistoryRejectsAFileThatIsNotJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadHistory(path); err == nil {
		t.Error("LoadHistory() of a broken file returned no error")
	}
}
