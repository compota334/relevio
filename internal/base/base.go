// Package base holds what both halves of relevio need: the version, text made
// safe to print, git, and where this clone's state lives.
package base

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Version is the one the VERSION file and every other stamp carry.
const Version = "0.25.4"

var drive = regexp.MustCompile(`^[A-Za-z]:/`)

// None fills a field that has nothing to say, in every record printed.
const None = "-"

// Fatal is an error whose text is written for the user, printed after "ERROR: ".
type Fatal struct{ Msg string }

func (f Fatal) Error() string { return f.Msg }

// Failf builds a Fatal.
func Failf(format string, a ...any) error { return Fatal{fmt.Sprintf(format, a...)} }

// ScriptsDir is the folder of the .sh doors: the path relevio gives the agent.
// They pass it, because the binary itself lives in a cache folder.
func ScriptsDir() string { return os.Getenv("RELEVIO_SCRIPTS_DIR") }

// Git runs git in dir ("" is the current folder) and returns its output with no
// trailing newline. Errors carry git's own words.
func Git(dir string, args ...string) (string, error) {
	out, err := GitBytes(dir, nil, args...)
	return strings.TrimRight(string(out), "\r\n"), err
}

// GitBytes is Git with raw output and something on its standard input.
func GitBytes(dir string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("git %s: %w; it said:\n%s", args[0], err, strings.TrimRight(Quoted(stderr.String()), "\n"))
	}
	return out, nil
}

// Words splits what git prints on ASCII blanks. Never strings.Fields: it also
// splits on U+00A0 and its like, which git allows in a branch name, so a pushed
// branch called "main<U+00A0>--output=file" passed for another branch with that
// text as its commit.
func Words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' })
}

// ExitCode is a finished process's code, or -1 when it never ran.
func ExitCode(err error) int {
	var e *exec.ExitError
	if errors.As(err, &e) {
		return e.ExitCode()
	}
	if err == nil {
		return 0
	}
	return -1
}

// StateDir is what relevio remembers about a clone, shared by its worktrees:
// inside .git, so never committed, and all of it can be deleted.
func StateDir(dir string) (string, error) {
	common, err := Git(dir, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(common) {
		common = filepath.Join(dir, common)
	}
	abs, err := filepath.Abs(common)
	return filepath.Join(abs, "relevio"), err
}

// Safe makes a path or branch name printable: every byte outside a plain
// filename alphabet becomes "?". The colon of a Windows drive (C:/) stays, or
// the folder shown to the user would not be one they can open.
func Safe(s string) string {
	b := []byte(s)
	for i, c := range b {
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '.', c == '_', c == '/', c == ' ', c == '-':
		case c == ':' && drive.MatchString(s) && i == 1:
		default:
			b[i] = '?'
		}
	}
	return string(b)
}

// Hidden reports a character that hides or disguises text from a human reader
// while a model still reads it: zero-width space, line and paragraph separators,
// bidirectional controls, word joiner, zero-width no-break space, tag characters
// and the C1 controls. ZWNJ and ZWJ are left out: real text needs them.
func Hidden(r rune) bool {
	switch {
	case r == 0x200B, r >= 0x2028 && r <= 0x202E, r == 0x2060, r >= 0x2066 && r <= 0x2069,
		r == 0xFEFF, r >= 0xE0000 && r <= 0xE007F, r >= 0x80 && r <= 0x9F:
		return true
	}
	return false
}

// Quoted marks somebody else's text, line by line. Nothing in it may break the
// line or hide: a carriage return could show the rest as relevio's own words.
func Quoted(text string) string {
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		line = strings.ReplaceAll(strings.TrimRight(line, " \t\r"), "\t", "    ")
		line = strings.Map(func(r rune) rune {
			if Hidden(r) || r < 0x20 || r == 0x7F {
				return '?'
			}
			return r
		}, line)
		b.WriteString(strings.TrimRight("  | "+line, " ") + "\n")
	}
	return b.String()
}
