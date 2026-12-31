package handoff

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/archive"
	"github.com/compota334/relevio/internal/base"
	"github.com/compota334/relevio/internal/welcome"
)

// runWelcome prints what the agent shows the person: relevio has no screen of its own,
// and the chat is where they are. What is on is measured here, so that the agent does
// not have to remember it or guess.
func runWelcome(out *bufio.Writer, args []string) error {
	kind, seen, due := welcome.Welcome, "", false
	for _, a := range args {
		switch a {
		case "-h", "--help":
			return errHelp
		case "--due":
			due = true
		default:
			return base.Failf("unknown argument: %s (usage: relevio-welcome.sh [--due])", base.Printable(a))
		}
	}
	r, err := openRepo()
	if err != nil {
		return err // before all: with no repository nothing is due, and nothing was shown
	}
	if due {
		if kind, seen = welcome.Due(r.top); kind == welcome.Nothing {
			out.WriteString("relevio-welcome: the user was already shown this version. Say nothing about it.\n")
			return nil
		}
	}
	facts, err := r.setup()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, `SHOW THE USER what is between the lines, now, as your own message:
- In their language, with the same layout, signs and order, inside a block of code so that it keeps its shape. Translate also what
  they can say, and nothing else changes: do not add, explain or promise.
- Then go on with what they asked, if they asked for something. If they asked about one part, answer that first, from here.
----------------------------------------------------------------------
`)
	switch kind {
	case welcome.Update:
		fmt.Fprintf(out, "  ●━━━▶●   relevio went from %s to %s\n", base.Safe(seen), base.Version)
		changes := welcome.Since(seen)
		for _, group := range []struct {
			title string
			act   bool
			sign  string
		}{{"FOR YOU TO DO", true, "⚠️"}, {"NEW", false, "·"}} {
			var lines []string
			if group.act {
				lines = facts.todo
			}
			for _, c := range changes {
				if c.Act == group.act {
					lines = append(lines, c.Text)
				}
			}
			if len(lines) > 0 {
				fmt.Fprintf(out, "\n  %s\n", group.title)
			}
			for _, line := range lines[:min(len(lines), newsMax)] {
				fmt.Fprintf(out, "  %s %s\n", group.sign, line)
			}
			if more := len(lines) - newsMax; more > 0 {
				fmt.Fprintf(out, "  ... and %d more, of older versions\n", more)
			}
		}
		if len(facts.todo) == 0 {
			out.WriteString("\n  The update asks nothing of you.\n")
		}
		fmt.Fprintf(out, "\n  RIGHT NOW\n%s\n", facts.archive)
	case welcome.Project:
		fmt.Fprintf(out, "  ●━━━▶●   relevio %s, in this project\n\n", base.Version)
		facts.write(out)
	default:
		fmt.Fprintf(out, "  ●━━━▶●   relevio %s\n  Your work goes from one session to the next without getting lost.\n\n  IN THIS PROJECT\n", base.Version)
		facts.write(out)
		out.WriteString("\n  TRY SAYING\n  \"how are we doing?\"  ·  \"find the conversation about ...\"\n")
	}
	out.WriteString("----------------------------------------------------------------------\n")
	out.WriteString(strings.ReplaceAll(text("welcome-routes.txt"), "{scripts}", base.ScriptsDir()))
	if !due {
		return nil // asked for, so what is due still is
	}
	// Only what got out counts as shown.
	if err := out.Flush(); err != nil {
		return err
	}
	if err := welcome.Shown(r.top); err != nil {
		return base.Failf("relevio could not write down that this was shown, so it may come up again: %v", err)
	}
	return nil
}

// newsMax keeps the news of somebody who skipped many versions on one screen.
const newsMax = 6

// setup is what is on in this project, one line each, and what waits for the user.
type setup struct {
	lines, todo []string
	archive     string // the line of the encrypted copy, which is the one people ask about
}

func (s *setup) add(sign, name, text string) {
	s.lines = append(s.lines, fmt.Sprintf("  %s %-16s %s", sign, name, text))
}

func (s *setup) write(out *bufio.Writer) {
	out.WriteString(strings.Join(s.lines, "\n") + "\n")
	for _, line := range s.todo {
		out.WriteString("\n  ⚠️ " + line + "\n")
	}
}

func (r *repo) setup() (*setup, error) {
	const on, off, wrong = "✅", "○ ", "⚠️"
	s := &setup{}
	names, _, err := r.localHandoffs()
	if err != nil {
		return nil, err
	}
	switch n := len(names); n {
	case 0:
		s.add(on, "Handing over", "on. Before you close a session say \"write the handoff\"")
	case 1:
		s.add(on, "Handing over", "on, with 1 session kept")
	default:
		s.add(on, "Handing over", fmt.Sprintf("on, with %d sessions kept", n))
	}
	const name = "Encrypted copy"
	switch a := archive.Know(); {
	case a.Wrong != "":
		s.add(wrong, name, a.Wrong)
		s.todo = append(s.todo, "The encrypted copy of your conversations needs attention. Say \"look at the encrypted copy\"")
	case a.On && a.Away:
		s.add(on, name, fmt.Sprintf("on, %d Claude Code conversations, here and elsewhere. Nothing to do", a.Kept))
	case a.On:
		s.add(on, name, fmt.Sprintf("on, %d Claude Code conversations, only on this computer. Say \"keep a copy elsewhere\"", a.Kept))
	case a.Off:
		s.add(off, name, "turned off. Say \"turn the encrypted copy back on\"")
	default:
		s.add(off, name, "off: nothing is encrypted yet. Say \"set up the encrypted copy\"")
	}
	s.archive = s.lines[len(s.lines)-1]
	if r.isOn(alone.Setting) {
		s.add(on, "Working alone", "on for every session of this project")
	} else if os.Getenv("CLAUDE_CODE_SESSION_ID") != "" { // only Claude Code has the mode
		s.add(off, "Working alone", "when you leave, say \"I'm leaving, go on alone\"")
	}
	if state, err := r.readState(); err != nil {
		s.add(wrong, "Project state", "could not be read")
	} else if state != nil {
		s.add(on, "Project state", "on, in "+stateFile)
	} else {
		s.add(off, "Project state", "for a project with several agents. Say \"turn on the project state\"")
	}
	// Measured, and not told by version: it only matters where it happens.
	if info, err := os.Stat(r.file(publishedIndex)); err == nil && info.Mode().IsRegular() && !r.publishes() {
		if _, err := base.Git(r.top, "ls-files", "--error-unmatch", publishedIndex); err == nil {
			s.todo = append(s.todo, publishedIndex+" is in git and no longer updated. Do you want to go on publishing it, or remove it?")
		}
	}
	return s, nil
}
