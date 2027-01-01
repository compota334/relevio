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
		put("docs/handoff/2026-12-01_"+name+".md", aHandoff)
		git("add", "-A", "docs")
		t.Setenv("GIT_COMMITTER_DATE", fmt.Sprintf("@%d +0000", at))
		git("commit", "-qm", name)
	}
	write("search-page", 1_796_100_000)
	write("payments", 1_796_101_000)
	write("invoices", 1_796_102_000)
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

	// The clock of whoever committed last was wrong, and git would stop there.
	t.Setenv("GIT_COMMITTER_DATE", "@100000000 +0000")
	git("commit", "-q", "--allow-empty", "-m", "long ago")
	if err := os.Chtimes("docs/handoff/2026-12-01_search-page.md", time.Now(), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := output(runOpen, "--offline"); !strings.Contains(got, "file: docs/handoff/2026-12-01_invoices.md") {
		t.Errorf("after a commit with a wrong clock: %s", got)
	}
	// The board and the recap name the same one.
	third := strings.Replace(aHandoff, "Date: 2026-12-01", "Date: 2026-12-03", 1)
	git("switch", "-qc", "lane")
	for i, name := range []string{"zeta", "alpha"} {
		put("docs/handoff/2026-12-03_"+name+".md", strings.Replace(strings.Replace(third, "Branch: main", "Branch: lane", 1), "1. x", "1. left by "+name, 1))
		git("add", "-A", "docs")
		t.Setenv("GIT_COMMITTER_DATE", fmt.Sprintf("@%d +0000", 1_796_300_000+i*2000))
		git("commit", "-qm", name)
	}
	if got := output(runIndex, "--stdout"); !strings.Contains(got, "2026-12-03_alpha.md |") {
		t.Errorf("the board: %s", got)
	}
	if got := output(runRecap, "--since", "2026-11-30"); !strings.Contains(got, "left by alpha") || strings.Contains(got, "left by zeta") {
		t.Errorf("the recap: %s", got)
	}
	// A merge brings many at once, and is not when they were written.
	git("switch", "-q", "main")
	put("docs/handoff/2026-12-03_other.md", third)
	git("add", "-A", "docs")
	t.Setenv("GIT_COMMITTER_DATE", "@1796301000 +0000")
	git("commit", "-qm", "other")
	t.Setenv("GIT_COMMITTER_DATE", "@1796309000 +0000")
	git("merge", "-q", "--no-ff", "-m", "merge", "lane")
	if got := output(runOpen, "--offline"); !strings.Contains(got, "file: docs/handoff/2026-12-03_alpha.md") {
		t.Errorf("after a merge: %s", got)
	}
	git("reset", "-q", "--hard", "HEAD~1")
	git("rm", "-q", "docs/handoff/2026-12-03_other.md")
	git("commit", "-qm", "without")
	git("branch", "-qD", "lane")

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
