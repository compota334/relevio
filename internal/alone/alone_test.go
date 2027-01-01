package alone

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func project(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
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
	a := of(t, dir, "a")
	if left := time.Until(time.Unix(a.Until, 0)); a.Mode != On || left > Default || left < Default-time.Minute {
		t.Errorf("%s, %s left", a.Mode, left)
	}
	a.Until -= 3600
	save(t, a)
	if b := of(t, dir, "b"); b.Until != a.Until {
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
