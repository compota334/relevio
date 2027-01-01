package handoff

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/machine"
)

func block(kind string, lines ...string) string {
	return "## A\n```" + kind + "\n" + strings.Join(lines, "\n") + "\n```\n"
}

func repeated(n int, line string) []string {
	var list []string
	for i := range n {
		list = append(list, strings.ReplaceAll(line, "#", strconv.Itoa(i)))
	}
	return list
}

// Each limit holds at its edge, and past it says what to shorten.
func TestThePanelRefusesWhatDoesNotFit(t *testing.T) {
	label := strings.Repeat("ñ", panelLabel)
	for name, c := range map[string]struct{ content, want string }{
		"a path at its limit":     {block("path", repeated(panelSteps, "- [ ] step #")...), ""},
		"a path past it":          {block("path", repeated(panelSteps+1, "- [ ] step #")...), "6 rows and the limit is 5"},
		"a tree at its limit":     {block("tree", repeated(panelRows, "- [>] row # · detail")...), ""},
		"a tree past it":          {block("tree", repeated(panelRows+1, "- [>] row #")...), "9 rows and the limit is 8"},
		"a tree two levels in":    {block("tree", "- [x] a", "  - [!] b"), ""},
		"a tree three levels in":  {block("tree", "- [x] a", "  - [x] b", "    - [x] c"), "3 levels in"},
		"a tree with no root":     {block("tree", "  - [x] b"), "first row cannot be inside"},
		"a name at its limit":     {block("path", "- [x] "+label), ""},
		"a name past it":          {block("path", "- [x] "+label+"ñ"), "25 characters and the limit is 24"},
		"a detail in a path":      {block("path", "- [x] a · b"), "a path does not show"},
		"an unknown sign":         {block("path", "- [?] a"), "is not a row"},
		"a bar":                   {block("bars", "- tests · 1/2"), ""},
		"a bar over its total":    {block("bars", "- tests · 3/2"), "a total that is not 0"},
		"a bar with no total":     {block("bars", "- tests · 0/0"), "a total that is not 0"},
		"four answers":            {block("questions", "- a? | 1 | 2 | 3 | 4"), "4 answers and the limit is 3"},
		"six questions":           {block("questions", repeated(6, "- q #?")...), "6 questions and the limit is 5"},
		"an unknown drawing":      {block("pie", "- a"), "There are: questions, path, tree, bars"},
		"an empty drawing":        {block("path"), "it is empty"},
		"two drawings":            {block("path", "- [x] a") + block("tree", "- [x] a"), "one fits"},
		"a block never closed":    {"## A\n```path\n- [x] a\n", "never closed"},
		"an unknown measure":      {"## A\n{{weather}}\n", "There are: {{waiting}}"},
		"a text at its limit":     {"## A\n" + strings.Repeat("ñ", panelText) + "\n", ""},
		"a text past it":          {"## A\n" + strings.Repeat("ñ", panelText+1) + "\n", "281 characters"},
		"text before a section":   {"hello\n## A\nb\n", "before the first section"},
		"a view of its own":       {"# Mine\n## A\nb\n", "one #"},
		"an empty section":        {"## A\n## B\nb\n", `section "A" is empty`},
		"nothing":                 {"", "no sections"},
		"nine sections":           {strings.Repeat("## A\nb\n", 9), "9 sections"},
		"a block twice":           {"## A\n{{open}}\n## B\n{{open}}\n", "{{open}} is there twice"},
		"an empty answer":         {block("questions", "- a? |  | x"), "empty question or answer"},
		"an empty question":       {block("questions", "-"), "empty question or answer"},
		"a title past its limit":  {"## " + strings.Repeat("t", panelTitle+1) + "\nb\n", "the limit is 40"},
		"a language it cannot do": {"<!-- language: fr -->\n## A\nb\n", "en or es"},
	} {
		_, _, list := parsePanel(c.content)
		wrong := strings.Join(list, "\n")
		if !strings.Contains(wrong, c.want) || c.want == "" && wrong != "" {
			t.Errorf("%s: %q, want %q", name, wrong, c.want)
		}
	}
	for _, in := range []language{english, spanish} {
		if got, _, wrong := parsePanel(panelDefault(in)); len(wrong) > 0 || got != in {
			t.Errorf("relevio's own panel in %s: %q, %q", in, got, wrong)
		}
	}
}

func TestThePanelSaysWhatIsMeasured(t *testing.T) {
	dir := t.TempDir()
	for name, value := range map[string]string{
		"XDG_CACHE_HOME": filepath.Join(dir, "cache"), "RELEVIO_HOME": filepath.Join(dir, "archive"), "LC_ALL": "C",
		"CLAUDE_CONFIG_DIR": filepath.Join(dir, "cfg"), "CLAUDE_CODE_SESSION_ID": "s-1", "GIT_CONFIG_GLOBAL": os.DevNull,
		"GIT_AUTHOR_NAME": "a", "GIT_AUTHOR_EMAIL": "a@b.c", "GIT_COMMITTER_NAME": "a", "GIT_COMMITTER_EMAIL": "a@b.c",
	} {
		t.Setenv(name, value)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	put := func(name, content string) {
		t.Helper()
		must(os.MkdirAll(filepath.Dir(name), 0o755))
		must(os.WriteFile(name, []byte(content), 0o644))
	}
	project := filepath.Join(dir, "p")
	git("init", "-qb", "main", project)
	t.Chdir(project)
	run := func(args ...string) (string, error) {
		var b bytes.Buffer
		out := bufio.NewWriter(&b)
		err := runPanel(out, args)
		out.Flush()
		return b.String(), err
	}
	view := func() panelView {
		t.Helper()
		out, err := run("--json")
		must(err)
		var p panel
		must(json.Unmarshal([]byte(out), &p))
		if len(p.Views) != 3 {
			t.Fatalf("%d views", len(p.Views))
		}
		return p.Views[0]
	}
	set := func(content string) error {
		t.Helper()
		r, err := openRepo()
		must(err)
		return r.setPanel(bufio.NewWriter(&bytes.Buffer{}), filepath.Join(r.state, panelFile), strings.NewReader(content))
	}

	// A project with nothing: no commits, no state.
	empty, err := run()
	must(err)
	for _, want := range []string{"nothing waits for you", "nobody is working now", "nothing is open", "nothing yet"} {
		if !strings.Contains(empty, want) {
			t.Errorf("%q is not in:\n%s", want, empty)
		}
	}

	put("a.txt", "a")
	git("add", "-A")
	git("commit", "-qm", "first")
	if got := view().Sections[2].Pieces[0].Items[0]; got.State != "blocked" || !strings.Contains(got.Label, "main branch is not set") {
		t.Errorf("no main branch: %+v", got)
	}
	git("config", "relevio.main", "main")
	git("switch", "-qc", "side")
	put("b.txt", "b")
	git("add", "-A")
	git("commit", "-qm", "more")
	git("switch", "-q", "main")
	if got := view().Sections[2].Pieces[0].Items; len(got) != 1 || got[0].Label != "side" || got[0].Detail != "1 commit(s)" {
		t.Errorf("a branch that is not on main: %+v", got)
	}

	git("config", "relevio.main", "nope")
	if got := view().Sections[2].Pieces[0].Items[0]; !strings.Contains(got.Label, "set to nope, which is not a branch") {
		t.Errorf("a wrong main branch: %+v", got)
	}
	git("config", "relevio.main", "main")

	// What was finished: of the last day, here and on the main branch, and no handoffs.
	t.Setenv("GIT_COMMITTER_DATE", time.Now().Add(-48*time.Hour).Format(time.RFC3339))
	put("old.txt", "x")
	git("add", "-A")
	git("commit", "-qm", "two days ago")
	os.Unsetenv("GIT_COMMITTER_DATE")
	put(folder+"/2026-01-01_a.md", "x")
	git("add", "-A")
	git("commit", "-qm", "only a handoff")
	put("landed.txt", "x")
	git("add", "-A")
	git("commit", "-qm", "landed on main")
	git("switch", "-q", "side")
	git("merge", "-q", "--no-ff", "-m", "a merge", "main~1")
	var done []string
	for _, one := range view().Sections[3].Pieces[0].Items {
		done = append(done, one.Label)
	}
	if got := strings.Join(done, ","); !strings.Contains(got, "landed on main") || !strings.Contains(got, "more") || strings.Contains(got, "two days ago") || strings.Contains(got, "handoff") || strings.Contains(got, "a merge") {
		t.Errorf("finished: %s", got)
	}
	git("switch", "-q", "main")

	// A state that cannot be read whole never says that nothing waits.
	for name, broken := range map[string]string{
		"a cell short": stateOf(goodNow, "", "| R-2 | Drop it? | Yes | - |\n", ""),
		"a column":     strings.Replace(stateOf(goodNow, "", "| R-2 | Drop it? | Yes | - | - |\n", ""), "Meanwhile", "Meantime", 1),
	} {
		put(stateFile, broken)
		out, err := run()
		must(err)
		if strings.Contains(out, "nothing waits for you") || strings.Contains(out, "nothing is open") || !strings.Contains(out, "could not be read whole") {
			t.Errorf("%s: %s", name, out)
		}
	}

	put(stateFile, stateOf(goodNow, "| R-1 | the work | me | - | c | - | - |\n",
		"| R-2 | ¿Público? | Sí | - | - |\n| R-3 | How? | "+strings.Repeat("long ", 9)+" | - | - |\n"+"| R-4 | More? | - | - | - |\n| R-5 | More? | - | - | - |\n| R-6 | More? | - | - | - |\n| R-7 | More? | - | - | - |\n| R-8 | More? | - | - | - |\n", ""))
	git("add", "-A")
	git("commit", "-qm", "a commit with `ticks` and a bell \a")
	put(".git/relevio/sessions/s-1", "")
	now := view()
	asked := now.Sections[0].Pieces[0]
	if now.Waiting != 7 || len(asked.Questions) != 7 || asked.Shown != panelQuestions || asked.More != "2 more" {
		t.Errorf("7 questions: it says %d, shows %d and %q", now.Waiting, len(asked.Questions), asked.More)
	}
	if q := asked.Questions[0]; q.Text != "R-2 ¿Público?" || !slices.Equal(q.Answers, []panelAnswer{{"Sí", "R-2: Sí", true, false}, {"No", "R-2: No", false, false}, {"In my own words", "R-2: ", false, true}}) {
		t.Errorf("a question with a short advice: %+v", q)
	}
	if q := asked.Questions[1]; !slices.Equal(q.Answers, []panelAnswer{{"What you recommend", "R-3: " + strings.TrimSpace(strings.Repeat("long ", 9)), true, false}, {"In my own words", "R-3: ", false, true}}) || !strings.HasPrefix(q.Detail, "I recommend: long") {
		t.Errorf("a question with a long advice: %+v", q)
	}
	for i, want := range map[int]panelItem{1: {"active", "session s-1", "in charge", 0}, 2: {"todo", "R-1 the work", "", 0}} {
		if got := now.Sections[i].Pieces[0].Items[0]; got != want {
			t.Errorf("section %d: %+v, want %+v", i, got, want)
		}
	}
	if got := now.Sections[3].Pieces[0].Items[0]; got.Label != "a commit with ticks and a bell ?" || got.State != "done" {
		t.Errorf("finished: %+v", got)
	}

	// What the agent asks by itself has the same buttons.
	if _, sections, _ := parsePanel("<!-- language: es -->\n## A\n```questions\n- Blue? | Dark\n- Name?\n```\n"); !slices.Equal(sections[0].Pieces[0].Questions[0].Answers,
		[]panelAnswer{{"Dark", `Sobre "Blue?": Dark`, true, false}, {"Con mis palabras", `Sobre "Blue?": `, false, true}}) || len(sections[0].Pieces[0].Questions[1].Answers) != 1 {
		t.Errorf("the agent's own questions: %+v", sections[0].Pieces[0].Questions)
	}

	// A window left open after its session closed is not somebody working.
	other := "11111111-2222-3333-4444-555555555555"
	put(filepath.Join(dir, "cfg", "sessions", strconv.Itoa(os.Getpid())+".json"), `{"sessionId":"`+other+`"}`)
	put(".git/relevio/sessions/"+other, "")
	workers := func() int { return len(view().Sections[1].Pieces[0].Items) }
	if got := workers(); got != 2 {
		t.Errorf("another open session: %d rows", got)
	}
	put(folder+"/2026-01-02_closed.md", "Session: x\nResume: claude --resume "+other+"\n")
	if got := workers(); got != 1 {
		t.Errorf("a session that wrote its handoff: %d rows", got)
	}
	talk := filepath.Join(dir, "cfg", "projects", "p", other+".jsonl")
	put(talk, "{}\n")
	if got := workers(); got != 2 {
		t.Errorf("one that went on after its handoff: %d rows", got)
	}
	must(os.Chtimes(talk, time.Now(), time.Now().Add(-time.Hour)))
	if got := workers(); got != 1 {
		t.Errorf("one that is still since its handoff: %d rows", got)
	}
	for advice, want := range map[string]string{"Sí, todo": "No", "yes": "No", "No: later": "Sí", "Nothing": "", "Si hay tiempo": "", "Blue": ""} {
		if got := spanish.contrary(advice); got != want {
			t.Errorf("the contrary of %q is %q, want %q", advice, got, want)
		}
	}

	// What the agent writes: what waits goes first, and a refused one changes nothing.
	must(set("<!-- language: es -->\n## Uno\nhola\n## Dos\n{{waiting}}\n"))
	if got := view(); got.Title != "Ahora" || got.Sections[0].Title != "Dos" || got.Sections[1].Pieces[0].Text != "hola" {
		t.Errorf("the agent's panel: %+v", got)
	}
	must(set("<!-- language: es -->\n## Uno\n```questions\n- Blue? | Yes\n- Blue? | Yes\n```\n## Dos\n{{waiting}}\n"))
	if got := view(); got.Waiting != 8 || len(got.Sections) != 1 || got.Sections[0].Pieces[0].Shown != panelQuestions || got.Sections[0].Pieces[0].More != "3 más" {
		t.Errorf("two lists of questions: %+v", got)
	}
	must(set("<!-- language: es -->\n## Uno\nhola\n## Dos\n{{waiting}}\n"))
	for name, content := range map[string]string{"empty": " \n", "too long": "## A\n" + strings.Repeat("x", panelText+1), "hidden": "## A\na\u202eb\n", "huge": "## A\nb\n" + strings.Repeat("\n", 40<<10), "a tab": "## A\na\tb\n", "a return": "## A\na\rb\n", "a bell": "## A\na\ab\n"} {
		if err := set(content); err == nil {
			t.Errorf("%s: it was taken", name)
		}
	}
	if got := view(); got.Sections[0].Title != "Dos" {
		t.Errorf("a refused panel changed it: %+v", got)
	}
	old := time.Now().Add(-3 * time.Hour)
	must(os.Chtimes(".git/relevio/"+panelFile, old, old))
	if out, err := run(); err != nil || !strings.Contains(out, "notas de hace 3 h") {
		t.Errorf("old notes do not say so: %v\n%s", err, out)
	}
	out, err := run("guide")
	must(err)
	if !strings.Contains(out, "| ## Uno") || strings.Contains(out, "{scripts}") {
		t.Errorf("the guide: %s", out)
	}

	// Another session is in charge, and it is open.
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s-2")
	put(filepath.Join(dir, "cfg", "sessions", strconv.Itoa(os.Getpid())+".json"), `{"sessionId":"s-1"}`)
	if err := set("## A\nb\n"); err == nil || !strings.Contains(err.Error(), "written by the session in charge") {
		t.Errorf("another session writes it: %v", err)
	}
	if _, err := run("reset"); err == nil {
		t.Error("another session takes it away")
	}
	must(os.Remove(filepath.Join(dir, "cfg", "sessions", strconv.Itoa(os.Getpid())+".json")))
	must(set("## A\nb\n"))

	// A failing copy is not drawn as fine.
	put(filepath.Join(dir, "archive", "keys", "recipients.txt"), "age1\n")
	put(filepath.Join(dir, "archive", "index.tsv"), "x\n")
	put(filepath.Join(dir, "archive", "config"), "format=1\n")
	put(filepath.Join(dir, "archive", "status"), "state fail\nat "+strconv.FormatInt(time.Now().Unix(), 10)+"\nmessage disk full\n")
	out, err = run("--json")
	must(err)
	var all panel
	must(json.Unmarshal([]byte(out), &all))
	if on := all.Views[1].Sections; len(on) != 2 || on[1].Pieces[0].Items[1].State != "blocked" {
		t.Errorf("a failing copy: %+v", on)
	}

	if _, err := run("reset"); err != nil {
		t.Error(err)
	}
	if got := view(); got.Title != "Now" || len(got.Sections) != 5 {
		t.Errorf("after reset: %+v", got)
	}
	put(".git/relevio/"+panelFile, "## A\n{{nope}}\n") // by hand
	if _, err := run(); err == nil || !strings.Contains(err.Error(), "relevio-panel.sh reset") {
		t.Errorf("a file broken by hand: %v", err)
	}
}

// A card in the chat is only a card if every line has the same width.
func TestThePanelInTheChatIsStraight(t *testing.T) {
	_, sections, wrong := parsePanel("## Título\n" + strings.Repeat("palabra ", 18) + "\n" + strings.Repeat("修正", 35) + " 🚀 ✅ e\u0301\n" + block("tree", "- [x] a · b", "  - [>] c", "  - [ ] d · e") + block("bars", "- t · 1/3") + "## P\n```questions\n- q? | Sí\n```\n")
	if len(wrong) > 0 {
		t.Fatal(wrong)
	}
	var b bytes.Buffer
	out := bufio.NewWriter(&b)
	panelView{Sections: sections}.draw(out)
	out.Flush()
	for line := range strings.Lines(b.String()) {
		if n := wideOf(strings.TrimSuffix(line, "\n")); n != panelWide {
			t.Errorf("%d wide: %s", n, line)
		}
	}
	for _, want := range []string{"├─ ● c", "└─ ○ d", "t ━━━━┄┄┄┄┄┄┄┄ 1/3", "[ Sí ]"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("%q is not in:\n%s", want, b.String())
		}
	}
	long := panelPiece{Kind: "path", Items: []panelItem{{Label: strings.Repeat("a", 24)}, {Label: strings.Repeat("b", 24)}, {Label: strings.Repeat("c", 24)}}}
	if got := long.lines(60); len(got) != 5 || got[1] != "│" {
		t.Errorf("a path that does not fit across: %q", got)
	}
}

// Every text the program says in the panel has its Spanish.
func TestThePanelSpeaksSpanishWhole(t *testing.T) {
	said := regexp.MustCompile(`(?:\bsay|\badd|s\.add\([a-z]+, )\(?("(?:[^"\\]|\\.)*")`)
	seen := 0
	for _, file := range []string{"panel.go", "welcome.go"} {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range said.FindAllStringSubmatch(string(source), -1) {
			english, err := strconv.Unquote(m[1])
			if err != nil {
				t.Fatal(err)
			}
			seen++
			other, known := inSpanish[english]
			if !known {
				t.Errorf("no Spanish for %q", english)
			}
			if verbs := regexp.MustCompile(`%[ds%]`); strings.Join(verbs.FindAllString(english, -1), "") != strings.Join(verbs.FindAllString(other, -1), "") {
				t.Errorf("%q and %q do not take the same values", english, other)
			}
		}
	}
	if seen < 40 {
		t.Errorf("only %d texts were found: the test no longer reads them", seen)
	}
	if got := spanish.age(90 * time.Minute); got != "1 h" {
		t.Error(got)
	}
	for value, want := range map[string]language{"es_AR.UTF-8": spanish, "en_US.UTF-8": english, "fr_FR": english} {
		t.Setenv("LC_ALL", value)
		if got := computerLanguage(); got != want {
			t.Errorf("%s: %s", value, got)
		}
	}
}

func TestHowWideATextIs(t *testing.T) {
	for text, want := range map[string]int{"abc": 3, "ñandú": 5, "修正": 4, "🚀": 2, "e\u0301": 1, "✓ ●": 3, "": 0} {
		if got := wideOf(text); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
}

func TestTheComputerMarksWhatIsLow(t *testing.T) {
	for name, c := range map[string]struct {
		now  machine.Reading
		want string
	}{
		"low":    {machine.Reading{Battery: machine.LowBattery, Celsius: 95, DiskFree: machine.FullDisk - 1, MemFree: -1}, "blocked done blocked"},
		"fine":   {machine.Reading{Battery: machine.LowBattery + 1, Celsius: -1, DiskFree: machine.FullDisk, MemFree: -1}, "done done"},
		"unread": {machine.Reading{Battery: -1, Celsius: -1, DiskFree: -1, MemFree: -1}, "todo"},
	} {
		var got []string
		for _, one := range computerIn(c.now, english).Items {
			got = append(got, one.State)
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// The end of a conversation is all that is read of it.
func TestTheTitleComesFromTheEnd(t *testing.T) {
	file := filepath.Join(t.TempDir(), "x.jsonl")
	far := strings.Repeat("x", tailBytes)
	for name, c := range map[string]struct{ content, want string }{
		"the user's": {`{"aiTitle":"b"}{"customTitle":"a"}{"aiTitle":"c"}`, "a"}, "the app's": {`{"aiTitle":"b"}`, "b"}, "too far back": {`{"customTitle":"a"}` + far, ""},
	} {
		if err := os.WriteFile(file, []byte(c.content), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := titleOf(file); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// The pages and the README show files, and not what the program draws: both are one drawing. After a change of
// text/logo.svg or of a color, RELEVIO_WRITE_LOGO=1 writes them.
func TestTheLogoIsOneDrawing(t *testing.T) {
	for name, theme := range map[string]panelTheme{"dark": darkTheme, "light": lightTheme} {
		file := filepath.Join("..", "..", "docs", "assets", "logo-"+name+".svg")
		want := theme.logo() + "\n"
		if os.Getenv("RELEVIO_WRITE_LOGO") != "" {
			if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got, err := os.ReadFile(file)
		if err != nil || strings.ReplaceAll(string(got), "\r\n", "\n") != want {
			t.Errorf("%s is not the logo of the program (%v)", file, err)
		}
		if strings.Contains(want, "{") || !strings.Contains(theme.badge(), `rx="20" fill="`+theme.Ground) {
			t.Errorf("%s: %s", name, theme.badge())
		}
	}
}

// The pane presses a button by its letter: two with the same one, or a digit, would press the wrong one.
func TestEachKeyOfThePaneIsItsOwn(t *testing.T) {
	for _, in := range []language{english, spanish} {
		taken := map[string]string{}
		for name, one := range wordsIn(in).Keys {
			if one.Key < "a" || one.Key > "z" || len(one.Key) != 1 || one.Label == "" {
				t.Errorf("%s, %s: %+v", in, name, one)
			}
			if name == "rest" {
				name = "all" // one takes the place of the other
			}
			if other := taken[one.Key]; other != "" && other != name {
				t.Errorf("%s: %s and %s have the key %s", in, name, other, one.Key)
			}
			taken[one.Key] = name
		}
	}
}
