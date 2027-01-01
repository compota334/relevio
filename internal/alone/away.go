package alone

import (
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
// what is theirs (Claude Code's settings, and for how long they left) holds in any folder.
// So a session has a mark in the user's own Claude folder when it is left alone, and when
// it opens while another one is: whoever opened it passes its limit on without knowing.
// Only its own 'off' turns either back: not the end of the work, not a stop.
type mark struct {
	session string
	kind    string
	// at puts the marks in order. It is the time in seconds, or one more than the newest
	// mark where the clock would say less, so a wrong clock never undoes an 'off'.
	at    int64
	until int64 // the limit
	// end is when an absence stops reaching the sessions it may have opened: its limit, or
	// when it put its work away or was stopped.
	end int64
	of  string // away: the StateDir where it works alone. opened: the session that was alone
}

const (
	away   = "away"
	opened = "opened" // while another session was alone
	back   = "back"   // the user said in it that they are here
)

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
		f := append(strings.SplitN(strings.TrimRight(string(content), "\r\n"), " ", 5), "", "", "", "", "")
		m := mark{session: e.Name(), kind: f[0], of: f[4]}
		if m.kind != opened && m.kind != back {
			m.kind = away
		}
		m.at, _ = strconv.ParseInt(f[1], 10, 64)
		m.until, _ = strconv.ParseInt(f[2], 10, 64)
		m.end, _ = strconv.ParseInt(f[3], 10, 64)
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
	if kept && old.kind == away && m.kind == away {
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
	line := strings.TrimRight(fmt.Sprintf("%s %d %d %d %s", m.kind, m.at, m.until, m.end, m.of), " ")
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
		if err != nil || time.Since(info.ModTime()) < month || m.kind == back && m.at == here {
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
		if m.kind == back {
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
	return mark{session: s.Session, kind: away, until: s.Until, end: end, of: base.Slash(state)}
}

// Left says whether the user left this session alone and did not say since that they are
// back: also when its time is over, it was stopped, or it ended and its last turn is over.
func (s State) Left() bool { return s.Mode != Off || s.done }

// Away names the session whose absence says that nobody may be in this one, or "": itself,
// until its 'off', or one that may have opened it, in whatever folder. start is when this
// one opened, 0 when that is not known. states are the repositories it was seen in.
func Away(session string, start int64, states []string) (string, error) {
	all, err := marks()
	if err != nil {
		return "", err
	}
	if all[session].kind == away {
		return session, nil
	}
	if from := openers(all, session, start, states); len(from) > 0 {
		return from[0].Session, nil
	}
	return "", nil
}

// openers are the sessions left alone that may have opened this one: first the ones with
// time left, and of those the one with most. An absence does not count after this one's own
// 'off', nor if it ended, the user came back somewhere, and this session opened after that.
func openers(all map[string]mark, session string, start int64, states []string) []State {
	mine := all[session]
	if mine.kind == opened {
		// What was written when it opened, whatever became of the other since. Only in the
		// same absence can its limit have changed, and only to an earlier one.
		from := State{Session: mine.of, Mode: On, kept: true, Since: mine.at, Until: mine.until}
		if m := all[mine.of]; m.kind == away && m.at < mine.at {
			from = m.left()
		}
		return []State{from}
	}
	here := lastBack(all)
	counts := func(m mark) bool {
		return m.session != session && m.kind == away && !(mine.kind == back && mine.at > m.at) && !(here >= m.end && start > here)
	}
	var from []State
	for _, m := range all {
		if counts(m) {
			from = append(from, m.left())
		}
	}
	// A relevio from before the marks left an absence only in its repository.
	for _, state := range states {
		for _, s := range others(state, session) {
			if _, known := all[s.Session]; known {
				continue
			}
			m := s.mark()
			if m.at = s.Since; s.done {
				m.end = s.Until // it does not say when it ended
			}
			if counts(m) {
				from = append(from, s)
			}
		}
	}
	slices.SortFunc(from, byTimeLeft)
	return from
}

// left is the state of a session that a mark says was left alone. Its repository knows if
// it was stopped, and may be gone.
func (m mark) left() State {
	if m.of != "" {
		if s := read(m.of, m.session); s.Left() {
			return s
		}
	}
	return State{Session: m.session, Mode: On, kept: true, Since: m.at, Until: m.until}
}

// Opened is for when a session begins: if another one is alone, it may have opened this
// one, so this one keeps its limit, also once the user is back in the other.
func Opened(session string, start int64, states []string) error {
	all, err := marks()
	if err != nil {
		return err
	}
	if _, known := all[session]; known {
		return nil
	}
	if from := openers(all, session, start, states); len(from) > 0 {
		return mark{session: session, kind: opened, until: from[0].Until, of: from[0].Session}.put()
	}
	return nil
}

// Marked says whether this session was left alone, in any repository.
func Marked(session string) bool {
	all, err := marks()
	return err == nil && all[session].kind == away
}

// Return is TurnOff from a folder where the session keeps no mode: it is turned off in the
// repository where it was left alone, if any.
func Return(session string) error {
	all, err := marks()
	if err != nil {
		return err
	}
	if m := all[session]; m.kind == away && m.of != "" {
		if _, err := os.Stat(m.of); err == nil {
			if s := read(m.of, session); s.Left() {
				if err := s.turnOff(); err != nil {
					return err
				}
			}
		}
	}
	return mark{session: session, kind: back}.put()
}
