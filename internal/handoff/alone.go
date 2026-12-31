package handoff

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/base"
)

// runAlone turns the mode on and off for this session. The agent runs it, and what
// it prints is how to work until the user is back.
func runAlone(out *bufio.Writer, args []string) error {
	const usage = "usage: relevio-alone.sh on|off|status|close [session-id]"
	do, session := "status", os.Getenv("CLAUDE_CODE_SESSION_ID")
	switch len(args) {
	case 2:
		do, session = args[0], args[1]
	case 1:
		do = args[0]
	case 0:
	default:
		return base.Failf("%s", usage)
	}
	switch do {
	case "-h", "--help":
		return errHelp
	case "close":
		out.WriteString(alone.Text("close"))
		return nil
	case "on", "off", "status":
	default:
		return base.Failf("unknown argument: %s (%s)", base.Printable(do), usage)
	}
	if session == "" {
		return base.Failf("this host does not say which session this is: give the id of relevio's \"SESSION ID\" line, as in relevio-alone.sh %s <session-id>", do)
	}
	s, err := alone.Of(".", session)
	if err != nil {
		return err
	}
	if do == "on" && !isRecorded(session) {
		here, _ := os.Getwd()
		return base.Failf("this session did not start in the repository of %s, so the mode would be kept where nobody looks. Run it from the folder of this session's project.", base.Printable(here))
	}
	if do != "status" {
		s.On, s.Seen = do == "on", ""
		if err := s.Save(); err != nil {
			return base.Failf("the mode could not be written down: %v", err)
		}
	}
	switch {
	case s.On:
		out.WriteString(alone.Text("on"))
		inCharge(out, session)
	case do == "off":
		out.WriteString(alone.Text("off"))
	default:
		out.WriteString("relevio-alone: off for this session.\n")
	}
	return nil
}

// isRecorded says whether relevio saw the session start in this repository.
func isRecorded(session string) bool {
	state, err := base.StateDir(".")
	if err != nil {
		return false
	}
	_, err = os.Lstat(filepath.Join(state, "sessions", session))
	return err == nil
}

// inCharge names the other sessions of this project that are open and work alone.
// Whoever hands over looks here to know that the next one has begun, and whoever
// begins, that somebody else was already leading: there must be one, and only one.
func inCharge(out *bufio.Writer, me string) {
	state, err := base.StateDir(".")
	if err != nil {
		return
	}
	began := func(id string) int64 {
		content, _ := os.ReadFile(filepath.Join(state, "sessions", id))
		start, _, _, _ := startRecord(string(content))
		return start
	}
	mine := began(me)
	var lines []string
	for id := range openSessions(base.ConfigDir()) {
		if id == me {
			continue
		}
		start := began(id)
		if start == 0 {
			continue // of another project
		}
		if s, err := alone.Of(".", id); err == nil && s.On {
			which := "opened before this one"
			if start >= mine {
				which = "opened after this one"
			}
			lines = append(lines, fmt.Sprintf("  %s, open for %s, %s", id, age(time.Since(time.Unix(start, 0))), which))
		}
	}
	if len(lines) == 0 {
		out.WriteString("\nIN CHARGE\n  nobody else: no other open session of this project works alone.\n")
		return
	}
	slices.Sort(lines)
	fmt.Fprintf(out, "\nIN CHARGE\n  other open sessions of this project that work alone:\n%s\n  If you are handing over, look for the session you started, opened after this one: when it is here it has begun, so stop your clock and end. One opened before is another matter: if it is not the one that handed over to you and is about to end, do not lead both: read its handoff and its branch first.\n", strings.Join(lines, "\n"))
}
