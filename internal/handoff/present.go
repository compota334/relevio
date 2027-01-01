package handoff

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/base"
)

// nobodyThere says why nobody can have decided something of the user's now, or ""
// when somebody can. Inside an agent's session what cannot be known is a no. away says
// that it is for an absence, which the user ends by saying that they are back. With none
// of an agent's marks around it, it is a person in a terminal of their own.
func nobodyThere() (why string, away bool) {
	session, door := os.Getenv("CLAUDE_CODE_SESSION_ID"), os.Getenv("CLAUDE_CODE_ENTRYPOINT")
	if session == "" && door == "" && os.Getenv("CLAUDECODE") == "" && os.Getenv("AI_AGENT") == "" {
		return "", false
	}
	if !base.PersonAt(door) {
		return "this session was not opened by a person in Claude Code (CLAUDE_CODE_ENTRYPOINT is \"" + base.Printable(door) + "\")", false
	}
	if !base.SessionID.MatchString(session) {
		return "this session does not say which one it is, so nobody knows if the user left it working alone", false
	}
	const alreadyAlone = "the user left this session working alone"
	known, opened, states := false, int64(0), []string(nil)
	began, at := startedIn(session)
	for _, dir := range []string{os.Getenv("CLAUDE_PROJECT_DIR"), ".", began} {
		if dir == "" {
			continue
		}
		state, err := base.StateDir(dir)
		if err != nil {
			// A session that began outside of every repository has no record of it.
			known = known || dir != "." && outsideGit(dir)
			continue
		}
		if slices.Contains(states, state) {
			continue // the usual: all three are in one
		}
		if _, err := os.Lstat(filepath.Join(state, "sessions", session)); err != nil {
			continue // not the repository it began in
		}
		// This also turns the mode on where the project's setting says so.
		s, err := alone.Of(dir, session)
		if err != nil {
			return "relevio could not read if the user left this session working alone", false
		}
		if s.Left() {
			return alreadyAlone, true
		}
		if start := alone.Began(state, session); opened == 0 || start < opened {
			opened = start
		}
		known, states = true, append(states, state)
	}
	if len(states) == 0 {
		opened = at // no repository has a record of when it opened
	}
	switch who, err := alone.Away(session, opened, states); {
	case err != nil:
		return err.Error(), false
	case who == session:
		return alreadyAlone, true
	case who != "":
		return "the user left a session working alone (" + who + ") and has not said in this one that they are back", true
	case !known:
		return "relevio did not see this session begin, so it does not know if the user left it working alone", false
	}
	return "", false
}

// ifBack is how the user goes on where an absence stopped something.
const ifBack = "If the user, and not another session, wrote to you in this conversation, they are here: run relevio-alone.sh off in the folder of this session's project, and then this again."

// startedIn is the folder a session began in and when, in seconds, as its transcript says,
// or "" and 0.
func startedIn(session string) (dir string, at int64) {
	f, err := os.Open(transcripts(base.ConfigDir())[session])
	if err != nil {
		return "", 0
	}
	defer f.Close()
	lines := json.NewDecoder(bufio.NewReader(io.LimitReader(f, 8<<20)))
	for {
		var line struct {
			Dir string    `json:"cwd"`
			At  time.Time `json:"timestamp"`
		}
		if err := lines.Decode(&line); err != nil {
			return "", 0
		}
		if line.Dir != "" {
			if !line.At.IsZero() {
				at = line.At.Unix()
			}
			return base.Slash(line.Dir), at
		}
	}
}

// outsideGit: the folder is there, and neither it nor any above is a repository. git's
// own error would not do: it fails in the same way for one it does not trust.
func outsideGit(dir string) bool {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	if _, err := os.Stat(dir); err != nil {
		return false
	}
	for {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); !errors.Is(err, os.ErrNotExist) {
			return false
		}
		up := filepath.Dir(dir)
		if up == dir {
			return true
		}
		dir = up
	}
}
