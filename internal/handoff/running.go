package handoff

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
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

// runningOf is what one session left running.
func runningOf(id string) []string {
	return runningLines(func(p base.Launched) bool { return p.Session == id })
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
	lines := runningOf(id)
	if len(lines) > 0 {
		fmt.Fprintf(os.Stderr, "relevio-header: STILL RUNNING, started by this session. Nobody will be watching once it closes. Stop each one now, or, if the user wants it left running, hand it over first under \"Pending\": %s.\n%s\n",
			base.HandOver, strings.Join(lines, "\n"))
	}
}

// checkClosed is the last look of a session that closes, after its handoff: what it
// started since the header was made, or its agents did, is seen only now.
func checkClosed(out *bufio.Writer, id string) error {
	const others = "Agents, clocks and background tasks that are not processes are seen only with the host's own tools, and containers and system services (docker ps, systemctl --user) only with theirs: if you started any, look there too."
	me := os.Getenv("CLAUDE_CODE_SESSION_ID")
	if me != "" && me != id {
		return base.Failf("%s is not this session, which is %s: nothing was checked", base.Printable(id), base.Printable(me))
	}
	if me == "" || runtime.GOOS != "linux" { // only Claude Code marks what its commands start
		out.WriteString("relevio-header: NOT CHECKED, here relevio cannot see what a session left running. " + others + "\n")
		return nil
	}
	lines := runningOf(id)
	if len(lines) > 0 {
		return base.Failf("STILL RUNNING, started by this session or its agents:\n%s\nIt is not closed until each one is stopped, or the handoff names it for the next session (%s). %s",
			strings.Join(lines, "\n"), base.HandOver, others)
	}
	out.WriteString("relevio-header: no process of this session is running. " + others + "\n")
	return nil
}

// leftRunning is what sessions of this repository that are closed left behind: from
// here on it is this session's to look after. A window often stays open after the
// close, so one whose handoff is written counts as closed.
func (o *opening) leftRunning() error {
	live := openSessions(base.ConfigDir())
	me := os.Getenv("CLAUDE_CODE_SESSION_ID")
	var failed error
	open := false
	lines := runningLines(func(p base.Launched) bool {
		if p.Session == me || !sessionID.MatchString(p.Session) {
			return false
		}
		if _, err := os.Lstat(filepath.Join(o.state, "sessions", p.Session)); err != nil {
			return false
		}
		if !live[p.Session] {
			return true
		}
		c, err := o.closing(p.Session)
		if err != nil {
			failed = err
		}
		open = open || c.vouched != ""
		return c.vouched != ""
	})
	if len(lines) > 0 {
		o.line("\nRUNNING\n  started by a session that is closed, or that already wrote its handoff, so nobody may be watching:\n%s", strings.Join(lines, "\n"))
		if open {
			o.line("  the window of at least one of those sessions is still open, and the user may have gone on working in it: ask them before you stop anything")
		}
	}
	return failed
}
