package handoff

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/base"
)

// runAlone turns the mode on and off for this session. The agent runs it, and what
// it prints is how to work until the user is back.
func runAlone(out *bufio.Writer, args []string) error {
	const usage = "usage: relevio-alone.sh on [--for 3h | --until 09:00]|off|status|stop|close|end [--as-is] [session-id]"
	do, asIs, session, given := "status", false, os.Getenv("CLAUDE_CODE_SESSION_ID"), false
	long, until := "", ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			return errHelp
		case i == 0:
			do = a
		case do == "end" && a == "--as-is":
			asIs = true
		case do == "on" && (a == "--for" || a == "--until") && i+1 < len(args) && args[i+1] != "":
			i++
			if a == "--for" {
				long = args[i]
			} else {
				until = args[i]
			}
		case !given && !strings.HasPrefix(a, "-"):
			session, given = a, true
		default:
			return base.Failf("%s", usage)
		}
	}
	switch do {
	case "stop":
		if given {
			return base.Failf("stop is for every session of the project: it takes no session id. For one, run off with its id")
		}
		return stopAll(out)
	case "on", "off", "status", "close", "end":
	default:
		return base.Failf("unknown argument: %s (%s)", base.Printable(do), usage)
	}
	if session == "" && do == "status" {
		return inCharge(out, "")
	}
	if session == "" {
		return base.Failf("this host does not say which session this is: give the id of relevio's \"SESSION ID\" line, as in relevio-alone.sh %s <session-id>", do)
	}
	recorded := isRecorded(session, do == "on" || do == "off")
	by := alone.OpenedBy(session) // before off changes it
	// The user can be back wherever the agent stands.
	if do == "off" && !recorded && (alone.Marked(session) || outsideGit(".")) {
		text := offText(alone.Marked(session))
		if err := alone.Return(session); err != nil {
			return base.Failf("the mode could not be written down: %v", err)
		}
		out.WriteString(text)
		return stillAlone(out, session, by)
	}
	s, err := alone.Of(".", session)
	if err != nil {
		return err
	}
	if (do == "on" || s.Mode == alone.Off) && !recorded {
		here, _ := os.Getwd()
		return base.Failf("relevio has no record of this session in the repository of %s, so the mode would be read and kept where nobody looks. Run it from the folder of this session's project. If this is that folder, the session began before relevio could record it: a new one can work alone.", base.Printable(here))
	}
	switch do {
	case "close":
		if s.Mode == alone.Off || s.Mode == alone.Stopped {
			return base.Failf("this session is not working alone: close it as relevio's handoff command says.")
		}
		out.WriteString(s.Close())
		return nil
	case "on":
		limit, err := alone.ParseLimit(long, until, time.Now())
		if err != nil {
			return err
		}
		if err := s.Begin(".", limit); err != nil {
			return err
		}
	case "off":
		text := offText(s.Left() || alone.Marked(session)) // before it is turned off
		if err := s.TurnOff(); err != nil {
			return base.Failf("the mode could not be written down: %v", err)
		}
		out.WriteString(text)
		return stillAlone(out, session, by)
	case "end":
		if !s.Working() {
			return base.Failf("this session is not working alone, so it has nothing to end here.")
		}
		lost, missing := notPutAway(session, s.Since)
		if lost != "" {
			return base.Failf("this session is not put away yet: %s. Without that nobody would find its work, so this cannot be skipped.", lost)
		}
		if len(missing) > 0 && !asIs {
			return base.Failf("this session is not put away yet:\n  - %s\nFix what is yours and run it again. Leave alone what is of the session that took over, or of anybody else. If all that is left here is right as it is (theirs, no network, a job the user wants running), run: relevio-alone.sh end --as-is", strings.Join(missing, "\n  - "))
		}
		s.Mode, s.Seen = alone.Ended, ""
	}
	if do == "on" || do == "end" {
		if err := s.Save(); err != nil {
			return base.Failf("the mode could not be written down: %v", err)
		}
	}
	switch {
	case s.Mode == alone.On:
		out.WriteString(s.Text("on"))
		if s.From != "" {
			fmt.Fprintf(out, "\nITS LIMIT is the one the user gave to session %s, which you take over from. If instead the user asked you here, in their own words, run off and then on again: that gives a new one.\nYOU DEPEND ON NOBODY: if a session started you, whichever it is, it is closing. Do not report to it nor wait for it, and detach yourself from it now, if the host has a tool for that.\n", s.From)
		}
		return inCharge(out, session)
	case s.Mode == alone.Over, s.Mode == alone.Stopped:
		out.WriteString(s.Text(s.Mode))
	case s.Mode == alone.Ended:
		out.WriteString("relevio-alone: ENDED. This session is no longer in charge. Detach any session that you started and that is still tied to this one, if the host has a tool for that. Then give this one its closing name, if the host lets you, and end your turn, with no clock and nothing running. When the user writes here again, first run relevio-alone.sh off.\n")
	default:
		out.WriteString("relevio-alone: off for this session.\n")
	}
	return nil
}

// notPutAway says what the next session would not find. It looks where the agent
// stands, which is where its work is, and the agent judges what is not its own. What
// is lost has no excuse: with no handoff, there is nothing to find.
func notPutAway(session string, since int64) (lost string, missing []string) {
	add := func(format string, a ...any) { missing = append(missing, fmt.Sprintf(format, a...)) }
	top, err := base.Git(".", "rev-parse", "--show-toplevel")
	if err != nil {
		return "this folder is not inside a git checkout: run it from the one you worked in", nil
	}
	// A question git does not answer is never taken for "nothing is missing".
	unknown := func(what string, err error) { add("git could not say %s: %v", what, err) }
	if files, err := changedIn(top); err != nil {
		unknown("what is not committed", err)
	} else if len(files) > 0 {
		add("%d uncommitted file(s) or new folder(s) in %s: commit yours", len(files), base.Printable(top))
	}
	if lines := runningOf(session); len(lines) > 0 {
		add("still running, with nobody to watch it: stop it, or name it in the handoff (%s)\n  %s", base.HandOver, strings.Join(lines, "\n  "))
	}
	const noHandoff = "no handoff names this session, neither committed on this branch nor private in docs/handoff: write it, or go to the folder where you wrote it"
	// By its Resume line: two branches can hold different handoffs under one name.
	var files []byte
	_, err = base.Git(top, "rev-parse", "-q", "--verify", "HEAD")
	commits := err == nil // or it is a repository with none yet
	if commits {
		files, err = base.GitBytes(top, nil, "grep", "--no-color", "-G", "-l", "-z", "-e", "^Resume:.*"+session, "HEAD", "--", folder+"/")
		if err != nil && base.ExitCode(err) != 1 { // 1 is "no match"
			return fmt.Sprintf("git could not search the handoffs: %v", err), nil
		}
	}
	// upToDate looks at when the handoff was written, and at what came after it. Merges, and
	// what others commit on a shared branch, are not its work.
	upToDate := func(at int64, after ...string) {
		if at < since {
			add("the handoff is from before you began to work alone: bring it up to date")
		}
		if !commits {
			return
		}
		later, err := base.Git(top, append([]string{"log", "--no-merges", "--format=%ce"}, after...)...)
		if err != nil {
			unknown("what was committed after the handoff", err)
		} else if mineAmong(top, later) {
			add("there are commits after the handoff: bring it up to date")
		}
	}
	if len(files) == 0 {
		// A private one is only in this folder: git ignores it, and it is never sent.
		at, name := privateHandoff(top, session)
		if at == 0 {
			return noHandoff, nil
		}
		upToDate(at, fmt.Sprintf("--since=@%d", at+1), "HEAD")
		if main := mainFolder(top); main != "" {
			if _, err := os.Stat(filepath.Join(main, folder, name)); err != nil {
				add("the handoff is private and exists only in this folder, a worktree that can be deleted, so nobody would find it: copy it to %s", base.Printable(filepath.Join(main, folder)))
			}
		}
		return "", append(missing, stateLeft(session)...)
	}
	args := []string{"--literal-pathspecs", "log", "-1", "--format=%H %ct", "HEAD", "--"}
	named := len(args)
	for file := range strings.SplitSeq(string(files), "\x00") {
		if _, path, ok := strings.Cut(file, ":"); ok {
			args = append(args, path)
		}
	}
	if len(args) == named {
		return noHandoff, nil
	}
	last, err := base.Git(top, args...)
	if err != nil || last == "" {
		return fmt.Sprintf("git could not say when the handoff was committed: %v", err), nil
	}
	commit, at, _ := strings.Cut(last, " ")
	when, _ := strconv.ParseInt(at, 10, 64)
	upToDate(when, "HEAD", "^"+commit)
	if remotes, err := base.Git(top, "remote"); err != nil {
		unknown("whether there is a remote", err)
	} else if remotes != "" {
		if sent, err := base.Git(top, "for-each-ref", "--contains", commit, "--format=%(refname)", "refs/remotes"); err != nil {
			unknown("whether the handoff is on the remote", err)
		} else if sent == "" {
			add("the handoff is not on the remote: push it")
		}
	}
	return "", append(missing, stateLeft(session)...)
}

// mineAmong says whether one of these committers, one on each line, is the one of here.
func mineAmong(top, committers string) bool {
	// "Name <email> time zone": what git would sign with, wherever it takes it from.
	// With no identity set it does not answer, and then any commit may be its own.
	ident, _ := base.Git(top, "var", "GIT_COMMITTER_IDENT")
	_, me, _ := strings.Cut(ident, "<")
	me, _, _ = strings.Cut(me, ">")
	return committers != "" && (me == "" || slices.Contains(strings.Split(committers, "\n"), me))
}

// privateHandoff is when the last handoff that names the session and that git ignores was
// written, or 0, and its name.
func privateHandoff(top, session string) (at int64, last string) {
	entries, _ := os.ReadDir(filepath.Join(top, folder))
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || info.Size() > biggest || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		content, _ := os.ReadFile(filepath.Join(top, folder, e.Name()))
		for line := range strings.Lines(string(content)) {
			if strings.HasPrefix(line, "Resume:") && strings.Contains(line, session) {
				if _, err := base.Git(top, "check-ignore", "-q", folder+"/"+e.Name()); err == nil {
					if when := info.ModTime().Unix(); when >= at {
						at, last = when, e.Name()
					}
				}
			}
		}
	}
	return at, last
}

// mainFolder is the first folder of a repository when top is another one of it, or "".
func mainFolder(top string) string {
	list, err := (&repo{top: top}).checkouts()
	if err != nil || len(list) == 0 || list[0].path == top {
		return ""
	}
	if _, err := os.Stat(filepath.Join(list[0].path, ".git")); err != nil {
		return "" // bare: nobody works there
	}
	return list[0].path
}

func stateLeft(session string) []string {
	lines, err := stateMissing(session)
	if err != nil {
		return []string{fmt.Sprintf("git could not say whether the state is up to date: %v", err)}
	}
	return lines
}

// stateMissing is what the session in charge left out of the project's state.
func stateMissing(session string) ([]string, error) {
	r, err := openRepo()
	if err != nil {
		return nil, err
	}
	defer r.close()
	s, err := r.readState()
	if err != nil || s == nil || !s.leads(session) {
		return nil, err
	}
	if err := r.loadRefs(); err != nil {
		return nil, err
	}
	if err := r.resolveMain(""); err != nil {
		return nil, err
	}
	v, err := r.reviewAll(s, session)
	if err != nil {
		return nil, err
	}
	return v.wrong, nil
}

// isRecorded says whether relevio knows when this session of this repository began. learn
// writes it down where that is missing and the transcript knows: the session began before
// the repository did, or so long ago that its record was cleaned up.
func isRecorded(session string, learn bool) bool {
	state, err := base.StateDir(".")
	if err != nil {
		return false
	}
	file := filepath.Join(state, "sessions", session)
	if _, err := os.Lstat(file); err == nil {
		return true
	}
	if !learn || !base.SessionID.MatchString(session) {
		return false
	}
	dir, at := startedIn(session)
	if at == 0 {
		return false
	}
	if its, err := base.StateDir(dir); err != nil || its != state {
		return false
	}
	// As the session start writes it: the time, and the last commit there was then.
	commit, _ := base.Git(".", "rev-list", "--max-count=1", fmt.Sprintf("--min-age=%d", at), "HEAD")
	return base.ReplaceWith(file, 0o666, []byte(strings.TrimRight(fmt.Sprintf("%d %s", at, commit), " ")+"\n")) == nil
}

func offText(wasAlone bool) string {
	if wasAlone {
		return alone.Text("off")
	}
	return "relevio-alone: OFF for this session, which was not working alone. The user is here: go on with what you were doing for them.\n"
}

// stopAll is the way out that needs no agent: the user runs it in a terminal.
func stopAll(out *bufio.Writer) error {
	state, err := base.StateDir(".")
	if err != nil {
		return err
	}
	all := alone.Others(state, "")
	if err := alone.Stop("."); err != nil {
		return base.Failf("the stop could not be written down, so nothing was stopped: %v. Close the windows of the sessions instead.", err)
	}
	n := 0
	for _, s := range all {
		if s.Working() {
			n++
			fmt.Fprintf(out, "  %s\n", s.Session)
		}
	}
	fmt.Fprintf(out, "relevio-alone: STOPPED. Sessions of this project that worked alone: %d.\n", n)
	if len(all) > n {
		out.WriteString("If one was opened to take over and has not begun yet, it cannot begin either.\n")
	}
	if n > 0 {
		out.WriteString("Each one is cut when the command it is running ends. To cut one at this moment, close its window. Nothing it did is undone. To go on with one, write in it.\n")
	}
	open, others := openSessions(base.ConfigDir()), []string{}
	for _, id := range alone.OpenedFrom(state) {
		if open[id] {
			others = append(others, "  "+id)
		}
	}
	if len(others) > 0 {
		fmt.Fprintf(out, "NOT STOPPED, because relevio cannot tell if an agent opened them or you did:\n%s\nEach one is told to put its work away, if it came from a session that you stopped. To stop one now, close its window.\n", strings.Join(others, "\n"))
	}
	if always, _ := base.Git(".", "config", "--type=bool", "--get", alone.Setting); always == "true" {
		out.WriteString("New sessions of this project still start working alone. To change that: git config --unset " + alone.Setting + "\n")
	}
	return nil
}

// inCharge names the other sessions of this project that are open and work alone.
// Whoever hands over looks here to know that the next one has begun, and whoever
// begins, that somebody else was already leading: there must be one, and only one.
// With no session of its own (me is ""), it is the user who asks.
func inCharge(out *bufio.Writer, me string) error {
	state, err := base.StateDir(".")
	if err != nil {
		return err
	}
	lines := leading(state, me)
	switch {
	case me == "" && lines == "":
		out.WriteString("relevio-alone: no open session of this project works alone.\n")
	case me == "":
		fmt.Fprintf(out, "relevio-alone: open sessions of this project that work alone:\n%s\nTo stop them: relevio-alone.sh stop\n", lines)
	case lines == "":
		out.WriteString("\nIN CHARGE\n  nobody else: no other open session of this project works alone.\n")
	default:
		fmt.Fprintf(out, "\nIN CHARGE\n  other open sessions of this project that work alone:\n%s\n  If you are handing over, look for the session you started, opened after this one: when it is here it has begun: stop your clock, detach it from this session if the host has a tool for that, and then end. One opened before is another matter: if it is not the one that handed over to you and is about to end, do not lead both: read its handoff and its branch first.\n", lines)
	}
	return nil
}

// stillAlone is for when the user is back in one session and others go on without them: the
// work of the night may be there, and its questions too.
func stillAlone(out *bufio.Writer, me, by string) error {
	if where := alone.Where(by); by != "" && where != "" {
		here, _ := base.StateDir(".")
		if s, err := alone.At(where, by); err == nil && s.Working() && base.Slash(here) != where && openSessions(base.ConfigDir())[by] {
			fmt.Fprintf(out, "\nSTILL WORKING ALONE, in another project (%s), as if the user were away: session %s, which may have opened this one. Tell the user, and ask if it goes on.\n", base.Printable(where), by)
		}
	}
	state, err := base.StateDir(".")
	if err != nil {
		return nil // no project: there are no others of it
	}
	if lines := leading(state, me); lines != "" {
		fmt.Fprintf(out, "\nSTILL WORKING ALONE, in this project, as if the user were away:\n%s\nTell the user first: what was done after this session, and its questions, are there and in the handoffs (relevio-open.sh names the last ones). Ask if they go on or stop: relevio-alone.sh stop ends them all.\n", lines)
	}
	return nil
}

// leading has a line for each of the other open sessions of a project that work alone.
func leading(state, me string) string {
	all := alone.Others(state, me)
	if len(all) == 0 {
		return ""
	}
	mine := alone.Began(state, me)
	open := openSessions(base.ConfigDir())
	var lines []string
	for _, s := range all {
		start := alone.Began(state, s.Session)
		if !open[s.Session] || start == 0 || !s.Working() {
			continue
		}
		line := fmt.Sprintf("  %s, open for %s", s.Session, age(time.Since(time.Unix(start, 0))))
		switch {
		case me == "":
		case start >= mine:
			line += ", opened after this one"
		default:
			line += ", opened before this one"
		}
		if s.Mode == alone.Over {
			line += ", its time ended on " + s.Limit()
		} else {
			line += ", until " + s.Limit()
		}
		lines = append(lines, line)
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}
