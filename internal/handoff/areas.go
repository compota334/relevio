package handoff

import (
	"bufio"
	"slices"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

func runAreas(out *bufio.Writer, args []string) error {
	if len(args) == 0 || args[0] == "" {
		return base.Failf("no commit range given (usage: relevio-areas.sh <first>..<last>, or: none)")
	}
	commits := args[0]
	if commits == "-h" || commits == "--help" {
		return errHelp
	}
	r, err := openRepo()
	if err != nil {
		return err
	}
	areas, found := r.areasOfRange(commits)
	if !found {
		return base.Failf("the range %s does not resolve in this repository (rebased or squashed history?), so Areas cannot be derived from it. Set the field by hand, or to \"none\".", printable(commits))
	}
	out.WriteString(areas + "\n")
	return nil
}

// areasOfRange derives the Areas value of "first..last", which includes first.
// It answers false when the hashes are gone, as after a rebase, so that nobody
// invents a value.
func (r *repo) areasOfRange(commits string) (string, bool) {
	if commits == "none" {
		return "none", true
	}
	first, _, _ := strings.Cut(commits, "..")
	last := commits
	if i := strings.LastIndex(commits, ".."); i >= 0 {
		last = commits[i+2:]
	}
	var ids [3]string
	each(3, func(i int) error {
		name := [3]string{first + "^{commit}", last + "^{commit}", first + "^{commit}^"}[i]
		ids[i], _ = base.Git(r.top, "rev-parse", "--verify", "-q", name)
		return nil
	})
	if ids[0] == "" || ids[1] == "" {
		return "", false
	}
	args := []string{"--format=", "--name-only", ids[1]}
	if ids[2] != "" { // a root commit has no parent to leave out
		args = append(args, "^"+ids[2])
	}
	paths, err := log(r.top, args...)
	return areasOfPaths(paths), err == nil
}

// areasOfCommits is the same for a list of commits, which is what a session
// really has: a teammate's commit pulled in half way sits between its own.
func (r *repo) areasOfCommits(ids []string) (string, error) {
	if len(ids) == 0 {
		return "none", nil
	}
	paths, err := base.GitBytes(r.top, []byte(strings.Join(ids, "\n")+"\n"),
		"-c", "log.showSignature=false", "-c", "core.quotePath=false", "log", "--no-walk=unsorted", "--format=", "--name-only", "--stdin")
	if err != nil {
		return "", base.Failf("git could not list the files of this session's commits: %v", err)
	}
	return areasOfPaths(string(paths)), nil
}

const areasWide = 12

// areasOfPaths keeps the first two levels of each path, or only the first when a
// session touched so much that the row could not be read.
func areasOfPaths(paths string) string {
	var areas []string
	for line := range strings.Lines(paths) {
		parts := strings.SplitN(strings.TrimRight(line, "\r\n"), "/", 3)
		if area := strings.Join(parts[:min(2, len(parts))], "/"); area != "" {
			areas = append(areas, area)
		}
	}
	if len(areas) == 0 {
		return "none"
	}
	slices.Sort(areas)
	if areas = slices.Compact(areas); len(areas) > areasWide {
		for i := range areas {
			areas[i], _, _ = strings.Cut(areas[i], "/")
		}
	}
	// A folder name is somebody's text: one that hides something would make a
	// header that relevio itself then refuses.
	return printable(joined(areas))
}
