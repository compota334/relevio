package handoff

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// The index reads every handoff on every branch. An opening needs one, so it
// looks only where that one can be, newest first, and stops at it.

// localHandoffs are the handoffs in this folder whose name is safe to put in a
// line an agent will run. The others, and what is not a file, are counted, to be refused
// out loud.
func (r *repo) localHandoffs() (names []string, no notRead, err error) {
	all, links, err := r.worktreeFiles(func(name string) bool {
		return name[0] >= '0' && name[0] <= '9' && strings.Contains(name, "_") && strings.HasSuffix(name, ".md")
	})
	for _, name := range all {
		if safeName.MatchString(name) {
			names = append(names, name)
		} else {
			no.names++
		}
	}
	no.links = len(links)
	return names, no, err
}

// notRead is how many files were left out, and why.
type notRead struct{ names, links int }

// handoffsNaming is every place a handoff of a branch can be, newest filename
// first and the working tree first within a filename. With no branch, every
// handoff there is. commits is where to look besides the folder.
func (o *opening) handoffsNaming(branch string, commits ...string) ([]place, error) {
	var found []place
	for _, name := range o.local {
		if handoffName.MatchString(name) {
			found = append(found, place{path: folder + "/" + name})
		}
	}
	for _, commit := range commits {
		if commit == "" {
			continue
		}
		list, err := o.handoffsAt(commit)
		if err != nil {
			return nil, err
		}
		found = append(found, list...)
	}
	if branch != "" {
		var blobs []string
		for _, p := range found {
			if p.blob != "" {
				blobs = append(blobs, p.blob)
			}
		}
		if err := o.objects.load(blobs); err != nil {
			return nil, err
		}
		named := found[:0]
		for _, p := range found {
			content, err := o.read(p)
			if err != nil {
				return nil, err
			}
			if namesBranch(content, branch) || o.unreadable(p) { // nobody knows whose that is: pick says so
				named = append(named, p)
			}
		}
		found = named
	}
	slices.SortStableFunc(found, func(a, b place) int { return strings.Compare(b.path, a.path) })
	return o.byHour(found, commits)
}

// byHour puts the last one first among those of one day, where the name says nothing: a
// night of several sessions leaves many. Only for the newest days, which are the ones that
// pick looks at.
func (o *opening) byHour(places []place, commits []string) ([]place, error) {
	const days = 3
	var paths []string
	seen, until, shared := 0, 0, false
	for i, p := range places {
		if i == 0 || dayOf(p.path) != dayOf(places[i-1].path) {
			if seen++; seen > days {
				break
			}
		} else if p.path != places[i-1].path {
			shared = true
		}
		until = i + 1
		if !slices.Contains(paths, p.path) {
			paths = append(paths, p.path)
		}
	}
	if !shared {
		return places, nil
	}
	at, err := o.written(paths, commits)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(places[:until], func(a, b place) int { // within one time, by name, as they come
		return cmp.Or(strings.Compare(dayOf(b.path), dayOf(a.path)), cmp.Compare(at[b.path], at[a.path]))
	})
	return places, nil
}

// dayOf is the day in the name of a handoff.
func dayOf(path string) string {
	name := strings.TrimPrefix(path, folder+"/")
	return name[:min(len(name), len(time.DateOnly))]
}

// written is when each of some handoffs was last written, as a number that grows: the one
// order there is for those of one day. It is the time in seconds and, for commits of one
// second, their place in the history. By the commits that changed it, not by the merges that brought
// it, which bring many at once; and by the file, where git does not have it.
func (r *repo) written(paths, commits []string) (map[string]int64, error) {
	at := map[string]int64{}
	if commits = slices.DeleteFunc(slices.Clone(commits), func(c string) bool { return c == "" }); len(commits) > 0 {
		// Nobody commits one long before its day: a long history is not read whole.
		since := ""
		if day, err := time.Parse(time.DateOnly, dayOf(slices.MinFunc(paths, func(a, b string) int { return strings.Compare(dayOf(a), dayOf(b)) }))); err == nil {
			since = fmt.Sprintf("--since=@%d", max(0, day.AddDate(0, 0, -2).Unix()))
		}
		for _, bound := range []string{since, ""} {
			args := []string{"--no-merges", "--format=@%ct", "--name-only"}
			if bound != "" {
				args = append(args, bound)
			}
			args = append(args, "--")
			for _, p := range paths {
				args = append(args, ":(top,literal)"+p)
			}
			out, err := logOf(r.top, commits, args...)
			if err != nil {
				return nil, base.Failf("git could not say when the last handoffs were written: %v", err)
			}
			const places = 1 << 20
			var when int64
			commit := 0
			for line := range strings.SplitSeq(string(out), "\n") {
				line = strings.TrimSuffix(line, "\r")
				if text, is := strings.CutPrefix(line, "@"); is {
					when, _ = strconv.ParseInt(text, 10, 64)
					commit++
					when = when*places + places - int64(min(commit, places)) // the newest comes first
				} else if line != "" {
					at[line] = max(at[line], when)
				}
			}
			// git stops at the first commit that is too old, and one with a wrong clock can be
			// the newest; or a name has a day later than its commit. Then all of it, once.
			if bound == "" || !r.inGit(slices.DeleteFunc(slices.Clone(paths), func(p string) bool { return at[p] != 0 })) {
				break
			}
		}
	}
	for _, p := range paths {
		if at[p] == 0 {
			if info, err := os.Lstat(r.file(p)); err == nil {
				at[p] = info.ModTime().Unix() << 20
			}
		}
	}
	return at, nil
}

// inGit says whether git has any of some files: it tracks it here, or it is not on disk, so
// it came from a commit.
func (r *repo) inGit(paths []string) bool {
	args := []string{"--literal-pathspecs", "ls-files", "--"}
	for _, p := range paths {
		if info, err := os.Lstat(r.file(p)); err != nil || !info.Mode().IsRegular() {
			return true
		}
		args = append(args, p)
	}
	if len(paths) == 0 {
		return false
	}
	tracked, err := base.Git(r.top, args...)
	return err != nil || tracked != ""
}

// namesBranch looks for the whole line: "login" must not bring in "login-2".
func namesBranch(content, branch string) bool {
	want := "Branch: " + branch
	if !strings.Contains(content, want) {
		return false
	}
	for line := range strings.SplitSeq(content, "\n") {
		if strings.TrimRight(line, " \t\r\v\f") == want {
			return true
		}
	}
	return false
}

// choice is the handoff a session continues.
type choice struct {
	record
	place
	content string
	// also are the other handoffs the same branch got the same day, the last one first:
	// of sessions side by side, or of one after another.
	also    []string
	damaged bool // a newer one exists that could not be read
}

func (c choice) found() bool { return c.record.path != "" }

// A project whose handoffs were never migrated has nothing readable at all:
// finding that out must not take its whole history.
const damagedMax = 20

// pick chooses the newest handoff that can be read among places, written on
// branch (on any, when it is empty).
func (o *opening) pick(branch string, places []place) (choice, error) {
	var c choice
	var badPlace place
	var badReason string
	unsafe, stray, tried := false, false, 0
	seen := map[string]bool{}
	for _, p := range places {
		// The same file in several refs is one handoff, and the first copy that
		// reads well wins: one broken here does not hide a good one elsewhere.
		if seen[p.path] {
			continue
		}
		content, err := o.read(p)
		if err != nil {
			return c, err
		}
		rec, err := o.header(p, content)
		if err != nil {
			// Only one newer than the handoff found matters to this session.
			if !c.found() && badReason == "" {
				badPlace, badReason = p, err.Error()
				// The parser stops at the first error, so a broken line would mask
				// text hidden further down.
				list := hiddenIn(content)
				stray = len(list) > 0
				unsafe = o.unreadable(p) || !safeName.MatchString(p.name()) || hasControl(strings.ReplaceAll(content, "\n", "")) ||
					slices.ContainsFunc(list, func(f inLine) bool { return !f.Harmless() })
			}
			if tried++; !c.found() && tried >= damagedMax {
				o.notice("the %d newest handoffs could not be read, so relevio stopped looking. If they are older than relevio v0.22, relevio-migrate.sh converts them all, with the user's OK.", damagedMax)
				break
			}
			continue
		}
		if p.path == badPlace.path {
			badPlace, badReason = place{}, ""
		}
		if branch != "" && rec.branch != branch {
			continue
		}
		seen[p.path] = true
		if !c.found() {
			c.record, c.place, c.content = rec, p, content
			continue
		}
		if rec.date != c.date {
			break
		}
		if rec.branch == c.branch {
			c.also = append(c.also, howToRead(p))
		}
	}
	if badReason == "" {
		return c, nil
	}
	c.damaged = true
	switch {
	case unsafe:
		o.notice("a newer handoff was refused and must not be opened until its owner looks at it: %s", badReason)
	case stray:
		o.notice("a newer handoff was left out for some stray characters, of the kind that comes with text copied from a web page or a PDF. It can be read, %s. Tell the user what to clean: %s", howToRead(badPlace), badReason)
	default:
		o.notice("a newer handoff has a damaged header (%s). Read it as plain text, %s, and tell the user which field is wrong.", badReason, howToRead(badPlace))
	}
	return c, nil
}

// howToRead names a handoff by its blob, never by its branch: git allows branch
// names holding shell syntax, and this line is meant to be run.
func howToRead(p place) string {
	if p.blob == "" {
		return p.path
	}
	return fmt.Sprintf("%s (not in this folder: git cat-file blob %s)", p.path, p.blob)
}

const sinceMax = 10

// show prints a handoff as its reader needs it. commit is the one whose history
// may have gone on after it.
func (o *opening) show(c choice, commit string) {
	o.line("  file: %s", howToRead(c.place))
	for _, other := range c.also {
		o.line("  also: %s, from another session of the same day on that branch; read it too: what it left pending may still be, and say if they disagree", other)
	}
	o.out.WriteString(base.Quoted(fmt.Sprintf("written %s by %s on %s\nsession: %s\nsummary: %s\nreopen: %s",
		c.date, c.dev, c.branch, c.session, c.summary, c.resume)))
	if page := firstPage(c.content); page != "" {
		o.line("  its first page (the rest is detail, for when the task needs it):")
		o.out.WriteString(base.Quoted(page))
	} else if pending := pendingSection(c.content); pending != "" {
		o.line("  what it left pending:")
		o.out.WriteString(base.Quoted(pending))
	} else {
		o.line("  what it left pending: relevio found no section naming it, so read the whole file")
	}
	// A session that ended without a handoff leaves commits this pending list
	// knows nothing about: work already done would be offered again.
	subjects := o.committedAfter(c.place.path, commit)
	if len(subjects) == 0 {
		return
	}
	o.line("  done since it was written, %d commit(s), newest first. They may have finished some of what is pending, or part of it: check before offering it:", len(subjects))
	o.quoteFirst(sinceMax, subjects)
}

// quoteFirst prints the first lines of somebody else's text, and how many are left.
func (o *opening) quoteFirst(limit int, lines []string) {
	o.out.WriteString(base.Quoted(strings.Join(lines[:min(limit, len(lines))], "\n")))
	if more := len(lines) - limit; more > 0 {
		o.line("  ... and %d more", more)
	}
}

// committedAfter are the subjects of the commits made after a handoff on the
// branch that ends at commit, the newest first.
func (r *repo) committedAfter(path, commit string) []string {
	at, err := log(r.top, "-1", "--format=%H", commit, "--", path)
	if err != nil || at == "" {
		return nil
	}
	out, err := log(r.top, "--no-merges", "--format=%s", at+".."+commit, "--", ".", ":(exclude)"+folder)
	if err != nil || out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}
