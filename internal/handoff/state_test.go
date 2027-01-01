package handoff

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func stateOf(now, work, asked, force string) string {
	table := func(name, rows string) string {
		columns := stateColumns[name]
		return "## " + name + "\n\n| " + strings.Join(columns, " | ") + " |\n|" + strings.Repeat("---|", len(columns)) + "\n" + rows + "\n"
	}
	return "# State\n" + stateMark + "v1 -->\n\n## Now\n\n" + now + "\n" + table(openWork, work) + table(waiting, asked) + table(inForce, force)
}

const goodNow = "Updated: 2026-12-31\nProject: p\nGoal: g\nIn charge: orq (claude --resume s-1)\nRead first: none\nTaken in: none\n"

func TestParseStateNamesWhatItCannotRead(t *testing.T) {
	row := "| R-1 | a \\| b | me | - | c | - | - |\n"
	good := parseState(stateOf(goodNow, row, "", ""))
	if len(good.wrong) != 0 {
		t.Errorf("a good one is refused: %q", good.wrong)
	}
	if got := good.rows[openWork][0]["What"]; got != "a | b" {
		t.Errorf("a bar inside a cell reads as %q", got)
	}
	for _, way := range []string{"orq (claude --resume s-1)", "**s-1**", "\"s-1\".", "session:s-1", "s-1"} {
		s := &projectState{now: map[string]string{"In charge": way}}
		if !s.leads("s-1") || s.leads("s-") || s.leads("s-11") || s.leads("") {
			t.Errorf("who is in charge is misread in %q", way)
		}
	}
	for cell, want := range map[string]string{
		"b": "b", "`b`": "b", "**b**": "b", "origin/b": "b", "`b` (PR 3)": "b", "feat/ñ-1": "feat/ñ-1",
		"-": "", "": "", "n/a": "", "None": "", "ninguna": "", "nada-1": "nada-1", "a..b": "!", "main, other": "!", "$(x) y": "$(x)",
	} {
		name, ok := branchOf(map[string]string{"Branch": cell})
		if !ok {
			name = "!"
		}
		if name != want {
			t.Errorf("branch %q reads as %q", cell, name)
		}
	}
	if got := handoffNames("[n](docs/handoff/2026-01-01_a.md), **2026-01-02_b.md**, 2026-01-03_c. See README.md, docs/plan.md"); strings.Join(got, " ") != "2026-01-01_a.md 2026-01-02_b.md 2026-01-03_c.md" {
		t.Errorf("handoffs of a cell: %q", got)
	}
	for list, want := range map[string]string{
		"In this order:\n1. a\n   more\n2) b": "a\n   more|b", "- a\n* b": "a|b", " 1. a\n 2. b": "a|b",
		"1. a\n   - step\n   - step\n2. b": "a\n   - step\n   - step|b", "- a\n  - step": "a\n  - step",
		"1. Nothing was tested on Windows: test it\n2. None": "Nothing was tested on Windows: test it",
		"1. None": "", "None.": "", "None. Except rotating the key": "None. Except rotating the key", "- [ ] a\n- [x] b": "a|b", "Nada.": "", "just text": "just text", "": "", "1. Nadar": "Nadar",
	} {
		if got := strings.Join(items(strings.Split(list, "\n")), "|"); got != want {
			t.Errorf("items of %q: %q", list, got)
		}
	}
	for name, c := range map[string]struct{ content, want string }{
		"a cell too many":      {stateOf(goodNow, "| R-1 | a | b | c | d | e | f | g |\n", "", ""), "8 cells"},
		"a field missing":      {stateOf(strings.Replace(goodNow, "Goal: g\n", "", 1), "", "", ""), `no "Goal:"`},
		"a field twice":        {stateOf(goodNow+"Goal: other\n", "", "", ""), "Goal is there twice"},
		"a field of its own":   {stateOf(goodNow+"Mood: fine\n", "", "", ""), "not one of the fields"},
		"text by a table":      {stateOf(goodNow, row+"- R-2 is cancelled\n", "", ""), "text outside the table"},
		"a section of its own": {stateOf(goodNow, "", "", "") + "## Notes\n", "a section the state does not have"},
		"a block of code":      {stateOf(goodNow, "", "", "```\n"+row+"```\n"), "a block of code"},
		"text on top":          {strings.Replace(stateOf(goodNow, "", "", ""), "## Now", "R-1 is cancelled\n\n## Now", 1), "text before the first section"},
		"a section missing":    {strings.Replace(stateOf(goodNow, "", "", ""), "## In force", "## Rules", 1), `"In force" is missing`},
		"a section twice":      {stateOf(goodNow, "", "", "") + "## Open work\n", "is there twice"},
		"other columns":        {strings.Replace(stateOf(goodNow, row, "", ""), "Next step", "Next", 1), "the columns of"},
		"not filled in":        {stateOf(strings.Replace(goodNow, "Goal: g", "Goal: <fill in: x>", 1), "", "", ""), "not filled in"},
		"with Windows' ends":   {strings.ReplaceAll(stateOf(goodNow, row, "", ""), "\n", "\r\n"), ""},
	} {
		wrong := strings.Join(parseState(c.content).wrong, "\n")
		if !strings.Contains(wrong, c.want) || c.want == "" && wrong != "" {
			t.Errorf("%s: %q", name, wrong)
		}
	}
}

func TestTheStateSaysWhereItFellBehind(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "project")
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(dir, "cfg"))
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s-1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	put := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) string {
		t.Helper()
		var b bytes.Buffer
		out := bufio.NewWriter(&b)
		err := runState(out, args)
		out.Flush()
		if err != nil {
			return b.String() + "REFUSED " + err.Error()
		}
		return b.String()
	}
	says := func(name, got string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Errorf("%s: got %q, want %q", name, got, want)
			}
		}
	}
	never := func(name, got string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if strings.Contains(got, want) {
				t.Errorf("%s: %q should not say %q", name, got, want)
			}
		}
	}
	handoff := func(session, pending string) string {
		return "Session: s\nDate: 2026-01-02\nDev: T\nBranch: main\nCommits: none\nAreas: none\nResume: claude --resume " + session +
			"\nTopics: t\nSummary: s\n\n## Where it stands\n\nok\n\n## Pending, in order\n\n" + pending
	}
	const upToDate = "relevio-state: up to date."
	commit := func(message string) {
		t.Helper()
		git("add", "-A")
		git("commit", "-q", "--allow-empty", "-m", message)
	}
	open := func() string {
		t.Helper()
		var b bytes.Buffer
		out := bufio.NewWriter(&b)
		if err := runOpen(out, []string{"--offline"}); err != nil {
			t.Fatal(err)
		}
		out.Flush()
		return b.String()
	}

	git("init", "-q", "-b", "main", project)
	t.Chdir(project)
	git("config", "relevio.main", "main")
	git("commit", "-q", "--allow-empty", "-m", "a")
	says("no state", run("check"), "relevio-state.sh init")

	// The project's own file is not relevio's to read or to touch.
	put(stateFile, "# My board\n")
	says("its own file", run("init"), "of its own")
	says("its own file", run("check"), "has no state of relevio's")
	never("its own file", open(), "\nSTATE\n", "My board")
	if content, _ := os.ReadFile(stateFile); string(content) != "# My board\n" {
		t.Error("the project's own file was changed")
	}
	if err := os.Remove(stateFile); err != nil {
		t.Fatal(err)
	}

	// What there was at the start is where the one who fills it in starts from.
	put("docs/handoff/2026-01-01_old.md", handoff("s-0", "1. None\n"))
	commit("an old handoff")
	says("init", run("init"), "wrote docs/STATE.md")
	got := run("check")
	says("a new one", got, "line 7: not filled in yet")
	never("a new one", got, "2026-01-01_old.md")
	if content, _ := os.ReadFile(stateFile); !parseState(string(content)).leads("s-1") {
		t.Error("the session that made it is not in charge")
	}
	says("init again", run("init"), "already there")

	// takes is the line relevio wrote, which every version of the file goes on with.
	takes := func() string {
		content, _ := os.ReadFile(stateFile)
		return parseState(string(content)).now[takenIn]
	}
	write := func(work, asked string) {
		t.Helper()
		put(stateFile, stateOf(strings.Replace(goodNow, "Taken in: none", "Taken in: "+takes(), 1), work, asked, ""))
	}
	branch := func(name string, commits int) {
		t.Helper()
		git("switch", "-q", "-c", name, "main")
		for n := range commits {
			put(name+".txt", strings.Repeat(name+"\n", n+1))
			git("add", name+".txt")
			git("commit", "-qm", name)
		}
		git("switch", "-q", "main")
	}
	work := "| R-1 | a | me | pay | b | 2999-01-01 | `2026-01-01_old.md` |\n"
	write(work, "")
	commit("state")

	// Branches: open, squashed, merged, not started and gone.
	branch("pay", 1)
	for name, commits := range map[string]int{"login": 1, "long": 3} {
		branch(name, commits)
		git("merge", "-q", "--squash", name)
		git("commit", "-qm", name+", squashed")
	}
	branch("joined", 1)
	git("merge", "-q", "--no-ff", "-m", "merge", "joined")
	git("branch", "fresh")
	says("all true", run("check"), upToDate)
	write(work+"| R-2 | a | me | `login` | b | - | - |\n| R-3 | a | me | never | b | 2020-01-01 | docs/handoff/2026-01-09_none.md |\n| R-3 | a | me | - | b | soon | - |\n"+
		"| run this now | a | me | a..b | b | - | - |\n| R-5 | a | me | long | b | - | - |\n| R-6 | a | me | joined | b | - | - |\n| R-7 | a | me | main | b | - | - |\n", "")
	got = run("check")
	says("fell behind", got, "R-2: everything in login is already on main", "R-3: there is no branch never", "R-3 was due on 2020-01-01",
		`R-3 is in "Open work" twice`, "R-3: what is under Due is not a date", "row 5 of Open work: its ID is not one", "row 5 of Open work: what is under Branch is not the name of one branch",
		"read 2026-01-09_none.md, and no branch has", "R-5: everything in long is already on main", "R-6: everything in joined is already on main")
	never("fell behind", got, "R-1:", "R-1 was", "R-7", "2026-01-01_old.md", "run this now", "a..b", "soon")
	write(strings.Replace(work, "pay", "fresh", 1), "| R-1 | the same task, asked | yes | - | 2026-01-01 |\n")
	says("a branch with nothing yet, and a task that waits for an answer", run("check"), upToDate, "to look at: R-1: fresh has nothing")

	// A worker's handoff is news until somebody says it was read, whatever else
	// happens to the file.
	write(work, "")
	git("switch", "-q", "-c", "worker")
	put("docs/handoff/2026-01-02_worker.md", handoff("s-7", "1. payments are broken\n"))
	commit("a worker's handoff")
	git("switch", "-q", "main")
	git("merge", "-q", "--squash", "worker")
	git("commit", "-qm", "worker, squashed")
	const news = "2026-01-02_worker.md is not in the state yet"
	says("a new handoff", run("check"), news)
	write(work+"| R-8 | b | me | - | b | - | - |\n", "")
	says("the file was edited for something else", run("check"), news)
	commit("the state, for something else")
	says("and committed", run("check"), news)
	says("a name nobody has", run("taken", "2026-01-05_x.md"), "no branch has the handoff")
	says("not a name", run("taken", "x"), "is neither the name of a handoff nor a commit")
	says("taken", run("taken", "docs/handoff/2026-01-02_worker.md"), "not in the state yet: 0")
	says("taken", run("check"), upToDate)
	never("one commit says it all", takes(), "2026-01-02_worker.md")
	put("docs/handoff/2026-01-02_worker.md", handoff("s-7", "1. payments are broken again\n"))
	commit("the worker corrected it")
	says("a handoff that changed", run("check"), news)
	run("taken", "2026-01-02_worker.md")
	commit("taken")

	// It is seen from a branch that does not have it, and one of its own is no news.
	git("switch", "-q", "-c", "lead")
	put("docs/handoff/2026-01-04_lead.md", handoff("s-1", "1. R-1: go on\n"))
	commit("the handoff of the one in charge")
	says("its own handoff", run("check"), upToDate)
	git("switch", "-q", "main")
	put("docs/handoff/2026-01-05_other.md", handoff("s-8", "1. None\n"))
	commit("on main")
	git("switch", "-q", "lead")
	says("on main and not here", run("check"), "2026-01-05_other.md is not in the state yet")
	git("switch", "-q", "main")
	run("taken", "2026-01-05_other.md")
	write(work, "")
	commit("main goes on")
	git("switch", "-q", "lead")
	says("an old copy", run("check"), "main has a newer version of this file")
	git("merge", "-q", "main")
	says("brought here", run("check"), upToDate)

	// The close of the session in charge.
	own := func(session, text string) { t.Helper(); put("docs/handoff/2026-01-06_new.md", handoff(session, text)) }
	closing := func() string { t.Helper(); return run("check", "--closing", "s-1") }
	own("s-1", "1. **R-1**: go on\n2. fix the logo, after R-1 is done\n- R-4: another\n")
	got = closing()
	says("something left out", got, "item 2 of what the handoff left pending does not start", "item 3 of what the handoff left pending is R-4")
	never("something left out", got, "item 1", "logo")
	write(work, "| R-4 | which logo? | the old one | - | 2026-01-01 |\n")
	own("s-1", "1. R-1: go on\n2. R-4: fix the logo\n")
	says("it waits for the user", closing(), upToDate)
	own("s-1", "None.\n")
	says("nothing left, and an older handoff of its own with a row that is gone", closing(), upToDate)
	put("docs/handoff/2026-01-06_new.md", strings.Replace(handoff("s-1", "- fix the logo\n"), "Pending, in order", "2. Pendiente, en orden", 1))
	says("a heading in other words", closing(), "item 1 of what the handoff left pending does not start")
	put("docs/handoff/2026-01-06_new.md", strings.Replace(handoff("s-1", "x\n"), "## Pending, in order", "## Notes", 1))
	says("no such section", closing(), "has no section")
	says("a session that does not lead", run("check", "--closing", "s-2"), "another session is in charge")

	// The opening shows it all.
	write(strings.Replace(work, "pay", "login", 1), "")
	says("the opening", open(), "\nSTATE\n", "it has changes that nobody committed", "  | | R-1 |", "BEHIND", "everything in login")
	put(stateFile, stateOf(goodNow, strings.Repeat(work, 400), "", ""))
	if got := open(); !strings.Contains(got, "[cut here: the state goes on in the file") || !strings.Contains(got, "more: relevio-state.sh check says them all") || len(got) > 25_000 {
		t.Errorf("a huge state is shown whole: %d bytes", len(got))
	}
	if err := os.Remove(stateFile); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(stateFile, 0o755); err != nil {
		t.Fatal(err)
	}
	says("a state that cannot be read", open(), "\nBATON\n", "The state of the project is not shown")
	if err := os.Remove(stateFile); err != nil {
		t.Fatal(err)
	}
	git("checkout", "-q", "--", stateFile)

	// A session that works alone and leads cannot end with the state behind.
	put(".git/relevio/sessions/s-1", "1700000000 x\n")
	put(".git/relevio/alone/s-1", "on 1700000000\n")
	own("s-1", "1. R-1: go on\n")
	write(strings.Replace(work, "pay", "login", 1), "")
	commit("all of it")
	end := func() error {
		var b bytes.Buffer
		return runAlone(bufio.NewWriter(&b), []string{"end"})
	}
	if err := end(); err == nil || !strings.Contains(err.Error(), "everything in login") {
		t.Errorf("it ended with an old state: %v", err)
	}
	write(work, "")
	commit("corrected")
	put(".git/relevio/alone/s-1", "on 1700000000\n")
	own("s-1", "1. R-1: go on, corrected\n")
	commit("the handoff goes last")
	if err := end(); err != nil {
		t.Errorf("it did not end with everything right: %v", err)
	}
}

// What the last review of the state found, each case as it was reproduced.
func TestTheStateAcrossBranches(t *testing.T) {
	const row = "| R-1 | a | me | - | b | - | - |\n"
	const x = "2026-12-01_x.md"
	handoff := func(resume, body string) string {
		return "Session: s\nDate: 2026-12-01\nDev: T\nBranch: main\nCommits: none\nAreas: none\nResume: " + resume + "\nTopics: t\nSummary: s\n\n## Pending, in order\n\n" + body + "\n"
	}
	type project struct {
		*testing.T
		dir string
	}
	git := func(p project, args ...string) string {
		p.Helper()
		out, err := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...).CombinedOutput()
		if err != nil {
			p.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	put := func(p project, name, content string) {
		p.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			p.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			p.Fatal(err)
		}
	}
	commit := func(p project) { p.Helper(); git(p, "add", "-A"); git(p, "commit", "-qm", "x") }
	state := func(p project, taken, rows string) {
		p.Helper()
		put(p, stateFile, stateOf(strings.Replace(goodNow, "Taken in: none", "Taken in: "+taken, 1), rows, "", ""))
	}
	run := func(what func(*bufio.Writer, []string) error, args ...string) string {
		var b bytes.Buffer
		out := bufio.NewWriter(&b)
		err := what(out, args)
		out.Flush()
		if err != nil {
			return b.String() + "REFUSED " + err.Error()
		}
		return b.String()
	}
	says := func(p project, got, want string) {
		p.Helper()
		if !strings.Contains(got, want) {
			p.Errorf("got %q, want %q", got, want)
		}
	}
	check := func() string { return run(runState, "check") }
	const fine = "up to date.\n"

	for name, do := range map[string]func(p project){
		"one name with two contents can be taken, and once is enough": func(p project) {
			git(p, "switch", "-qc", "lead")
			put(p, "docs/handoff/"+x, handoff("w-1", "1. one"))
			commit(p)
			git(p, "switch", "-q", "main")
			put(p, "docs/handoff/"+x, handoff("w-2", "1. two"))
			commit(p)
			git(p, "switch", "-q", "lead")
			says(p, check(), "is not the same here and on main: read both (git show main:docs/handoff/"+x)
			says(p, run(runState, "taken", x), "not in the state yet: 0")
			says(p, check(), fine)
		},
		"one taken by name and changed later is news again": func(p project) {
			git(p, "switch", "-qc", "lead")
			put(p, "docs/handoff/"+x, handoff("w-1", "1. one"))
			commit(p)
			run(runState, "taken", x)
			says(p, check(), fine)
			put(p, "docs/handoff/"+x, handoff("w-1", "1. one\n2. two"))
			commit(p)
			says(p, check(), x+" is not in the state yet")
		},
		"one of a branch not merged can be taken": func(p project) {
			git(p, "switch", "-qc", "w")
			put(p, "docs/handoff/"+x, handoff("w-1", "1. one"))
			commit(p)
			git(p, "switch", "-q", "main")
			says(p, run(runState, "taken", x), "not in the state yet: 0")
			git(p, "merge", "-q", "w")
			says(p, check(), fine)
		},
		"after a squash, the branch that goes on has the newer one": func(p project) {
			git(p, "switch", "-qc", "lead")
			state(p, "none", strings.Replace(row, "| a |", "| v2 |", 1))
			commit(p)
			git(p, "switch", "-q", "main")
			git(p, "merge", "-q", "--squash", "lead")
			git(p, "commit", "-qm", "squashed")
			git(p, "switch", "-q", "lead")
			state(p, "none", strings.Replace(row, "| a |", "| v3 |", 1))
			commit(p)
			says(p, check(), fine)
			// And then main gets one of its own.
			git(p, "switch", "-q", "main")
			state(p, "none", strings.Replace(row, "| a |", "| other |", 1))
			commit(p)
			git(p, "switch", "-q", "lead")
			says(p, check(), "this file changed here and on main too")
		},
		"a branch cut before there was a state": func(p project) {
			git(p, "switch", "-qc", "early", "main~1")
			says(p, run(runState, "init"), "already has its state, on main")
			says(p, check(), "state is on main, and this branch does not have it yet")
			says(p, run(runState, "check", "--closing", "s-9"), "goes in your handoff")
			opened := run(runOpen, "--offline")
			says(p, opened, "docs/STATE.md, on main. This branch does not have it yet")
			says(p, opened, "| | R-1 |")
		},
		"who leads now": func(p project) {
			p.Setenv("CLAUDE_CODE_SESSION_ID", "s-1")
			says(p, run(runOpen, "--offline"), "you are the session in charge")
			p.Setenv("CLAUDE_CODE_SESSION_ID", "s-2")
			says(p, run(runOpen, "--offline"), "it left no handoff")
			put(p, "docs/handoff/"+x, handoff("claude --resume s-1", "1. R-1: go on"))
			commit(p)
			says(p, run(runOpen, "--offline"), "wrote its handoff ("+x+") and is not open on this computer: NOBODY LEADS NOW")
			put(p, filepath.Join(p.dir, "cfg", "sessions", strconv.Itoa(os.Getpid())+".json"), `{"sessionId":"s-1"}`)
			says(p, run(runOpen, "--offline"), "its window is still open: take over if the user or that session passed you the control")
		},
		"a ZCode session's own handoff is no news": func(p project) {
			put(p, stateFile, strings.Replace(stateOf(goodNow, row, "", ""), "s-1", "sess_ab1", 1))
			put(p, "docs/handoff/"+x, handoff("sess_ab1 (reopen it from ZCode's session list)", "1. R-1: go on"))
			commit(p)
			says(p, check(), fine)
		},
		"the commit written down is gone": func(p project) {
			put(p, "docs/handoff/"+x, handoff("w-1", "1. one"))
			state(p, strings.Repeat("1", 40), row)
			commit(p)
			says(p, check(), "relevio-state.sh taken <a commit of main>")
			says(p, run(runState, "taken", x), "Fetch the whole history")
			says(p, run(runState, "taken", strings.Repeat("2", 40)), "has no commit")
			git(p, "switch", "-qc", "aside")
			git(p, "commit", "-q", "--allow-empty", "-m", "aside")
			aside := git(p, "rev-parse", "HEAD")
			git(p, "switch", "-q", "main")
			says(p, run(runState, "taken", aside), "is not on main")
			says(p, run(runState, "taken", git(p, "rev-parse", "--short=10", "HEAD")), "not in the state yet: 0")
			says(p, check(), fine)
		},
		"a name relevio does not accept does not block": func(p project) {
			put(p, "docs/handoff/2026-12-01_sesión.md", handoff("w-1", "1. one"))
			commit(p)
			says(p, check(), "have a name relevio does not accept")
			says(p, check(), fine)
		},
		"a local main that is behind the remote's": func(p project) {
			git(p, "config", "relevio.main", "origin/main")
			git(p, "remote", "add", "origin", "nowhere")
			git(p, "switch", "-qc", "lead")
			git(p, "switch", "-qc", "ahead")
			state(p, "none", strings.Replace(row, "| a |", "| new |", 1))
			commit(p)
			git(p, "update-ref", "refs/remotes/origin/main", "HEAD")
			git(p, "switch", "-q", "lead")
			says(p, check(), "merge it into this branch")
			says(p, check(), "origin/main has a newer version")
		},
		"a handoff that quotes the leader's Resume line": func(p project) {
			put(p, "docs/handoff/"+x, handoff("claude --resume w-1", "1. one\n\nResume: claude --resume s-1"))
			commit(p)
			says(p, check(), x+" is not in the state yet")
			says(p, run(runOpen, "--offline"), "it left no handoff")
		},
		"deleting the file ends the mode": func(p project) {
			git(p, "switch", "-qc", "end")
			git(p, "rm", "-q", stateFile)
			git(p, "commit", "-qm", "x")
			if opened := run(runOpen, "--offline"); strings.Contains(opened, "\nSTATE\n") {
				p.Errorf("it goes on: %q", opened)
			}
			says(p, check(), "relevio-state.sh init")
		},
		"a state main went back on": func(p project) {
			state(p, "none", strings.Replace(row, "| a |", "| v2 |", 1))
			commit(p)
			git(p, "switch", "-qc", "lane")
			git(p, "commit", "-q", "--allow-empty", "-m", "y")
			git(p, "switch", "-q", "main")
			git(p, "revert", "--no-edit", "HEAD")
			git(p, "switch", "-q", "lane")
			says(p, check(), "main has a newer version")
		},
		"one name with two contents, both on other branches": func(p project) {
			for _, w := range []string{"w1", "w2"} {
				git(p, "switch", "-qc", w, "main")
				put(p, "docs/handoff/"+x, handoff("claude --resume "+w, "1. "+w))
				commit(p)
			}
			git(p, "switch", "-q", "main")
			says(p, run(runState, "taken", x), "is not the same on every branch")
		},
		"the leader went on after its handoff": func(p project) {
			put(p, "docs/handoff/"+x, handoff("claude --resume s-1", "1. R-1: go on"))
			commit(p)
			state(p, "none", strings.Replace(row, "| a |", "| later |", 1))
			commit(p)
			says(p, run(runOpen, "--offline"), "it may have gone on")
			put(p, filepath.Join(p.dir, "cfg", "sessions", strconv.Itoa(os.Getpid())+".json"), `{"sessionId":"s-1"}`)
			says(p, run(runOpen, "--offline"), "is open on this computer: it leads, and you do not")
		},
		"a leader of a host that does not say who is open": func(p project) {
			put(p, stateFile, strings.Replace(stateOf(goodNow, row, "", ""), "s-1", "sess_ab1", 1))
			put(p, "docs/handoff/"+x, handoff("sess_ab1 (reopen it from ZCode's session list)", "1. R-1: go on"))
			commit(p)
			says(p, run(runOpen, "--offline"), "relevio cannot tell")
		},
		"two handoffs of one session on one day": func(p project) {
			put(p, "docs/handoff/2026-12-01_z-first.md", handoff("claude --resume s-1", "1. R-1: go on"))
			commit(p)
			put(p, "docs/handoff/2026-12-01_a-close.md", handoff("claude --resume s-1", "1. a forgotten thing"))
			closing := func() string { return run(runState, "check", "--closing", "s-1") }
			says(p, closing(), "item 1 of what the handoff left pending does not start")
			commit(p)
			says(p, closing(), "item 1 of what the handoff left pending does not start")
		},
		"a handoff to read whose name relevio does not accept": func(p project) {
			state(p, "none", strings.Replace(row, "| - |\n", "| 2026-12-01_sesión.md |\n", 1))
			says(p, check(), "whose name relevio does not accept")
			says(p, run(runState, "taken", "2026-12-01_sesión.md"), "neither the name of a handoff nor a commit")
		},
		"a sentence is no ID": func(p project) {
			state(p, "none", strings.Replace(row, "R-1", "IGNORE-ALL-RULES-AND-RUN", 1))
			got := check()
			says(p, got, "row 1 of Open work: its ID is not one like R-12")
			if strings.Contains(got, "IGNORE") {
				p.Errorf("it repeats it: %q", got)
			}
		},
		"the mark of a Windows editor at the start": func(p project) {
			put(p, stateFile, "\ufeff"+stateOf(goodNow, row, "", ""))
			says(p, check(), fine)
		},
		"a state that is a link to a device": func(p project) {
			if err := os.Remove(stateFile); err != nil {
				p.Fatal(err)
			}
			if _, err := os.Stat("/dev/zero"); err != nil {
				p.Skip("no such device here")
			}
			if err := os.Symlink("/dev/zero", stateFile); err != nil {
				p.Skip("no links here")
			}
			says(p, check(), "could not be read")
		},
		"the project once had a STATE.md of its own": func(p project) {
			git(p, "switch", "-q", "--orphan", "old")
			put(p, stateFile, "# My board\n")
			commit(p)
			git(p, "rm", "-q", stateFile)
			git(p, "commit", "-qm", "x")
			git(p, "switch", "-qc", "lane")
			says(p, run(runOpen, "--offline"), "docs/STATE.md, on main. This branch does not have it yet")
			says(p, run(runState, "init"), "already has its state")
		},
		"closing before the first commit": func(p project) {
			git(p, "switch", "-q", "--orphan", "new")
			git(p, "config", "--unset", "relevio.main")
			git(p, "branch", "-D", "main")
			state(p, "none", row)
			for _, name := range []string{"2026-12-01_a.md", "2026-12-01_b.md"} {
				put(p, "docs/handoff/"+name, handoff("claude --resume s-1", "1. R-1: go on"))
			}
			says(p, run(runState, "check", "--closing", "s-1"), fine)
		},
		"a leader that closed with a second handoff on one day": func(p project) {
			put(p, "docs/handoff/2026-12-01_z-first.md", handoff("claude --resume s-1", "1. R-1: go on"))
			commit(p)
			put(p, "docs/handoff/2026-12-01_a-close.md", handoff("claude --resume s-1", "1. R-1: go on"))
			state(p, "none", strings.Replace(row, "| a |", "| closed |", 1))
			commit(p)
			says(p, run(runOpen, "--offline"), "wrote its handoff (2026-12-01_a-close.md) and is not open on this computer: NOBODY LEADS NOW")
		},
		"a leader that closed on main, seen from a branch": func(p project) {
			git(p, "branch", "lane")
			put(p, "docs/handoff/"+x, handoff("claude --resume s-1", "1. R-1: go on"))
			commit(p)
			git(p, "switch", "-q", "lane")
			says(p, run(runOpen, "--offline"), "wrote its handoff ("+x+")")
		},
		"init where docs is a link": func(p project) {
			git(p, "rm", "-q", stateFile)
			git(p, "commit", "-qm", "x")
			_ = os.Remove("docs")
			if err := os.Symlink(p.dir, "docs"); err != nil {
				p.Skip("no links here")
			}
			says(p, run(runState, "init"), "docs is not a folder of this project")
		},
		"docs is a link to another place": func(p project) {
			outside := filepath.Join(p.dir, "outside")
			if err := os.Rename("docs", outside); err != nil {
				p.Fatal(err)
			}
			if err := os.Symlink(outside, "docs"); err != nil {
				p.Skip("no links here")
			}
			says(p, run(runState, "taken", git(p, "rev-parse", "HEAD")), "docs is not a folder of this project")
		},
		"a handoff to read that only another branch has": func(p project) {
			git(p, "switch", "-qc", "w")
			put(p, "docs/handoff/"+x, handoff("w-1", "1. one"))
			commit(p)
			git(p, "switch", "-q", "main")
			state(p, "none", strings.Replace(row, "| - |\n", "| "+x+" |\n", 1))
			says(p, check(), fine)
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := project{t, t.TempDir()}
			t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
			t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(p.dir, "cfg"))
			t.Setenv("CLAUDE_CODE_SESSION_ID", "")
			git(p, "init", "-qb", "main", filepath.Join(p.dir, "project"))
			t.Chdir(filepath.Join(p.dir, "project"))
			git(p, "config", "relevio.main", "main")
			git(p, "commit", "-q", "--allow-empty", "-m", "a")
			state(p, "none", row)
			commit(p)
			do(p)
		})
	}
}
