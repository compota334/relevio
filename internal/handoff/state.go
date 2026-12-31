package handoff

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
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

var nowFields = []string{"Updated", "Project", "Goal", "In charge", "Read first"}

var (
	taskID   = regexp.MustCompile(`\b[A-Z][A-Z0-9]*(?:-[A-Za-z0-9]+)+\b`)
	tableBar = regexp.MustCompile(`^\|[-:| ]+\|$`)
	numbered = regexp.MustCompile(`^[0-9]+[.)] `)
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
func none(cell string) bool { return cell == "" || cell == "-" || strings.EqualFold(cell, "none") }

func parseState(content string) *projectState {
	s := &projectState{content: content, now: map[string]string{}, rows: map[string][]map[string]string{}}
	bad := func(line int, format string, a ...any) {
		s.wrong = append(s.wrong, fmt.Sprintf("line %d: ", line+1)+fmt.Sprintf(format, a...))
	}
	section, header := "", false
	seen := map[string]bool{}
	for i, line := range splitLines(content) {
		line = strings.TrimSpace(line)
		if name, is := strings.CutPrefix(line, "## "); is {
			section, header = strings.TrimSpace(name), false
			if seen[section] {
				bad(i, "the section %q is there twice", base.Printable(section))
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
			if key, value, is := strings.Cut(line, ":"); is && slices.Contains(nowFields, key) {
				if _, twice := s.now[key]; twice {
					bad(i, "%s is there twice", key)
				}
				s.now[key] = strings.TrimSpace(value)
			}
		case columns == nil || !strings.HasPrefix(line, "|"):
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
	content, err := os.ReadFile(r.file(stateFile))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, base.Failf("%s could not be read: %v", stateFile, err)
	}
	if !isState(string(content)) {
		return nil, nil
	}
	return parseState(string(content)), nil
}

// leads says whether the state names a session as the one in charge.
func (s *projectState) leads(session string) bool {
	return session != "" && slices.Contains(base.Words(strings.Map(func(r rune) rune {
		if r == '(' || r == ')' || r == '`' || r == ',' {
			return ' '
		}
		return r
	}, s.now["In charge"])), session)
}

// behind says everything in the state that is old, repeated or malformed.
func (r *repo) behind(s *projectState) ([]string, error) {
	lines := slices.Clone(s.wrong)
	add := func(format string, a ...any) { lines = append(lines, fmt.Sprintf(format, a...)) }
	today := time.Now().Format(time.DateOnly)
	date := func(what, value string) (string, bool) {
		if _, err := time.Parse(time.DateOnly, value); err != nil {
			add("%s: %q is not a date like %s", what, base.Printable(value), today)
			return "", false
		}
		return value, true
	}
	if updated := s.now["Updated"]; updated != "" && !strings.Contains(updated, "<fill in") {
		date("Updated", updated)
	}

	for _, table := range []string{openWork, waiting} {
		seen := map[string]bool{}
		for _, row := range s.rows[table] {
			id := row["ID"]
			switch {
			case taskID.FindString(id) != id || id == "":
				add("%s: %q is not an ID like R-12", table, base.Printable(id))
			case seen[id]:
				add("%s is in %q twice: leave the row that is true", id, table)
			}
			seen[id] = true
		}
	}

	branch := func(row map[string]string) string { return strings.Trim(row["Branch"], "`") }
	var names []string
	for _, row := range s.rows[openWork] {
		if b := branch(row); !none(b) {
			names = append(names, b)
		}
	}
	if r.main != "" {
		if err := r.measure(names); err != nil {
			return nil, err
		}
	}
	reads := []string{s.now["Read first"]}
	for _, row := range s.rows[openWork] {
		id := base.Printable(row["ID"])
		if b := branch(row); !none(b) && r.main != "" && b != r.mainName {
			switch r.lanes[b].state {
			case merged:
				add("%s: everything in %s is already on %s, or nothing was committed there yet. If it is done, delete the row", id, base.Safe(b), base.Safe(r.mainName))
			case gone:
				add("%s: there is no branch %s, here or on the remote. If it was merged and deleted, delete the row", id, base.Safe(b))
			}
		}
		if due := row["Due"]; !none(due) {
			if due, ok := date(id+", Due", due); ok && due < today {
				add("%s was due on %s", id, due)
			}
		}
		reads = append(reads, row["Read"])
	}
	for _, name := range handoffNames(reads) {
		there, err := r.handoffExists(name)
		if err != nil {
			return nil, err
		}
		if !there {
			add("it says to read %s, and no branch has that handoff", base.Printable(name))
		}
	}

	newer, err := r.newerThanState()
	if err != nil {
		return nil, err
	}
	for _, name := range newer {
		add("%s is newer than the state: read it, and bring here what it left pending and what it decided", base.Printable(name))
	}
	return lines, nil
}

// handoffNames takes the files out of cells such as "`a.md`, docs/handoff/b.md".
func handoffNames(cells []string) []string {
	var names []string
	for _, cell := range cells {
		if strings.Contains(cell, "<fill in") {
			continue
		}
		for _, word := range base.Words(strings.NewReplacer(",", " ", "`", " ", ";", " ").Replace(cell)) {
			name := strings.TrimSuffix(strings.TrimPrefix(word, folder+"/"), ".")
			if strings.HasSuffix(name, ".md") && !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

func (r *repo) handoffExists(name string) (bool, error) {
	if strings.ContainsAny(name, "/\\") {
		return false, nil
	}
	if _, err := os.Lstat(r.file(folder + "/" + name)); err == nil {
		return true, nil
	}
	for _, one := range r.refs {
		list, err := r.handoffsAt(one.id)
		if err != nil {
			return false, err
		}
		if slices.ContainsFunc(list, func(p place) bool { return p.path == folder+"/"+name }) {
			return true, nil
		}
	}
	return false, nil
}

// lastChange is the commit that last touched the state on this branch, "" when it is
// not committed yet, and whether this folder holds a newer version of it.
func (r *repo) lastChange() (commit string, edited bool, err error) {
	changed, err := changedIn(r.top)
	if err != nil {
		return "", false, err
	}
	edited = slices.ContainsFunc(changed, func(c change) bool {
		return c.path == stateFile || strings.HasSuffix(c.path, "/") && strings.HasPrefix(stateFile, c.path)
	})
	if _, err := base.Git(r.top, "rev-parse", "-q", "--verify", "HEAD"); err != nil {
		return "", true, nil
	}
	commit, err = log(r.top, "-1", "--format=%H", "HEAD", "--", stateFile)
	if err != nil {
		return "", false, base.Failf("git could not say when %s changed: %v", stateFile, err)
	}
	return commit, edited || commit == "", nil
}

// newerThanState lists the handoffs that reached this branch after the state was last
// written. One that is being edited right now is taken as up to date.
func (r *repo) newerThanState() ([]string, error) {
	commit, edited, err := r.lastChange()
	if err != nil || edited {
		return nil, err
	}
	out, err := base.GitBytes(r.top, nil, "diff", "--name-only", "--diff-filter=AM", "-z", commit, "HEAD", "--", folder+"/")
	if err != nil {
		return nil, base.Failf("git could not list the handoffs newer than %s: %v", stateFile, err)
	}
	var names []string
	for path := range strings.SplitSeq(string(out), "\x00") {
		if name := strings.TrimPrefix(path, folder+"/"); strings.HasSuffix(name, ".md") && name[0] >= '0' && name[0] <= '9' {
			names = append(names, name)
		}
	}
	return names, nil
}

// unlisted are the items a session's handoff left pending that have no row here.
func (r *repo) unlisted(s *projectState, session string) ([]string, error) {
	names, _, err := r.localHandoffs()
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, table := range []string{openWork, waiting} {
		for _, row := range s.rows[table] {
			known[row["ID"]] = true
		}
	}
	var lines []string
	found := false
	for _, name := range names {
		content, err := r.read(place{path: folder + "/" + name})
		if err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(splitLines(content), func(line string) bool { return base.ResumesSession(line, session) }) {
			continue
		}
		found = true
		for _, item := range items(sectionNamed(content, "Pending, in order")) {
			if !slices.ContainsFunc(taskID.FindAllString(item, -1), func(id string) bool { return known[id] }) {
				first, _, _ := strings.Cut(item, "\n")
				lines = append(lines, "pending in the handoff and with no row in the state (each item names the ID of its row): "+base.Printable(first))
			}
		}
	}
	if !found {
		lines = append(lines, "no handoff in this folder names this session: write it first, then check again")
	}
	return lines, nil
}

// items are the numbered points of a section, each with the lines that go on below it.
func items(section []string) []string {
	var list []string
	for _, line := range section {
		if numbered.MatchString(line) || len(list) == 0 {
			list = append(list, line)
		} else {
			list[len(list)-1] += "\n" + line
		}
	}
	return list
}

func runState(out *bufio.Writer, args []string) error {
	const usage = "usage: relevio-state.sh init, or check [--closing <session-id>] [--main <ref>]"
	if len(args) == 0 {
		return base.Failf("%s", usage)
	}
	do, closing, mainArg := args[0], "", ""
	for args = args[1:]; len(args) > 0; args = args[1:] {
		if args[0] == "-h" || args[0] == "--help" {
			return errHelp
		}
		if do != "check" || len(args) < 2 || args[1] == "" {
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
		args = args[1:]
	}
	switch do {
	case "-h", "--help":
		return errHelp
	case "init", "check":
	default:
		return base.Failf("unknown argument: %s (%s)", base.Printable(do), usage)
	}
	r, err := openRepo()
	if err != nil {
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
	lines, err := r.missingAtClose(s, closing, mainArg)
	if err != nil {
		return err
	}
	if len(lines) > 0 {
		return refusals{stateFile + " is not up to date:\n  - " + strings.Join(lines, "\n  - ")}
	}
	out.WriteString("relevio-state: up to date.\n")
	return nil
}

// missingAtClose is behind, and with a session, what its handoff left out of the state.
func (r *repo) missingAtClose(s *projectState, session, mainArg string) ([]string, error) {
	if err := r.loadRefs(); err != nil {
		return nil, err
	}
	if err := r.resolveMain(mainArg); err != nil {
		return nil, err
	}
	lines, err := r.behind(s)
	if err != nil || session == "" {
		return lines, err
	}
	more, err := r.unlisted(s, session)
	return append(lines, more...), err
}

func (r *repo) initState(out *bufio.Writer) error {
	if content, err := os.ReadFile(r.file(stateFile)); err == nil {
		if isState(string(content)) {
			return base.Failf("%s is already there.", stateFile)
		}
		return base.Failf("this project has a %s of its own, and relevio does not touch it. To use relevio's, the user has to decide first what happens with that one.", stateFile)
	} else if !os.IsNotExist(err) {
		return base.Failf("%s could not be read: %v", stateFile, err)
	}
	session := "<fill in: the name of this session> (claude --resume <session-id>)"
	if id := os.Getenv("CLAUDE_CODE_SESSION_ID"); base.SessionID.MatchString(id) {
		session = "<fill in: the name of this session> (claude --resume " + id + ")"
	}
	content := strings.NewReplacer("{today}", time.Now().Format(time.DateOnly), "{session}", session).Replace(text("state.md"))
	if err := base.ReplaceWith(r.file(stateFile), 0o644, []byte(content)); err != nil {
		return base.Failf("%s could not be written: %v", stateFile, err)
	}
	fmt.Fprintf(out, "relevio-state: wrote %s. Fill it in from what is true now: the user, the last handoffs of each open branch and git. Every open task and every question for the user gets a row; rules of the project stay in its CLAUDE.md or AGENTS.md. Then run: bash \"%s/relevio-state.sh\" check, and commit it.\n", stateFile, base.ScriptsDir())
	return nil
}

// showState shows a new session where the project stands, and where the file fell behind.
func (o *opening) showState() error {
	s, err := o.readState()
	if err != nil || s == nil {
		return err
	}
	lines, err := o.behind(s)
	if err != nil {
		return err
	}
	commit, edited, err := o.lastChange()
	if err != nil {
		return err
	}
	o.line("\nSTATE")
	switch {
	case commit == "":
		o.line("  file: %s, not committed yet", stateFile)
	default:
		when, _ := log(o.top, "-1", "--date=short", "--format=%cd", commit)
		since, _ := base.Git(o.top, "rev-list", "--count", commit+"..HEAD")
		n, _ := strconv.Atoi(since)
		o.line("  file: %s, last changed on %s, %d commit(s) ago", stateFile, when, n)
		if edited {
			o.line("  it has changes that nobody committed")
		}
	}
	shown := strings.TrimSpace(s.content)
	if len(shown) > stateMax {
		shown = shown[:strings.LastIndexByte(shown[:stateMax], '\n')+1] + "[cut here: the state goes on in the file, read it whole]"
	}
	o.out.WriteString(base.Quoted(shown))
	if len(lines) > 0 {
		o.line("  BEHIND: old, repeated or malformed. The session in charge corrects this before anything else:")
		for _, line := range lines {
			o.line("  - %s", line)
		}
	}
	return nil
}
