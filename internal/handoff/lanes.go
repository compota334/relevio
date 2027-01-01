package handoff

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// tip is the commit a branch is measured by.
type tip struct {
	name, id string
	pushed   bool // the remote's copy was chosen
}

// branchNames are the branches here and on the remote, in byte order.
func (r *repo) branchNames() []string {
	var names []string
	for _, one := range r.refs {
		if name := one.branch(); name != "" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// tips finds the commit to measure each branch by; a branch that exists nowhere
// is left out. The remote's copy wins, because it is the one the team can see.
// The exception is a local branch strictly ahead of it, which holds all of that
// plus work not pushed yet: measuring the remote hid that work from its author.
func (r *repo) tips(names []string) (map[string]tip, error) {
	found := make([]tip, len(names))
	err := each(len(names), func(i int) error {
		here, there := r.ids[localRefs+names[i]], r.ids[remoteRefs+names[i]]
		switch {
		case there != "" && (here == "" || here == there || !r.isAncestor(there, here)):
			found[i] = tip{"origin/" + names[i], there, true}
		case here != "":
			found[i] = tip{names[i], here, false}
		}
		return nil
	})
	tips := map[string]tip{}
	for i, name := range names {
		if found[i].id != "" {
			tips[name] = found[i]
		}
	}
	return tips, err
}

func (r *repo) isAncestor(older, newer string) bool {
	_, err := base.Git(r.top, "merge-base", "--is-ancestor", older, newer)
	return err == nil
}

// recent are the branches, other than the main one, that somebody committed to in the
// last days. Measuring reads history, and a repository can keep hundreds of old ones.
func (r *repo) recent(days int) ([]string, error) {
	tips, err := r.tips(r.branchNames())
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, t := range tips {
		ids = append(ids, t.id)
	}
	if err := r.objects.load(ids); err != nil {
		return nil, err
	}
	from := time.Now().AddDate(0, 0, -days).Unix()
	var names []string
	for _, name := range r.branchNames() {
		if t, is := tips[name]; is && name != r.mainName {
			if got, _ := r.objects.get(t.id); got.signed("committer").at >= from {
				names = append(names, name)
			}
		}
	}
	return names, nil
}

// addsNothing asks what the patches of an open branch cannot tell: several commits
// squashed into one match none of them. Would merging it change anything? Git older
// than 2.38 cannot say, and then the branch counts as open.
func (r *repo) addsNothing(l lane) (bool, error) {
	tree, err := base.Git(r.top, "merge-tree", "--write-tree", r.mainID, l.id)
	if err != nil {
		return false, nil
	}
	main, err := r.objects.get(r.mainID + "^{tree}")
	if err != nil {
		return false, base.Failf("git could not read %s: %v", base.Safe(r.mainName), err)
	}
	return tree == main.id, nil
}

const (
	gone   = "gone"
	merged = "merged"
	open   = "open"
)

// lane is the state of one branch. The board, the trace and the opening all ask
// measure for it, so they can never disagree about the same branch.
type lane struct {
	state string
	tip
	unmerged []string // its commits whose change is not on the integration branch
}

func (r *repo) measure(names []string) error {
	var todo []string
	for _, name := range names {
		if _, known := r.lanes[name]; !known {
			todo = append(todo, name)
		}
	}
	tips, err := r.tips(todo)
	if err != nil {
		return err
	}
	var exist []tip
	for _, name := range todo {
		if t, is := tips[name]; is && !r.unborn {
			exist = append(exist, t)
		}
	}
	if err := r.loadUnmerged(exist); err != nil {
		return err
	}
	for _, name := range todo {
		t, is := tips[name]
		l := lane{state: gone}
		if is && !r.unborn {
			l = lane{merged, t, r.commits[t.id]}
			if len(l.unmerged) > 0 {
				l.state = open
			}
		}
		r.lanes[name] = l
	}
	return nil
}

// loadUnmerged fills r.commits with the commits of each tip whose change is not
// on the integration branch.
//
// Measured by content (git cherry, a patch id per commit), not by hash: a pull
// request merged by rebase lands every commit under a new one, and an ancestry
// test alone reported that branch open for ever. Merge commits are not counted:
// what a merge from main brings is main's work. Known limit: a squash merge folds
// the commits into one patch that matches none of them, so it still counts as open.
func (r *repo) loadUnmerged(tips []tip) error {
	var todo []tip
	revisions := "^" + r.mainID + "\n"
	for _, t := range tips {
		if _, known := r.commits[t.id]; !known && !slices.ContainsFunc(todo, func(o tip) bool { return o.id == t.id }) {
			todo = append(todo, t)
			revisions += t.id + "\n"
		}
	}
	if len(todo) == 0 {
		return nil
	}
	// A tip main already contains is the common case, and one git answers it for
	// all of them.
	out, err := base.GitBytes(r.top, []byte(revisions), "rev-list", "--parents", "--stdin")
	if err != nil {
		return base.Failf("git could not compare the branches with %s: %v", base.Safe(r.main), err)
	}
	ahead := map[string][]string{} // the parents of each commit main does not have
	for line := range bytes.Lines(out) {
		f := base.Words(string(line))
		ahead[f[0]] = f[1:]
	}
	todo = slices.DeleteFunc(todo, func(t tip) bool {
		_, is := ahead[t.id]
		if !is {
			r.commits[t.id] = nil
		}
		return !is
	})
	if len(todo) == 0 {
		return nil
	}
	files, err := r.filesChanged(todo)
	if err != nil {
		return err
	}
	onMain := map[string]bool{} // each set of files some commit of main changed
	for id, names := range files {
		if _, is := ahead[id]; !is {
			onMain[names] = true
		}
	}
	missing := make([][]string, len(todo))
	if err := each(len(todo), func(i int) error {
		var maybe bool
		if missing[i], maybe = ownWork(todo[i].id, ahead, files, onMain); !maybe {
			return nil
		}
		out, err := base.Git(r.top, "cherry", r.mainID, todo[i].id)
		if err != nil {
			return base.Failf("git cherry could not compare %s with %s.", base.Safe(todo[i].name), base.Safe(r.main))
		}
		missing[i] = nil
		for line := range strings.Lines(out) {
			// A commit that changes nothing has no patch id, so cherry always lists
			// it; nothing of it can be missing from main.
			if id, is := strings.CutPrefix(strings.TrimSpace(line), "+ "); is && files[id] != "" {
				missing[i] = append(missing[i], id)
			}
		}
		return nil
	}); err != nil {
		return err
	}
	for i, t := range todo {
		r.commits[t.id] = missing[i]
	}
	return nil
}

// ownWork lists the commits behind a tip that main does not have and that change
// something, merges aside. maybe says that some change could be on main under
// another hash. The same change touches the same files, so when no commit of main
// touched exactly those, git cherry has nothing to find: it reads all of main's
// commits again for each branch, which took seconds in a busy project.
func ownWork(tip string, ahead map[string][]string, files map[string]string, onMain map[string]bool) (ids []string, maybe bool) {
	seen := map[string]bool{tip: true}
	for queue := []string{tip}; len(queue) > 0; {
		id := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		for _, up := range ahead[id] {
			if _, is := ahead[up]; is && !seen[up] {
				seen[up] = true
				queue = append(queue, up)
			}
		}
		if names := files[id]; names != "" { // a merge has no entry
			ids = append(ids, id)
			maybe = maybe || onMain[names]
		}
	}
	return ids, maybe
}

// filesChanged is the list of files each commit changed, for the commits of main
// and of these tips since they parted. Merges are left out.
func (r *repo) filesChanged(tips []tip) (map[string]string, error) {
	ids := []string{r.mainID}
	for _, t := range tips {
		ids = append(ids, t.id)
	}
	// In parts, because Windows limits how long a command can be.
	since := r.mainID
	for part := range slices.Chunk(ids[1:], 200) {
		var err error
		if since, err = base.Git(r.top, append([]string{"merge-base", "--octopus", since}, part...)...); err != nil {
			since = "" // nothing in common: all of it
			break
		}
	}
	if since != "" {
		ids = append(ids, "^"+since)
	}
	out, err := logOf(r.top, ids, "--no-merges", "--format=%x00%H", "--name-only", "--no-renames", "--no-color", "--ignore-submodules=none")
	if err != nil {
		return nil, base.Failf("git could not read the commits that are not on %s: %v", base.Safe(r.main), err)
	}
	files := map[string]string{}
	for _, commit := range strings.Split(string(out), "\x00")[1:] {
		id, names, _ := strings.Cut(commit, "\n")
		files[id] = strings.TrimSpace(names)
	}
	return files, nil
}

// boardRow is one active lane.
type boardRow struct {
	branch, devs, date, file, areas, note string
	ahead                                 int
}

const areasMax = 6

// board lists the active lanes, the most recent first. Merged and deleted
// branches drop off by design: the board answers "what is open right now", and
// the catalog keeps the history.
func (r *repo) board(cat *catalog) ([]boardRow, error) {
	names := cat.branches(r.mainName)
	if err := r.measure(names); err != nil {
		return nil, err
	}
	var rows []boardRow
	for _, name := range names {
		l := r.lanes[name]
		if l.state != open {
			continue
		}
		row := boardRow{branch: name, devs: cat.devs(name), ahead: len(l.unmerged)}
		if last, found := cat.last(name); found {
			row.date, row.file = last.date, strings.TrimPrefix(last.path, folder+"/")
		}
		var areas []string
		for _, rec := range cat.records {
			if rec.branch != name {
				continue
			}
			if rec.areas == "none" {
				continue
			}
			for _, item := range strings.Split(rec.areas, ",") {
				areas = append(areas, strings.Trim(item, " "))
			}
		}
		row.areas = summarized(areas)
		if !l.pushed {
			row.note = "local only"
			if r.ids[remoteRefs+name] != "" {
				row.note = "commits not pushed"
			}
		}
		rows = append(rows, row)
	}
	slices.SortStableFunc(rows, func(a, b boardRow) int { return strings.Compare(b.date, a.date) })
	return rows, nil
}

// summarized: the board is made to be scanned, so a lane that touched thirty
// paths shows the first few. The catalog row keeps them all.
func summarized(areas []string) string {
	slices.Sort(areas)
	areas = slices.Compact(areas)
	switch {
	case len(areas) == 0:
		return "none"
	case len(areas) > areasMax:
		return strings.Join(areas[:areasMax], ", ") + ", +" + strconv.Itoa(len(areas)-areasMax) + " more"
	}
	return strings.Join(areas, ", ")
}
