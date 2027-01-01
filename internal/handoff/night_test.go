package handoff

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A night leaves several handoffs with one date. The last one is the one to continue,
// whatever its name, and the others are named too.
func TestTheLastHandoffOfANight(t *testing.T) {
	git, put := trustProject(t)
	write := func(name string, at int64) {
		t.Helper()
		put("docs/handoff/2026-12-01_"+name+".md", strings.Replace(aHandoff, "Date: 2026-12-02", "Date: 2026-12-01", 1))
		git("add", "-A", "docs")
		t.Setenv("GIT_COMMITTER_DATE", fmt.Sprintf("@%d +0000", at))
		git("commit", "-qm", name)
	}
	write("search-page", 1_790_000_000)
	write("payments", 1_790_001_000)
	write("invoices", 1_790_002_000)
	got := output(runOpen, "--offline")
	order := []string{"file: docs/handoff/2026-12-01_invoices.md", "also: docs/handoff/2026-12-01_payments.md", "also: docs/handoff/2026-12-01_search-page.md"}
	from := 0
	for _, want := range order {
		i := strings.Index(got[from:], want)
		if i < 0 {
			t.Fatalf("%q is not in its place:\n%s", want, got)
		}
		from += i
	}

	// Private ones are not in git: by the hour of the file.
	git("rm", "-rq", "--cached", "docs/handoff")
	put(".gitignore", "docs/handoff/\n")
	git("add", ".gitignore")
	git("commit", "-qm", "private")
	git("checkout", "-q", "--orphan", "private")
	git("commit", "-qm", "one")
	git("branch", "-qD", "main")
	git("branch", "-qm", "main")
	for i, name := range []string{"payments", "invoices", "search-page"} {
		at := time.Unix(1_790_000_000+int64(i)*1000, 0)
		if err := os.Chtimes("docs/handoff/2026-12-01_"+name+".md", at, at); err != nil {
			t.Fatal(err)
		}
	}
	if got := output(runOpen, "--offline"); !strings.Contains(got, "file: docs/handoff/2026-12-01_search-page.md") {
		t.Errorf("private: %s", got)
	}
	// And another folder of the project does not say that there are none.
	side := filepath.Join(t.TempDir(), "side")
	git("worktree", "add", "-q", side)
	t.Chdir(side)
	if got := output(runOpen, "--offline"); !strings.Contains(got, "there are some in another folder") || strings.Contains(got, "the first one") {
		t.Errorf("private, from another folder: %s", got)
	}
}
