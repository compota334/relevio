package welcome

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/compota334/relevio/internal/base"
)

// A version with no entry would be an update that says nothing.
func TestEveryVersionHasItsNews(t *testing.T) {
	list := News()
	for i, c := range list {
		if c.Version == "" || c.Text == "" || i > 0 && Older(list[i-1].Version, c.Version) {
			t.Errorf("entry %d is out of order or empty: %+v", i, c)
		}
	}
	other := changes(newsInSpanish)
	if len(other) != len(list) {
		t.Fatalf("news.es.md has %d entries and news.md %d", len(other), len(list))
	}
	for i, c := range other {
		if c.Version != list[i].Version || c.Act != list[i].Act || c.Text == "" || c.Text == list[i].Text {
			t.Errorf("entry %d of news.es.md is not the one of news.md: %+v", i, c)
		}
	}
	for _, c := range list {
		if c.Version == base.Version {
			return
		}
	}
	t.Errorf("news.md has nothing about %s", base.Version)
}

func TestOlder(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.9.0", "0.31.0", true}, {"0.31.0", "0.31.1", true}, {"0.31.1", "0.31.1", false}, {"1.0.0", "0.99.0", false}, {"0.9.9", "0.25.4", true}, {"", "0.1.0", true}, {"junk", "0.1.0", true}} {
		if got := Older(c.a, c.b); got != c.want {
			t.Errorf("Older(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestWhatIsDue(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	clone := func(name string) string {
		path := filepath.Join(dir, name)
		if out, err := exec.Command("git", "init", "-q", path).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return path
	}
	due := func(name, path string, want Kind, wantSeen string) {
		t.Helper()
		if got, seen := Due(path); got != want || seen != wantSeen {
			t.Errorf("%s: %v after %q, want %v after %q", name, got, seen, want, wantSeen)
		}
	}
	one, two := clone("one"), clone("two")
	due("the first time", one, Welcome, "")
	due("asking does not count as showing", one, Welcome, "")
	if err := Shown(one); err != nil {
		t.Fatal(err)
	}
	due("shown", one, Nothing, base.Version)
	due("another project", two, Project, "")
	// In this order: what follows starts from the last one.
	for _, c := range []struct {
		seen string
		want Kind
	}{{"0.25.2", Update}, {"99.0.0", Nothing}} {
		if err := os.WriteFile(filepath.Join(one, ".git", "relevio", mark), []byte(c.seen+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		due("after "+c.seen, one, c.want, c.seen)
	}
	if err := Shown(one); err != nil {
		t.Fatal(err)
	}
	due("an older relevio does not forget the newer one", one, Nothing, "99.0.0")
	due("no repository", dir, Nothing, "")
	if len(Since("0.25.2")) == 0 || len(Since(base.Version)) != 0 {
		t.Error("the news since a version are wrong")
	}
	for _, c := range Since("0.30.0") {
		if !Older("0.30.0", c.Version) || Older(base.Version, c.Version) {
			t.Errorf("not news since 0.30.0: %+v", c)
		}
	}
}
