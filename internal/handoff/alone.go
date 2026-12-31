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
	do, session := "status", os.Getenv("CLAUDE_CODE_SESSION_ID")
	switch {
	case len(args) > 0 && (args[0] == "-h" || args[0] == "--help"):
		return errHelp
	case len(args) > 2:
		return base.Failf("usage: relevio-alone.sh on|off|status [session-id]")
	case len(args) == 2:
		session = args[1]
	}
	if len(args) > 0 {
		do = args[0]
	}
	if session == "" {
		return base.Failf("this host does not say which session this is: give the id of relevio's \"SESSION ID\" line, as in relevio-alone.sh %s <session-id>", base.Printable(do))
	}
	s, err := alone.Of(".", session)
	if err != nil {
		return err
	}
	switch do {
	case "status":
		if !s.On {
			out.WriteString("relevio-alone: off for this session.\n")
			return nil
		}
		out.WriteString(alone.Text("on"))
		inCharge(out, session)
		return nil
	case "on":
		s.On, s.Seen = true, ""
	case "off":
		s.On, s.Seen = false, ""
	default:
		return base.Failf("unknown argument: %s (usage: relevio-alone.sh on|off|status [session-id])", base.Printable(do))
	}
	if err := s.Save(); err != nil {
		return base.Failf("the mode could not be written down: %v", err)
	}
	out.WriteString(alone.Text(do))
	if s.On {
		inCharge(out, session)
	}
	return nil
}

// inCharge names the other sessions of this project that are open and work alone.
// Whoever hands over looks here to know that the next one has begun, and whoever
// begins, that somebody else was already leading: there must be one, and only one.
func inCharge(out *bufio.Writer, me string) {
	state, err := base.StateDir(".")
	if err != nil {
		return
	}
	var lines []string
	for id := range openSessions(base.ConfigDir()) {
		if id == me {
			continue
		}
		content, err := os.ReadFile(filepath.Join(state, "sessions", id))
		if err != nil {
			continue // of another project
		}
		s, err := alone.Of(".", id)
		start, _, _, ok := startRecord(string(content))
		if err == nil && ok && s.On {
			lines = append(lines, fmt.Sprintf("  %s, open for %s", id, age(time.Since(time.Unix(start, 0)))))
		}
	}
	if len(lines) == 0 {
		out.WriteString("\nIN CHARGE\n  nobody else: no other open session of this project works alone.\n")
		return
	}
	slices.Sort(lines)
	fmt.Fprintf(out, "\nIN CHARGE\n  other open sessions of this project that work alone:\n%s\n  If you are handing over to one of them, it has begun: stop your clocks and end. If you did not expect it, do not lead both: read its handoff and its branch, and ask it.\n", strings.Join(lines, "\n"))
}
