package handoff

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/compota334/relevio/internal/base"
	"github.com/compota334/relevio/internal/machine"
	"github.com/compota334/relevio/internal/welcome"
)

// The panel: what the project is doing, what waits for the user and what is on.
//
// DESIGN RULE: one program works the panel out, and the chat and the pane beside it
// only draw it, so the two cannot say different things. The agent chooses where each
// thing goes and adds its own words; what is measured it can place, and not write.
//
// Its limits are held when the agent writes it (set), not when it is drawn: a drawing
// that is too big is refused with what to shorten, while the agent is there to do it.
const (
	panelFile    = "panel.md" // in relevio's folder inside git's: of this clone, never committed
	languageMark = "<!-- language: "

	panelSections  = 8
	panelText      = 280 // characters of one free text
	panelSteps     = 5
	panelRows      = 8
	panelDepth     = 2
	panelLabel     = 24 // of a name or a detail in a drawing
	panelTitle     = 40
	panelAnswers   = 3
	panelQuestions = 5
	panelMeasured  = 60 // of a text that relevio read elsewhere, which is cut and not refused
	panelWide      = 64 // columns, in the chat
)

type panelItem struct {
	State  string `json:"state"` // done, active, blocked, todo
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Depth  int    `json:"depth"`
}

type panelQuestion struct {
	Text    string        `json:"text"`
	Detail  string        `json:"detail"`
	Answers []panelAnswer `json:"answers"`
}

// panelAnswer is a button: what it says, and what it puts in the user's message box, which
// stands alone there. An open one only names the question, and leaves the answer to the user.
type panelAnswer struct {
	Label    string `json:"label"`
	Writes   string `json:"writes"`
	IsAdvice bool   `json:"isAdvice"`
	IsOpen   bool   `json:"isOpen"`
}

type panelBar struct {
	Label string `json:"label"`
	Value int    `json:"value"`
	Max   int    `json:"max"`
}

// panelPiece is one thing to draw. Kind says which of the fields it has.
type panelPiece struct {
	Kind      string          `json:"kind"` // text, questions, path, tree, bars
	Text      string          `json:"text,omitempty"`
	Items     []panelItem     `json:"items,omitempty"`
	More      string          `json:"more,omitempty"` // what was left out, in words
	Questions []panelQuestion `json:"questions,omitempty"`
	Shown     int             `json:"shown,omitempty"` // how many questions go before More, which opens the others
	Bars      []panelBar      `json:"bars,omitempty"`
	isNothing bool            // it only says that there is nothing
}

type panelSection struct {
	Title  string       `json:"title"`
	Pieces []panelPiece `json:"pieces"`
}

type panelView struct {
	Title    string         `json:"title"`
	Waiting  int            `json:"waiting"`
	Sections []panelSection `json:"sections"`
}

// panelTheme is relevio's colors, here and nowhere else: the pane beside the chat gets them with the data, and the
// guide for drawing in the chat is filled from them.
type panelTheme struct {
	Ground   string `json:"ground"`
	Raised   string `json:"raised"`
	Line     string `json:"line"`
	Text     string `json:"text"`
	Soft     string `json:"soft"`
	Accent   string `json:"accent"`
	OnAccent string `json:"onAccent"`
	Tag      string `json:"tag"`
	OnTag    string `json:"onTag"`
}

var (
	darkTheme  = panelTheme{"#15130F", "#24211A", "#3B3527", "#F3EDE2", "#A39C8C", "#F59E0B", "#2A1A00", "#3B3527", "#FCD98A"}
	lightTheme = panelTheme{"#FAF7F2", "#FFFFFF", "#E5DFD4", "#141414", "#6B655B", "#E8590C", "#1F0D04", "#FFE8D6", "#7A2E05"}
)

// line is the theme as the guide gives it.
func (t panelTheme) line() string {
	return fmt.Sprintf("ground %s   raised %s   line %s   text %s   soft text %s   accent %s\n                       text on accent %s   tag ground %s with text %s",
		t.Ground, t.Raised, t.Line, t.Text, t.Soft, t.Accent, t.OnAccent, t.Tag, t.OnTag)
}

// logo is the word as relevio writes it, drawn in the colors of the theme. The v is two strokes, and the
// second takes the accent: one hands the work over and the other goes on. text/logo.svg is the drawing, here and nowhere else; docs/assets has it filled, for the pages.
func (t panelTheme) logo() string { return t.drawn("4 6 282 68", "") }

// badge is the logo over its own ground, for a surface whose color relevio does not know.
func (t panelTheme) badge() string {
	return t.drawn("-14 -12 318 104", `<rect x="-14" y="-12" width="318" height="104" rx="20" fill="`+t.Ground+`"/>`)
}

func (t panelTheme) drawn(box, ground string) string {
	return strings.NewReplacer("{box}", box, "{ground}", ground, "{text}", t.Text, "{accent}", t.Accent).Replace(strings.TrimSpace(text("logo.svg")))
}

type panel struct {
	Views []panelView `json:"views"`
	Logo  string      `json:"logo"` // SVG
	Theme panelTheme  `json:"theme"`
	Age   string      `json:"age"`
	Words panelWords  `json:"words"`
}

// panelWords are what the pane says by itself.
type panelWords struct {
	Which    string              `json:"which"` // question %d of %d
	Answered string              `json:"answered"`
	Advised  string              `json:"advised"`
	Less     string              `json:"less"`
	Refused  string              `json:"refused"`
	Keys     map[string]panelKey `json:"keys"`
}

// panelKey is a button that a letter presses. The letters are of each language, like the words, and the digits are for
// the answers.
type panelKey struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

func wordsIn(in language) panelWords {
	letters := map[language]string{english: "nbypvm", spanish: "satpvm"}[in]
	w := panelWords{Which: in.say("Question %d of %d"), Answered: in.say("answered: %d"), Advised: in.say("recommended"), Less: in.say("See less"), Refused: in.say("The message box took nothing: answer first what Claude Code is asking. Your answers are still here."), Keys: map[string]panelKey{}}
	for _, one := range []struct {
		letter       int
		name, spoken string
	}{{0, "next", "next →"}, {1, "back", "← back"}, {2, "all", "yes to all I recommend (%d)"}, {2, "rest", "what I recommend for the others (%d)"},
		{3, "pass", "put my answers in the message (%d)"}, {4, "view", "another view"}, {5, "more", "See %d more"}} {
		w.Keys[one.name] = panelKey{letters[one.letter : one.letter+1], in.say(one.spoken)}
	}
	return w
}

// panelDefault is the panel until the agent writes one.
func panelDefault(in language) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s%s -->\n", languageMark, in)
	for _, one := range [][2]string{{"Waiting for you", "waiting"}, {"Working", "working"}, {"Open work", "open"}, {"Finished since yesterday", "finished"}, {"Computer", "computer"}} {
		fmt.Fprintf(&b, "\n## %s\n{{%s}}\n", in.say(one[0]), one[1])
	}
	return b.String()
}

func runPanel(out *bufio.Writer, args []string) error {
	do := "show"
	if len(args) > 0 {
		do = args[0]
	}
	if len(args) > 1 || !slices.Contains([]string{"show", "--json", "guide", "draw", "set", "reset", "-h", "--help"}, do) {
		return base.Failf("unknown argument: %s (usage: relevio-panel.sh [--json|guide|draw|set|reset])", base.Printable(args[len(args)-1]))
	}
	if do == "-h" || do == "--help" {
		return errHelp
	}
	if do == "draw" {
		out.WriteString(strings.NewReplacer("{dark}", darkTheme.line(), "{light}", lightTheme.line(), "{darkLogo}", darkTheme.logo(), "{lightLogo}", lightTheme.logo()).Replace(text("panel-draw.txt")))
		return nil
	}
	r, err := openRepo()
	if err != nil {
		return err
	}
	defer r.close()
	file := filepath.Join(r.state, panelFile)
	switch do {
	case "set":
		return r.setPanel(out, file, os.Stdin)
	case "reset":
		if err := r.mayWritePanel(); err != nil {
			return err
		}
		if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return base.Failf("the panel could not be put back: %v", err)
		}
		out.WriteString("relevio-panel: it is relevio's own again.\n")
		return nil
	}
	content, written, err := readPanel(file)
	if err != nil {
		return err
	}
	if do == "guide" {
		out.WriteString(strings.ReplaceAll(text("panel-guide.txt"), "{scripts}", base.ScriptsDir()))
		out.WriteString("\nTHE PANEL NOW\n" + base.Quoted(strings.TrimSpace(content)))
		return nil
	}
	p, err := r.buildPanel(content, written)
	if err != nil {
		return err
	}
	if do == "--json" {
		encoder := json.NewEncoder(out)
		encoder.SetEscapeHTML(false)
		return encoder.Encode(p)
	}
	out.WriteString(text("panel-show.txt"))
	p.Views[0].draw(out)
	fmt.Fprintf(out, " %s\n----------------------------------------------------------------------\n", p.Age)
	return nil
}

// readPanel is what the agent wrote and when, or relevio's own panel.
func readPanel(file string) (content string, written time.Time, err error) {
	b, err := readPlain(file)
	if errors.Is(err, fs.ErrNotExist) {
		return panelDefault(computerLanguage()), time.Time{}, nil
	}
	if err != nil {
		return "", written, base.Failf("the panel could not be read (%s): %v", base.Slash(file), err)
	}
	if info, err := os.Stat(file); err == nil {
		written = info.ModTime()
	}
	return string(b), written, nil
}

// mayWritePanel: the sessions of a project share the panel, and the one that leads
// writes it while it is open.
func (r *repo) mayWritePanel() error {
	s, err := r.readState()
	if err != nil || s == nil || s.leads(os.Getenv("CLAUDE_CODE_SESSION_ID")) {
		return err
	}
	for id := range openSessions(base.ConfigDir()) {
		if s.leads(id) {
			return base.Failf("the panel is written by the session in charge, which is open on this computer (%s). Tell it what you want in the panel.", base.Printable(s.now["In charge"]))
		}
	}
	return nil
}

func (r *repo) setPanel(out *bufio.Writer, file string, from io.Reader) error {
	if err := r.mayWritePanel(); err != nil {
		return err
	}
	const most = 16 << 10
	b, err := io.ReadAll(io.LimitReader(from, most+1))
	if err != nil {
		return base.Failf("the panel could not be read from the input: %v", err)
	}
	content := strings.ReplaceAll(string(b), "\r\n", "\n")
	switch {
	case strings.TrimSpace(content) == "":
		return base.Failf("nothing came in: give the whole panel on the input, as relevio-panel.sh guide shows.")
	case len(b) > most:
		return base.Failf("the panel is too big.")
	case !utf8.ValidString(content) || hasControl(strings.ReplaceAll(content, "\n", "")) || strings.ContainsAny(content, "\t\r") || base.Hides(content):
		return base.Failf("the panel has tabs or characters that do not show. Write it as plain text, with spaces.")
	}
	if _, _, wrong := parsePanel(content); len(wrong) > 0 {
		return base.Failf("the panel was NOT changed. Correct this and give it whole again:\n  - %s", strings.Join(wrong, "\n  - "))
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return base.Failf("the panel could not be written: %v", err)
	}
	if err := base.ReplaceWith(file, 0o644, []byte(content)); err != nil {
		return base.Failf("the panel could not be written: %v", err)
	}
	out.WriteString("relevio-panel: written. An open pane shows it in a few seconds.\n")
	return nil
}

var (
	panelBlock = regexp.MustCompile(`^\{\{([a-z]+)\}\}$`)
	panelRow   = regexp.MustCompile(`^( *)- \[(.)\] (.+)$`)
	panelRatio = regexp.MustCompile(`^- (.+) · ([0-9]{1,9})/([0-9]{1,9})$`)
)

// measured are the blocks relevio fills in.
var measured = []string{"waiting", "working", "open", "finished", "computer"}

// drawings are the blocks the agent gives the data of.
var drawings = []string{"questions", "path", "tree", "bars"}

// parsePanel reads the panel's file. A measured block comes out as a piece of kind
// "{{name}}". wrong is all there is to correct, one line each.
func parsePanel(content string) (in language, sections []panelSection, wrong []string) {
	in = computerLanguage()
	bad := func(line int, format string, a ...any) {
		wrong = append(wrong, fmt.Sprintf("line %d: ", line+1)+fmt.Sprintf(format, a...))
	}
	var free []string
	placed := map[string]bool{}
	fence, fenceAt, drawn := "", 0, 0
	var inside []string
	add := func(line int, p panelPiece) {
		if len(sections) == 0 {
			bad(line, "text before the first section: a section begins with \"## Its title\"")
			sections = append(sections, panelSection{})
		}
		last := &sections[len(sections)-1]
		last.Pieces = append(last.Pieces, p)
	}
	flush := func(line int) {
		joined := strings.TrimSpace(strings.Join(free, "\n"))
		free = nil
		if joined == "" {
			return
		}
		if n := utf8.RuneCountInString(joined); n > panelText {
			bad(line, "the text before this line has %d characters and the limit is %d: say it shorter, or in the chat", n, panelText)
		}
		add(line, panelPiece{Kind: "text", Text: joined})
	}
	lines := splitLines(content)
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case fence != "" && trimmed == "```":
			p, problems := drawing(in, fence, inside)
			for _, problem := range problems {
				bad(fenceAt, "%s: %s", fence, problem)
			}
			if fence == "path" || fence == "tree" {
				if drawn++; drawn > 1 {
					bad(fenceAt, "%s: there is a path or a tree already, and one fits", fence)
				}
			}
			add(fenceAt, p)
			fence, inside = "", nil
		case fence != "":
			if trimmed != "" {
				inside = append(inside, strings.TrimRight(line, " "))
			}
		case strings.HasPrefix(trimmed, "```"):
			flush(i)
			fence, fenceAt = strings.TrimSpace(strings.TrimPrefix(trimmed, "```")), i
			if !slices.Contains(drawings, fence) {
				bad(i, "%q is not a drawing. There are: %s", fence, strings.Join(drawings, ", "))
				fence = "-"
			}
		case strings.HasPrefix(trimmed, languageMark):
			value := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(trimmed, languageMark), "-->"))
			if value != string(english) && value != string(spanish) {
				bad(i, "the language is en or es: what relevio itself writes in the panel exists in those two")
				continue
			}
			in = language(value)
		case strings.HasPrefix(line, "## "):
			flush(i)
			title := strings.TrimSpace(line[3:])
			tooLong(title, panelTitle, func(format string, a ...any) { bad(i, format, a...) })
			sections = append(sections, panelSection{Title: title})
		case strings.HasPrefix(line, "# "):
			bad(i, "a title with one #: sections have two, and the other views are relevio's own")
		case strings.HasPrefix(trimmed, "{{"):
			flush(i)
			m := panelBlock.FindStringSubmatch(trimmed)
			if m == nil || !slices.Contains(measured, m[1]) {
				bad(i, "%q is not something relevio measures. There are: {{%s}}", trimmed, strings.Join(measured, "}}, {{"))
				continue
			}
			if placed[trimmed] {
				bad(i, "%s is there twice", trimmed)
			}
			placed[trimmed] = true
			add(i, panelPiece{Kind: trimmed})
		default:
			free = append(free, line)
		}
	}
	flush(len(lines))
	if fence != "" {
		bad(fenceAt, "a block that is never closed with ```")
	}
	if len(sections) == 0 {
		bad(0, "it has no sections")
	}
	if len(sections) > panelSections {
		bad(len(lines)-1, "it has %d sections and the limit is %d", len(sections), panelSections)
	}
	for _, s := range sections {
		if len(s.Pieces) == 0 {
			wrong = append(wrong, fmt.Sprintf("the section %q is empty", s.Title))
		}
	}
	return in, sections, wrong
}

func tooLong(value string, most int, bad func(string, ...any)) {
	if n := utf8.RuneCountInString(value); n > most {
		bad("%q has %d characters and the limit is %d: shorten it", value, n, most)
	}
}

// drawing reads the data of one block, and says what does not fit.
func drawing(in language, kind string, lines []string) (p panelPiece, wrong []string) {
	p.Kind = kind
	bad := func(format string, a ...any) { wrong = append(wrong, fmt.Sprintf(format, a...)) }
	if len(lines) == 0 {
		bad("it is empty")
	}
	switch kind {
	case "questions":
		for _, line := range lines {
			parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(line), "- "), " | ")
			for i := range parts {
				parts[i] = strings.TrimSpace(parts[i])
			}
			q, answers := panelQuestion{Text: parts[0]}, parts[1:]
			if q.Text == "" || q.Text == "-" || slices.Contains(answers, "") {
				bad("%q has an empty question or answer", strings.TrimSpace(line))
			}
			tooLong(q.Text, panelText, bad)
			if len(answers) > panelAnswers {
				bad("%q has %d answers and the limit is %d", q.Text, len(answers), panelAnswers)
			}
			for _, answer := range answers {
				tooLong(answer, panelLabel, bad)
			}
			q.offer(in, in.about(q.Text), answers...)
			p.Questions = append(p.Questions, q)
		}
		if n := len(p.Questions); n > panelQuestions {
			bad("it has %d questions and the limit is %d", n, panelQuestions)
		}
	case "path", "tree":
		states := map[string]string{"x": "done", ">": "active", "!": "blocked", " ": "todo"}
		for i, line := range lines {
			m := panelRow.FindStringSubmatch(line)
			if m == nil || states[m[2]] == "" {
				bad("%q is not a row. One is \"- [x] name · detail\", with x for done, > for going on, ! for blocked, or a space for not begun", strings.TrimSpace(line))
				continue
			}
			label, detail, _ := strings.Cut(m[3], " · ")
			row := panelItem{State: states[m[2]], Label: strings.TrimSpace(label), Detail: strings.TrimSpace(detail), Depth: len(m[1]) / 2}
			tooLong(row.Label, panelLabel, bad)
			tooLong(row.Detail, panelLabel, bad)
			switch {
			case kind == "path" && row.Depth > 0:
				bad("%q is inside another step: that is a tree", row.Label)
			case kind == "path" && row.Detail != "":
				bad("%q has a detail, which a path does not show: that is a tree", row.Label)
			case row.Depth >= panelDepth:
				bad("%q is %d levels in and the limit is %d", row.Label, row.Depth+1, panelDepth)
			case i == 0 && row.Depth > 0:
				bad("the first row cannot be inside another")
			}
			p.Items = append(p.Items, row)
		}
		if n, most := len(p.Items), map[string]int{"path": panelSteps, "tree": panelRows}[kind]; n > most {
			bad("it has %d rows and the limit is %d: join some, or leave out what is done", n, most)
		}
	case "bars":
		for _, line := range lines {
			m := panelRatio.FindStringSubmatch(strings.TrimSpace(line))
			if m == nil {
				bad("%q is not a bar. One is \"- tests · 640/944\"", strings.TrimSpace(line))
				continue
			}
			tooLong(m[1], panelLabel, bad)
			value, _ := strconv.Atoi(m[2])
			most, _ := strconv.Atoi(m[3])
			if most == 0 || value > most {
				bad("%q goes from 0 to a total that is not 0", strings.TrimSpace(line))
			}
			p.Bars = append(p.Bars, panelBar{m[1], value, most})
		}
		if n := len(p.Bars); n > panelRows {
			bad("it has %d bars and the limit is %d", n, panelRows)
		}
	}
	return p, wrong
}

func (r *repo) buildPanel(content string, written time.Time) (*panel, error) {
	in, sections, wrong := parsePanel(content)
	if len(wrong) > 0 { // only when somebody wrote the file by hand
		return nil, base.Failf("the panel's file has something to correct (relevio-panel.sh reset puts relevio's own back):\n  - %s", strings.Join(wrong, "\n  - "))
	}
	for s := range sections {
		var pieces []panelPiece
		for _, p := range sections[s].Pieces {
			name := panelBlock.FindStringSubmatch(p.Kind)
			if name == nil {
				pieces = append(pieces, p)
				continue
			}
			filled, err := r.fill(name[1], in)
			if err != nil {
				return nil, err
			}
			pieces = append(pieces, filled...)
		}
		sections[s].Pieces = pieces
	}
	sections = oneList(sections, in)
	now := panelView{Title: in.say("Now"), Sections: sections}
	asks := func(s panelSection) bool {
		return slices.ContainsFunc(s.Pieces, func(p panelPiece) bool { return len(p.Questions) > 0 })
	}
	for _, s := range sections {
		for _, p := range s.Pieces {
			now.Waiting += len(p.Questions)
		}
	}
	// What waits for the user goes first, wherever the file has it.
	rank := func(s panelSection) int {
		if asks(s) {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(now.Sections, func(a, b panelSection) int { return rank(a) - rank(b) })
	have, err := r.whatIsOn(in)
	if err != nil {
		return nil, err
	}
	p := &panel{Views: []panelView{now, have, whatIsNew(in)}, Logo: darkTheme.badge(), Theme: darkTheme, Age: in.say("measured now"), Words: wordsIn(in)}
	if old := time.Since(written); !written.IsZero() && old >= time.Minute {
		p.Age += " · " + in.say("notes from %s ago", in.age(old))
	}
	return p, nil
}

func (in language) age(d time.Duration) string {
	switch {
	case d < time.Hour:
		return in.say("%d min", max(1, int(d.Minutes())))
	case d < 2*day:
		return in.say("%d h", int(d.Hours()))
	}
	return in.say("%d days", int(d/day))
}

// whatIsOn is the welcome's own look at the project, in pieces.
func (r *repo) whatIsOn(in language) (panelView, error) {
	facts, err := r.setup(in, true)
	if err != nil {
		return panelView{}, err
	}
	tree := panelPiece{Kind: "tree"}
	for _, one := range facts.parts {
		state := map[string]string{on: "done", wrong: "blocked"}[one.sign]
		if state == "" {
			state = "todo"
		}
		tree.Items = append(tree.Items, panelItem{State: state, Label: one.name, Detail: one.text})
	}
	view := panelView{Title: in.say("What is on")}
	if len(facts.todo) > 0 {
		view.Sections = append(view.Sections, panelSection{in.say("For you to do"), []panelPiece{{Kind: "text", Text: "- " + strings.Join(facts.todo, "\n- ")}}})
	}
	view.Sections = append(view.Sections, panelSection{in.say("In this project"), []panelPiece{tree}})
	return view, nil
}

func whatIsNew(in language) panelView {
	view := panelView{Title: in.say("What's new")}
	for n, c := range welcome.Latest(in == spanish) {
		if n == newsMax {
			break
		}
		title := in.say("relevio %s", c.Version)
		if last := len(view.Sections) - 1; last < 0 || view.Sections[last].Title != title {
			view.Sections = append(view.Sections, panelSection{Title: title, Pieces: []panelPiece{{Kind: "text"}}})
		}
		text := &view.Sections[len(view.Sections)-1].Pieces[0].Text
		*text = strings.TrimPrefix(*text+"\n- "+c.Text, "\n")
	}
	return view
}

// fill measures one block. A state that cannot be read whole says so next to what was
// read of it: "nothing waits for you" would be a guess.
func (r *repo) fill(name string, in language) ([]panelPiece, error) {
	measure := map[string]func(language) (panelPiece, error){
		"waiting": r.asked, "working": r.working, "open": r.openRows, "finished": r.finished, "computer": r.computer,
	}[name]
	p, err := measure(in)
	if err != nil {
		return nil, err
	}
	if name == "waiting" || name == "open" {
		s, err := r.readState()
		if err != nil {
			return nil, err
		}
		if s != nil && len(s.wrong) > 0 {
			broken := blockedIn(in.say("%s could not be read whole, something may be missing. Say \"look at the team mode\"", stateFile))
			if p.isNothing {
				return []panelPiece{broken}, nil
			}
			return []panelPiece{broken, p}, nil
		}
	}
	return []panelPiece{p}, nil
}

func nothingIn(words string) panelPiece {
	return panelPiece{Kind: "tree", Items: []panelItem{{State: "todo", Label: words}}, isNothing: true}
}

func blockedIn(words string) panelPiece {
	return panelPiece{Kind: "tree", Items: []panelItem{{State: "blocked", Label: words}}}
}

// cut keeps a text that others wrote to one short line, with nothing hidden in it.
func cut(s string, most int) string {
	s = base.Printable(strings.Join(base.Words(strings.NewReplacer("`", "", "**", "").Replace(s)), " "))
	if letters := []rune(s); len(letters) > most {
		return strings.TrimSpace(string(letters[:most-1])) + "…"
	}
	return s
}

// idOf is what a row is called, for a text that can end in the user's message box:
// nothing goes there that is not an ID.
func idOf(row map[string]string) string {
	if id := row["ID"]; taskID.FindString(id) == id && id != "" {
		return id
	}
	return ""
}

// oneList joins all that waits for the user where the first of it is: two lists would answer to the same keys, and
// one would forget what was marked in the other.
func oneList(sections []panelSection, in language) []panelSection {
	var first *panelPiece
	seen := map[string]bool{}
	var kept []panelSection
	for _, s := range sections {
		pieces := []panelPiece{}
		for _, p := range s.Pieces {
			if p.Kind != "questions" {
				pieces = append(pieces, p)
				continue
			}
			var fresh []panelQuestion
			for _, q := range p.Questions {
				if !seen[q.Text] {
					seen[q.Text] = true
					fresh = append(fresh, q)
				}
			}
			if first != nil {
				first.Questions = append(first.Questions, fresh...)
				continue
			}
			p.Questions = fresh
			first = &p
			pieces = append(pieces, panelPiece{Kind: "questions"}) // its place, filled below
		}
		if s.Pieces = pieces; len(pieces) > 0 {
			kept = append(kept, s)
		}
	}
	if first == nil {
		return kept
	}
	first.Shown, first.More = 0, ""
	if more := len(first.Questions) - panelQuestions; more > 0 {
		first.Shown, first.More = panelQuestions, in.say("%d more", more)
	}
	for _, s := range kept {
		for i := range s.Pieces {
			if s.Pieces[i].Kind == "questions" {
				s.Pieces[i] = *first
			}
		}
	}
	return kept
}

// offer gives a question its buttons, and always one for the user's own words: with only what the agent
// thought of, the user would have to agree with it. names is the question as the message has it.
func (q *panelQuestion) offer(in language, names string, answers ...string) {
	for i, label := range answers {
		q.Answers = append(q.Answers, panelAnswer{Label: label, Writes: names + label, IsAdvice: i == 0})
	}
	q.Answers = append(q.Answers, panelAnswer{Label: in.say("In my own words"), Writes: names, IsOpen: true})
}

// about names a question that has no ID. Its own words never begin the message: there, a "/" or a "!" is a command.
func (in language) about(question string) string { return in.say("About \"%s\": ", question) }

// contrary is the other side of a recommendation that begins with yes or no, "" when it is
// about something else.
func (in language) contrary(advice string) string {
	first, _, _ := strings.Cut(strings.ToLower(advice), " ")
	switch strings.TrimRight(first, ",.:;") {
	case "yes", "sí":
		return in.say("No")
	case "no":
		return in.say("Yes")
	}
	return ""
}

func (r *repo) asked(in language) (panelPiece, error) {
	s, err := r.readState()
	if err != nil {
		return panelPiece{}, err
	}
	p := panelPiece{Kind: "questions"}
	if s != nil {
		for _, row := range s.rows[waiting] {
			id := idOf(row)
			q := panelQuestion{Text: cut(strings.TrimSpace(id+" "+row["Question"]), panelText)}
			names := id + ": "
			if id == "" {
				names = in.about(q.Text)
			}
			var answers []string
			if advice := cut(row["Recommended"], panelText); !none(row["Recommended"]) {
				if utf8.RuneCountInString(advice) <= panelLabel {
					answers = append(answers, advice)
				} else {
					q.Detail = in.say("I recommend: %s", advice)
					answers = append(answers, in.say("What you recommend"))
				}
				if other := in.contrary(advice); other != "" {
					answers = append(answers, other)
				}
			}
			q.offer(in, names, answers...)
			if q.Detail != "" { // what is approved is in the message, in its own words
				q.Answers[0].Writes = names + cut(row["Recommended"], panelText)
			}
			p.Questions = append(p.Questions, q)
		}
	}
	if len(p.Questions) == 0 {
		return nothingIn(in.say("nothing waits for you")), nil
	}
	return p, nil
}

// panelStill is how long a session that wrote its handoff has to be still to count as over: many go on after it.
const panelStill = 15 * time.Minute

// workers are the open sessions of this project that are not over. One that wrote its handoff is, though its window
// is often left open, unless it leads, it is the one that asks, it went on since, or it left something running (which
// only Linux can tell).
func (r *repo) workers(s *projectState, running []base.Launched, files map[string]string) (ids []string, err error) {
	o := &opening{repo: r}
	isRecent := func(id string) bool {
		info, err := os.Stat(files[id])
		return err == nil && time.Since(info.ModTime()) < panelStill
	}
	for id := range o.openNow() {
		if !o.recorded(id) {
			continue
		}
		isBusy := id == os.Getenv("CLAUDE_CODE_SESSION_ID") || s != nil && s.leads(id) || isRecent(id) || slices.ContainsFunc(running, func(one base.Launched) bool { return one.Session == id })
		if !isBusy {
			if o.local == nil { // the first one that needs the handoffs, which are on every branch
				if err := r.known(); err != nil {
					return nil, err
				}
				if o.local, _, err = r.localHandoffs(); err != nil {
					return nil, err
				}
			}
			c, err := o.closing(id)
			if err != nil {
				return nil, err
			}
			if c.vouched != "" {
				continue
			}
		}
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids, nil
}

// working are those sessions, each with what it left running.
func (r *repo) working(in language) (panelPiece, error) {
	s, err := r.readState()
	if err != nil {
		return panelPiece{}, err
	}
	running, files := base.LaunchedBySessions(), transcripts(base.ConfigDir())
	ids, err := r.workers(s, running, files)
	if err != nil {
		return panelPiece{}, err
	}
	p := panelPiece{Kind: "tree"}
	for _, id := range ids {
		row := panelItem{State: "active", Label: cut(titleOf(files[id]), panelMeasured)}
		if row.Label == "" {
			row.Label = in.say("session %s", id[:min(8, len(id))])
		}
		if s != nil && s.leads(id) {
			row.Detail = in.say("in charge")
		}
		p.Items = append(p.Items, row)
		for _, one := range running {
			if one.Session == id {
				p.Items = append(p.Items, panelItem{State: "active", Label: cut(strings.Join(one.Names, "/"), panelMeasured), Detail: in.age(one.Age), Depth: 1})
			}
		}
	}
	if len(p.Items) == 0 {
		return nothingIn(in.say("nobody is working now")), nil
	}
	return p.shorten(in), nil
}

// titleOf looks only at the end: a long conversation has hundreds of megabytes, this
// runs while the user works, and Claude Code writes the name again as it goes on. One
// that is not there is "", and the session is called by its id.
func titleOf(transcript string) string {
	if transcript == "" {
		return ""
	}
	end, err := tailOf(transcript)
	if err != nil {
		return ""
	}
	if name := lastField(end, "customTitle"); name != "" {
		return name
	}
	return lastField(end, "aiTitle")
}

func (p panelPiece) shorten(in language) panelPiece {
	if more := len(p.Items) - panelRows; more > 0 {
		p.Items, p.More = p.Items[:panelRows], in.say("%d more", more)
	}
	return p
}

// openRows is the open work: the state's rows where there is a state, else the
// branches with work that is not on the main one.
func (r *repo) openRows(in language) (panelPiece, error) {
	p := panelPiece{Kind: "tree"}
	s, err := r.readState()
	if err != nil {
		return p, err
	}
	if s != nil {
		for _, row := range s.rows[openWork] {
			p.Items = append(p.Items, panelItem{State: "todo", Label: cut(strings.TrimSpace(idOf(row)+" "+row["What"]), panelMeasured)})
		}
	} else {
		if err := r.known(); err != nil {
			return p, err
		}
		if r.mainID == "" && !r.unborn {
			if r.badMain != "" {
				return blockedIn(in.say("the main branch is set to %s, which is not a branch. Say \"set the main branch\"", cut(r.badMain, panelLabel))), nil
			}
			return blockedIn(in.say("the main branch is not set. Say \"set the main branch\"")), nil
		}
		names := r.branchNames()
		if err := r.measure(names); err != nil {
			return p, err
		}
		for _, name := range names {
			if lane := r.lanes[name]; name != r.mainName && lane.state == open {
				p.Items = append(p.Items, panelItem{State: "todo", Label: cut(name, panelMeasured), Detail: in.say("%d commit(s)", len(lane.unmerged))})
			}
		}
	}
	if len(p.Items) == 0 {
		return nothingIn(in.say("nothing is open")), nil
	}
	return p.shorten(in), nil
}

// known reads the branches once in a run. A main branch that relevio cannot tell, as in
// a project with no remote, leaves mainID empty: that is said in its card, and the rest
// of the panel does not need it.
func (r *repo) known() error {
	if r.ids != nil {
		return nil
	}
	if err := r.loadRefs(); err != nil {
		return err
	}
	if err := r.resolveMain(""); err != nil {
		r.badMain, r.mainID, r.mainName = r.main, "", ""
	}
	return nil
}

// finished are the commits of the last day, on this branch and on the main one.
func (r *repo) finished(in language) (panelPiece, error) {
	p := panelPiece{Kind: "tree"}
	if err := r.known(); err != nil {
		return p, err
	}
	var from []string
	if head, err := base.Git(r.top, "rev-parse", "-q", "--verify", "HEAD"); err == nil && head != "" {
		from = append(from, head)
	}
	if r.mainID != "" {
		from = append(from, r.mainID)
	}
	if len(from) > 0 {
		args := append([]string{"--no-merges", "--since=24 hours ago", "--format=%h %s"}, from...)
		list, err := log(r.top, append(args, "--", ".", ":(exclude)"+folder)...)
		if err != nil {
			return p, base.Failf("git could not read the last commits: %v", err)
		}
		for _, line := range splitLines(list) {
			if line == "" {
				continue
			}
			id, subject, _ := strings.Cut(line, " ")
			p.Items = append(p.Items, panelItem{State: "done", Label: cut(subject, panelMeasured), Detail: id})
		}
	}
	if len(p.Items) == 0 {
		return nothingIn(in.say("nothing yet")), nil
	}
	const most = 5
	if more := len(p.Items) - most; more > 0 {
		p.Items, p.More = p.Items[:most], in.say("%d more, done", more)
	}
	return p, nil
}

func (r *repo) computer(in language) (panelPiece, error) {
	return computerIn(machine.Read(r.top), in), nil
}

func computerIn(now machine.Reading, in language) panelPiece {
	p := panelPiece{Kind: "tree"}
	add := func(name, value string, isBad bool) {
		state := "done"
		if isBad {
			state = "blocked"
		}
		p.Items = append(p.Items, panelItem{State: state, Label: in.say(name), Detail: value})
	}
	switch {
	case now.Battery >= 0 && now.Plugged == 1:
		add("battery", in.say("%d%%, plugged in", now.Battery), false)
	case now.Battery >= 0:
		add("battery", in.say("%d%%, on battery", now.Battery), now.Battery <= machine.LowBattery)
	}
	if now.Celsius >= 0 {
		add("processor", fmt.Sprintf("%d °C", now.Celsius), false) // it jumps in seconds: a high one alone says nothing
	}
	if now.MemFree >= 0 && now.MemTotal > 0 {
		add("memory free", fmt.Sprintf("%s / %s GB", machine.GB(now.MemFree), machine.GB(now.MemTotal)), false)
	}
	if now.DiskFree >= 0 {
		add("disk free", machine.GB(now.DiskFree)+" GB", now.DiskFree < machine.FullDisk)
	}
	if len(p.Items) == 0 {
		return nothingIn(in.say("not readable on this system"))
	}
	return p
}
