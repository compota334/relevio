package handoff

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// Tidying: the conversations of this project that are over, for the agent to offer the
// user to archive them.
//
// DESIGN RULE: relevio archives nothing and deletes nothing. It says which sessions are
// over and lose nothing by it, and the user decides, each one or all. Archiving a session
// can delete its folder with the files that git ignores, so one that holds something
// that is nowhere else is named apart, with what it holds, and never offered.
const (
	tidyMany = 15 // conversations of the project on this computer, from which it is offered
	tidyOld  = 14 // days since a session that is over was closed, from which it is offered
	tidyShow = 12 // sessions named in one offer
	onlyShow = 4  // files named of a folder

	compareFiles = 5000     // of the ignored files of one folder, before giving up
	compareBytes = 64 << 20 // and what is read of them
)

// withNumbers fills in the ones relevio comes with, for the texts that name them.
func withNumbers(s string) string {
	return strings.NewReplacer("{many}", strconv.Itoa(tidyMany), "{old}", strconv.Itoa(tidyOld)).Replace(s)
}

// rebuilt are folders that a command makes again: nothing is lost with them.
var rebuilt = []string{"node_modules", "__pycache__", ".venv", "venv"}

// over is a session that closed with its handoff and whose work is on the main branch.
type over struct {
	record
	id       string
	loose    []string // what only its folders have: uncommitted, or ignored and not the same in the main one
	folder   string   // the one that has it
	declined bool
}

// number reads a setting that is a count, or gives the one relevio comes with.
func (r *repo) number(key string, usual int) int {
	if n, err := strconv.Atoi(r.config[key]); err == nil && n > 0 {
		return n
	}
	return usual
}

// tidied is what the user answered about a session: "archived", "no", or "" when nobody asked.
func (r *repo) tidied(id string) string {
	b, err := os.ReadFile(filepath.Join(r.state, "tidied", id))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// closedHere are the sessions whose handoff is in this folder, that nobody has open. kept is
// how many conversations of the project are still on this computer and not archived.
func (o *opening) closedHere() (list []over, kept int, err error) {
	if o.main == "" || len(o.folders) == 0 {
		return nil, 0, nil // without a main branch nothing says which work is over
	}
	talks, live, me := o.conversations(), o.openNow(), os.Getenv("CLAUDE_CODE_SESSION_ID")
	seen := map[string]bool{}
	for _, name := range o.local {
		p := place{path: folder + "/" + name}
		content, err := o.read(p)
		if err != nil {
			return nil, 0, err
		}
		rec, err := o.header(p, content)
		if err != nil {
			continue // a handoff that cannot be read is named elsewhere
		}
		words := base.Words(rec.resume)
		at := slices.IndexFunc(words, claudeID.MatchString)
		if at < 0 || seen[words[at]] || talks[words[at]] == "" {
			continue
		}
		id := words[at]
		seen[id] = true
		answer := o.tidied(id)
		if answer == "archived" {
			continue
		}
		kept++
		if id != me && !live[id] {
			list = append(list, over{record: rec, id: id, declined: answer == "no"})
		}
	}
	return list, kept, nil
}

// onMainNow keeps the ones whose branch is on the main one, and looks at what their folders hold.
func (o *opening) onMainNow(list []over) ([]over, error) {
	var branches []string
	for _, s := range list {
		branches = append(branches, s.branch)
	}
	if err := o.measure(branches); err != nil {
		return nil, err
	}
	list = slices.DeleteFunc(list, func(s over) bool {
		return s.branch != o.mainName && o.lanes[s.branch].state == open
	})
	home := o.folders[0].path
	return list, each(len(list), func(i int) error {
		s := &list[i]
		for _, dir := range o.foldersOf(s.id, s.branch) {
			if loose := onlyIn(dir, home); len(loose) > 0 {
				s.loose, s.folder = loose, dir
				return nil
			}
		}
		return nil
	})
}

// foldersOf are the worktrees that may go with a session: where its branch is checked out,
// and where its conversation began and ended. A closed session leaves its folder on no branch.
func (o *opening) foldersOf(id, branch string) []string {
	var dirs []string
	add := func(f checkout) {
		if f.path != o.folders[0].path && isDir(f.path) && !slices.Contains(dirs, f.path) {
			dirs = append(dirs, f.path)
		}
	}
	for _, f := range o.folders {
		if branch != "" && f.branch == branch {
			add(f)
		}
	}
	for _, cwd := range whereabouts(o.conversations()[id]) {
		// The deepest one: worktrees are often inside the main folder.
		best := checkout{}
		for _, f := range o.folders {
			if len(f.path) > len(best.path) && isInside(cwd, f.path) {
				best = f
			}
		}
		if best.path != "" {
			add(best)
		}
	}
	return dirs
}

func isInside(path, dir string) bool {
	rel, err := filepath.Rel(filepath.FromSlash(dir), filepath.FromSlash(path))
	return err == nil && filepath.IsLocal(rel)
}

// whereabouts are the folders where a conversation began and where it ended.
func whereabouts(transcript string) []string {
	var list []string
	if f, err := os.Open(transcript); err == nil {
		start, _ := io.ReadAll(io.LimitReader(f, 256<<10))
		f.Close()
		list = append(list, lastField(start, "cwd"))
	}
	if end, err := tailOf(transcript); err == nil {
		list = append(list, lastField(end, "cwd"))
	}
	return slices.DeleteFunc(list, func(s string) bool { return s == "" })
}

// onlyIn is what a folder of the project has and would be lost with it: what is not
// committed or is on no branch, and what git ignores and is not the same in the main folder. A folder that
// cannot be read whole is never taken for one that loses nothing.
func onlyIn(dir, home string) []string {
	out, err := base.GitBytes(dir, nil, "status", "--porcelain=v1", "--untracked-files=normal", "--ignored", "-z")
	if err != nil {
		return []string{"(git could not read it)"}
	}
	var only []string
	// A folder on no branch is the only one that names its commits.
	if alone, err := base.Git(dir, "rev-list", "-1", "HEAD", "--not", "--branches", "--remotes", "--tags"); err != nil {
		return []string{"(git could not read its commits)"}
	} else if alone != "" {
		only = append(only, "(commits that are on no branch)")
	}
	look := comparison{files: compareFiles, bytes: compareBytes}
	for _, c := range parseStatus(string(out)) {
		path := filepath.FromSlash(strings.TrimSuffix(c.path, "/"))
		if c.code == "!!" && look.isCopy(filepath.Join(dir, path), filepath.Join(home, path)) {
			continue
		}
		only = append(only, c.path)
	}
	return only
}

// comparison has what is left to look at: a folder with more is not compared whole, and then
// it is not said to be a copy.
type comparison struct {
	files int
	bytes int64
}

func (c *comparison) isCopy(path, other string) bool {
	info, err := os.Lstat(path)
	if c.files--; err != nil || c.files < 0 {
		return false
	}
	if info.IsDir() && slices.Contains(rebuilt, filepath.Base(path)) {
		return true
	}
	there, err := os.Lstat(other)
	if err != nil || there.Mode().Type() != info.Mode().Type() {
		return false
	}
	switch {
	case info.IsDir():
		entries, err := os.ReadDir(path)
		if err != nil {
			return false
		}
		for _, e := range entries {
			if !c.isCopy(filepath.Join(path, e.Name()), filepath.Join(other, e.Name())) {
				return false
			}
		}
		return true
	case info.Mode()&os.ModeSymlink != 0:
		a, errA := os.Readlink(path)
		b, errB := os.Readlink(other)
		return errA == nil && errB == nil && a == b
	case info.Mode().IsRegular() && info.Size() == there.Size():
		if c.bytes -= info.Size(); c.bytes < 0 {
			return false
		}
		a, errA := os.ReadFile(path)
		b, errB := os.ReadFile(other)
		return errA == nil && errB == nil && bytes.Equal(a, b)
	}
	return false
}

// isDue says whether there is something to offer without being asked: one the user did not
// say no to, in a project with many conversations or with one that closed long ago.
func (o *opening) isDue(list []over, kept int) bool {
	long := time.Duration(o.number("relevio.tidydays", tidyOld)) * day
	return slices.ContainsFunc(list, func(s over) bool {
		at, err := time.Parse(time.DateOnly, s.date)
		return !s.declined && (kept >= o.number("relevio.tidysessions", tidyMany) || err == nil && time.Since(at) >= long)
	})
}

// offerTidy is the offer of an opening, which costs nothing while it is not due.
func (o *opening) offerTidy() error {
	if strings.EqualFold(o.config["relevio.tidy"], "never") {
		return nil
	}
	list, kept, err := o.closedHere()
	if err != nil || !o.isDue(list, kept) {
		return err
	}
	list = slices.DeleteFunc(list, func(s over) bool { return s.declined })
	if list, err = o.onMainNow(list); err != nil {
		return err
	}
	ready, held := sortedOut(list)
	if !o.isDue(ready, kept) {
		return nil
	}
	o.showTidy(ready, held, kept, tidyShow, "  Offer the user, once and after what they asked for, to archive them: one list, and they say yes to all, to some or to none.\n")
	return nil
}

// listTidy is for when the user asks: every one, whatever they answered before.
func (o *opening) listTidy() error {
	list, kept, err := o.closedHere()
	if err == nil {
		list, err = o.onMainNow(list)
	}
	if err != nil {
		return err
	}
	if len(list) == 0 {
		o.line("TIDY\n  no session of this project is over and still on this computer: there is nothing to archive.")
		return nil
	}
	ready, held := sortedOut(list)
	o.showTidy(ready, held, kept, len(ready), "")
	return nil
}

func sortedOut(list []over) (ready, held []over) {
	for _, s := range list {
		if len(s.loose) == 0 {
			ready = append(ready, s)
		} else {
			held = append(held, s)
		}
	}
	return ready, held
}

func (o *opening) showTidy(ready, held []over, kept, most int, offer string) {
	o.line("\nTIDY\n  %d conversation(s) of this project are on this computer, and %d are over and can be archived: their handoff is written and their work is on the main branch.", kept, len(ready))
	o.out.WriteString(offer)
	for _, s := range ready[:min(most, len(ready))] {
		o.line("  ready: %s  | %s, %s", s.id, base.Printable(s.date), base.Printable(s.session))
	}
	if more := len(ready) - most; more > 0 {
		o.line("  ... and %d more: relevio-open.sh --tidy names them all", more)
	}
	warning := ""
	for _, s := range held {
		var names []string
		for _, name := range s.loose[:min(onlyShow, len(s.loose))] {
			names = append(names, base.Printable(name))
		}
		list := strings.Join(names, ", ")
		if more := len(s.loose) - onlyShow; more > 0 {
			list += fmt.Sprintf(" and %d more", more)
		}
		o.line("  NOT ready: %s  | %s. Its folder %s holds what the main one does not: %s", s.id, base.Printable(s.session), base.Printable(base.Slash(s.folder)), list)
		warning = "  Tell the user what the others hold, and that they move it out or commit it first: never archive those, and never move or delete a file for them unasked.\n"
	}
	o.out.WriteString(strings.NewReplacer("{held}", warning, "{scripts}", base.ScriptsDir(),
		"{many}", strconv.Itoa(o.number("relevio.tidysessions", tidyMany)), "{old}", strconv.Itoa(o.number("relevio.tidydays", tidyOld))).Replace(text("tidy.txt")))
}

// declineTidy writes down a no to every session that could be archived now.
func (o *opening) declineTidy(out *bufio.Writer) error {
	list, _, err := o.closedHere()
	if err == nil {
		list, err = o.onMainNow(list)
	}
	if err != nil {
		return err
	}
	var ids []string
	ready, _ := sortedOut(list)
	for _, s := range ready {
		ids = append(ids, s.id)
	}
	return o.noteTidied(out, ids, "no")
}

func (r *repo) noteTidied(out *bufio.Writer, ids []string, answer string) error {
	for _, id := range ids {
		if !claudeID.MatchString(id) {
			return base.Failf("that is not a session id: %s", base.Printable(id))
		}
	}
	for _, id := range ids {
		if err := r.note("tidied", id, answer+"\n"); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "relevio-open: %d session(s) written down as %q. They are not offered again.\n", len(ids), answer)
	return nil
}
