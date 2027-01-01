package alone

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// The mode is of a session in one repository, but the user is away from all of them, and
// what is theirs (Claude Code's settings) can be changed from any folder. So each session
// that is left alone also has a mark in the user's own Claude folder. State.Save writes it
// with every mode, and only 'off' turns it back: not the end of the work, not a stop.
type mark struct {
	session string
	away    bool
	// at puts the marks in order. It is the time in seconds, or one more than the newest
	// mark where the clock would say less, so a wrong clock never undoes an 'off'.
	at int64
	// end is when an absence stops reaching the sessions it may have opened: its limit, or
	// when it put its work away or was stopped.
	end   int64
	state string // the repository's StateDir where it works alone
}

// ErrUnmarked is for an absence that could not be written down in the user's folder. The
// mode is then not turned on: nothing could tell that they are away.
var ErrUnmarked = errors.New("relevio could not write down in Claude Code's folder that the user is away")

func marksDir() string { return filepath.Join(base.ConfigDir(), "relevio-alone") }

// marks are those of every session. One that says nothing clear is an absence.
func marks() (map[string]mark, error) {
	entries, err := os.ReadDir(marksDir())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	all := map[string]mark{}
	for _, e := range entries {
		if !base.SessionID.MatchString(e.Name()) {
			continue
		}
		content, err := os.ReadFile(filepath.Join(marksDir(), e.Name()))
		if errors.Is(err, fs.ErrNotExist) {
			continue // cleaned up at this moment
		}
		if err != nil {
			return nil, err
		}
		f := append(strings.SplitN(strings.TrimRight(string(content), "\r\n"), " ", 4), "", "", "", "")
		m := mark{session: e.Name(), away: f[0] != "back", state: f[3]}
		m.at, _ = strconv.ParseInt(f[1], 10, 64)
		m.end, _ = strconv.ParseInt(f[2], 10, 64)
		all[m.session] = m
	}
	return all, nil
}

// put writes a mark, as the newest one unless it goes on with the one that was there.
func (m mark) put() error {
	all, err := marks()
	if err != nil {
		return err
	}
	old, kept := all[m.session]
	if kept && old.away && m.away {
		m.at = old.at
	} else {
		m.at = time.Now().Unix()
		for _, other := range all {
			m.at = max(m.at, other.at+1)
		}
	}
	if kept && m == old {
		return nil
	}
	kind := "back"
	if m.away {
		kind = "away"
	}
	line := strings.TrimRight(fmt.Sprintf("%s %d %d %s", kind, m.at, m.end, m.state), " ")
	if err := base.ReplaceWith(filepath.Join(marksDir(), m.session), 0o600, []byte(line+"\n")); err != nil {
		return err
	}
	all[m.session] = m
	forget(all)
	return nil
}

// forget removes the marks of conversations that are gone, a month after the last change:
// while one can be opened again, what it says counts. The newest 'off' stays, because it
// closes the absences of others.
func forget(all map[string]mark) {
	const month = 30 * 24 * time.Hour
	projects, err := os.ReadDir(filepath.Join(base.ConfigDir(), "projects"))
	if err != nil {
		return
	}
	here := lastBack(all)
	for id, m := range all {
		file := filepath.Join(marksDir(), id)
		info, err := os.Lstat(file)
		if err != nil || time.Since(info.ModTime()) < month || !m.away && m.at == here {
			continue
		}
		if !slices.ContainsFunc(projects, func(p os.DirEntry) bool {
			_, err := os.Lstat(filepath.Join(base.ConfigDir(), "projects", p.Name(), id+".jsonl"))
			return !errors.Is(err, fs.ErrNotExist)
		}) {
			_ = os.Remove(file)
		}
	}
}

func lastBack(all map[string]mark) (at int64) {
	for _, m := range all {
		if !m.away {
			at = max(at, m.at)
		}
	}
	return at
}

// mark is what the user's folder says of a session that was left alone.
func (s State) mark() mark {
	state := filepath.Dir(filepath.Dir(s.file))
	end := s.Until
	if s.stopped {
		_, at := stops(state)
		end = min(end, at)
	}
	if s.Mode == Ended || s.done {
		end = min(end, time.Now().Unix())
	}
	return mark{session: s.Session, away: true, end: end, state: base.Slash(state)}
}

// Left says whether the user left this session alone and did not say since that they are
// back: also when its time is over, it was stopped, or it ended and its last turn is over.
func (s State) Left() bool { return s.Mode != Off || s.done }

// Away names the session whose absence says that nobody may be in this one, or "". Its
// own counts until its 'off'. Any other counts too, because this one may have been opened
// by it, in whatever folder, and not have begun yet: until this one's own 'off', or until
// the absence ended, the user came back somewhere, and this session opened after that.
// opened is when it did, 0 when that is not known. states are the repositories it was seen
// in: a relevio from before the marks may have left an absence only there.
func Away(session string, opened int64, states []string) (string, error) {
	all, err := marks()
	if err != nil {
		return "", err
	}
	for _, state := range states {
		for _, s := range others(state, "") {
			if _, known := all[s.Session]; !known {
				m := s.mark()
				if m.at = s.Since; s.done {
					m.end = s.Until // it does not say when it ended
				}
				all[s.Session] = m
			}
		}
	}
	mine, here := all[session], lastBack(all)
	if mine.away {
		return session, nil
	}
	var away []mark
	for _, m := range all {
		answered := mine.session != "" && mine.at > m.at
		closed := here >= m.end && opened > here
		if m.away && !answered && !closed {
			away = append(away, m)
		}
	}
	if len(away) == 0 {
		return "", nil
	}
	return slices.MaxFunc(away, func(a, b mark) int { return cmp.Compare(a.at, b.at) }).session, nil
}

// Marked says whether this session was left alone, in any repository.
func Marked(session string) bool {
	all, err := marks()
	return err == nil && all[session].away
}

// Return is TurnOff from a folder where the session keeps no mode: it is turned off in the
// repository where it was left alone, if any.
func Return(session string) error {
	all, err := marks()
	if err != nil {
		return err
	}
	if m := all[session]; m.away && m.state != "" {
		if _, err := os.Stat(m.state); err == nil {
			if s := read(m.state, session); s.Left() {
				if err := s.turnOff(m.state); err != nil {
					return err
				}
			}
		}
	}
	return mark{session: session}.put()
}
