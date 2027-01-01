package handoff

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/base"
	"github.com/compota334/relevio/internal/welcome"
)

var sessionID = base.SessionID

// opening gathers what a session needs to know before it starts.
type opening struct {
	*repo
	out     *bufio.Writer
	notices []string
	local   []string // handoffs in this folder
	head    string   // commit checked out, "" when there is none yet
	changed []change
	folders []checkout
	// continued is the handoff this session goes on from, once it is known.
	continued choice
	dirty     map[string][]change // uncommitted files of each folder, by its path
	tops      map[string]string   // memo of checkoutOf
	project   *projectState       // nil when it keeps none
	resumes   []resume            // of every handoff, nil until asked for
	live      map[string]bool     // memo of openSessions
	talks     map[string]string   // memo of transcripts
	private   map[string][]string // memo of privateOf, nil until keepsPrivate looked
	ignores   bool                // what keepsPrivate found
	broken    map[string]bool     // folders already named because they could not be read
	cut       map[string]bool     // open sessions that stopped() showed, before alsoOpen
}

func (o *opening) line(format string, a ...any) { fmt.Fprintf(o.out, format+"\n", a...) }

func (o *opening) notice(format string, a ...any) {
	o.notices = append(o.notices, fmt.Sprintf(format, a...))
}

func (o *opening) showNotices() {
	if len(o.notices) == 0 {
		return
	}
	o.line("\nNOTICE")
	for _, n := range o.notices {
		o.line("  - %s", n)
	}
}

func runOpen(out *bufio.Writer, args []string) error {
	mainArg, offline, dismissed := "", false, ""
	var tidied []string
	tidy := false
	for ; len(args) > 0; args = args[1:] {
		switch args[0] {
		case "--main":
			if len(args) < 2 {
				return base.Failf("--main needs a ref")
			}
			mainArg, args = args[1], args[1:]
		case "--offline":
			offline = true
		case "--dismiss":
			if len(args) < 2 || args[1] == "" {
				return base.Failf("--dismiss needs a session id")
			}
			dismissed, args = args[1], args[1:]
		case "--tidy":
			tidy = true
		case "--tidied":
			if len(args) < 2 {
				return base.Failf("--tidied needs the ids of the sessions that were archived, or no")
			}
			tidied, args = args[1:], args[:1]
		case "-h", "--help":
			return errHelp
		default:
			return base.Failf("unknown argument: %s (usage: relevio-open.sh [--main <ref>] [--offline], --tidy, --tidied <id>...|no, or --dismiss <session-id>)", base.Printable(args[0]))
		}
	}
	r, err := openRepo()
	if err != nil {
		return err
	}
	defer r.close()
	if dismissed != "" {
		return r.dismiss(out, dismissed)
	}
	isNo := slices.Equal(tidied, []string{"no"})
	if tidied != nil && !isNo {
		return r.noteTidied(out, tidied, "archived")
	}
	offline = offline || isNo // it is about what an opening just showed
	o := &opening{repo: r, out: out, dirty: map[string][]change{}, tops: map[string]string{}}

	latest := make(chan string, 1)
	if !offline {
		go func() { latest <- publishedVersion() }()
		if r.hasRemote() && r.fetch() != nil {
			o.notice("the remote could not be read (no network, or no access), so everything here is what this machine already knew. Say so to the user.")
		}
	}
	if err := o.gather(mainArg); err != nil {
		return err
	}
	if isNo {
		return o.declineTidy(out)
	}
	if tidy {
		if err := o.listTidy(); err != nil {
			return err
		}
		o.showNotices()
		return nil
	}
	var why error
	if o.project, why = o.readState(); why != nil {
		o.notice("%v. The state of the project is not shown: tell the user.", why)
	}
	if o.project != nil && o.main != "" {
		// All the branches of this run in one go: each round reads main's history.
		if err := o.measure(append(o.project.branches(), o.branchNamesHere()...)); err != nil {
			return err
		}
	}
	if err := o.where(); err != nil {
		return err
	}
	if err := o.showState(o.project); err != nil {
		return err
	}
	if err := o.baton(); err != nil {
		return err
	}
	if err := o.unfinished(); err != nil {
		return err
	}
	if err := o.leftRunning(); err != nil {
		return err
	}
	if err := o.alsoOpen(); err != nil {
		return err
	}
	o.others()
	if err := o.fork(); err != nil {
		return err
	}
	if err := o.offerTidy(); err != nil { // an offer never costs the opening
		o.notice("relevio could not see which sessions are over: %v", err)
	}
	if !offline {
		if last := <-latest; last == "" {
			o.notice("could not check whether relevio %s is the latest version.", base.Version)
		} else if welcome.Older(base.Version, last) {
			o.notice("relevio %s is installed and %s is out. The user updates it as the INSTALL CHANNEL line of the session start says.", base.Version, last)
		}
	}
	o.showNotices()
	// Said here, not only in /kickoff: a session may open without it.
	o.line("\nNEXT\n  before the first edit, see who else is on those files: bash \"%s/relevio-trace.sh\" <file> [<file> ...]", base.ScriptsDir())
	if len(o.changed) > 0 {
		o.line("  leave the uncommitted files as they are: work alongside them, and never discard, stash or commit them")
	}
	return nil
}

// note is what the user answered about a session, in a file of its own inside .git.
func (r *repo) note(kind, id, content string) error {
	dir := filepath.Join(r.state, kind)
	err := os.MkdirAll(dir, 0o755)
	if err == nil {
		err = base.ReplaceWith(filepath.Join(dir, id), 0o644, []byte(content))
	}
	if err != nil {
		return base.Failf("the note could not be written: %v", err)
	}
	return nil
}

const dismissedFor = 60 * 24 * time.Hour

// dismiss leaves a note inside .git: that session is not named again.
func (r *repo) dismiss(out *bufio.Writer, id string) error {
	if !sessionID.MatchString(id) {
		return base.Failf("that is not a session id.")
	}
	if err := r.note("dismissed", id, ""); err != nil {
		return err
	}
	dir := filepath.Join(r.state, "dismissed")
	notes, _ := os.ReadDir(dir)
	for _, note := range notes {
		if info, err := note.Info(); err == nil && info.Mode().IsRegular() && time.Since(info.ModTime()) > dismissedFor {
			os.Remove(filepath.Join(dir, note.Name()))
		}
	}
	fmt.Fprintf(out, "relevio-open: session %s will not be named again.\n", id)
	return nil
}

// fetch never waits for a password or a dead connection: an opening that hangs is
// worse than one that says it works with what this machine already has.
func (r *repo) fetch() error {
	ssh := os.Getenv("GIT_SSH_COMMAND")
	if ssh == "" {
		ssh = r.config["core.sshcommand"]
	}
	if ssh == "" {
		ssh = "ssh"
	}
	args := []string{"-c", "http.lowSpeedLimit=1000", "-c", "http.lowSpeedTime=10", "fetch", "--all", "--quiet"}
	if r.onlyCopiesRemotes() {
		// A branch merged by squash and deleted there would count as open for ever.
		args = append(args, "--prune", "--no-prune-tags")
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = r.top
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_SSH_COMMAND="+ssh+" -o BatchMode=yes -o ConnectTimeout=10")
	return cmd.Run()
}

// onlyCopiesRemotes says whether every remote is fetched into refs/remotes, as git sets
// it up. In a mirror it goes over the user's own branches, and there --prune deletes the
// ones that were never pushed.
func (r *repo) onlyCopiesRemotes() bool {
	out, err := base.Git(r.top, "config", "--null", "--get-regexp", `^remote\..*\.fetch$`)
	for record := range strings.SplitSeq(strings.TrimSuffix(out, "\x00"), "\x00") {
		_, spec, _ := strings.Cut(record, "\n")
		if _, to, is := strings.Cut(spec, ":"); is && to != "" && !strings.HasPrefix(to, "refs/remotes/") {
			return false
		}
	}
	return err == nil
}

// gather reads what every block needs, side by side where one does not wait for
// another.
func (o *opening) gather(mainArg string) error {
	var no notRead
	if err := each(4, func(i int) (err error) {
		switch i {
		case 0:
			if err = o.loadRefs(); err != nil {
				return err
			}
			// Without the main branch nothing can be compared, but the branch and
			// its handoff can still be read.
			if why := o.resolveMain(mainArg); why != nil {
				o.main, o.mainID, o.mainName, o.unborn = "", "", "", false
				var text []string
				for _, line := range strings.Split("ERROR: "+why.Error(), "\n") {
					text = append(text, "      "+line)
				}
				o.notice("relevio does not know this project's main branch, so nothing below is compared with it. Relay this to the user and let them choose the branch:\n%s", strings.Join(text, "\n"))
			}
		case 1:
			o.local, no, err = o.localHandoffs()
		case 2:
			o.changed, err = changedIn(o.top)
		case 3:
			o.folders, err = o.checkouts()
		}
		return err
	}); err != nil {
		return err
	}
	if no.links > 0 {
		o.notice("%d handoff(s) in docs/handoff are symbolic links or devices and not files, so they were not read. Tell the user, and do not open them: a link can lead to a file that is not of this project.", no.links)
	}
	if no.names > 0 {
		o.notice("%d file(s) in docs/handoff have a name with characters relevio does not accept (only letters, digits, '.', '_' and '-'), so they were not read. Tell the user, and do not open them.", no.names)
	}
	var err error
	o.head, err = o.objects.commit("HEAD")
	return err
}

// others says who is at work in the project with the user away: whoever opens it now, the
// user or the next session, has to know before touching anything.
func (o *opening) others() {
	if lines := leading(o.state, os.Getenv("CLAUDE_CODE_SESSION_ID")); lines != "" {
		o.notice("other open sessions of this project are working alone:\n%s\n    If the user is here, tell them: each one goes on as if they were away, and relevio-alone.sh stop ends them all. If you take over from one, it is about to end.", lines)
	}
}

// openNow is openSessions, asked once: two blocks of one opening must not disagree.
func (o *opening) openNow() map[string]bool {
	if o.live == nil {
		o.live = openSessions(base.ConfigDir())
	}
	return o.live
}

func (o *opening) conversations() map[string]string {
	if o.talks == nil {
		o.talks = transcripts(base.ConfigDir())
	}
	return o.talks
}

// recorded says whether a session began in this project.
func (o *opening) recorded(id string) bool {
	if !sessionID.MatchString(id) {
		return false
	}
	_, err := os.Lstat(filepath.Join(o.state, "sessions", id))
	return err == nil
}

const openMax = 5

// alsoOpen names the other open sessions of the project that nobody closed: one may lead
// it, and a second leader would begin beside it, or have stopped halfway with nothing to
// say so. The ones that work alone have their own notice.
func (o *opening) alsoOpen() error {
	me := os.Getenv("CLAUDE_CODE_SESSION_ID")
	type one struct{ id, end, branch string }
	var found []one
	working := map[string]bool{}
	for _, s := range alone.Others(o.state, me) {
		working[s.Session] = s.Working()
	}
	for id := range o.openNow() {
		if id == me || o.cut[id] || !o.recorded(id) {
			continue
		}
		if working[id] {
			continue
		}
		if o.dismissed(id) {
			continue
		}
		c, err := o.closing(id)
		if err != nil {
			return err
		}
		if c.vouched != "" {
			continue
		}
		talk := o.conversations()[id]
		if talk == "" {
			continue // a window where nobody wrote yet
		}
		tail, _ := tailOf(talk)
		found = append(found, one{id, lastTime(tail), lastField(tail, "gitBranch")})
	}
	if len(found) == 0 {
		return nil
	}
	slices.SortFunc(found, func(a, b one) int { return strings.Compare(b.end+b.id, a.end+a.id) })
	o.line("\nALSO OPEN\n  other sessions of this project, with their window open and no handoff. One may lead, or have stopped halfway:")
	for _, s := range found[:min(openMax, len(found))] {
		line := "  " + s.id
		if at, err := time.Parse("2006-01-02T15:04:05", s.end); err == nil {
			line += ", last active " + age(time.Since(at)) + " ago"
		}
		if s.branch != "" {
			line += ", on " + base.Safe(s.branch)
		}
		o.line("%s", line)
		if name := nameLine(o.conversations()[s.id]); name != "" {
			o.line("%s", name)
		}
	}
	if more := len(found) - openMax; more > 0 {
		o.line("  ... and %d more", more)
	}
	return nil
}

func (o *opening) where() error {
	o.line("WHERE")
	switch {
	case o.here == "":
		o.line("  branch: none (detached HEAD): new commits here belong to no branch, so create one before committing")
	case o.here == o.mainName:
		o.line("  branch: %s (the main branch)", base.Safe(o.here))
	case o.mainName != "":
		o.line("  branch: %s (the main branch is %s)", base.Safe(o.here), base.Safe(o.mainName))
	default:
		o.line("  branch: %s", base.Safe(o.here))
	}
	if o.here != "" {
		o.remote()
	}
	if o.main == "" || o.here == o.mainName || o.head == "" {
		return nil
	}
	// The commits checked out here, not the remote's copy: what matters is what
	// this session stands on.
	if err := o.loadUnmerged([]tip{{name: "HEAD", id: o.head}}); err != nil {
		return err
	}
	if n := len(o.commits[o.head]); n > 0 {
		o.line("  work: %d commit(s) not on %s yet", n, base.Safe(o.mainName))
	} else {
		o.line("  work: everything here is already on %s", base.Safe(o.mainName))
	}
	return nil
}

func (o *opening) remote() {
	up, _ := base.Git(o.top, "rev-parse", "-q", "--verify", "--abbrev-ref", "@{upstream}")
	if up == "" && o.ids[remoteRefs+o.here] != "" {
		up = remoteRefs + o.here
	}
	if up == "" {
		if o.hasRemote() {
			o.line("  remote: this branch is only on this machine")
		}
		return
	}
	count, err := base.Git(o.top, "rev-list", "--left-right", "--count", up+"...HEAD")
	behindAhead := base.Words(count)
	switch {
	case err != nil && o.head == "":
		o.line("  remote: nothing is committed here yet to compare with it")
	case err != nil || len(behindAhead) != 2:
		o.line("  remote: its branch there is gone")
	case behindAhead[0] == "0" && behindAhead[1] == "0":
		o.line("  remote: up to date")
	default:
		o.line("  remote: %s commit(s) to push, %s to pull", behindAhead[1], behindAhead[0])
	}
}

// branchNamesHere is the branch checked out, if there is one that is not the main one.
func (o *opening) branchNamesHere() []string {
	if o.onMainLine() {
		return nil
	}
	return []string{o.here}
}

// onMainLine: on the main branch, or on none, the handoff to continue is the
// newest one that reached it, whichever branch wrote it.
func (o *opening) onMainLine() bool { return o.here == "" || o.here == o.mainName }

func (o *opening) baton() error {
	var c choice
	note := ""
	if !o.onMainLine() {
		places, err := o.handoffsNaming(o.here, o.head, o.ids[remoteRefs+o.here], o.mainID)
		if err != nil {
			return err
		}
		if c, err = o.pick(o.here, places); err != nil {
			return err
		}
		if !c.found() {
			note = "this branch has no handoff of its own yet, so this is the last one that reached it or the main branch"
			if c.damaged {
				note = "this branch's own handoff could not be read (see NOTICE), so this is the last one that reached it or the main branch"
			}
		}
	}
	if !c.found() {
		places, err := o.handoffsNaming("", o.head, o.mainID)
		if err != nil {
			return err
		}
		if c, err = o.pick("", places); err != nil {
			return err
		}
	}
	o.line("\nBATON")
	if c.found() {
		if note != "" {
			o.line("  note: %s", note)
		}
		o.show(c, o.head)
		o.continued = c
		if file, err := o.privateElsewhere(c.place.path); err != nil {
			return err
		} else if file != "" {
			o.notice("a newer private handoff is in another folder of this project, outside git: %s. Read it too, and tell the user: if that folder is deleted, it is lost.", base.Printable(file))
		}
		return nil
	}
	// Another branch may have some: then this is not a first session.
	for _, one := range o.refs {
		list, err := o.handoffsAt(one.id)
		if err != nil {
			return err
		}
		if len(list) > 0 {
			o.line("  none reached this branch yet; other branches have handoffs of their own")
			return nil
		}
	}
	if file, err := o.privateElsewhere(""); err != nil {
		return err
	} else if file != "" {
		o.line("  none in this folder. This project keeps its handoffs private, outside git, and there are some in another folder of it, this one the last: %s", base.Printable(file))
		return nil
	}
	o.line("  none: no session has left a handoff in this project yet, so this is the first one")
	return nil
}

// keepsPrivate says whether git ignores the handoffs of this project.
func (o *opening) keepsPrivate() bool {
	if o.private == nil {
		_, err := base.Git(o.top, "check-ignore", "-q", folder+"/2000-01-01_x.md")
		o.private, o.ignores = map[string][]string{}, err == nil
	}
	return o.ignores
}

// privateOf are the handoffs of another folder of this project that git ignores there and does
// not track. One that it tracks came with a branch, maybe somebody else's: it is not the user's
// private one, whatever the rules of that folder say. The folder may be broken, as a worktree
// whose project moved: that is said, and the opening goes on.
func (o *opening) privateOf(top string) []string {
	if !o.keepsPrivate() {
		return nil
	}
	if names, known := o.private[top]; known {
		return names
	}
	names, _, err := (&repo{top: top}).worktreeFiles(func(name string) bool { return handoffName.MatchString(name) && safeName.MatchString(name) })
	if err == nil && len(names) > 0 {
		var out []byte
		if out, err = base.GitBytes(top, nil, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--", folder+"/"); err == nil {
			ignored := strings.Split(string(out), "\x00")
			names = slices.DeleteFunc(names, func(name string) bool { return !slices.Contains(ignored, folder+"/"+name) })
		}
	}
	if err != nil {
		names = nil
		o.cannotRead(top, err)
	}
	o.private[top] = names
	return names
}

// dismissed says whether the user asked not to hear of a session again.
func (r *repo) dismissed(id string) bool {
	_, err := os.Lstat(filepath.Join(r.state, "dismissed", id))
	return err == nil
}

func (o *opening) cannotRead(top string, err error) {
	if !o.broken[top] {
		if o.broken == nil {
			o.broken = map[string]bool{}
		}
		o.broken[top] = true
		o.notice("another folder of this project, %s, could not be read, so a private handoff in it would be missed: %s", base.Printable(top), base.Printable(err.Error()))
	}
}

// privateElsewhere is the last private handoff of the other folders of this project, if it
// is newer than one of this folder, or "". git does not carry them from one to another.
func (o *opening) privateElsewhere(than string) (string, error) {
	if !o.keepsPrivate() {
		return "", nil // they are in git, like the rest
	}
	type one struct {
		day, file string
		at        time.Time
	}
	look := func(top, path string) one {
		r := &repo{top: top}
		info, err := os.Lstat(r.file(path))
		if err != nil {
			return one{}
		}
		return one{dayOf(path), r.file(path), info.ModTime()}
	}
	newer := func(a, b one) bool { return cmp.Or(strings.Compare(a.day, b.day), a.at.Compare(b.at)) > 0 }
	last, found := one{}, false
	tomorrow := time.Now().Add(day).Format(time.DateOnly)
	if than != "" {
		last = look(o.top, than)
	}
	for _, c := range o.folders {
		if c.path == o.top {
			continue
		}
		files := o.privateOf(c.path)
		for _, name := range files {
			this := look(c.path, folder+"/"+name)
			if this.day > tomorrow || !newer(this, last) {
				continue
			}
			content, err := (&repo{top: c.path}).read(place{path: folder + "/" + name})
			if err != nil {
				o.cannotRead(c.path, err)
				continue
			}
			if _, err := parseHeader(name, content); err != nil {
				o.notice("a private handoff in another folder of this project was refused and must not be opened until its owner looks at it: %s", base.Printable(this.file))
				continue
			}
			last, found = this, true
		}
	}
	if !found {
		return "", nil
	}
	return last.file, nil
}

// change is one uncommitted file, as git status tells it.
type change struct{ code, path, from string }

func (c change) String() string {
	if c.from != "" {
		return c.code + " " + c.from + " -> " + c.path
	}
	return c.code + " " + c.path
}

// changedIn lists the uncommitted files of a folder. The index is generated, so
// a change in it is nobody's unsaved work.
func changedIn(dir string) ([]change, error) {
	out, err := base.GitBytes(dir, nil, "status", "--porcelain=v1", "-z")
	if err != nil {
		return nil, base.Failf("git could not list the uncommitted files of %s: %v", base.Safe(dir), err)
	}
	return parseStatus(string(out)), nil
}

func parseStatus(out string) []change {
	var list []change
	records := strings.Split(out, "\x00")
	for i := 0; i < len(records); i++ {
		if len(records[i]) < 4 {
			continue
		}
		c := change{code: records[i][:2], path: records[i][3:]}
		// A rename or a copy is followed by the name it had.
		if strings.ContainsAny(c.code, "RC") && i+1 < len(records) {
			i++
			c.from = records[i]
		}
		if c.path != publishedIndex {
			list = append(list, c)
		}
	}
	return list
}

// checkout is a folder of this repository: this one or another worktree.
type checkout struct{ path, branch string }

func (r *repo) checkouts() ([]checkout, error) {
	out, err := base.Git(r.top, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, base.Failf("git could not list the folders of this repository: %v", err)
	}
	var list []checkout
	for line := range strings.Lines(out) {
		line = strings.TrimRight(line, "\r\n")
		if path, is := strings.CutPrefix(line, "worktree "); is {
			list = append(list, checkout{path: path})
		} else if branch, is := strings.CutPrefix(line, "branch "+localRefs); is && len(list) > 0 {
			list[len(list)-1].branch = branch
		}
	}
	return list, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

const filesMax = 20

func (o *opening) unfinished() error {
	var lines []string
	add := func(format string, a ...any) { lines = append(lines, fmt.Sprintf(format, a...)) }
	for _, state := range [][2]string{{"MERGE_HEAD", "merge"}, {"rebase-merge", "rebase"}, {"rebase-apply", "rebase"},
		{"CHERRY_PICK_HEAD", "cherry-pick"}, {"REVERT_HEAD", "revert"}} {
		if _, err := os.Stat(filepath.Join(o.gitDir, state[0])); err == nil {
			add("  a %s was left half way", state[1])
			break
		}
	}
	if n := len(o.changed); n > 0 {
		add("  %d file(s) with uncommitted changes:", n)
		for _, c := range o.changed[:min(n, filesMax)] {
			add("    %s", base.Safe(c.String()))
		}
		if n > filesMax {
			add("    ... and %d more (git status)", n-filesMax)
		}
	}
	// Work left in another folder of this repository is just as easy to lose.
	lists := make([][]change, len(o.folders))
	if err := each(len(o.folders), func(i int) error {
		if path := o.folders[i].path; path != o.top && isDir(path) {
			// A folder git cannot read is not this session's to report.
			lists[i], _ = changedIn(path)
		}
		return nil
	}); err != nil {
		return err
	}
	o.dirty[o.top] = o.changed
	for i, f := range o.folders {
		if len(lists[i]) == 0 {
			continue
		}
		o.dirty[f.path] = lists[i]
		on := "no branch"
		if f.branch != "" {
			on = "branch " + base.Safe(f.branch)
		}
		add("  another folder, %s (%s), has %d file(s) with uncommitted changes", base.Safe(f.path), on, len(lists[i]))
	}
	stopped, err := o.stopped()
	if err != nil {
		return err
	}
	if lines = append(lines, stopped...); len(lines) > 0 {
		o.line("\nUNFINISHED\n%s", strings.Join(lines, "\n"))
	}
	return nil
}

const day = 24 * time.Hour

// fork offers the one real choice an opening has: the session stands on the main
// branch, or on none, while the user's last work sits unmerged on another. "Last"
// is taken literally: a branch older than what the user already has on main was
// left behind, and asking about it every day would teach people to skip the
// question.
func (o *opening) fork() error {
	me := o.config["user.email"]
	if !o.onMainLine() || o.main == "" || me == "" {
		return nil
	}
	name, tipID, last, err := o.lastWork(me)
	if err != nil || name == "" {
		return err
	}
	// Commits on the local main not pushed yet are work on main too. A detached
	// HEAD is not: relevio's close-out leaves one at the branch's last commit.
	args := []string{"-1", "--fixed-strings", "--author=<" + me + ">", "--format=%H", o.mainID}
	if o.here != "" && o.head != "" {
		args = append(args, o.head)
	}
	onMain, err := log(o.top, args...)
	if err != nil {
		return base.Failf("git could not read the history of %s: %v", base.Safe(o.main), err)
	}
	behind := false
	if onMain != "" {
		commit, err := o.objects.get(onMain)
		if err != nil {
			return err
		}
		behind = last.at <= commit.signed("committer").at
	}
	if err := o.measure([]string{name}); err != nil {
		return err
	}
	l := o.lanes[name]
	if l.state != open {
		return nil
	}
	places, err := o.handoffsNaming(name, l.id, o.ids[localRefs+name])
	if err != nil {
		return err
	}
	c, err := o.pick(name, places)
	if err != nil {
		return err
	}
	safe, safeMain := base.Safe(name), base.Safe(o.mainName)
	if behind {
		// Left behind, unless its handoff says otherwise: after a night, the user merges the
		// first branches, and that is newer than the work still waiting on the last one.
		newer, err := o.isNewer(c, l.id)
		if err == nil && newer {
			o.notice("branch %s is not on %s, and its last handoff is newer than the one above: %s. Tell the user before going on from the older one.", safe, safeMain, howToRead(c.place))
		}
		return err
	}
	// An author's email is whatever the committer typed. Commits held by a local
	// branch are the user's own; ones seen only on the remote are not vouched for.
	whose := "go on with " + safe + ": it is on the remote and not on this machine, its last commit carries the user's email, and only the user can say it is theirs"
	if local := o.ids[localRefs+name]; local != "" && o.isAncestor(tipID, local) {
		whose = "(recommended) go on with " + safe + ": the user's last work"
	}
	o.line("\nFORK\n  1. %s, from %s, with %d commit(s) not on %s yet", whose, last.day, len(l.unmerged), safeMain)
	if c.found() {
		o.show(c, l.id)
	}
	if i := slices.IndexFunc(o.folders, func(f checkout) bool { return f.branch == name }); i >= 0 {
		o.line("  that branch is open in another folder, so it cannot be switched to here: open the session in %s", base.Safe(o.folders[i].path))
	}
	if len(o.changed) > 0 {
		o.line("  this folder has uncommitted files, so do not switch over them: that branch can be opened in a folder of its own (git worktree add)")
	}
	o.line("  2. start something new from %s", safeMain)
	return nil
}

// isNewer says whether a handoff of another branch was written after the one to continue.
func (o *opening) isNewer(c choice, tip string) (bool, error) {
	was := o.continued
	if !c.found() || !was.found() || c.place.path == was.place.path {
		return c.found() && !was.found(), nil
	}
	if day := strings.Compare(dayOf(c.place.path), dayOf(was.place.path)); day != 0 {
		return day > 0, nil
	}
	at, err := o.written([]string{c.place.path, was.place.path}, []string{tip, o.head, o.mainID})
	return at[c.place.path] > at[was.place.path], err
}

// lastWork is the branch, other than the main one, with the user's newest commit
// at its tip. A date in the future is a wrong clock or a forged one; either way
// it would stay "the last work" for ever.
func (o *opening) lastWork(me string) (name, id string, last stamp, err error) {
	var tips []string
	for _, one := range o.refs {
		tips = append(tips, one.id)
	}
	if err = o.objects.load(tips); err != nil {
		return
	}
	limit := time.Now().Add(day).Unix()
	for _, one := range o.refs {
		branch := one.branch()
		if branch == "" || branch == o.mainName {
			continue
		}
		commit, _ := o.objects.get(one.id)
		when := commit.signed("committer")
		if commit.signed("author").email == me && when.at <= limit && (name == "" || when.at > last.at) {
			name, id, last = branch, one.id, when
		}
	}
	return
}
