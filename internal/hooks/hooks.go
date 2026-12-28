// Package hooks is what the host agent runs by itself: the context meter, the
// session start and the session end.
package hooks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

// onWindows is a variable so the tests can check the Windows paths anywhere.
var onWindows = runtime.GOOS == "windows"

// Run runs one hook by name, reading the host's payload from standard input.
func Run(args []string) int {
	name := ""
	if len(args) > 0 {
		name = args[0]
	}
	run, known := map[string]func(payload, io.Writer) error{
		"context-warn":  contextWarn,
		"session-start": sessionStart,
		"session-end":   sessionEnd,
	}[name]
	if !known {
		fmt.Fprintln(os.Stderr, "usage: relevio hook <context-warn|session-start|session-end>, with the host's payload on standard input")
		return 2
	}
	input, err := io.ReadAll(os.Stdin)
	if err == nil {
		err = run(parsePayload(input), os.Stdout)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "relevio: the %s hook failed: %v\n", name, err)
		return 1
	}
	return 0
}

// payload is what the host sends a hook. One that is not a JSON object is empty:
// it is then handled as a host relevio cannot read, which is said out loud.
type payload map[string]json.RawMessage

func parsePayload(input []byte) payload {
	var p payload
	if json.NewDecoder(bytes.NewReader(input)).Decode(&p) != nil {
		return nil
	}
	return p
}

// text is a field as text; one that is missing, null or false is empty.
func (p payload) text(key string) string { return rawText(p[key]) }

func rawText(raw json.RawMessage) string {
	var s string
	switch {
	case len(raw) == 0, string(raw) == "null", string(raw) == "false":
		return ""
	case raw[0] == '"' && json.Unmarshal(raw, &s) == nil:
		return strings.TrimRight(s, "\n")
	}
	return string(raw)
}

// encode is a value as JSON, with < > and & left readable.
func encode(v any, indent string) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	if err := enc.Encode(v); err != nil {
		panic(err) // only texts and maps of texts are ever passed
	}
	return b.Bytes()
}

// say hands a message to the agent, in the form both hosts read.
func say(out io.Writer, event, message string) error {
	type specific struct {
		Event   string `json:"hookEventName"`
		Context string `json:"additionalContext"`
	}
	_, err := out.Write(encode(map[string]specific{"hookSpecificOutput": {event, message}}, "  "))
	return err
}

// The host, resolved once; the messages and the reader derive from it.
const (
	script = "script" // Claude Code, relevio installed by install.sh
	plugin = "plugin" // Claude Code, relevio installed as a plugin
	zcode  = "zcode"  // ZCode, always as a plugin
)

// hostOf tells the hosts apart. ZCode is known by its builtin:* model or by its
// throwaway transcript path (measured on ZCode 3.9.1, 2026-08-26); either is
// enough, so it still works if a future ZCode drops one. ZCode sets
// CLAUDE_PLUGIN_ROOT too, which is why its checks come first.
func hostOf(p payload) string {
	switch {
	case strings.Contains(slash(p.text("transcript_path")), "/zcode-claude-hook-"),
		strings.HasPrefix(p.text("model"), "builtin:"):
		return zcode
	case os.Getenv("CLAUDE_PLUGIN_ROOT") != "":
		return plugin
	}
	return script
}

// kickoffOf is the name of the kickoff command: Claude Code puts a prefix on a
// plugin's commands, ZCode does not.
func kickoffOf(host string) string {
	if host == plugin {
		return "/relevio:kickoff"
	}
	return "/kickoff"
}

// scriptsDir is where relevio's scripts are, or "" when they are not beside the
// hooks. Being readable is the test, not being executable: ZCode installs plugin
// files without the executable bit, and everything runs through bash.
func scriptsDir() string {
	dir := slash(base.ScriptsDir())
	if dir == "" || !readable(dir+"/relevio-index.sh") {
		return ""
	}
	return dir
}

// slash writes a path with forward slashes on Windows, where Go, bash and the
// agent's shell all take them. /c/dir, Git Bash's spelling, becomes C:/dir, the
// one that every program takes.
func slash(p string) string {
	if !onWindows {
		return p
	}
	p = strings.ReplaceAll(p, `\`, "/")
	if len(p) >= 2 && p[0] == '/' && isLetter(p[1]) && (len(p) == 2 || p[2] == '/') {
		p = strings.ToUpper(p[1:2]) + ":" + p[2:]
		if len(p) == 2 {
			p += "/"
		}
	}
	return p
}

func isLetter(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }

// envPath is a path from the environment, or other when it is not set.
func envPath(name, other string) string {
	if v := os.Getenv(name); v != "" {
		return slash(v)
	}
	return other
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return slash(home)
}

func configDir() string { return envPath("CLAUDE_CONFIG_DIR", homeDir()+"/.claude") }

// projectDir is the project the session works in: what the host says, else the
// folder the payload names, else the current one.
func projectDir(cwd string) string {
	if dir := envPath("CLAUDE_PROJECT_DIR", slash(cwd)); dir != "" {
		return dir
	}
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	return slash(dir)
}

func zcodeDB() string { return envPath("RELEVIO_ZCODE_DB", homeDir()+"/.zcode/cli/db/db.sqlite") }

// managedFiles are the places an organization's Claude Code settings come from
// (code.claude.com/docs/en/managed-settings, 2026-11-04), the one that wins
// last: drop-ins over managed-settings.json, and the admin console's cached
// remote-settings.json over both. RELEVIO_MANAGED_DIR is for tests.
func managedFiles() []string {
	dir := "/etc/claude-code"
	switch {
	case onWindows:
		dir = "C:/Program Files/ClaudeCode"
	case runtime.GOOS == "darwin":
		dir = "/Library/Application Support/ClaudeCode"
	}
	dir = envPath("RELEVIO_MANAGED_DIR", dir)
	files := []string{dir + "/managed-settings.json"}
	entries, _ := os.ReadDir(dir + "/managed-settings.d") // sorted by name
	for _, e := range entries {
		if n := e.Name(); strings.HasSuffix(n, ".json") && !strings.HasPrefix(n, ".") {
			files = append(files, dir+"/managed-settings.d/"+n)
		}
	}
	return append(files, configDir()+"/remote-settings.json")
}

func readable(file string) bool {
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func isFile(file string) bool {
	info, err := os.Stat(file)
	return err == nil && info.Mode().IsRegular()
}

// python runs a short program that only reads ZCode's database: python3, because
// the sqlite3 command is often missing and python3 rarely is. -I keeps it from
// loading a sqlite3.py planted in the project's folder.
func python(program string, args ...string) (string, error) {
	cmd := exec.Command("python3", append([]string{"-I", "-"}, args...)...)
	cmd.Stdin = strings.NewReader(program)
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// The path is quoted before it goes into the address: sqlite decodes %xx in it,
// so a folder with a % in its name would be read as another one.
const openZCodeDB = `import sqlite3, sys
from urllib.parse import quote
con = sqlite3.connect('file:%s?mode=ro' % quote(sys.argv[1]), uri=True)
`

// archiveScript is relevio-archive.sh, or "" where it cannot run. It is still a
// bash program, and Windows is not offered it yet. It reads only Claude Code's
// transcripts: not ZCode's, nor a host that names none.
func archiveScript(host, transcript, scripts string) string {
	file := scripts + "/relevio-archive.sh"
	if onWindows || host == zcode || transcript == "" || scripts == "" || !readable(file) {
		return ""
	}
	if _, err := exec.LookPath("bash"); err != nil {
		return ""
	}
	return file
}

// commandsDir is beside the scripts in both ways of installing relevio.
func commandsDir(scripts string) string { return path.Dir(scripts) + "/commands" }
