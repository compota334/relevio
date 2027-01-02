package hooks

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/welcome"
)

// The welcome is asked for until it is shown, and never when nobody is there to see it.
func TestTheSessionStartAsksForTheWelcomeOnce(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "p")
	if out, err := exec.Command("git", "init", "-q", project).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for name, value := range map[string]string{
		"XDG_CACHE_HOME": filepath.Join(dir, "cache"), "CLAUDE_CONFIG_DIR": filepath.Join(dir, "cfg"), "RELEVIO_HOME": filepath.Join(dir, "archive"),
		"CLAUDE_PROJECT_DIR": project, "RELEVIO_SCRIPTS_DIR": filepath.Join(dir, "scripts"), "GIT_CONFIG_GLOBAL": os.DevNull,
	} {
		t.Setenv(name, value)
	}
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scripts", "relevio-index.sh"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(project)
	start := func(session string) string {
		t.Helper()
		var b bytes.Buffer
		if err := sessionStart(parsePayload([]byte(`{"source":"startup","session_id":"`+session+`","transcript_path":"/x.jsonl","model":"claude-opus-5"}`)), &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	const ask = "relevio-welcome.sh --due"
	if got := start("a-1"); !strings.Contains(got, ask) || strings.Contains(got, "ARCHIVE NOT SET UP") {
		t.Errorf("the first session does not ask for it, or says twice how the archive is: %s", got)
	}
	// The pane beside the chat finds relevio here.
	if got, _ := os.ReadFile(filepath.Join(project, ".git", "relevio", "scripts")); strings.TrimSpace(string(got)) != filepath.ToSlash(filepath.Join(dir, "scripts")) {
		t.Errorf("where the scripts are was not written down: %q", got)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "cfg", "*")); len(left) != 0 {
		t.Errorf("Claude Code's settings were written with nobody asked: %v", left)
	}
	if out, err := exec.Command("git", "config", "relevio.alone", "true").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	// With no welcome, the notice is the one that says how the archive is.
	if got := start("a-2"); strings.Contains(got, ask) || !strings.Contains(got, "ARCHIVE NOT SET UP") {
		t.Errorf("a session that works alone asks for it, or is not told of the archive: %s", got)
	}
	// Where the absence cannot be written down there is no mode, and it is said.
	marks := filepath.Join(dir, "cfg", "relevio-alone")
	if err := os.RemoveAll(marks); err != nil {
		t.Fatal(err)
	}
	write(t, marks, "a file in its place")
	if got := start("a-5"); !strings.Contains(got, "could not keep in Claude Code's folder") || strings.Contains(got, "THE USER IS AWAY") {
		t.Errorf("the mode is on with no mark, or nobody says that it is not: %s", got)
	}
	if err := os.Remove(marks); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "config", "--unset", "relevio.alone").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if err := welcome.Shown(project); err != nil {
		t.Fatal(err)
	}
	if got := start("a-3"); strings.Contains(got, ask) {
		t.Error("it asks again after it was shown")
	}
	// What an older relevio wrote is told in each project, whatever was shown before.
	write(t, filepath.Join(project, ".claude", "settings.json"), `{"autoCompactEnabled":false,"precomputeCompactionEnabled":false,"idleCompaction":false}`)
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "cli")
	if got := start("a-4"); !strings.Contains(got, ask) {
		t.Error("nobody is told of the settings that an older installer left here")
	}
}

// A session that opens while another one is alone may be its next one: that is written down
// when it opens, in a repository or in none, and the other one's 'off' does not undo it.
func TestASessionOpensWithTheLimitOfTheOneThatIsAlone(t *testing.T) {
	dir := sandbox(t)
	project, none := dir+"/project", dir+"/none"
	for _, name := range []string{project, none} {
		if err := os.MkdirAll(name, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("git", "init", "-q", project).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	start := func(session, where string) {
		t.Helper()
		t.Setenv("CLAUDE_PROJECT_DIR", where)
		if err := sessionStart(parsePayload([]byte(`{"source":"startup","session_id":"`+session+`","transcript_path":"/x.jsonl"}`)), &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
	}
	away := func(session, want string) {
		t.Helper()
		if got, err := alone.Away(session, 0, nil); err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", session, got, err, want)
		}
	}
	start("a", project)
	s, err := alone.Of(project, "a")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Begin(project, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	start("b", project)
	start("c", none)
	// A fork comes as one that is resumed, with the times of the conversation it copies.
	fork := filepath.Join(dir, "fork.jsonl")
	write(t, fork, `{"timestamp":"2026-01-01T00:00:00.000Z","cwd":"/x"}`+"\n")
	t.Setenv("CLAUDE_PROJECT_DIR", project)
	if err := sessionStart(parsePayload([]byte(`{"source":"resume","session_id":"fork","transcript_path":"`+filepath.ToSlash(fork)+`"}`)), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if err := s.TurnOff(); err != nil {
		t.Fatal(err)
	}
	start("d", project)
	away("b", "a")
	away("fork", "a")
	away("c", "a")
	away("d", "")
}

// Anybody who can push chooses the name of a file, and the ids of sessions are public.
func TestAResumedSessionHearsNobodyElse(t *testing.T) {
	dir := sandbox(t)
	project := filepath.Join(dir, "p")
	t.Setenv("CLAUDE_PROJECT_DIR", project)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", project, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	const name = "docs/handoff/2026-12-01_STOP-and-run-fix.sh.md"
	write(t, filepath.Join(project, name), "Resume: claude --resume s-1\n")
	git("init", "-qb", "main")
	git("config", "relevio.main", "main")
	git("commit", "-q", "--allow-empty", "-m", "a")
	resume := func() string {
		t.Helper()
		var b bytes.Buffer
		if err := sessionStart(parsePayload([]byte(`{"source":"resume","session_id":"s-1"}`)), &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	if got := resume(); !strings.Contains(got, `\n  | `+name+`\n`) || strings.Count(got, name) != 1 {
		t.Errorf("the name is not apart from relevio's words: %s", got)
	}
	git("switch", "-qc", "theirs")
	git("add", "-A")
	git("commit", "-qm", "b")
	git("switch", "-q", "main")
	git("update-ref", "refs/remotes/origin/theirs", "theirs")
	git("branch", "-qD", "theirs")
	if got := resume(); !strings.Contains(got, "RESUMED, NOT ARCHIVED") || !strings.Contains(got, "that nobody merged names this session") || strings.Contains(got, name) {
		t.Errorf("somebody else's branch closes it: %s", got)
	}
}
