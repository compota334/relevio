package alone

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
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
	when  int64 // the time it was, to compare with when a session opened
	until int64 // the limit
	// end is when an absence stops reaching the sessions it may have opened: its limit, or
	// when it put its work away or was stopped. In one that was opened, when the user
	// stopped the one that opened it, or 0.
	end int64
	of  string // away: the StateDir where it works alone. opened: the session that was alone
}

const (
	away   = "away"
	opened = "opened" // while another session was alone
	back   = "back"   // the user said in it that they are here
)

// ErrUnmarked is for marks that could not be read or written. The mode is then not turned
// on: nothing could tell that the user is away.
var ErrUnmarked = errors.New("relevio could not keep in Claude Code's folder whether the user is away")

func marksDir() string { return filepath.Join(base.ConfigDir(), "relevio-alone") }

// noMarks says whether an error means that there are none. Windows says the same, "not found",
// when something else took the place of the folder: then nobody knows who is away.
func noMarks(err error) bool {
	if !errors.Is(err, fs.ErrNotExist) {
		return false
	}
	info, err := os.Stat(marksDir())
	return err != nil && errors.Is(err, fs.ErrNotExist) || err == nil && info.IsDir()
}

// marks are those of every session. One that says nothing clear is an absence.
func marks() (map[string]mark, error) {
	entries, err := os.ReadDir(marksDir())
	if err != nil && !noMarks(err) {
		return nil, fmt.Errorf("%w: %v", ErrUnmarked, err)
	}
	all := map[string]mark{}
	for _, e := range entries {
		if !base.SessionID.MatchString(e.Name()) {
			continue
		}
		m, err := readMark(e.Name())
		if err != nil {
			return nil, err
		}
		if m.kind != "" { // or it was cleaned up at this moment
			all[m.session] = m
		}
	}
	return all, nil
}

// readMark is the mark of one session, with no kind when there is none.
func readMark(session string) (mark, error) {
	content, err := os.ReadFile(filepath.Join(marksDir(), session))
	if err != nil && noMarks(err) {
		return mark{session: session}, nil
	}
	if err != nil {
		return mark{}, fmt.Errorf("%w: %v", ErrUnmarked, err)
	}
	f := append(strings.SplitN(strings.TrimRight(string(content), "\r\n"), " ", 6), "", "", "", "", "", "")
	m := mark{session: session, kind: f[0], of: f[5]}
	m.at, _ = strconv.ParseInt(f[1], 10, 64)
	m.when, _ = strconv.ParseInt(f[2], 10, 64)
	m.until, _ = strconv.ParseInt(f[3], 10, 64)
	m.end, _ = strconv.ParseInt(f[4], 10, 64)
	if m.kind != away && m.kind != opened && m.kind != back || m.at == 0 || m.when == 0 {
		return mark{session: session, kind: away, end: math.MaxInt64}, nil // only an 'off' ends it
	}
	return m, nil
}

// put writes a mark, as the newest one unless it goes on with the one that was there.
func (m mark) put() error {
	old, err := readMark(m.session)
	if err != nil {
		return err
	}
	// One that was opened and then is alone goes on with the absence of who opened it.
	goesOn := old.at > 0 && m.kind != back && (old.kind == m.kind || old.kind == opened && m.kind == away)
	if goesOn {
		if m.at, m.when = old.at, old.when; m == old {
			return nil // at the end of each turn that only waits
		}
	}
	all, err := marks()
	if err != nil {
		return err
	}
	if m.at == 0 { // a new one, with no place given
		m.when = time.Now().Unix()
		m.at = m.when
		for _, other := range all {
			m.at = max(m.at, other.at+1)
		}
	}
	line := strings.TrimRight(fmt.Sprintf("%s %d %d %d %d %s", m.kind, m.at, m.when, m.until, m.end, m.of), " ")
	if err := base.ReplaceWith(filepath.Join(marksDir(), m.session), 0o600, []byte(line+"\n")); err != nil {
		return fmt.Errorf("%w: %v", ErrUnmarked, err)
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
	here := lastBack(all).at
	var old []string
	for id, m := range all {
		info, err := os.Lstat(filepath.Join(marksDir(), id))
		if err == nil && time.Since(info.ModTime()) >= month && (m.kind != back || m.at != here) {
			old = append(old, id)
		}
	}
	if len(old) == 0 {
		return
	}
	// Once for all the marks: there can be hundreds of folders.
	projects, err := os.ReadDir(filepath.Join(base.ConfigDir(), "projects"))
	if err != nil {
		return
	}
	alive := map[string]bool{}
	for _, p := range projects {
		if p.Type().IsRegular() {
			continue
		}
		files, err := os.ReadDir(filepath.Join(base.ConfigDir(), "projects", p.Name()))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return // it may be the one of any of them
		}
		for _, f := range files {
			if id, is := strings.CutSuffix(f.Name(), ".jsonl"); is {
				alive[id] = true
			}
		}
	}
	for _, id := range old {
		if !alive[id] {
			_ = os.Remove(filepath.Join(marksDir(), id))
		}
	}
}

// lastBack is the newest 'off', or nothing.
func lastBack(all map[string]mark) (last mark) {
	for _, m := range all {
		if m.kind == back && m.at > last.at {
			last = m
		}
	}
	return last
}

// mark is what the user's folder says of a session that was left alone.
func (s State) mark() mark {
	state := s.state()
	end := s.Until
	if s.stopped {
		_, at := stops(state)
		end = min(end, at)
	}
	if s.Mode == Ended || s.done {
		end = min(end, time.Now().Unix())
	}
	if s.stopped || s.Mode == Ended || s.done {
		// It ended once: a later stop, or its last turn, does not make it last longer.
		if old, err := readMark(s.Session); err == nil && old.kind == away && old.of == base.Slash(state) {
			end = min(end, old.end)
		}
	}
	return mark{session: s.Session, kind: away, until: s.Until, end: end, of: base.Slash(state)}
}

// Left says whether the user left this session alone and did not say since that they are
// back: also when its time is over, it was stopped, or it ended and its last turn is over.
func (s State) Left() bool { return s.Mode != Off || s.done }

// Working says whether it is by itself now, also when its time is up and it has still to
// put its work away.
func (s State) Working() bool { return s.Mode == On || s.Mode == Over }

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
	if from := openers(all, session, start, states, true); len(from) > 0 {
		return from[0].Session, nil
	}
	return "", nil
}

// openers are the sessions left alone that may have opened this one: first the ones with
// time left, and of those the one with most. An absence does not count after this one's own
// 'off', nor if it ended, the user came back somewhere, and this session opened after that
// or from before it. One that was open already was not opened by it, so it takes no limit
// from it. But while it lasts the user is away, which is what older asks for.
func openers(all map[string]mark, session string, start int64, states []string, older bool) []State {
	mine := all[session]
	if mine.kind == opened {
		// What was written when it opened, whatever became of the other since. Only in the
		// same absence can its limit have changed, and only to an earlier one.
		from := mark{session: mine.of, at: mine.at, until: mine.until}
		if m := all[mine.of]; m.kind == away && m.at <= mine.at {
			from = m
		}
		s := from.left()
		// It may not take over after a stop, also once the user is back in the other, unless they
		// left that one alone again since.
		s.stopped = s.stopped || mine.end > 0 && (all[mine.of].kind != away || mine.stoppedWith(all[mine.of]))
		return []State{s}
	}
	here := lastBack(all).when
	counts := func(m mark) bool {
		if m.session == session || m.kind != away || mine.kind == back && mine.at > m.at {
			return false
		}
		before := start > 0 && start < m.when
		if here >= m.end && (before || start > here) {
			return false
		}
		return older || !before
	}
	var from []State
	for _, m := range all {
		if counts(m) {
			from = append(from, m.left())
		}
	}
	// A relevio from before the marks left an absence only in its repository.
	for _, state := range states {
		for _, s := range Others(state, session) {
			if _, known := all[s.Session]; known {
				continue
			}
			m := s.mark()
			m.at, m.when = s.Since, s.Since
			if s.done {
				m.end = s.Until // it does not say when it ended
			}
			if counts(m) {
				from = append(from, s)
			}
		}
	}
	// One of the same project goes first: with two alone in two projects, that is the likely one.
	same := func(s State) bool {
		return s.file != "" && slices.ContainsFunc(states, func(state string) bool { return base.Slash(state) == base.Slash(s.state()) })
	}
	slices.SortFunc(from, func(a, b State) int {
		if same(a) != same(b) && a.going() == b.going() && a.gone() == b.gone() {
			if same(a) {
				return -1
			}
			return 1
		}
		return byTimeLeft(a, b)
	})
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
	if from := openers(all, session, start, states, false); len(from) > 0 {
		// In its place among the marks: an 'off' given since then, in any other, still counts.
		by := all[from[0].Session]
		if by.at == 0 {
			by.at, by.when = from[0].Since, from[0].Since // of a relevio from before the marks
		}
		return mark{session: session, kind: opened, at: by.at, when: by.when, until: from[0].Until, of: from[0].Session}.put()
	}
	return nil
}

// OpenedBy is the session left alone that may have opened this one, while the user is still
// away from it, or "".
func OpenedBy(session string) string {
	mine, err := readMark(session)
	if err != nil || mine.kind != opened {
		return ""
	}
	if !Marked(mine.of) {
		return ""
	}
	return mine.of
}

// Led says what became of the session that may have opened this one: "stopped" by the user from
// a terminal, or "over", its time. It is "" while that one goes on, and once the user is back.
// Nobody can tell an agent's session from one that the user opened meanwhile, so this only
// gives something to say: it never cuts.
func Led(session string) (by, why string, at int64) {
	m, err := readMark(session)
	if err != nil || m.kind != opened {
		return "", "", 0
	}
	opener, err := readMark(m.of)
	switch {
	case err != nil:
	case m.stoppedWith(opener):
		return m.of, "stopped", m.end
	// Not if that one was left alone again since: it has another limit.
	case opener.kind == away && opener.at <= m.at && m.until > 0 && time.Now().Unix() >= m.until:
		return m.of, "over", m.until
	}
	return "", "", 0
}

// stoppedWith says whether a stop counts for a session that another one may have opened: if it
// came during that one's absence, or after the user was back there, since it may have handed
// this one over. One from before is of another absence.
func (m mark) stoppedWith(opener mark) bool {
	switch opener.kind {
	case away:
		return m.end > 0 && m.end >= opener.when
	case back:
		return m.end > opener.when
	}
	return m.end > 0
}

// reaches says whether a stop in a repository is for a session that was opened while another
// was alone: that one worked here or, if the user is back in it, this one began here.
func (m mark) reaches(state string, all map[string]mark) bool {
	if m.kind != opened {
		return false
	}
	if by := all[m.of]; by.kind == away {
		return by.of == base.Slash(state)
	}
	return Began(state, m.session) > 0
}

// OpenedFrom are the sessions that the last stop in a repository was for, and did not stop.
func OpenedFrom(state string) (ids []string) {
	all, err := marks()
	if err != nil {
		return nil
	}
	_, at := stops(state)
	for _, m := range all {
		if m.end > 0 && m.end >= at && m.reaches(state, all) {
			ids = append(ids, m.session)
		}
	}
	slices.Sort(ids)
	return ids
}

// Where is the StateDir of the repository where a session was left alone, or "".
func Where(session string) string {
	if m, err := readMark(session); err == nil && m.kind == away {
		return m.of
	}
	return ""
}

// Marked says whether this session was left alone, in any repository.
func Marked(session string) bool {
	m, err := readMark(session)
	return err == nil && m.kind == away
}

// Return is TurnOff from a folder where the session keeps no mode: it is turned off in the
// repository where it was left alone, if any.
func Return(session string) error {
	m, err := readMark(session)
	if err != nil {
		return err
	}
	if m.kind == away && m.of != "" {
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
