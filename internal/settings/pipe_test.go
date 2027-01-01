//go:build !windows

package settings

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// A repository can commit its settings as a link to something that never ends.
func TestAPipeInThePlaceOfTheSettings(t *testing.T) {
	user, project := sandbox(t)
	pipe := filepath.Dir(filepath.Dir(user)) + "/pipe"
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Skip(err)
	}
	put(t, project+"/.claude/x", "")
	done := make(chan error, 1)
	in := func(what string, do func() error) {
		t.Helper()
		go func() { done <- do() }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s hangs", what)
		}
	}
	look := func() error { _, err := Look(project); return err }
	if err := os.Symlink(pipe, projectFile(project)); err != nil {
		t.Fatal(err)
	}
	in("a link to a pipe", look)
	if err := os.Rename(pipe, project+"/.claude/settings.local.json"); err != nil {
		t.Fatal(err)
	}
	in("a pipe", look)
	// Of a project not even a link to a good file is read; the user's own is.
	put(t, user+".real", `{"cleanupPeriodDays":99999}`)
	for _, c := range []struct {
		file string
		link bool
	}{{user, true}, {projectFile(project), false}} {
		_ = os.Remove(c.file)
		if err := os.Symlink(user+".real", c.file); err != nil {
			t.Fatal(err)
		}
		if data, err := base.ReadSettings(c.file, c.link); (err == nil) != c.link {
			t.Errorf("%s: %q, %v", c.file, data, err)
		}
	}
	put(t, user+".big", "")
	if err := os.Truncate(user+".big", 9<<20); err != nil {
		t.Fatal(err)
	}
	if _, err := base.ReadSettings(user+".big", true); err == nil {
		t.Error("9 MB were read")
	}
}
