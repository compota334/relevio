package hooks

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/compota334/relevio/internal/alone"
)

func TestATurnThatWorksAloneNeverGoesQuiet(t *testing.T) {
	project := sandbox(t) + "/project"
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", project, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write(t, project+"/a.txt", "a")
	git("init", "-q")
	git("add", "-A")
	git("commit", "-qm", "a")

	const none = `"background_tasks":[],"session_crons":[]`
	const clock = `"background_tasks":[],"session_crons":[{"id":"c"}]`
	const task = `"background_tasks":[{"id":"b"}],"session_crons":[]`
	const again = `"stop_hook_active":true,`
	step := func(name, fields, want string) {
		t.Helper()
		var out bytes.Buffer
		if err := turnEnd(parsePayload([]byte(`{"session_id":"s-1","transcript_path":"/t/s-1.jsonl",`+fields+`}`)), &out); err != nil {
			t.Fatal(err)
		}
		got := out.String()
		if want == "" && got != "" || !strings.Contains(got, want) || want != "" && !strings.Contains(got, `"decision": "block"`) {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	mode := func() string {
		t.Helper()
		s, err := alone.Of(project, "s-1")
		if err != nil {
			t.Fatal(err)
		}
		return s.Mode
	}
	set := func(mode string) {
		t.Helper()
		s, err := alone.Of(project, "s-1")
		if err != nil {
			t.Fatal(err)
		}
		s.Mode, s.Seen = mode, ""
		if err := s.Save(); err != nil {
			t.Fatal(err)
		}
	}

	step("a user is there", none, "")
	set(alone.On)
	step("nothing runs", none, "nobody would ever wake this session")
	step("it was already sent back", again+none, "")
	step("a subagent", `"agent_id":"x",`+none, "")
	step("a task of its own runs", task, "")
	step("a Claude Code that does not say", `"stop_hook_active":false`, "")
	step("fields that are not lists", `"background_tasks":null,"session_crons":null`, "")

	step("a clock, the first time", clock, "")
	step("a clock that only waits", clock, "nothing changed in the project")
	write(t, project+"/a.txt", "work not committed yet")
	step("a clock, after some work", clock, "")
	write(t, project+"/a.txt", "work not committed, once more")
	step("the same file again", clock, "")
	git("commit", "-qam", "b")
	step("a commit", clock, "")
	step("and quiet again", clock, "nothing changed in the project")

	// A handoff alone proves nothing: it may be old. Only the command ends a session.
	write(t, project+"/docs/handoff/2026-01-01_x.md", "Resume: claude --resume s-1\n")
	step("a handoff, and it did not end", none, "nobody would ever wake this session")

	set(alone.Ended)
	step("ended in the turn it was sent back", again+none, "")
	if mode() != alone.Off {
		t.Error("a session that ended still works alone")
	}
	step("the user writes to it later", none, "")
	set(alone.Ended)
	step("ended, with a clock left", clock, "no background tasks and 1 clock")
	step("that is said once", clock, "")
	set(alone.Ended)
	step("ended, with a task left", task, "1 background task and no clocks")

	set(alone.Off)
	step("the user is back", none, "")
	// A whole project can work this way, and one session can still leave it.
	git("config", alone.Setting, "true")
	step("this session said no", none, "")
	if err := os.RemoveAll(project + "/.git/relevio/alone"); err != nil {
		t.Fatal(err)
	}
	step("the project says yes", none, "nobody would ever wake this session")
}

// What is done in a folder of its own, or inside a new folder, is work too.
func TestLookSeesEveryFolder(t *testing.T) {
	project := sandbox(t) + "/project"
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", project, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write(t, project+"/a.txt", "a")
	git("init", "-q")
	git("add", "-A")
	git("commit", "-qm", "a")
	git("worktree", "add", "-q", "--detach", project+"-side")
	write(t, project+"/new/sub/f", "one")
	last := alone.Look(project)
	changed := func(what string) {
		t.Helper()
		now := alone.Look(project)
		if now == "" || now == last {
			t.Errorf("%s was not seen", what)
		}
		last = now
	}
	write(t, project+"/new/sub/f", "one and two")
	changed("a file inside a new folder")
	write(t, project+"-side/g", "x")
	changed("a file in another folder of the project")
	cmd := exec.Command("git", "-C", project+"-side", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "b")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	changed("a commit on no branch")
	if alone.Look(project) != last {
		t.Error("nothing was done, and it looks different")
	}
}
