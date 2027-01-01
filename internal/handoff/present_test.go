package handoff

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/base"
)

func TestWhoCanDecideTheSettings(t *testing.T) {
	git, put := trustProject(t)
	project, _ := os.Getwd()
	dir := filepath.Dir(project)
	user := filepath.Join(dir, "cfg", "settings.json")
	for _, name := range []string{"CLAUDECODE", "AI_AGENT", "CLAUDE_PROJECT_DIR", "DISABLE_COMPACT", "DISABLE_AUTO_COMPACT"} {
		t.Setenv(name, "")
	}
	t.Setenv("HOME", dir)
	t.Setenv("RELEVIO_MANAGED_DIR", filepath.Join(dir, "managed"))
	now := time.Now().Unix()
	mode := func(text string) { t.Helper(); put(filepath.Join(project, ".git", "relevio", "alone", "s-1"), text) }
	at := func(where string) { t.Chdir(where) }
	transcript := func(from string) {
		t.Helper()
		put(filepath.Join(dir, "cfg", "projects", "p", "s-1.jsonl"), fmt.Sprintf("{\"type\":\"x\"}\n{\"cwd\":%q}\n", filepath.ToSlash(from)))
	}
	session := func(id, door string) {
		t.Setenv("CLAUDE_CODE_SESSION_ID", id)
		t.Setenv("CLAUDE_CODE_ENTRYPOINT", door)
	}
	try := func(name string, can bool) {
		t.Helper()
		_ = os.RemoveAll(filepath.Join(dir, "cfg", "relevio.json"))
		_ = os.Remove(user)
		got := output(runSettings, "yes", "keep-conversations", "no-summaries")
		_, err := os.Stat(user)
		if wrote := err == nil; wrote != can || can == strings.Contains(got, "REFUSED") {
			t.Errorf("%s: written %v, %s", name, wrote, got)
		}
	}
	session("", "")
	try("a person in a terminal", true)
	at(dir)
	try("... outside of any repository", true)
	t.Setenv("CLAUDECODE", "1")
	try("a session that does not say which", false)
	session("s-1", "cli")
	try("a session that nobody saw begin", false)

	put(filepath.Join(project, ".git", "relevio", "sessions", "s-1"), "1\n")
	mode(fmt.Sprintf("on %d %d", now-10, now+3600))
	transcript(project)
	try("alone, from another folder", false)
	t.Setenv("CLAUDE_PROJECT_DIR", project)
	_ = os.RemoveAll(filepath.Join(dir, "cfg", "projects"))
	try("alone, by the project that the host names", false)
	at(project)
	mode("off 0 0")
	try("the user is there", true)
	for _, door := range []string{"claude-vscode", "claude-desktop"} {
		session("s-1", door)
		try(door, true)
	}
	for _, door := range []string{"", "sdk-cli", "sdk-ts", "sdk-py", "claude-code-github-action", "something-new"} {
		session("s-1", door)
		try("opened by "+door, false)
	}
	session("s-1", "cli")
	mode(fmt.Sprintf("on %d %d", now-7200, now-3600))
	try("its time is over", false)
	mode(fmt.Sprintf("ended %d %d", now-10, now+3600))
	try("it put its work away", false)
	mode(fmt.Sprintf("on %d %d", now-10, now+3600))
	put(filepath.Join(project, ".git", "relevio", "alone-stopped"), fmt.Sprint(now))
	try("the user stopped it from a terminal", false)

	// One that began outside of every repository cannot be in the mode.
	_ = os.RemoveAll(filepath.Join(project, ".git", "relevio"))
	t.Setenv("CLAUDE_PROJECT_DIR", "")
	outside := filepath.Join(dir, "outside")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	transcript(outside)
	try("it began outside of every repository", true)
	transcript(filepath.Join(dir, "gone"))
	try("it began in a folder that is gone", false)
	_ = git
}

func TestTheAnswerSaysWhatIsReallySo(t *testing.T) {
	_, put := trustProject(t)
	cfg := os.Getenv("CLAUDE_CONFIG_DIR")
	for _, name := range []string{"CLAUDECODE", "AI_AGENT", "CLAUDE_CODE_ENTRYPOINT", "DISABLE_COMPACT", "DISABLE_AUTO_COMPACT", "CLAUDE_PROJECT_DIR"} {
		t.Setenv(name, "")
	}
	t.Setenv("HOME", filepath.Dir(cfg))
	managed := filepath.Join(filepath.Dir(cfg), "managed")
	t.Setenv("RELEVIO_MANAGED_DIR", managed)
	has := func(got string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Errorf("%q is not in: %s", want, got)
			}
		}
	}
	put(".claude/settings.local.json", `{"cleanupPeriodDays":14,"autoCompactEnabled":true}`)
	got := output(runSettings, "yes", "keep-conversations", "yes", "no-summaries")
	has(got, "keep-conversations: ⚠️", "cleanupPeriodDays in", "settings.local.json", "over 14 days old", "no-summaries: ⚠️")
	if strings.Contains(got, ": done") {
		t.Errorf("it says done: %s", got)
	}
	_ = os.Remove(".claude/settings.local.json")
	put(filepath.Join(managed, "managed-settings.json"), `{"idleCompaction":true}`)
	has(output(runSettings, "yes", "no-summaries"), "no-summaries: ⚠️", "in one case: idleCompaction in")
	_ = os.RemoveAll(managed)
	// Both answers in one command, and a no that an older relevio wrote over.
	has(output(runSettings, "no", "keep-conversations", "yes", "no-summaries"), "keep-conversations: no,", "no-summaries: done")
	put(filepath.Join(cfg, "settings.json"), `{"cleanupPeriodDays":36500}`)
	has(output(runSettings), "the user said no, on", "but it is set here")

	t.Setenv("CLAUDE_CODE_SESSION_ID", "s-1")
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "cli")
	put(".git/relevio/sessions/s-1", "")
	put(".git/relevio/welcomed", base.Version+"\n")
	t.Setenv("XDG_CACHE_HOME", filepath.Join(filepath.Dir(cfg), "cache"))
	due := func() string {
		return output(func(out *bufio.Writer, a []string) error { return runWelcome(out, a) }, "--due")
	}
	has(due(), "You said no, but it is set here")
	has(due(), "Say nothing about it")
	has(output(runWelcome), "you said no, but it is set here")
	has(output(runSettings, "no", "keep-conversations"), "deletes the conversations")
	put(filepath.Join(cfg, "settings.json"), `{"cleanupPeriodDays":36500}`)
	has(due(), "You said no, but it is set here")
}
