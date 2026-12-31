// Package welcome knows what the user of this clone was already told about relevio,
// and what changed since. relevio speaks to the agent all the time: this is the part
// that is for the person.
package welcome

import (
	_ "embed"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

//go:embed news.md
var news string

// newsInSpanish has the same entries in the same order. The panel has no agent to
// translate for it, as the welcome in the chat does.
//
//go:embed news.es.md
var newsInSpanish string

// Change is one line of the news.
type Change struct {
	Version string
	Act     bool // it asks the user for something
	Text    string
}

// News are the changes of every version, newest first, as news.md has them.
func News() []Change { return changes(news) }

// Latest are the changes of the versions up to this one, newest first.
func Latest(inSpanish bool) []Change {
	from := news
	if inSpanish {
		from = newsInSpanish
	}
	return slices.DeleteFunc(changes(from), func(c Change) bool { return Older(base.Version, c.Version) })
}

func changes(news string) []Change {
	var list []Change
	of := ""
	for line := range strings.Lines(strings.ReplaceAll(news, "\r\n", "\n")) {
		line = strings.TrimSpace(line)
		if v, is := strings.CutPrefix(line, "## "); is {
			of = v
		} else if text, is := strings.CutPrefix(line, "- act: "); is {
			list = append(list, Change{of, true, text})
		} else if text, is := strings.CutPrefix(line, "- new: "); is {
			list = append(list, Change{of, false, text})
		}
	}
	return list
}

// Since are the changes after a version, up to this one.
func Since(seen string) []Change {
	var list []Change
	for _, c := range News() {
		if Older(seen, c.Version) && !Older(base.Version, c.Version) {
			list = append(list, c)
		}
	}
	return list
}

// Older says whether version a is before b. One that is not a version is before all.
func Older(a, b string) bool {
	x, y := parts(a), parts(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return false
}

func parts(version string) (n [3]int) {
	for i, p := range strings.SplitN(version, ".", 3) {
		n[i], _ = strconv.Atoi(p)
	}
	return n
}

// Kind is what there is to show.
type Kind int

const (
	Nothing Kind = iota
	Welcome      // the first time on this computer
	Project      // the first time in this clone, for somebody who knows relevio
	Update       // a newer version than the one last shown
)

// Due says what the user of a clone has not been shown, and the version last shown.
func Due(dir string) (Kind, string) {
	state, err := base.StateDir(dir)
	if err != nil {
		return Nothing, "" // no repository: relevio has nothing to say about it yet
	}
	seen := read(filepath.Join(state, mark))
	switch {
	case seen == "" && read(onComputer()) == "":
		return Welcome, ""
	case seen == "":
		return Project, ""
	case Older(seen, base.Version):
		return Update, seen
	}
	return Nothing, seen
}

// Shown writes down that the user was shown this version. It is written when the text
// is asked for and not when a session starts: a session that never showed it would
// otherwise count.
func Shown(dir string) error {
	state, err := base.StateDir(dir)
	if err != nil {
		return err
	}
	// This clone last: while it is not written, it all comes up again.
	for _, file := range []string{onComputer(), filepath.Join(state, mark)} {
		if Older(base.Version, read(file)) {
			continue // a newer one was here
		}
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		if err := base.ReplaceWith(file, 0o644, []byte(base.Version+"\n")); err != nil {
			return err
		}
	}
	return nil
}

const mark = "welcomed"

// version is all that is read back from a mark, since it is shown.
var version = regexp.MustCompile(`^[0-9]{1,4}\.[0-9]{1,4}\.[0-9]{1,4}$`)

func onComputer() string {
	return base.EnvPath("XDG_CACHE_HOME", base.HomeDir()+"/.cache") + "/relevio/" + mark
}

func read(file string) string {
	b, _ := os.ReadFile(file)
	if v := strings.TrimSpace(string(b)); version.MatchString(v) {
		return v
	}
	return ""
}
