package handoff

import (
	"bufio"
	"fmt"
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
	taskID   = regexp.MustCompile(`\b[A-Z][A-Z0-9]*(?:-[A-Za-z0-9]+)+\b`)
	tableBar = regexp.MustCompile(`^\|[-:| ]+\|$`)
	// point is where an item of a list begins.
	point = regexp.MustCompile(`^ {0,3}(?:[0-9]+[.)]|[-*+])[ \t]+`)
	// nothing is an item that says there is none.
	nothing   = regexp.MustCompile(`(?i)^(none|nothing|ningun[oa]?|nada)([^\pL]|$)`)
	namedFile = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}_[A-Za-z0-9._-]*[A-Za-z0-9]`)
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
				section = ""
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
	b, err := os.ReadFile(r.file(stateFile))
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, base.Failf("%s could not be read: %v", stateFile, err)
	}
	return string(b), true, nil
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
	name = strings.TrimPrefix(strings.Trim(base.Words(cell)[0], "`*,"), "origin/")
	return name, validBranch(name)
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
	newer, err := r.newerOnMain()
	if err != nil {
		return nil, err
	}
	if newer {
		v.add("%s has a newer version of this file, so the one here is OLD: bring it here before you trust any of this", base.Safe(r.mainName))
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
			v.add("%s: what is under Branch cannot be the name of a branch", name)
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
		line, err := base.Git(r.top, "rev-list", "--first-parent", r.mainID)
		if err != nil {
			return base.Failf("git could not read the history of %s: %v", base.Safe(r.mainName), err)
		}
		if slices.Contains(base.Words(line), l.id) {
			v.note("%s: %s has nothing that is not on %s: not started, or merged. Delete the row if it is done", name, base.Safe(branch), base.Safe(r.mainName))
			return nil
		}
	case open:
		// Several commits squashed into one match none of them, so ask the other way
		// round: would merging it change anything? Older git cannot say, and then the
		// branch counts as open.
		tree, err := base.Git(r.top, "merge-tree", "--write-tree", r.mainID, l.id)
		now, err2 := base.Git(r.top, "rev-parse", r.mainID+"^{tree}")
		if err != nil || err2 != nil || tree != now {
			return nil
		}
	}
	v.add("%s: everything in %s is already on %s. If it is done, delete the row", name, base.Safe(branch), base.Safe(r.mainName))
	return nil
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

// newerOnMain says whether the main branch changed the state after this branch last had
// it: a branch cut earlier shows an old one, and looks as good as the true one.
func (r *repo) newerOnMain() (bool, error) {
	if r.mainID == "" {
		return false, nil
	}
	head, err := r.objects.commit("HEAD")
	if err != nil || head == "" || head == r.mainID {
		return false, err
	}
	later, err := log(r.top, "-1", "--format=%H", head+".."+r.mainID, "--", stateFile)
	if err != nil {
		return false, base.Failf("git could not compare %s with %s: %v", stateFile, base.Safe(r.mainName), err)
	}
	if later == "" {
		return false, nil
	}
	here, err := r.objects.get(head + ":" + stateFile)
	if err != nil {
		return false, err
	}
	there, err := r.objects.get(r.mainID + ":" + stateFile)
	return there.id != "" && here.id != there.id, err
}

// taken is what the state says it holds already: every handoff the main branch had at
// one commit, and some by name.
type taken struct {
	commit string
	names  []string
}

func (s *projectState) taken() taken {
	first, _, _ := strings.Cut(s.now[takenIn], ",")
	t := taken{names: handoffNames(s.now[takenIn])}
	if words := base.Words(first); len(words) > 0 && isHash(words[0]) {
		t.commit = words[0]
	}
	return t
}

// notTaken lists the handoffs of this branch and of the main one that are not in the
// state yet. The ones of the session in charge are its own: it writes both.
func (r *repo) notTaken(s *projectState, t taken) ([]string, error) {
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
			if !had[p] && !slices.Contains(t.names, strings.TrimPrefix(p.path, folder+"/")) {
				had[p] = true
				found = append(found, p)
			}
		}
	}
	var names []string
	for _, p := range found {
		content, err := r.read(p)
		if err != nil {
			return nil, err
		}
		own := slices.ContainsFunc(splitLines(content), func(line string) bool {
			id, is := strings.CutPrefix(line, "Resume:")
			words := base.Words(id)
			return is && len(words) > 0 && s.leads(words[len(words)-1])
		})
		if name := strings.TrimPrefix(p.path, folder+"/"); !own && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names, nil
}

func (r *repo) reviewTaken(v *review, s *projectState) error {
	if strings.Contains(s.now[takenIn], "<fill in") || s.now[takenIn] == "" {
		return nil
	}
	t := s.taken()
	if t.commit != "" {
		if _, err := base.Git(r.top, "cat-file", "-e", t.commit+"^{commit}"); err != nil {
			v.add("this clone does not have the commit under %q, so relevio cannot tell which handoffs are new. Fetch the whole history", takenIn)
			return nil
		}
	}
	names, err := r.notTaken(s, t)
	if err != nil {
		return err
	}
	strange := 0
	for _, name := range names {
		if namedFile.FindString(name) != name {
			strange++
			continue
		}
		v.add("%s is not in the state yet: read it, bring here what it left pending and what it decided, and then run relevio-state.sh taken %[1]s", name)
	}
	if strange > 0 {
		v.add("%d handoff(s) have a name relevio does not accept, so they are not named here. Tell the user, and do not open them", strange)
	}
	return nil
}

// unlisted are the items the newest handoff of a session left pending that have no row.
func (r *repo) unlisted(v *review, s *projectState, session string) error {
	names, _, err := r.localHandoffs()
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, table := range []string{openWork, waiting} {
		for _, row := range s.rows[table] {
			known[strings.Trim(row["ID"], "`*")] = true
		}
	}
	slices.Sort(names)
	for _, name := range slices.Backward(names) {
		content, err := r.read(place{path: folder + "/" + name})
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(splitLines(content), func(line string) bool { return base.ResumesSession(line, session) }) {
			continue
		}
		lines := pendingLines(content)
		if lines == nil {
			v.add("the handoff has no section \"Pending, in order\": write it, with \"None\" if there is nothing")
			return nil
		}
		for n, item := range items(lines) {
			id := taskID.FindString(item)
			if id == "" || !strings.HasPrefix(strings.TrimLeft(item, "`*[ "), id) {
				v.add("item %d of what the handoff left pending does not start with the ID of its row in the state", n+1)
			} else if !known[id] {
				v.add("item %d of what the handoff left pending is %s, and the state has no such row", n+1, id)
			}
		}
		return nil
	}
	v.add("no handoff in this folder names this session: write it first, then check again")
	return nil
}

// items are the points of a list, without their numbers and with the lines that go on
// below each. What comes before the first is an introduction, unless there is no list.
func items(lines []string) []string {
	var list []string
	for _, line := range lines {
		if mark := point.FindString(line); mark != "" {
			list = append(list, strings.TrimSpace(line[len(mark):]))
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
	for _, arg := range args {
		names := handoffNames(arg)
		if len(names) != 1 {
			return base.Failf("%s is not the name of a handoff", base.Printable(arg))
		}
		if there, err := r.handoffExists(names[0]); err != nil {
			return err
		} else if !there {
			return base.Failf("no branch has the handoff %s", names[0])
		}
		if !slices.Contains(t.names, names[0]) {
			t.names = append(t.names, names[0])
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
		onMain := map[string]bool{}
		for _, p := range list {
			onMain[strings.TrimPrefix(p.path, folder+"/")] = true
		}
		if !slices.ContainsFunc(left, func(name string) bool { return onMain[name] }) {
			t.commit = r.mainID
			t.names = slices.DeleteFunc(t.names, func(name string) bool { return onMain[name] })
		}
	}
	return r.writeTaken(out, s.content, t, len(left))
}

func (t taken) String() string {
	parts := t.names
	if t.commit != "" {
		parts = append([]string{t.commit}, parts...)
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

func (r *repo) writeTaken(out *bufio.Writer, content string, t taken, left int) error {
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

func (r *repo) initState(out *bufio.Writer) error {
	content, there, err := r.stateContent()
	switch {
	case err != nil:
		return err
	case there && isState(content):
		return base.Failf("%s is already there.", stateFile)
	case there:
		return base.Failf("this project has a %s of its own, and relevio does not touch it. To use relevio's, the user has to decide first what happens with that one.", stateFile)
	}
	if info, err := os.Lstat(r.file("docs")); err == nil && !info.IsDir() {
		return base.Failf("docs is not a folder of this project, so relevio does not write in it.")
	}
	// Whoever fills it in starts from the handoffs there are: from here on, only the
	// new ones are news.
	t := taken{}
	if r.resolveMain("") == nil {
		t.commit = r.mainID
	}
	head, err := r.objects.commit("HEAD")
	if err != nil {
		return err
	}
	if head != "" {
		names, err := r.notTaken(&projectState{now: map[string]string{}}, t)
		if err != nil {
			return err
		}
		t.names = slices.DeleteFunc(names, func(name string) bool { return namedFile.FindString(name) != name })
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
		return nil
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
	shown := strings.TrimSpace(s.content)
	if len(shown) > stateMax {
		shown = shown[:strings.LastIndexByte(shown[:stateMax], '\n')+1] + "[cut here: the state goes on in the file, read it whole]"
	}
	o.out.WriteString(base.Quoted(shown))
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
