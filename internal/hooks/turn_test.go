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
	set := func(on bool) {
		t.Helper()
		s, err := alone.Of(project, "s-1")
		if err != nil {
			t.Fatal(err)
		}
		s.On, s.Seen = on, ""
		if err := s.Save(); err != nil {
			t.Fatal(err)
		}
	}

	step("a user is there", none, "")
	set(true)
	step("nothing runs", none, "nobody would ever wake this session")
	step("it was already sent back", `"stop_hook_active":true,`+none, "")
	step("a subagent", `"agent_id":"x",`+none, "")
	step("a task of its own runs", `"background_tasks":[{"id":"b"}],"session_crons":[]`, "")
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

	write(t, project+"/docs/handoff/2026-01-01_x.md", "Resume: claude --resume s-1\n")
	step("a handoff nobody else can see", none, "not committed")
	git("add", "-A")
	git("commit", "-qm", "handoff")
	step("put away", none, "")
	step("put away, with a clock left", clock, "1 clock and no processes")
	write(t, project+"/a.txt", "more work after the handoff")
	git("commit", "-qam", "c")
	step("work after the handoff", none, "commits after it")
	write(t, project+"/docs/handoff/2026-01-01_x.md", "Resume: claude --resume s-1\nmore\n")
	git("commit", "-qam", "handoff again")
	step("put away again", none, "")
	git("remote", "add", "origin", "/nowhere")
	step("not pushed", none, "not on the remote")
	git("update-ref", "refs/remotes/origin/x", "HEAD")
	step("pushed", none, "")
	set(false)
	step("the user is back", none, "")

	// A whole project can work this way, and one session can still leave it.
	git("config", alone.Setting, "true")
	step("this session said no", none, "")
	if err := os.RemoveAll(project + "/.git/relevio/alone"); err != nil {
		t.Fatal(err)
	}
	git("commit", "-q", "--allow-empty", "-m", "d")
	step("the project says yes", none, "commits after it")
}
