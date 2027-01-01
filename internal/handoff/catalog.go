package handoff

import (
	"bytes"
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

// place is where a copy of a handoff can be read: a stored object, or the
// working tree when blob is empty.
type place struct{ path, blob string }

// copied is one distinct content found at one path.
type copied struct {
	place
	id     string // hash of the content, also for the working tree
	branch string // one branch it was found on, "" for the working tree
	// writing: on disk, with changes that are not committed.
	writing bool
}

// name is a handoff's file, without its folder.
func (p place) name() string { return strings.TrimPrefix(p.path, folder+"/") }

type catalog struct {
	records []record         // by filename, which is by date
	at      map[string]int64 // when those of a day that has several were written
	// Copies left out because a newer one of the same handoff was read. Counted
	// and shown: a skip nobody can see once hid 63 sessions.
	superseded int
	// Files left out because they are another name of one that is listed.
	renamed []string
	// Malformed handoffs that exist only on other people's branches.
	needsFix []string
}

// folderAt lists docs/handoff as a commit has it.
func (r *repo) folderAt(commit string) ([]entry, error) {
	got, err := r.objects.get(commit + ":" + folder)
	return got.entries(), err
}

// handoffsAt are the handoffs in a commit.
func (r *repo) handoffsAt(commit string) ([]place, error) {
	if list, known := r.trees[commit]; known {
		return list, nil
	}
	entries, err := r.folderAt(commit)
	if err != nil {
		return nil, err
	}
	list := []place{}
	for _, e := range entries {
		if !e.folder && handoffName.MatchString(e.name) {
			list = append(list, place{folder + "/" + e.name, e.id})
			if e.link {
				r.linked[e.id] = true
			}
		}
	}
	r.trees[commit] = list
	return list, nil
}

// blobAt is the content a commit has at a path, "" when it has none.
func (r *repo) blobAt(commit, path string) (string, error) {
	list, err := r.handoffsAt(commit)
	for _, p := range list {
		if p.path == path {
			return p.blob, err
		}
	}
	return "", err
}

func (r *repo) read(p place) (string, error) {
	if p.blob == "" {
		b, err := r.readOwn(p.path)
		if err != nil {
			return "", base.Failf("%s could not be read: %v", base.Safe(p.path), err)
		}
		return strings.TrimPrefix(string(b), byteOrderMark), nil
	}
	got, err := r.objects.get(p.blob)
	if err == nil && got.kind != "blob" {
		err = base.Failf("git has no content for %s (object %s).", base.Safe(p.path), p.blob)
	}
	return strings.TrimPrefix(string(got.data), byteOrderMark), err
}

// byteOrderMark is what some Windows editors put at the start of a file.
const byteOrderMark = "\ufeff"

// header reads the header of a handoff. A link has none: what git keeps is the name of
// another file, and on disk it would take the agent to that one.
func (r *repo) header(p place, content string) (record, error) {
	if r.linked[p.blob] {
		return record{}, base.Failf("%s: is a symbolic link and not a file", base.Safe(p.path))
	}
	if r.unreadable(p) {
		return record{}, base.Failf("%s: is too big for a handoff", base.Safe(p.path))
	}
	return parseHeader(p.path, content)
}

// unreadable says whether git keeps something here that relevio will not read.
func (r *repo) unreadable(p place) bool { return r.linked[p.blob] || r.objects.seen[p.blob].tooBig }

// biggest is the size of the largest file that relevio reads. Nothing it needs is near.
const biggest = 8 << 20

// readOwn reads a file of this checkout. Anybody who pushes can commit a link: one to a
// secret would put it in front of the agent, and one to a device would never end.
func (r *repo) readOwn(path string) ([]byte, error) {
	if err := r.ownFolder(filepath.ToSlash(filepath.Dir(path))); err != nil {
		return nil, err
	}
	return readPlain(r.file(path))
}

// readPlain reads a file that somebody else may have put there, by its whole path: never
// through a link, which can lead to a secret or to a device that never ends.
func readPlain(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	switch {
	case err != nil:
		return nil, reason(err)
	case !info.Mode().IsRegular():
		return nil, errors.New("it is a link or a device, and not a file")
	case info.Size() > biggest:
		return nil, errors.New("it is too big")
	}
	b, err := os.ReadFile(path)
	return b, reason(err)
}

// ownFolder refuses a folder that is reached through a link: what is in it is not this
// project's. One that does not exist is nobody's yet.
func (r *repo) ownFolder(path string) error {
	for i := range len(path) + 1 {
		if i < len(path) && path[i] != '/' {
			continue
		}
		if info, err := os.Lstat(r.file(path[:i])); err == nil && !info.IsDir() {
			return base.Failf("%s is not a folder of this project, so relevio does not use what is in it. If it is a link, put a real folder in its place", path[:i])
		}
	}
	return nil
}

// reason is an error of the file system without the path, which may not be printable.
func reason(err error) error {
	if inner := errors.Unwrap(err); inner != nil {
		return inner
	}
	return err
}

// worktreeFiles are the names in docs/handoff on disk that pass keep. The ones that are
// not files, such as a link, are given apart: nobody may open them.
func (r *repo) worktreeFiles(keep func(name string) bool) (names, links []string, err error) {
	if err := r.ownFolder(folder); err != nil {
		return nil, nil, err
	}
	list, err := os.ReadDir(r.file(folder))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, base.Failf("%s could not be read: %v", folder, errors.Unwrap(err))
	}
	for _, e := range list {
		switch {
		case !keep(e.Name()) || e.IsDir():
		case e.Type().IsRegular():
			names = append(names, e.Name())
		default:
			links = append(links, e.Name())
		}
	}
	return names, links, nil
}

// onDisk are the handoffs in this folder, for the commands that need every one of them.
func (r *repo) onDisk() ([]string, error) {
	names, links, err := r.worktreeFiles(handoffName.MatchString)
	if err == nil && len(links) > 0 {
		err = base.Failf("%s/%s: is a symbolic link or a device and not a file. Do not open it: tell the user, and remove it", folder, base.Safe(links[0]))
	}
	return names, err
}

// uncommitted reads the handoffs on disk: one being written right now exists
// nowhere else, and the index is built before it is committed.
func (r *repo) uncommitted() ([]copied, error) {
	names, err := r.onDisk()
	if err != nil || len(names) == 0 {
		return nil, err
	}
	var list []copied
	for _, name := range names {
		if strings.ContainsFunc(name, func(c rune) bool { return c < 0x20 || c == 0x7F }) {
			return nil, base.Failf("a file in docs/handoff has a control character in its name. Rename it: only letters, digits, '.', '_' and '-' are allowed after the date.")
		}
		list = append(list, copied{place: place{path: folder + "/" + name}})
	}
	// Asked of git, not computed here: it applies the project's line-ending
	// rules, so the file and its committed copy count as the same content.
	var paths bytes.Buffer
	for _, c := range list {
		paths.WriteString(c.path + "\n")
	}
	out, err := base.GitBytes(r.top, paths.Bytes(), "hash-object", "--stdin-paths")
	ids := base.Words(string(out))
	if err != nil || len(ids) != len(list) {
		return nil, base.Failf("git could not read the handoffs in this folder: %v", err)
	}
	for i := range list {
		list[i].id = ids[i]
	}
	return list, r.compareWithHead(list)
}

// compareWithHead finds which files on disk are being written. Git is asked, because a
// file committed with Windows line endings is clean and still has another hash on disk:
// it gets the one git has.
func (r *repo) compareWithHead(list []copied) error {
	head, err := r.objects.commit("HEAD")
	if err != nil {
		return err
	}
	committed := map[string]string{}
	if head != "" {
		had, err := r.handoffsAt(head)
		if err != nil {
			return err
		}
		for _, p := range had {
			committed[p.path] = p.blob
		}
	}
	var changed map[string]bool
	for i, c := range list {
		if committed[c.path] == c.id {
			continue
		}
		if committed[c.path] != "" && changed == nil {
			out, err := base.Git(r.top, "--no-optional-locks", "diff", "--name-only", "--no-renames", "-z", "HEAD", "--", ":(top,literal)"+folder)
			if err != nil {
				return base.Failf("git could not say which handoffs have changes: %v", err)
			}
			changed = map[string]bool{}
			for name := range strings.SplitSeq(out, "\x00") {
				changed[strings.TrimSpace(name)] = true
			}
		}
		if committed[c.path] == "" || changed[c.path] {
			list[i].writing = true
		} else {
			list[i].id = committed[c.path]
		}
	}
	return nil
}

// scan finds every handoff at the tip of every branch, and on disk. Tips, not
// history: an older version is superseded by the branch that carries it, and
// walking history would bring it back as if it were a session of its own.
//
// Copies are told apart by path and content, never by path alone: two people on
// two branches often choose the same filename, and neither session may be lost.
func (r *repo) scan() ([]copied, error) {
	var disk []copied
	var tips map[string]tip
	names := r.branchNames()
	err := each(2, func(i int) (err error) {
		if i == 0 {
			disk, err = r.uncommitted()
		} else {
			tips, err = r.tips(names)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	var folders []string
	for _, name := range names {
		folders = append(folders, tips[name].id+":"+folder)
	}
	if err := r.objects.load(folders); err != nil {
		return nil, err
	}
	// The disk first, so that identical content is read from there.
	all, seen := disk, map[place]bool{}
	for _, c := range disk {
		seen[place{c.path, c.id}] = true
	}
	for _, name := range names {
		list, err := r.handoffsAt(tips[name].id)
		if err != nil {
			return nil, err
		}
		for _, p := range list {
			if !seen[p] {
				seen[p] = true
				all = append(all, copied{place: p, id: p.blob, branch: name})
			}
		}
	}
	slices.SortStableFunc(all, func(a, b copied) int { return strings.Compare(a.path, b.path) })
	return all, nil
}

// refused is a copy whose header could not be read.
type refused struct {
	copied
	reason  string // printable, and naming the file
	badName bool
	unsure  bool // it may be an old copy, and this clone cannot tell
	identity
}

func (r *repo) loadCatalog() (*catalog, error) {
	// Up to v0.25 every parsed header was remembered in this file.
	os.Remove(filepath.Join(r.state, "handoffs.cache"))

	copies, err := r.scan()
	if err != nil {
		return nil, err
	}
	var blobs []string
	for _, c := range copies {
		if c.blob != "" {
			blobs = append(blobs, c.blob)
		}
	}
	if err := r.objects.load(blobs); err != nil {
		return nil, err
	}
	cat := &catalog{}
	parsed := map[string][]identity{} // the sessions read at each path
	sessions := map[identity][]listed{}
	var bad []refused
	for _, c := range copies {
		content, err := r.read(c.place)
		if err != nil {
			return nil, err
		}
		rec, err := r.header(c.place, content)
		if err != nil {
			bad = append(bad, refused{copied: c, reason: err.Error(), badName: !safeName.MatchString(filepath.Base(c.path)), identity: looseIdentity(content)})
			continue
		}
		// The same session at five branch tips is one session.
		if id := rec.identity(); !slices.Contains(parsed[c.path], id) {
			parsed[c.path] = append(parsed[c.path], id)
			rec.copy = c.place
			sessions[id] = append(sessions[id], listed{rec, c.id})
		}
	}
	for _, files := range sessions {
		if len(files) > 1 {
			if files, err = r.withoutOldNames(cat, files); err != nil {
				return nil, err
			}
		}
		for _, f := range files {
			cat.records = append(cat.records, f.record)
		}
	}
	slices.SortFunc(cat.records, func(a, b record) int {
		return cmp.Or(strings.Compare(a.path, b.path), strings.Compare(a.session, b.session), strings.Compare(a.dev, b.dev), strings.Compare(a.date, b.date))
	})
	if err := r.hours(cat); err != nil {
		return nil, err
	}
	slices.Sort(cat.renamed)
	cat.renamed = slices.Compact(cat.renamed)
	return cat, r.judge(cat, bad, sessions, parsed)
}

// listed is a handoff read well, with the hash of its content.
type listed struct {
	record
	id string
}

// withoutOldNames takes, from the files of one session, those that are another one of
// them under an old name. One session may write two handoffs, and two may be given
// the same name, so a file is left out only on proof: it has the same content as
// another, or the integration branch replaced its name and has the session under a
// new one. Without proof both are listed: a row too many can be seen.
func (r *repo) withoutOldNames(cat *catalog, files []listed) ([]listed, error) {
	onMain := map[string]bool{}
	for _, f := range files {
		now, err := r.onMain(f.path)
		if err != nil {
			return nil, err
		}
		onMain[f.path] = now != ""
	}
	// Only a file main does not have can be an old name of one it has.
	dropped := map[string]bool{}
	if slices.ContainsFunc(files, func(f listed) bool { return onMain[f.path] }) &&
		slices.ContainsFunc(files, func(f listed) bool { return !onMain[f.path] }) {
		past, err := r.pastOfMain()
		if err != nil {
			return nil, err
		}
		dropped = past.dropped
	}
	// Of two names, main's is the one to list, and then the one in this folder.
	rank := func(f listed) int {
		switch {
		case onMain[f.path]:
			return 0
		case f.copy.blob == "":
			return 1
		}
		return 2
	}
	slices.SortStableFunc(files, func(a, b listed) int { return rank(a) - rank(b) })
	seen := map[string]bool{}
	var kept []listed
	for _, f := range files {
		if seen[f.id] || !onMain[f.path] && dropped[f.path] {
			cat.renamed = append(cat.renamed, filepath.Base(f.path))
			continue
		}
		seen[f.id] = true
		kept = append(kept, f)
	}
	return kept, nil
}

// onMain is the content the integration branch has now at a path, "" when none.
func (r *repo) onMain(path string) (string, error) {
	if r.mainID == "" {
		return "", nil
	}
	return r.blobAt(r.mainID, path)
}

// mainPast is what the integration branch had and does not have any more.
type mainPast struct {
	had     map[place]bool  // every content each handoff ever had there
	dropped map[string]bool // the paths it deleted or renamed
	whole   bool            // false in a shallow clone, where a "no" proves nothing
}

// pastOfMain reads it once, and only when some copy is in doubt. --full-history, or
// git skips the side of a merge where a file came and went.
func (r *repo) pastOfMain() (*mainPast, error) {
	if r.past != nil {
		return r.past, nil
	}
	h := &mainPast{had: map[place]bool{}, dropped: map[string]bool{}}
	read := func(args ...string) ([]string, error) {
		args = append([]string{"--full-history", "--no-renames", "--format=", "-z"}, args...)
		out, err := log(r.top, append(args, r.mainID, "--", ":(top,literal)"+folder)...)
		if err != nil {
			return nil, base.Failf("git could not read the history of %s on %s: %v", folder, base.Safe(r.main), err)
		}
		return strings.Split(out, "\x00"), nil
	}
	if r.mainID != "" {
		// ":oldmode newmode oldid newid status", and the path after it.
		changes, err := read("--no-abbrev", "--raw")
		if err != nil {
			return nil, err
		}
		for i := 0; i+1 < len(changes); i++ {
			if f := base.Words(changes[i]); len(f) == 5 && strings.HasPrefix(f[0], ":") {
				i++
				h.had[place{changes[i], f[2]}], h.had[place{changes[i], f[3]}] = true, true
			}
		}
		// Only here with -m, for what a merge itself took out: on a project with many
		// merges it says a hundred times more.
		gone, err := read("-m", "--diff-filter=D", "--name-only")
		if err != nil {
			return nil, err
		}
		for _, path := range gone {
			h.dropped[strings.TrimSpace(path)] = true
		}
	}
	shallow, err := base.Git(r.top, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return nil, base.Failf("git could not say whether this clone has the whole history: %v", err)
	}
	h.whole = shallow != "true"
	r.past = h
	return h, nil
}

// judge decides about the copies that failed, once every copy has been seen: the
// same handoff sits at several branch tips, and a stale branch may still carry
// an old copy of one that has since been migrated. A copy is excused when
//   - the same session was read from the same file on another branch;
//   - it has no full identity and the same file was read from another branch. A
//     handoff without those lines predates relevio's header, so it cannot be
//     somebody's current session;
//   - its content was once the integration branch's version of the file, since
//     replaced there, or dropped with its session listed under another name. Git
//     answers that exactly, so nothing has to be guessed.
//
// One changed on disk and not committed is never an older copy: it is being written
// now. Nor is one excused because its session is listed from another file: that hid
// a second handoff. Anything else is a malformed handoff. One with a full identity is never
// excused for its path alone: that would hide another person's session.
func (r *repo) judge(cat *catalog, bad []refused, sessions map[identity][]listed, parsed map[string][]identity) error {
	var left []refused
	for _, b := range bad {
		here := parsed[b.path]
		if !b.writing && (slices.Contains(here, b.identity) || !b.complete() && len(here) > 0) {
			cat.superseded++
			continue
		}
		if !b.writing {
			now, err := r.onMain(b.path)
			if err != nil {
				return err
			}
			if now != b.id && (now != "" || len(sessions[b.identity]) > 0) {
				past, err := r.pastOfMain()
				if err != nil {
					return err
				}
				if past.had[place{b.path, b.id}] {
					cat.superseded++
					continue
				}
				b.unsure = !past.whole && len(sessions[b.identity]) > 0
			}
		}
		left = append(left, b)
	}
	var ours refusals
	shown := map[string]bool{}
	for _, b := range left {
		reason := b.reason
		if b.branch != "" {
			// The copy in the user's own checkout is often fine, and an error
			// pointing at a file that looks correct is one nobody can act on.
			safe := base.Safe(b.path)
			reason = safe + " (on branch " + base.Safe(b.branch) + ")" + strings.TrimPrefix(reason, safe)
		}
		if shown[reason] {
			continue
		}
		shown[reason] = true
		if b.identity == (identity{}) {
			reason += " (it has no relevio metadata header at all, so it predates relevio's format and no indexed copy supersedes it: give it a header by hand, or remove it)"
		}
		mine, err := r.isOurs(b)
		if err != nil {
			return err
		}
		if mine && b.unsure {
			reason += " (its session is listed from another file, and this clone does not have the whole history, so relevio cannot tell whether this is an old copy: git fetch --unshallow)"
			mine = false
		}
		if mine {
			ours = append(ours, reason)
		} else {
			cat.needsFix = append(cat.needsFix, reason)
		}
	}
	if len(ours) > 0 {
		return ours
	}
	return nil
}

// isOurs: a malformed copy stops the run when this user can fix it, which is in
// the working tree, on the branch checked out here or on the integration branch.
// One that exists only on somebody else's branch is theirs: stopping for it used
// to freeze the board of a whole team, so it is listed instead.
func (r *repo) isOurs(b refused) (bool, error) {
	if b.blob == "" || (r.here != "" && b.branch == r.here) || (!r.unborn && b.branch == r.mainName) {
		return true, nil
	}
	// The scan names one branch per content, and the same copy may be here too.
	head, err := r.objects.commit("HEAD")
	if err != nil {
		return false, err
	}
	for _, commit := range []string{head, r.mainID} {
		if commit == "" {
			continue
		}
		if blob, err := r.blobAt(commit, b.path); err != nil || blob == b.blob {
			return err == nil, err
		}
	}
	return false, nil
}

// branches of the catalog but the integration one, in byte order.
func (c *catalog) branches(mainName string) []string {
	var names []string
	for _, rec := range c.records {
		if rec.branch != mainName {
			names = append(names, rec.branch)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// last is the newest handoff written on a branch.
func (c *catalog) last(branch string) (last record, found bool) {
	for _, rec := range c.records { // by name, which decides only within one time
		if rec.branch == branch && (!found || cmp.Or(strings.Compare(dayOf(rec.path), dayOf(last.path)), cmp.Compare(c.at[rec.path], c.at[last.path])) >= 0) {
			last, found = rec, true
		}
	}
	return last, found
}

// hours finds out when the handoffs of a branch's newest day were written, for the
// branches that have more than one that day.
func (r *repo) hours(c *catalog) error {
	newest := map[string][]string{}
	for _, rec := range c.records {
		if list := newest[rec.branch]; len(list) > 0 && dayOf(list[0]) == dayOf(rec.path) {
			newest[rec.branch] = append(list, rec.path)
		} else {
			newest[rec.branch] = []string{rec.path}
		}
	}
	var paths []string
	for _, list := range newest {
		if len(list) > 1 {
			paths = append(paths, list...)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	slices.Sort(paths)
	var tips []string
	for _, id := range r.ids {
		tips = append(tips, id)
	}
	slices.Sort(tips)
	var err error
	c.at, err = r.written(slices.Compact(paths), slices.Compact(tips))
	return err
}

// devs who closed a session on a branch, as "ANA, NICO".
func (c *catalog) devs(branch string) string {
	var names []string
	for _, rec := range c.records {
		if rec.branch == branch {
			names = append(names, shortName(rec.dev))
		}
	}
	return joined(names)
}

// joined is the list form of the catalog, "a, b, c": sorted, each once.
func joined(items []string) string {
	items = slices.Clone(items)
	slices.Sort(items)
	return strings.ReplaceAll(strings.Join(slices.Compact(items), ","), ",", ", ")
}
