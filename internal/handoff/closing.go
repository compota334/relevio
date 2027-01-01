package handoff

import (
	"cmp"
	"slices"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

// resume is the Resume line of a handoff, the branch it says it is of, and where it was found.
type resume struct {
	path, line, branch string
	vouched            bool
}

// closing are the newest handoffs that name a session as their own, by path, "" when
// there is none. Session ids are public, in the handoffs, and anybody who can push can
// write one in a file. So only some are vouched for: the ones in this folder, on a branch
// of this machine, where a session that ran here wrote its own, and on the main branch,
// which somebody let in. An email proves nothing: the committer types it.
type closing struct {
	vouched, other string
	all            []string // every vouched one: which is the last takes git, so it is asked apart
}

// closing searches every branch, because a handoff lives on the one that wrote it, which
// is not always the one the session ended on.
func (o *opening) closing(id string) (closing, error) {
	if o.resumes == nil {
		if err := o.loadResumes(); err != nil {
			return closing{}, err
		}
	}
	var vouched, other []string
	for _, r := range o.resumes {
		switch {
		case !base.ResumesSession(r.line, id):
		case r.vouched:
			vouched = append(vouched, r.path)
		default:
			other = append(other, r.path)
		}
	}
	switch {
	case len(vouched) > 0:
		return closing{vouched: slices.Max(vouched), all: vouched}, nil
	case len(other) > 0:
		return closing{other: slices.Max(other)}, nil
	}
	return closing{}, nil
}

// lastOf is the newest of some handoffs: by its day, and within one day by when it was
// written, which its name does not say.
func (o *opening) lastOf(paths []string) (string, error) {
	if len(paths) == 0 {
		return "", nil
	}
	newest := slices.MaxFunc(paths, func(a, b string) int { return strings.Compare(dayOf(a), dayOf(b)) })
	paths = slices.DeleteFunc(slices.Clone(paths), func(p string) bool { return dayOf(p) != dayOf(newest) })
	slices.Sort(paths)
	if paths = slices.Compact(paths); len(paths) == 1 {
		return paths[0], nil
	}
	tips := []string{o.mainID}
	for _, one := range o.refs {
		if strings.HasPrefix(one.name, localRefs) {
			tips = append(tips, one.id)
		}
	}
	at, err := o.written(paths, slices.DeleteFunc(tips, func(id string) bool { return id == "" }))
	if err != nil {
		return "", err
	}
	return slices.MaxFunc(paths, func(a, b string) int { return cmp.Or(cmp.Compare(at[a], at[b]), strings.Compare(a, b)) }), nil
}

func (o *opening) loadResumes() error {
	o.resumes = []resume{}
	collect := func(path, content string, vouched bool) {
		branch := ""
		for line := range strings.Lines(content) {
			if name, is := strings.CutPrefix(line, "Branch:"); is && branch == "" {
				branch = strings.TrimSpace(name)
			}
			if strings.HasPrefix(line, "Resume:") {
				o.resumes = append(o.resumes, resume{path, line, branch, vouched})
			}
		}
	}
	for _, name := range o.local {
		path := folder + "/" + name
		content, err := o.read(place{path: path})
		if err != nil {
			return err
		}
		collect(path, content, true)
	}
	// A private one written in another folder of the project is the user's own too.
	folders := o.folders
	if folders == nil {
		var err error
		if folders, err = o.checkouts(); err != nil {
			return err
		}
	}
	for _, c := range folders {
		if c.path == o.top {
			continue
		}
		for _, name := range o.privateOf(c.path) {
			path := folder + "/" + name
			content, err := (&repo{top: c.path}).read(place{path: path})
			if err != nil {
				o.cannotRead(c.path, err)
				continue
			}
			collect(path, content, true)
		}
	}
	head, err := o.objects.commit("HEAD") // on no branch, after a close-out
	if err != nil {
		return err
	}
	ours, others := []string{head, o.mainID}, []string{}
	for _, one := range o.refs {
		if strings.HasPrefix(one.name, localRefs) {
			ours = append(ours, one.id)
		} else {
			others = append(others, one.id)
		}
	}
	type dir struct{ name, path string }
	seen := map[string]bool{} // ours go first, so a copy that is vouched for is the one that counts
	for i, commits := range [][]string{ours, others} {
		var dirs []dir
		for _, id := range commits {
			if id != "" {
				dirs = append(dirs, dir{id + ":" + folder, folder})
			}
		}
		// Folders inside it count too: some projects file old handoffs away.
		for len(dirs) > 0 {
			var names []string
			for _, d := range dirs {
				names = append(names, d.name)
			}
			if err := o.objects.load(names); err != nil {
				return err
			}
			var inner, files []dir
			var blobs []string
			for _, d := range dirs {
				got, _ := o.objects.get(d.name)
				if seen[got.id] {
					continue
				}
				seen[got.id] = true
				for _, e := range got.entries() {
					path := d.path + "/" + e.name
					if e.folder {
						inner = append(inner, dir{e.id, path})
					} else if strings.HasSuffix(e.name, ".md") && !e.link && !seen[path+"\x00"+e.id] {
						seen[path+"\x00"+e.id] = true
						files = append(files, dir{e.id, path})
						blobs = append(blobs, e.id)
					}
				}
			}
			if err := o.objects.load(blobs); err != nil {
				return err
			}
			for _, f := range files {
				got, _ := o.objects.get(f.name)
				collect(f.path, string(got.data), i == 0)
			}
			dirs = inner
		}
	}
	return nil
}

// ClosedBy is the handoff that closed a session, as a path in the project, or "". A
// resumed conversation is either one from the archive, closed near the top of its window,
// or one that only a restart interrupted, and the host says "resume" for both.
// unvouched says that the only handoffs naming it are on branches of the remote that
// nobody merged: anybody who can push could have written them.
func ClosedBy(project, session string) (path string, unvouched bool, err error) {
	if session == "" {
		return "", false, nil
	}
	if _, err := base.StateDir(project); err != nil {
		return "", false, nil // no repository, so no handoffs either
	}
	r, err := openRepoAt(project)
	if err != nil {
		return "", false, err
	}
	defer r.close()
	if err := r.loadRefs(); err != nil {
		return "", false, err
	}
	if r.resolveMain("") != nil {
		r.main, r.mainID, r.mainName = "", "", "" // then only this machine's branches are vouched for
	}
	o := &opening{repo: r}
	if o.local, _, err = r.localHandoffs(); err != nil {
		return "", false, err
	}
	c, err := o.closing(session)
	if err == nil && len(c.all) > 1 {
		c.vouched, err = o.lastOf(c.all)
	}
	if err == nil && c.vouched == "" && len(o.broken) > 0 {
		err = base.Failf("%s", strings.Join(o.notices, "; "))
	}
	return c.vouched, c.vouched == "" && c.other != "", err
}
