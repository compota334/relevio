package handoff

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/compota334/relevio/internal/base"
	"github.com/compota334/relevio/internal/settings"
)

// runSettings shows, applies and undoes what relevio changes in Claude Code's settings.
func runSettings(out *bufio.Writer, args []string) error {
	const usage = "usage: relevio-settings.sh [yes|no keep-conversations|no-summaries ... [--project] | changed | restore]"
	do, inProject := "", false
	asked := false
	answers := map[string]string{} // by the name of the choice
	for i, a := range args {
		switch {
		case a == "-h" || a == "--help":
			return errHelp
		case (a == settings.Yes || a == settings.No) && (i == 0 || asked):
			do, asked = a, true
		case i == 0 && (a == "changed" || a == "restore"):
			do = a
		case asked && a == "--project":
			inProject = true
		case asked && answers[a] == "" && slices.ContainsFunc(settings.Choices, func(c *settings.Choice) bool { return c.Name == a }):
			answers[a] = do
		default:
			return base.Failf("unknown argument: %s (%s)", base.Printable(a), usage)
		}
	}
	if asked && len(answers) == 0 {
		return base.Failf("say which one (%s)", usage)
	}
	// Settings are the user's, and can be changed from anywhere.
	project, _ := base.Git("", "rev-parse", "--show-toplevel")
	if inProject && project == "" {
		return base.Failf("--project is about the project of the current folder, and this one is not in a git repository.")
	}
	if do == "" || do == "changed" {
		states, err := settings.Look(project)
		if err != nil {
			return err
		}
		for _, s := range states {
			if do == "" {
				describe(out, s, project)
				continue
			}
			for _, line := range s.Set() {
				fmt.Fprintf(out, "%s, for all the user's projects\n", line)
			}
			if s.InProject() {
				fmt.Fprintf(out, "%s: in %s, only for this project, set by relevio 0.33 or older\n", s.Name, projectSettings)
			}
		}
		if do == "" {
			out.WriteString("To change one, once the user said so: relevio-settings.sh yes|no <name>. It counts for all their projects on this computer.\n")
		}
		return nil
	}
	if why, away := nobodyThere(); why != "" {
		then := "Write it down for them, or let them run this in a terminal of their own."
		if away {
			then = ifBack + " If not, write it down for them. They can always run this in a terminal of their own."
		}
		return base.Failf("%s, so nothing was changed: these are the user's settings. %s", why, then)
	}
	return settings.Change(project, func(states []settings.State) error {
		var failed []error // one that cannot be written does not lose the other
		for _, s := range states {
			var err error
			switch {
			case answers[s.Name] == settings.Yes:
				err = apply(out, s, project)
			case answers[s.Name] == settings.No:
				err = undo(out, s, project, inProject)
			case do != "restore": // it was not answered
			// What relevio never changed stays undecided: nobody said no to it.
			case len(s.Set()) > 0:
				err = undo(out, s, project, true)
			case s.InProject():
				err = undoInProject(out, s, project)
			}
			if err != nil {
				failed = append(failed, fmt.Errorf("%s: %w", s.Name, err))
			}
		}
		return errors.Join(failed...)
	})
}

// again is how a choice stands after it was changed.
func again(s settings.State, project string) (settings.State, error) {
	states, err := settings.Look(project)
	for _, n := range states {
		if n.Choice == s.Choice {
			return n, nil
		}
	}
	return s, err
}

func apply(out *bufio.Writer, s settings.State, project string) error {
	if err := s.Apply(); err != nil {
		if s.Managed != "" { // nor would the user's own hand change it
			return fmt.Errorf("%w\nNow: %s Only whoever manages those settings can change it.", err, meaning(s, project))
		}
		return fmt.Errorf("%w\nTo do it without relevio, the user writes this in settings.json, in Claude Code's folder: %s", err, s.ByHand())
	}
	n, err := again(s, project)
	if err != nil {
		return err
	}
	if n.InForce {
		fmt.Fprintf(out, "%s: done, for all the user's projects.", s.Name)
	} else {
		fmt.Fprintf(out, "%s: ⚠️ written in the user's settings, but NOT so here, because another file wins over them (%s). Tell the user. Where no file says otherwise, it is done.", s.Name, n.Against)
	}
	fmt.Fprintf(out, " %s It counts for the sessions that start from now on. To undo it: relevio-settings.sh no %s\n", meaning(n, project), s.Name)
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
	n, err := again(s, project)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, " %s", meaning(n, project))
	if n.InProject() {
		fmt.Fprintf(out, " In this project that comes from its %s, where relevio 0.33 or older wrote it, and the team may share it. To take it out of there: relevio-settings.sh no %s --project", projectSettings, s.Name)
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

// meaning is what the user has, as it is now.
func meaning(s settings.State, project string) string {
	switch {
	case s.Choice == settings.Whole && settings.SummariesDisabled():
		return "Claude Code does not summarize a conversation on its own, because a variable of this environment says so (DISABLE_COMPACT or DISABLE_AUTO_COMPACT), whatever the settings say."
	case s.Choice == settings.Whole && s.InForce:
		return "Claude Code does not summarize a conversation on its own: a full one stops, and relevio asks for a handoff before that."
	case s.Choice == settings.Whole:
		return "Claude Code replaces a long conversation with a summary, on its own."
	case s.InForce:
		return "Claude Code does not delete old conversations."
	}
	days := settings.Days(project)
	text := fmt.Sprintf("When it starts, Claude Code deletes the conversations that are over %d days old.", days)
	if s.Managed == "" { // an organization's number is for those too
		text += " Conversations from the Claude desktop app are not deleted."
	}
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
	} else if saidNo(s) {
		said += ", but it is set here"
	}
	fmt.Fprintf(out, "%s: %s\n  now: %s\n", s.Name, said, meaning(s, project))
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

// saidNo: it is as the user did not want it. A relevio 0.33 may have written it again.
func saidNo(s settings.State) bool {
	return s.Answer == settings.No && s.InForce && s.Managed == "" && !(s.Choice == settings.Whole && settings.SummariesDisabled())
}

// decisions is the part of the welcome about Claude Code's settings.
type decisions struct {
	lines []string         // how they stand, for what is already decided
	ask   []settings.State // to be asked
	old   []settings.State // set by an older relevio, to be told once
	away  string           // the absence because of which nobody can answer, or ""
	held  bool             // there is something to ask or to tell, and it waits
	late  bool             // ... for a reason that is not an absence
}

func (r *repo) toDecide() (d decisions, err error) {
	if os.Getenv("CLAUDE_CODE_SESSION_ID") == "" {
		return d, nil // they are Claude Code's
	}
	states, err := settings.Look(r.top)
	if err != nil {
		return d, err
	}
	why, away := nobodyThere()
	nobody := why != ""
	if away {
		d.away = why
	}
	for _, s := range states {
		d.held = d.held || away && (s.Old || s.Pending)
		d.late = d.late || nobody && !away && (s.Old || s.Pending) && base.PersonAt(os.Getenv("CLAUDE_CODE_ENTRYPOINT"))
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
	if saidNo(s) {
		sign, text = "⚠️", "you said no, but it is set here: "+text
	}
	return fmt.Sprintf("  %s %-16s %s. To change it say %q", sign, name, text, undo)
}

func (d decisions) write(out *bufio.Writer, project string) {
	if len(d.old) > 0 {
		out.WriteString("\n  ALREADY SET IN CLAUDE CODE. relevio did it before without asking you, unless it was you. It stays if you say nothing\n")
		for _, s := range d.old {
			no := ""
			if s.Answer == settings.No {
				no = "⚠️ You said no, but it is set here: an older relevio may have done it again. "
			}
			if s.Choice == settings.Keep {
				fmt.Fprintf(out, "  · %sYour conversations are kept: Claude Code does not delete them by age.\n    To undo it say \"let Claude Code delete old conversations\"\n", no)
			} else {
				fmt.Fprintf(out, "  · %sNo automatic summaries: a full conversation stops. To undo it say \"turn automatic summaries back on\"\n", no)
			}
		}
	}
	if len(d.ask) == 0 {
		return
	}
	title := "ONE QUESTION"
	if len(d.ask) > 1 {
		title = "TWO QUESTIONS, answer each one separately"
	}
	fmt.Fprintf(out, "\n  %s. It counts for all your projects, and nothing changes until you answer\n", title)
	for i, s := range d.ask {
		if s.Choice == settings.Keep {
			fmt.Fprintf(out, `  %d. Keep your conversations with Claude? Claude Code deletes, with no notice, the ones over %d days old.
     Conversations from the Claude desktop app are not deleted.
     Yes (advised): you can open an old one again. They take up disk.  No: they go on being deleted
`, i+1, settings.Days(project))
		} else {
			fmt.Fprintf(out, `  %d. Keep every detail of a long conversation? When one gets too long, Claude Code replaces it with a summary.
     Yes (advised): no more of those summaries. When it is nearly full relevio asks Claude to write down, in a
     file of your project, what was done and what is left. You go on in a new conversation, which reads that file.
     The full one stops there, and you can open it to read it.
     No: the same conversation goes on, and Claude forgets details at each summary
`, i+1)
		}
	}
	out.WriteString("  You can change your mind at any time: just say so\n")
}
