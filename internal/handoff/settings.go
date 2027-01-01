package handoff

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/base"
	"github.com/compota334/relevio/internal/settings"
)

// nobodyThere: "claude -p" has nobody to answer, and neither has a session that works alone.
func nobodyThere() bool {
	if os.Getenv("CLAUDE_CODE_ENTRYPOINT") == "sdk-cli" {
		return true
	}
	session := os.Getenv("CLAUDE_CODE_SESSION_ID")
	if session == "" {
		return false
	}
	s, err := alone.Of(".", session)
	// Its time is over, and the user is still not back.
	return err == nil && (s.Mode == alone.On || s.Mode == alone.Over)
}

// runSettings shows, applies and undoes what relevio changes in Claude Code's settings.
func runSettings(out *bufio.Writer, args []string) error {
	const usage = "usage: relevio-settings.sh [yes|no keep-conversations|no-summaries ... [--project] | changed | restore]"
	do, inProject := "", false
	var names []string
	for i, a := range args {
		switch {
		case a == "-h" || a == "--help":
			return errHelp
		case i == 0 && (a == settings.Yes || a == settings.No || a == "changed" || a == "restore"):
			do = a
		case do == settings.No && a == "--project":
			inProject = true
		case (do == settings.Yes || do == settings.No) && slices.ContainsFunc(settings.Choices, func(c *settings.Choice) bool { return c.Name == a }):
			names = append(names, a)
		default:
			return base.Failf("unknown argument: %s (%s)", base.Printable(a), usage)
		}
	}
	asked := do == settings.Yes || do == settings.No
	if asked && len(names) == 0 {
		return base.Failf("say which one (%s)", usage)
	}
	// Settings are the user's, and can be changed from anywhere.
	project, _ := base.Git("", "rev-parse", "--show-toplevel")
	if inProject && project == "" {
		return base.Failf("--project is about the project of the current folder, and this one is not in a git repository.")
	}
	if do != "" && do != "changed" && nobodyThere() {
		return base.Failf("nobody is here to decide it, so nothing was changed: these are the user's settings. Write it down for them, or let them run this in their own terminal.")
	}
	states, err := settings.Look(project)
	if err != nil {
		return err
	}
	for _, s := range states {
		switch {
		case do == "changed":
			for _, line := range s.Set() {
				fmt.Fprintf(out, "%s\n", line)
			}
			if s.InProject() {
				fmt.Fprintf(out, "%s: in %s, set by relevio 0.33 or older\n", s.Name, projectSettings)
			}
		case do == "":
			describe(out, s, project)
		case do == "restore":
			// What relevio never changed stays undecided: nobody said no to it.
			if len(s.Set()) > 0 {
				err = undo(out, s, project, true)
			} else if s.InProject() {
				err = undoInProject(out, s, project)
			}
			if err != nil {
				return err
			}
		case !slices.Contains(names, s.Name):
		case do == settings.Yes:
			if err := s.Apply(); err != nil {
				return fmt.Errorf("%w\nTo do it without relevio, the user writes this in settings.json, in Claude Code's folder: %s", err, s.ByHand())
			}
			fmt.Fprintf(out, "%s: done, for all the user's projects. %s It counts for the sessions that start from now on. To undo it: relevio-settings.sh no %s\n", s.Name, meaning(s.Choice, true, project), s.Name)
		default:
			if err := undo(out, s, project, inProject); err != nil {
				return err
			}
		}
	}
	if do == "" {
		out.WriteString("To change one, once the user said so: relevio-settings.sh yes|no <name>. It counts for all their projects on this computer.\n")
	}
	return nil
}

const projectSettings = ".claude/settings.json"

func undo(out *bufio.Writer, s settings.State, project string, inProject bool) error {
	theirs, unknown, err := s.Undo()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: no, and relevio will not ask again.", s.Name)
	if len(theirs) > 0 {
		fmt.Fprintf(out, " Left as it is, because somebody changed it after relevio: %s.", strings.Join(theirs, ", "))
	}
	if unknown {
		out.WriteString(" The value it had before relevio is not known (0.33 and older did not keep it), so it goes back to Claude Code's own: tell the user, in case they had another.")
	}
	if s.InProject() && inProject {
		out.WriteString("\n")
		if err := undoInProject(out, s, project); err != nil {
			return err
		}
	}
	now, err := settings.Look(project)
	if err != nil {
		return err
	}
	for _, n := range now {
		if n.Choice != s.Choice {
			continue
		}
		fmt.Fprintf(out, " %s", meaning(n.Choice, n.InForce, project))
		if n.InProject() {
			fmt.Fprintf(out, " In this project that comes from its %s, where relevio 0.33 or older wrote it, and the team may share it. To take it out of there: relevio-settings.sh no %s --project", projectSettings, s.Name)
		}
	}
	out.WriteString("\n")
	return nil
}

func undoInProject(out *bufio.Writer, s settings.State, project string) error {
	if err := s.UndoInProject(project); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: taken out of this project's %s. If that file is in git, commit it.\n", s.Name, projectSettings)
	return nil
}

// meaning is what a choice does to the user, as it is or as it would be.
func meaning(c *settings.Choice, inForce bool, project string) string {
	switch {
	case c == settings.Whole && settings.SummariesDisabled():
		return "Claude Code does not summarize a conversation on its own, because a variable of this environment says so (DISABLE_COMPACT or DISABLE_AUTO_COMPACT), whatever the settings say."
	case c == settings.Whole && inForce:
		return "Claude Code does not summarize a conversation on its own: a full one stops, and relevio asks for a handoff before that."
	case c == settings.Whole:
		return "Claude Code replaces a long conversation with a summary, on its own."
	case inForce:
		return "Claude Code does not delete old conversations."
	}
	days := settings.Days(project)
	text := fmt.Sprintf("Claude Code deletes the terminal's conversations that are over %d days old, when it starts.", days)
	if n := settings.Older(days); n > 0 {
		text += fmt.Sprintf(" ⚠️ %d on this computer are older: to save them, copy %s/projects before the next start.", n, base.ConfigDir())
	}
	return text
}

func describe(out *bufio.Writer, s settings.State, project string) {
	said := map[string]string{
		"":             "not decided",
		settings.Yes:   "the user said yes, on " + s.On,
		settings.No:    "the user said no, on " + s.On,
		settings.Found: "set before relevio asked; the user was told on " + s.On,
	}[s.Answer]
	if s.Managed != "" {
		said = "decided by the organization, in " + s.Managed
	} else if s.Edited {
		said += ", and it was changed by hand since: relevio leaves it"
	}
	fmt.Fprintf(out, "%s: %s\n  now: %s\n", s.Name, said, meaning(s.Choice, s.InForce, project))
	for _, line := range s.Set() {
		fmt.Fprintf(out, "  set by relevio: %s\n", line)
	}
	if s.Choice == settings.Keep && s.InForce && len(s.Set()) > 0 {
		days := s.DaysBefore()
		if n := settings.Older(days); n > 0 {
			fmt.Fprintf(out, "  to undo it: ⚠️ %d conversations are over %d days old, and Claude Code would delete them the next time it starts\n", n, days)
		}
	}
	if s.InProject() {
		fmt.Fprintf(out, "  in this project: set in its %s by relevio 0.33 or older. To undo it there: relevio-settings.sh no %s --project\n", projectSettings, s.Name)
	}
}

// decisions is the part of the welcome about Claude Code's settings.
type decisions struct {
	lines []string         // how they stand, for what is already decided
	ask   []settings.State // to be asked
	old   []settings.State // set by an older relevio, to be told once
}

func (r *repo) toDecide() (d decisions, err error) {
	if os.Getenv("CLAUDE_CODE_SESSION_ID") == "" {
		return d, nil // they are Claude Code's
	}
	states, err := settings.Look(r.top)
	if err != nil {
		return d, err
	}
	nobody := nobodyThere()
	for _, s := range states {
		switch {
		case s.Old && !nobody:
			d.old = append(d.old, s)
		case s.Pending && !nobody:
			d.ask = append(d.ask, s)
		default:
			d.lines = append(d.lines, settingLine(s, r.top))
		}
	}
	return d, nil
}

func settingLine(s settings.State, project string) string {
	sign, name, text := "○ ", "Conversations", fmt.Sprintf("Claude Code deletes them after %d days", settings.Days(project))
	undo := "keep my conversations"
	if s.Choice == settings.Whole {
		name, text, undo = "Summaries", "Claude Code summarizes a long conversation on its own", "no automatic summaries"
	}
	if s.InForce {
		sign, text, undo = "✅", "kept: Claude Code does not delete them", "let Claude Code delete old conversations"
		if s.Choice == settings.Whole {
			text, undo = "none on their own: a full conversation stops", "turn automatic summaries back on"
		}
	}
	if s.Managed != "" {
		return fmt.Sprintf("  %s %-16s %s. Your organization decides it", sign, name, text)
	}
	if s.Edited {
		text += ", as you set it by hand"
	}
	return fmt.Sprintf("  %s %-16s %s. To change it say %q", sign, name, text, undo)
}

func (d decisions) write(out *bufio.Writer, project string) {
	if len(d.old) > 0 {
		out.WriteString("\n  ALREADY SET IN CLAUDE CODE. relevio did it before without asking you, unless it was you. It stays if you say nothing\n")
		for _, s := range d.old {
			if s.Choice == settings.Keep {
				out.WriteString("  · Your conversations are kept: Claude Code does not delete them after 30 days.\n    To undo it say \"let Claude Code delete old conversations\"\n")
			} else {
				out.WriteString("  · No automatic summaries: a full conversation stops. To undo it say \"turn automatic summaries back on\"\n")
			}
		}
	}
	if len(d.ask) == 0 {
		return
	}
	title := "ONE QUESTION"
	if len(d.ask) > 1 {
		title = "TWO QUESTIONS, and you can say yes to only one"
	}
	fmt.Fprintf(out, "\n  %s. It is for all your projects, and nothing changes until you answer\n", title)
	for i, s := range d.ask {
		if s.Choice == settings.Keep {
			fmt.Fprintf(out, `  %d. Keep your conversations? Claude Code deletes the terminal's after %d days.
     Yes (advised): you can reopen an old one, and they take up disk.  No: they go on being deleted
`, i+1, settings.Days(project))
		} else {
			fmt.Fprintf(out, `  %d. Turn off automatic summaries? Claude Code replaces a long conversation with a summary.
     Yes (advised): no detail is lost, but a full conversation stops: relevio asks for a handoff before.
     No: it never stops, and it loses detail each time
`, i+1)
		}
	}
	out.WriteString("  You can change your mind at any time: just say so\n")
}
