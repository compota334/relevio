package handoff

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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
)

var resumeID = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// over is a session that closed with its handoff and whose work is on the main branch.
type over struct {
	id, name, date, branch string
	folder                 string   // where its branch is checked out, "" when nowhere or in the main folder
	loose                  []string // what only that folder has: uncommitted, or ignored and nowhere else
	declined               bool
}

func (s over) ready() bool { return len(s.loose) == 0 }

// number reads a setting that is a count, or gives the one relevio comes with.
func (r *repo) number(key string, usual int) int {
	if n, err := strconv.Atoi(r.config[key]); err == nil && n > 0 {
		return n
	}
	return usual
}

func (r *repo) tidyNote(id string) string { return filepath.Join(r.state, "tidied", id) }

// tidied is what the user answered about a session: "archived", "no", or "" when nobody asked.
func (r *repo) tidied(id string) string {
	b, err := os.ReadFile(r.tidyNote(id))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// sessionsOver reads the handoffs of this folder and keeps the sessions that are over.
// kept is how many conversations of the project are still on this computer and not archived.
func (o *opening) sessionsOver() (list []over, kept int, err error) {
	if o.main == "" || len(o.folders) == 0 {
		return nil, 0, nil // without a main branch nothing says which work is over
	}
	talks := transcripts(base.ConfigDir())
	live := o.openNow()
	me := os.Getenv("CLAUDE_CODE_SESSION_ID")
	var records []record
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
		id := resumeID.FindString(rec.resume)
		if id == "" || seen[id] || talks[id] == "" || o.tidied(id) == "archived" {
			continue
		}
		seen[id] = true
		kept++
		if id == me || live[id] {
			continue
		}
		rec.resume = id
		records = append(records, rec)
	}
	var branches []string
	for _, rec := range records {
		branches = append(branches, rec.branch)
	}
	if err := o.measure(branches); err != nil {
		return nil, 0, err
	}
	home := o.folders[0].path
	for _, rec := range records {
		if lane := o.lanes[rec.branch]; rec.branch != o.mainName && lane.state == open {
			continue
		}
		s := over{id: rec.resume, name: rec.session, date: rec.date, branch: rec.branch, declined: o.tidied(rec.resume) == "no"}
		for _, f := range o.folders[1:] {
			if f.branch == rec.branch && rec.branch != "" {
				s.folder = f.path
				if s.loose, err = onlyIn(f.path, home); err != nil {
					return nil, 0, err
				}
			}
		}
		list = append(list, s)
	}
	return list, kept, nil
}

// onlyIn is what a folder of the project has and would be lost with it: what is not
// committed, and what git ignores and the main folder does not have at the same place.
// A copy of a .env and the packages that both folders installed are in the main one too.
func onlyIn(dir, home string) ([]string, error) {
	out, err := base.Git(dir, "status", "--porcelain", "--ignored", "-z")
	if err != nil {
		return nil, base.Failf("git could not read the folder %s: %v", base.Slash(dir), err)
	}
	var only []string
	for _, entry := range strings.Split(out, "\x00") {
		if len(entry) < 4 {
			continue
		}
		mark, path := entry[:2], entry[3:]
		if mark == "!!" {
			if _, err := os.Lstat(filepath.Join(home, filepath.FromSlash(strings.TrimSuffix(path, "/")))); err == nil {
				continue
			}
		}
		only = append(only, path)
	}
	return only, nil
}

// tidy offers it when the project has many conversations or an old one that is over, and
// there is one to offer that the user did not say no to. asked shows it whatever the count.
func (o *opening) tidy(asked bool) error {
	if !asked && strings.EqualFold(o.config["relevio.tidy"], "never") {
		return nil
	}
	list, kept, err := o.sessionsOver()
	if err != nil {
		return err
	}
	many, old := o.number("relevio.tidysessions", tidyMany), o.number("relevio.tidydays", tidyOld)
	var ready, held []over
	isOld := false
	for _, s := range list {
		switch {
		case !s.ready():
			held = append(held, s)
		case asked || !s.declined:
			ready = append(ready, s)
			if at, err := time.Parse("2006-01-02", s.date); err == nil && time.Since(at) >= time.Duration(old)*day {
				isOld = true
			}
		}
	}
	if len(ready) == 0 && (!asked || len(held) == 0) {
		if asked {
			o.line("TIDY\n  no session of this project is over and still on this computer: there is nothing to archive.")
		}
		return nil
	}
	if !asked && kept < many && !isOld {
		return nil
	}
	o.line("\nTIDY")
	o.line("  %d conversation(s) of this project are on this computer, and %d are over: their handoff is written and their work is on the main branch.", kept, len(ready))
	if !asked {
		o.line("  Offer the user, once and after what they asked for, to archive them: one list, and they say yes to all, to some or to none.")
	}
	for n, s := range ready {
		if n == tidyShow && !asked { // asked for, they are all named: the user may want every one
			o.line("  ... and %d more: relevio-open.sh --tidy names them all", len(ready)-n)
			break
		}
		o.line("  ready: %s  | %s, %s", s.id, base.Printable(s.date), base.Printable(s.name))
	}
	for _, s := range held {
		names := s.loose
		more := ""
		if len(names) > onlyShow {
			names, more = names[:onlyShow], fmt.Sprintf(" and %d more", len(s.loose)-onlyShow)
		}
		for i := range names {
			names[i] = base.Printable(names[i])
		}
		o.line("  NOT ready: %s  | %s. Its folder %s holds what is nowhere else: %s%s", s.id, base.Printable(s.name), base.Slash(s.folder), strings.Join(names, ", "), more)
	}
	o.line("  Archiving hides a session from the list and can delete its folder with the files that git ignores. Archive ONLY the ones marked ready.")
	if len(held) > 0 {
		o.line("  Tell the user what the others hold, and that they move it out or commit it first: never archive those, and never move or delete a file for them unasked.")
	}
	o.line("  With a tool of your host that archives a session, use it for the ones they chose; with none, tell them how (Claude Code: /resume, then Ctrl+E on the session).")
	o.line("  Then write down what they answered, so that nobody asks again:")
	o.line("    bash \"%s/relevio-open.sh\" --tidied <id> [<id> ...]    the ones that were archived", base.ScriptsDir())
	o.line("    bash \"%s/relevio-open.sh\" --tidied no                  they said no to these: they are not offered again", base.ScriptsDir())
	o.line("    git config relevio.tidy never                          they never want the offer. They can still say \"tidy my sessions\"")
	o.line("  It is offered from %d conversations, or when one that is over closed %d days ago. If they want other numbers: git config relevio.tidySessions <n>, git config relevio.tidyDays <n> (with --global, for all their projects).", many, old)
	return nil
}

// noteTidied writes down the answer. "no" is for every session that is ready now.
func (o *opening) noteTidied(out *bufio.Writer, ids []string) error {
	answer := "archived"
	if len(ids) == 1 && ids[0] == "no" {
		answer = "no"
		list, _, err := o.sessionsOver()
		if err != nil {
			return err
		}
		ids = nil
		for _, s := range list {
			if s.ready() {
				ids = append(ids, s.id)
			}
		}
	}
	for _, id := range ids {
		if resumeID.FindString(id) != id {
			return base.Failf("that is not a session id: %s", base.Printable(id))
		}
	}
	if err := os.MkdirAll(filepath.Join(o.state, "tidied"), 0o755); err != nil {
		return base.Failf("the answer could not be written: %v", err)
	}
	for _, id := range ids {
		if err := base.ReplaceWith(o.tidyNote(id), 0o644, []byte(answer+"\n")); err != nil {
			return base.Failf("the answer could not be written: %v", err)
		}
	}
	fmt.Fprintf(out, "relevio-open: %d session(s) written down as %q. They are not offered again.\n", len(ids), answer)
	return nil
}
