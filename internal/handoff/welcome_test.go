package handoff

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/compota334/relevio/internal/base"
)

// What the person is shown has to be what is really on in their project.
func TestTheWelcomeSaysWhatIsOn(t *testing.T) {
	dir := t.TempDir()
	for name, value := range map[string]string{
		"XDG_CACHE_HOME": filepath.Join(dir, "cache"), "RELEVIO_HOME": filepath.Join(dir, "archive"),
		"CLAUDE_CONFIG_DIR": filepath.Join(dir, "cfg"), "GIT_CONFIG_GLOBAL": os.DevNull,
	} {
		t.Setenv(name, value)
	}
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	put := func(name, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	show := func(args ...string) string {
		t.Helper()
		var b bytes.Buffer
		out := bufio.NewWriter(&b)
		if err := runWelcome(out, args); err != nil {
			t.Fatal(err)
		}
		out.Flush()
		return b.String()
	}
	has := func(got string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Errorf("%q is not in:\n%s", want, got)
			}
		}
	}
	project := filepath.Join(dir, "p")
	git("init", "-qb", "main", project)
	t.Chdir(project)

	first := show("--due")
	has(first, "Your work goes from one session to the next", "✅ Handing over", "○  Encrypted copy   off.", "○  Working alone", "○  Project state")
	has(show("--due"), "Say nothing about it")
	if again := show(); again != first {
		t.Errorf("asked for, it is not the same: %s", again)
	}

	put("docs/handoff/2026-01-01_a.md", "x\n")
	put("docs/handoff/2026-01-02_b.md", "x\n")
	put("docs/handoff/INDEX.md", "old\n")
	put(stateFile, stateOf(goodNow, "", "", ""))
	put(filepath.Join(dir, "archive", "keys", "recipients.txt"), "age1\n")
	put(filepath.Join(dir, "archive", "index.tsv"), "not an index\n")
	git("add", "-A")
	git("config", "relevio.alone", "yes")
	put(".git/relevio/welcomed", "0.25.0\n")
	// Asking what relevio is does not use up the news of an update.
	has(show(), "with 2 sessions kept", "✅ Working alone", "✅ Project state", "docs/handoff/INDEX.md is in git and no longer updated")
	news := show("--due")
	has(news, "relevio went from 0.25.0 to "+base.Version, "FOR YOU TO DO", "INDEX.md is in git", "NEW", "more, of older versions")
	if strings.Contains(news, "You do not have to do anything") {
		t.Error("it says there is something to do, and that there is not")
	}
	git("config", "relevio.publishIndex", "true")
	put(".git/relevio/welcomed", "0.25.0\n")
	has(show("--due"), "You do not have to do anything")

	other := filepath.Join(dir, "other")
	git("init", "-qb", "main", other)
	t.Chdir(other)
	if got := show("--due"); !strings.Contains(got, ", in this project") || strings.Contains(got, "without getting lost") {
		t.Errorf("a second project gets the whole welcome: %s", got)
	}
}
