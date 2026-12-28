package archive

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// The lock is a folder, lock/, with the holder's process number in lock/pid. It
// is made aside and renamed into place, so that it never exists without its
// number: a rename onto a folder that holds something fails on every system.

func (a *archive) lockDir() string { return a.home + "/lock" }

func (a *archive) tryLock() (bool, error) {
	if !exists(a.lockDir()) {
		if ok, err := a.placeLock(); ok || err != nil {
			return ok, err
		}
	}
	if base.Alive(a.lockHolder(a.lockDir())) {
		return false, nil
	}
	// Its process is gone. The folder is renamed before it is deleted: of two runs
	// that saw the same dead holder only one can take it away, and if what it took
	// is the other's new lock, it puts it back.
	stale := fmt.Sprintf("%s/.lock.stale.%d", a.home, os.Getpid())
	_ = os.RemoveAll(stale)
	if err := os.Rename(a.lockDir(), stale); err != nil {
		return false, nil // somebody else was faster
	}
	holder := a.lockHolder(stale)
	if base.Alive(holder) {
		_ = os.Rename(stale, a.lockDir())
		return false, nil
	}
	a.log("took over a stale lock (pid %s)", orDash(holder))
	_ = os.RemoveAll(stale)
	return a.placeLock()
}

func orDash(pid int) string {
	if pid <= 0 {
		return "none"
	}
	return strconv.Itoa(pid)
}

func (a *archive) placeLock() (bool, error) {
	mine := fmt.Sprintf("%s/.lock.%d", a.home, os.Getpid())
	_ = os.RemoveAll(mine)
	if err := os.Mkdir(mine, 0o700); err != nil {
		return false, base.Failf("cannot write in %s: %v", a.home, err)
	}
	err := os.WriteFile(mine+"/pid", []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600)
	if err == nil {
		err = os.Rename(mine, a.lockDir())
	}
	if err != nil {
		_ = os.RemoveAll(mine)
		if exists(a.lockDir()) {
			return false, nil
		}
		return false, base.Failf("cannot take the lock in %s: %v", a.home, err)
	}
	a.locked = true
	a.onExit(a.releaseLock)
	return true, nil
}

// lockHolder is the process number written in a lock, 0 when there is none.
func (a *archive) lockHolder(dir string) int {
	content, _ := os.ReadFile(dir + "/pid")
	pid, _ := strconv.Atoi(strings.TrimSpace(string(content)))
	return pid
}

func (a *archive) releaseLock() {
	if a.locked {
		_ = os.RemoveAll(a.lockDir())
		a.locked = false
	}
}

var errBusy = errors.New("the lock is taken")

// takeLock waits for the lock, or gives up at once. errBusy says that another run
// has it.
func (a *archive) takeLock(wait bool) error {
	for end := time.Now().Add(a.knobs.lockWait); ; time.Sleep(500 * time.Millisecond) {
		ok, err := a.tryLock()
		switch {
		case ok, err != nil:
			return err
		case !wait || time.Now().After(end):
			return errBusy
		}
	}
}

// lockOr takes the lock for a command the user runs.
func (a *archive) lockOr(message string) error {
	err := a.takeLock(true)
	if errors.Is(err, errBusy) {
		return base.Failf("%s", message)
	}
	return err
}

const busy = "an archiving run holds the lock; try again in a minute."
