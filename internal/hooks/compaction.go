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

	"github.com/compota334/relevio/internal/base"
)

// Does Claude Code summarize this session on its own? relevio turns that off
// (install.sh, or session-start for a plugin): a summary destroys the detail a
// handoff needs. A settings file relevio does not write can turn it back on, and
// the conversation is then summarized as it nears the AUTO-COMPACT WINDOW, which
// can sit far below the model's own: since Claude Code v2.1.334 (2026-12-01) the
// "auto" window is near 400K on most 1M models.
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
	models object          // the autoCompactWindow of each model in modelSettings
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
	type place struct{ name, file string }
	places := []place{
		{"legacy", base.EnvPath("CLAUDE_CONFIG_DIR", base.HomeDir()) + "/.claude.json"},
		{"user", base.ConfigDir() + "/settings.json"},
		{"project", project + "/.claude/settings.json"},
		{"local", project + "/.claude/settings.local.json"},
	}
	for _, f := range managedFiles() {
		places = append(places, place{"managed", f})
	}
	var layers []layer
	decided := false
	for _, at := range slices.Backward(places) {
		if at.name == "legacy" && decided || !isFile(at.file) {
			continue
		}
		data, err := os.ReadFile(at.file)
		mention := "autoCompact"
		if at.name == "legacy" {
			mention = `"autoCompactEnabled"` // it has other keys that start the same
		}
		if err != nil || !bytes.Contains(data, []byte(mention)) {
			continue
		}
		o, ok := parseObject(data)
		if !ok {
			continue
		}
		l := layer{name: at.name, file: at.file}
		if v, _ := o.get("autoCompactEnabled"); string(v) == "true" || string(v) == "false" {
			on := string(v) == "true"
			l.on, decided = &on, true
		}
		// The legacy file holds only the switch.
		if at.name != "legacy" {
			if v, _ := o.get("autoCompactWindow"); string(v) != "null" {
				l.window = v
			}
			settings, _ := o.get("modelSettings")
			models, _ := parseObject(settings)
			for _, m := range models {
				entry, _ := parseObject(m.value)
				if v, ok := entry.get("autoCompactWindow"); ok {
					l.models.set(m.key, v)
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
		if m.key == model {
			return m.value
		}
		if canonical(m.key) == model {
			found = m.value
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

func truthy(variable string) bool {
	switch lower(os.Getenv(variable)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// compactionNote works out whether the conversation will be summarized, moves
// the meter's window so its marks arrive first, and leaves the note for the
// agent, once per session. With no window known and the note already said there
// is nothing to do; with one it runs on every call, because /autocompact in the
// middle of a session must move the marks at once.
func (m *meter) compactionNote(project string) {
	if !isClaude(m.host) || truthy("DISABLE_COMPACT") || truthy("DISABLE_AUTO_COMPACT") ||
		m.limit == 0 && m.marks.said("compact") {
		return
	}
	c, on := resolveCompaction(settingsLayers(project), m.model)
	if !on {
		return
	}
	fix := `set "autoCompactEnabled": false in that file`
	switch c.layer {
	case "managed":
		fix = `ask whoever manages that file to set "autoCompactEnabled": false (managed settings win over every other settings file)`
	case "default":
		fix = `set "autoCompactEnabled": false in the user's or the project's settings.json`
	}
	what, tell := "", "Tell the user in one line; to prevent the summary, "+fix+"."
	if c.window == 0 {
		// Claude Code takes that size from Anthropic's servers, per model and
		// account. No number is guessed: the note says the summary may come first.
		of := ""
		if m.limit > 0 {
			of = " of " + num(m.limit) + " tokens"
		}
		what = `Its auto-compact window is on "auto" (` + c.why + `): Claude Code takes that size from Anthropic for each model, and since Claude Code v2.1.334 it is near 400K tokens on most 1M-token models. relevio cannot read it and will not guess it, so the percentages it reports are measured against the model's full context window` + of + `, and Claude Code may summarize this conversation long before they reach the marks where relevio asks for the handoff.`
		tell = "Tell the user in one line, with the two fixes: " + fix + `, or give the window an explicit size ("autoCompactWindow": "1M" in settings, or /autocompact 1M) so relevio can measure against it.`
	} else {
		window, why := c.window, c.why
		text := os.Getenv("CLAUDE_AUTOCOMPACT_PCT_OVERRIDE")
		if pct, ok := wholeNumber(text); ok && pct >= 1 && pct <= 100 {
			window = window * pct / 100
			why += ", triggered at " + text + "% by CLAUDE_AUTOCOMPACT_PCT_OVERRIDE"
		}
		size, full := num(window), num(m.limit)
		switch {
		case m.limit == 0:
			what = "Claude Code will summarize this conversation as it nears its auto-compact window of " + size + " tokens (" + why + ")."
		case window >= m.limit:
			what = "Claude Code will summarize this conversation as it nears its auto-compact window of " + size + " tokens (" + why + "), and the percentages relevio reports stay on the " + full + "-token context window."
		case m.used < window:
			what = "Claude Code will summarize this conversation as it nears its auto-compact window of " + size + " tokens (" + why + "), before the model's " + full + "-token context window fills. The percentages relevio reports are therefore measured against " + size + " tokens, so every report and the handoff request arrive before that summary."
			m.limit, m.markedAgainst = window, window
		default:
			// Already past it: Claude Code keeps a resumed conversation on its
			// full window until it compacts, so the limit stays. The marks stay
			// on the smaller one: a session that grew to here was measured
			// against it, and new marks would follow its 99% STOP with a calm
			// "40%, no action needed".
			m.markedAgainst = window
			what = "Its auto-compact window is " + size + " tokens (" + why + "), and this conversation is already past it (Claude Code keeps a resumed conversation on the full window until it compacts), so the percentages relevio reports stay on the " + full + "-token context window and Claude Code may summarize it at any moment."
		}
	}
	if m.marks.once("compact") {
		m.note = "relevio: automatic compaction is ON in this session: " + c.source +
			" turns it on (relevio sets it off, because a summary destroys the detail a handoff needs). " + what + " " + tell
	}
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
