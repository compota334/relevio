package handoff

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/alone"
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

// The user is away from every folder at once, and comes back only by saying so. Each step
// is a command as an agent or the user runs it, in the repository x, in y or in none.
func TestAnAbsenceIsOfTheUserAndNotOfAFolder(t *testing.T) {
	git, put := trustProject(t)
	x, _ := os.Getwd()
	dir := filepath.Dir(x)
	y, none := filepath.Join(dir, "y"), filepath.Join(dir, "none")
	git("init", "-q", y)
	if err := os.Mkdir(none, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"CLAUDECODE", "AI_AGENT", "CLAUDE_PROJECT_DIR", "DISABLE_COMPACT", "DISABLE_AUTO_COMPACT"} {
		t.Setenv(name, "")
	}
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	t.Setenv("RELEVIO_MANAGED_DIR", filepath.Join(dir, "managed"))
	cfg := filepath.Join(dir, "cfg")
	now := time.Now().Unix()
	as := func(session, where string) {
		t.Helper()
		t.Chdir(where)
		t.Setenv("CLAUDE_CODE_SESSION_ID", session)
		t.Setenv("CLAUDE_CODE_ENTRYPOINT", "cli")
		if session == "" {
			t.Setenv("CLAUDE_CODE_ENTRYPOINT", "")
		}
	}
	opens := func(session, where string, at int64) {
		t.Helper()
		put(filepath.Join(where, ".git", "relevio", "sessions", session), fmt.Sprint(at))
		put(filepath.Join(cfg, "projects", "p", session+".jsonl"), fmt.Sprintf("{\"cwd\":%q}\n", filepath.ToSlash(where)))
	}
	run := func(want string, what func(*bufio.Writer, []string) error, args ...string) {
		t.Helper()
		if got := output(what, args...); !strings.Contains(got, want) {
			t.Fatalf("%v: %s", args, got)
		}
	}
	can := func(name string, want bool) {
		t.Helper()
		_ = os.Remove(filepath.Join(cfg, "settings.json"))
		_ = os.Remove(filepath.Join(cfg, "relevio.json"))
		got := output(runSettings, "yes", "keep-conversations")
		_, err := os.Stat(filepath.Join(cfg, "settings.json"))
		if (err == nil) != want || want == strings.Contains(got, "REFUSED") || !want && !strings.Contains(got, "relevio-alone.sh off") {
			t.Errorf("%s: written %v, %s", name, err == nil, got)
		}
	}
	clean := func() {
		t.Helper()
		t.Chdir(dir)
		for _, old := range []string{cfg, filepath.Join(x, ".git", "relevio"), filepath.Join(y, ".git", "relevio")} {
			if err := os.RemoveAll(old); err != nil {
				t.Fatal(err)
			}
		}
	}

	// C1: it began in x and was left alone in y.
	opens("a", y, now-50)
	opens("a", x, now-100)
	as("a", y)
	run("ON for", runAlone, "on")
	as("a", x)
	can("alone in y, from x", false)
	run("the user left this session working alone", runSettings, "yes", "keep-conversations")
	as("a", none)
	can("... and from no repository", false)
	as("", y)
	run("STOPPED", runAlone, "stop")
	as("a", x)
	can("stopped in y, from x", false)
	run("The user is back", runAlone, "off")
	can("back", true)
	as("a", y)
	can("back, and it was turned off in y too", true)
	run("off for this session", runAlone, "status")

	// C2: it put its work away, and its last turn is over.
	clean()
	opens("a", x, now-100)
	as("a", x)
	run("ON for", runAlone, "on")
	s, err := alone.Of(".", "a")
	if err != nil {
		t.Fatal(err)
	}
	s.Mode = alone.Ended
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	can("ended", false)
	if err := s.LastTurn(); err != nil {
		t.Fatal(err)
	}
	can("its last turn is over", false)

	// C3: the next one, before its "on", wherever it was opened.
	opens("b", x, time.Now().Unix())
	opens("c", y, time.Now().Unix())
	as("b", x)
	can("the next one", false)
	run("it waits for the user", runWelcome, "--due")
	run("NOT ASKED HERE", runWelcome)
	as("c", y)
	can("the next one, in another repository", false)
	as("", x)
	run("STOPPED", runAlone, "stop")
	can("a person in a terminal", true)
	as("b", x)
	can("the next one, after a stop", false)
	run("was not working alone", runAlone, "off")
	can("the user is in it", true)
	run("QUESTION", runWelcome, "--due")
	as("c", y)
	can("and not in the other one", false)
	// The absence ended, the user was back after it, and this session opened later.
	opens("d", y, now+1000)
	as("d", y)
	can("a new session, long after", true)
	opens("e", x, now+1000)
	as("e", x)
	run("ON for", runAlone, "on")
	as("d", y)
	can("the user left again", false)
	as("b", x)
	can("... and an off from before that says nothing", false)

	// A session outside of every repository has a way back too.
	put(filepath.Join(cfg, "projects", "p", "f.jsonl"), fmt.Sprintf("{\"cwd\":%q}\n", filepath.ToSlash(none)))
	as("f", none)
	can("outside", false)
	run("OFF for", runAlone, "off")
	can("outside, and back", true)

	// ... and needs none if the absence ended, the user was back, and it opened after that.
	clean()
	put(filepath.Join(cfg, "relevio-alone", "a"), fmt.Sprintf("away %d %d %d %d /x\n", now-900, now-900, now-500, now-500))
	put(filepath.Join(cfg, "relevio-alone", "here"), fmt.Sprintf("back %d %d 0 0\n", now-400, now-400))
	began := func(at int64) {
		put(filepath.Join(cfg, "projects", "p", "g.jsonl"), fmt.Sprintf("{\"cwd\":%q,\"timestamp\":%q}\n", filepath.ToSlash(none), time.Unix(at, 0).UTC().Format("2006-01-02T15:04:05.000Z")))
	}
	as("g", none)
	began(now - 300)
	can("outside, opened after the user was back", true)
	began(now - 600)
	can("outside, opened meanwhile", false)
	began(now - 1000)
	can("outside, opened before", true)

	// Asking in a project whose sessions start alone is not being left alone there.
	clean()
	opens("h", x, now)
	git("-C", y, "config", alone.Setting, "true")
	as("h", y)
	run("no record of this session", runAlone, "status")
	as("h", x)
	can("it only passed through the other project", true)
	git("-C", y, "config", "--unset", alone.Setting)

	// Left by a relevio from before the marks.
	clean()
	opens("b", x, now)
	put(filepath.Join(x, ".git", "relevio", "alone", "a"), fmt.Sprintf("done %d %d 0", now-9, now+3600))
	as("b", x)
	can("an absence with no mark", false)

	// An absence that cannot be written down is no absence at all, and says so.
	clean()
	opens("a", x, now)
	put(filepath.Join(cfg, "relevio-alone"), "a file in its place")
	as("a", x)
	run("could not keep in Claude Code's folder", runAlone, "on")
	if s, err := alone.Of(".", "a"); err != nil || s.Mode != alone.Off {
		t.Errorf("it works alone with no mark: %v %v", s.Mode, err)
	}
	if got := output(runSettings, "yes", "keep-conversations"); !strings.Contains(got, "whether the user is away") {
		t.Errorf("marks that cannot be read: %s", got)
	}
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
	// With the first one off, Claude Code does not look at the others.
	has(output(runSettings, "yes", "no-summaries"), "no-summaries: done", "does not summarize a conversation on its own")

	// What the organization decides: what is so now, and no advice that would do nothing.
	_ = os.Remove(filepath.Join(cfg, "settings.json"))
	put(filepath.Join(managed, "managed-settings.json"), `{"autoCompactEnabled":false,"cleanupPeriodDays":10}`)
	all := output(runSettings)
	has(all, "no-summaries: decided by the organization", "does not summarize a conversation on its own", "over 10 days old")
	for _, choice := range []string{"keep-conversations", "no-summaries"} {
		got := output(runSettings, "yes", choice)
		has(got, "REFUSED", "decided by the organization", "Nothing was changed", "Only whoever manages those settings can change it")
		all += got
	}
	for _, wrong := range []string{"36500", "writes this in settings.json", "replaces a long conversation", "desktop app are not deleted"} {
		if strings.Contains(all, wrong) {
			t.Errorf("%q is not so where the organization decides: %s", wrong, all)
		}
	}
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

// A person who was never away is not refused because the repository is newer than the session,
// and one answer that cannot be written does not lose the other.
func TestAPersonWhoIsHereIsHeard(t *testing.T) {
	_, put := trustProject(t)
	here, _ := os.Getwd()
	cfg := os.Getenv("CLAUDE_CONFIG_DIR")
	t.Setenv("RELEVIO_MANAGED_DIR", filepath.Join(cfg, "managed"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(cfg, "cache"))
	for _, name := range []string{"CLAUDECODE", "AI_AGENT", "CLAUDE_PROJECT_DIR", "DISABLE_COMPACT", "DISABLE_AUTO_COMPACT"} {
		t.Setenv(name, "")
	}
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s-7")
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "cli")
	put(filepath.Join(cfg, "projects", "p", "s-7.jsonl"), fmt.Sprintf("{\"cwd\":%q,\"timestamp\":\"2027-01-01T00:00:00.000Z\"}\n", filepath.ToSlash(here)))
	put(filepath.Join(cfg, "settings.json"), "{} // a comment")
	if got := output(runWelcome, "--due"); !strings.Contains(got, "not a valid JSON object") || strings.Contains(got, "QUESTION") {
		t.Errorf("%s", got)
	}
	put(filepath.Join(cfg, "settings.json"), "{}")
	if got := output(runWelcome, "--due"); !strings.Contains(got, "TWO QUESTIONS") {
		t.Errorf("once corrected, it never asks: %s", got)
	}
	if err := os.Chmod(filepath.Join(cfg, "settings.json"), 0o444); err != nil {
		t.Fatal(err)
	}
	got := output(runSettings, "yes", "keep-conversations", "no", "no-summaries")
	if !strings.Contains(got, "keep-conversations: ") || !strings.Contains(got, "is read-only") || !strings.Contains(got, "no-summaries: no,") {
		t.Errorf("%s", got)
	}
	if got := output(runAlone, "on"); !strings.Contains(got, "ON for this session") {
		t.Errorf("%s", got)
	}
}

// A file that relevio cannot read is not one where it changed nothing.
func TestSettingsThatCannotBeReadAreNotNothing(t *testing.T) {
	_, put := trustProject(t)
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	t.Setenv("RELEVIO_MANAGED_DIR", filepath.Join(dir, "managed"))
	for _, name := range []string{"CLAUDECODE", "AI_AGENT", "CLAUDE_CODE_ENTRYPOINT", "CLAUDE_CODE_SESSION_ID", "CLAUDE_PROJECT_DIR"} {
		t.Setenv(name, "")
	}
	file := filepath.Join(dir, "settings.json")
	if got := output(runSettings, "yes", "keep-conversations"); !strings.Contains(got, "done") {
		t.Fatal(got)
	}
	for content, want := range map[string]bool{"{\"cleanupPeriodDays\": 36500} // mine\n": true, "": false, "\xef\xbb\xbf{\"cleanupPeriodDays\": 36500}": false} {
		put(file, content)
		for _, args := range [][]string{nil, {"changed"}, {"restore"}} {
			if got := output(runSettings, args...); strings.Contains(got, "not a valid JSON object") != want {
				t.Errorf("%q %v: %s", content, args, got)
			}
			put(file, content)
		}
	}
}
