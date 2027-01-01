package hooks

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/compota334/relevio/internal/settings"
	"github.com/compota334/relevio/internal/welcome"
)

// Does Claude Code summarize this session on its own? It does unless the user said
// yes to relevio turning that off, or did it themselves. The conversation is then
// summarized as it nears the AUTO-COMPACT WINDOW, which can sit far below the
// model's own, and a handoff has to be asked for before that: a summary destroys
// the detail it needs.
//
// This mirrors Claude Code 2.1.321 (read in its program, 2026-12-15). A session
// started with its --settings or --autocompact options may compact elsewhere: a
// hook cannot see them.

// layer is one settings file, as far as compaction goes.
type layer struct {
	name   string // legacy, user, project, local or managed
	file   string
	on     *bool           // autoCompactEnabled, nil when it is not a boolean
	window json.RawMessage // autoCompactWindow, nil when it is not set
	models settings.Object // the autoCompactWindow of each model in modelSettings
}

// compaction is what the layers add up to when it is on.
type compaction struct {
	layer  string // the layer that turned it on, or "default"
	source string // its file, or why it is on
	window int64  // 0 when it is on "auto", which relevio cannot read
	why    string // what set the window
}

// settingsLayers reads every layer, the lowest first. A file that is not a JSON
// object is skipped, as Claude Code skips it.
//
// This runs on every tool call, and the legacy file holds everything Claude Code
// remembers: hundreds of KB, or megabytes. It has only the switch, so it is not
// even opened once a higher layer decided that.
func settingsLayers(project string) []layer {
	places := settings.Places(project)
	var layers []layer
	decided := false
	for _, at := range slices.Backward(places) {
		if at.Name == "legacy" && decided {
			continue
		}
		data, err := at.Read()
		mention := "autoCompact"
		if at.Name == "legacy" {
			mention = `"autoCompactEnabled"` // it has other keys that start the same
		}
		if err != nil || !bytes.Contains(data, []byte(mention)) {
			continue
		}
		o, ok := settings.Parse(data)
		if !ok {
			continue
		}
		l := layer{name: at.Name, file: at.File}
		if v, _ := o.Get("autoCompactEnabled"); string(v) == "true" || string(v) == "false" {
			on := string(v) == "true"
			l.on, decided = &on, true
		}
		// The legacy file holds only the switch.
		if at.Name != "legacy" {
			if v, _ := o.Get("autoCompactWindow"); string(v) != "null" {
				l.window = v
			}
			perModel, _ := o.Get("modelSettings")
			models, _ := settings.Parse(perModel)
			for _, m := range models {
				entry, _ := settings.Parse(m.Value)
				if v, ok := entry.Get("autoCompactWindow"); ok {
					l.models.Set(m.Key, v)
				}
			}
		}
		layers = append(layers, l)
	}
	slices.Reverse(layers)
	return layers
}

// resolveCompaction applies Claude Code's precedence. The highest layer with the
// switch decides, and it is on when none has it. For the window: the variable,
// then the model's own entry, then the general value. A layer with a general
// value drops the entries of the layers below it; one without adds its own.
func resolveCompaction(layers []layer, model string) (c compaction, on bool) {
	c = compaction{layer: "default", source: "Claude Code itself (no settings file sets autoCompactEnabled, and it defaults to on)"}
	var general, own json.RawMessage
	var generalFile, ownFile string
	model = canonical(model)
	enabled := true
	for _, l := range layers {
		if l.on != nil {
			c.layer, c.source, enabled = l.name, l.file, *l.on
		}
		if l.window != nil {
			general, generalFile = l.window, l.file
			own, ownFile = nil, ""
		}
		if v := l.forModel(model); v != nil {
			own, ownFile = v, l.file
		}
	}
	if !enabled {
		return compaction{}, false
	}
	env := encode(os.Getenv("CLAUDE_CODE_AUTO_COMPACT_WINDOW"), "")
	switch {
	case windowSize(env, false) > 0:
		c.window, c.why = windowSize(env, false), "CLAUDE_CODE_AUTO_COMPACT_WINDOW"
	case own != nil:
		c.window, c.why = windowSize(own, true), "modelSettings for "+model+" in "+ownFile
	case general != nil:
		c.window, c.why = windowSize(general, true), "autoCompactWindow in "+generalFile
	default:
		c.why = "no setting gives it a size"
	}
	return c, true
}

// forModel is the layer's window for a canonical name. The entry written with
// that very name wins over its other spellings.
func (l layer) forModel(model string) json.RawMessage {
	var found json.RawMessage
	for _, m := range l.models {
		if m.Key == model {
			return m.Value
		}
		if canonical(m.Key) == model {
			found = m.Value
		}
	}
	return found
}

var spellings = []*regexp.Regexp{
	regexp.MustCompile(`\[1m\]$`),
	regexp.MustCompile(`^(global|us|eu|apac)\.`),
	regexp.MustCompile(`^anthropic\.`),
	regexp.MustCompile(`-v[0-9]+(:[0-9]+)?$`),
	regexp.MustCompile(`@[0-9]{8}$`),
	regexp.MustCompile(`-[0-9]{8}$`),
}

// canonical takes a model's dated, [1m], Bedrock and Vertex spellings to one.
func canonical(model string) string {
	model = lower(model)
	for _, s := range spellings {
		model = s.ReplaceAllString(model, "")
	}
	return model
}

// windowSize reads a size as Claude Code does: tokens, with an optional k or M,
// kept between 100K and 1M. In settings (thousands) a bare text from 100 to 1000
// means thousands. 0 is "auto", or something that is not a size.
func windowSize(raw json.RawMessage, thousands bool) int64 {
	var n float64
	var s string
	if json.Unmarshal(raw, &s) == nil {
		s = lower(strings.TrimSpace(s))
		digits, times := s, 1.0
		if strings.HasSuffix(s, "m") {
			digits, times = s[:len(s)-1], 1e6
		} else if strings.HasSuffix(s, "k") {
			digits, times = s[:len(s)-1], 1e3
		}
		if json.Unmarshal([]byte(digits), &n) != nil {
			return 0
		}
		if thousands && times == 1 && n >= 100 && n <= 1000 {
			times = 1e3
		}
		n *= times
	} else if json.Unmarshal(raw, &n) != nil {
		return 0
	}
	if n < 1 {
		return 0
	}
	return int64(min(max(math.Floor(n), 100_000), 1_000_000))
}

// autoWindow is where "auto" puts the window on most 1M models since Claude Code
// v2.1.334 (2026-12-01). The real size comes from Anthropic, per model and account,
// and relevio cannot read it. Measuring against this one is an estimate, and is said
// to be: against the full window the handoff would be asked for after the summary.
const autoWindow = 400_000

// unknownWindow is the window Claude Code gives a model that it does not know,
// whatever the model's own and the settings are.
const unknownWindow = 200_000

// knows says whether a version of Claude Code has the model in its tables. 2.1.316
// has none of these and summarized claude-opus-5-6 well before 367K; 2.1.354 has them
// (both programs read 2027-01-01). Between the two, or with no version, it cannot be
// told, and the smaller window is the one that does not come too late.
func knows(version, model string) bool {
	switch canonical(model) {
	case "claude-opus-5-6", "claude-sonnet-5-6", "claude-fable-5-2", "claude-mythos-5-2":
		return strings.Contains(lower(model), "[1m]") || !welcome.Older(version, "2.1.354")
	}
	return true
}

// summaryAt is the size where a summary is expected, and why. Estimates that this
// session already passed with no summary were wrong, and are left behind.
func (m *meter) summaryAt(c compaction) (window int64, why string, estimated bool) {
	type size struct {
		window    int64
		why       string
		estimated bool
	}
	var sizes []size
	if !knows(m.version, m.model) {
		sizes = append(sizes, size{unknownWindow, "this version of Claude Code may not know this model, and then gives it this size: an estimate", true})
	}
	if c.window > 0 {
		sizes = append(sizes, size{c.window, c.why, false})
	} else {
		sizes = append(sizes, size{autoWindow, `it is on "auto": ` + c.why + ", and near this size on most 1M-token models: an estimate, because relevio cannot read the real one", true})
	}
	for _, s := range sizes {
		if s.estimated && (s.window >= m.limit || m.marks.said(larger(s.window))) {
			continue
		}
		return s.window, s.why, s.estimated
	}
	return m.limit, `it is on "auto": ` + c.why, false
}

func larger(window int64) string { return "compact-larger-" + num(window) }

// compactionNote works out whether the conversation will be summarized, moves
// the meter's window so its marks arrive first, and leaves the note for the
// agent, once per session. With no window known and the note already said there
// is nothing to do; with one it runs on every call, because /autocompact in the
// middle of a session must move the marks at once.
func (m *meter) compactionNote(project string) {
	if settings.SummariesDisabled() || m.limit == 0 && m.marks.said("compact") {
		return
	}
	c, on := resolveCompaction(settingsLayers(project), m.model)
	if !on {
		return
	}
	full := num(m.limit)
	window, why, estimated := c.window, c.why, false
	passed := ""
	text := os.Getenv("CLAUDE_AUTOCOMPACT_PCT_OVERRIDE")
	pct, ok := wholeNumber(text)
	ok = ok && pct >= 1 && pct <= 100
	for m.limit > 0 {
		whole := int64(0)
		whole, why, estimated = m.summaryAt(c)
		window = whole
		if ok {
			window = whole * pct / 100
			why += ", triggered at " + text + "% by CLAUDE_AUTOCOMPACT_PCT_OVERRIDE"
		}
		if !estimated || m.used < window {
			break
		}
		// Past an estimate with no summary: it was wrong here, for good.
		if !m.marks.once(larger(whole)) && !m.marks.said(larger(whole)) {
			estimated = false // it cannot be written down, and must not go round for ever
			break
		}
		passed = "No summary came at " + num(window) + " tokens, where relevio expected it, so the window of this conversation is larger and there is more room than the last reports said. "
	}
	size := num(window)
	what := "Claude Code will summarize this conversation as it nears its auto-compact window of " + size + " tokens (" + why + ")"
	switch {
	case window == 0:
		what = "Claude Code will summarize this conversation at a size that relevio cannot read (" + why + "), so the summary may come before you see the window as nearly full."
	case m.limit == 0:
		what += "."
	case window >= m.limit:
		what += ", and the percentages relevio reports stay on the " + full + "-token context window."
	case m.used < window:
		what += ", before the model's " + full + "-token context window fills. The percentages relevio reports are therefore measured against " + size + " tokens, so every report and the handoff request arrive before that summary."
		m.limit, m.markedAgainst, m.estimated = window, window, estimated
	default:
		// Already past it: Claude Code keeps a resumed conversation on its
		// full window until it compacts, so the limit stays. The marks stay
		// on the smaller one: a session that grew to here was measured
		// against it, and new marks would follow its 99% STOP with a calm
		// "40%, no action needed".
		m.markedAgainst = window
		what = "Its auto-compact window is " + size + " tokens (" + why + "), and this conversation is already past it (Claude Code keeps a resumed conversation on the full window until it compacts), so the percentages relevio reports stay on the " + full + "-token context window and Claude Code may summarize it at any moment."
	}
	if !m.marks.once("compact") {
		if passed != "" {
			m.note = "relevio: " + passed + what + " If you were asked to close this session and did not yet, the user decides whether to close it or to go on."
		}
		return
	}
	m.note = "relevio: automatic summaries (auto-compact) are ON in this session, set by " + c.source + ". " + passed + what + " " + aboutSummaries(c, project)
}

// aboutSummaries is what to do about them. Only somebody who asked relevio to turn
// them off has to hear that they are on: for anybody else it is their decision, or one
// that the welcome asks them about.
func aboutSummaries(c compaction, project string) string {
	states, err := settings.Look(project)
	if err != nil {
		return "Tell the user in one line: " + err.Error()
	}
	for _, s := range states {
		if s.Choice != settings.Whole || s.Answer != settings.Yes || s.Edited {
			continue
		}
		fix := `set "autoCompactEnabled": false in that file`
		if c.layer == "managed" {
			fix = `ask whoever manages that file to set "autoCompactEnabled": false (managed settings win over every other settings file)`
		}
		return "The user had asked for no automatic summaries, and that setting wins over theirs: tell them in one line, with how to prevent it: " + fix + "."
	}
	return "Nobody has to be told: do not suggest turning them off."
}

func num(n int64) string { return strconv.FormatInt(n, 10) }

// wholeNumber reads digits and nothing else: no sign, no spaces.
func wholeNumber(s string) (int64, bool) {
	if strings.Trim(s, "0123456789") != "" {
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil
}
