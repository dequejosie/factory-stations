package atomicfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteReplacesTheFileAndLeavesNoTemporaryFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Write(path, []byte("new")); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil || string(got) != "new" {
		t.Errorf("file = %q, %v, want %q", got, err, "new")
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 1 {
		t.Errorf("folder holds %d files, want only the data file", len(entries))
	}
}

func TestWriteCreatesAMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new.json")

	if err := Write(path, []byte("hello")); err != nil {
		t.Fatal(err)
	}

	if got, _ := os.ReadFile(path); string(got) != "hello" {
		t.Errorf("file = %q, want %q", got, "hello")
	}
}

func TestWriteFailsWhenTheFolderDoesNotExist(t *testing.T) {
	if err := Write(filepath.Join(t.TempDir(), "missing", "data.json"), []byte("x")); err == nil {
		t.Error("Write() into a missing folder returned no error")
	}
}
