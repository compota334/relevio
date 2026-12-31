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
	ask := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", project}, args...)...).Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return string(out)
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

	// From here on there is a handoff. Every case starts from one that is delivered.
	const name = "/docs/handoff/2026-01-01_x.md"
	handoff := func(extra string) { write(t, project+name, "Resume: claude --resume s-1\n"+extra) }
	deliver := func() {
		t.Helper()
		if ask("status", "--porcelain") != "" {
			git("add", "-A")
			git("commit", "-qm", "handoff")
		}
		git("update-ref", "refs/remotes/origin/"+strings.TrimSpace(ask("rev-parse", "--abbrev-ref", "HEAD")), "HEAD")
		set(true)
	}
	git("config", "user.email", "t@t")
	git("remote", "add", "origin", "/nowhere")
	handoff("")
	step("a handoff nobody else can see", none, "not committed")
	deliver()
	step("put away", none, "")
	if s, _ := alone.Of(project, "s-1"); s.On {
		t.Error("a session that ended is still the one in charge")
	}

	set(true)
	step("put away, with a clock left", clock, "1 clock and no processes")
	step("the same clock, on purpose", clock, "")

	set(true)
	write(t, project+"/new/b.txt", "not committed")
	step("files after the handoff", none, "uncommitted files (1)")
	step("said once: they may be somebody else's", none, "")
	set(true)
	handoff("more\n")
	step("the handoff itself was changed", none, "uncommitted files (2)")
	git("add", "-A")
	git("commit", "-qm", "changed")
	step("... and not pushed", none, "not on the remote")
	deliver()
	step("... and pushed", none, "")

	set(true)
	git("switch", "-q", "-c", "feat2")
	git("commit", "-q", "--allow-empty", "-m", "on another branch")
	step("a commit on a branch made later", none, "commits after the handoff")
	set(true)
	git("switch", "-q", "--detach")
	git("commit", "-q", "--allow-empty", "-m", "on no branch")
	step("a commit on no branch", none, "commits after the handoff")

	// A session that is fine is left alone: its branch was merged and deleted, others
	// went on from there, and another branch has a later handoff of the same name.
	git("switch", "-q", "-c", "work", "feat2")
	handoff("work\n")
	deliver()
	git("switch", "-q", "-c", "trunk", "work~1")
	git("merge", "-q", "--no-ff", "-m", "merge", "work")
	git("branch", "-qD", "work")
	git("-c", "user.email=other@t", "commit", "-q", "--allow-empty", "-m", "of somebody else")
	git("update-ref", "refs/remotes/origin/trunk", "HEAD")
	step("merged, and others went on", none, "")
	set(true)
	git("switch", "-q", "-c", "theirs")
	write(t, project+name, "Resume: claude --resume s-2\n")
	git("commit", "-qam", "same name, another session")
	git("switch", "-q", "trunk")
	step("the same name on another branch", none, "")

	// A whole project can work this way, and one session can still leave it.
	git("config", alone.Setting, "true")
	set(false)
	step("this session said no", none, "")
	if err := os.RemoveAll(project + "/.git/relevio/alone"); err != nil {
		t.Fatal(err)
	}
	write(t, project+"/new/c.txt", "not committed")
	step("the project says yes", none, "uncommitted files (1)")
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
