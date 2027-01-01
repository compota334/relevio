package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// Two Claude Code defaults destroy what relevio exists to keep, so it offers to
// change them. They are the user's settings: nothing is written before they say
// yes, what was there before is kept to be put back, and a value they change later
// by hand is their decision.
//
// The user's own file, in both ways of installing relevio: Claude Code's deletion
// runs over every project of the machine, and a project's file is shared with a team
// that was not asked. Never through a symbolic link nor into a file that is not a
// JSON object; every other key is kept and its value never printed, since it can
// hold secrets.

// Choice is one thing the user decides.
type Choice struct {
	Name string
	keys []string
	to   string // the value relevio gives them
}

var (
	// Keep is not losing the conversations that are over a number of days old, 30 by default.
	Keep = &Choice{"keep-conversations", []string{"cleanupPeriodDays"}, "36500"}
	// Whole is turning off the three automatic compactions: when the window fills,
	// preparing that summary in the background, and after about an hour idle.
	// /compact by hand still works. The first key decides: with it off, Claude Code does
	// not do the other two, whatever they say (the third, code.claude.com/docs/en/settings-reference;
	// the second, its description in the program of 2.1.316; read 2027-01-01). They are set for the day it is on.
	Whole = &Choice{"no-summaries", []string{"autoCompactEnabled", "precomputeCompactionEnabled", "idleCompaction"}, "false"}
	// Choices are both, in the order they are asked.
	Choices = []*Choice{Keep, Whole}
)

const defaultDays = 30

// serves says whether a value does what the choice is for.
func (c *Choice) serves(value json.RawMessage) bool {
	if c == Whole {
		return string(value) == c.to
	}
	var n float64
	return json.Unmarshal(value, &n) == nil && n >= 36500 && n == math.Floor(n)
}

func (c *Choice) all(o Object, good func(json.RawMessage) bool) bool {
	for _, key := range c.keys {
		if v, _ := o.Get(key); !good(v) {
			return false
		}
	}
	return true
}

// byOldVersion says whether a file has exactly what relevio 0.33 and older wrote
// with nobody asked. They left no record, so the user may have written the same
// themselves, and what was there before is not known.
func (c *Choice) byOldVersion(at Place) bool {
	return c.all(readObject(at), func(v json.RawMessage) bool { return string(v) == c.to })
}

// readObject is a settings file as Claude Code takes it: one that is not a JSON
// object has nothing.
func readObject(at Place) Object {
	data, _ := at.Read()
	o, _ := Parse(data)
	return o
}

// The answers, or "" when there is none. Found is for values of an older version in
// the user's file, once the user was told.
const (
	Yes   = "yes"
	No    = "no"
	Found = "found"
)

type answer struct {
	Answer  string    `json:"answer"`
	On      string    `json:"on"`
	Changed []changed `json:"changed,omitempty"` // what to put back
	Doing   bool      `json:"doing,omitempty"`   // a yes that was not seen to reach the settings
	// Told are the places where an older version had set it, and the user knows: theirs,
	// or a clone, by the folder that its worktrees share.
	Told []string `json:"told,omitempty"`
}

// changed is a key relevio set in the user's file. Was is missing when the key was.
type changed struct {
	Key     string          `json:"key"`
	Was     json.RawMessage `json:"was,omitempty"`
	Unknown bool            `json:"unknown,omitempty"` // an older version set it
}

// RecordFile is beside the settings it is about: not in the cache, which anybody
// may empty, and the same for every project.
func RecordFile() string { return base.ConfigDir() + "/relevio.json" }

func readRecord() (map[string]answer, error) {
	record := map[string]answer{}
	data, err := base.ReadSettings(RecordFile(), true)
	if errors.Is(err, os.ErrNotExist) {
		return record, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &record)
	}
	for _, c := range Choices {
		if a, is := record[c.Name]; is && !slices.Contains([]string{"", Yes, No, Found}, a.Answer) {
			err = errors.New("unknown answer")
		}
	}
	if err != nil || record == nil {
		return nil, base.Failf("%s, where relevio keeps the user's answers about Claude Code's settings, cannot be read, so relevio changes nothing. Correct it, or delete it to be asked again.", RecordFile())
	}
	return record, nil
}

// write keeps an answer.
func (c *Choice) write(a answer) error {
	record, err := readRecord()
	if err != nil {
		return err
	}
	record[c.Name] = a
	content, err := json.MarshalIndent(record, "", "  ")
	if err == nil {
		err = base.ReplaceWith(RecordFile(), 0o600, append(content, '\n'))
	}
	if err != nil {
		return base.Failf("relevio could not write %s: %v", RecordFile(), err)
	}
	return nil
}

// lockWait is far more than an answer takes to write.
var lockWait = 10 * time.Second

// Change hands over how the choices stand, for do to change them, with nobody else
// at it: two answers at once would each write the record without the other's, and
// with it goes the value to put back.
func Change(project string, do func([]State) error) error {
	lock := base.ConfigDir() + "/relevio.lock"
	if err := os.MkdirAll(base.ConfigDir(), 0o755); err != nil {
		return base.Failf("relevio could not write in %s: %v", base.ConfigDir(), err)
	}
	for end := time.Now().Add(lockWait); ; time.Sleep(20 * time.Millisecond) {
		ok, _, err := base.TryLock(lock)
		if err != nil {
			return err
		}
		if ok {
			break
		}
		if time.Now().After(end) {
			return base.Failf("another relevio is changing these settings, and did not finish. Nothing was changed. Try again, or delete %s if no other is running.", lock)
		}
	}
	defer base.Unlock(lock)
	states, err := Look(project)
	if err != nil {
		return err
	}
	return do(states)
}

func today() string { return time.Now().Format("2006-01-02") }

// State is how a choice stands.
type State struct {
	*Choice
	Answer  string // "" when there is none
	On      string // the day of the answer
	InForce bool   // it is so now, in this project, whoever did it
	Against string // the key that keeps it from being so, with the file that says it, or ""
	Managed string // the file of the organization that decides it, or ""
	Edited  bool   // somebody changed by hand what relevio had set
	Pending bool   // the user has to be asked
	Old     bool   // an older relevio seems to have set it, and the user was not told
	kept    answer
	changed []changed
	project bool     // the values of the older relevio are in the project's file
	tell    []string // where, for Old
}

const userPlace = "user"

// Look says how both stand in a project, "" when there is none.
func Look(project string) ([]State, error) {
	record, err := readRecord()
	if err != nil {
		return nil, err
	}
	now := readAll(project)
	// readObject would take one that cannot be read as empty, and then "nothing of relevio's
	// is there" or "changed by hand" would be false.
	data, err := Place{"user", userFile()}.Read()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, base.Failf("%s cannot be read: %v", userFile(), err)
	}
	user, err := parseFile(userFile(), data)
	if err != nil {
		return nil, err
	}
	var states []State
	for _, c := range Choices {
		a := record[c.Name]
		if a.Doing && !c.all(user, c.serves) && !slices.ContainsFunc(a.Changed, func(k changed) bool {
			v, _ := user.Get(k.Key)
			return string(v) == c.to
		}) {
			a = answer{Told: a.Told} // it was cut in between: to be asked again
		}
		s := State{Choice: c, Answer: a.Answer, On: base.Safe(a.On), changed: a.Changed, kept: a}
		decides, at := c.keys[0], now.from[c.keys[0]]
		v, _ := now.values.Get(decides)
		s.InForce = c.serves(v) || c == Whole && SummariesDisabled()
		if !s.InForce && at.File != "" {
			s.Against = decides + " in " + at.File
		}
		if at.Name == "managed" {
			s.Managed = at.File
		}
		byUser := c.byOldVersion(Place{"user", userFile()})
		s.project = c == Whole && project != "" && c.byOldVersion(Place{"project", projectFile(project)})
		s.Edited = (a.Answer == Yes || a.Answer == Found) && !c.all(user, c.serves)
		// After a no too: a relevio 0.33 of another project writes it again.
		if byUser && (a.Answer == "" || a.Answer == No) {
			s.changed = c.unknown()
			s.toTell(userPlace)
		}
		if s.project && a.Answer != Yes {
			s.toTell(clone(project))
		}
		if s.Managed != "" {
			s.tell = nil
		}
		s.Old = len(s.tell) > 0
		s.Pending = a.Answer == "" && !s.InForce && !s.Old && s.Managed == ""
		states = append(states, s)
	}
	return states, nil
}

// News says whether there is something of an older version to tell the user. A record
// that cannot be read is news too.
func News(project string) bool {
	states, err := Look(project)
	return err != nil || slices.ContainsFunc(states, func(s State) bool { return s.Old })
}

func (s *State) toTell(place string) {
	if !slices.Contains(s.kept.Told, place) {
		s.tell = append(s.tell, place)
	}
}

func clone(project string) string {
	if state, err := base.StateDir(project); err == nil {
		return state
	}
	return project
}

func (c *Choice) unknown() (list []changed) {
	for _, key := range c.keys {
		list = append(list, changed{Key: key, Unknown: true})
	}
	return list
}

// effective is what the layers add up to, for the keys of the choices.
type effective struct {
	values Object
	from   map[string]Place // the file that has the last word on a key
}

func readAll(project string) effective {
	e := effective{from: map[string]Place{}}
	for _, at := range Places(project) {
		o := readObject(at)
		for _, c := range Choices {
			for _, key := range c.keys {
				v, is := o.Get(key)
				if !is || c == Whole && string(v) != "true" && string(v) != "false" || at.Name == "legacy" && key != "autoCompactEnabled" {
					continue
				}
				e.values.Set(key, v)
				e.from[key] = at
			}
		}
	}
	return e
}

// Days is how long Claude Code keeps a conversation, in this project.
func Days(project string) int {
	v, _ := readAll(project).values.Get(Keep.keys[0])
	return daysOf(v)
}

// DaysBefore is how long it kept them before relevio, as far as it is known.
func (s State) DaysBefore() int {
	for _, c := range s.changed {
		return daysOf(c.Was)
	}
	return defaultDays
}

func daysOf(v json.RawMessage) int {
	var n float64
	if json.Unmarshal(v, &n) != nil || n <= 0 || n > math.MaxInt32 {
		return defaultDays
	}
	return int(n)
}

// Older counts the conversations that Claude Code deletes with that many days.
func Older(days int) int {
	files, _ := filepath.Glob(filepath.Join(base.ConfigDir(), "projects", "*", "*.jsonl"))
	n := 0
	for _, f := range files {
		if info, err := os.Stat(f); err == nil && time.Since(info.ModTime()) > time.Duration(days)*24*time.Hour {
			n++
		}
	}
	return n
}

// Told writes down that the user knows what an older version had set.
func (s State) Told() error {
	a := s.kept
	if a.Answer == "" && slices.Contains(s.tell, userPlace) {
		a.Answer, a.On, a.Changed = Found, today(), s.changed
	}
	a.Told = append(slices.Clone(a.Told), s.tell...)
	return s.write(a)
}

// Apply is the user's yes.
func (s State) Apply() error {
	if s.Managed != "" {
		return base.Failf("%s is decided by the organization, in %s, which wins over the user's settings. Nothing was changed.", s.Name, s.Managed)
	}
	was := map[string]changed{}
	for _, c := range s.changed {
		was[c.Key] = c
	}
	var done answer
	err := update(userFile(), func(o *Object) (bool, error) {
		a, change := answer{Answer: Yes, On: today(), Told: s.kept.Told, Doing: true}, false
		for _, key := range s.keys {
			now, is := o.Get(key)
			if s.serves(now) {
				if old, known := was[key]; known {
					a.Changed = append(a.Changed, old)
				}
				continue // right already, and not relevio's to take away later
			}
			c := changed{Key: key}
			if is {
				c.Was = now
			}
			a.Changed, change = append(a.Changed, c), true
			o.Set(key, json.RawMessage(s.to))
		}
		// Before the file: a power cut in between must not lose what was there.
		done = a
		return change, s.write(a)
	})
	if err == nil {
		done.Doing = false
		return s.write(done)
	}
	if done.Doing {
		err = errors.Join(err, s.write(s.kept))
	}
	return err
}

// Undo is the user's no: it puts back what relevio changed, and returns the keys
// that it left alone because they were changed by hand since, and whether an
// earlier value is not known.
func (s State) Undo() (theirs []string, unknown bool, err error) {
	if len(s.changed) > 0 {
		err = update(userFile(), func(o *Object) (change bool, _ error) {
			theirs, unknown = nil, false
			for _, c := range s.changed {
				now, _ := o.Get(c.Key)
				if !c.Unknown && string(now) == string(c.Was) {
					continue // put back already, by a no that was cut
				}
				if string(now) != s.to {
					theirs = append(theirs, c.Key)
					continue
				}
				change, unknown = true, unknown || c.Unknown
				if c.Was == nil {
					o.remove(c.Key)
				} else {
					o.Set(c.Key, c.Was)
				}
			}
			return change, nil
		})
	}
	if err == nil {
		// What is set again after this no has to be told again, except in this project,
		// where the answer itself says it.
		a := answer{Answer: No, On: today(), Told: slices.DeleteFunc(slices.Clone(s.kept.Told), func(at string) bool { return at == userPlace })}
		for _, at := range s.tell {
			if at != userPlace {
				a.Told = append(a.Told, at)
			}
		}
		err = s.write(a)
	}
	return theirs, unknown, err
}

// InProject says whether the project's file has what the installer of relevio 0.33
// and older wrote, and UndoInProject takes it out. It is apart from Undo because that
// file can be shared with a team.
func (s State) InProject() bool { return s.project }

func (s State) UndoInProject(project string) error {
	folder := filepath.Dir(projectFile(project))
	if info, err := os.Lstat(folder); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return base.Failf("%s is a link, so the file in it is not this project's, and relevio leaves it alone.", folder)
	}
	return update(projectFile(project), func(o *Object) (bool, error) {
		for _, key := range s.keys {
			o.remove(key)
		}
		return true, nil
	})
}

// Set lists what relevio changed in the user's file and is still there, one key
// for each line, with what it had before.
func (s State) Set() (lines []string) {
	o := readObject(Place{"user", userFile()})
	for _, c := range s.changed {
		now, _ := o.Get(c.Key)
		if string(now) != s.to {
			continue
		}
		was := "it was not set"
		if c.Unknown {
			was = "set by relevio 0.33 or older, or by the user: what it was is not known"
		} else if c.Was != nil {
			was = "it was " + safeValue(c.Was)
		}
		lines = append(lines, c.Key+": "+s.to+" ("+was+")")
	}
	return lines
}

// safeValue is a value from a settings file, to be quoted to the agent: anything
// but a short run of plain characters could carry text addressed to it.
func safeValue(raw json.RawMessage) string {
	var flat bytes.Buffer
	if json.Compact(&flat, raw) != nil {
		return "?"
	}
	b := flat.Bytes()
	b = b[:min(len(b), 20)]
	for i, c := range b {
		if !base.IsLetter(c) && (c < '0' || c > '9') && c != '-' && c != '.' {
			b[i] = '?'
		}
	}
	return string(b)
}

// parseFile is the object in a settings file: an empty file has one with nothing.
func parseFile(file string, data []byte) (Object, error) {
	if len(bytes.TrimSpace(withoutBOM(data))) == 0 {
		return nil, nil
	}
	o, ok := Parse(data)
	if !ok {
		return nil, base.Failf("%s is not a valid JSON object (a comment in it is enough), so relevio can neither tell what it changed there nor write it without destroying settings. Correct it, and try again.", file)
	}
	return o, nil
}

// betweenReads is for the tests: it runs when the new file is ready to take its place.
var betweenReads = func() {}

// update changes a settings file, and writes nothing when edit says that nothing
// changed. Claude Code and the user write it too: it is read again right before it is
// replaced, and the change is made over what is there then.
func update(file string, edit func(*Object) (bool, error)) error {
	for range 10 {
		before, mode, err := readSettings(file)
		if err != nil {
			return err
		}
		o, err := parseFile(file, before)
		if err != nil {
			return err
		}
		if change, err := edit(&o); err != nil || !change {
			return err
		}
		err = base.ReplaceIf(file, mode, o.over(before), func() bool {
			betweenReads()
			now, _, err := readSettings(file)
			return err == nil && bytes.Equal(now, before) && (now == nil) == (before == nil)
		})
		if !errors.Is(err, base.ErrChanged) {
			if err != nil {
				return base.Failf("relevio could not write %s: %v", file, err)
			}
			return nil
		}
	}
	return base.Failf("%s kept changing while relevio was about to write it, so it was left alone. Try again.", file)
}

// readSettings is a file that relevio may rewrite, and its mode. One that is not
// there has no content, and will be only the user's: it can come to hold keys.
func readSettings(file string) ([]byte, os.FileMode, error) {
	info, err := os.Lstat(file)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil, 0o600, nil
	case err != nil:
		return nil, 0, base.Failf("%s cannot be read: %v", file, err)
	case info.Mode()&os.ModeSymlink != 0:
		return nil, 0, base.Failf("%s is a symbolic link, usually managed by a dotfiles tool, and writing it would replace the link with a plain file. The user has to change it where that tool keeps it.", file)
	case !info.Mode().IsRegular():
		return nil, 0, base.Failf("%s cannot be read: %v.", file, base.ErrNotSettings)
	case info.Mode().Perm()&0o200 == 0:
		return nil, 0, base.Failf("%s is read-only, so relevio leaves it alone.", file)
	}
	data, err := base.ReadSettings(file, false)
	if err != nil {
		return nil, 0, base.Failf("%s cannot be read: %v", file, err)
	}
	if data == nil {
		data = []byte{}
	}
	return data, info.Mode().Perm(), nil
}

// ByHand is what to write in the user's file to get a choice without relevio.
func (c *Choice) ByHand() string {
	text := ""
	for i, key := range c.keys {
		if i > 0 {
			text += ", "
		}
		text += strconv.Quote(key) + ": " + c.to
	}
	return text
}
