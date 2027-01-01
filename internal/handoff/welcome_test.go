package handoff

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/base"
)

// What the person is shown has to be what is really on in their project.
func TestTheWelcomeSaysWhatIsOn(t *testing.T) {
	dir := t.TempDir()
	for name, value := range map[string]string{
		"XDG_CACHE_HOME": filepath.Join(dir, "cache"), "RELEVIO_HOME": filepath.Join(dir, "archive"),
		"CLAUDE_CONFIG_DIR": filepath.Join(dir, "cfg"), "CLAUDE_CODE_SESSION_ID": "s-1", "GIT_CONFIG_GLOBAL": os.DevNull,
		"HOME": dir, "USERPROFILE": dir, "RELEVIO_MANAGED_DIR": filepath.Join(dir, "managed"), "DISABLE_COMPACT": "", "DISABLE_AUTO_COMPACT": "", "CLAUDE_CODE_ENTRYPOINT": "cli", "CLAUDE_PROJECT_DIR": "",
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

	put(".git/relevio/sessions/s-1", "")
	first := show("--due")
	has(first, "TWO QUESTIONS", "the ones over 30 days old", "go on in a new conversation", "relevio-settings.sh yes|no")
	has(first, "Your work goes from one session to the next", "✅ Handing over", "○  Encrypted copy   off: nothing is encrypted yet", "relevio-state.sh init", "○  Working alone", "○  Team mode")
	has(show("--due"), "Say nothing about it")
	if again := show(); again != first {
		t.Errorf("asked for, it is not the same: %s", again)
	}

	// Claude Code's settings are the user's to decide, and a no is not asked again.
	user := filepath.Join(dir, "cfg", "settings.json")
	set := func(args ...string) (string, error) {
		var b bytes.Buffer
		out := bufio.NewWriter(&b)
		err := runSettings(out, args)
		out.Flush()
		return b.String(), err
	}
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "sdk-cli")
	if _, err := set("yes", "keep-conversations"); err == nil || strings.Contains(show(), "QUESTION") {
		t.Error("a session with nobody there decides for the user")
	}
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "cli")
	git("config", "relevio.alone", "true")
	if got, err := set("no", "no-summaries"); err != nil {
		t.Errorf("the user was here before the setting, and is refused: %s %v", got, err)
	}
	if err := os.Remove(filepath.Join(dir, "cfg", "relevio.json")); err != nil {
		t.Fatal(err)
	}
	if s, err := alone.Start(".", os.Getenv("CLAUDE_CODE_SESSION_ID")); err != nil || s.Mode != alone.On {
		t.Fatalf("%s %v", s.Mode, err)
	}
	if _, err := set("no", "keep-conversations"); err == nil || strings.Contains(show(), "QUESTION") {
		t.Error("a session that works alone decides for the user")
	}
	git("config", "--unset", "relevio.alone")
	// The session keeps the mode that it began with, until the user is back.
	mode := func(content string) {
		if err := os.WriteFile(filepath.Join(project, ".git", "relevio", "alone", os.Getenv("CLAUDE_CODE_SESSION_ID")), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mode("on 1 2\n")
	if _, err := set("no", "keep-conversations"); err == nil {
		t.Error("a session whose time working alone is over decides for the user")
	}
	if got := output(runAlone, "off"); !strings.Contains(got, "OFF for this session") {
		t.Fatal(got)
	}
	if _, err := os.Stat(user); err == nil {
		t.Error("the settings were written before the user said yes")
	}
	if _, err := set("no", "no-summaries"); err != nil {
		t.Fatal(err)
	}
	has(show(), "ONE QUESTION", "Keep your conversations with Claude?", "○  Summaries", "Claude Code summarizes a long conversation on its own")
	if _, err := set("yes", "keep-conversations"); err != nil {
		t.Fatal(err)
	}
	if got := show(); strings.Contains(got, "QUESTION") || !strings.Contains(got, "✅ Conversations") {
		t.Errorf("it asks again: %s", got)
	}
	put(filepath.Join(dir, "cfg", "projects", "p", "a.jsonl"), "")
	old := time.Now().Add(-60 * 24 * time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "cfg", "projects", "p", "a.jsonl"), old, old); err != nil {
		t.Fatal(err)
	}
	got, err := set()
	if err != nil {
		t.Fatal(err)
	}
	has(got, "the user said no", "cleanupPeriodDays: 36500 (it was not set)", "1 conversations are over 30 days old")
	if got, err = set("restore"); err != nil || !strings.Contains(got, "1 on this computer are older") || strings.Contains(got, "no-summaries") {
		t.Errorf("%v: %s", err, got)
	}

	// What an older relevio set is told once, and never as a question.
	if err := os.Remove(filepath.Join(dir, "cfg", "relevio.json")); err != nil {
		t.Fatal(err)
	}
	put(user, `{"cleanupPeriodDays":36500}`)
	put(".claude/settings.json", `{"autoCompactEnabled":false,"precomputeCompactionEnabled":false,"idleCompaction":false}`)
	old33 := show()
	has(old33, "ALREADY SET IN CLAUDE CODE", "Your conversations are kept", "No automatic summaries")
	if again := show(); strings.Contains(old33+again, "QUESTION") || strings.Contains(again, "ALREADY SET") {
		t.Errorf("it is told twice, or asked as if it were new: %s", again)
	}
	if got, err = set("no", "no-summaries"); err != nil || !strings.Contains(got, "relevio-settings.sh no no-summaries --project") {
		t.Errorf("%v: %s", err, got)
	}
	if got, err = set("no", "no-summaries", "--project"); err != nil || !strings.Contains(got, "taken out of this project's") {
		t.Errorf("%v: %s", err, got)
	}
	if err := os.RemoveAll(".claude"); err != nil {
		t.Fatal(err)
	}

	// Team mode is recommended where several work at once, and only there.
	git("config", "relevio.main", "main")
	git("config", "user.name", "t")
	git("config", "user.email", "t@example.com")
	git("commit", "-q", "--allow-empty", "-m", "a")
	work := func(branch, date string) {
		t.Helper()
		git("switch", "-qc", branch, "main")
		file := strings.ReplaceAll(branch, "/", "-") + ".txt"
		put(file, branch)
		git("add", file)
		if date != "" {
			t.Setenv("GIT_COMMITTER_DATE", date)
		}
		git("commit", "-qm", branch)
		os.Unsetenv("GIT_COMMITTER_DATE")
		git("switch", "-q", "main")
	}
	work("one", "")
	work("old", "2020-01-01T00:00:00Z")
	has(show(), "○  Team mode        for several agents")
	// Merged with a squash, or made by a bot, it is nobody at work.
	work("squashed", "")
	git("merge", "-q", "--squash", "squashed")
	git("commit", "-qm", "squashed")
	work("dependabot/npm/x", "")
	has(show(), "○  Team mode        for several agents")
	work("two", "")
	has(show(), "👉 Team mode        RECOMMENDED here: 2 branches have open work from this week")
	put(".git/relevio/sessions/s-1", "")
	put(".git/relevio/sessions/s-2", "")
	put(filepath.Join(dir, "cfg", "sessions", strconv.Itoa(os.Getpid())+".json"), `{"sessionId":"s-2"}`)
	has(show(), "RECOMMENDED here: 2 sessions are open")

	put("docs/handoff/2026-01-01_a.md", "x\n")
	put("docs/handoff/2026-01-02_b.md", "x\n")
	put("docs/handoff/INDEX.md", "old\n")
	put(stateFile, stateOf(goodNow, "", "", ""))
	put(filepath.Join(dir, "archive", "keys", "recipients.txt"), "age1\n")
	put(filepath.Join(dir, "archive", "index.tsv"), "not an index\n")
	put(filepath.Join(dir, "archive", "config"), "format=1\nremote_kind=folder\n")
	git("add", "-A")
	git("config", "relevio.alone", "yes")
	put(".git/relevio/welcomed", "0.25.0\n")
	// Asking what relevio is does not use up the news of an update.
	has(show(), "with 2 sessions kept", "✅ Working alone", "✅ Team mode", "docs/handoff/INDEX.md is in git and no longer updated")
	news := show("--due")
	has(news, "relevio went from 0.25.0 to "+base.Version, "FOR YOU TO DO", "INDEX.md is in git", "NEW", "more, of older versions")
	if strings.Contains(news, "The update asks nothing of you") {
		t.Error("it says there is something to do, and that there is not")
	}
	put(stateFile, stateOf(goodNow, "| R-1 | a cell short |\n", "", ""))
	has(show(), "⚠️ Team mode        docs/STATE.md has something to correct")
	put(stateFile, stateOf(goodNow, "", "", ""))
	git("config", "relevio.publishIndex", "true")
	put(".git/relevio/welcomed", "0.25.0\n")
	has(show("--due"), "The update asks nothing of you")

	// An archive that is failing is never shown as fine.
	status := filepath.Join(dir, "archive", "status")
	for _, c := range []struct{ run, remote, want string }{
		{"fail", "", "failing since"}, {"running", "fail", "the copy elsewhere is failing"}, {"ok", "fail", "the copy elsewhere is failing"}, {"ok", "ok", "here and elsewhere. Nothing to do"}, {"ok", "", "only on this computer"},
	} {
		put(status, "state "+c.run+"\npid "+strconv.Itoa(os.Getpid())+"\nat "+strconv.FormatInt(time.Now().Unix(), 10)+"\nmessage disk full\n")
		put(filepath.Join(dir, "archive", "remote.status"), "state "+c.remote+"\nmessage disk full\n")
		put(".git/relevio/welcomed", "0.25.0\n")
		news := show("--due")
		has(news, c.want)
		if wrong := c.run == "fail" || c.remote == "fail"; wrong != strings.Contains(news, "needs attention") || wrong && strings.Contains(news, "asks nothing of you") {
			t.Errorf("run %q, copy %q: %s", c.run, c.remote, news)
		}
	}

	// What could not be printed was not shown.
	put(".git/relevio/welcomed", "0.25.0\n")
	if err := runWelcome(bufio.NewWriter(broken{}), []string{"--due"}); err == nil {
		t.Error("it did not notice that nothing got out")
	}
	has(show("--due"), "relevio went from 0.25.0")

	other := filepath.Join(dir, "other")
	git("init", "-qb", "main", other)
	t.Chdir(other)
	if got := show("--due"); !strings.Contains(got, ", in this project") || strings.Contains(got, "without getting lost") {
		t.Errorf("a second project gets the whole welcome: %s", got)
	}
}

type broken struct{}

func (broken) Write([]byte) (int, error) { return 0, errors.New("nobody there") }
