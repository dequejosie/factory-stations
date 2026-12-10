package historyfile

import (
	"github.com/dequejosie/factory-stations/internal/engine"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSavedOfAMissingFileIsEmpty(t *testing.T) {
	saved, err := Load(filepath.Join(t.TempDir(), "none.history.json"))

	if err != nil || len(saved.Counts) != 0 || saved.ConfigFingerprint != "" {
		t.Errorf("Load() = %+v, %v, want empty and no error", saved, err)
	}
}

func TestLoadSavedRejectsAFileThatIsNotJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(path); err == nil {
		t.Error("Load() of a broken file returned no error")
	}
}

func TestSavedFingerprintAndCountsCanBeSavedAndLoadedAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.history.json")
	saved := Saved{ConfigFingerprint: "abc", Counts: engine.History{"T-1": {"draft": engine.Counts{Attempts: 2}}}}

	if err := saved.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)

	if err != nil {
		t.Fatal(err)
	}
	if loaded.ConfigFingerprint != "abc" || loaded.Counts["T-1"]["draft"].Attempts != 2 {
		t.Errorf("loaded = %+v", loaded)
	}
}

func TestLoadSavedReadsTheOlderFileThatHeldOnlyCounts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.history.json")
	if err := os.WriteFile(path, []byte(`{"T-1":{"draft":{"attempts":2,"failuresInARow":1}}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)

	if err != nil {
		t.Fatal(err)
	}
	if loaded.ConfigFingerprint != "" || loaded.Counts["T-1"]["draft"].Attempts != 2 {
		t.Errorf("loaded = %+v, want the old counts and no fingerprint", loaded)
	}
}

func TestChangedConfigIsOnlyRefusedWhenSomethingHasRun(t *testing.T) {
	tests := []struct {
		name  string
		saved Saved
		want  bool
	}{
		{"same fingerprint", Saved{ConfigFingerprint: "abc", Counts: engine.History{"T-1": {}}}, false},
		{"different fingerprint", Saved{ConfigFingerprint: "abc", Counts: engine.History{"T-1": {}}}, true},
		{"empty history", Saved{ConfigFingerprint: "abc"}, false},
		{"older file with no fingerprint", Saved{Counts: engine.History{"T-1": {}}}, false},
	}
	current := map[string]string{"same fingerprint": "abc"}
	for _, test := range tests {
		fingerprint := current[test.name]
		if fingerprint == "" {
			fingerprint = "xyz"
		}
		if got := test.saved.ConfigChanged(fingerprint); got != test.want {
			t.Errorf("%s: ConfigChanged = %v, want %v", test.name, got, test.want)
		}
	}
}
