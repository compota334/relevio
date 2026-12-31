package archive

import (
	"io"
	"strings"
	"testing"
)

// The session start launches a run just before anybody asks how the archive is, and
// that run once wiped out the failure of the one before.
func TestAFailureStandsUntilARunEndsWell(t *testing.T) {
	m := newMachine(t)
	t.Setenv("RELEVIO_HOME", m.dir+"/home")
	m.write("home/keys/recipients.txt", m.key.Recipient().String()+"\n")
	m.write("home/config", "format=1\n")
	a, err := newArchive(io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	ails := func(when, want string) {
		t.Helper()
		got := a.ailing()
		if want == "" && got != (ailment{}) || !strings.Contains(got.plain, want) || (want != "") != strings.Contains(got.notice, "FAILING") {
			t.Errorf("%s: %+v, want %q", when, got, want)
		}
	}
	for _, step := range []struct{ state, message, want string }{
		{"ok", "", ""}, {"running", "", ""}, {"fail", "disk full", "disk full"}, {"running", "", "disk full"}, {"running", "", "disk full"}, {"ok", "", ""}, {"running", "", ""},
	} {
		if err := a.writeStatus(step.state, step.message); err != nil {
			t.Fatal(err)
		}
		ails(step.state, step.want)
		// The notice sends to this screen for the details, so it has to have them.
		var screen strings.Builder
		b, err := newArchive(&screen, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		if ended := b.cmdStatus(nil); step.want != "" && (ended == nil || !strings.Contains(screen.String(), step.want)) {
			t.Errorf("%s: the status screen does not say %q: %v\n%s", step.state, step.want, ended, screen.String())
		}
	}
	m.write("home/config", "format=9\n")
	ails("made by a newer relevio", "failing: ")
}
