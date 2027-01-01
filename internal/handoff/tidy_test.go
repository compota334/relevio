package handoff

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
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

	if got := onlyIn(other, home); len(got) != 0 {
		t.Fatalf("a clean folder loses nothing: %v", got)
	}
	put(filepath.Join(other, ".env"), "KEY=1\n")       // a copy: the main folder has it
	put(filepath.Join(other, "deps", "lib"), "x\n")    // installed in both
	put(filepath.Join(other, "out", "result.csv"), "") // only here
	put(filepath.Join(other, "note.txt"), "")          // not committed
	got := onlyIn(other, home)
	slices.Sort(got)
	if want := []string{"note.txt", "out/"}; !slices.Equal(got, want) {
		t.Errorf("what only the folder has: got %q, want %q", got, want)
	}

	// The same name is not the same content.
	put(filepath.Join(home, "out", "older.csv"), "1")
	put(filepath.Join(other, ".env"), "KEY=2\n")
	put(filepath.Join(other, "node_modules", "x"), "") // made again by a command
	put(filepath.Join(other, ".gitignore"), ".env\ndeps/\nout/\nnode_modules/\n")
	got = onlyIn(other, home)
	slices.Sort(got)
	if want := []string{".env", ".gitignore", "note.txt", "out/"}; !slices.Equal(got, want) {
		t.Errorf("a folder and a file that differ: got %q, want %q", got, want)
	}
	// What a setting of git hides, and a commit that only this folder names.
	git(home, "config", "status.showUntrackedFiles", "no")
	git(other, "switch", "-q", "--detach")
	git(other, "commit", "-q", "--allow-empty", "-m", "alone")
	got = onlyIn(other, home)
	slices.Sort(got)
	if want := []string{"(commits that are on no branch)", ".env", ".gitignore", "note.txt", "out/"}; !slices.Equal(got, want) {
		t.Errorf("hidden files and lost commits: got %q, want %q", got, want)
	}
	few := comparison{files: 1, bytes: 1 << 20}
	if few.isCopy(filepath.Join(other, "deps"), filepath.Join(home, "deps")) {
		t.Error("what was not looked at whole passed for a copy")
	}
}

// A closed session leaves its folder on no branch: its conversation says which one it was.
func TestTheFolderOfASessionOnNoBranch(t *testing.T) {
	home := t.TempDir()
	tree := filepath.Join(home, ".claude", "worktrees", "w")
	if err := os.MkdirAll(tree, 0o755); err != nil {
		t.Fatal(err)
	}
	talk := filepath.Join(home, "talk.jsonl")
	line, _ := json.Marshal(map[string]string{"cwd": filepath.Join(tree, "src")})
	if err := os.WriteFile(talk, append(line, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	o := &opening{repo: &repo{}, folders: []checkout{{path: home}, {path: tree}}, talks: map[string]string{"a": talk}}
	if got := o.foldersOf("a", "gone"); !slices.Equal(got, []string{tree}) {
		t.Errorf("got %q, want %q", got, tree)
	}
	if got := o.foldersOf("b", "gone"); len(got) != 0 {
		t.Errorf("a session with no conversation: %q", got)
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
