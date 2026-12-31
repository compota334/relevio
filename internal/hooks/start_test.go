package hooks

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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
	if out, err := exec.Command("git", "config", "relevio.alone", "true").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	// With no welcome, the notice is the one that says how the archive is.
	if got := start("a-2"); strings.Contains(got, ask) || !strings.Contains(got, "ARCHIVE NOT SET UP") {
		t.Errorf("a session that works alone asks for it, or is not told of the archive: %s", got)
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
}
