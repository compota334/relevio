package alone

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// A mark is kept while its conversation can be opened again, and the newest "off" always.
func TestWhichMarksAreForgotten(t *testing.T) {
	project(t)
	old := time.Now().Add(-40 * 24 * time.Hour)
	for name, text := range map[string]string{
		"gone": "away 10 20 20 /x", "kept": "away 11 20 20 /x", "first-off": "back 12 0", "last-off": "back 13 0",
	} {
		file := filepath.Join(marksDir(), name)
		put(t, file, text+"\n")
		if err := os.Chtimes(file, old, old); err != nil {
			t.Fatal(err)
		}
	}
	put(t, filepath.Join(marksDir(), "recent"), "away 14 20 20 /x\n")
	write := func() map[string]mark {
		t.Helper()
		if err := (mark{session: "new", kind: away}).put(); err != nil {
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
	put(t, filepath.Join(marksDir(), "a"), "away "+num(time.Now().Unix()+9_000_000)+" "+num(time.Now().Unix()+9_100_000)+" "+num(time.Now().Unix()+9_100_000)+" /x\n")
	put(t, filepath.Join(marksDir(), "strange"), "\x00\n")
	is := func(session, want string) {
		t.Helper()
		if got, err := Away(session, 0, nil); err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", session, got, err, want)
		}
	}
	is("b", "a")
	if err := Return("b"); err != nil {
		t.Fatal(err)
	}
	is("b", "")
	is("strange", "strange")
	is("c", "a")
}

// Whoever opens a session passes its limit on, in any repository, and only the user gives
// more: with an 'off' in that one, and not in the first.
func TestTheLimitGoesWhereTheNextOneOpens(t *testing.T) {
	a, b := project(t), project(t)
	opens := func(session, dir string) {
		t.Helper()
		state, now := filepath.Join(dir, ".git", "relevio"), time.Now().Unix()
		put(t, filepath.Join(state, "sessions", session), num(now))
		if err := Opened(session, now, []string{state}); err != nil {
			t.Fatal(err)
		}
	}
	on := func(session, dir string, long time.Duration) error {
		t.Helper()
		s := of(t, dir, session)
		until := time.Time{}
		if long > 0 {
			until = time.Now().Add(long)
		}
		err := s.Begin(dir, until)
		if err == nil {
			save(t, s)
		}
		return err
	}
	off := func(session, dir string) {
		t.Helper()
		s := of(t, dir, session)
		if err := s.TurnOff(); err != nil {
			t.Fatal(err)
		}
	}
	left := func(name, session, dir string, want time.Duration) {
		t.Helper()
		got := time.Until(time.Unix(of(t, dir, session).Until, 0))
		if got > want || got < want-time.Minute {
			t.Errorf("%s: %s left, want %s", name, got, want)
		}
	}
	refused := func(name string, err error, want string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", name, err, want)
		}
	}
	begins := func(name string, err error) {
		t.Helper()
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	begins("a", on("a", a, time.Hour))
	// The same session gets no new time by going to another repository.
	put(t, filepath.Join(b, ".git", "relevio", "sessions", "a"), num(time.Now().Unix()))
	refused("itself, elsewhere", on("a", b, 2*time.Hour), "only they can make it longer")
	for session, dir := range map[string]string{"same": a, "other": b, "late": a, "far-late": b, "setting": b} {
		opens(session, dir)
	}
	refused("more, in another repository", on("other", b, 2*time.Hour), "only they can make it longer")
	begins("in another repository", on("other", b, 0))
	left("in another repository", "other", b, time.Hour)

	off("a", a)
	begins("the user is back in a", on("same", a, 0))
	left("the user is back in a", "same", a, time.Hour)
	if out, err := exec.Command("git", "-C", b, "config", Setting, "true").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	left("by the setting of its project", "setting", b, time.Hour)

	// Its time passes before they begin.
	for _, session := range []string{"late", "far-late"} {
		file := filepath.Join(marksDir(), session)
		f := strings.Fields(read1(t, file))
		put(t, file, strings.Join([]string{f[0], f[1], num(time.Now().Unix() - 1), f[3], f[4]}, " ")+"\n")
	}
	refused("over before it began", on("late", a, 0), "does not start it again")
	off("late", a)
	begins("the user asked here", on("late", a, 0))
	left("the user asked here", "late", a, Default)

	// A stop reaches what it opened in other repositories, until the user is back.
	opens("stopped", b)
	if err := Stop(a); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", b, "config", "--unset", Setting).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if all, _ := marks(); all["stopped"].of == "late" {
		refused("stopped", on("stopped", b, 0), "the user stopped")
	} else {
		t.Errorf("it was not opened by the one with most time: %v", all["stopped"])
	}
}

func read1(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// An absence that ended stays ended: a 'stop' later does not bring it back for the sessions
// that opened once the user was here again.
func TestAnEndDoesNotMove(t *testing.T) {
	dir := project(t)
	state, now := filepath.Join(dir, ".git", "relevio"), time.Now().Unix()
	a := State{file: filepath.Join(state, "alone", "a"), Session: "a", Since: now - 9000, Until: now + 90_000, done: true, Mode: Off}
	save(t, a)
	put(t, filepath.Join(marksDir(), "a"), "away "+num(now-9000)+" "+num(now+90_000)+" "+num(now-5000)+" "+state+"\n")
	put(t, filepath.Join(marksDir(), "here"), "back "+num(now-4000)+" 0 0\n")
	for range 2 {
		if who, err := Away("d", now-3000, []string{state}); err != nil || who != "" {
			t.Errorf("the user was back before it opened: %q %v", who, err)
		}
		if err := Stop(dir); err != nil {
			t.Fatal(err)
		}
	}
}
