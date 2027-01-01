package handoff

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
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
			return base.Failf("unknown argument: %s (usage: relevio-recap.sh [--since <date>] [--main <ref>] [--offline])", base.Printable(args[0]))
		}
	}
	r, err := openRepo()
	if err != nil {
		return err
	}
	defer r.close()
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
	// Every branch at once: measured in two rounds, git reads main's history twice.
	if err := r.measure(r.branchNames()); err != nil {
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
	if err := o.openLanes(cat, rows, from); err != nil {
		return err
	}
	if err := o.sessions(cat, from); err != nil {
		return err
	}
	if n := len(cat.needsFix); n > 0 {
		o.notice("%d handoff(s) on other developers' branches could not be read, so they are missing here (relevio-index.sh names them)", n)
	}
	o.showNotices()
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
		return base.Failf("git could not read the history of %s: %v", base.Safe(o.main), err)
	}
	if list == "" {
		o.line("\nLANDED on %s\n  nothing in this period", base.Safe(o.mainName))
		return nil
	}
	lines := splitLines(list)
	o.line("\nLANDED on %s, %d commit(s), newest first", base.Safe(o.mainName), len(lines))
	o.quoteFirst(recapLanded, lines)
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
	c.record.copy = c.place
	return o.pendingOf(c.record, o.mainID)
}

// openLanes is each branch with work that is not on main: how much, who, and what
// its last handoff left pending, unless nobody touched it in the period. A branch
// with no handoff is named too: it is the one nobody would mention.
func (o *opening) openLanes(cat *catalog, rows []boardRow, from time.Time) error {
	for _, name := range o.branchNames() {
		if name != o.mainName && o.lanes[name].state == open && !slices.ContainsFunc(rows, func(w boardRow) bool { return w.branch == name }) {
			rows = append(rows, boardRow{branch: name, ahead: len(o.lanes[name].unmerged), note: "no handoff"})
		}
	}
	o.line("\nOPEN WORK, not on the main branch")
	if len(rows) == 0 {
		o.line("  none")
	}
	var quiet []string
	for _, w := range rows {
		id := o.lanes[w.branch].id
		tip, err := o.objects.get(id)
		if err != nil {
			return err
		}
		last, note := tip.signed("committer"), ""
		if w.note != "" {
			note = ", " + w.note
		}
		if last.at < from.Unix() {
			quiet = append(quiet, fmt.Sprintf("%s (last commit %s%s)", base.Safe(w.branch), last.day, note))
			continue
		}
		o.line("  %s, %d commit(s) not on main, last one %s%s", base.Safe(w.branch), w.ahead, last.day, note)
		rec, found := cat.last(w.branch)
		if !found {
			continue
		}
		// The branch's own copy: the catalog may have read an older one elsewhere.
		if blob, err := o.blobAt(id, rec.path); err != nil {
			return err
		} else if blob != "" {
			rec.copy.blob = blob
		}
		// Quoted, like all that others wrote: a Dev field can hold any sentence.
		o.out.WriteString(base.Quoted("by " + w.devs))
		if err := o.pendingOf(rec, id); err != nil {
			return err
		}
	}
	if n := len(quiet); n > 0 {
		o.line("  not touched in this period (%d): %s", n, strings.Join(quiet[:min(recapNamed, n)], ", "))
		if n > recapNamed {
			o.line("  ... and %d more (relevio-index.sh lists them)", n-recapNamed)
		}
	}
	return nil
}

func (o *opening) pendingOf(rec record, commit string) error {
	content, err := o.read(rec.copy)
	if err != nil {
		return err
	}
	o.line("    from %s, written %s:", rec.path, rec.date)
	pending := pendingSection(content)
	if pending == "" {
		o.line("    no pending section in it")
		return nil
	}
	o.quoteFirst(recapPending, splitLines(pending))
	if later := o.committedAfter(rec.copy.path, commit); len(later) > 0 {
		o.line("    committed after it (%d), may have finished some of that:", len(later))
		o.quoteFirst(sinceMax, later)
	}
	return nil
}

// sessions is what the handoffs of the period say was decided and was left
// unchecked: the two things git cannot tell.
func (o *opening) sessions(cat *catalog, from time.Time) error {
	o.line("\nSESSIONS closed in the period, newest first")
	day := from.Format(time.DateOnly)
	told := 0
	var recent []record
	var paths []string
	for _, rec := range cat.records {
		if rec.date >= day {
			recent, paths = append(recent, rec), append(paths, rec.path)
		}
	}
	if len(recent) > 1 {
		at, err := o.written(slices.Compact(paths), slices.Collect(maps.Values(o.ids)))
		if err != nil {
			return err
		}
		slices.SortStableFunc(recent, func(a, b record) int {
			return cmp.Or(strings.Compare(b.date, a.date), cmp.Compare(at[b.path], at[a.path]), strings.Compare(b.path, a.path))
		})
	}
	for _, rec := range recent {
		told++
		if told > recapSessions {
			if told <= recapSessions+recapNamed {
				o.line("  %s, on %s", rec.path, base.Safe(rec.branch))
			}
			continue
		}
		o.line("  %s, on %s", rec.path, base.Safe(rec.branch))
		o.out.WriteString(base.Quoted("by " + rec.dev + ": " + rec.summary))
		content, err := o.read(rec.copy)
		if err != nil {
			return err
		}
		for _, heading := range []string{"Decided by the user", "Not verified"} {
			if lines := sectionNamed(content, heading); len(lines) > 0 {
				o.line("    %s:", heading)
				o.quoteFirst(recapSection, lines)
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
