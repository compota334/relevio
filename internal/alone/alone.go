// Package alone is the mode for when the user leaves and the agent goes on by
// itself. The state is one small file for each session, inside the clone's .git,
// which every worktree shares and nobody commits.
package alone

import (
	"cmp"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

//go:embed text
var texts embed.FS

// Text is one of the texts for the agent, by the name of its file.
func Text(name string) string {
	b, err := texts.ReadFile("text/" + name + ".txt")
	if err != nil {
		panic(err) // the file is part of the program
	}
	plain := strings.ReplaceAll(string(b), "\r\n", "\n")
	return strings.ReplaceAll(plain, "{scripts}", base.ScriptsDir())
}

// Text is Text with this session's limit in it.
func (s State) Text(name string) string {
	return strings.NewReplacer("{until}", s.Limit(), "{until-arg}", s.UntilArg()).Replace(Text(name))
}

// Close is how this session ends. Past its limit it passes nothing on.
func (s State) Close() string {
	next := "pass-on"
	if s.Mode == Over {
		next = "pass-nothing"
	}
	return strings.ReplaceAll(Text("close"), "{next}", strings.TrimSpace(s.Text(next)))
}

// Setting makes every session of a project start in the mode.
const Setting = "relevio.alone"

const (
	// Default covers a night away, from the evening to the next morning.
	Default = 12 * time.Hour
	// Max is for a long weekend or a week off. Without one, a limit could be no limit.
	Max = 7 * 24 * time.Hour
)

// The mode of a session.
const (
	Off   = "off"
	On    = "on"    // the user left it working alone
	Ended = "ended" // it put its work away, and relevio has not seen its last turn end
	// These two are never written: an "on" file becomes one of them.
	Over    = "over"    // its time is up
	Stopped = "stopped" // the user stopped every session from a terminal
)

// done is written for a session that ended and whose last turn is over. For itself it
// is Off: the next to write in it is the user. For the others its time still counts:
// the one that takes over often begins after that.
const done = "done"

// State is the mode of one session.
type State struct {
	file    string
	kept    bool // there is a file, so somebody already decided for this session
	Session string
	Mode    string
	// Since and Until are when it was turned on and its limit, in seconds. They are
	// times of day and not a count, so a restart of the computer changes nothing.
	Since, Until int64
	// From is the session whose time this one was just given, or "".
	From    string
	done    bool
	stopped bool
	stops   int64 // how many stops there had been when it was turned on
	// Seen is what the project looked like the last time a turn ended with
	// nothing but a clock.
	Seen string
}

// UntilArg is the limit as 'on --until' takes it.
func (s State) UntilArg() string { return time.Unix(s.Until, 0).Format("2006-01-02 15:04") }

// Limit is when the session has to stop, for a person to read.
func (s State) Limit() string { return time.Unix(s.Until, 0).Format("Mon 2 Jan 15:04") }

// Of reads the state of a session of the project that dir belongs to.
func Of(dir, session string) (State, error) {
	if !base.SessionID.MatchString(session) {
		return State{}, base.Failf("there is no session id to keep the mode under")
	}
	state, err := base.StateDir(dir)
	if err != nil {
		return State{}, err
	}
	return read(state, session), nil
}

// At is Of for a repository known by its StateDir.
func At(state, session string) (State, error) {
	if !base.SessionID.MatchString(session) {
		return State{}, base.Failf("there is no session id to keep the mode under")
	}
	return read(state, session), nil
}

// Start is Of for when a session begins: where the project's setting says so, it begins
// alone. Only then, since later the user may be there, writing in it.
func Start(dir, session string) (State, error) {
	s, err := Of(dir, session)
	if err != nil || s.kept {
		return s, err
	}
	state := s.state()
	if always, _ := base.Git(dir, "config", "--type=bool", "--get", Setting); always == "true" {
		now := time.Now()
		s.begin(state, now, now.Add(Default))
		if openedBeforeStop(state, session) {
			s.stops--
			s.Mode = Stopped
		}
		// When all are over, this is a new absence and not their successor: the setting is
		// the user's standing order.
		all, err := marks()
		if err != nil {
			return State{}, err
		}
		from := openers(all, session, Began(state, session), []string{state}, false)
		if mine := all[session]; mine.kind == away {
			from = []State{mine.left()} // its own, in another repository
		}
		if len(from) > 0 && from[0].going() {
			s.Until = from[0].Until
		}
		return s, s.Save()
	}
	return s, nil
}

// Glance is Of for the hook that runs on every tool call: it starts no process. A
// session with nothing written down is not working alone: its start wrote it.
func Glance(dir, session string) State {
	state := stateDir(dir)
	if state == "" || !base.SessionID.MatchString(session) {
		return State{Mode: Off}
	}
	return read(state, session)
}

// stateDir is base.StateDir without asking git, or "" when it is not where git
// usually puts it. The check at the end of the turn asks git.
func stateDir(dir string) string {
	for {
		git := filepath.Join(dir, ".git")
		if info, err := os.Stat(git); err == nil {
			if info.IsDir() {
				return filepath.Join(git, "relevio")
			}
			content, _ := os.ReadFile(git)
			folder, is := strings.CutPrefix(strings.TrimRight(string(content), "\r\n"), "gitdir: ")
			if !is {
				return ""
			}
			if !filepath.IsAbs(folder) {
				folder = filepath.Join(dir, folder)
			}
			// A worktree names the folder it shares; a submodule has its own.
			if common, err := os.ReadFile(filepath.Join(folder, "commondir")); err == nil {
				shared := strings.TrimRight(string(common), "\r\n")
				if filepath.IsAbs(shared) {
					folder = shared
				} else {
					folder = filepath.Join(folder, shared)
				}
			}
			return filepath.Join(folder, "relevio")
		}
		up := filepath.Dir(dir)
		if up == dir {
			return ""
		}
		dir = up
	}
}

func read(state, session string) State {
	s := State{file: filepath.Join(state, "alone", session), Session: session, Mode: Off}
	content, err := os.ReadFile(s.file)
	if err != nil {
		return s
	}
	f := append(base.Words(string(content)), "", "", "", "", "")
	s.Since, _ = strconv.ParseInt(f[1], 10, 64)
	s.Until, _ = strconv.ParseInt(f[2], 10, 64)
	s.stops, _ = strconv.ParseInt(f[3], 10, 64)
	s.Seen = f[4]
	s.done = f[0] == done
	if f[0] != On && f[0] != Ended && !s.done {
		s.kept = true
		return s
	}
	if s.Since == 0 {
		return s // relevio 0.33 wrote it for a project's setting, with no beginning
	}
	// A file with no limit, or an impossible one, never means "no limit".
	if s.Until < s.Since || s.Until > s.Since+int64(Max/time.Second) {
		s.Until = s.Since + int64(Default/time.Second)
	}
	s.kept = true
	count, _ := stops(state)
	s.stopped = s.stops < count
	switch {
	case s.done:
	case s.stopped:
		s.Mode = Stopped
	case f[0] == On && !s.timeLeft():
		s.Mode = Over
	default:
		s.Mode = f[0]
	}
	return s
}

// state is the StateDir of the repository it is about.
func (s State) state() string { return filepath.Dir(filepath.Dir(s.file)) }

// Save writes the state down, and first, for a session left alone, its mark in the user's
// folder: if that fails there is no mode either, and not a mode that nobody can see.
func (s State) Save() error {
	if s.Left() {
		old, err := readMark(s.Session)
		if err != nil {
			return err
		}
		m := s.mark()
		if err := m.put(); err != nil {
			return err
		}
		// A session is alone in one repository: an 'off' would not reach the other one.
		if old.kind == away && old.of != "" && old.of != m.of {
			if there := read(old.of, s.Session); there.Left() {
				if err := there.turnOff(); err != nil {
					return err
				}
			}
		}
	}
	mode := s.Mode
	switch {
	case mode == Over, mode == Stopped:
		mode = On
	case mode == Off && s.done:
		mode = done
	}
	return base.ReplaceWith(s.file, 0o644, []byte(strings.TrimSpace(fmt.Sprintf("%s %d %d %d %s", mode, s.Since, s.Until, s.stops, s.Seen))+"\n"))
}

// LastTurn is for a session that ended, when its last turn is over.
func (s *State) LastTurn() error {
	s.Mode, s.done = Off, true
	return s.Save()
}

// TurnOff is for when the user is back in this session.
func (s *State) TurnOff() error {
	if err := s.turnOff(); err != nil {
		return err
	}
	return Return(s.Session)
}

func (s *State) turnOff() error {
	s.Mode, s.kept, s.done, s.stopped, s.Seen = Off, true, false, false, ""
	return s.Save()
}

// Begin turns the mode on, until the time the user gave, or with none (zero) until
// the default. A session never gets more time than the one it takes over from, and
// one whose time is running or is over never gives itself more: both would make a
// chain with no end. Only 'off', which says that the user is here, opens a new time.
func (s *State) Begin(dir string, until time.Time) error {
	state, err := base.StateDir(dir)
	if err != nil {
		return err
	}
	const again = " If the user wrote to you in this conversation and asked for it, run 'relevio-alone.sh off' first, and then this again. If not, do not."
	now := time.Now()
	all, err := marks()
	if err != nil {
		return err
	}
	from := *s // whose time it is
	if mine := all[s.Session]; !s.Left() && mine.kind == away {
		from = mine.left() // its own, in another repository
	} else if !s.kept {
		if first := openers(all, s.Session, Began(state, s.Session), []string{state}, false); len(first) > 0 {
			from = first[0]
		}
		_, stop := stops(state)
		if mine := all[s.Session]; mine.kind != back || mine.when < stop {
			from.stopped = from.stopped || openedBeforeStop(state, s.Session)
		}
	}
	switch {
	case from.Mode == Off && !from.done && !from.stopped: // nobody's: a new time
		if until.IsZero() {
			until = now.Add(Default)
		}
		s.begin(state, now, until)
		return nil
	case from.stopped:
		return base.Failf("the user stopped, from a terminal, the sessions that worked alone, and this one may have been opened by one of them." + again + " Then do no work and start no session: say so in one line, and end your turn.")
	case !from.going():
		return base.Failf("the time the user gave for working alone ended on %s, and a new session does not start it again: put away what there is and stop.%s", from.Limit(), again)
	case !until.IsZero() && until.Unix() > from.Until:
		return base.Failf("the user left a session working alone until %s, which this one may take over from, and only they can make it longer.%s", from.Limit(), again)
	case until.IsZero():
		until = time.Unix(from.Until, 0)
	}
	if s.Mode == On {
		s.Until = until.Unix() // the same absence, maybe shorter
		return nil
	}
	s.begin(state, now, until)
	if from.Session != s.Session {
		s.From = from.Session
	}
	return nil
}

func (s *State) begin(state string, now, until time.Time) {
	s.Mode, s.Since, s.Until, s.Seen = On, now.Unix(), until.Unix(), ""
	s.stops, _ = stops(state)
	s.kept, s.done, s.stopped = true, false, false
}

// going says whether there is time left for whoever takes over.
func (s State) going() bool {
	return !s.stopped && s.Mode != Over && s.timeLeft()
}

// timeLeft is false too when the clock was set back to before the beginning: then it
// cannot measure the limit.
func (s State) timeLeft() bool {
	now := time.Now().Unix()
	return now < s.Until && now >= s.Since-60
}

// openedBeforeStop says that the user's stop was for this session too, even if it had
// not turned the mode on yet. A stop from the future was written with a wrong clock,
// and says nothing about when a session opened.
func openedBeforeStop(state, session string) bool {
	start := Began(state, session)
	_, stop := stops(state)
	return start > 0 && start <= stop && stop <= time.Now().Unix()
}

// Others are the other sessions of the project that were left working alone and were
// not turned off: first the ones with time left, and of those the one with most.
func Others(state, me string) []State {
	var all []State
	entries, _ := os.ReadDir(filepath.Join(state, "alone"))
	for _, e := range entries {
		if e.Name() == me || !base.SessionID.MatchString(e.Name()) {
			continue
		}
		if s := read(state, e.Name()); s.Left() {
			all = append(all, s)
		}
	}
	slices.SortFunc(all, byTimeLeft)
	return all
}

// byTimeLeft puts first the ones with time left, of those the ones that did not put their work
// away (one that took over has the same limit as the one before, which leads no more), then
// the one with most time, and then the last one to begin.
func byTimeLeft(a, b State) int {
	if a.going() != b.going() {
		if a.going() {
			return -1
		}
		return 1
	}
	if gone := func(s State) bool { return s.Mode == Ended || s.done }; gone(a) != gone(b) {
		if gone(b) {
			return -1
		}
		return 1
	}
	return cmp.Or(cmp.Compare(b.Until, a.Until), cmp.Compare(b.Since, a.Since), strings.Compare(a.Session, b.Session))
}

// The stop is one file for the whole project, not a change in each session's: a
// session that is writing its own at that moment cannot undo it. It counts the stops,
// and a session keeps the count it began with, so no clock decides who was stopped.
func stopFile(state string) string { return filepath.Join(state, "alone-stopped") }

// stops is how many there were, and when the last one was.
func stops(state string) (count, at int64) {
	content, _ := os.ReadFile(stopFile(state))
	f := append(base.Words(string(content)), "", "")
	count, _ = strconv.ParseInt(f[0], 10, 64)
	at, _ = strconv.ParseInt(f[1], 10, 64)
	return count, at
}

// Began is when a session opened, as the repository it opened in keeps it, or 0.
func Began(state, session string) int64 {
	content, _ := os.ReadFile(filepath.Join(state, "sessions", session))
	n, _ := strconv.ParseInt(append(base.Words(string(content)), "")[0], 10, 64)
	return n
}

// Stop ends the mode for every session of the project that is in it now, or that
// was opened to take over and has not turned it on yet.
func Stop(dir string) error {
	state, err := base.StateDir(dir)
	if err != nil {
		return err
	}
	count, _ := stops(state)
	if err := base.ReplaceWith(stopFile(state), 0o644, []byte(fmt.Sprintf("%d %d\n", count+1, time.Now().Unix()))); err != nil {
		return err
	}
	stopped := false
	for _, s := range Others(state, "") {
		stopped = stopped || s.Mode == Stopped
		_ = s.mark().put() // only says that it ended sooner: without it, it counts for longer
	}
	// The ones they opened in other projects too, also once the user is back in the first.
	all, err := marks()
	if err != nil {
		return err
	}
	for _, m := range all {
		if m.reaches(state, all) && (stopped || all[m.of].kind == away) {
			m.end = time.Now().Unix()
			if err := m.put(); err != nil {
				return err
			}
		}
	}
	return nil
}

// ParseLimit reads what the user said: "3h" or "90m" for how long, "09:00" (the next
// time it is nine) or "2027-01-31 09:00" for until when. With neither it is zero.
func ParseLimit(long, until string, now time.Time) (time.Time, error) {
	var at time.Time
	switch {
	case long != "" && until != "":
		return at, base.Failf("give --for or --until, not both")
	case long != "":
		d, err := time.ParseDuration(long)
		if err != nil {
			return at, base.Failf("--for takes hours and minutes, like 3h or 1h30m, not %s", base.Printable(long))
		}
		at = now.Add(d)
	case until != "":
		if day, err := time.ParseInLocation("2006-01-02 15:04", strings.Replace(until, "T", " ", 1), now.Location()); err == nil {
			at = day
		} else if hour, err := time.Parse("15:04", until); err == nil {
			y, m, d := now.Date()
			at = time.Date(y, m, d, hour.Hour(), hour.Minute(), 0, 0, now.Location())
			if !at.After(now) { // tomorrow by the calendar: that day may have 23 or 25 hours
				at = time.Date(y, m, d+1, hour.Hour(), hour.Minute(), 0, 0, now.Location())
			}
		} else {
			return at, base.Failf("--until takes an hour, like 09:00, or a day and an hour, like \"2027-01-31 09:00\", not %s", base.Printable(until))
		}
	default:
		return at, nil
	}
	if !at.After(now) {
		return at, base.Failf("that time is already past")
	}
	if at.Sub(now) > Max {
		return at, base.Failf("a session can work alone for 7 days at most")
	}
	return at, nil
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
