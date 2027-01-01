package archive

import (
	"errors"
	"strconv"
	"time"

	"github.com/compota334/relevio/internal/base"
)

func (a *archive) lockDir() string { return a.home + "/lock" }

func (a *archive) tryLock() (bool, error) {
	ok, took, err := base.TryLock(a.lockDir())
	if took >= 0 {
		a.log("took over a stale lock (pid %s)", orDash(took))
	}
	if ok {
		a.onExit(func() { base.Unlock(a.lockDir()) })
	}
	return ok, err
}

func orDash(pid int) string {
	if pid <= 0 {
		return "none"
	}
	return strconv.Itoa(pid)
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

const (
	busy      = "an archiving run holds the lock; try again in a minute."
	busyOther = "another archiving run holds the lock; try again in a minute."
)
