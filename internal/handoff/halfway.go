package handoff

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
	"github.com/compota334/relevio/internal/machine"
)

const (
	halfMax      = 3
	tailBytes    = 256 << 10
	changesTimed = 500
)

// halfway is a session that stopped before handing off.
type halfway struct {
	id, transcript, folder, branch, end string
	commits, files                      int
	restarted                           bool // the computer, after it stopped
	open                                bool // its window still is, and an API error cut its last answer
}

// stopped names the sessions a dropped connection or a closed laptop ended. Their
// conversation still holds everything, and one command reopens it. Only when all
// of this holds, so that a session that merely talked, or whose work already
// landed, is never brought up:
//   - it left work behind: commits not on main, or files not committed, made
//     while it was running, on its branch or in its folder;
//   - no handoff of this machine or of the main branch names it, and none was written on its branch after it stopped;
//   - its conversation is still on this machine, and nobody has it open, or an API error
//     cut its last answer and nobody wrote in it since;
//   - the user did not dismiss it.
func (o *opening) stopped() ([]string, error) {
	records, err := os.ReadDir(filepath.Join(o.state, "sessions"))
	if err != nil {
		return nil, nil // no session was ever recorded here
	}
	claude := base.ConfigDir()
	live, me := o.openNow(), os.Getenv("CLAUDE_CODE_SESSION_ID")
	talks := transcripts(claude)
	times := map[string][]int64{} // of the uncommitted files, per folder
	var found []halfway
	o.cut = map[string]bool{}
	for _, entry := range records {
		id := entry.Name()
		if talks[id] == "" || id == me || !entry.Type().IsRegular() || !sessionID.MatchString(id) {
			continue
		}
		if _, err := os.Lstat(filepath.Join(o.state, "dismissed", id)); err == nil {
			continue
		}
		if live[id] && !cutByError(talks[id]) {
			continue
		}
		h, err := o.leftBehind(id, talks[id], times)
		if err != nil {
			return nil, err
		}
		if h != nil {
			h.open = live[id]
			found = append(found, *h)
		}
	}
	slices.SortFunc(found, func(a, b halfway) int { return strings.Compare(b.end+"\t"+b.id, a.end+"\t"+a.id) })
	var lines []string
	add := func(format string, a ...any) { lines = append(lines, fmt.Sprintf(format, a...)) }
	for _, h := range found[:min(halfMax, len(found))] {
		date, _, _ := strings.Cut(h.end, "T")
		add("  a session stopped without handing off, last active %s on %s, leaving %d commit(s) not on the main branch and %d uncommitted file(s)",
			date, base.Safe(h.branch), h.commits, h.files)
		if name := nameLine(h.transcript); name != "" {
			add("%s", name)
		}
		from := ""
		if h.folder != "" {
			from = ", from " + base.Safe(h.folder)
		}
		if h.open {
			o.cut[h.id] = true
			add("    its window is still open, and its last answer was cut by an error (the network, a usage limit): to go on, the user writes in that window, and if it works alone its own clock may wake it: do not take its work over without asking. Session %s", h.id)
		} else {
			add("    to go on where it stopped%s: claude --resume %s", from, h.id)
		}
		if h.restarted {
			add("    the computer restarted after that: what it had running is gone")
		}
		add("    if the user does not want it back: bash \"%s/relevio-open.sh\" --dismiss %s", base.ScriptsDir(), h.id)
	}
	if more := len(found) - halfMax; more > 0 {
		add("  ... and %d more sessions like these, older", more)
	}
	return lines, nil
}

// leftBehind is nil when there is nothing to go back for.
func (o *opening) leftBehind(id, transcript string, times map[string][]int64) (*halfway, error) {
	content, err := os.ReadFile(filepath.Join(o.state, "sessions", id))
	if err != nil {
		return nil, nil
	}
	start, _, _, ok := startRecord(string(content))
	if !ok {
		return nil, nil
	}
	h := &halfway{id: id, transcript: transcript}
	// From what it wrote: a file's date also changes when a backup touches it. Its
	// end is enough, unless one huge line fills it.
	read := func(b []byte) bool {
		h.end, h.branch, h.folder = lastTime(b), lastField(b, "gitBranch"), lastField(b, "cwd")
		return h.end != "" && h.branch != "" && h.folder != ""
	}
	tail, err := tailOf(transcript)
	if err != nil {
		return nil, nil
	}
	if !read(tail) {
		if whole, err := os.ReadFile(transcript); err == nil {
			read(whole)
		}
	}
	ended, err := time.Parse("2006-01-02T15:04:05", h.end)
	// Nothing stopped in the future: that date is not the host's.
	if err != nil || h.branch == "" || ended.After(time.Now().Add(day)) {
		return nil, nil
	}
	until := ended.Unix()
	h.restarted = machine.RestartedSince(ended)
	during := func(at int64) bool { return at >= start && at <= until }

	me := o.config["user.email"]
	if tipID := o.ids[localRefs+h.branch]; o.main != "" && me != "" && tipID != "" {
		if err := o.loadUnmerged([]tip{{name: localRefs + h.branch, id: tipID}}); err != nil {
			return nil, err
		}
		if err := o.objects.load(o.commits[tipID]); err != nil {
			return nil, err
		}
		for _, commit := range o.commits[tipID] {
			got, _ := o.objects.get(commit)
			if by := got.signed("committer"); by.email == me && during(by.at) {
				h.commits++
			}
		}
	}
	// Only the folders of this repository: it may have ended somewhere else.
	h.folder = o.checkoutOf(h.folder)
	if h.folder != "" {
		if _, known := times[h.folder]; !known {
			times[h.folder] = changeTimes(h.folder, o.dirty[h.folder])
		}
		for _, at := range times[h.folder] {
			if during(at) {
				h.files++
			}
		}
	}
	if h.commits+h.files == 0 {
		return nil, nil
	}
	// A handoff that names it, or one written later on its branch, took over.
	for _, prefix := range []string{localRefs, remoteRefs} {
		tipID := o.ids[prefix+h.branch]
		if tipID == "" {
			continue
		}
		args := []string{"--format=%ct", tipID}
		if o.mainID != "" {
			args = append(args, "^"+o.mainID)
		}
		out, err := log(o.top, append(args, "--", folder+"/")...)
		if err != nil {
			return nil, base.Failf("git could not read the handoffs of %s: %v", base.Safe(h.branch), err)
		}
		for _, field := range base.Words(out) {
			if at, _ := strconv.ParseInt(field, 10, 64); at > until {
				return nil, nil
			}
		}
	}
	closing, err := o.closing(id)
	if err != nil || closing.vouched != "" {
		return nil, err
	}
	return h, nil
}

// checkoutOf is the folder of this repository that holds dir, or "". Most
// sessions ran in the same few folders, so git is asked once for each.
func (o *opening) checkoutOf(dir string) string {
	if dir == "" || !isDir(dir) {
		return ""
	}
	top, known := o.tops[dir]
	if !known {
		var err error
		top, err = base.Git(dir, "rev-parse", "--show-toplevel")
		if err != nil || !slices.ContainsFunc(o.folders, func(f checkout) bool { return f.path == top }) {
			top = ""
		}
		o.tops[dir] = top
	}
	return top
}

// changeTimes is when each uncommitted file of a folder last changed.
func changeTimes(dir string, list []change) []int64 {
	var times []int64
	for _, c := range list[:min(len(list), changesTimed)] {
		if info, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(c.path))); err == nil {
			times = append(times, info.ModTime().Unix())
		}
	}
	return times
}

// openSessions: Claude Code keeps one file per open conversation, named by its
// process id. A file whose process is gone is left over from a crash. The file also
// lists the names the window had, each with the session of that time: only the field
// of the file itself says which conversation is open now.
func openSessions(claude string) map[string]bool {
	live := map[string]bool{os.Getenv("CLAUDE_CODE_SESSION_ID"): true}
	files, _ := os.ReadDir(filepath.Join(claude, "sessions"))
	for _, f := range files {
		name, is := strings.CutSuffix(f.Name(), ".json")
		pid, err := strconv.Atoi(name)
		if !is || err != nil || !base.Alive(pid) {
			continue
		}
		var open struct {
			ID string `json:"sessionId"`
		}
		content, err := os.ReadFile(filepath.Join(claude, "sessions", f.Name()))
		if err == nil && json.Unmarshal(content, &open) == nil {
			live[open.ID] = true
		}
	}
	return live
}

// transcripts are the conversations on this machine, by session id.
func transcripts(claude string) map[string]string {
	found := map[string]string{}
	projects, _ := os.ReadDir(filepath.Join(claude, "projects"))
	for _, p := range projects {
		dir := filepath.Join(claude, "projects", p.Name())
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			if id, is := strings.CutSuffix(f.Name(), ".jsonl"); is && !f.IsDir() {
				found[id] = filepath.Join(dir, f.Name())
			}
		}
	}
	return found
}

// cutByError says whether the last thing in a conversation is an API error in place of
// the agent's answer: the host gave up, and nothing goes on until somebody writes. Not
// when the request itself was refused, as for a full window: writing again changes nothing.
func cutByError(transcript string) (cut bool) {
	_ = base.FromTheEnd(transcript, func(line []byte) bool {
		var entry struct {
			Type     string `json:"type"`
			APIError bool   `json:"isApiErrorMessage"`
			Kind     string `json:"error"`
		}
		if json.Unmarshal(line, &entry) != nil || entry.Type != "assistant" && entry.Type != "user" {
			return false // what the host keeps for itself, or a line cut in two
		}
		cut = entry.APIError && entry.Kind != "invalid_request"
		return true
	})
	return cut
}

func tailOf(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.Size() > tailBytes {
		if _, err := f.Seek(-tailBytes, io.SeekEnd); err != nil {
			return nil, err
		}
	}
	return io.ReadAll(f)
}

// nameOf is the newest name a conversation had: the user's own, or the one the
// app gave it.
func nameOf(transcript string) string {
	// Claude Code writes the user's name again and again: its end is enough, and a
	// conversation can take tens of MB.
	if tail, err := tailOf(transcript); err == nil {
		if name := lastField(tail, "customTitle"); name != "" {
			return name
		}
	}
	content, _ := os.ReadFile(transcript)
	if name := lastField(content, "customTitle"); name != "" {
		return name
	}
	return lastField(content, "aiTitle")
}

// nameLine shows that name as the text of somebody, or "" when there is none.
func nameLine(transcript string) string {
	name := nameOf(transcript)
	if name == "" {
		return ""
	}
	return strings.TrimSuffix(base.Quoted("its name: "+name), "\n")
}

var (
	timeValue = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}`)
	jsonValue = regexp.MustCompile(`^(?:[^"\\\n]|\\.)*"`)
)

// lastMatch is the last value of a field that has the expected form. A transcript
// is JSON lines, and a mention inside a message has its quotes escaped; but a tool
// can return real JSON with a field of the same name, so what comes out is
// somebody's text, to be checked or marked before it is printed.
func lastMatch(content []byte, field string, form *regexp.Regexp) string {
	key := []byte(`"` + field + `":"`)
	for {
		i := bytes.LastIndex(content, key)
		if i < 0 {
			return ""
		}
		if value := form.Find(content[i+len(key):]); value != nil {
			return string(value)
		}
		content = content[:i]
	}
}

func lastTime(content []byte) string { return lastMatch(content, "timestamp", timeValue) }

// lastField undoes the escapes: a Windows folder is written with two backslashes.
func lastField(content []byte, field string) string {
	value := lastMatch(content, field, jsonValue)
	if value == "" {
		return ""
	}
	var plain string
	if json.Unmarshal([]byte(`"`+value), &plain) != nil {
		return strings.TrimSuffix(value, `"`)
	}
	return strings.ReplaceAll(plain, "\n", " ")
}
