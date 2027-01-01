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
		"gone": "away 10 10 20 20 /x", "kept": "away 11 11 20 20 /x", "first-off": "back 12 12 0 0", "last-off": "back 13 13 0 0",
	} {
		file := filepath.Join(marksDir(), name)
		put(t, file, text+"\n")
		if err := os.Chtimes(file, old, old); err != nil {
			t.Fatal(err)
		}
	}
	put(t, filepath.Join(marksDir(), "recent"), "away 14 14 20 20 /x\n")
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
	put(t, filepath.Join(marksDir(), "a"), "away "+num(time.Now().Unix()+9_000_000)+" "+num(time.Now().Unix()+9_000_000)+" "+num(time.Now().Unix()+9_100_000)+" "+num(time.Now().Unix()+9_100_000)+" /x\n")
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
	a, b, c := project(t), project(t), project(t)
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
	starts(t, b, "setting")
	left("by the setting of its project", "setting", b, time.Hour)

	// Its time passes before they begin.
	for _, session := range []string{"late", "far-late"} {
		file := filepath.Join(marksDir(), session)
		f := strings.Fields(read1(t, file))
		put(t, file, strings.Join([]string{f[0], f[1], f[2], num(time.Now().Unix() - 1), f[4], f[5]}, " ")+"\n")
	}
	refused("over before it began", on("late", a, 0), "does not start it again")
	off("late", a)
	begins("the user asked here", on("late", a, 0))
	left("the user asked here", "late", a, Default)

	// A stop reaches what it opened in other repositories, until the user is back.
	opens("stopped", c)
	if err := Stop(a); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", b, "config", "--unset", Setting).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if all, _ := marks(); all["stopped"].of == "late" {
		refused("stopped", on("stopped", c, 0), "the user stopped")
		if by, why, _ := Led("stopped"); by != "late" || why != "stopped" {
			t.Errorf("it is not told: %q %q", by, why)
		}
	} else {
		t.Errorf("it was not opened by the one with most time: %v", all["stopped"])
	}
}

// Who opened it is the one that leads now, and not the one that handed over to it, which has
// the same limit; and with two alone in two projects, the one of its own.
func TestWhoOpenedASession(t *testing.T) {
	a, b := project(t), project(t)
	opens := func(session, dir string) string {
		t.Helper()
		state, now := filepath.Join(dir, ".git", "relevio"), time.Now().Unix()
		put(t, filepath.Join(state, "sessions", session), num(now))
		if err := Opened(session, now, []string{state}); err != nil {
			t.Fatal(err)
		}
		return OpenedBy(session)
	}
	on := func(session, dir string, until time.Time) {
		t.Helper()
		s := of(t, dir, session)
		if err := s.Begin(dir, until); err != nil {
			t.Fatal(err)
		}
		save(t, s)
	}
	on("first", a, time.Now().Add(time.Hour))
	opens("second", a)
	on("second", a, time.Time{})
	s := of(t, a, "first")
	s.Mode = Ended
	save(t, s)
	for i := range 20 {
		if by := opens("kid-"+num(int64(i)), a); by != "second" {
			t.Fatalf("%q leads, and it handed over", by)
		}
	}
	// Another one, alone for longer in another project, does not take its place here.
	far := State{file: filepath.Join(b, ".git", "relevio", "alone", "far"), Session: "far"}
	far.begin(filepath.Join(b, ".git", "relevio"), time.Now(), time.Now().Add(20*time.Hour))
	save(t, far)
	if by := opens("near", a); by != "second" {
		t.Errorf("%q leads in another project", by)
	}
	// But one that closed here does not lead, even if the one that does is elsewhere.
	c := State{Session: "x", Mode: Ended, Until: far.Until, file: s.file}
	if byTimeLeft(far, c) >= 0 {
		t.Error("one that closed goes before one that leads")
	}
	// Its time is over: it is told, and only while the user is away.
	file := filepath.Join(marksDir(), "near")
	f := strings.Fields(read1(t, file))
	put(t, file, strings.Join([]string{f[0], f[1], f[2], num(time.Now().Unix() - 1), f[4], f[5]}, " ")+"\n")
	if by, why, _ := Led("near"); by != "second" || why != "over" {
		t.Errorf("over: %q %q", by, why)
	}
	if err := Return("second"); err != nil {
		t.Fatal(err)
	}
	if _, why, _ := Led("near"); why != "" {
		t.Errorf("the user is back, and it is told to stop: %q", why)
	}
	// Handed over, and the user came back in the old one: a stop now is for it too.
	old := time.Now().Unix() - 10
	back := strings.Fields(read1(t, filepath.Join(marksDir(), "second")))
	put(t, filepath.Join(marksDir(), "second"), strings.Join([]string{back[0], back[1], num(old), back[3], back[4]}, " ")+"\n")
	if err := Stop(a); err != nil {
		t.Fatal(err)
	}
	if _, why, _ := Led("near"); why != "stopped" {
		t.Errorf("a stop after the user was back: %q", why)
	}
	// And that stop is over once that one is left alone again.
	s = of(t, a, "second")
	if err := s.TurnOff(); err != nil {
		t.Fatal(err)
	}
	s = of(t, a, "second")
	if err := s.Begin(a, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	save(t, s)
	away := strings.Fields(read1(t, filepath.Join(marksDir(), "second")))
	put(t, filepath.Join(marksDir(), "second"), strings.Join([]string{away[0], away[1], num(time.Now().Unix() + 5), away[3], away[4], away[5]}, " ")+"\n")
	if _, why, _ := Led("near"); why == "stopped" {
		t.Error("a stop of another absence still counts")
	}
	// Nor does it keep this one from taking over, and its first limit says nothing now.
	if _, why, _ := Led("near"); why != "" {
		t.Errorf("another absence, with its own limit: %q", why)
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
	put(t, filepath.Join(marksDir(), "a"), "away "+num(now-9000)+" "+num(now-9000)+" "+num(now+90_000)+" "+num(now-5000)+" "+base.Slash(state)+"\n")
	put(t, filepath.Join(marksDir(), "here"), "back "+num(now-4000)+" "+num(now-4000)+" 0 0\n")
	for range 2 {
		if who, err := Away("d", now-3000, []string{state}); err != nil || who != "" {
			t.Errorf("the user was back before it opened: %q %v", who, err)
		}
		if err := Stop(dir); err != nil {
			t.Fatal(err)
		}
	}
}

// What another tester found: a user who is here is not taken for absent, and no limit grows
// by changing repository.
func TestWhoAnAbsenceReaches(t *testing.T) {
	a, b := project(t), project(t)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	state := func(dir string) string { s, _ := base.StateDir(dir); return s }
	began := func(session, dir string, at int64) {
		put(t, filepath.Join(state(dir), "sessions", session), num(at))
	}
	now := time.Now().Unix()
	away := func(name, session string, start int64, want string) {
		t.Helper()
		if got, err := Away(session, start, nil); err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", name, got, err, want)
		}
	}
	on := func(session, dir string, long time.Duration) State {
		t.Helper()
		s := of(t, dir, session)
		if err := s.Begin(dir, time.Now().Add(long)); err != nil {
			t.Fatalf("%s: %v", session, err)
		}
		save(t, s)
		return s
	}
	off := func(session, dir string) {
		t.Helper()
		s := of(t, dir, session)
		if err := s.TurnOff(); err != nil {
			t.Fatal(err)
		}
	}

	// One that was open already takes no limit from it, but the user is away in it too.
	began("p", a, now-3600)
	began("old", b, now-7200)
	on("p", a, time.Hour)
	away("open before, while it lasts", "old", now-7200, "p")
	if s := on("old", b, 8*time.Hour); s.From != "" {
		t.Errorf("it takes over from %s, which opened after it", s.From)
	}
	off("old", b)

	// In another repository it is the same absence: no more time, and one 'off' for both.
	if out, err := exec.Command("git", "-C", b, "config", Setting, "true").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	began("p", b, now-3600)
	if s := starts(t, b, "p"); s.Mode != On || s.Until > now+3601 {
		t.Errorf("%s until %s, and it had an hour", s.Mode, s.Limit())
	}
	off("p", b)
	if s := of(t, a, "p"); s.Left() {
		t.Errorf("still %s in the first repository", s.Mode)
	}
	away("one off for both", "p", now-3600, "")

	// A stop stays in what it opened in another project, once the user is back in the first.
	on("p", a, time.Hour)
	began("next", b, now)
	if err := Opened("next", time.Now().Unix()+1, []string{state(b)}); err != nil {
		t.Fatal(err)
	}
	if err := Stop(a); err != nil {
		t.Fatal(err)
	}
	off("p", a)
	next := of(t, b, "next")
	if err := next.Begin(b, time.Time{}); err == nil || !strings.Contains(err.Error(), "the user stopped") {
		t.Errorf("the one it opened begins after the stop: %v", err)
	}

	// A mark that was emptied is an absence with no end.
	put(t, filepath.Join(marksDir(), "q"), "")
	off("next", b)
	away("an empty mark", "late", time.Now().Unix()+60, "q")
}

// The clock was ahead when the user came back, and then it was put right.
func TestAClockThatWasAhead(t *testing.T) {
	project(t)
	now := time.Now().Unix()
	put(t, filepath.Join(marksDir(), "a"), "away "+num(now-900)+" "+num(now-900)+" "+num(now-500)+" "+num(now-500)+" /x\n")
	put(t, filepath.Join(marksDir(), "b"), "back "+num(now+3_000_000)+" "+num(now+3_000_000)+" 0 0\n")
	if err := Return("c"); err != nil {
		t.Fatal(err)
	}
	if who, err := Away("d", now+60, nil); err != nil || who != "" {
		t.Errorf("one 'off' with the clock right is not enough: %q %v", who, err)
	}
}

// One absence can have many sessions, one after another: an 'off' given in it counts for
// those that come later too, and a fork takes no new time.
func TestAnOffCountsForTheWholeAbsence(t *testing.T) {
	dir := project(t)
	state, _ := base.StateDir(dir)
	now := time.Now().Unix()
	for _, session := range []string{"here", "first"} {
		put(t, filepath.Join(state, "sessions", session), num(now))
	}
	alone := func(session string) error {
		s := of(t, dir, session)
		err := s.Begin(dir, time.Time{})
		if err == nil {
			save(t, s)
		}
		return err
	}
	if err := alone("first"); err != nil {
		t.Fatal(err)
	}
	if err := Return("here"); err != nil {
		t.Fatal(err)
	}
	for _, session := range []string{"second", "third"} {
		put(t, filepath.Join(state, "sessions", session), num(now))
		if err := Opened(session, time.Now().Unix(), []string{state}); err != nil {
			t.Fatal(err)
		}
		if err := alone(session); err != nil {
			t.Fatal(err)
		}
		if who, err := Away("here", now, []string{state}); err != nil || who != "" {
			t.Errorf("%s took over, and the user has to say again that they are here: %q %v", session, who, err)
		}
		if who, _ := Away("other", now, []string{state}); who == "" {
			t.Errorf("%s: in any other session they are away", session)
		}
	}
	// After a stop, an 'off' from any folder is enough to begin again.
	if err := Stop(dir); err != nil {
		t.Fatal(err)
	}
	if err := Return("here"); err != nil {
		t.Fatal(err)
	}
	if err := alone("here"); err != nil {
		t.Errorf("the user said that they are here after the stop: %v", err)
	}
}
