package hooks

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const firstPiece = 256 << 10

// lastAnswer reads the model, the tokens in context and the version of Claude Code from the main agent's
// last answer in a Claude Code transcript. Both come from the same record, read
// as JSON: the line that launches a subagent carries that subagent's "model",
// and the line that ends it carries its usage. This runs on every tool call and
// a transcript reaches tens of MB, so it is read from its end, in growing
// pieces, until one holds an answer.
func lastAnswer(transcript string) (used int64, model, version string, err error) {
	err = fromTheEnd(transcript, func(line []byte) (found bool) {
		used, model, version, found = answer(line)
		return found
	})
	return used, model, version, err
}

// fromTheEnd gives the lines of a file to read, the last one first, until it says
// it has found what it wanted.
func fromTheEnd(file string, read func(line []byte) bool) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	for piece := int64(firstPiece); ; piece *= 4 {
		start := max(info.Size()-piece, 0)
		data := make([]byte, info.Size()-start)
		n, err := f.ReadAt(data, start)
		if err != nil && err != io.EOF {
			return err
		}
		for _, line := range slices.Backward(bytes.Split(data[:n], []byte("\n"))) {
			if read(line) {
				return nil
			}
		}
		if start == 0 {
			return nil
		}
	}
}

// codexUsage reads what a Codex session holds in its context and the size of its
// window. Codex writes both after each answer of the model, so no table of models
// is needed (codex-rs/protocol, TokenUsageInfo, rust-v0.180.0). last_token_usage
// is the last call, which is the context; total_token_usage adds up every call.
func codexUsage(transcript string) (used, window int64, err error) {
	err = fromTheEnd(transcript, func(line []byte) bool {
		if !bytes.Contains(line, []byte(`"token_count"`)) {
			return false
		}
		var record struct {
			Type    string
			Payload struct {
				Type string
				Info *struct {
					Last struct {
						Total int64 `json:"total_tokens"`
					} `json:"last_token_usage"`
					Window int64 `json:"model_context_window"`
				}
			}
		}
		if json.Unmarshal(line, &record) != nil || record.Type != "event_msg" || record.Payload.Type != "token_count" ||
			record.Payload.Info == nil || record.Payload.Info.Last.Total <= 0 {
			return false
		}
		used, window = record.Payload.Info.Last.Total, max(record.Payload.Info.Window, 0)
		return true
	})
	return used, window, err
}

// answer reads one line of a transcript. Skipped: anything that is not an
// answer, a subagent's (isSidechain), the "<synthetic>" one Claude Code writes
// when a request fails, one with no usage, and a line that is not whole JSON.
// Maps and not structs, whose fields would also match "Model" or "TYPE".
func answer(line []byte) (used int64, model, version string, ok bool) {
	if !bytes.Contains(line, []byte(`"assistant"`)) {
		return 0, "", "", false
	}
	var record, message map[string]json.RawMessage
	var usage map[string]json.RawMessage
	if json.Unmarshal(line, &record) != nil || rawText(record["type"]) != "assistant" ||
		string(record["isSidechain"]) == "true" ||
		json.Unmarshal(record["message"], &message) != nil || json.Unmarshal(message["usage"], &usage) != nil {
		return 0, "", "", false
	}
	total := 0.0
	for _, field := range []string{"input_tokens", "cache_read_input_tokens", "cache_creation_input_tokens"} {
		raw := usage[field]
		if rawText(raw) == "" {
			continue // missing or null
		}
		var n float64
		if json.Unmarshal(raw, &n) != nil {
			return 0, "", "", false
		}
		total += n
	}
	model = rawText(message["model"])
	return int64(total), model, rawText(record["version"]), total > 0 && model != "<synthetic>"
}

// zcodeUsage reads the last count ZCode recorded for a session: the input and
// output of its last model call, which is what the context holds now. 0 means no
// call is recorded yet. A call that failed or was cancelled leaves a row with 0
// tokens, which says nothing about the context: the last real count still holds. Right
// after ZCode summarizes, it is the count from before, until the next call.
// The transcript ZCode names is a throwaway file with no usage in it
// (docs/2026-08-26_zcode-investigation.md).
func zcodeUsage(db, session string) (int64, error) {
	out, err := python(openZCodeDB+`row = con.execute(
    'SELECT computed_total_tokens FROM model_usage'
    ' WHERE session_id=? AND computed_total_tokens > 0 ORDER BY rowid DESC LIMIT 1',
    (sys.argv[2],)).fetchone()
print(row[0] if row else '')
`, db, session)
	if err != nil {
		return 0, err
	}
	used, _ := strconv.ParseInt(out, 10, 64)
	return used, nil
}

var (
	zcodeProvider = regexp.MustCompile(`^[a-z0-9_-]+/`)
	zcodeEffort   = regexp.MustCompile(`-(low|high|max)$`)
)

// zcodeModel undoes the id ZCode composes, "builtin:zai/GLM-5.3-max". The
// provider is not part of the model's name, and low, high and max are effort
// levels of one model with one window (docs.z.ai/guides/llm/glm-5.3, read
// 2026-09-13), so taking them off is not a guess about an unknown model.
func zcodeModel(id string) string {
	id = strings.TrimPrefix(lower(id), "builtin:")
	return zcodeEffort.ReplaceAllString(zcodeProvider.ReplaceAllString(id, ""), "")
}

// lower changes only A to Z, whatever else is in the text.
func lower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

// zcodeWindowOf is the window ZCode gives a model, which can be smaller than the
// model's own: it summarizes GLM-5.4 at 460k of its 500k, so the marks measured
// against 1M came too late (ZCode 4.2.1's log and its zcode-builtin.json, read
// 2026-12-28).
func zcodeWindowOf(model string) int64 {
	switch model {
	case "glm-5.3", "glm-5.4":
		return 500_000
	}
	return windowOf(model)
}

// windowOf is the context window of a model, or 0 when relevio does not know it
// (Anthropic's catalog as of 2026-12, Z.ai's as of 2026-12-28). 0 is never replaced
// by a likely size: a wrong one either cries STOP at a real 20% or stays silent
// past a real 100%.
func windowOf(model string) int64 {
	has := func(names ...string) bool {
		for _, n := range names {
			if strings.Contains(model, n) {
				return true
			}
		}
		return false
	}
	switch {
	// The [1m] tag goes first: it outranks the name of the family.
	case has("[1m]", "fable", "mythos", "opus-5", "sonnet-5", "haiku-5",
		"opus-4-6", "opus-4-7", "opus-4-8", "sonnet-4-6"):
		return 1_000_000
	case has("haiku-4-5"):
		return 200_000
	}
	// GLM ids are matched whole: its variants differ in window (4.5-air has 128k).
	switch model {
	case "glm-5.2", "glm-5.3", "glm-5.3-flash", "glm-5.3-flashx", "glm-5.4":
		return 1_000_000
	case "glm-5.1", "glm-5", "glm-4.7", "glm-4.6":
		return 200_000
	}
	return 0
}
