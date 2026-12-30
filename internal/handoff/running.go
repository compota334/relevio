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

// runningLines describes what is still running, one line each.
func runningLines(list []base.Launched) []string {
	var lines []string
	for _, p := range list[:min(len(list), runningMax)] {
		lines = append(lines, fmt.Sprintf("  process %d, %s, running for %s, in %s", p.PID, base.Safe(strings.Join(p.Names, "/")), age(p.Age), base.Printable(p.Folder)))
	}
	if more := len(list) - runningMax; more > 0 {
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
	all, _ := base.LaunchedBySessions()
	var mine []base.Launched
	for _, p := range all {
		if p.Session == id {
			mine = append(mine, p)
		}
	}
	if len(mine) == 0 {
		return
	}
	fmt.Fprintln(os.Stderr, "relevio-header: STILL RUNNING, started by this session. Nobody will be watching once it closes. Stop each one now, or, if the user wants it left running, hand it over first under \"Pending\": what it does, its process number, how to check on it, how to stop it and when it is over.")
	for _, line := range runningLines(mine) {
		fmt.Fprintln(os.Stderr, line)
	}
}

// leftRunning is what sessions of this repository that are no longer open left
// behind: from here on it is this session's to look after.
func (o *opening) leftRunning() {
	all, _ := base.LaunchedBySessions()
	if len(all) == 0 {
		return
	}
	live := openSessions(base.ConfigDir())
	var left []base.Launched
	for _, p := range all {
		if live[p.Session] || !sessionID.MatchString(p.Session) {
			continue
		}
		if _, err := os.Lstat(filepath.Join(o.state, "sessions", p.Session)); err == nil {
			left = append(left, p)
		}
	}
	if len(left) == 0 {
		return
	}
	o.line("\nRUNNING")
	o.line("  started by a session that is closed, with nobody watching:")
	for _, line := range runningLines(left) {
		o.line("%s", line)
	}
}
