package handoff

import (
	"bufio"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

const (
	recapDays = 7
	// A host cuts a long output down to its first lines, and the answer would then
	// be built from those alone. What is left out is always counted.
	recapLanded   = 60 // commits
	recapPending  = 20 // lines of one pending list
	recapSessions = 12 // sessions told in full
	recapSection  = 10 // lines of one section of one handoff
	recapNamed    = 25 // branches or sessions that are only named
)

// runRecap gathers what "how are we doing?" needs: what reached the main branch,
// what each open branch still has to do, and what was decided or left unchecked.
// The agent answers in the chat; this only makes sure it answers from facts.
//
// Handoffs alone are not enough. Measured on a team's month, 40 of 72 merged
// changes were in no handoff, and six "pending" items were long done. So git goes
// first, and each pending list comes with what was committed after it.
func runRecap(out *bufio.Writer, args []string) error {
	mainArg, since, offline := "", "", false
	for ; len(args) > 0; args = args[1:] {
		switch args[0] {
		case "--main", "--since":
			if len(args) < 2 || args[1] == "" {
				return base.Failf("%s needs a value", args[0])
			}
			if args[0] == "--main" {
				mainArg = args[1]
			} else {
				since = args[1]
			}
			args = args[1:]
		case "--offline":
			offline = true
		case "-h", "--help":
			return errHelp
		default:
			return base.Failf("unknown argument: %s (usage: relevio-recap.sh [--since <date>] [--main <ref>] [--offline])", args[0])
		}
	}
	r, err := openRepo()
	if err != nil {
		return err
	}
	from := time.Now().AddDate(0, 0, -recapDays)
	if since != "" {
		if from, err = r.dateOf(since); err != nil {
			return err
		}
	}
	o := &opening{repo: r, out: out}
	if !offline && r.hasRemote() && r.fetch() != nil {
		o.notice("the remote could not be read (no network, or no access), so this is what this machine already knew: teammates may have done more. Say so to the user.")
	}
	if err := r.loadRefs(); err != nil {
		return err
	}
	if err := r.resolveMain(mainArg); err != nil {
		return err
	}
	cat, err := r.loadCatalog()
	if err != nil {
		return err
	}
	rows, err := r.board(cat)
	if err != nil {
		return err
	}
	o.line("PERIOD\n  since %s (another one: --since \"<date>\")", from.Format(time.DateOnly))
	if err := o.landed(from); err != nil {
		return err
	}
	if err := o.lastOnMain(); err != nil {
		return err
	}
	if err := o.openLanes(rows, from); err != nil {
		return err
	}
	if err := o.sessions(cat, from); err != nil {
		return err
	}
	if n := len(cat.needsFix); n > 0 {
		o.notice("%d handoff(s) on other developers' branches could not be read, so they are missing here (relevio-index.sh names them)", n)
	}
	if len(o.notices) > 0 {
		o.line("\nNOTICE")
		for _, n := range o.notices {
			o.line("  - %s", n)
		}
	}
	out.WriteString("\n" + text("recap-answer.md"))
	return nil
}

// landed is what reached the main branch, whether or not a handoff tells it.
func (o *opening) landed(from time.Time) error {
	if o.unborn {
		o.line("\nLANDED\n  nothing: this repository has no commits yet")
		return nil
	}
	// By when it reached the main branch and not by its own date: a branch merged
	// today brings commits from weeks ago.
	before, err := base.Git(o.top, "rev-list", "-1", "--first-parent", "--before="+from.Format(time.RFC3339), o.mainID)
	args := []string{"--no-merges", "--format=%h %cs %an: %s", o.mainID}
	if before != "" {
		args = append(args, "^"+before)
	}
	list := ""
	if err == nil {
		list, err = log(o.top, append(args, "--", ".", ":(exclude)"+folder)...)
	}
	if err != nil {
		return base.Failf("git could not read the history of %s: %v", o.main, err)
	}
	if list == "" {
		o.line("\nLANDED on %s\n  nothing in this period", base.Safe(o.mainName))
		return nil
	}
	lines := splitLines(list)
	o.line("\nLANDED on %s, %d commit(s), newest first", base.Safe(o.mainName), len(lines))
	o.out.WriteString(base.Quoted(strings.Join(lines[:min(recapLanded, len(lines))], "\n")))
	if more := len(lines) - recapLanded; more > 0 {
		o.line("  ... and %d more", more)
	}
	return nil
}

// lastOnMain is what the newest handoff that reached the main branch left pending:
// merging a branch does not finish its list.
func (o *opening) lastOnMain() error {
	if o.mainID == "" {
		return nil
	}
	places, err := o.handoffsNaming("", o.mainID)
	if err != nil {
		return err
	}
	c, err := o.pick("", places)
	if err != nil || !c.found() {
		return err
	}
	o.line("\nPENDING on %s", base.Safe(o.mainName))
	o.pendingOf(c, o.mainID)
	return nil
}

// openLanes is each branch with work that is not on main: who, how much, and what
// its last handoff left pending, unless nobody touched it in the period. A branch with no handoff is named too: it is the
// one nobody would mention.
func (o *opening) openLanes(rows []boardRow, from time.Time) error {
	names := o.branchNames()
	if err := o.measure(names); err != nil {
		return err
	}
	o.line("\nOPEN WORK, not on the main branch")
	any := false
	var quiet []string
	for _, w := range rows {
		any = true
		tip, err := o.objects.get(o.lanes[w.branch].id)
		if err != nil {
			return err
		}
		if last := tip.signed("committer"); last.at < from.Unix() {
			quiet = append(quiet, fmt.Sprintf("%s (%s, last commit %s)", base.Safe(w.branch), w.devs, last.day))
			continue
		}
		note := ""
		if w.note != "" {
			note = ", " + w.note
		}
		o.line("  %s, %s, %d commit(s) not on main%s", base.Safe(w.branch), w.devs, w.ahead, note)
		l := o.lanes[w.branch]
		places, err := o.handoffsNaming(w.branch, l.id, o.ids[localRefs+w.branch])
		if err != nil {
			return err
		}
		c, err := o.pick(w.branch, places)
		if err != nil {
			return err
		}
		if c.found() {
			o.pendingOf(c, l.id)
		}
	}
	for _, name := range names {
		l := o.lanes[name]
		if name == o.mainName || l.state != open || slices.ContainsFunc(rows, func(w boardRow) bool { return w.branch == name }) {
			continue
		}
		any = true
		tip, err := o.objects.get(l.id)
		if err != nil {
			return err
		}
		last := tip.signed("committer")
		if last.at < from.Unix() {
			quiet = append(quiet, fmt.Sprintf("%s (no handoff, last commit %s)", base.Safe(name), last.day))
			continue
		}
		o.line("  %s, %d commit(s) not on main, last one %s, no handoff", base.Safe(name), len(l.unmerged), last.day)
	}
	if n := len(quiet); n > 0 {
		o.line("  not touched in this period (%d): %s", n, strings.Join(quiet[:min(recapNamed, n)], ", "))
		if n > recapNamed {
			o.line("  ... and %d more (relevio-index.sh lists them)", n-recapNamed)
		}
	}
	if !any {
		o.line("  none")
	}
	return nil
}

func (o *opening) pendingOf(c choice, commit string) {
	o.line("    from %s, written %s:", c.record.path, c.date)
	pending := pendingSection(c.content)
	if pending == "" {
		o.line("    no pending section in it")
		return
	}
	o.out.WriteString(base.Quoted(cutAt(recapPending, splitLines(pending), "[cut here: it goes on in the file]")))
	if later := o.committedAfter(c.place.path, commit); len(later) > 0 {
		o.line("    committed after it (%d), may have finished some of that:", len(later))
		o.out.WriteString(base.Quoted(strings.Join(later[:min(sinceMax, len(later))], "\n")))
	}
}

// sessions is what the handoffs of the period say was decided and was left
// unchecked: the two things git cannot tell.
func (o *opening) sessions(cat *catalog, from time.Time) error {
	o.line("\nSESSIONS closed in the period, newest first")
	day := from.Format(time.DateOnly)
	told := 0
	for _, rec := range slices.Backward(cat.records) {
		if rec.date < day {
			continue
		}
		told++
		if told > recapSessions {
			if told <= recapSessions+recapNamed {
				o.line("  %s, %s on %s", rec.path, rec.dev, base.Safe(rec.branch))
			}
			continue
		}
		o.line("  %s, %s on %s", rec.path, rec.dev, base.Safe(rec.branch))
		o.out.WriteString(base.Quoted(rec.summary))
		content, err := o.read(rec.copy)
		if err != nil {
			return err
		}
		for _, heading := range []string{"Decided by the user", "Not verified"} {
			if lines := sectionNamed(content, heading); len(lines) > 0 {
				o.line("    %s:", heading)
				o.out.WriteString(base.Quoted(cutAt(recapSection, lines, "[cut here: it goes on in the file]")))
			}
		}
	}
	switch more := told - recapSessions - recapNamed; {
	case told == 0:
		o.line("  none")
	case more > 0:
		o.line("  ... and %d more", more)
	}
	return nil
}
