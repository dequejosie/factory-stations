// Package lockfile lets one process at a time hold a named lock on this computer.
// It uses a unix call to tell whether the holder is still running, so it works on macOS and Linux only.
package lockfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

type HeldError struct{ PID int }

func (e *HeldError) Error() string {
	return fmt.Sprintf("locked by process %d", e.PID)
}

type Lock struct {
	path string
}

// A lock left by a process that has died is taken over, so a crash never blocks later runs.
func Acquire(path string) (*Lock, error) {
	for {
		err := createWithOwner(path, os.Getpid())
		if err == nil {
			return &Lock{path: path}, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if owner, held := LiveOwner(path); held {
			return nil, &HeldError{PID: owner}
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
}

// LiveOwner only reads, so a caller that takes no lock can still tell whether another process holds it.
func LiveOwner(path string) (pid int, held bool) {
	owner, readable := readOwner(path)
	if !readable || !isRunning(owner) {
		return 0, false
	}
	return owner, true
}

// Release leaves the file alone when another process has taken the lock over.
func (l *Lock) Release() error {
	if owner, readable := readOwner(l.path); !readable || owner != os.Getpid() {
		return nil
	}
	return os.Remove(l.path)
}

// createWithOwner links a finished file into place, so the lock file never exists without its owner's id.
// Linking fails if the path already exists, which makes the creation all-or-nothing.
func createWithOwner(path string, pid int) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".lock-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err := temp.WriteString(strconv.Itoa(pid)); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Link(temp.Name(), path)
}

func readOwner(path string) (pid int, readable bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	pid, err = strconv.Atoi(strings.TrimSpace(string(data)))
	return pid, err == nil
}

// Signal 0 sends nothing and only checks that the process exists. EPERM means it exists but belongs to another user.
func isRunning(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
