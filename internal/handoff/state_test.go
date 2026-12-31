package handoff

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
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

const goodNow = "Updated: 2026-12-31\nProject: p\nGoal: g\nIn charge: orq (claude --resume s-1)\nRead first: none\n"

func TestParseStateNamesWhatItCannotRead(t *testing.T) {
	row := "| R-1 | a \\| b | me | - | c | - | - |\n"
	good := parseState(stateOf(goodNow, row, "", ""))
	if len(good.wrong) != 0 {
		t.Errorf("a good one is refused: %q", good.wrong)
	}
	if got := good.rows[openWork][0]["What"]; got != "a | b" {
		t.Errorf("a bar inside a cell reads as %q", got)
	}
	if !good.leads("s-1") || good.leads("s-") || good.leads("") {
		t.Error("it takes another session for the one in charge")
	}
	for name, c := range map[string]struct{ content, want string }{
		"a cell too many":    {stateOf(goodNow, "| R-1 | a | b | c | d | e | f | g |\n", "", ""), "8 cells"},
		"a field missing":    {stateOf(strings.Replace(goodNow, "Goal: g\n", "", 1), "", "", ""), `no "Goal:"`},
		"a field twice":      {stateOf(goodNow+"Goal: other\n", "", "", ""), "Goal is there twice"},
		"a section missing":  {strings.Replace(stateOf(goodNow, "", "", ""), "## In force", "## Rules", 1), `"In force" is missing`},
		"a section twice":    {stateOf(goodNow, "", "", "") + "## Open work\n", "is there twice"},
		"other columns":      {strings.Replace(stateOf(goodNow, row, "", ""), "Next step", "Next", 1), "the columns of"},
		"not filled in":      {stateOf(strings.Replace(goodNow, "Goal: g", "Goal: <fill in: x>", 1), "", "", ""), "not filled in"},
		"with Windows' ends": {strings.ReplaceAll(stateOf(goodNow, row, "", ""), "\n", "\r\n"), ""},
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

	git("init", "-q", "-b", "main", project)
	t.Chdir(project)
	git("config", "relevio.main", "main")
	git("commit", "-q", "--allow-empty", "-m", "a")
	says("no state", run("check"), "relevio-state.sh init")

	// The project's own file is not relevio's to read or to touch.
	put(stateFile, "# My board\n")
	says("its own file", run("init"), "of its own")
	says("its own file", run("check"), "has no state of relevio's")
	if content, _ := os.ReadFile(stateFile); string(content) != "# My board\n" {
		t.Error("the project's own file was changed")
	}
	if err := os.Remove(stateFile); err != nil {
		t.Fatal(err)
	}
	says("init", run("init"), "wrote docs/STATE.md")
	says("a new one", run("check"), "line 7: not filled in yet")
	if content, _ := os.ReadFile(stateFile); !parseState(string(content)).leads("s-1") {
		t.Error("the session that made it is not in charge")
	}
	says("init again", run("init"), "already there")

	// Branches: open, merged with a squash, and gone.
	branch := func(name string) {
		t.Helper()
		git("switch", "-q", "-c", name, "main")
		put(name+".txt", name)
		git("add", name+".txt")
		git("commit", "-qm", name)
		git("switch", "-q", "main")
	}
	git("add", "-A")
	git("commit", "-qm", "state")
	branch("pay")
	branch("login")
	git("merge", "-q", "--squash", "login")
	git("commit", "-qm", "login, squashed")
	put("docs/handoff/2026-01-01_old.md", handoff("s-0", "1. None\n"))
	work := "| R-1 | a | me | pay | b | 2999-01-01 | `2026-01-01_old.md` |\n"
	write := func(work, asked string) { t.Helper(); put(stateFile, stateOf(goodNow, work, asked, "")) }
	write(work, "")
	says("all true", run("check"), upToDate)
	write(work+"| R-2 | a | me | `login` | b | - | - |\n| R-3 | a | me | never | b | 2020-01-01 | docs/handoff/2026-01-09_none.md |\n| R-3 | a | me | - | b | soon | - |\n| x | a | me | - | b | - | - |\n", "")
	got := run("check")
	says("fell behind", got, "R-2: everything in login is already on main", "R-3: there is no branch never", "R-3 was due on 2020-01-01",
		`R-3 is in "Open work" twice`, `"soon" is not a date`, `"x" is not an ID`, "read 2026-01-09_none.md, and no branch has")
	never("fell behind", got, "R-1:", "R-1 was", "2026-01-01_old.md")
	write(work, "| R-1 | the same task, asked | yes | - | 2026-01-01 |\n")
	says("a task that waits for an answer is in both tables", run("check"), upToDate)

	// Handoffs that came after the state was written.
	git("add", "-A")
	git("commit", "-qm", "state and handoff together")
	says("written together", run("check"), upToDate)
	put("docs/handoff/2026-01-02_new.md", handoff("s-1", "1. R-1: go on\n2. fix the logo\n   which is old\n"))
	git("add", "-A")
	git("commit", "-qm", "a handoff alone")
	says("a newer handoff", run("check"), "2026-01-02_new.md is newer than the state")

	// The close of the session in charge.
	write(work, "")
	got = run("check", "--closing", "s-1")
	says("something left out", got, "no row in the state", "2. fix the logo")
	never("something left out", got, "R-1: go on")
	put("docs/handoff/2026-01-02_new.md", handoff("s-1", "1. R-1: go on\n2. R-4: fix the logo\n"))
	says("a row that is not there", run("check", "--closing", "s-1"), "2. R-4: fix the logo")
	write(work, "| R-4 | which logo? | the old one | - | 2026-01-01 |\n")
	says("it waits for the user", run("check", "--closing", "s-1"), upToDate)
	says("a session that does not lead", run("check", "--closing", "s-2"), "another session is in charge")

	// The opening shows it all, and stays silent in a project without one.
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
	write(strings.Replace(work, "pay", "login", 1), "")
	says("the opening", open(), "\nSTATE\n", "it has changes that nobody committed", "  | | R-1 |", "BEHIND", "everything in login")
	put(stateFile, stateOf(goodNow, strings.Repeat(work, 400), "", ""))
	if got := open(); !strings.Contains(got, "[cut here: the state goes on in the file") || len(got) > 40_000 {
		t.Errorf("a huge state is shown whole: %d bytes", len(got))
	}
	put(stateFile, "# My board\n")
	never("a board of the project", open(), "\nSTATE\n", "My board")

	// A session that works alone and leads cannot end with the state behind.
	put(".git/relevio/sessions/s-1", "1700000000 x\n")
	put(".git/relevio/alone/s-1", "on 1700000000\n")
	write(strings.Replace(work, "pay", "login", 1), "")
	git("add", "-A")
	git("commit", "-qm", "all of it")
	var b bytes.Buffer
	out := bufio.NewWriter(&b)
	if err := runAlone(out, []string{"end"}); err == nil || !strings.Contains(err.Error(), "everything in login") {
		t.Errorf("it ended with an old state: %v", err)
	}
}
