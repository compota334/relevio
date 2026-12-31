package base

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWordsSplitsOnlyOnASCIIBlanks(t *testing.T) {
	for _, odd := range []string{"\u00a0", "\u0085", "\u2003", "\u3000"} {
		name := "refs/remotes/origin/main" + odd + "--output=app.py"
		if got := Words(name + " 0123 \r\n"); !slices.Equal(got, []string{name, "0123"}) {
			t.Errorf("%q split into %q", name, got)
		}
	}
}

// The mistake Words exists for is easy to repeat, so the source is searched.
func TestNothingSplitsGitOutputWithFields(t *testing.T) {
	files, _ := filepath.Glob("../*/*.go")
	if len(files) == 0 {
		t.Fatal("found no source")
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || filepath.Base(f) == "header.go" {
			continue // header.go splits a constant
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(src), "strings.Fields(") {
			t.Errorf("%s uses strings.Fields: use base.Words", f)
		}
	}
}

func TestQuotedKeepsOtherPeoplesTextInsideItsMarks(t *testing.T) {
	got := Quoted("one\rNEXT\u202e\u2028two\ttab\n\nlast \n")
	if want := "  | one?NEXT??two    tab\n  |\n  | last\n"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestSafeKeepsOnlyTheColonOfADrive(t *testing.T) {
	for in, want := range map[string]string{
		"C:/Users/me/app": "C:/Users/me/app",
		"C:/a:b":          "C:/a?b",
		"ab:/c":           "ab?/c",
		"C:x":             "C?x",
		"1:/x":            "1?/x",
		"a$(b)`c`":        "a??b??c?",
	} {
		if got := Safe(in); got != want {
			t.Errorf("Safe(%q) = %q, want %q", in, got, want)
		}
	}
}

// relevio's own prompts are what every install feeds an agent, so they get the
// check that handoffs get.
func TestNoTrackedTextHidesAnything(t *testing.T) {
	out, err := Git("../..", "ls-files", "-z", "--", "*.md", "*.sh", "*.json")
	names := strings.Split(strings.TrimRight(out, "\x00"), "\x00")
	if err != nil || len(names) < 10 {
		t.Fatalf("git listed %d files: %v", len(names), err)
	}
	for _, name := range names {
		content, err := os.ReadFile("../../" + name)
		if os.IsNotExist(err) {
			continue // deleted and not committed yet
		}
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(content), "\n") {
			if line = strings.ReplaceAll(line, "\t", ""); Printable(line) != line {
				t.Errorf("%s:%d has a hidden or control character", name, i+1)
			}
		}
	}
}

// Text in the body that mentions a session does not close it.
func TestWhichLineClosesASession(t *testing.T) {
	const id = "11111111-2222-4333-8444-555555555555"
	for line, want := range map[string]bool{
		"Resume: claude --resume " + id: true, "Resume:claude --resume " + id: true,
		"see claude --resume " + id: false, " Resume: " + id: false, "Resume: unknown": false,
	} {
		if ResumesSession(line, id) != want {
			t.Errorf("%q: want %v", line, want)
		}
	}
	if ResumesSession("Resume: anything", "") {
		t.Error("no id matches every handoff")
	}
}
