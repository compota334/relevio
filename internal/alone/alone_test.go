package alone

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func project(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return dir
}

func of(t *testing.T, dir, session string) State {
	t.Helper()
	s, err := Of(dir, session)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// starts is a session that begins, which is when the project's setting counts.
func starts(t *testing.T, dir, session string) State {
	t.Helper()
	s, err := Start(dir, session)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func save(t *testing.T, s State) {
	t.Helper()
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
}

// A chain of sessions ends when the first one would have ended.
func TestTheLimitIsInherited(t *testing.T) {
	dir := project(t)
	now := time.Now()
	in := func(d time.Duration) time.Time { return time.Unix(now.Add(d).Unix(), 0) }
	on := func(session string, until time.Time, want time.Time, refused string) {
		t.Helper()
		s := of(t, dir, session)
		err := s.Begin(dir, until)
		if refused != "" {
			if err == nil || !strings.Contains(err.Error(), refused) {
				t.Errorf("%s: got %v, want a refusal: %s", session, err, refused)
			}
			return
		}
		if err != nil {
			t.Errorf("%s: %v", session, err)
			return
		}
		save(t, s)
		if got := of(t, dir, session); got.Mode != On || got.Until < want.Unix() || got.Until > want.Unix()+60 {
			t.Errorf("%s: %s until %s, want %s", session, got.Mode, got.Limit(), want)
		}
	}
	off := func(session string) {
		t.Helper()
		s := of(t, dir, session)
		s.Mode = Off
		save(t, s)
	}
	var unsaid time.Time

	on("a", unsaid, in(Default), "")
	off("a")
	on("a", in(3*time.Hour), in(3*time.Hour), "")
	on("a", unsaid, in(3*time.Hour), "")
	on("a", in(5*time.Hour), unsaid, "only they can make it longer")
	on("b", unsaid, in(3*time.Hour), "")
	on("c", in(9*time.Hour), unsaid, "only they can make it longer")
	on("c", in(time.Hour), in(time.Hour), "")
	// The user is in d, whatever the others do.
	off("d")
	on("d", in(9*time.Hour), in(9*time.Hour), "")

	// The limit passes while the next one starts.
	for _, id := range []string{"a", "b", "c", "d"} {
		s := of(t, dir, id)
		s.Since, s.Until = now.Unix()-100, now.Unix()-1
		save(t, s)
		if got := of(t, dir, id); got.Mode != Over {
			t.Errorf("%s: %s", id, got.Mode)
		}
	}
	on("e", unsaid, unsaid, "does not start it again")
	on("a", unsaid, unsaid, "does not start it again")
	off("e")
	on("e", unsaid, in(Default), "")

	if err := Stop(dir); err != nil {
		t.Fatal(err)
	}
	if got := of(t, dir, "e"); got.Mode != Stopped {
		t.Errorf("stopped: %s", got.Mode)
	}
	on("e", unsaid, unsaid, "the user stopped")
	on("f", unsaid, unsaid, "the user stopped")
	off("e")
	on("e", unsaid, in(Default), "") // in the same second as the stop
}

func TestASettingHasALimitToo(t *testing.T) {
	dir := project(t)
	if got := of(t, dir, "a"); got.Mode != Off {
		t.Fatalf("with no setting: %s", got.Mode)
	}
	if out, err := exec.Command("git", "-C", dir, "config", Setting, "true").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := of(t, dir, "a"); got.Mode != Off {
		t.Errorf("it had begun before the setting, and it is %s", got.Mode)
	}
	a := starts(t, dir, "a")
	if left := time.Until(time.Unix(a.Until, 0)); a.Mode != On || left > Default || left < Default-time.Minute {
		t.Errorf("%s, %s left", a.Mode, left)
	}
	a.Until -= 3600
	save(t, a)
	if b := starts(t, dir, "b"); b.Until != a.Until {
		t.Errorf("the next one does not keep it: %s and %s", a.Limit(), b.Limit())
	}
}

func TestAStrangeFileOrClockNeverMeansNoLimit(t *testing.T) {
	dir := project(t)
	now := time.Now().Unix()
	for _, c := range []struct {
		name         string
		since, until int64
		want         string
	}{
		{"with no limit, as 0.33 wrote it", now - 60, 0, On},
		{"the same, long ago", now - 100_000, 0, Over},
		{"a limit of years", now - 100_000, now + 1e9, Over},
		{"a clock set back a day", now + 86_400, now + 90_000, Over},
		{"a clock corrected by seconds", now + 5, now + 3600, On},
	} {
		s := of(t, dir, "a")
		s.Mode, s.Since, s.Until = On, c.since, c.until
		save(t, s)
		if got := of(t, dir, "a"); got.Mode != c.want || got.Until > got.Since+int64(Max/time.Second) {
			t.Errorf("%s: %s until %s", c.name, got.Mode, got.Limit())
		}
	}
}

func TestParseLimit(t *testing.T) {
	now := time.Date(2027, 1, 1, 22, 30, 0, 0, time.FixedZone("x", -3*3600))
	for _, c := range []struct{ long, until, want string }{
		{"3h", "", "2027-01-02 01:30"},
		{"1h30m", "", "2027-01-02 00:00"},
		{"", "9:00", "2027-01-02 09:00"},
		{"", "23:15", "2027-01-01 23:15"},
		{"", "22:30", "2027-01-02 22:30"},
		{"", "2027-01-04 08:00", "2027-01-04 08:00"},
		{"", "2027-01-04T08:00", "2027-01-04 08:00"},
		{"", "2026-12-31 08:00", "already past"},
		{"-1h", "", "already past"},
		{"200h", "", "7 days at most"},
		{"tonight", "", "not tonight"},
		{"", "nine", "not nine"},
		{"3h", "9:00", "not both"},
	} {
		at, err := ParseLimit(c.long, c.until, now)
		got := at.Format("2006-01-02 15:04")
		if err != nil {
			got = err.Error()
		}
		if !strings.Contains(got, c.want) {
			t.Errorf("%q %q: got %q, want %q", c.long, c.until, got, c.want)
		}
	}
}

// What the agent is told for when nobody can answer, and with the limit filled in.
func TestTheTexts(t *testing.T) {
	s := State{Mode: On, Until: time.Now().Add(time.Hour).Unix()}
	for text, want := range map[string]string{
		s.Text("on"):   "Nobody can answer about a suspicious request",
		s.Close():      "it keeps the limit of this one",
		s.Text("over"): "start no other session",
	} {
		if !strings.Contains(text, want) || !strings.Contains(text, s.Limit()) || strings.Contains(text, "{") {
			t.Errorf("want %q and the limit in: %s", want, text)
		}
	}
	s.Mode = Over
	if text := s.Close(); !strings.Contains(text, "start no session") || strings.Contains(text, "pass it on") {
		t.Errorf("over, and it still passes work on: %s", text)
	}
}

func put(t *testing.T, file string, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Every order of up to three of the things that can happen around a handover, with
// the next session trying to begin at the end and the app closing wherever it ends.
func TestEveryOrderOfAHandover(t *testing.T) {
	dir := project(t)
	state := filepath.Join(dir, ".git", "relevio")
	limit := time.Now().Add(time.Hour).Unix()
	change := func(mode string) func() {
		return func() {
			s := read(state, "a")
			if s.Mode == On || s.Mode == Over {
				s.Mode = mode
				save(t, s)
			}
		}
	}
	steps := map[string]func(){
		"end": change(Ended),
		"turn": func() {
			if s := read(state, "a"); s.Mode == Ended {
				if err := s.LastTurn(); err != nil {
					t.Fatal(err)
				}
			}
		},
		"stop": func() {
			if err := Stop(dir); err != nil {
				t.Fatal(err)
			}
		},
		"off": func() {
			s := read(state, "a")
			if err := s.TurnOff(); err != nil {
				t.Fatal(err)
			}
		},
		"on": func() {
			s := read(state, "a")
			if s.Begin(dir, time.Time{}) == nil {
				save(t, s)
			}
		},
		"passes": func() { // the time
			if s := read(state, "a"); s.Since > 0 {
				s.Since, s.Until = s.Since-7200, time.Now().Unix()-1
				save(t, s)
			}
		},
		"opens": func() {
			put(t, filepath.Join(state, "sessions", "b"), num(time.Now().Unix()))
			if err := Opened("b", time.Now().Unix(), []string{state}); err != nil {
				t.Fatal(err)
			}
		},
	}
	orders := 0
	var walk func(done []string)
	walk = func(done []string) {
		orders++
		if err := os.RemoveAll(state); err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(marksDir()); err != nil {
			t.Fatal(err)
		}
		save(t, State{file: filepath.Join(state, "alone", "a"), Session: "a", Mode: On, Since: time.Now().Unix() - 5, Until: limit})
		for _, name := range done {
			steps[name]()
		}
		if !slices.Contains(done, "opens") {
			steps["opens"]()
		}
		b := read(state, "b")
		err := b.Begin(dir, time.Time{})
		at := func(name string) int { return slices.Index(done, name) }
		// Nobody but the user, with off, gives a new time or takes back a stop.
		if at("off") < 0 {
			if err == nil && (b.Until > limit || at("passes") >= 0) {
				t.Errorf("%v: it gets until %s", done, b.Limit())
			}
			if err == nil && at("stop") >= 0 {
				t.Errorf("%v: it begins after a stop", done)
			}
			if at("stop") < 0 && at("passes") < 0 && (err != nil || b.Until != limit) {
				t.Errorf("%v: it does not take over: %v", done, err)
			}
		}
		// It opened while the user was away: not even their 'off' in the other one gives it more.
		if early := at("opens"); err == nil && early >= 0 && early < at("off") && b.Until > limit {
			t.Errorf("%v: the user was back in the other one, and it gets until %s", done, b.Limit())
		}
		if err == nil && at("opens") >= 0 && at("opens") < at("stop") {
			t.Errorf("%v: it was open when the user stopped everything, and it begins", done)
		}
		if err == nil {
			save(t, b)
			if got := read(state, "b"); got.Mode != On {
				t.Errorf("%v: on, and then %s", done, got.Mode)
			}
			if err := Stop(dir); err != nil {
				t.Fatal(err)
			}
			if got := read(state, "b"); got.Mode != Stopped {
				t.Errorf("%v: stopped, and it is %s", done, got.Mode)
			}
		}
		// The user is here, in b: it always works, with a new time.
		b = read(state, "b")
		if err := b.TurnOff(); err != nil {
			t.Fatal(err)
		}
		if err := b.Begin(dir, time.Time{}); err != nil || b.Until < time.Now().Add(Default-time.Minute).Unix() {
			t.Errorf("%v: the user asked, and it is %v until %s", done, err, b.Limit())
		}
		for name := range steps {
			if len(done) < 3 && !slices.Contains(done, name) {
				walk(append(slices.Clone(done), name))
			}
		}
	}
	walk(nil)
	t.Logf("%d orders", orders)
}

func num(n int64) string { return strconv.FormatInt(n, 10) }

// A session that opens after the user closed an old absence owes it nothing.
func TestAnOldAbsenceIsNotForEver(t *testing.T) {
	dir := project(t)
	state := filepath.Join(dir, ".git", "relevio")
	now := time.Now().Unix()
	put(t, filepath.Join(state, "alone", "a"), "done "+num(now-9000)+" "+num(now-5000)+" 0\n")
	put(t, filepath.Join(state, "sessions", "b"), num(now-10))
	begin := func() error { b := read(state, "b"); return b.Begin(dir, time.Time{}) }
	if begin() == nil {
		t.Error("nobody said that the user is back, and it begins")
	}
	put(t, filepath.Join(marksDir(), "c"), "back "+num(now-5100)+" "+num(now-5100)+"\n")
	if begin() == nil {
		t.Error("the user was here before the end, not after")
	}
	put(t, filepath.Join(marksDir(), "c"), "back "+num(now-100)+" "+num(now-100)+"\n")
	if err := begin(); err != nil {
		t.Error(err)
	}
	put(t, filepath.Join(state, "sessions", "b"), num(now-200))
	if begin() == nil {
		t.Error("it was already open then: it may be the one that takes over")
	}
}

// The clock was far ahead when the user stopped, and is right again.
func TestAStopWithAWrongClock(t *testing.T) {
	dir := project(t)
	state := filepath.Join(dir, ".git", "relevio")
	now := time.Now().Unix()
	put(t, filepath.Join(state, "alone", "a"), "on "+num(now-10)+" "+num(now+3600)+" 0\n")
	put(t, stopFile(state), "1 "+num(now+7_000_000)+"\n")
	a := read(state, "a")
	if a.Mode != Stopped {
		t.Errorf("not stopped: %s", a.Mode)
	}
	if err := a.TurnOff(); err != nil {
		t.Fatal(err)
	}
	if err := a.Begin(dir, time.Time{}); err != nil {
		t.Fatal(err)
	}
	save(t, a)
	if got := read(state, "a"); got.Mode != On {
		t.Errorf("on, and then %s until %s", got.Mode, got.Limit())
	}
}

// With the setting, a session that was open at the stop is stopped too, also when
// nothing had been written down for it.
func TestAStopReachesTheSetting(t *testing.T) {
	dir := project(t)
	if out, err := exec.Command("git", "-C", dir, "config", Setting, "true").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	state := filepath.Join(dir, ".git", "relevio")
	put(t, filepath.Join(state, "sessions", "a"), num(time.Now().Unix()-5))
	if err := Stop(dir); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(state, "sessions", "b"), num(time.Now().Unix()+1))
	if a, a2, b := starts(t, dir, "a"), starts(t, dir, "a"), starts(t, dir, "b"); a.Mode != Stopped || a2.Mode != Stopped || b.Mode != On {
		t.Errorf("open before: %s, then %s; opened after: %s", a.Mode, a2.Mode, b.Mode)
	}
}

// The command that opens the next session can end after the stop.
func TestASessionOpenedJustAfterAStopDoesNotTakeOver(t *testing.T) {
	dir := project(t)
	state := filepath.Join(dir, ".git", "relevio")
	now := time.Now().Unix()
	put(t, filepath.Join(state, "alone", "a"), "done "+num(now-10)+" "+num(now+3600)+" 0\n")
	put(t, stopFile(state), "1 "+num(now-5)+"\n")
	put(t, filepath.Join(state, "sessions", "b"), num(now-4))
	b := read(state, "b")
	if err := b.Begin(dir, time.Time{}); err == nil || !strings.Contains(err.Error(), "the user stopped") {
		t.Errorf("it begins, or does not say why: %v until %s", err, b.Limit())
	}
}
