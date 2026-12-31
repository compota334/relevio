package handoff

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// No handoff may be missing from the index without a word: each case here once was,
// or is a copy that must not come back as a session of its own.
func TestNoHandoffIsHiddenInSilence(t *testing.T) {
	const good = "Session: s\nDate: 2026-09-30\nDev: N\nBranch: main\nCommits: none\nAreas: none\nResume: r\nTopics: t\nSummary: s\n\nB.\n"
	broken := strings.Replace(good, "Topics: t\n", "", 1)
	const a, b, z = "2026-09-30_a.md", "2026-09-30_b.md", "2026-09-30_z.md"

	type project struct {
		put    func(name, content string)
		remove func(name string)
		git    func(args ...string)
		commit func()
	}
	for _, c := range []struct {
		name string
		make func(p project)
		rows []string // the files listed
		says string   // in the output, or in the refusal
	}{
		{"two handoffs of one session in one folder", func(p project) {
			p.put(a, good)
			p.put(b, good+"More.\n")
			p.commit()
		}, []string{a, b}, "2 handoff(s)"},
		{"a broken one beside a good one of the same session", func(p project) {
			p.put(a, good)
			p.put(b, broken)
			p.commit()
		}, nil, b + ": "},
		{"the same, together only on another branch", func(p project) {
			p.put(a, good)
			p.commit()
			p.git("switch", "-qc", "x")
			p.put(b, broken)
			p.commit()
			p.git("switch", "-q", "main")
		}, []string{a}, "1 malformed handoff(s)"},
		{"renamed here, with the old name left on another branch", func(p project) {
			p.put(a, good)
			p.commit()
			p.git("branch", "x")
			p.remove(a)
			p.put(b, good+"Edited.\n")
			p.commit()
		}, []string{b}, "another name of a handoff already listed (" + a + ")"},
		{"an old copy under an old name on another branch", func(p project) {
			p.put(a, broken)
			p.commit()
			p.git("branch", "x")
			p.remove(a)
			p.put(b, good)
			p.commit()
		}, []string{b}, "1 older copy superseded"},
		{"broken on disk while it is being edited", func(p project) {
			p.put(a, good)
			p.commit()
			p.git("branch", "x")
			p.put(a, broken)
		}, nil, a + ": "},
		{"an old branch checked out, with the copy main has since fixed", func(p project) {
			p.put(a, broken)
			p.commit()
			p.git("branch", "x")
			p.put(a, good)
			p.commit()
			p.git("switch", "-q", "x")
		}, []string{a}, "1 older copy superseded"},
		{"the same content under two names on two branches", func(p project) {
			p.put("x.txt", "")
			p.commit()
			p.git("switch", "-qc", "x")
			p.put(a, good)
			p.commit()
			p.git("switch", "-q", "main")
			p.put(b, good)
			p.commit()
		}, []string{b}, "already listed (" + a + ")"},
		{"two handoffs that never share a folder", func(p project) {
			p.put(z, good)
			p.commit()
			p.git("switch", "-qc", "x")
			p.remove(z)
			p.put(a, good+"One.\n")
			p.commit()
			p.git("switch", "-q", "main")
			p.put(b, good+"Two.\n")
			p.commit()
		}, []string{a, b, z}, "3 handoff(s)"},
		{"a second one beside the old name of a renamed one", func(p project) {
			p.put(a, good)
			p.commit()
			p.git("switch", "-qc", "x")
			p.put(b, good+"Another.\n")
			p.commit()
			p.git("switch", "-q", "main")
			p.remove(a)
			p.put(z, good+"Edited.\n")
			p.commit()
		}, []string{b, z}, "already listed (" + a + ")"},
		{"a branch with the old copy checked out, and both names together on another", func(p project) {
			p.put(a, broken)
			p.commit()
			p.git("branch", "stale")
			p.git("switch", "-qc", "mid")
			p.put(b, good)
			p.commit()
			p.git("switch", "-q", "main")
			p.remove(a)
			p.put(b, good)
			p.commit()
			p.git("switch", "-q", "stale")
		}, []string{b}, "1 older copy superseded"},
		{"a broken one committed here, its session listed from another branch", func(p project) {
			p.put(z, strings.Replace(good, "Session: s", "Session: other", 1))
			p.commit()
			p.git("switch", "-qc", "x")
			p.put(a, good)
			p.commit()
			p.git("switch", "-q", "main")
			p.put(b, broken)
			p.commit()
		}, nil, b + ": "},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
			git := func(args ...string) {
				t.Helper()
				cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
			}
			file := func(name string) string { return filepath.Join(dir, "docs", "handoff", name) }
			git("init", "-qb", "main")
			if err := os.MkdirAll(file(""), 0o755); err != nil {
				t.Fatal(err)
			}
			c.make(project{
				put: func(name, content string) {
					if err := os.WriteFile(file(name), []byte(content), 0o644); err != nil {
						t.Fatal(err)
					}
				},
				remove: func(name string) {
					if err := os.Remove(file(name)); err != nil {
						t.Fatal(err)
					}
				},
				git:    git,
				commit: func() { git("add", "-A"); git("commit", "-qm", "x") },
			})
			run := func(args ...string) (string, error) {
				var buf bytes.Buffer
				out := bufio.NewWriter(&buf)
				err := runIndex(out, append([]string{"--main", "main"}, args...))
				out.Flush()
				return buf.String(), err
			}
			said, err := run()
			if c.rows == nil {
				if err == nil || !strings.Contains(err.Error(), c.says) {
					t.Fatalf("got %q and error %v, want a refusal with %q", said, err, c.says)
				}
				return
			}
			if err != nil || !strings.Contains(said, c.says) {
				t.Errorf("said %q (error %v), want %q", said, err, c.says)
			}
			page, _ := run("--stdout")
			for _, name := range []string{a, b, z} {
				want := 0
				for _, row := range c.rows {
					if row == name {
						want = 1
					}
				}
				if got := strings.Count(page, "| "+name+" |"); got != want {
					t.Errorf("%s is on %d rows, want %d", name, got, want)
				}
			}
		})
	}
}
