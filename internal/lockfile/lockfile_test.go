package lockfile

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

func lockPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "board.lock")
}

func deadProcessID(t *testing.T) int {
	t.Helper()
	command := exec.Command("true")
	if err := command.Run(); err != nil {
		t.Fatal(err)
	}
	return command.Process.Pid
}

func TestAcquireFailsWhileAnotherHolderIsRunningAndNamesIt(t *testing.T) {
	path := lockPath(t)
	first, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Release()

	_, err = Acquire(path)

	var held *HeldError
	if !errors.As(err, &held) || held.PID != os.Getpid() {
		t.Errorf("Acquire() error = %v, want a HeldError for process %d", err, os.Getpid())
	}
}

func TestReleaseLetsTheNextAcquireSucceedAndRemovesTheFile(t *testing.T) {
	path := lockPath(t)
	first, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := first.Release(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("lock file still exists after Release: %v", err)
	}
	second, err := Acquire(path)
	if err != nil {
		t.Fatalf("Acquire() after Release = %v", err)
	}
	second.Release()
}

func TestAcquireTakesOverALockWhoseProcessIsDead(t *testing.T) {
	path := lockPath(t)
	if err := os.WriteFile(path, []byte(strconv.Itoa(deadProcessID(t))), 0o644); err != nil {
		t.Fatal(err)
	}

	lock, err := Acquire(path)

	if err != nil {
		t.Fatalf("Acquire() = %v, want it to take over the dead process's lock", err)
	}
	lock.Release()
}

func TestAcquireTakesOverALockFileThatHoldsNoProcessId(t *testing.T) {
	path := lockPath(t)
	if err := os.WriteFile(path, []byte("garbage"), 0o644); err != nil {
		t.Fatal(err)
	}

	lock, err := Acquire(path)

	if err != nil {
		t.Fatalf("Acquire() = %v, want it to take over the unreadable lock", err)
	}
	lock.Release()
}

func TestAcquireLeavesNoTemporaryFilesBehind(t *testing.T) {
	path := lockPath(t)
	lock, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	lock.Release()

	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 0 {
		t.Errorf("folder holds %d files after Release, want none", len(entries))
	}
}

func TestAcquireFailsWhenTheFolderDoesNotExist(t *testing.T) {
	if _, err := Acquire(filepath.Join(t.TempDir(), "missing", "board.lock")); err == nil {
		t.Error("Acquire() in a missing folder returned no error")
	}
}

func TestReleaseLeavesALockThatAnotherProcessNowHolds(t *testing.T) {
	path := lockPath(t)
	lock, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getppid())), 0o644); err != nil {
		t.Fatal(err)
	}

	lock.Release()

	if _, err := os.Stat(path); err != nil {
		t.Errorf("Release removed a lock owned by another process: %v", err)
	}
}

func TestLiveOwnerNamesTheRunningProcessThatHoldsTheLock(t *testing.T) {
	path := lockPath(t)
	lock, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Release()

	pid, held := LiveOwner(path)

	if !held || pid != os.Getpid() {
		t.Errorf("LiveOwner() = %d, %v, want %d, true", pid, held, os.Getpid())
	}
}

func TestLiveOwnerIsFalseWithNoLockFile(t *testing.T) {
	if _, held := LiveOwner(lockPath(t)); held {
		t.Error("LiveOwner() is true with no lock file")
	}
}

func TestLiveOwnerIsFalseForADeadOwnerAndLeavesTheFile(t *testing.T) {
	path := lockPath(t)
	if err := os.WriteFile(path, []byte(strconv.Itoa(deadProcessID(t))), 0o644); err != nil {
		t.Fatal(err)
	}

	_, held := LiveOwner(path)

	if held {
		t.Error("LiveOwner() is true for a dead owner")
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("LiveOwner removed the lock file: %v", err)
	}
}
