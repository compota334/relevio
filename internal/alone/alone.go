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
	"slices"
	"strconv"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

//go:embed text
var texts embed.FS

// Text is what the agent is told when the mode goes "on" or "off", and when it has to "close".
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

// The mode of a session.
const (
	Off   = "off"
	On    = "on"    // the user left it working alone
	Ended = "ended" // it put its work away, and relevio has not seen its last turn end
)

// State is the mode of one session.
type State struct {
	file string
	Mode string
	// Since is when it was turned on, in seconds, or 0 when a setting of the project did.
	Since int64
	// Seen is what the project looked like the last time a turn ended with
	// nothing but a clock.
	Seen string
}

// Of reads the state of a session of the project that dir belongs to.
func Of(dir, session string) (State, error) {
	if !base.SessionID.MatchString(session) {
		return State{}, base.Failf("there is no session id to keep the mode under")
	}
	state, err := base.StateDir(dir)
	if err != nil {
		return State{}, err
	}
	s := State{file: filepath.Join(state, "alone", session), Mode: Off}
	content, err := os.ReadFile(s.file)
	if err != nil {
		if always, _ := base.Git(dir, "config", "--type=bool", "--get", Setting); always == "true" {
			s.Mode = On
		}
		return s, nil
	}
	f := append(base.Words(string(content)), "", "", "")
	if f[0] == On || f[0] == Ended {
		s.Mode = f[0]
	}
	s.Since, _ = strconv.ParseInt(f[1], 10, 64)
	s.Seen = f[2]
	return s, nil
}

// Save writes the state down.
func (s State) Save() error {
	return base.ReplaceWith(s.file, 0o644, []byte(strings.TrimSpace(fmt.Sprintf("%s %d %s", s.Mode, s.Since, s.Seen))+"\n"))
}

// Look sums up the project's work: every branch, and every uncommitted file of every
// folder it is checked out in. Two equal looks mean that nothing was done in between.
func Look(dir string) string {
	refs, err := base.Git(dir, "for-each-ref", "--format=%(refname) %(objectname)")
	if err != nil {
		return ""
	}
	folders, err := base.GitBytes(dir, nil, "worktree", "list", "--porcelain")
	if err != nil {
		return ""
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00", refs)
	for field := range strings.SplitSeq(strings.ReplaceAll(string(folders), "\r\n", "\n"), "\n") {
		if commit, is := strings.CutPrefix(field, "HEAD "); is {
			fmt.Fprintf(h, "%s\x00", commit) // a commit on no branch counts too
		}
		if top, is := strings.CutPrefix(field, "worktree "); is {
			for _, file := range changed(top) {
				fmt.Fprintf(h, "%s\x00", file)
				if info, err := os.Lstat(filepath.Join(top, filepath.FromSlash(file[3:]))); err == nil {
					fmt.Fprintf(h, "%d %d\x00", info.Size(), info.ModTime().UnixNano())
				}
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// changed lists the uncommitted files of a folder that is the top of a checkout,
// each after git's two letters and a space.
func changed(top string) []string {
	// With no lock, because another session may be working there. Every file by its
	// name: a new folder is otherwise one entry, whatever happens inside it. And no
	// renames, so that each entry is one path.
	out, err := base.GitBytes(top, nil, "--no-optional-locks", "status", "--porcelain", "--untracked-files=all", "--no-renames", "-z")
	if err != nil {
		return nil // a folder that was deleted by hand
	}
	return slices.DeleteFunc(strings.Split(string(out), "\x00"), func(entry string) bool { return len(entry) < 4 })
}
