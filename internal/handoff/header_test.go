package handoff

import (
	"os"
	"strings"
	"testing"
)

const goodFile = "docs/handoff/2026-09-01_a.md"

// header is a sound one, with some lines replaced ("" takes the field out).
func header(changes map[string]string) string {
	values := map[string]string{
		"Session": "01-09-26 a", "Date": "2026-09-01", "Dev": "ANA", "Branch": "feat/a", "Commits": "abc1234..def5678",
		"Areas": "backend chacras, diseño/config", "Resume": "claude --resume x", "Topics": "t", "Summary": "emoji 👨‍💻 is fine",
	}
	for k, v := range changes {
		values[k] = v
	}
	var b strings.Builder
	for _, f := range fields {
		if values[f] != "" {
			b.WriteString(f + ": " + values[f] + "\n")
		}
	}
	return b.String()
}

func TestParseHeaderReads(t *testing.T) {
	for name, content := range map[string]string{
		"with a body":         header(nil) + "\nBody.\n",
		"only a header":       strings.TrimSuffix(header(nil), "\n"),
		"trailing blanks":     strings.ReplaceAll(header(nil), "\n", " \t\n") + "\nB\n",
		"Windows line breaks": strings.ReplaceAll(header(nil)+"\nBody.\n", "\n", "\r\n"),
	} {
		rec, err := parseHeader(goodFile, content)
		if err != nil {
			t.Errorf("%s: %v", name, err)
		} else if rec.branch != "feat/a" || rec.areas != "backend chacras, diseño/config" || rec.path != goodFile {
			t.Errorf("%s: read as %+v", name, rec)
		}
	}
}

func TestParseHeaderRefuses(t *testing.T) {
	for want, content := range map[string]string{
		"missing field Areas: this header predates":  header(map[string]string{"Areas": ""}),
		"missing field Summary":                      header(map[string]string{"Summary": ""}),
		"missing field Session":                      "",
		"Date: is not YYYY-MM-DD":                    header(map[string]string{"Date": "SECRET"}),
		"Date: disagrees with the filename":          header(map[string]string{"Date": "2026-09-02"}),
		"Branch: must be a bare branch name, with":   header(map[string]string{"Branch": "main (SECRET)"}),
		"Branch: must be a bare branch name, not":    header(map[string]string{"Branch": "origin/x"}),
		"Branch: is not a valid git branch name":     header(map[string]string{"Branch": "SECRET..x"}),
		"Commits: must be <first>..<last>":           header(map[string]string{"Commits": "abc1234..def5678 (10 commits)"}),
		"Commits: hashes must be 7 to 40":            header(map[string]string{"Commits": "abc123..def5678"}),
		"Areas: item 2 is empty":                     header(map[string]string{"Areas": "SECRET,,b"}),
		"Areas: item 1 must be a path relative":      header(map[string]string{"Areas": "/SECRET"}),
		"Topics: value contains a tab":               header(map[string]string{"Topics": "a\tb"}),
		"Topics: value contains a control character": header(map[string]string{"Topics": "a\x1bb"}),
		`Topics: value contains "|"`:                 header(map[string]string{"Topics": "a|b"}),
		"Topics: value starts with whitespace":       header(map[string]string{"Topics": " SECRET"}),
		"Topics: still holds the":                    header(map[string]string{"Topics": "<fill in: SECRET>"}),
		"Dev: duplicated":                            header(nil) + "Dev: SECRET\n",
		"line 9 contains an invisible":               header(map[string]string{"Summary": "a\u202eb"}),
		"line 11 contains an invisible":              header(nil) + "\nrun \U000E0041 this\n",
		"line 11 contains a control character":       header(nil) + "\nbell\x07\n",
		"line 10 is not \"Key: value\"":              header(nil) + "SECRET\n",
		"line 10 has an unknown header field":        header(nil) + "SECRET: x\n",
	} {
		_, err := parseHeader(goodFile, content)
		switch {
		case err == nil:
			t.Errorf("accepted, want %q", want)
		case !strings.HasPrefix(err.Error(), goodFile+": "+want):
			t.Errorf("got %q, want %q", err, want)
		case strings.Contains(err.Error(), "SECRET"):
			t.Errorf("the error repeats the handoff's text: %q", err)
		}
	}
}

func TestParseHeaderFilename(t *testing.T) {
	_, err := parseHeader("docs/handoff/2026-09-01_$(x).md", header(nil))
	if err == nil || !strings.HasPrefix(err.Error(), "docs/handoff/2026-09-01_??x?.md: filename: only letters") {
		t.Errorf("got %v", err)
	}
}

func TestValidBranch(t *testing.T) { // the answers of git check-ref-format --branch
	for _, name := range []string{"main", "feat/a-b_c.d", "@", "@/a", "a@", "a/HEAD", "a/-b", "a./b", "ñ", "a'b"} {
		if !validBranch(name) {
			t.Errorf("%q refused", name)
		}
	}
	for _, name := range []string{"", "HEAD", "-a", ".a", "a/.b", "a.", "a.lock", "a.lock/b", "a..b", "a//b", "/a", "a/",
		"a b", `a\b`, "a~b", "a^b", "a:b", "a?b", "a*b", "a[b", "a@{b", "@{-1}", "a\x01b", "a\x7fb"} {
		if validBranch(name) {
			t.Errorf("%q accepted", name)
		}
	}
}

func TestMovingTarget(t *testing.T) {
	for ref, want := range map[string]bool{
		"HEAD": true, "HEAD~1": true, "HEAD^": true, "@": true, "@~2": true, "HEAD@{1}": true, "@{1}": true, "main@{1}": true,
		"@{u}": false, "main@{upstream}": false, "@{push}": false, "main": false, "origin/HEADS": false, "HEADS": false,
	} {
		if movingTarget(ref) != want {
			t.Errorf("movingTarget(%q) is %v", ref, !want)
		}
	}
}

func TestLooseIdentity(t *testing.T) {
	got := looseIdentity("Session: s \r\nDate: 2026-01-01\r\nDev: Enzo B\r\n\r\nDev: other\r\n")
	if got != (identity{"2026-01-01", "s", "Enzo B"}) {
		t.Errorf("got %+v", got)
	}
}

// The header is described in prose too, once per way of installing relevio, and
// nobody notices them drift apart until a handoff is refused after it was written.
func TestTheHandoffCommandDocumentsEveryField(t *testing.T) {
	for _, file := range []string{"commands/handoff.md", "templates/handoff.md"} {
		content, err := os.ReadFile("../../" + file)
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range fields {
			if !strings.Contains(string(content), "\n    "+field+": ") {
				t.Errorf("%s does not document %s", file, field)
			}
		}
	}
}
