package hooks

import (
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// marks are the files that say something was already said in this session. They
// live in the user's own cache folder: names in a shared /tmp can be guessed, so
// another account could create one first and silence a warning.
type marks struct {
	dir     string
	session string // the id, made safe to be part of a file name
}

func marksDir() string {
	return base.EnvPath("XDG_CACHE_HOME", base.HomeDir()+"/.cache") + "/relevio/markers"
}

// openMarks prepares the folder. ok is false when someone else may control it.
func openMarks(session string) (m marks, ok bool) {
	// A "/" in an id once made every mark fail, which silenced every warning.
	m = marks{marksDir(), strings.Map(func(r rune) rune {
		if r < 0x80 && (plain(byte(r)) || r == '.' || r == '_') {
			return r
		}
		return '_'
	}, session)}
	_ = os.MkdirAll(m.dir, 0o777) // judged by what is there, just below
	info, err := os.Lstat(m.dir)
	if err != nil || !info.IsDir() || !base.OwnedByUser(info) {
		return m, false
	}
	if info.Mode().Perm() != 0o700 {
		_ = os.Chmod(m.dir, 0o700)
	}
	return m, true
}

// plain is a letter, a digit or a dash.
func plain(c byte) bool { return base.IsLetter(c) || c >= '0' && c <= '9' || c == '-' }

func (m marks) file(name string) string {
	return m.dir + "/claude-ctx-warn-" + m.session + "-" + name
}

// once is true the first time a name is asked for in a session. Creating the
// file is the check itself: tool calls that end together run this hook at the
// same moment, and only one of them may speak.
func (m marks) once(name string) bool {
	f, err := os.OpenFile(m.file(name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func (m marks) said(name string) bool { return isFile(m.file(name)) }

// bandMark is the mark of a report on the window: a band and the window it was
// measured against, or a count of tokens.
var bandMark = regexp.MustCompile(`^(i[0-9]+|soft|hard|g[0-9]+)-[0-9]+$|^i0$|^k[0-9]+$`)

// forgetBands makes the reports start again after a summary, which emptied the
// window: with the old marks the next handoff request would never come.
func forgetBands(session string) {
	m, ok := openMarks(session)
	if !ok {
		return // the meter says so, on each tool call
	}
	entries, _ := os.ReadDir(m.dir)
	for _, e := range entries {
		if name, mine := strings.CutPrefix(m.dir+"/"+e.Name(), m.file("")); mine && bandMark.MatchString(name) {
			_ = os.Remove(m.dir + "/" + e.Name())
		}
	}
}

// prune removes the files of a folder that are over that many whole days old.
func prune(dir string, days int) {
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		info, err := e.Info()
		if err == nil && info.Mode().IsRegular() && time.Since(info.ModTime()) >= time.Duration(days+1)*24*time.Hour {
			_ = os.Remove(dir + "/" + e.Name())
		}
	}
}
