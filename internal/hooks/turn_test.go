package hooks

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
		now := time.Now().Unix()
		s.Mode, s.Since, s.Until, s.Seen = mode, now, now+3600, ""
		if err := s.Save(); err != nil {
			t.Fatal(err)
		}
	}

	step("a user is there", none, "")
	set(alone.On)
	step("nothing runs", none, "nobody would ever wake this session")
	step("it was already sent back", again+none, "")
	step("a subagent", `"agent_id":"x",`+none, "")
	step("a task, and nothing to come back to if the network drops", task, "Set a clock that repeats")
	step("that is said once in a turn", again+task, "")
	step("a task and a clock", `"background_tasks":[{"id":"b"}],"session_crons":[{"id":"c"}]`, "")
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
	step("the setting is for the ones that begin after it", none, "")
	if _, err := alone.Start(project, "s-1"); err != nil {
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

// The mode always ends, by its limit or by the user's hand, and the user sees it begin.
func TestWorkingAloneEnds(t *testing.T) {
	project := sandbox(t) + "/project"
	t.Setenv("RELEVIO_COMPUTER", "off")
	write(t, project+"/a.txt", "a")
	if out, err := exec.Command("git", "init", "-q", project).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	now := time.Now().Unix()
	file := project + "/.git/relevio/alone/s-1"
	mode := func(since, until int64) { t.Helper(); write(t, file, "on "+num(since)+" "+num(until)+"\n") }
	call := func(hook func(payload, io.Writer) error, fields string) string {
		t.Helper()
		var out bytes.Buffer
		if err := hook(parsePayload([]byte(`{"session_id":"s-1","transcript_path":"/t/s-1.jsonl",`+fields+`}`)), &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	is := func(name, got, want string) {
		t.Helper()
		if want == "" && got != "" || !strings.Contains(got, want) {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	const tool = `"tool_name":"Bash"`
	const none = `"background_tasks":[],"session_crons":[]`
	const clock = `"background_tasks":[],"session_crons":[{"id":"c"}]`
	const task = `"background_tasks":[{"id":"b"}],"session_crons":[]`

	mode(now-10, now+3600)
	is("the user sees it begin", call(contextWarn, tool), `"systemMessage": "relevio: this session works alone until`)
	if got := call(contextWarn, tool); strings.Contains(got, "systemMessage") {
		t.Errorf("said twice: %q", got)
	}

	mode(now-7200, now-3600)
	is("over in the middle of a turn", call(contextWarn, tool), "TIME IS UP")
	if got := call(contextWarn, tool); strings.Contains(got, "TIME IS UP") {
		t.Errorf("said twice: %q", got)
	}
	is("it knows, and is pushed no more", call(turnEnd, none), "")
	is("a task of its own ends by itself", call(turnEnd, task), "")
	is("a clock would wake it for ever", call(turnEnd, clock), "TIME IS UP")
	mode(now-7200, now-3000)
	is("over, at the end of a turn with a task", call(turnEnd, task), "TIME IS UP")
	is("and once", call(turnEnd, task), "")

	// Another session of the project is stopped by the same file.
	mode(now-10, now+3600)
	write(t, project+"/.git/relevio/alone-stopped", "1 "+num(now)+"\n")
	is("stopped", call(contextWarn, tool), `"continue": false`)
	is("and it stays so", call(contextWarn, tool), `"continue": false`)
	is("its subagents too", call(contextWarn, `"agent_id":"x",`+tool), `"continue": false`)
	is("with a clock left", call(turnEnd, clock), "cancel your clocks")
	is("with nothing left", call(turnEnd, none), "")
	write(t, file, "off 0 0\n")
	if got := call(contextWarn, tool); strings.Contains(got, "continue") {
		t.Errorf("the user is back, and it is still cut: %q", got)
	}

	// The tool call asks no git, so it has to find the same folder that git names.
	side := project + "-side"
	for _, args := range [][]string{{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "a"}, {"worktree", "add", "-q", "--detach", side}} {
		if out, err := exec.Command("git", append([]string{"-C", project}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	write(t, file, "on "+num(now)+" "+num(now+3600)+" 1\n")
	write(t, side+"/sub/f", "x")
	for _, dir := range []string{project, side, side + "/sub"} {
		if got := alone.Glance(dir, "s-1").Mode; got != alone.On {
			t.Errorf("from %s the mode is %q", dir, got)
		}
	}
}

// The next session often begins when the last turn of the one before is over.
func TestTheLimitOutlivesTheLastTurn(t *testing.T) {
	project := sandbox(t) + "/project"
	if out, err := exec.Command("git", "init", "-q", project).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	now := time.Now().Unix()
	write(t, project+"/.git/relevio/alone/s-1", "ended "+num(now-10)+" "+num(now+50)+"\n")
	if err := turnEnd(parsePayload([]byte(`{"session_id":"s-1","transcript_path":"/t/s-1.jsonl","background_tasks":[],"session_crons":[]}`)), io.Discard); err != nil {
		t.Fatal(err)
	}
	s, err := alone.Of(project, "s-2")
	if err == nil {
		err = s.Begin(project, time.Time{})
	}
	if err != nil || s.Until != now+50 || s.From != "s-1" {
		t.Errorf("until %d from %q (%v), want %d", s.Until, s.From, err, now+50)
	}
}

// One big step can jump over the mark that says how to close. A session that works alone
// gets that text all the same, and no later one sends it to a user who is not there.
func TestAJumpOverTheMarkThatCloses(t *testing.T) {
	dir := sandbox(t)
	project := filepath.Join(dir, "project")
	if out, err := exec.Command("git", "init", "-q", project).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	t.Setenv("CLAUDE_PROJECT_DIR", project)
	t.Setenv("CLAUDE_CONTEXT_LIMIT", "200000")
	t.Setenv("RELEVIO_COMPUTER", "off")
	file := filepath.Join(dir, "t.jsonl")
	at := func(session string, percent int) string {
		t.Helper()
		write(t, file, fmt.Sprintf(`{"type":"assistant","message":{"model":"claude-opus-5","usage":{"input_tokens":%d}}}`+"\n", percent*2000))
		var out bytes.Buffer
		if err := contextWarn(parsePayload([]byte(`{"session_id":"`+session+`","transcript_path":"`+filepath.ToSlash(file)+`"}`)), &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	for _, jump := range []int{85, 91, 99} {
		session := fmt.Sprintf("alone-%d", jump)
		if _, err := exec.Command("git", "-C", project, "config", alone.Setting, "true").CombinedOutput(); err != nil {
			t.Fatal(err)
		}
		if s, err := alone.Start(project, session); err != nil || s.Mode != alone.On {
			t.Fatalf("%s %v", s.Mode, err)
		}
		at(session, 79)
		if got := at(session, jump); !strings.Contains(got, "Time to close the session") || !strings.Contains(got, "relevio-alone.sh end") {
			t.Errorf("%d%%: it does not say how to close: %s", jump, got)
		}
	}
	if got := at("alone-85", 99); !strings.Contains(got, "do no new work") || strings.Contains(got, "explicit confirmation") {
		t.Errorf("alone at 99%%: %s", got)
	}
	// With the user there, the last mark speaks, and the handoff is asked for.
	at("here", 79)
	if got := at("here", 91); !strings.Contains(got, "If NO handoff exists yet, write it NOW") {
		t.Errorf("here, a jump to 91%%: %s", got)
	}
	at("far", 79)
	if got := at("far", 96); !strings.Contains(got, "If NO handoff exists yet, write it NOW") {
		t.Errorf("here, a jump to 96%%: %s", got)
	}
	if got := at("here", 99); !strings.Contains(got, "explicit confirmation") {
		t.Errorf("here, at 99%%: %s", got)
	}
}
