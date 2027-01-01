package base

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// A lock is a folder with the holder's process number in pid. It is made aside and
// renamed into place, so that it never exists without its number: a rename onto a
// folder that holds something fails on every system.

// TryLock takes a lock, or says that somebody has it. took is the dead process it was
// taken from, 0 when its number could not be read, and -1 when it was free.
func TryLock(dir string) (ok bool, took int, err error) {
	if _, missing := os.Lstat(dir); missing != nil {
		if ok, err := placeLock(dir); ok || err != nil {
			return ok, -1, err
		}
	}
	if Alive(LockHolder(dir)) {
		return false, -1, nil
	}
	// Its process is gone. The folder is renamed before it is deleted: of two runs
	// that saw the same dead holder only one can take it away, and if what it took
	// is the other's new lock, it puts it back.
	stale := lockAside(dir, "stale.")
	_ = os.RemoveAll(stale)
	if os.Rename(dir, stale) != nil {
		return false, -1, nil // somebody else was faster
	}
	holder := LockHolder(stale)
	if Alive(holder) {
		_ = os.Rename(stale, dir)
		return false, -1, nil
	}
	_ = os.RemoveAll(stale)
	ok, err = placeLock(dir)
	return ok, holder, err
}

func lockAside(dir, what string) string {
	return filepath.Join(filepath.Dir(dir), "."+filepath.Base(dir)+"."+what+strconv.Itoa(os.Getpid()))
}

func placeLock(dir string) (bool, error) {
	mine := lockAside(dir, "")
	_ = os.RemoveAll(mine)
	if err := os.Mkdir(mine, 0o700); err != nil {
		return false, Failf("cannot write in %s: %v", Slash(filepath.Dir(dir)), err)
	}
	err := os.WriteFile(filepath.Join(mine, "pid"), []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600)
	if err == nil {
		err = os.Rename(mine, dir)
	}
	if err != nil {
		_ = os.RemoveAll(mine)
		if _, missing := os.Lstat(dir); missing == nil {
			return false, nil
		}
		return false, Failf("cannot take the lock in %s: %v", Slash(filepath.Dir(dir)), err)
	}
	return true, nil
}

// Unlock gives it back. It goes aside first: a lock that is half deleted has no
// number, and would pass for a dead one.
func Unlock(dir string) {
	gone := lockAside(dir, "gone.")
	_ = os.RemoveAll(gone)
	if os.Rename(dir, gone) != nil {
		gone = dir // on Windows somebody may be reading the number
	}
	_ = os.RemoveAll(gone)
}

// LockHolder is the process number written in a lock, 0 when there is none.
func LockHolder(dir string) int {
	content, _ := os.ReadFile(filepath.Join(dir, "pid"))
	pid, _ := strconv.Atoi(strings.TrimSpace(string(content)))
	return pid
}
