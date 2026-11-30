// Package atomicfile saves a file so that a crash leaves either the old content or the new, never half of it.
package atomicfile

import (
	"os"
	"path/filepath"
)

// Write saves to a temporary file in the same folder and renames it over the target.
// A rename inside one folder is all-or-nothing.
func Write(path string, data []byte) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".atomic-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
