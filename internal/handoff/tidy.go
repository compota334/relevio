package handoff

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// Tidying: the conversations of this project that are over, for the agent to offer the
// user to archive them.
//
// DESIGN RULE: relevio archives nothing and deletes nothing. It says which sessions are
// over and lose nothing by it, and the user decides, each one or all. Archiving a session
// can delete its folder with the files that git ignores, so a session is ready only when
// relevio saw every folder it worked in and nothing in them is the only copy. What it could
// not see is a reason to hold it, and never "nothing".
const (
	tidyMany = 15 // conversations of the project on this computer, from which it is offered
	tidyOld  = 14 // days since a session that is over was closed, from which it is offered
	tidyShow = 12 // sessions named in one offer
	onlyShow = 4  // files named of a folder
	nameShow = 80 // of the name of a session: a name is no place for a sentence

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
	held     []string // why it is not ready: what would be lost, or what relevio could not see
	folder   string   // where that is, "" when it is about no folder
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

// closedHere are the sessions of this project whose handoff is in this folder, that nobody has open. kept is
// how many of its conversations are still on this computer and not archived.
func (o *opening) closedHere() (list []over, kept int, err error) {
	if o.main == "" || len(o.folders) == 0 {
		return nil, 0, nil // without a main branch nothing says which work is over
	}
	talks, live, me := o.conversations(), o.openNow(), os.Getenv("CLAUDE_CODE_SESSION_ID")
	newest := map[string]record{} // by session: the names go from the oldest day to the newest
	var ids []string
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
		if at < 0 || talks[words[at]] == "" {
			continue
		}
		if _, seen := newest[words[at]]; !seen {
			ids = append(ids, words[at])
		}
		newest[words[at]] = rec
	}
	for _, id := range ids {
		answer := o.tidied(id)
		// A handoff can name any id: the conversation says whose it is.
		if answer == "archived" || !o.isOurs(talks[id]) {
			continue
		}
		kept++
		if id != me && !live[id] {
			list = append(list, over{record: newest[id], id: id, declined: answer == "no"})
		}
	}
	return list, kept, nil
}

// isOurs says whether a conversation began in a folder of this project, one that is gone included.
func (o *opening) isOurs(transcript string) bool {
	f, err := os.Open(transcript)
	if err != nil {
		return false
	}
	defer f.Close()
	start, _ := io.ReadAll(io.LimitReader(f, 256<<10))
	began := ""
	eachFolder(start, func(cwd string) bool { began = cwd; return false })
	return began == "" || slices.ContainsFunc(o.folders, func(f checkout) bool { return isInside(began, f.path) })
}

// settle keeps the sessions whose work is all on the main branch, and says what holds each one. unfinished is how
// many are not there yet.
func (o *opening) settle(list []over) (settled []over, unfinished int, err error) {
	if o.resumes == nil {
		if err := o.loadResumes(); err != nil {
			return nil, 0, err
		}
	}
	landed := map[string]bool{}
	there, err := o.handoffsAt(o.mainID)
	if err != nil {
		return nil, 0, err
	}
	for _, p := range there {
		landed[p.path] = true
	}
	// A session can hand over more than once, each time from another branch: all of them count.
	handoffs := map[string][]resume{}
	var branches []string
	for _, s := range list {
		for _, r := range o.resumes {
			if base.ResumesSession(r.line, s.id) {
				handoffs[s.id] = append(handoffs[s.id], r)
				branches = append(branches, r.branch)
			}
		}
	}
	for _, f := range o.folders {
		branches = append(branches, f.branch)
	}
	if err := o.measure(slices.DeleteFunc(branches, func(b string) bool { return b == "" })); err != nil {
		return nil, 0, err
	}
	for _, s := range list {
		// A branch that is gone says nothing by itself: then its handoff has to have arrived.
		isPending := func(r resume) bool {
			return r.branch != o.mainName && o.lanes[r.branch].state != merged && (o.lanes[r.branch].state == open || !landed[r.path])
		}
		if len(handoffs[s.id]) == 0 || slices.ContainsFunc(handoffs[s.id], isPending) {
			unfinished++
			continue
		}
		settled = append(settled, s)
	}
	busy := map[string]bool{}
	if root, err := worktreeOf(o.top); err == nil {
		busy[root] = true
	}
	for id := range o.openNow() {
		if end, err := tailOf(o.conversations()[id]); err == nil {
			if root, err := worktreeOf(lastField(end, "cwd")); err == nil {
				busy[root] = true
			}
		}
	}
	return settled, unfinished, each(len(settled), func(i int) error {
		s := &settled[i]
		dirs, err := o.foldersOf(s.id, handoffs[s.id])
		if err != nil {
			s.held = []string{err.Error()}
			return nil
		}
		for _, dir := range dirs {
			if busy[dir] {
				s.held, s.folder = []string{"another open session uses it"}, dir
			} else {
				s.held, s.folder = o.onlyIn(dir), dir
			}
			if len(s.held) > 0 {
				return nil
			}
		}
		s.folder = ""
		return nil
	})
}

// foldersOf are the worktrees that may go with a session: each one where its conversation was, in all its copies, and
// the ones of its branches. The main folder of a repository is never one: archiving does not delete it.
func (o *opening) foldersOf(id string, handoffs []resume) ([]string, error) {
	var dirs []string
	var failed error
	add := func(path string) bool {
		root, err := worktreeOf(path)
		if err != nil {
			failed = fmt.Errorf("relevio could not look at %s", base.Printable(base.Slash(path)))
			return false
		}
		if root != "" && !slices.Contains(dirs, root) {
			dirs = append(dirs, root)
		}
		return true
	}
	for _, f := range o.folders {
		if f.branch != "" && slices.ContainsFunc(handoffs, func(r resume) bool { return r.branch == f.branch }) && !add(f.path) {
			return nil, failed
		}
	}
	copies, _ := filepath.Glob(filepath.Join(filepath.Dir(filepath.Dir(o.conversations()[id])), "*", id+".jsonl"))
	places := 0
	for _, talk := range copies {
		content, err := os.ReadFile(talk)
		if err != nil {
			return nil, fmt.Errorf("its conversation could not be read")
		}
		seen := map[string]bool{}
		eachFolder(content, func(cwd string) bool {
			places++
			if seen[cwd] {
				return true
			}
			seen[cwd] = true
			return add(cwd)
		})
		if failed != nil {
			return nil, failed
		}
	}
	if places == 0 {
		return nil, fmt.Errorf("its conversation does not say where it worked")
	}
	return dirs, nil
}

var cwdKey = []byte(`"cwd":"`)

// eachFolder gives every folder that a conversation was in, until do says to stop. Inside the text of a
// message the quotes are escaped, so only the fields match.
func eachFolder(content []byte, do func(cwd string) bool) {
	last := ""
	for {
		at := bytes.Index(content, cwdKey)
		if at < 0 {
			return
		}
		content = content[at+len(cwdKey):]
		value := string(jsonValue.Find(content))
		var cwd string
		if value == "" || value == last || json.Unmarshal([]byte(`"`+value), &cwd) != nil || cwd == "" {
			continue
		}
		last = value
		if !do(cwd) {
			return
		}
	}
}

// worktreeOf is the linked worktree that a folder is in, "" when it is in none: in the main folder of a repository, or
// in no repository. A folder that is gone is looked for from the nearest one above it.
func worktreeOf(path string) (string, error) {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	for dir := filepath.Clean(path); ; dir = filepath.Dir(dir) {
		info, err := os.Lstat(filepath.Join(dir, ".git"))
		switch {
		case err == nil && info.IsDir():
			return "", nil
		case err == nil:
			b, err := os.ReadFile(filepath.Join(dir, ".git"))
			if err != nil {
				return "", err
			}
			if !strings.Contains(filepath.ToSlash(string(b)), "/modules/") { // a submodule is part of the folder above
				return dir, nil
			}
		case !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR):
			return "", err
		}
		if filepath.Dir(dir) == dir {
			return "", nil
		}
	}
}

func isInside(path, dir string) bool {
	rel, err := filepath.Rel(filepath.FromSlash(dir), filepath.FromSlash(path))
	return err == nil && filepath.IsLocal(rel)
}

// onlyIn is what a worktree has and would be lost with it: what is not committed or is in no other place, and what git
// ignores and is not the same in the main folder. What git does not show is looked for too.
func (o *opening) onlyIn(dir string) []string {
	home := o.folders[0].path
	out, err := base.GitBytes(dir, nil, "status", "--porcelain=v1", "--untracked-files=normal", "--ignored", "--ignore-submodules=none", "-z")
	if err != nil {
		return []string{"git could not read it"}
	}
	var only []string
	known := []string{"rev-list", "-1", "HEAD", "--not", "--remotes", "--tags"}
	if o.mainID != "" {
		known = append(known, o.mainID)
	}
	branch, _ := base.Git(dir, "symbolic-ref", "-q", "--short", "HEAD")
	if alone, err := base.Git(dir, known...); err != nil {
		return []string{"git could not read its commits"}
	} else if alone != "" && (branch == "" || o.lanes[branch].state != merged) {
		only = append(only, "commits that are in no other place")
	}
	if _, err := os.Lstat(filepath.Join(dir, ".gitmodules")); err == nil {
		only = append(only, "submodules, which relevio does not look into")
	}
	marked, err := base.GitBytes(dir, nil, "ls-files", "-v", "-z")
	if err != nil {
		return []string{"git could not list its files"}
	}
	for _, entry := range strings.Split(string(marked), "\x00") {
		// S and the small letters are files that git was told not to look at. A sparse folder does not have them.
		if len(entry) > 2 && (entry[0] == 'S' || entry[0] >= 'a' && entry[0] <= 'z') {
			if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(entry[2:]))); err == nil {
				only = append(only, entry[2:]+" (git was told not to look at it)")
			}
		}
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
	if list, _, err = o.settle(list); err != nil {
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
	list, kept, unfinished, err := o.askedFor()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		o.line("TIDY\n  no session of this project can be archived now. %d closed but their work is not on the main branch yet.", unfinished)
		return nil
	}
	ready, held := sortedOut(list)
	o.showTidy(ready, held, kept, len(ready), "")
	return nil
}

func (o *opening) askedFor() (list []over, kept, unfinished int, err error) {
	if o.main == "" {
		return nil, 0, 0, base.Failf("relevio does not know the main branch of this project, so it cannot tell which sessions are over. Ask the user which one it is: relevio-index.sh --main <name>")
	}
	if list, kept, err = o.closedHere(); err == nil {
		list, unfinished, err = o.settle(list)
	}
	return list, kept, unfinished, err
}

func sortedOut(list []over) (ready, held []over) {
	for _, s := range list {
		if len(s.held) == 0 {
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
	// The names are of whoever wrote the handoff: marked as such, like every text of others.
	for _, s := range ready[:min(most, len(ready))] {
		o.line("  ready: %s  %s", s.id, base.Printable(s.date))
		o.out.WriteString(base.Quoted(cutName(s.session)))
	}
	if more := len(ready) - most; more > 0 {
		o.line("  ... and %d more: relevio-open.sh --tidy names them all", more)
	}
	warning := ""
	for _, s := range held {
		o.line("  NOT ready: %s  %s", s.id, base.Printable(s.date))
		why := strings.Join(s.held[:min(onlyShow, len(s.held))], ", ")
		if more := len(s.held) - onlyShow; more > 0 {
			why += fmt.Sprintf(" and %d more", more)
		}
		if s.folder != "" {
			why = "only in " + base.Slash(s.folder) + ": " + why
		}
		o.out.WriteString(base.Quoted(cutName(s.session) + "\n" + why))
		warning = "  Tell the user what holds the others, and that what is only there they move out or commit first: never archive those, and never move or delete a file for them unasked.\n"
	}
	o.out.WriteString(strings.NewReplacer("{held}", warning, "{scripts}", base.ScriptsDir(),
		"{many}", strconv.Itoa(o.number("relevio.tidysessions", tidyMany)), "{old}", strconv.Itoa(o.number("relevio.tidydays", tidyOld))).Replace(text("tidy.txt")))
}

// declineTidy writes down a no to every session that could be archived now.
func (o *opening) declineTidy(out *bufio.Writer) error {
	list, _, _, err := o.askedFor()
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

// cutName keeps the start of a text of others, on one line.
func cutName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if letters := []rune(s); len(letters) > nameShow {
		return string(letters[:nameShow-1]) + "…"
	}
	return s
}
