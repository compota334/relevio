package handoff

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/alone"
)

// A session ends only when the next one would find all of its work. Each case here is
// one that was once taken for the other.
func TestASessionEndsOnlyWhenItsWorkIsPutAway(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "project")
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(dir, "cfg"))
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s-1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	gitAs := func(email string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=" + email}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git := func(args ...string) { t.Helper(); gitAs("t@t", args...) }
	put := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) string {
		t.Helper()
		var b bytes.Buffer
		out := bufio.NewWriter(&b)
		err := runAlone(out, args)
		out.Flush()
		if err != nil {
			return "REFUSED " + err.Error()
		}
		return b.String()
	}
	end := func(name, want string, args ...string) {
		t.Helper()
		if got := run(append([]string{"end"}, args...)...); !strings.Contains(got, want) {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	pushed := func() { t.Helper(); git("update-ref", "refs/remotes/origin/x", "HEAD") }
	const ended = "ENDED"
	// Turned on before the handoffs of this test, whatever second they fall in.
	on := func() { t.Helper(); run("on"); put(".git/relevio/alone/s-1", "on 1700000000\n") }

	git("init", "-q", "-b", "main", project)
	t.Chdir(project)
	git("config", "user.name", "t")
	git("config", "user.email", "t@t")
	git("remote", "add", "origin", "/nowhere")
	git("commit", "-q", "--allow-empty", "-m", "a")
	if got := run("on"); !strings.Contains(got, "no record of this session") {
		t.Errorf("turned on where nobody looks: %q", got)
	}
	if got := run("off"); !strings.Contains(got, "no record of this session") {
		t.Errorf("turned off where nobody looks: %q", got)
	}
	put(".git/relevio/sessions/s-1", "1700000000 x\n")
	end("with a user there", "not working alone")

	// An accent and a space in the name, a handoff of another session beside it.
	const handoff = "docs/handoff/2026-12-31_sesión larga.md"
	put(handoff, "Resume: claude --resume s-1\n")
	put("docs/handoff/2026-12-31_other.md", "Resume: claude --resume s-2\n")
	git("add", "-A")
	t.Setenv("GIT_COMMITTER_DATE", time.Now().Add(-time.Hour).Format(time.RFC3339))
	git("commit", "-qm", "an old handoff")
	os.Unsetenv("GIT_COMMITTER_DATE")
	pushed()
	run("on")
	end("a handoff from before", "from before you began to work alone")

	put(handoff, "Resume: claude --resume s-1\nmore\n")
	end("the handoff was changed", "1 uncommitted file(s)")
	git("commit", "-qam", "handoff")
	end("not pushed", "not on the remote")
	pushed()
	put("new/a.txt", "x")
	put("new/b.txt", "x")
	end("new files", "1 uncommitted file(s) or new folder(s)")
	if err := os.RemoveAll("new"); err != nil {
		t.Fatal(err)
	}
	end("all put away", ended)
	if got := run("status"); !strings.Contains(got, ended) {
		t.Errorf("status after the end: %q", got)
	}

	// Neither the user's git settings nor where the identity comes from change it.
	on()
	git("config", "color.ui", "always")
	git("config", "grep.patternType", "fixed")
	end("with settings of the user", ended, "s-1", "--as-is")
	on()
	end("the same, with nothing to excuse", ended)
	git("config", "--unset", "user.email")
	t.Setenv("GIT_COMMITTER_EMAIL", "env@t")
	t.Setenv("GIT_COMMITTER_NAME", "env")
	cmd := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "later")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	on()
	end("an identity from the environment", "commits after the handoff")
	git("reset", "-q", "--hard", "HEAD~1")
	os.Unsetenv("GIT_COMMITTER_EMAIL")
	os.Unsetenv("GIT_COMMITTER_NAME")
	git("config", "user.email", "t@t")

	on()
	git("switch", "-q", "-c", "next", "main~1")
	git("commit", "-q", "--allow-empty", "-m", "another task")
	end("work on a branch cut from before the handoff", "commits after the handoff")
	git("switch", "-q", "main")
	git("switch", "-q", "--detach")
	git("commit", "-q", "--allow-empty", "-m", "on no branch")
	end("a commit on no branch", "commits after the handoff")
	end("and the agent knows better", ended, "--as-is")

	// With no identity, nobody can say whose a commit is: it is never passed over.
	on()
	git("config", "user.useConfigOnly", "true")
	git("config", "--unset", "user.name")
	end("no identity", "commits after the handoff")
	git("config", "user.name", "t")

	git("switch", "-q", "main")
	gitAs("other@t", "commit", "-q", "--allow-empty", "-m", "of somebody else")
	end("others went on", ended)
	on()
	git("rm", "-q", handoff)
	git("commit", "-qm", "gone")
	end("no handoff of its own", "names this session")
	end("which nothing excuses", "cannot be skipped", "--as-is")

	// Private handoffs are never committed, and are put away all the same.
	on()
	if err := os.WriteFile(".gitignore", []byte("docs/handoff/*_private.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", ".gitignore")
	git("commit", "-qm", "private")
	end("private, and not written", "names this session", "--as-is")
	put("docs/handoff/2027-01-02_private.md", "Resume: claude --resume s-1\n")
	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes("docs/handoff/2027-01-02_private.md", later, later); err != nil {
		t.Fatal(err)
	}
	end("private, and written", ended)
	if err := os.RemoveAll("docs/handoff"); err != nil {
		t.Fatal(err)
	}
	git("reset", "-q", "--hard", "HEAD~1")

	// The mode of a session with no start record can still be turned off.
	git("config", "relevio.alone", "true")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s-9")
	if s, err := alone.Start(".", "s-9"); err != nil || s.Mode != alone.On {
		t.Fatalf("%s %v", s.Mode, err)
	}
	if got := run("off"); !strings.Contains(got, "OFF for this session") {
		t.Errorf("it cannot be turned off: %q", got)
	}

	// A git that cannot answer is never "nothing is missing".
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s-1")
	git("reset", "-q", "--hard", "HEAD~1")
	on()
	index, err := os.ReadFile(".git/index")
	if err != nil {
		t.Fatal(err)
	}
	put(".git/index", "broken")
	end("git cannot read what is not committed", "git could not say what is not committed")
	put(".git/index", string(index))
	end("and it can again", ended)

	if got := run("end", "--as-is", "--other"); !strings.Contains(got, "usage:") {
		t.Errorf("an unknown option was taken: %q", got)
	}
}

// The user's own way in from a terminal, where there is no session.
func TestStopAndStatusFromATerminal(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(dir, "cfg"))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	project := filepath.Join(dir, "project")
	if out, err := exec.Command("git", "init", "-q", project).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	t.Chdir(project)
	run := func(session, want string, args ...string) {
		t.Helper()
		t.Setenv("CLAUDE_CODE_SESSION_ID", session)
		var b bytes.Buffer
		out := bufio.NewWriter(&b)
		err := runAlone(out, args)
		out.Flush()
		got := b.String()
		if err != nil {
			got += "REFUSED " + err.Error()
		}
		if !strings.Contains(got, want) {
			t.Errorf("%v: got %q, want %q", args, got, want)
		}
	}
	for file, text := range map[string]string{
		".git/relevio/sessions/s-1": "1700000000\n", ".git/relevio/sessions/s-2": fmt.Sprintln(time.Now().Unix() + 2),
		filepath.Join(dir, "cfg/sessions", strconv.Itoa(os.Getpid())+".json"): `{"sessionId":"s-1"}`,
	} {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Now().Add(3 * time.Hour).Format("Mon 2 Jan 15:")
	run("", "no open session of this project works alone", "status")
	run("s-1", "until "+at, "on", "--for", "3h")
	run("s-1", "until "+at, "status")
	run("s-2", "only they can make it longer", "on", "--for", "9h")
	run("s-2", "usage:", "on", "--for")
	run("", "s-1, open for", "status")
	run("", "until "+at, "status")
	// The user comes back in another one, and hears that this one goes on without them.
	run("s-2", "STILL WORKING ALONE, in this project, as if the user were away:\n  s-1, open for", "off")
	if got := output(runOpen, "--offline"); !strings.Contains(got, "are working alone:\n  s-1, open for") {
		t.Errorf("who opens the project is not told: %s", got)
	}
	run("", "takes no session id", "stop", "s-1")
	run("", "worked alone: 1.", "stop")
	run("", "no open session of this project works alone", "status")
	run("s-1", "STOPPED, from a terminal", "status")
	run("s-1", "not working alone", "close")
	run("s-1", "the user stopped", "on")
	run("s-1", "OFF for this session", "off")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s-1")
	if got := output(runOpen, "--offline"); strings.Contains(got, "working alone") {
		t.Errorf("nobody works alone: %s", got)
	}
	run("s-1", "ON for this session", "on")
	// What the next session has to be told to find the work, and who lets go of whom.
	for _, want := range []string{"the branch to switch to and the full path of the handoff", "detaches itself from it", "git switch --detach", "detach it from this session", "it has to be this same one"} {
		run("s-1", want, "close")
	}
	run("s-2", "detach it from this session if the host has a tool for that, and then end", "on")
}
