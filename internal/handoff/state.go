package handoff

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// The state of a project led by an orchestrator: one file with only what is true
// now, which a new session reads to know where it stands and which handoffs to open.
//
// DESIGN RULE: what git knows is not written there, and what is written is checked.
// Boards kept by hand were seen to go wrong in two ways: the same fact in two places,
// one of them old, and rows nobody took out. So a row names its branch, and whether
// that branch was merged is worked out here, each time.
//
// The file is its own switch: a project has the mode when it has the file, so the
// whole team has it too. A STATE.md without the mark is the project's own, and
// relevio neither reads nor touches it.
const (
	stateFile = "docs/STATE.md"
	stateMark = "<!-- relevio:state "
	// stateMax is what the opening shows of it: a command's output has a limit, and
	// what goes over it reaches the agent as a file to open.
	stateMax = 12_000
	// behindMax is how many lines of what fell behind it shows.
	behindMax = 20
)

const (
	openWork = "Open work"
	waiting  = "Waiting for the user"
	inForce  = "In force"
)

var stateColumns = map[string][]string{
	openWork: {"ID", "What", "Owner", "Branch", "Next step", "Due", "Read"},
	waiting:  {"ID", "Question", "Recommended", "Meanwhile", "Since"},
	inForce:  {"What", "Since", "Source"},
}

// takenIn is the field that relevio-state.sh taken writes: which handoffs are already
// in the state. It was once worked out from dates, and any edit of the file, or a
// squash, made relevio take for read a handoff that nobody had opened.
const takenIn = "Taken in"

var nowFields = []string{"Updated", "Project", "Goal", "In charge", "Read first", takenIn}

var (
	// Short, and with a number at the end: an ID is repeated in relevio's own words,
	// and a sentence joined with dashes must not pass for one.
	taskID   = regexp.MustCompile(`\b[A-Z][A-Z0-9]{0,9}(?:-[A-Za-z0-9]{1,10})?-[0-9]{1,6}[a-z]?\b`)
	tableBar = regexp.MustCompile(`^\|[-:| ]+\|$`)
	// point is where an item of a list begins.
	point = regexp.MustCompile(`^( {0,3})(?:[0-9]+[.)]|[-*+])[ \t]+`)
	// nothing is an item that says there is none: the word alone. "Nothing was tested
	// on Windows" is work, and so may be what follows "None.".
	nothing     = regexp.MustCompile(`(?i)^(none|nothing|ningun[oa]?|nada)[ \t]*\.?$`)
	hexadecimal = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
	namedFile   = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}_[\pL\pM\pN._-]*[\pL\pM\pN]`)
	checkbox    = regexp.MustCompile(`^\[[ xX]\][ \t]+`)
)

// projectState is the file, read.
type projectState struct {
	content string
	now     map[string]string
	rows    map[string][]map[string]string // of each table, by column
	wrong   []string                       // what could not be read, one line each
}

func isState(content string) bool { return strings.Contains(content, stateMark) }

// none is an empty cell, or one that says there is nothing.
func none(cell string) bool {
	return cell == "" || cell == "-" || strings.EqualFold(cell, "n/a") || nothing.FindString(cell) == cell
}

func parseState(content string) *projectState {
	s := &projectState{content: content, now: map[string]string{}, rows: map[string][]map[string]string{}}
	bad := func(line int, format string, a ...any) {
		s.wrong = append(s.wrong, fmt.Sprintf("line %d: ", line+1)+fmt.Sprintf(format, a...))
	}
	section, header, fence := "", false, false
	seen := map[string]bool{}
	for i, line := range splitLines(content) {
		line = strings.TrimSpace(line)
		if fenceLine.MatchString(line) {
			fence = !fence
			bad(i, "a block of code: nothing inside it is read")
			continue
		}
		if fence || line == "" {
			continue
		}
		if name, is := strings.CutPrefix(line, "## "); is {
			section, header = strings.TrimSpace(name), false
			switch {
			case seen[section]:
				bad(i, "a section that is there twice")
			case section != "Now" && stateColumns[section] == nil:
				bad(i, "a section the state does not have, so nobody checks what it says: the four are Now, %s, %s and %s", openWork, waiting, inForce)
			}
			seen[section] = true
			continue
		}
		if strings.Contains(line, "<fill in") {
			bad(i, "not filled in yet")
		}
		columns := stateColumns[section]
		switch {
		case section == "" && !header && !strings.HasPrefix(line, "# ") && !strings.HasPrefix(line, stateMark):
			bad(i, "text before the first section: nobody checks it. It goes in a row, or in a handoff")
		case section == "Now":
			key, value, is := strings.Cut(line, ":")
			if !is || !slices.Contains(nowFields, key) {
				bad(i, "not one of the fields of Now, which are: %s", strings.Join(nowFields, ", "))
				continue
			}
			if _, twice := s.now[key]; twice {
				bad(i, "%s is there twice", key)
			}
			s.now[key] = strings.TrimSpace(value)
		case columns == nil:
		case !strings.HasPrefix(line, "|"):
			bad(i, "text outside the table: nobody checks it. It goes in a row, or in a handoff")
		case !header:
			header = true
			if got := cells(line); !slices.Equal(got, columns) {
				bad(i, "the columns of %q have to be: %s", section, strings.Join(columns, ", "))
				section = "-" // its rows are not read
			}
		case tableBar.MatchString(line):
		default:
			got := cells(line)
			if len(got) != len(columns) {
				bad(i, "this row has %d cells and its table %d columns (a bar inside a cell is written \\|)", len(got), len(columns))
				continue
			}
			row := map[string]string{}
			for n, column := range columns {
				row[column] = got[n]
			}
			s.rows[section] = append(s.rows[section], row)
		}
	}
	for _, field := range nowFields {
		if s.now[field] == "" {
			s.wrong = append(s.wrong, "Now has no \""+field+":\" line")
		}
	}
	for _, name := range []string{openWork, waiting, inForce} {
		if !seen[name] {
			s.wrong = append(s.wrong, "the section \""+name+"\" is missing")
		}
	}
	return s
}

func cells(line string) []string {
	const bar = "\x00"
	line = strings.ReplaceAll(line, `\|`, bar)
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|"), "|")
	for i, p := range parts {
		parts[i] = strings.TrimSpace(strings.ReplaceAll(p, bar, "|"))
	}
	return parts
}

// readState is the state in this folder, or nil when the project does not have one.
func (r *repo) readState() (*projectState, error) {
	content, there, err := r.stateContent()
	if err != nil || !there || !isState(content) {
		return nil, err
	}
	return parseState(content), nil
}

func (r *repo) stateContent() (content string, there bool, err error) {
	b, err := readRegular(r.file(stateFile))
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, base.Failf("%s could not be read: %v", stateFile, err)
	}
	return strings.TrimPrefix(string(b), "\ufeff"), true, nil
}

// leads says whether the state names a session as the one in charge.
func (s *projectState) leads(session string) bool {
	return session != "" && slices.Contains(strings.FieldsFunc(s.now["In charge"], func(r rune) bool {
		return !(base.IsLetter(byte(r)) && r < 0x80) && !(r >= '0' && r <= '9') && r != '-' && r != '_'
	}), session)
}

// branchOf is the branch a row names, "" when it names none. ok is false when what is
// there cannot be a branch.
func branchOf(row map[string]string) (name string, ok bool) {
	cell := strings.Trim(row["Branch"], "`* ")
	if none(cell) {
		return "", true
	}
	first := base.Words(cell)[0]
	name = strings.TrimPrefix(strings.Trim(first, "`*,"), "origin/")
	// Of two branches only one would be checked.
	return name, validBranch(name) && !strings.HasSuffix(first, ",")
}

func (s *projectState) branches() []string {
	var names []string
	for _, row := range s.rows[openWork] {
		if name, ok := branchOf(row); ok && name != "" {
			names = append(names, name)
		}
	}
	return names
}

// review is what a look at the state found.
type review struct {
	wrong []string // old, repeated or malformed: to correct
	notes []string // may be right as it is

	mainLine map[string]bool // memo: the commits of the main branch's own line
	mainTree string          // memo: its files
}

// The lines of a review reach the agent as relevio's own words, so nothing that somebody
// wrote in the file goes into them unless it has the exact form of an ID, a branch, a
// date or the name of a handoff.
func (v *review) add(format string, a ...any) { v.wrong = append(v.wrong, fmt.Sprintf(format, a...)) }

func (v *review) note(format string, a ...any) { v.notes = append(v.notes, fmt.Sprintf(format, a...)) }

// behind looks for everything in the state that is old, repeated or malformed.
func (r *repo) behind(s *projectState) (*review, error) {
	v := &review{wrong: slices.Clone(s.wrong)}
	today := time.Now().Format(time.DateOnly)
	isDate := func(value string) bool { _, err := time.Parse(time.DateOnly, value); return err == nil }
	if updated := s.now["Updated"]; updated != "" && !isDate(updated) {
		v.add("Updated is not a date like %s", today)
	}
	switch other, err := r.againstMain(); {
	case err != nil:
		return nil, err
	case other == behindMain:
		v.add("%s has a newer version of this file, so the one here is OLD: merge it into this branch before you trust any of this", base.Safe(r.main))
	case other == apart:
		v.add("this file changed here and on %s too, so neither has everything: merge %[1]s into this branch, and leave in it what is true", base.Safe(r.main))
	}

	label := func(table string, n int, row map[string]string) string {
		if id := strings.Trim(row["ID"], "`*"); taskID.FindString(id) == id && id != "" {
			return id
		}
		return fmt.Sprintf("row %d of %s", n+1, table)
	}
	for _, table := range []string{openWork, waiting} {
		seen := map[string]bool{}
		for n, row := range s.rows[table] {
			name := label(table, n, row)
			if strings.Contains(name, " ") {
				v.add("%s: its ID is not one like R-12", name)
			} else if seen[name] {
				v.add("%s is in %q twice: leave the row that is true", name, table)
			}
			seen[name] = true
		}
	}

	if r.main != "" {
		if err := r.measure(s.branches()); err != nil {
			return nil, err
		}
	}
	reads := s.now["Read first"]
	for n, row := range s.rows[openWork] {
		name := label(openWork, n, row)
		branch, ok := branchOf(row)
		if !ok {
			v.add("%s: what is under Branch is not the name of one branch", name)
		} else if branch != "" && r.main != "" && branch != r.mainName {
			if err := r.reviewBranch(v, name, branch); err != nil {
				return nil, err
			}
		}
		if due := row["Due"]; none(due) {
		} else if !isDate(due) {
			v.add("%s: what is under Due is not a date like %s", name, today)
		} else if due < today {
			v.add("%s was due on %s", name, due)
		}
		reads += " " + row["Read"]
	}
	for _, name := range handoffNames(reads) {
		if !accepted(name) {
			v.add("it says to read a handoff whose name relevio does not accept (only letters without accents, digits, '.', '_' and '-'): rename the file")
			continue
		}
		there, err := r.handoffExists(name)
		if err != nil {
			return nil, err
		}
		if !there {
			v.add("it says to read %s, and no branch has that handoff", name)
		}
	}
	return v, r.reviewTaken(v, s)
}

func (r *repo) reviewBranch(v *review, name, branch string) error {
	l := r.lanes[branch]
	switch l.state {
	case gone:
		v.add("%s: there is no branch %s, here or on the remote. If it was merged and deleted, delete the row", name, base.Safe(branch))
		return nil
	case merged:
		// A branch with nothing of its own yet sits on the main line itself; one that
		// was merged hangs from it. A fast-forward looks like the first.
		if v.mainLine == nil {
			line, err := base.Git(r.top, "rev-list", "--first-parent", r.mainID)
			if err != nil {
				return base.Failf("git could not read the history of %s: %v", base.Safe(r.mainName), err)
			}
			v.mainLine = map[string]bool{}
			for _, id := range base.Words(line) {
				v.mainLine[id] = true
			}
		}
		if v.mainLine[l.id] {
			v.note("%s: %s has nothing that is not on %s: not started, or merged. Delete the row if it is done", name, base.Safe(branch), base.Safe(r.mainName))
			return nil
		}
	case open:
		// Several commits squashed into one match none of them, so ask the other way
		// round: would merging it change anything? Older git cannot say, and then the
		// branch counts as open.
		tree, err := base.Git(r.top, "merge-tree", "--write-tree", r.mainID, l.id)
		if err != nil {
			return nil
		}
		if v.mainTree == "" {
			if v.mainTree, err = base.Git(r.top, "rev-parse", r.mainID+"^{tree}"); err != nil {
				return base.Failf("git could not read %s: %v", base.Safe(r.mainName), err)
			}
		}
		if tree != v.mainTree {
			return nil
		}
	}
	v.add("%s: everything in %s is already on %s. If it is done, delete the row", name, base.Safe(branch), base.Safe(r.mainName))
	return nil
}

// accepted says whether a file name is one relevio repeats to an agent.
func accepted(name string) bool {
	return safeName.MatchString(name) && namedFile.FindString(name) == name
}

// handoffNames takes the handoffs out of whatever way a cell names them.
func handoffNames(cell string) []string {
	var names []string
	for _, name := range namedFile.FindAllString(cell, -1) {
		if name = strings.TrimSuffix(name, ".md") + ".md"; !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func (r *repo) handoffExists(name string) (bool, error) {
	if _, err := os.Lstat(r.file(folder + "/" + name)); err == nil {
		return true, nil
	}
	// Most of them are on the main branch, which goes first; the rest in one go.
	ids := []string{}
	if r.mainID != "" {
		ids = append(ids, r.mainID)
	}
	var trees []string
	for _, one := range r.refs {
		ids = append(ids, one.id)
		trees = append(trees, one.id+":"+folder)
	}
	if err := r.objects.load(trees); err != nil {
		return false, err
	}
	for _, id := range ids {
		if blob, err := r.blobAt(id, folder+"/"+name); err != nil || blob != "" {
			return blob != "", err
		}
	}
	return false, nil
}

// How the state here stands against the main branch's.
type standing int

const (
	current    standing = iota // the same, or main has one this branch already went past
	behindMain                 // main went on, and this branch did not
	apart                      // both did
)

// againstMain compares the committed state with the main branch's: a branch cut earlier
// shows an old one, and looks as good as the true one. Contents are compared and not
// commits, because a squash leaves main with a commit this branch does not have and a
// state it had long ago.
func (r *repo) againstMain() (standing, error) {
	head, err := r.objects.commit("HEAD")
	if err != nil || head == "" || r.mainID == "" || head == r.mainID {
		return current, err
	}
	here, err := r.objects.get(head + ":" + stateFile)
	if err != nil {
		return current, err
	}
	there, err := r.objects.get(r.mainID + ":" + stateFile)
	if err != nil || there.id == "" || here.id == "" || here.id == there.id {
		return current, err
	}
	// The plain cases first: only one of the two changed it since they parted.
	if parted, err := base.Git(r.top, "merge-base", head, r.mainID); err == nil {
		then, err := r.objects.get(parted + ":" + stateFile)
		if err != nil {
			return current, err
		}
		switch then.id {
		case here.id:
			return behindMain, nil
		case there.id:
			return current, nil
		}
	}
	past, err := r.versions(head)
	if err != nil || slices.Contains(past, there.id) {
		return current, err
	}
	if past, err = r.versions(r.mainID); err != nil {
		return current, err
	}
	if slices.Contains(past, here.id) {
		return behindMain, nil
	}
	return apart, nil
}

// versions are the contents the state had in the history of a commit.
func (r *repo) versions(commit string) ([]string, error) {
	out, err := log(r.top, commit, "--full-history", "-m", "--no-renames", "--no-abbrev", "--format=", "--raw", "--", ":(top,literal)"+stateFile)
	if err != nil {
		return nil, base.Failf("git could not read the history of %s: %v", stateFile, err)
	}
	var ids []string
	for line := range strings.Lines(out) {
		if f := base.Words(line); len(f) > 3 {
			ids = append(ids, f[3])
		}
	}
	return ids, nil
}

// taken is what the state says it holds already: every handoff the main branch had at
// one commit, and some by name, each with the content it had when it was read.
type taken struct {
	commit string
	names  []named
}

// named is a handoff and the start of the hash of its content, "" in a line written by
// hand or before the hash was kept: then any content counts as read.
type named struct{ name, blob string }

const shortBlob = 12

func newNamed(name, blob string) named { return named{name, blob[:min(shortBlob, len(blob))]} }

func (n named) String() string {
	if n.blob == "" {
		return n.name
	}
	return n.name + "@" + n.blob
}

func (n named) is(p place, id string) bool {
	return n.name == strings.TrimPrefix(p.path, folder+"/") && strings.HasPrefix(id, n.blob)
}

func (s *projectState) taken() taken {
	var t taken
	for n, part := range strings.Split(s.now[takenIn], ",") {
		words := base.Words(part)
		if len(words) == 0 {
			continue
		}
		if n == 0 && isHash(words[0]) {
			t.commit = words[0]
			continue
		}
		name, blob, _ := strings.Cut(words[0], "@")
		if !hexadecimal.MatchString(blob) {
			blob = ""
		}
		for _, name := range handoffNames(name) {
			t.names = append(t.names, named{name, blob})
		}
	}
	return t
}

func (t taken) holds(p place) bool {
	return slices.ContainsFunc(t.names, func(n named) bool { return n.is(p, p.blob) })
}

// notTaken lists the handoffs of this branch and of the main one that are not in the
// state yet. The ones of the session in charge are its own: it writes both.
func (r *repo) notTaken(s *projectState, t taken) ([]place, error) {
	had := map[place]bool{}
	if t.commit != "" {
		list, err := r.handoffsAt(t.commit)
		if err != nil {
			return nil, err
		}
		for _, p := range list {
			had[p] = true
		}
	}
	head, err := r.objects.commit("HEAD")
	if err != nil {
		return nil, err
	}
	var found []place
	for _, id := range []string{head, r.mainID} {
		if id == "" {
			continue
		}
		list, err := r.handoffsAt(id)
		if err != nil {
			return nil, err
		}
		for _, p := range list {
			if !had[p] && !t.holds(p) {
				had[p] = true
				found = append(found, p)
			}
		}
	}
	if err := r.loadBlobs(found); err != nil {
		return nil, err
	}
	var fresh []place
	for _, p := range found {
		content, err := r.read(p)
		if err != nil {
			return nil, err
		}
		if !s.ledBy(content) {
			fresh = append(fresh, p)
		}
	}
	slices.SortStableFunc(fresh, func(a, b place) int { return strings.Compare(a.path, b.path) })
	return fresh, nil
}

// loadBlobs asks git for all of them at once.
func (r *repo) loadBlobs(list []place) error {
	var blobs []string
	for _, p := range list {
		blobs = append(blobs, p.blob)
	}
	return r.objects.load(blobs)
}

// ledBy says whether the header of a handoff names the session in charge. Hosts write
// the Resume line in different ways, but an id always has a digit, and "claude" does not.
func (s *projectState) ledBy(content string) bool {
	return slices.ContainsFunc(base.Words(resumeOf(content)), func(word string) bool {
		return base.SessionID.MatchString(word) && strings.ContainsAny(word, "0123456789") && s.leads(word)
	})
}

// resumeOf is the Resume line of a handoff's header. One further down is quoted from
// somewhere else, and would pass the handoff off as another session's.
func resumeOf(content string) string {
	for _, line := range splitLines(content) {
		if line = strings.TrimSpace(line); line == "" {
			break
		} else if strings.HasPrefix(line, "Resume:") {
			return line
		}
	}
	return ""
}

func (r *repo) reviewTaken(v *review, s *projectState) error {
	if strings.Contains(s.now[takenIn], "<fill in") || s.now[takenIn] == "" {
		return nil
	}
	t := s.taken()
	if t.commit != "" {
		if !r.hasCommit(t.commit) {
			v.add("this clone does not have the commit under %q, so relevio cannot tell which handoffs are new. Fetch the whole history. If nobody has it any more, say up to where they were read: relevio-state.sh taken <a commit of %s>", takenIn, base.Safe(r.main))
			return nil
		}
	}
	fresh, err := r.notTaken(s, t)
	if err != nil {
		return err
	}
	strange := 0
	for n, p := range fresh {
		name := strings.TrimPrefix(p.path, folder+"/")
		switch {
		case !accepted(name):
			strange++
		case n > 0 && fresh[n-1].path == p.path: // said with the one before
		case n+1 < len(fresh) && fresh[n+1].path == p.path:
			v.add("%s is not in the state yet, and it is not the same here and on %s: read both (git show %[2]s:%s), bring here what they left pending and what they decided, and then run relevio-state.sh taken %[1]s", name, base.Safe(r.main), base.Safe(p.path))
		default:
			v.add("%s is not in the state yet: read it, bring here what it left pending and what it decided, and then run relevio-state.sh taken %[1]s", name)
		}
	}
	if strange > 0 {
		v.note("%d handoff(s) have a name relevio does not accept, so they are not named here. Tell the user, and do not open them", strange)
	}
	return nil
}

// unlisted are the items the last handoff of a session left pending that have no row.
func (r *repo) unlisted(v *review, s *projectState, session string) error {
	content, err := r.lastOf(session)
	if err != nil {
		return err
	}
	if content == "" {
		v.add("no handoff in this folder names this session: write it first, then check again")
		return nil
	}
	known := map[string]bool{}
	for _, table := range []string{openWork, waiting} {
		for _, row := range s.rows[table] {
			known[strings.Trim(row["ID"], "`*")] = true
		}
	}
	lines := pendingLines(content)
	if lines == nil {
		v.add("the handoff has no section \"Pending, in order\": write it, with \"None\" if there is nothing")
		return nil
	}
	for n, item := range items(lines) {
		id := taskID.FindString(item)
		if id == "" || !strings.HasPrefix(strings.TrimLeft(item, "`*[ "), id) {
			v.add("item %d of what the handoff left pending does not start with the ID of its row in the state (if there is nothing pending, \"None\" goes alone)", n+1)
		} else if !known[id] {
			v.add("item %d of what the handoff left pending is %s, and the state has no such row", n+1, id)
		}
	}
	return nil
}

// lastOf is the content of the last handoff a session wrote in this folder. A session
// can write several on one day, and then their names do not say which came last.
func (r *repo) lastOf(session string) (string, error) {
	names, _, err := r.localHandoffs()
	if err != nil {
		return "", err
	}
	written := map[string]string{} // by path
	for _, name := range names {
		path := folder + "/" + name
		content, err := r.read(place{path: path})
		if err != nil {
			return "", err
		}
		if base.ResumesSession(resumeOf(content), session) {
			written[path] = content
		}
	}
	if len(written) == 0 {
		return "", nil
	}
	changed, err := changedIn(r.top)
	if err != nil {
		return "", err
	}
	last, when := "", time.Time{}
	for _, c := range changed {
		if written[c.path] == "" {
			continue
		}
		if info, err := os.Stat(r.file(c.path)); err == nil && !info.ModTime().Before(when) {
			last, when = c.path, info.ModTime()
		}
	}
	if last != "" {
		return written[last], nil
	}
	head, err := r.objects.commit("HEAD")
	if err != nil {
		return "", err
	}
	paths := map[string]bool{}
	for path := range written {
		paths[path] = true
	}
	if last, err = r.lastWritten(head, paths); err != nil {
		return "", err
	}
	return written[last], nil
}

// lastWritten is which of some handoffs a commit's history changed last. The ones git
// does not have yet, in a folder it names whole, go by their names.
func (r *repo) lastWritten(commit string, paths map[string]bool) (string, error) {
	if commit != "" && len(paths) > 1 {
		out, err := log(r.top, "--format=", "--name-only", commit, "--", ":(top,literal)"+folder)
		if err != nil {
			return "", base.Failf("git could not say which handoff came last: %v", err)
		}
		for path := range strings.Lines(out) {
			if path = strings.TrimSpace(path); paths[path] {
				return path, nil
			}
		}
	}
	last := ""
	for path := range paths {
		last = max(last, path)
	}
	return last, nil
}

// items are the points of a list, without their numbers and with the lines that go on
// below each. What comes before the first is an introduction, unless there is no list.
func items(lines []string) []string {
	var list []string
	first := 0 // how far in the list begins: a point further in is a step of the one above
	for _, line := range lines {
		mark := point.FindStringSubmatch(line)
		if mark != nil && len(list) == 0 {
			first = len(mark[1])
		}
		if mark != nil && len(mark[1]) < first+2 {
			list = append(list, strings.TrimSpace(checkbox.ReplaceAllString(line[len(mark[0]):], "")))
		} else if len(list) > 0 {
			list[len(list)-1] += "\n" + line
		}
	}
	if len(list) == 0 {
		if text := strings.TrimSpace(strings.Join(lines, "\n")); text != "" {
			list = []string{text}
		}
	}
	return slices.DeleteFunc(list, func(item string) bool { return nothing.MatchString(strings.TrimLeft(item, "`*_ ")) })
}

func runState(out *bufio.Writer, args []string) error {
	const usage = "usage: relevio-state.sh init, or check [--closing <session-id>] [--main <ref>], or taken <handoff>..."
	do := ""
	if len(args) > 0 {
		do, args = args[0], args[1:]
	}
	closing, mainArg := "", ""
	switch do {
	case "-h", "--help":
		return errHelp
	case "check":
		for ; len(args) > 0; args = args[2:] {
			if len(args) < 2 || args[1] == "" {
				return base.Failf("%s", usage)
			}
			switch args[0] {
			case "--closing":
				closing = args[1]
			case "--main":
				mainArg = args[1]
			default:
				return base.Failf("unknown argument: %s (%s)", base.Printable(args[0]), usage)
			}
		}
	case "taken":
		if len(args) == 0 {
			return base.Failf("%s", usage)
		}
	case "init":
		if len(args) > 0 {
			return base.Failf("%s", usage)
		}
	default:
		return base.Failf("%s", usage)
	}
	r, err := openRepo()
	if err != nil {
		return err
	}
	if err := r.loadRefs(); err != nil {
		return err
	}
	if do == "init" {
		return r.initState(out)
	}
	s, err := r.readState()
	if err != nil {
		return err
	}
	if s == nil {
		if r.resolveMain(mainArg) == nil {
			if onMain, err := r.stateOnMain(); err != nil {
				return err
			} else if onMain != "" {
				if closing != "" {
					// The one in charge would have the file: this branch leads nothing.
					fmt.Fprintf(out, "relevio-state: the state is on %s and not in this branch, so there is nothing to change here. What has to change in it goes in your handoff, under \"Pending, in order\".\n", base.Safe(r.mainName))
					return nil
				}
				return base.Failf("the project's state is on %s, and this branch does not have it yet: merge %[1]s into this branch.", base.Safe(r.main))
			}
		}
		return base.Failf("this project has no state of relevio's in %s. If it has to have one: relevio-state.sh init", stateFile)
	}
	if closing != "" && !s.leads(closing) {
		out.WriteString("relevio-state: another session is in charge of the state, so leave the file as it is. What has to change in it goes in your handoff, under \"Pending, in order\".\n")
		return nil
	}
	if err := r.resolveMain(mainArg); err != nil {
		return err
	}
	if do == "taken" {
		return r.takeIn(out, s, args)
	}
	v, err := r.reviewAll(s, closing)
	if err != nil {
		return err
	}
	for _, line := range v.notes {
		out.WriteString("relevio-state: to look at: " + line + "\n")
	}
	if len(v.wrong) > 0 {
		return refusals{stateFile + " is not up to date:\n  - " + strings.Join(v.wrong, "\n  - ")}
	}
	out.WriteString("relevio-state: up to date.\n")
	return nil
}

// reviewAll is behind, and with a session, what its handoff left out of the state.
func (r *repo) reviewAll(s *projectState, session string) (*review, error) {
	v, err := r.behind(s)
	if err != nil || session == "" {
		return v, err
	}
	return v, r.unlisted(v, s, session)
}

// takeIn writes down that some handoffs are in the state now. When nothing of the main
// branch is left out, one commit says it all, and the list of names stays short.
func (r *repo) takeIn(out *bufio.Writer, s *projectState, args []string) error {
	t := s.taken()
	if t.commit != "" && !r.hasCommit(t.commit) && !slices.ContainsFunc(args, hexadecimal.MatchString) {
		// Going on without it would make news again of everything that was read.
		return base.Failf("this clone does not have the commit under %q. Fetch the whole history. If nobody has it any more, say up to where the handoffs were read: relevio-state.sh taken <a commit of %s>", takenIn, base.Safe(r.main))
	}
	for _, arg := range args {
		if hexadecimal.MatchString(arg) {
			if err := r.takeUpTo(&t, arg); err != nil {
				return err
			}
			continue
		}
		names := handoffNames(arg)
		if len(names) != 1 || !accepted(names[0]) {
			return base.Failf("%s is neither the name of a handoff nor a commit", base.Printable(arg))
		}
		copies, err := r.copiesOf(names[0])
		if err != nil {
			return err
		}
		if len(copies) == 0 {
			return base.Failf("no branch has the handoff %s committed", names[0])
		}
		t.names = slices.DeleteFunc(t.names, func(n named) bool { return n.name == names[0] })
		for _, id := range copies {
			t.names = append(t.names, newNamed(names[0], id))
		}
	}
	left, err := r.notTaken(s, t)
	if err != nil {
		return err
	}
	if r.mainID != "" {
		list, err := r.handoffsAt(r.mainID)
		if err != nil {
			return err
		}
		onMain := map[place]bool{}
		for _, p := range list {
			onMain[p] = true
		}
		if !slices.ContainsFunc(left, func(p place) bool { return onMain[p] }) {
			t.commit = r.mainID
			t.names = slices.DeleteFunc(t.names, func(n named) bool {
				return slices.ContainsFunc(list, func(p place) bool { return n.is(p, p.blob) })
			})
		}
	}
	return r.writeTaken(out, s.content, t, len(left))
}

func (r *repo) hasCommit(id string) bool {
	found, err := r.objects.commit(id)
	return err == nil && found != ""
}

// takeUpTo is the way out when the commit written down is gone from the history.
func (r *repo) takeUpTo(t *taken, commit string) error {
	id, err := base.Git(r.top, "rev-parse", "-q", "--verify", commit+"^{commit}")
	if err != nil {
		return base.Failf("this clone has no commit %s", commit)
	}
	if r.mainID == "" {
		return base.Failf("this project has no main branch yet, so there is no commit of it to name")
	}
	if _, err := base.Git(r.top, "merge-base", "--is-ancestor", id, r.mainID); err != nil {
		return base.Failf("the commit %s is not on %s", commit, base.Safe(r.mainName))
	}
	t.commit = id
	return nil
}

// copiesOf are the contents of a handoff here and on the main branch, or, when neither
// has it, on the other branches.
func (r *repo) copiesOf(name string) ([]string, error) {
	head, err := r.objects.commit("HEAD")
	if err != nil {
		return nil, err
	}
	var ids []string
	look := func(commit string) error {
		if commit == "" {
			return nil
		}
		id, err := r.blobAt(commit, folder+"/"+name)
		if id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
		return err
	}
	for _, commit := range []string{head, r.mainID} {
		if err := look(commit); err != nil {
			return nil, err
		}
	}
	if len(ids) > 0 {
		return ids, nil
	}
	for _, one := range r.refs {
		if err := look(one.id); err != nil {
			return nil, err
		}
	}
	if len(ids) > 1 {
		return nil, base.Failf("%s is not the same on every branch that has it, so relevio cannot tell which one you read. Bring what each says to the state, and run this again when one of them is merged", name)
	}
	return ids, nil
}

func (t taken) String() string {
	var parts []string
	if t.commit != "" {
		parts = append(parts, t.commit)
	}
	for _, n := range t.names {
		parts = append(parts, n.String())
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

func (r *repo) writeTaken(out *bufio.Writer, content string, t taken, left int) error {
	if err := r.ownDocs(); err != nil {
		return err
	}
	lines := strings.SplitAfter(content, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, takenIn+":") {
			lines[i] = takenIn + ": " + t.String() + line[len(strings.TrimRight(line, "\r\n")):]
			if err := base.ReplaceWith(r.file(stateFile), 0o644, []byte(strings.Join(lines, ""))); err != nil {
				return base.Failf("%s could not be written: %v", stateFile, err)
			}
			fmt.Fprintf(out, "relevio-state: written down. Handoffs not in the state yet: %d.\n", left)
			return nil
		}
	}
	return base.Failf("%s has no %q line under Now", stateFile, takenIn+":")
}

// ownDocs: through a link, the state would be written outside the project.
func (r *repo) ownDocs() error {
	if info, err := os.Lstat(r.file("docs")); err == nil && !info.IsDir() {
		return base.Failf("docs is not a folder of this project, so relevio does not write in it.")
	}
	return nil
}

// stateOnMain is the main branch's state, for a branch that never had it, or "".
func (r *repo) stateOnMain() (string, error) {
	if r.mainID == "" {
		return "", nil
	}
	got, err := r.objects.get(r.mainID + ":" + stateFile)
	if err != nil || got.kind != "blob" || !isState(string(got.data)) {
		return "", err
	}
	head, err := r.objects.commit("HEAD")
	if err != nil || head == "" {
		return string(got.data), err
	}
	// This branch had it, so it was deleted here: that is how the mode is ended.
	// Another STATE.md, of the project's own, does not count.
	had, err := r.versions(head)
	if err != nil {
		return "", err
	}
	for _, id := range had {
		if strings.Trim(id, "0") == "" {
			continue // the deletion itself
		}
		if old, err := r.objects.get(id); err != nil || isState(string(old.data)) {
			return "", err
		}
	}
	return string(got.data), nil
}

func (r *repo) initState(out *bufio.Writer) error {
	if r.resolveMain("") != nil {
		r.main, r.mainID, r.mainName = "", "", "" // a state can begin without one
	}
	content, there, err := r.stateContent()
	switch {
	case err != nil:
		return err
	case there && isState(content):
		return base.Failf("%s is already there.", stateFile)
	case there:
		return base.Failf("this project has a %s of its own, and relevio does not touch it. To use relevio's, the user has to decide first what happens with that one.", stateFile)
	}
	if err := r.ownDocs(); err != nil {
		return err
	}
	// A branch cut before the project had a state would begin a second one.
	if onMain, err := r.stateOnMain(); err != nil {
		return err
	} else if onMain != "" {
		return base.Failf("the project already has its state, on %s, and this branch does not have it yet: merge %[1]s into this branch.", base.Safe(r.main))
	}
	// Whoever fills it in starts from the handoffs there are: from here on, only the
	// new ones are news.
	t := taken{commit: r.mainID}
	head, err := r.objects.commit("HEAD")
	if err != nil {
		return err
	}
	if head != "" {
		names, err := r.notTaken(&projectState{now: map[string]string{}}, t)
		if err != nil {
			return err
		}
		for _, p := range names {
			if name := strings.TrimPrefix(p.path, folder+"/"); accepted(name) {
				t.names = append(t.names, newNamed(name, p.blob))
			}
		}
	}
	id := "<session-id>"
	if mine := os.Getenv("CLAUDE_CODE_SESSION_ID"); base.SessionID.MatchString(mine) {
		id = mine
	}
	content = strings.NewReplacer("{today}", time.Now().Format(time.DateOnly), "{id}", id, "{taken}", t.String()).Replace(text("state.md"))
	if err := base.ReplaceWith(r.file(stateFile), 0o644, []byte(content)); err != nil {
		return base.Failf("%s could not be written: %v", stateFile, err)
	}
	fmt.Fprintf(out, "relevio-state: wrote %s. Fill it in from what is true now: the user, the last handoffs of each open branch and git. Every open task and every question for the user gets a row; rules of the project stay in its CLAUDE.md or AGENTS.md. Then run: bash \"%s/relevio-state.sh\" check, and commit it.\n", stateFile, base.ScriptsDir())
	return nil
}

// showState shows a new session where the project stands, and where the file fell
// behind.
func (o *opening) showState(s *projectState) error {
	if s == nil {
		return o.showMainState()
	}
	v, err := o.behind(s)
	if err != nil {
		return err
	}
	o.line("\nSTATE")
	last := ""
	if o.head != "" {
		if last, err = log(o.top, "-1", "--format=%cs", o.head, "--", stateFile); err != nil {
			return base.Failf("git could not say when %s changed: %v", stateFile, err)
		}
	}
	if last == "" {
		o.line("  file: %s, not committed yet", stateFile)
	} else {
		o.line("  file: %s, last committed on %s", stateFile, last)
		if slices.ContainsFunc(o.changed, func(c change) bool { return c.path == stateFile }) {
			o.line("  it has changes that nobody committed")
		}
	}
	if err := o.whoLeads(s); err != nil {
		return err
	}
	o.showContent(s.content)
	if len(v.wrong) > 0 {
		o.line("  BEHIND: old, repeated or malformed. The session in charge corrects this before anything else:")
		for _, line := range v.wrong[:min(behindMax, len(v.wrong))] {
			o.line("  - %s", line)
		}
		if more := len(v.wrong) - behindMax; more > 0 {
			o.line("  - ... and %d more: relevio-state.sh check says them all", more)
		}
	}
	for _, line := range v.notes[:min(behindMax, len(v.notes))] {
		o.line("  to look at: %s", line)
	}
	return nil
}

func (o *opening) showContent(content string) {
	shown := strings.TrimSpace(content)
	if len(shown) > stateMax {
		shown = shown[:strings.LastIndexByte(shown[:stateMax], '\n')+1] + "[cut here: the state goes on in the file, read it whole]"
	}
	o.out.WriteString(base.Quoted(shown))
}

// showMainState is for a branch cut before the project had a state: without a word, its
// session would work as if there were none.
func (o *opening) showMainState() error {
	if _, there, err := o.stateContent(); err != nil || there {
		return nil // the project's own file, or one that a notice already names
	}
	content, err := o.stateOnMain()
	if err != nil || content == "" {
		return err
	}
	o.line("\nSTATE")
	o.line("  file: %s, on %s. This branch does not have it yet: merge %[2]s here before you change it", stateFile, base.Safe(o.main))
	o.showContent(content)
	return nil
}

// whoLeads says whether somebody is in charge now. The file goes on naming the last
// one after it closed, and the next session waited for somebody who was not there.
func (o *opening) whoLeads(s *projectState) error {
	me := os.Getenv("CLAUDE_CODE_SESSION_ID")
	if s.leads(me) {
		o.line("  you are the session in charge")
		return nil
	}
	for id := range openSessions(base.ConfigDir()) {
		if s.leads(id) {
			o.line("  the session in charge is open on this computer: it leads, and you do not")
			return nil
		}
	}
	name, wentOn, err := o.handedOff(s)
	switch {
	case err != nil:
		return err
	case name == "":
		o.line("  the session in charge is not open on this computer, and it left no handoff: it may be on another one, or have stopped halfway. Ask the user before you take over")
	case wentOn:
		o.line("  the session in charge wrote a handoff (%s) and is not open on this computer, but it may have gone on: relevio cannot tell. Ask the user before you take over", name)
	default:
		o.line("  the session in charge wrote its handoff (%s) and is not open on this computer: NOBODY LEADS NOW", name)
	}
	return nil
}

// handedOff is the newest handoff of the session in charge, here or on the main branch.
// wentOn is when that does not prove it closed: the state was changed after it, or the
// session is of a host that does not say which ones are open.
func (o *opening) handedOff(s *projectState) (newest string, wentOn bool, err error) {
	at, resume := "", ""
	for n, commit := range []string{o.head, o.mainID} {
		if commit == "" || n > 0 && commit == o.head {
			continue
		}
		list, err := o.handoffsAt(commit)
		if err == nil {
			err = o.loadBlobs(list)
		}
		if err != nil {
			return "", false, err
		}
		resumes, own := map[string]string{}, map[string]bool{}
		for _, p := range list {
			if !accepted(strings.TrimPrefix(p.path, folder+"/")) {
				continue
			}
			content, err := o.read(p)
			if err != nil {
				return "", false, err
			}
			if s.ledBy(content) {
				resumes[p.path], own[p.path] = resumeOf(content), true
			}
		}
		last, err := o.lastWritten(commit, own)
		if err != nil {
			return "", false, err
		}
		// The branch's own goes first, unless the main one has a later day.
		if name := strings.TrimPrefix(last, folder+"/"); last != "" && (newest == "" || name[:10] > newest[:10]) {
			newest, at, resume = name, commit, resumes[last]
		}
	}
	if newest == "" {
		return "", false, nil
	}
	if !strings.HasPrefix(resume, "Resume: claude ") {
		return newest, true, nil
	}
	wrote, err := log(o.top, "-1", "--format=%H", at, "--", ":(top,literal)"+folder+"/"+newest)
	if err != nil || wrote == "" {
		return newest, true, nil
	}
	later, err := log(o.top, "-1", "--format=%H", wrote+".."+at, "--", ":(top,literal)"+stateFile)
	return newest, err != nil || later != "", nil
}
