package handoff

import (
	"path/filepath"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

const (
	localRefs  = "refs/heads/"
	remoteRefs = "refs/remotes/origin/"
	folder     = "docs/handoff"
)

type ref struct {
	name, id string
	points   string // the ref it is an alias of, as refs/remotes/origin/HEAD is
}

// branch is the bare name of a branch here or on origin, "" for any other ref.
func (one ref) branch() string {
	name, is := strings.CutPrefix(one.name, localRefs)
	if !is {
		name, is = strings.CutPrefix(one.name, remoteRefs)
	}
	if !is || name == "HEAD" {
		return ""
	}
	return name
}

// repo is what one run knows about the project: read once, asked many times.
type repo struct {
	top     string // the root of this checkout
	gitDir  string // git's own folder for this checkout
	state   string // relevio's folder inside git's, shared by every worktree
	config  map[string]string
	here    string // the branch checked out, "" on a detached HEAD
	refs    []ref
	ids     map[string]string // commit of each ref
	objects *objects

	main     string // the integration branch as it was given, "" when there is none
	mainID   string
	mainName string // the bare branch name behind it
	badMain  string // what the panel found set as main and is not a branch
	unborn   bool   // no commits at all

	lanes   map[string]lane
	commits map[string][]string // memo of unmerged
	trees   map[string][]place  // memo of handoffsAt
	past    *mainPast           // memo of pastOfMain
	linked  map[string]bool     // the blobs that handoffsAt found to be symbolic links
}

func openRepo() (*repo, error) { return openRepoAt("") }

func openRepoAt(dir string) (*repo, error) {
	r := &repo{linked: map[string]bool{}, lanes: map[string]lane{}, commits: map[string][]string{}, trees: map[string][]place{}}
	var outside error
	err := each(4, func(i int) (err error) {
		var out string
		switch i {
		case 0:
			out, outside = base.Git(dir, "rev-parse", "--show-toplevel", "--absolute-git-dir")
			r.top, r.gitDir, _ = strings.Cut(out, "\n")
		case 1:
			r.state, err = base.StateDir(dir)
		case 2:
			out, err = base.Git(dir, "config", "--list", "--null")
			r.config = parseConfig(out)
			if err != nil {
				return base.Failf("git could not read its configuration: %v", err)
			}
		case 3:
			out, _ = base.Git(dir, "symbolic-ref", "-q", "HEAD")
			r.here = strings.TrimPrefix(out, localRefs)
		}
		return err
	})
	if outside != nil {
		if base.ExitCode(outside) == -1 {
			return nil, base.Failf("git could not be started: %v", outside)
		}
		return nil, base.Failf("not inside a git repository. relevio keeps its handoffs in git: run 'git init' in the project folder (or open the session inside the repository) and try again.")
	}
	r.objects = newObjects(r.top)
	return r, err
}

func (r *repo) close() { r.objects.close() }

// parseConfig reads "key\nvalue\0" records. Git lists the widest scope first, so
// the last value of a key is the one that holds. A key with no value is "true".
func parseConfig(out string) map[string]string {
	config := map[string]string{}
	for _, record := range strings.Split(out, "\x00") {
		key, value, given := strings.Cut(record, "\n")
		if !given {
			value = "true"
		}
		config[key] = value
	}
	return config
}

func (r *repo) hasRemote() bool {
	for key := range r.config {
		if strings.HasPrefix(key, "remote.") && strings.HasSuffix(key, ".url") {
			return true
		}
	}
	return false
}

// loadRefs is a step of its own because the opening fetches first.
func (r *repo) loadRefs() error {
	out, err := base.Git(r.top, "for-each-ref", "--format=%(refname) %(objectname) %(symref)", "refs/heads", "refs/remotes")
	if err != nil {
		return base.Failf("git could not list the branches: %v", err)
	}
	r.refs, r.ids = nil, map[string]string{}
	for line := range strings.Lines(out) {
		f := base.Words(line)
		if len(f) < 2 {
			continue
		}
		// Everything later treats an id as safe to hand to git as an argument.
		if !isHash(f[1]) {
			return base.Failf("git listed a branch whose commit is not a hash: %s", base.Safe(f[0]))
		}
		one := ref{name: f[0], id: f[1]}
		if len(f) > 2 {
			one.points = f[2]
		}
		r.refs = append(r.refs, one)
		r.ids[one.name] = one.id
	}
	return nil
}

// file is the path on disk of a path inside the repository.
func (r *repo) file(path string) string { return filepath.Join(r.top, filepath.FromSlash(path)) }

// log runs git log, whatever the user's own settings add to its output, and with
// real folder names ("diseño") instead of git's escapes.
func log(dir string, args ...string) (string, error) {
	out, err := logOf(dir, nil, args...)
	return strings.TrimRight(string(out), "\r\n"), err
}

// logOf is log with raw output and a list of commits on its standard input. Whatever
// the user set for merges, -m means each parent on its own.
func logOf(dir string, commits []string, args ...string) ([]byte, error) {
	var stdin []byte
	if commits != nil {
		stdin = []byte(strings.Join(commits, "\n") + "\n")
		args = append([]string{"--stdin"}, args...)
	}
	return base.GitBytes(dir, stdin, append([]string{"-c", "log.showSignature=false", "-c", "log.diffMerges=separate", "-c", "core.quotePath=false", "log"}, args...)...)
}
