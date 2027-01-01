package hooks

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// sandbox points every place the hooks read or write at a throwaway folder.
func sandbox(t *testing.T) string {
	t.Helper()
	dir := filepath.ToSlash(t.TempDir())
	for name, value := range map[string]string{
		"HOME": dir, "USERPROFILE": dir, "XDG_CACHE_HOME": dir + "/cache",
		"CLAUDE_CONFIG_DIR": dir + "/cfg", "RELEVIO_MANAGED_DIR": dir + "/managed",
		"CLAUDE_PROJECT_DIR": dir + "/project", "RELEVIO_SCRIPTS_DIR": "", "RELEVIO_ZCODE_DB": "",
		"CLAUDE_PLUGIN_ROOT": "", "CLAUDE_CONTEXT_LIMIT": "", "CLAUDE_CONTEXT_WARN": "", "RELEVIO_DEBUG": "",
		"DISABLE_COMPACT": "", "DISABLE_AUTO_COMPACT": "", "CLAUDE_CODE_AUTO_COMPACT_WINDOW": "",
		"CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "",
	} {
		t.Setenv(name, value)
	}
	return dir
}

func write(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func asWindows(t *testing.T) {
	was := base.OnWindows
	base.OnWindows = true
	t.Cleanup(func() { base.OnWindows = was })
}

func TestWindowOf(t *testing.T) {
	for model, want := range map[string]int64{
		"claude-opus-5-6": 1_000_000, "claude-sonnet-5-6": 1_000_000, "claude-haiku-5-5": 1_000_000,
		"claude-fable-5-2": 1_000_000, "claude-opus-4-8": 1_000_000, "us.anthropic.claude-sonnet-4-6-v1:0": 1_000_000,
		"claude-haiku-4-5-20251001": 200_000, "claude-haiku-4-5[1m]": 1_000_000, "claude-opus-4-5": 0,
		"glm-5.3": 1_000_000, "glm-5.4": 1_000_000, "glm-5.4-air": 0, "glm-4.7": 200_000, "glm-4.6": 200_000, "glm-4.5-air": 0, "glm-5.2-air": 0, "claude-haiku-9": 0, "": 0,
	} {
		if got := windowOf(model); got != want {
			t.Errorf("windowOf(%q) = %d, want %d", model, got, want)
		}
	}
}

func TestZcodeWindowOf(t *testing.T) {
	for model, want := range map[string]int64{"glm-5.4": 500_000, "glm-5.3": 500_000, "glm-5.3-flash": 1_000_000, "glm-4.6": 200_000, "x": 0} {
		if got := zcodeWindowOf(model); got != want {
			t.Errorf("zcodeWindowOf(%q) = %d, want %d", model, got, want)
		}
	}
}

func TestZcodeModel(t *testing.T) {
	for id, want := range map[string]string{
		"builtin:zai/GLM-5.3-max": "glm-5.3", "zai-api/GLM-5.4-high": "glm-5.4", "builtin:GLM-4.6": "glm-4.6", "zai/glm-5.2-high": "glm-5.2",
		"builtin:zai/GLM-4.5-air": "glm-4.5-air", "": "",
	} {
		if got := zcodeModel(id); got != want {
			t.Errorf("zcodeModel(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestWindowSize(t *testing.T) {
	for _, c := range []struct {
		raw       string
		thousands bool
		want      int64
	}{
		{`"400k"`, true, 400_000}, {`"1M"`, true, 1_000_000}, {`"1.5m"`, true, 1_000_000}, {`" 300K "`, false, 300_000},
		{`"400"`, true, 400_000}, {`"400"`, false, 100_000}, {`400`, true, 100_000}, {`250000`, true, 250_000},
		{`"auto"`, true, 0}, {`0`, true, 0}, {`null`, true, 0}, {`false`, true, 0}, {`"m"`, true, 0}, {`""`, true, 0}, {`{}`, true, 0},
	} {
		if got := windowSize(json.RawMessage(c.raw), c.thousands); got != c.want {
			t.Errorf("windowSize(%s, %v) = %d, want %d", c.raw, c.thousands, got, c.want)
		}
	}
}

func TestCompactionPrecedence(t *testing.T) {
	const legacy, user, project, local = "cfg/.claude.json", "cfg/settings.json", "project/.claude/settings.json", "project/.claude/settings.local.json"
	const managed, dropin, remote = "managed/managed-settings.json", "managed/managed-settings.d/50.json", "cfg/remote-settings.json"
	on, off := `{"autoCompactEnabled":true}`, `{"autoCompactEnabled":false}`
	model := func(size string) string {
		return `{"modelSettings":{"claude-opus-5-6[1m]":{"autoCompactWindow":"` + size + `"}}}`
	}
	for name, c := range map[string]struct {
		files  map[string]string
		env    string
		on     bool
		layer  string
		window int64
	}{
		"no file at all":                   {nil, "", true, "default", 0},
		"user over legacy":                 {map[string]string{legacy: on, user: off}, "", false, "", 0},
		"project over user":                {map[string]string{user: off, project: on}, "", true, "project", 0},
		"local over project":               {map[string]string{project: on, local: off}, "", false, "", 0},
		"managed over local":               {map[string]string{local: off, managed: on}, "", true, "managed", 0},
		"drop-in over managed":             {map[string]string{managed: on, dropin: off}, "", false, "", 0},
		"remote over drop-in":              {map[string]string{dropin: off, remote: on}, "", true, "managed", 0},
		"a file that is not JSON":          {map[string]string{user: off, local: `{"autoCompactEnabled":true`}, "", false, "", 0},
		"a switch that is not a boolean":   {map[string]string{user: off, local: `{"autoCompactEnabled":"true"}`}, "", false, "", 0},
		"the model over the general value": {map[string]string{user: `{"autoCompactWindow":"600k","modelSettings":{"claude-opus-5-6":{"autoCompactWindow":"400k"}}}`}, "", true, "default", 400_000},
		"a general value drops lower ones": {map[string]string{user: model("400k"), project: `{"autoCompactWindow":"600k"}`}, "", true, "default", 600_000},
		"a layer without one adds its own": {map[string]string{user: `{"autoCompactWindow":"600k"}`, project: model("400k")}, "", true, "default", 400_000},
		"the variable over everything":     {map[string]string{user: model("400k")}, "500k", true, "default", 500_000},
		"a variable on auto is no size":    {map[string]string{user: model("400k")}, "auto", true, "default", 400_000},
		"legacy holds no window":           {map[string]string{legacy: `{"autoCompactWindow":"400k"}`}, "", true, "default", 0},
		"the exact name over a spelling":   {map[string]string{user: `{"modelSettings":{"claude-opus-5-6":{"autoCompactWindow":"400k"},"claude-opus-5-6[1m]":{"autoCompactWindow":"700k"}}}`}, "", true, "default", 400_000},
	} {
		t.Run(name, func(t *testing.T) {
			dir := sandbox(t)
			for file, text := range c.files {
				write(t, dir+"/"+file, text)
			}
			t.Setenv("CLAUDE_CODE_AUTO_COMPACT_WINDOW", c.env)
			got, on := resolveCompaction(settingsLayers(dir+"/project"), "claude-opus-5-6-20261101")
			if on != c.on || got.layer != c.layer || got.window != c.window {
				t.Errorf("on %v, layer %q, window %d; want %v, %q, %d", on, got.layer, got.window, c.on, c.layer, c.window)
			}
		})
	}
}

func TestWindowsPaths(t *testing.T) {
	asWindows(t)
	for in, want := range map[string]string{
		`C:\Users\Ana B\.claude`: "C:/Users/Ana B/.claude", "/c/Users/ana": "C:/Users/ana", "/d": "D:/",
		"/usr/bin": "/usr/bin", "C:/x": "C:/x", "": "",
	} {
		if got := base.Slash(in); got != want {
			t.Errorf("base.Slash(%q) = %q, want %q", in, got, want)
		}
	}
	sandbox(t)
	t.Setenv("CLAUDE_CONFIG_DIR", `C:\cfg`)
	if got := base.ConfigDir(); got != "C:/cfg" {
		t.Error(got)
	}
	p := payload{"transcript_path": json.RawMessage(`"C:\\Temp\\zcode-claude-hook-1\\t.jsonl"`)}
	if got := hostOf(p); got != zcode {
		t.Errorf("a ZCode transcript path gives host %q", got)
	}
}

func TestWhatIsArchived(t *testing.T) {
	if !archives(script, "/t.jsonl") || !archives(plugin, "/t.jsonl") {
		t.Error("a Claude Code session is left out")
	}
	if archives(zcode, "/t.jsonl") || archives(codex, "/t.jsonl") || archives(script, "") {
		t.Error("a session that is not Claude Code's is archived")
	}
}

func TestOneMarkForManyCallers(t *testing.T) {
	sandbox(t)
	var wins atomic.Int32
	var wait sync.WaitGroup
	for range 64 {
		wait.Go(func() {
			m, ok := openMarks("a/b ñ")
			if !ok {
				t.Error("the marks folder was refused")
			}
			if m.once("hard-1000000") {
				wins.Add(1)
			}
		})
	}
	wait.Wait()
	if wins.Load() != 1 {
		t.Errorf("%d callers got the mark", wins.Load())
	}
	if !isFile(marksDir() + "/claude-ctx-warn-a_b__-hard-1000000") {
		t.Error("the mark has another name")
	}
}

func TestPrune(t *testing.T) {
	dir := t.TempDir()
	for name, days := range map[string]int{"new": 0, "two": 2, "three": 3} {
		write(t, dir+"/"+name, "")
		at := time.Now().Add(-time.Duration(days)*24*time.Hour - time.Hour)
		if err := os.Chtimes(dir+"/"+name, at, at); err != nil {
			t.Fatal(err)
		}
	}
	prune(dir, 2)
	if !isFile(dir+"/new") || !isFile(dir+"/two") || isFile(dir+"/three") {
		t.Error("only the file over two whole days old should go")
	}
}

func TestLastAnswerAcrossPieces(t *testing.T) {
	line := `{"type":"assistant","message":{"model":"claude-opus-5-6","usage":{"input_tokens":7}}}`
	for _, after := range []int{0, 10, base.FirstPiece - len(line), base.FirstPiece, 5 * base.FirstPiece} {
		file := filepath.Join(t.TempDir(), "t.jsonl")
		write(t, file, line+"\n"+strings.Repeat("x", after)+"\n")
		if used, model, _, err := lastAnswer(file); used != 7 || model != "claude-opus-5-6" || err != nil {
			t.Errorf("with %d bytes after it: %d, %q, %v", after, used, model, err)
		}
	}
}

func TestMeterSpeaksOncePerBand(t *testing.T) {
	dir := sandbox(t)
	write(t, dir+"/cfg/settings.json", `{"autoCompactEnabled":false}`)
	write(t, dir+"/t.jsonl", `{"type":"assistant","message":{"model":"claude-opus-5-6","usage":{"input_tokens":810000}}}`+"\n")
	input := []byte(`{"session_id":"s","transcript_path":"` + dir + `/t.jsonl"}`)
	var first, second bytes.Buffer
	if err := contextWarn(parsePayload(input), &first); err != nil {
		t.Fatal(err)
	}
	if err := contextWarn(parsePayload(input), &second); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(first.String(), "Time to close the session") || second.Len() != 0 {
		t.Errorf("first %q, second %q", first.String(), second.String())
	}
}

// With the summaries on, which is what everybody has who did not say yes, the handoff
// has to be asked for before one comes, and the texts have to be true.
func TestTheHandoffComesBeforeTheSummary(t *testing.T) {
	dir := sandbox(t)
	version := "2.1.354"
	say := func(session string, used int) string {
		t.Helper()
		write(t, dir+"/t.jsonl", `{"type":"assistant","version":"`+version+`","message":{"model":"claude-opus-5-6","usage":{"input_tokens":`+strconv.Itoa(used)+`}}}`+"\n")
		var out bytes.Buffer
		if err := contextWarn(parsePayload([]byte(`{"session_id":"`+session+`","transcript_path":"`+dir+`/t.jsonl"}`)), &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	has := func(got string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Errorf("%q is not in: %s", want, got)
			}
		}
	}
	has(say("a", 50_000), "summaries (auto-compact) are ON", "an estimate", "of 400000 tokens", "Nobody has to be told")
	has(say("a", 325_000), "Time to close the session")
	// A summary empties the window, and the reports start again.
	var out bytes.Buffer
	if err := sessionStart(parsePayload([]byte(`{"source":"compact","session_id":"a","transcript_path":"`+dir+`/t.jsonl"}`)), &out); err != nil {
		t.Fatal(err)
	}
	has(say("a", 325_000), "Time to close the session")
	// Nothing stops for an estimate, and one that was wrong is corrected.
	has(say("a", 365_000), "nearly full")
	if got := say("a", 398_000); got != "" {
		t.Errorf("it stops for an estimate: %s", got)
	}
	has(say("a", 405_000), "the window of this conversation is larger", "of 1000000 tokens")
	has(say("a", 810_000), "81% of your context window used", "Time to close the session")

	// A Claude Code that does not know the model gives it 200k, and summarizes sooner.
	version = "2.1.316"
	has(say("old", 50_000), "may not know this model", "of 200000 tokens")
	has(say("old", 161_000), "Time to close the session")
	has(say("old", 205_000), "No summary came at 200000", "of 400000 tokens")
	has(say("old", 325_000), "Time to close the session")
	version = ""
	has(say("no-version", 50_000), "of 200000 tokens")
	version = "2.1.354"

	// Only who asked for no summaries hears that something else turns them on.
	for _, answer := range []struct{ said, user, want string }{
		{"yes", "false", "The user had asked for no automatic summaries"}, {"yes", "true", "Nobody has to be told"}, {"no", "true", "Nobody has to be told"},
	} {
		write(t, dir+"/cfg/relevio.json", `{"no-summaries":{"answer":"`+answer.said+`"}}`)
		write(t, dir+"/cfg/settings.json", `{"autoCompactEnabled":`+answer.user+`,"precomputeCompactionEnabled":false,"idleCompaction":false}`)
		write(t, dir+"/project/.claude/settings.local.json", `{"autoCompactEnabled":true}`)
		has(say("s-"+answer.said+answer.user, 50_000), answer.want)
	}
}

func TestCodexIsReadFromItsOwnRecords(t *testing.T) {
	dir := sandbox(t)
	t.Setenv("PLUGIN_ROOT", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", dir)
	file := dir + "/rollout-2026-12-28T10-00-00-0199.jsonl"
	count := func(info string) string {
		return `{"timestamp":"x","type":"event_msg","payload":{"type":"token_count","info":` + info + `}}` + "\n"
	}
	write(t, file, count(`{"total_token_usage":{"total_tokens":900000},"last_token_usage":{"total_tokens":210000},"model_context_window":258400}`)+
		`{"type":"response_item","payload":{"type":"function_call_output","output":"{\"type\":\"token_count\"}"}}`+"\n"+count("null"))
	used, window, err := codexUsage(file)
	if err != nil || used != 210000 || window != 258400 {
		t.Errorf("used %d of %d, %v", used, window, err)
	}
	p := payload{"session_id": json.RawMessage(`"cx1"`), "transcript_path": json.RawMessage(`"` + file + `"`), "model": json.RawMessage(`"gpt-5.5"`)}
	if got := hostOf(p); got != codex {
		t.Fatalf("host %q", got)
	}
	var out strings.Builder
	if err := contextWarn(p, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "81% of your context window used: 210000 of 258400") || !strings.Contains(got, "NEW Codex session") || strings.Contains(got, "/rename") {
		t.Errorf("got %s", got)
	}
	out.Reset()
	write(t, dir+"/scripts/relevio-index.sh", "")
	t.Setenv("RELEVIO_SCRIPTS_DIR", dir+"/scripts")
	if err := sessionStart(p, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "read "+dir+"/commands/kickoff.md and follow it") {
		t.Errorf("Codex lists no commands, and nobody said where the kickoff is: %s", out.String())
	}
	if got := out.String(); strings.Contains(got, "SETTINGS") || strings.Contains(got, "ARCHIVE") || strings.Contains(got, "/relevio:kickoff") {
		t.Errorf("a Codex session got Claude Code's words: %s", got)
	}
	if _, err := os.Stat(dir + "/settings.json"); err == nil {
		t.Error("Claude Code's settings were written from Codex")
	}
	// Past the size Codex gives, which keeps a margin: no 1M window is made up.
	write(t, file, count(`{"last_token_usage":{"total_tokens":262000},"model_context_window":258400}`))
	p["session_id"] = json.RawMessage(`"cx2"`)
	out.Reset()
	if err := contextWarn(p, &out); err != nil || !strings.Contains(out.String(), "STOP: 101%") {
		t.Errorf("%v: %s", err, out.String())
	}
	other := payload{"transcript_path": json.RawMessage(`"/x/abc.jsonl"`)}
	t.Setenv("PLUGIN_ROOT", "/somebody/elses/variable")
	if got := hostOf(other); got != plugin {
		t.Errorf("a PLUGIN_ROOT of the user's makes the host %q", got)
	}
	t.Setenv("PLUGIN_ROOT", dir)
	if got := hostOf(other); got != codex {
		t.Errorf("Codex's own variables give host %q", got)
	}
}

// A compaction leads to closing the session just as the 80% mark does, so it has
// to say the same about the agents that are still running, and before the handoff.
func TestACompactionClosesTheAgentsFirst(t *testing.T) {
	dir := sandbox(t)
	var out bytes.Buffer
	if err := sessionStart(parsePayload([]byte(`{"source":"compact","session_id":"s1","transcript_path":"`+dir+`/t.jsonl"}`)), &out); err != nil {
		t.Fatal(err)
	}
	var got struct {
		HookSpecificOutput struct{ AdditionalContext string }
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	said := got.HookSpecificOutput.AdditionalContext
	agents, handoff := strings.Index(said, closeAgents), strings.Index(said, "write one now")
	if agents < 0 || handoff < agents {
		t.Error(said)
	}
	if len(said) > 6000 {
		t.Errorf("%d characters: past a cap the host cuts it", len(said))
	}
}
