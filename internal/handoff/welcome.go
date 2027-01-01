package handoff

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/archive"
	"github.com/compota334/relevio/internal/base"
	"github.com/compota334/relevio/internal/settings"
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
	defer r.close()
	decide, wrong := r.toDecide()
	if due {
		kind, seen = welcome.Due(r.top)
		if kind == welcome.Nothing && wrong != nil {
			return wrong
		}
		// Shown now, it would count as seen, and the questions would never come up.
		if decide.away != "" && (kind != welcome.Nothing || decide.held) {
			fmt.Fprintf(out, "relevio-welcome: it waits for the user: %s. %s If not, say nothing about it and go on.\n", decide.away, ifBack)
			return nil
		}
		if kind == welcome.Nothing && len(decide.old) == 0 {
			out.WriteString("relevio-welcome: the user was already shown this version. Say nothing about it.\n")
			return nil
		}
	}
	facts, err := r.setup(english, kind != welcome.Update)
	if err != nil {
		return err
	}
	if wrong != nil {
		facts.todo = append(facts.todo, wrong.Error())
	}
	facts.lines = append(facts.lines, decide.lines...)
	fmt.Fprintf(out, `SHOW THE USER what is between the lines, now, as your own message:
- In their language, with the same layout, signs and order, inside a block of code so that it keeps its shape. Translate also what
  they can say, and nothing else changes: do not add, explain or promise.
- Then go on with what they asked, if they asked for something. If they asked about one part, answer that first, from here.
----------------------------------------------------------------------
`)
	switch kind {
	case welcome.Nothing: // only what an older relevio did with the settings
		decide.ask = nil
		fmt.Fprintf(out, "  ●━━━▶●   relevio %s\n", base.Version)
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
		if len(facts.todo)+len(decide.ask) == 0 {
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
	decide.write(out, r.top)
	out.WriteString("----------------------------------------------------------------------\n")
	if len(decide.ask) > 0 {
		out.WriteString(strings.ReplaceAll(text("welcome-ask.txt"), "{scripts}", base.ScriptsDir()))
	}
	if decide.held {
		fmt.Fprintf(out, "NOT ASKED HERE, what relevio has to ask about Claude Code's settings: %s. %s\n", decide.away, ifBack)
	}
	out.WriteString(strings.ReplaceAll(withNumbers(text("welcome-routes.txt")), "{scripts}", base.ScriptsDir()))
	// Only what got out counts as shown.
	if err := out.Flush(); err != nil {
		return err
	}
	if len(decide.old) > 0 {
		err := settings.Change(r.top, func(states []settings.State) error {
			for _, s := range states {
				if s.Old {
					if err := s.Told(); err != nil {
						return err
					}
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	if !due || wrong != nil || decide.late {
		return nil // it was asked for, or the questions could not be: what is due still is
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
	in          language
	lines, todo []string
	parts       []setupPart
	archive     string // the line of the encrypted copy, which is the one people ask about
}

// setupPart is one of those lines in pieces, for the panel.
type setupPart struct{ sign, name, text string }

func (s *setup) add(sign, name, text string) {
	name = s.in.say(name)
	s.parts = append(s.parts, setupPart{sign, name, text})
	s.lines = append(s.lines, fmt.Sprintf("  %s %-16s %s", sign, name, text))
}

func (s *setup) write(out *bufio.Writer) {
	out.WriteString(strings.Join(s.lines, "\n") + "\n")
	for _, line := range s.todo {
		out.WriteString("\n  ⚠️ " + line + "\n")
	}
}

const on, off, wrong, advised = "✅", "○ ", "⚠️", "👉"

// setup measures it. all is false for the news, which do not show whether several work here.
func (r *repo) setup(in language, all bool) (*setup, error) {
	s := &setup{in: in}
	say := in.say
	names, _, err := r.localHandoffs()
	if err != nil {
		return nil, err
	}
	switch n := len(names); n {
	case 0:
		s.add(on, "Handing over", say("on. Before you close a session say \"write the handoff\""))
	case 1:
		s.add(on, "Handing over", say("on, with 1 session kept"))
	default:
		s.add(on, "Handing over", say("on, with %d sessions kept", n))
	}
	const name = "Encrypted copy"
	switch a := archive.Know(); {
	case a.Wrong != "":
		s.add(wrong, name, a.Wrong)
		s.todo = append(s.todo, say("The encrypted copy of your conversations needs attention. Say \"look at the encrypted copy\""))
	case a.On && a.Away:
		s.add(on, name, say("on, %d Claude Code conversations, here and elsewhere. Nothing to do", a.Kept))
	case a.On:
		s.add(on, name, say("on, %d Claude Code conversations, only on this computer. Say \"keep a copy elsewhere\"", a.Kept))
	case a.Off:
		s.add(off, name, say("turned off. Say \"turn the encrypted copy back on\""))
	default:
		s.add(off, name, say("off: nothing is encrypted yet. Say \"set up the encrypted copy\""))
	}
	s.archive = s.lines[len(s.lines)-1]
	if r.isOn(alone.Setting) {
		s.add(on, "Working alone", say("on for every session of this project, 12 hours each time"))
	} else if os.Getenv("CLAUDE_CODE_SESSION_ID") != "" { // only Claude Code has the mode
		s.add(off, "Working alone", say("when you leave, say \"I'm leaving, go on alone\""))
	}
	const team = "Team mode"
	if state, err := r.readState(); err != nil {
		s.add(wrong, team, say("%s could not be read", stateFile))
	} else if state != nil && len(state.wrong) > 0 {
		s.add(wrong, team, say("%s has something to correct. Say \"look at the team mode\"", stateFile))
	} else if state != nil {
		s.add(on, team, say("on, in %s", stateFile))
	} else if why := r.manyAtWork(in, all); why != "" {
		s.add(advised, team, say("RECOMMENDED here: %s. Say \"turn on team mode\"", why))
	} else {
		s.add(off, team, say("for several agents in one project. Say \"turn on team mode\""))
	}
	// Measured, and not told by version: it only matters where it happens.
	if _, inGit := r.oldIndex(); inGit {
		s.todo = append(s.todo, say("%s is in git and no longer updated. Do you want to go on publishing it, or remove it?", publishedIndex))
	}
	return s, nil
}

// byBot are the branches of the services that update dependencies: nobody works on them.
var byBot = regexp.MustCompile(`^(dependabot|renovate|snyk-)`)

// manyAtWork says why a project would gain from team mode, or "" when one session at a
// time works on it: there the last handoff is enough, and a file more is only work.
func (r *repo) manyAtWork(in language, look bool) string {
	if !look {
		return ""
	}
	sessions := 0
	for id := range openSessions(base.ConfigDir()) {
		if !base.SessionID.MatchString(id) {
			continue
		}
		if _, err := os.Lstat(filepath.Join(r.state, "sessions", id)); err == nil {
			sessions++
		}
	}
	if sessions > 1 {
		return in.say("%d sessions are open", sessions)
	}
	// Without a main branch nothing says which work is still open.
	if r.known() != nil || r.mainID == "" {
		return ""
	}
	names, err := r.recent(recapDays)
	names = slices.DeleteFunc(names, func(name string) bool { return byBot.MatchString(name) })
	if err != nil || len(names) < 2 || r.measure(names) != nil {
		return ""
	}
	branches := 0
	for _, name := range names {
		if l := r.lanes[name]; l.state == open {
			if on, err := r.addsNothing(l); err == nil && !on {
				branches++
			}
		}
	}
	if branches > 1 {
		return in.say("%d branches have open work from this week", branches)
	}
	return ""
}
