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
}

type catalog struct {
	records []record // by filename, which is by date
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
		b, err := os.ReadFile(r.file(p.path))
		if err != nil {
			return "", base.Failf("%s could not be read: %v", base.Safe(p.path), errors.Unwrap(err))
		}
		return string(b), nil
	}
	got, err := r.objects.get(p.blob)
	if err == nil && got.kind != "blob" {
		err = base.Failf("git has no content for %s (object %s).", base.Safe(p.path), p.blob)
	}
	return string(got.data), err
}

// worktreeFiles are the names in docs/handoff on disk that pass keep.
func (r *repo) worktreeFiles(keep func(name string) bool) ([]string, error) {
	list, err := os.ReadDir(r.file(folder))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, base.Failf("%s could not be read: %v", folder, errors.Unwrap(err))
	}
	var names []string
	for _, e := range list {
		if !keep(e.Name()) {
			continue
		}
		if info, err := os.Stat(filepath.Join(r.file(folder), e.Name())); err == nil && info.IsDir() {
			continue
		}
		names = append(names, e.Name())
	}
	return names, nil
}

// uncommitted reads the handoffs on disk: one being written right now exists
// nowhere else, and the index is built before it is committed.
func (r *repo) uncommitted() ([]copied, error) {
	names, err := r.worktreeFiles(handoffName.MatchString)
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
	return list, nil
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
				all = append(all, copied{p, p.blob, name})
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
		rec, err := parseHeader(c.path, content)
		if err != nil {
			bad = append(bad, refused{c, err.Error(), !safeName.MatchString(filepath.Base(c.path)), looseIdentity(content)})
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
	onMain, err := r.pathsOnMain()
	if err != nil {
		return nil, err
	}
	gone, err := r.droppedFromMain()
	if err != nil {
		return nil, err
	}
	moved := slices.ContainsFunc(files, func(f listed) bool { return onMain[f.path] })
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
		if seen[f.id] || moved && gone[f.path] && !onMain[f.path] {
			cat.renamed = append(cat.renamed, filepath.Base(f.path))
			continue
		}
		seen[f.id] = true
		kept = append(kept, f)
	}
	return kept, nil
}

// pathsOnMain are the handoffs the integration branch has now.
func (r *repo) pathsOnMain() (map[string]bool, error) {
	paths := map[string]bool{}
	if r.mainID == "" {
		return paths, nil
	}
	list, err := r.handoffsAt(r.mainID)
	for _, p := range list {
		paths[p.path] = true
	}
	return paths, err
}

// droppedFromMain are the handoffs the integration branch once deleted or renamed, in
// a merge too.
func (r *repo) droppedFromMain() (map[string]bool, error) {
	if r.dropped != nil || r.mainID == "" {
		return r.dropped, nil
	}
	out, err := log(r.top, r.mainID, "--full-history", "-m", "--no-renames", "--diff-filter=D", "--format=", "--name-only", "-z", "--", ":(top,literal)"+folder)
	if err != nil {
		return nil, base.Failf("git could not read which handoffs %s dropped: %v", base.Safe(r.main), err)
	}
	r.dropped = map[string]bool{}
	for name := range strings.SplitSeq(out, "\x00") {
		r.dropped[strings.TrimSpace(name)] = true
	}
	return r.dropped, nil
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
	writing := map[string]bool{}
	shallow, _ := base.Git(r.top, "rev-parse", "--is-shallow-repository")
	for _, b := range bad {
		id, now, err := r.asCommitted(b.copied)
		if err != nil {
			return err
		}
		if b.id = id; now {
			writing[b.path] = true
		}
		here := parsed[b.path]
		if !now && (slices.Contains(here, b.identity) || !b.complete() && len(here) > 0) {
			cat.superseded++
		} else {
			left = append(left, b)
		}
	}
	// One git per copy still in doubt, side by side: they are few.
	var ask []int
	for i, b := range left {
		if b.badName || r.mainID == "" || b.blob == "" && writing[b.path] {
			continue
		}
		now, err := r.blobAt(r.mainID, b.path)
		if err != nil {
			return err
		}
		if now != b.id && (now != "" || len(sessions[b.identity]) > 0) {
			ask = append(ask, i)
		}
	}
	replaced := make([]bool, len(left))
	if err := each(len(ask), func(i int) (err error) {
		replaced[ask[i]], err = r.wasOnMain(left[ask[i]].copied)
		return err
	}); err != nil {
		return err
	}
	var ours refusals
	shown := map[string]bool{}
	for i, b := range left {
		if replaced[i] {
			cat.superseded++
			continue
		}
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
		now := ""
		if r.mainID != "" {
			if now, err = r.blobAt(r.mainID, b.path); err != nil {
				return err
			}
		}
		if mine && shallow == "true" && !writing[b.path] && now != b.id && len(sessions[b.identity]) > 0 {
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

// asCommitted is the hash git has for a copy, and whether it is being written: on
// disk, with changes that are not committed. Git is asked for those, because a file
// committed with Windows line endings is clean and still has another hash on disk.
func (r *repo) asCommitted(c copied) (id string, writing bool, err error) {
	if c.blob != "" {
		return c.id, false, nil
	}
	head, err := r.objects.commit("HEAD")
	if err != nil || head == "" { // no commits yet
		return c.id, err == nil, err
	}
	committed, err := r.blobAt(head, c.path)
	if err != nil || committed == c.id {
		return c.id, false, err
	}
	changed, err := base.Git(r.top, "--no-optional-locks", "status", "--porcelain", "--ignored", "--untracked-files=all", "--", ":(top,literal)"+c.path)
	if err != nil {
		return "", false, base.Failf("git could not say whether %s has changes: %v", base.Safe(c.path), err)
	}
	if committed == "" || changed != "" {
		return c.id, true, nil
	}
	return committed, false, nil
}

// wasOnMain: --full-history, or git skips the side of a merge where the file came and
// went. --raw lists ":oldmode newmode oldid newid status" for every change
// to the path in the integration branch's history.
func (r *repo) wasOnMain(p copied) (bool, error) {
	out, err := log(r.top, r.mainID, "--full-history", "--no-abbrev", "--format=", "--raw", "--", ":(top,literal)"+p.path)
	if err != nil {
		return false, base.Failf("git could not read the history of %s: %v", base.Safe(p.path), err)
	}
	for line := range strings.Lines(out) {
		if f := base.Words(line); len(f) > 3 && (f[2] == p.id || f[3] == p.id) {
			return true, nil
		}
	}
	return false, nil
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
func (c *catalog) last(branch string) (record, bool) {
	for _, rec := range slices.Backward(c.records) {
		if rec.branch == branch {
			return rec, true
		}
	}
	return record{}, false
}

// devs who closed a session on a branch, as "ANA, NICO".
func (c *catalog) devs(branch string) string {
	var names []string
	for _, rec := range c.records {
		if rec.branch == branch {
			names = append(names, rec.dev)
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
