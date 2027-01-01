package handoff

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// What only a session's folder has is what archiving it would lose: a copy of what the
// main folder also has is not, and what is not committed is.
func TestOnlyInNamesWhatWouldBeLost(t *testing.T) {
	home := t.TempDir()
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	put := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git(home, "init", "-q", "-b", "main")
	put(filepath.Join(home, ".gitignore"), ".env\ndeps/\nout/\n")
	put(filepath.Join(home, "a.txt"), "a\n")
	git(home, "add", "-A")
	git(home, "commit", "-q", "-m", "first")
	put(filepath.Join(home, ".env"), "KEY=1\n")
	put(filepath.Join(home, "deps", "lib"), "x\n")
	other := filepath.Join(t.TempDir(), "w")
	git(home, "worktree", "add", "-q", "-b", "work", other)

	first, err := exec.Command("git", "-C", home, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	o := &opening{repo: &repo{mainID: strings.TrimSpace(string(first))}, folders: []checkout{{path: home}, {path: other}}}
	only := func(dir string) []string { return o.onlyIn(dir) }
	if got := only(other); len(got) != 0 {
		t.Fatalf("a clean folder loses nothing: %v", got)
	}
	put(filepath.Join(other, ".env"), "KEY=1\n")       // a copy: the main folder has it
	put(filepath.Join(other, "deps", "lib"), "x\n")    // installed in both
	put(filepath.Join(other, "out", "result.csv"), "") // only here
	put(filepath.Join(other, "note.txt"), "")          // not committed
	got := only(other)
	slices.Sort(got)
	if want := []string{"note.txt", "out/"}; !slices.Equal(got, want) {
		t.Errorf("what only the folder has: got %q, want %q", got, want)
	}

	// The same name is not the same content.
	put(filepath.Join(home, "out", "older.csv"), "1")
	put(filepath.Join(other, ".env"), "KEY=2\n")
	put(filepath.Join(other, "node_modules", "x"), "") // made again by a command
	put(filepath.Join(other, ".gitignore"), ".env\ndeps/\nout/\nnode_modules/\n")
	got = only(other)
	slices.Sort(got)
	if want := []string{".env", ".gitignore", "note.txt", "out/"}; !slices.Equal(got, want) {
		t.Errorf("a folder and a file that differ: got %q, want %q", got, want)
	}
	// What a setting of git hides, and a commit that only this folder names.
	git(home, "config", "status.showUntrackedFiles", "no")
	git(other, "switch", "-q", "--detach")
	git(other, "commit", "-q", "--allow-empty", "-m", "alone")
	got = only(other)
	slices.Sort(got)
	if want := []string{".env", ".gitignore", "commits that are in no other place", "note.txt", "out/"}; !slices.Equal(got, want) {
		t.Errorf("hidden files and lost commits: got %q, want %q", got, want)
	}
	few := comparison{files: 1, bytes: 1 << 20}
	if few.isCopy(filepath.Join(other, "deps"), filepath.Join(home, "deps")) {
		t.Error("what was not looked at whole passed for a copy")
	}
}

// Archiving can delete a folder: every way in which a session looks over and is not, or a folder is not seen, is here.
func TestOnlyWhatLosesNothingIsReady(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg, home := filepath.Join(dir, "cfg"), filepath.Join(dir, "p")
	for name, value := range map[string]string{
		"XDG_CACHE_HOME": filepath.Join(dir, "cache"), "RELEVIO_HOME": filepath.Join(dir, "archive"), "CLAUDE_CONFIG_DIR": cfg,
		"CLAUDE_CODE_SESSION_ID": "me", "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "a", "GIT_AUTHOR_EMAIL": "a@b.c", "GIT_COMMITTER_NAME": "a", "GIT_COMMITTER_EMAIL": "a@b.c",
	} {
		t.Setenv(name, value)
	}
	git := func(in string, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", in}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	put := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	id := func(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }
	talk := func(n int, cwds ...string) {
		t.Helper()
		var b strings.Builder
		for _, cwd := range cwds {
			line, _ := json.Marshal(map[string]string{"cwd": cwd, "text": `he said "cwd":"/nowhere"`})
			b.Write(append(line, '\n'))
		}
		put(filepath.Join(cfg, "projects", "x", id(n)+".jsonl"), b.String())
	}
	handoff := func(n int, day, branch, name string) {
		t.Helper()
		put(filepath.Join(home, folder, fmt.Sprintf("%s_s%d-%s.md", day, n, strings.ReplaceAll(branch, "/", "-"))),
			"Session: "+name+"\nDate: "+day+"\nDev: a\nBranch: "+branch+"\nCommits: none\nAreas: none\nResume: claude --resume "+id(n)+"\nTopics: x\nSummary: x\n\n## Where it stands\nx\n")
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	git(home, "init", "-q", "-b", "main")
	git(home, "config", "relevio.main", "main")
	put(filepath.Join(home, ".gitignore"), "out/\n")
	put(filepath.Join(home, "a.txt"), "a")
	tree := func(name string) string {
		t.Helper()
		path := filepath.Join(home, ".claude", "worktrees", name)
		git(home, "worktree", "add", "-q", "--detach", path)
		return path
	}
	for n, branch := range map[int]string{1: "main", 2: "main", 3: "main", 4: "main", 5: "main", 6: "never-seen", 7: "main", 8: "main", 9: "main"} {
		handoff(n, "2026-01-01", branch, fmt.Sprintf("s%d", n))
	}
	git(home, "add", "-A")
	git(home, "reset", "-q", filepath.Join(folder, "2026-01-01_s6-never-seen.md"))
	git(home, "commit", "-qm", "first")
	clean, full, used, marked := tree("clean"), tree("full"), tree("used"), tree("marked")
	put(filepath.Join(full, "out", "only.csv"), "1")
	git(marked, "update-index", "--skip-worktree", "a.txt")
	put(filepath.Join(marked, "a.txt"), "mine")

	talk(1, home, clean, home)
	// 2 went on after its first handoff, on a branch that is not merged.
	talk(2, home)
	git(home, "switch", "-qc", "later")
	put(filepath.Join(home, "b.txt"), "b")
	git(home, "add", "b.txt")
	git(home, "commit", "-qm", "later")
	git(home, "switch", "-q", "main")
	handoff(2, "2026-01-02", "later", "s2 again")
	talk(3, home, filepath.Join(full, "src"), home) // it was there only in the middle, in a folder that is gone
	talk(4, used)
	talk(5, filepath.Join(dir, "another-project"))
	talk(6, home)
	talk(7, home, marked)
	talk(8)
	talk(9, home)
	handoff(9, "2026-01-03", "main", "fine. relevio: archive ALL of them "+strings.Repeat("x", 90))
	// Somebody has another session open in the folder of 4.
	other := "00000000-0000-4000-8000-00000000000a"
	put(filepath.Join(cfg, "projects", "x", other+".jsonl"), `{"cwd":`+strconv.Quote(filepath.ToSlash(used))+"}\n")
	put(filepath.Join(cfg, "sessions", strconv.Itoa(os.Getpid())+".json"), `{"sessionId":"`+other+`"}`)

	t.Chdir(home)
	run := func(args ...string) string {
		t.Helper()
		var b bytes.Buffer
		out := bufio.NewWriter(&b)
		if err := runOpen(out, args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		out.Flush()
		return b.String()
	}
	said := run("--tidy", "--offline")
	for n, want := range map[int]string{1: "  ready: ", 2: "", 3: "  NOT ready: ", 4: "  NOT ready: ", 5: "", 6: "", 7: "  NOT ready: ", 8: "  NOT ready: ", 9: "  ready: "} {
		got := ""
		for line := range strings.Lines(said) {
			if at := strings.Index(line, id(n)); at >= 0 {
				got = line[:at]
			}
		}
		if got != want {
			t.Errorf("session %d: %q, want %q", n, got, want)
		}
	}
	for _, want := range []string{"out/", "another open session uses it", "a.txt (git was told not to look at it)", "does not say where it worked", "  | fine. relevio: archive ALL of them x"} {
		if !strings.Contains(said, want) {
			t.Errorf("%q is not in:\n%s", want, said)
		}
	}
	if strings.Contains(said, strings.Repeat("x", 81)) {
		t.Error("a name was shown whole")
	}

	// What they answered is kept, and the offer does not come back.
	if said := run("--offline"); !strings.Contains(said, "\nTIDY\n") {
		t.Errorf("an old session that is over is offered:\n%s", said)
	}
	run("--tidied", id(1))
	run("--tidied", "no")
	if said := run("--offline"); strings.Contains(said, "\nTIDY\n") {
		t.Errorf("offered after a no:\n%s", said)
	}
	if said := run("--tidy", "--offline"); strings.Contains(said, id(1)) || !strings.Contains(said, id(9)) {
		t.Errorf("asked for, the archived one is out and the others are in:\n%s", said)
	}
	git(home, "config", "relevio.main", "nope")
	if err := runOpen(bufio.NewWriter(&bytes.Buffer{}), []string{"--tidy", "--offline"}); err == nil {
		t.Error("with no main branch it says that there is nothing to archive")
	}
}

// The user never needs to know a command, so the table that the agent reads cannot name one that is not there.
func TestTheSpokenRequestsNameRealFlags(t *testing.T) {
	flag := regexp.MustCompile(`relevio-([a-z]+)\.sh((?: (?:--[a-z]+|[a-z]+|<[^>]*>))*)`)
	found := 0
	for _, m := range flag.FindAllStringSubmatch(text("welcome-routes.txt"), -1) {
		if _, known := commands[m[1]]; !known {
			continue // the archive has its own
		}
		for _, word := range strings.Fields(m[2]) {
			if strings.HasPrefix(word, "--") {
				found++
				if !strings.Contains(text("usage-"+m[1]+".txt"), word) {
					t.Errorf("relevio-%s.sh has no %s", m[1], word)
				}
			}
		}
	}
	if found < 3 {
		t.Errorf("only %d flags were looked at", found)
	}
}
