package handoff

import (
	"bufio"
	"os"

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
		word := "off"
		if s.On {
			word = "on"
		}
		out.WriteString("relevio-alone: " + word + " for this session.\n")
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
	return nil
}
