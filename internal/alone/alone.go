// Package alone is the mode for when the user leaves and the agent goes on by
// itself. The state is one small file for each session, inside the clone's .git,
// which every worktree shares and nobody commits.
package alone

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

//go:embed text
var texts embed.FS

// Text is what the agent is told when the mode goes "on" or "off".
func Text(mode string) string {
	b, err := texts.ReadFile("text/" + mode + ".txt")
	if err != nil {
		panic(err) // the file is part of the program
	}
	plain := strings.ReplaceAll(string(b), "\r\n", "\n")
	return strings.ReplaceAll(plain, "{scripts}", base.ScriptsDir())
}

// Setting makes every session of a project start in the mode.
const Setting = "relevio.alone"

var sessionID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// State is the mode of one session.
type State struct {
	file string
	// On says the user left it working alone.
	On bool
	// Seen is what the project looked like the last time a turn ended with
	// nothing but a clock.
	Seen string
}

// Of reads the state of a session of the project that dir belongs to.
func Of(dir, session string) (State, error) {
	if !sessionID.MatchString(session) {
		return State{}, base.Failf("there is no session id to keep the mode under")
	}
	state, err := base.StateDir(dir)
	if err != nil {
		return State{}, err
	}
	s := State{file: filepath.Join(state, "alone", session)}
	content, err := os.ReadFile(s.file)
	if err != nil {
		always, _ := base.Git(dir, "config", "--type=bool", "--get", Setting)
		s.On = always == "true"
		return s, nil
	}
	mode, seen, _ := strings.Cut(strings.TrimSpace(string(content)), " ")
	s.On, s.Seen = mode == "on", seen
	return s, nil
}

// Save writes the state down.
func (s State) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.file), 0o755); err != nil {
		return err
	}
	mode := "off"
	if s.On {
		mode = "on"
	}
	return os.WriteFile(s.file, []byte(strings.TrimSpace(mode+" "+s.Seen)+"\n"), 0o644)
}

// Look sums up the project's work: every branch and every uncommitted file. Two
// equal looks mean that nothing was done in between.
func Look(dir string) string {
	refs, err := base.Git(dir, "for-each-ref", "--format=%(refname) %(objectname)")
	if err != nil {
		return ""
	}
	top, err := base.Git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return ""
	}
	changed, err := base.GitBytes(dir, nil, "status", "--porcelain", "-z")
	if err != nil {
		return ""
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s", refs, changed)
	for entry := range strings.SplitSeq(string(changed), "\x00") {
		if len(entry) < 4 {
			continue
		}
		if info, err := os.Lstat(filepath.Join(top, filepath.FromSlash(entry[3:]))); err == nil {
			fmt.Fprintf(h, "%d %d\x00", info.Size(), info.ModTime().UnixNano())
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}
