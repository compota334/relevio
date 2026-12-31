package handoff

import (
	"bytes"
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
	// Files left out because their session was read under another name: a rename
	// that has not reached every branch.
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
//
// It also returns the names each of those folders holds.
func (r *repo) scan() ([]copied, []map[string]bool, error) {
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
		return nil, nil, err
	}
	var folders []string
	for _, name := range names {
		folders = append(folders, tips[name].id+":"+folder)
	}
	if err := r.objects.load(folders); err != nil {
		return nil, nil, err
	}
	// The disk first, so that identical content is read from there.
	all, seen := disk, map[place]bool{}
	onDisk := map[string]bool{}
	for _, c := range disk {
		seen[place{c.path, c.id}] = true
		onDisk[c.path] = true
	}
	trees := []map[string]bool{onDisk}
	for _, name := range names {
		list, err := r.handoffsAt(tips[name].id)
		if err != nil {
			return nil, nil, err
		}
		tree := map[string]bool{}
		trees = append(trees, tree)
		for _, p := range list {
			tree[p.path] = true
			if !seen[p] {
				seen[p] = true
				all = append(all, copied{p, p.blob, name})
			}
		}
	}
	slices.SortStableFunc(all, func(a, b copied) int { return strings.Compare(a.path, b.path) })
	return all, trees, nil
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

	copies, trees, err := r.scan()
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
	// Of two names of one handoff, the one in this folder is the one to list.
	away := func(c copied) int {
		if trees[0][c.path] {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(copies, func(a, b copied) int { return away(a) - away(b) })
	files, parsed := sessionFiles{trees, map[identity][]string{}}, map[string]bool{}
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
		parsed[c.path] = true
		id := rec.identity()
		switch name := filepath.Base(c.path); {
		case slices.Contains(files.of[id], c.path):
			// The same session at five branch tips is one session.
		case files.another(id, c.path):
			files.of[id] = append(files.of[id], c.path)
			rec.copy = c.place
			cat.records = append(cat.records, rec)
		case !slices.Contains(cat.renamed, name):
			cat.renamed = append(cat.renamed, name)
		}
	}
	slices.SortStableFunc(cat.records, func(a, b record) int { return strings.Compare(a.path, b.path) })
	return cat, r.judge(cat, bad, files, parsed)
}

// sessionFiles are the files read for each session. Usually one: but one session
// may write two handoffs, and two sessions may have been given the same name.
type sessionFiles struct {
	trees []map[string]bool // the names in each folder scanned
	of    map[identity][]string
}

// another says whether path is a handoff of its own, and not a file already read
// under a name it had before or after. A file cannot sit beside itself: two names
// in one folder are two handoffs, and two that never meet are one, renamed.
func (s sessionFiles) another(id identity, path string) bool {
	for _, known := range s.of[id] {
		if known == path || !slices.ContainsFunc(s.trees, func(t map[string]bool) bool { return t[known] && t[path] }) {
			return false
		}
	}
	return true
}

// judge decides about the copies that failed, once every copy has been seen: the
// same handoff sits at several branch tips, and a stale branch may still carry
// an old copy of one that has since been migrated. A copy is excused when
//   - it is a handoff already indexed, in an older format;
//   - it has no full identity and the same file was read from another branch. A
//     handoff without those lines predates relevio's header, so it cannot be
//     somebody's current session;
//   - its content was once the integration branch's version of the file, since
//     replaced there. Git answers that exactly, so nothing has to be guessed.
//
// One changed on disk and not committed is never an older copy: it is being written
// now. Anything else is a malformed handoff too. One with a full identity is never
// excused for its path alone: that would hide another person's session.
func (r *repo) judge(cat *catalog, bad []refused, files sessionFiles, parsed map[string]bool) error {
	var left []refused
	for _, b := range bad {
		writing, err := r.isBeingWritten(b.copied)
		if err != nil {
			return err
		}
		older := !files.another(b.identity, b.path) || (!b.complete() && parsed[b.path])
		if older && !writing {
			cat.superseded++
		} else {
			left = append(left, b)
		}
	}
	// One git per copy still in doubt, side by side: they are few.
	var ask []int
	for i, b := range left {
		if b.blob == "" || b.badName || r.mainID == "" {
			continue
		}
		now, err := r.blobAt(r.mainID, b.path)
		if err != nil {
			return err
		}
		if now != "" && now != b.blob {
			ask = append(ask, i)
		}
	}
	replaced := make([]bool, len(left))
	if err := each(len(ask), func(i int) (err error) {
		replaced[ask[i]], err = r.wasOnMain(left[ask[i]].place)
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

// isBeingWritten says whether a copy is on disk with a content HEAD does not have.
func (r *repo) isBeingWritten(c copied) (bool, error) {
	if c.blob != "" {
		return false, nil
	}
	head, err := r.objects.commit("HEAD")
	if err != nil || head == "" { // no commits yet
		return err == nil, err
	}
	committed, err := r.blobAt(head, c.path)
	return committed != c.id, err
}

// wasOnMain: --raw lists ":oldmode newmode oldid newid status" for every change
// to the path in the integration branch's history.
func (r *repo) wasOnMain(p place) (bool, error) {
	out, err := log(r.top, r.mainID, "--no-abbrev", "--format=", "--raw", "--", ":(top,literal)"+p.path)
	if err != nil {
		return false, base.Failf("git could not read the history of %s: %v", base.Safe(p.path), err)
	}
	for line := range strings.Lines(out) {
		if f := base.Words(line); len(f) > 3 && (f[2] == p.blob || f[3] == p.blob) {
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
