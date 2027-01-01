package alone

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// A mark is kept while its conversation can be opened again, and the newest "off" always.
func TestWhichMarksAreForgotten(t *testing.T) {
	project(t)
	old := time.Now().Add(-40 * 24 * time.Hour)
	for name, text := range map[string]string{
		"gone": "away 10 20 /x", "kept": "away 11 20 /x", "first-off": "back 12 0", "last-off": "back 13 0",
	} {
		file := filepath.Join(marksDir(), name)
		put(t, file, text+"\n")
		if err := os.Chtimes(file, old, old); err != nil {
			t.Fatal(err)
		}
	}
	put(t, filepath.Join(marksDir(), "recent"), "away 14 20 /x\n")
	write := func() map[string]mark {
		t.Helper()
		if err := (mark{session: "new", away: true}).put(); err != nil {
			t.Fatal(err)
		}
		all, err := marks()
		if err != nil {
			t.Fatal(err)
		}
		return all
	}
	if all := write(); len(all) != 6 {
		t.Errorf("with no list of conversations nothing is known to be gone: %v", all)
	}
	put(t, filepath.Join(base.ConfigDir(), "projects", "p", "kept.jsonl"), "{}")
	if err := os.Remove(filepath.Join(marksDir(), "new")); err != nil {
		t.Fatal(err)
	}
	all := write()
	for name, want := range map[string]bool{"gone": false, "kept": true, "first-off": false, "last-off": true, "recent": true, "new": true} {
		if _, is := all[name]; is != want {
			t.Errorf("%s: %v", name, is)
		}
	}
}

// Whatever the clock did, an "off" is always newer than every absence before it.
func TestAnOffAlwaysCounts(t *testing.T) {
	project(t)
	put(t, filepath.Join(marksDir(), "a"), "away "+num(time.Now().Unix()+9_000_000)+" "+num(time.Now().Unix()+9_100_000)+" /x\n")
	put(t, filepath.Join(marksDir(), "strange"), "\x00\n")
	away := func(session, want string) {
		t.Helper()
		if got, err := Away(session, 0, nil); err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", session, got, err, want)
		}
	}
	away("b", "a")
	if err := Return("b"); err != nil {
		t.Fatal(err)
	}
	away("b", "")
	away("strange", "strange")
	away("c", "a")
}
