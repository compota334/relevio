package handoff

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

	if got, err := onlyIn(other, home); err != nil || len(got) != 0 {
		t.Fatalf("a clean folder loses nothing: %v %v", got, err)
	}
	put(filepath.Join(other, ".env"), "KEY=1\n")       // a copy: the main folder has it
	put(filepath.Join(other, "deps", "lib"), "x\n")    // installed in both
	put(filepath.Join(other, "out", "result.csv"), "") // only here
	put(filepath.Join(other, "note.txt"), "")          // not committed
	got, err := onlyIn(other, home)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if want := []string{"note.txt", "out/"}; !slices.Equal(got, want) {
		t.Errorf("what only the folder has: got %q, want %q", got, want)
	}
}
