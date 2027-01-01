package handoff

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

// traceDays: a branch with no handoff that nobody touched for this long is not somebody
// at work. One with a handoff counts at any age.
const traceDays = 90

const traceUsage = "(usage: relevio-trace.sh [--main <ref>] <path> ...)"

func runTrace(out *bufio.Writer, args []string) error {
	mainArg, paths, given := "", []string(nil), false
	for ; len(args) > 0; args = args[1:] {
		switch a := args[0]; {
		case a == "--main":
			if len(args) < 2 {
				return base.Failf("--main needs a ref")
			}
			mainArg, args = args[1], args[1:]
		case a == "-h" || a == "--help":
			return errHelp
		case strings.HasPrefix(a, "-"):
			return base.Failf("unknown argument: %s %s", base.Printable(a), traceUsage)
		default:
			given = true
			if a != "" {
				paths = append(paths, base.Slash(a))
			}
		}
	}
	if !given {
		return base.Failf("no path given %s", traceUsage)
	}
	r, err := openRepo()
	if err != nil {
		return err
	}
	defer r.close()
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
	if n := len(cat.needsFix); n > 0 {
		fmt.Fprintf(os.Stderr, "relevio-trace: %d malformed handoff(s) on other developers' branches are left out of this trace (relevio-index.sh lists them under Needs fixing).\n", n)
	}
	// Agents that work side by side have no handoff yet, and theirs is the work that
	// collides.
	names, err := r.recent(traceDays)
	if err != nil {
		return err
	}
	names = append(names, cat.branches(r.mainName)...)
	slices.Sort(names)
	names = slices.Compact(names)
	if err := r.measure(names); err != nil {
		return err
	}
	visits, past, err := r.replay(cat)
	if err != nil {
		return err
	}

	// Everything the lookup of each path needs: the ends of the sessions, and the
	// commits of the open branches.
	var tips []string
	for _, v := range visits {
		if v.found {
			tips = append(tips, v.to)
		}
	}
	for _, name := range names {
		if l := r.lanes[name]; l.state == open {
			tips = append(tips, l.id)
		}
	}
	touched := make([]map[string]bool, len(paths))
	if err := each(len(paths), func(i int) (err error) {
		touched[i], err = touching(tips, paths[i])
		return err
	}); err != nil {
		return err
	}
	for i, path := range paths {
		rows, err := r.openWork(cat, names, touched[i])
		if err != nil {
			return err
		}
		hits := make([]int, len(visits))
		if err := each(len(visits), func(n int) (err error) {
			if visits[n].found {
				hits[n], err = past.countIn(visits[n].session, touched[i], path)
			}
			return err
		}); err != nil {
			return err
		}
		for n, v := range visits {
			count := fmt.Sprint(hits[n])
			if !v.found {
				count = "?"
			} else if hits[n] == 0 {
				continue
			}
			rows = append(rows, fmt.Sprintf("| handoff | `%s` | %s | %s | %s | %s |", base.Safe(v.branch), strings.TrimPrefix(v.path, folder+"/"), shortName(v.dev), count, v.note))
		}
		fmt.Fprintf(out, "## %s\n\n", path)
		if len(rows) == 0 {
			fmt.Fprintf(out, "_No handoff and no open branch touched `%s`._\n\n", path)
			continue
		}
		out.WriteString("| Kind | Branch | Handoff / tip | Dev | Commits touching | Note |\n")
		out.WriteString("|------|--------|---------------|-----|------------------|------|\n")
		out.WriteString(strings.Join(rows, "\n") + "\n\n")
	}
	return nil
}

// shortName keeps a Dev field to what a name needs. A handoff can hold any sentence there,
// and a row of this table has no mark that says who wrote it.
func shortName(dev string) string {
	const most = 24
	if name := []rune(base.Printable(dev)); len(name) > most {
		return string(name[:most]) + "..."
	}
	return base.Printable(dev)
}

// visit is one handoff's session, ready to be compared with any path.
type visit struct {
	record
	session
	found bool // its commits are still in this repository
	note  string
}

// replay finds the commits of every handoff that names some.
func (r *repo) replay(cat *catalog) ([]visit, *history, error) {
	var visits []visit
	var ends []string
	for _, rec := range cat.records {
		if rec.commits == "none" {
			continue
		}
		note := "merged" // the integration branch itself is never measured
		if l, is := r.lanes[rec.branch]; is {
			note = l.state
		}
		if note == gone {
			note = "branch gone"
		}
		visits = append(visits, visit{record: rec, note: note})
		first, last, _ := strings.Cut(rec.commits, "..")
		ends = append(ends, first+"^{commit}", last+"^{commit}")
	}
	if err := r.objects.load(ends); err != nil {
		return nil, nil, err
	}
	var tips []string
	for _, name := range ends {
		got, _ := r.objects.get(name)
		tips = append(tips, got.id)
	}
	var known []string
	for i := range visits {
		first, last := tips[2*i], tips[2*i+1]
		visits[i].found = first != "" && last != ""
		if visits[i].found {
			known = append(known, first, last)
		} else {
			// Said, not skipped: that session may well have touched the path.
			visits[i].note = "range unresolvable (rebased or squashed?)"
		}
	}
	past, err := loadHistory(r.top, known)
	if err != nil {
		return nil, nil, err
	}
	for i := range visits {
		if visits[i].found {
			visits[i].session = past.session(tips[2*i], tips[2*i+1])
		}
	}
	return visits, past, nil
}

// openWork are the rows of the branches with work on the path that is not on the
// integration branch: what a log of your own branch can never show. Counted as
// the board counts, so a change already merged by rebase is no collision risk.
func (r *repo) openWork(cat *catalog, names []string, touched map[string]bool) ([]string, error) {
	me := r.config["user.email"]
	var rows []string
	for _, name := range names {
		l := r.lanes[name]
		hits := 0
		for _, id := range l.unmerged {
			if touched[id] {
				hits++
			}
		}
		if hits == 0 {
			continue
		}
		commit, err := r.objects.get(l.id)
		if err != nil {
			return nil, err
		}
		// Your own branch is no collision: it gets another kind, so that OPEN WORK
		// always means somebody to talk to.
		kind, note := "OPEN WORK", "collision risk"
		if me != "" && commit.signed("author").email == me {
			note = "your own open branch"
		}
		if name == r.here {
			kind, note = "THIS BRANCH", "your own work"
		}
		devs := cat.devs(name)
		if devs == "" {
			if on, err := r.addsNothing(l); err != nil {
				return nil, err
			} else if on {
				continue
			}
			devs, note = base.None, note+", no handoff yet"
		}
		rows = append(rows, fmt.Sprintf("| %s | `%s` | %s | %s | %d | %s |", kind, base.Safe(name), base.Safe(l.name), devs, hits, note))
	}
	return rows, nil
}
