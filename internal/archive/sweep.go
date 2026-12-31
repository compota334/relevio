package archive

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// runState is what an archiving run has done so far.
type runState struct {
	scope                               string // "" when no run is on
	archived, skipped, deferred, failed int
	lastError                           string
	seen, total                         int // for the progress of a backfill
}

func (r runState) counts() string {
	return fmt.Sprintf("archived %d skipped %d deferred %d failed %d", r.archived, r.skipped, r.deferred, r.failed)
}

func (a *archive) writeStatus(state, message string) error {
	content := fmt.Appendf(nil, "state %s\nat %d\npid %d\nscope %s\ncounts %s\nmessage %s\n",
		state, time.Now().Unix(), os.Getpid(), field(a.run.scope), a.run.counts(), statusLine(message))
	// Until this run ends well, the failure of the one before still stands: whoever
	// looked in the meantime saw a healthy archive.
	if since, why := a.lastFailure(); state == "running" && since != "" {
		content = fmt.Appendf(content, "failing %s\nfailure %s\n", since, statusLine(why))
	}
	return writeFile(a.home+"/status", content)
}

// lastFailure is when the last finished run failed and why, or "" when it did not.
func (a *archive) lastFailure() (since, why string) {
	if a.statusField("state") == "fail" {
		return a.statusField("at"), a.statusField("message")
	}
	return a.statusField("failing"), a.statusField("failure")
}

func (a *archive) statusField(name string) string { return lineValue(a.home+"/status", name+" ") }

// beginRun is the shared entry of every archiving run. ok is false when there is
// nothing to do: archiving is off or not set up (the notice says so), or another
// run holds the lock.
func (a *archive) beginRun(scope string, wait bool) (ok bool, err error) {
	if err := a.checkWritable(); err != nil {
		return false, err
	}
	// While a pull is not finished, the key list is the copy's, not yet proven
	// to be the user's own.
	if a.isOff() || !a.isSetUp() || a.pulling() {
		return false, nil
	}
	a.run = runState{scope: scope}
	if err := a.checkFormat(); err != nil {
		return false, err
	}
	if err := a.takeLock(wait); errors.Is(err, errBusy) {
		// The status belongs to the run that has the lock: only the log is told.
		a.log("run %s: another run holds the lock, nothing done", scope)
		a.run.scope = ""
		return false, nil
	} else if err != nil {
		return false, err
	}
	if err := a.writeStatus("running", ""); err != nil {
		return false, err
	}
	a.loadForgotten()
	return true, a.loadIndex()
}

func (a *archive) endRun() error {
	state, message := "ok", ""
	if a.run.failed > 0 {
		state, message = "fail", fmt.Sprintf("%d session(s) failed: %s", a.run.failed, a.run.lastError)
	}
	err := a.writeStatus(state, message)
	a.log("run %s: %s", a.run.scope, a.run.counts())
	a.capLog()
	a.run.scope = ""
	return err
}

// endInterrupted leaves the status of a run that stops before its end saying so,
// for the next session start to speak for it.
func (a *archive) endInterrupted(err error) {
	if a.run.scope == "" || !isDir(a.home) {
		return
	}
	code, why := 2, ""
	var e exit
	if errors.As(err, &e) {
		code = int(e)
	} else if err != nil {
		why = ": " + err.Error()
	}
	_ = a.writeStatus("fail", fmt.Sprintf("the run stopped early (exit %d)%s; details in %s/log", code, why, a.home))
	a.log("run %s stopped early, exit %d%s", a.run.scope, code, why)
	a.capLog()
	a.run.scope = ""
}

// --- the folders ---

// folders are the project folders, by name.
func (a *archive) folders() []string {
	entries, _ := os.ReadDir(a.projects)
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}

// repoFolders are the ones whose sessions ran in a repository, in one of its
// worktrees, or below them.
func (a *archive) repoFolders(dir string) ([]string, error) {
	var roots []string
	list, err := base.Git(dir, "worktree", "list", "--porcelain")
	for line := range strings.Lines(list) {
		if root, ok := strings.CutPrefix(strings.TrimRight(line, "\r\n"), "worktree "); ok && err == nil {
			roots = append(roots, root)
		}
	}
	if len(roots) == 0 {
		return nil, base.Failf("%s is not inside a git repository.", base.Safe(dir))
	}
	cwds := map[string]string{}
	cache, _ := os.ReadFile(a.home + "/folders.tsv")
	for line := range strings.Lines(string(cache)) {
		if f := strings.Split(strings.TrimSuffix(line, "\n"), "\t"); len(f) >= 2 {
			cwds[f[0]] = f[1]
		}
	}
	var names []string
	for _, name := range a.folders() {
		cwd, err := a.folderCwd(name, cwds)
		if err != nil {
			return nil, err
		}
		if cwd != "" && slices.ContainsFunc(roots, func(root string) bool { return under(cwd, root) }) {
			names = append(names, name)
		}
	}
	return names, nil
}

// folderCwd is the folder a project folder stands for. Claude Code names it by an
// encoding that loses characters, and hashes long paths, so it is read from a
// transcript inside, once ever, and kept in folders.tsv.
func (a *archive) folderCwd(name string, known map[string]string) (string, error) {
	if cwd, ok := known[name]; ok {
		return cwd, nil
	}
	cwd := ""
	for _, s := range a.transcripts(name) {
		if cwd = firstCwd(a.projects + "/" + name + "/" + s.id + ".jsonl"); cwd != "" {
			break
		}
	}
	if cwd == "" {
		a.log("folder %s: no readable cwd, skipped", name)
		return "", nil
	}
	cwd = field(cwd)
	f, err := os.OpenFile(a.home+"/folders.tsv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "%s\t%s\t%d\n", field(name), cwd, time.Now().Unix())
	return cwd, err
}

// session is a transcript found in a project folder.
type session struct {
	id           string
	bytes, mtime int64
	recent       bool // something of it was written a moment ago
}

// transcripts are the sessions directly in a project folder, by id. Nothing else
// there is one: memory/, sessions-index.json, copies set aside, links.
func (a *archive) transcripts(folder string) []session {
	entries, _ := os.ReadDir(a.projects + "/" + folder)
	var all []session
	for _, e := range entries {
		id, is := strings.CutSuffix(e.Name(), ".jsonl")
		if !is || !sessionID().MatchString(id) || !e.Type().IsRegular() {
			continue
		}
		if info, err := e.Info(); err == nil {
			all = append(all, session{id: id, bytes: info.Size(), mtime: info.ModTime().Unix()})
		}
	}
	return all
}

// markRecent finds the sessions with any file written within the quiet time.
func (a *archive) markRecent(folder string, all []session) error {
	if a.knobs.quiet <= 0 {
		return nil
	}
	recent := map[string]bool{}
	root := a.projects + "/" + folder
	err := filesUnder(root, func(p string, info fs.FileInfo) error {
		if time.Since(info.ModTime()) < a.knobs.quiet {
			name, _, _ := strings.Cut(strings.TrimPrefix(p, base.Slash(root)+"/"), "/")
			recent[strings.TrimSuffix(name, ".jsonl")] = true
		}
		return nil
	})
	for i := range all {
		all[i].recent = recent[all[i].id]
	}
	return err
}

// archiveFolders archives what is new in each folder, as many sessions at a time
// as there are workers. The first error of the archive itself stops them all.
func (a *archive) archiveFolders(names []string) error {
	type job struct {
		folder string
		session
	}
	jobs := make(chan job)
	var failed error // under records, as the rest of what they share
	stopped := func() bool { a.records.Lock(); defer a.records.Unlock(); return failed != nil }
	var working sync.WaitGroup
	for range max(1, a.workers) {
		working.Go(func() {
			for j := range jobs {
				a.records.Lock()
				if failed == nil {
					failed = a.archiveSession(j.folder, j.session)
				}
				a.run.seen++
				if failed == nil && a.run.total > 0 && a.run.seen%25 == 0 {
					a.say("  %d of %d (%s)", a.run.seen, a.run.total, a.run.counts())
				}
				a.records.Unlock()
			}
		})
	}
	var unread error
	for _, name := range names {
		if stopped() {
			break
		}
		all := a.transcripts(name)
		if err := a.markRecent(name, all); err != nil {
			unread = base.Failf("the folder %s cannot be read: %v", base.Safe(name), err)
			break
		}
		for _, s := range all {
			jobs <- job{name, s}
		}
	}
	close(jobs)
	working.Wait()
	if failed != nil {
		return failed
	}
	return unread
}

// apart does the slow part of a session, which is reading and encrypting it, with
// the records free for the other workers.
func (a *archive) apart(work func()) {
	a.records.Unlock()
	defer a.records.Lock()
	work()
}

// --- one session ---

// archiveSession archives a session if it changed, and counts what happened. Its
// error is of the archive itself: one session that fails does not stop the rest.
// Called with the records held.
func (a *archive) archiveSession(folder string, s session) error {
	key, file := folder+"/"+s.id, a.projects+"/"+folder+"/"+s.id+".jsonl"
	if a.forgot[s.id] {
		a.run.skipped++
		return nil
	}
	have, known := a.rows[key]
	// Deleted on purpose in the desktop app: not archived. A copy that is already
	// here is kept, and marked; only `forget` removes one.
	if deletedInClaude(a.projects + "/" + folder + "/" + s.id + ".desktop-released.json") {
		a.run.skipped++
		if known && have[colState] == "active" {
			a.log("%s: deleted in Claude, archived copy kept", s.id)
			return a.editIndex(key, func(r row) (row, bool) { r[colState] = "deleted-in-claude"; return r, true }, nil)
		}
		return nil
	}
	if !isFile(file) {
		a.run.skipped++
		return nil
	}
	if s.recent {
		a.run.deferred++
		return nil
	}
	if known {
		bytes := number(have[colBytes])
		if s.bytes == bytes && strconv.FormatInt(s.mtime, 10) == have[colMtime] {
			a.run.skipped++
			return nil
		}
		same := false
		a.apart(func() { same = s.bytes >= bytes && prefixHash(file, bytes) == have[colSha] })
		if same && s.bytes == bytes {
			a.run.skipped++
			return a.editIndex(key, func(r row) (row, bool) { r[colMtime] = strconv.FormatInt(s.mtime, 10); return r, true }, nil)
		}
		// One that only grew replaces its bundle. Anything else is another text,
		// or lost files: the previous bundle is kept.
		now, err := a.snapshot(folder, s.id)
		if err != nil {
			a.sessionFailed(s.id, err)
			return nil
		}
		if files, _ := strconv.Atoi(have[colFiles]); !same || now.files+1 < files {
			if err := a.supersede(folder, s.id); err != nil {
				return err
			}
		}
	}
	return a.build(folder, s.id)
}

func deletedInClaude(file string) bool {
	var mark struct{ Reason string }
	content, err := os.ReadFile(file)
	return err == nil && json.Unmarshal(content, &mark) == nil && mark.Reason == "delete"
}

// supersede makes the current bundle an older generation, kept for good.
func (a *archive) supersede(folder, id string) error {
	dir := a.home + "/archive/" + folder + "/"
	if !isFile(dir + id + ".tgz.age") {
		// An index line that points at nothing would be a lie.
		a.log("%s: its archived bundle was missing; the index line is dropped and the session archived again", id)
		return a.editIndex(folder+"/"+id, drop, nil)
	}
	name, err := setAside(dir, id, id+".")
	if err != nil {
		return err
	}
	a.log("%s: rewritten in Claude, previous copy kept as %s", id, name)
	return a.editIndex(folder+"/"+id, func(r row) (row, bool) {
		r[colState], r[colBundle] = "superseded", name
		return r, true
	}, nil)
}

// setAside renames a session's bundle to one with the time in it, never over
// another: two in the same second would leave one.
func setAside(dir, id, start string) (string, error) {
	name := start + utcStamp() + ".tgz.age"
	for exists(dir + name) {
		time.Sleep(200 * time.Millisecond)
		name = start + utcStamp() + ".tgz.age"
	}
	return name, rename(dir+id+".tgz.age", dir+name)
}

func (a *archive) build(folder, id string) error {
	dir := a.home + "/archive/" + folder + "/"
	// A bundle with no index line (a crash between the two) is never overwritten.
	if _, known := a.rows[folder+"/"+id]; !known && isFile(dir+id+".tgz.age") {
		if _, err := setAside(dir, id, id+".orphan-"); err != nil {
			return err
		}
		a.log("%s: bundle without index line kept as an orphan generation", id)
	}
	var r row
	var err error
	a.apart(func() { r, err = a.writeBundle(folder, id) })
	if errors.Is(err, errChanging) {
		a.run.deferred++
		a.log("%s: %v", id, err)
		return nil
	}
	if err != nil {
		a.sessionFailed(id, err)
		return nil
	}
	a.run.archived++
	return a.editIndex(folder+"/"+id, drop, &r)
}

func (a *archive) sessionFailed(id string, err error) {
	a.run.failed++
	a.run.lastError = fmt.Sprintf("archiving session %s failed: %v", id, err)
	a.log("%s: %s", id, a.run.lastError)
}

// settle waits for a session that is closing to stop being written, and says
// whether it did within half a minute. If not, the next session start takes it.
func (a *archive) settle(folder, id string) bool {
	time.Sleep(3 * time.Second)
	for end := time.Now().Add(27 * time.Second); time.Now().Before(end); {
		before, err := a.snapshot(folder, id)
		if errors.Is(err, os.ErrNotExist) {
			return true // there is nothing to wait for
		}
		time.Sleep(2 * time.Second)
		if after, e := a.snapshot(folder, id); err == nil && e == nil && before == after {
			return true
		}
	}
	return false
}
