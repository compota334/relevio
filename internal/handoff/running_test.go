//go:build linux

package handoff

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/compota334/relevio/internal/base"
)

// What a session's command left running is found by the session's mark, even when
// it was detached, and nothing of its arguments is shown.
func TestWhatASessionLeftRunning(t *testing.T) {
	const id = "11111111-2222-4333-8444-555555555555"
	start := func(env ...string) int {
		cmd := exec.Command("sh", "-c", "sleep 60 & wait", "--token=secret-value")
		cmd.Env = append(slices.DeleteFunc(os.Environ(), func(e string) bool { return strings.HasPrefix(e, "CLAUDE") }), env...)
		cmd.Dir = t.TempDir()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = exec.Command("pkill", "-P", strconv.Itoa(cmd.Process.Pid)).Run()
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		})
		return cmd.Process.Pid
	}
	task := start("CLAUDE_CODE_SESSION_ID="+id, "CLAUDE_CODE_CHILD_SESSION=1")
	server := start("CLAUDE_CODE_SESSION_ID=" + id) // a tool server: the host's own
	other := start()

	all, known := base.LaunchedBySessions()
	if !known {
		t.Fatal("not known on Linux")
	}
	var mine []base.Launched
	for _, p := range all {
		if p.PID == server || p.PID == other || p.PID == os.Getpid() {
			t.Errorf("%d is not a task", p.PID)
		}
		if p.Session == id {
			mine = append(mine, p)
		}
	}
	if len(mine) != 1 || mine[0].PID != task {
		t.Fatalf("%+v, want only %d", mine, task)
	}
	line := strings.Join(runningLines(mine), "\n")
	if !strings.Contains(line, "process "+strconv.Itoa(task)+", sh") || strings.Contains(line, "secret-value") {
		t.Error(line)
	}
}

// The window of an open session keeps the names it had, and the session each one
// belonged to, after the current one.
func TestAnOpenSessionIsNotTakenForAnOlderOne(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sessions"), 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "sessions", strconv.Itoa(os.Getpid())+".json")
	if err := os.WriteFile(file, []byte(`{"pid":1,"sessionId":"now","formerNames":[{"name":"a","sessionId":"before"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if live := openSessions(dir); !live["now"] || live["before"] {
		t.Error(live)
	}
}
