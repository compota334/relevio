package base

import (
	"os"
	"path/filepath"
	"testing"
)

// A project can bring a link with the name of the temporary file, to a file of the user's.
func TestReplaceNeverWritesThroughALink(t *testing.T) {
	dir := t.TempDir()
	victim, file := filepath.Join(dir, "victim"), filepath.Join(dir, "settings.json")
	if err := os.WriteFile(victim, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, write := range map[string]func() error{
		"ReplaceWith": func() error { return ReplaceWith(file, 0o644, []byte("new")) },
		"ReplaceIf":   func() error { return ReplaceIf(file, 0o644, []byte("new"), func() bool { return true }) },
	} {
		if err := os.Symlink(victim, Beside(file)); err != nil {
			t.Skip("no links here")
		}
		if err := write(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got, _ := os.ReadFile(victim); string(got) != "mine" {
			t.Errorf("%s wrote through the link: %q", name, got)
		}
		if info, _ := os.Stat(victim); !OnWindows && info.Mode().Perm() != 0o600 {
			t.Errorf("%s changed the mode of the file behind the link: %v", name, info.Mode())
		}
		if got, _ := os.ReadFile(file); string(got) != "new" {
			t.Errorf("%s: %q", name, got)
		}
	}
}
