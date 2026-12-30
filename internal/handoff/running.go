package handoff

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

const runningMax = 10

// runningLines describes what sessions left running, one line for each that keep
// says yes to.
func runningLines(keep func(base.Launched) bool) []string {
	var lines []string
	more := 0
	for _, p := range base.LaunchedBySessions() {
		switch {
		case !keep(p):
		case len(lines) == runningMax:
			more++
		default:
			lines = append(lines, fmt.Sprintf("  process %d, %s, running for %s, in %s",
				p.PID, base.Safe(strings.Join(p.Names, "/")), age(p.Age), base.Printable(p.Folder)))
		}
	}
	if more > 0 {
		lines = append(lines, fmt.Sprintf("  ... and %d more", more))
	}
	return lines
}

func age(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "less than a minute"
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	case d < 2*day:
		return fmt.Sprintf("%d h", int(d.Hours()))
	}
	return fmt.Sprintf("%d days", int(d/day))
}

// warnRunning tells the session that is closing what it is about to leave behind.
// It does not stop the header: the user may want one of them running.
func warnRunning(id string) {
	lines := runningLines(func(p base.Launched) bool { return p.Session == id })
	if len(lines) > 0 {
		fmt.Fprintf(os.Stderr, "relevio-header: STILL RUNNING, started by this session. Nobody will be watching once it closes. Stop each one now, or, if the user wants it left running, hand it over first under \"Pending\": %s.\n%s\n",
			base.HandOver, strings.Join(lines, "\n"))
	}
}

// leftRunning is what sessions of this repository that are no longer open left
// behind: from here on it is this session's to look after.
func (o *opening) leftRunning() {
	live := openSessions(base.ConfigDir())
	lines := runningLines(func(p base.Launched) bool {
		if live[p.Session] || !sessionID.MatchString(p.Session) {
			return false
		}
		_, err := os.Lstat(filepath.Join(o.state, "sessions", p.Session))
		return err == nil
	})
	if len(lines) > 0 {
		o.line("\nRUNNING\n  started by a session that is closed, with nobody watching:\n%s", strings.Join(lines, "\n"))
	}
}
