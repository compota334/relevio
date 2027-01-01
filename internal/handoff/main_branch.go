package handoff

import (
	"os"
	"regexp"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

// Everything the board reports (merged, open, ahead) is measured against the
// integration branch, and there is no fallback to a guess: if it cannot be
// found, the run stops and says how to name it. In order: an explicit --main,
// the environment, the project's own recorded answer, the remote's default
// branch. The recorded one is what keeps a project with no remote from having to
// be told again on every run.
func (r *repo) resolveMain(arg string) error {
	source := "--main"
	r.main, r.mainID, r.mainName, r.unborn = arg, "", "", false
	if r.main == "" {
		r.main, source = os.Getenv("RELEVIO_MAIN"), "RELEVIO_MAIN"
	}
	if r.main == "" {
		r.main, source = r.config["relevio.main"], "git config relevio.main"
	}
	if r.main == "" {
		return r.defaultMain()
	}
	if movingTarget(r.main) {
		return base.Failf(`relevio was told the main branch is '%s', which is not a branch at
  all: it names wherever a checkout happens to be standing, or where a ref used
  to point, and both move as you work. Comparing against a moving target would
  report the same work as finished one day and unfinished the next.

  Name the branch itself, for example:

    git config relevio.main main

  (if it was recorded before, 'git config --unset relevio.main' clears it).`, base.Safe(r.main))
	}
	var full string
	if err := each(2, func(i int) (err error) {
		if i == 0 {
			r.mainID, err = base.Git(r.top, "rev-parse", "--verify", "-q", r.main+"^{commit}")
			return err
		}
		full, _ = base.Git(r.top, "rev-parse", "--symbolic-full-name", r.main)
		return nil
	}); err != nil {
		return base.Failf("integration branch '%s' does not resolve to a commit. It came from %s.", base.Safe(r.main), source)
	}
	r.mainName = r.main // a tag or a commit: no branch carries that name
	if name, is := strings.CutPrefix(full, localRefs); is {
		r.mainName = name
	} else if rest, is := strings.CutPrefix(full, "refs/remotes/"); is {
		if _, name, is := strings.Cut(rest, "/"); is {
			r.mainName = name
		}
	}
	return nil
}

// HEAD and its relatives resolve fine, which is exactly the danger: relevio's own
// close-out leaves worktrees on a detached HEAD, so the board would compare with a
// different commit each day. So does everything written @{...}, which is where a
// ref pointed some steps ago, except the aliases of the branch tracked on the
// remote, which are a fine answer.
func movingTarget(ref string) bool {
	for _, alias := range []string{"@{u}", "@{upstream}", "@{push}"} {
		if strings.HasSuffix(ref, alias) {
			return false
		}
	}
	return strings.Contains(ref, "@{") || regexp.MustCompile(`^(HEAD|@)([~^].*)?$`).MatchString(ref)
}

var plainRef = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

func (r *repo) defaultMain() error {
	// A repository with no commits has no lane that could be open. It is a real
	// state (a new project closing its first session), not a missing ref.
	if len(r.refs) == 0 {
		r.unborn = true
		return nil
	}
	full := remoteRefs + "main"
	if r.ids[full] == "" {
		full = ""
		for _, one := range r.refs {
			if one.name == remoteRefs+"HEAD" {
				full = one.points
			}
		}
	}
	if full != "" {
		r.main, r.mainID = strings.TrimPrefix(full, "refs/remotes/"), r.ids[full]
		r.mainName = strings.TrimPrefix(full, remoteRefs)
		return nil
	}
	if r.hasRemote() {
		return base.Failf(`relevio needs to know this project's MAIN branch: the one that holds
  the finished work, which the others are eventually merged into. It looked for
  refs/remotes/origin/main and there is none.

  If the remote simply has not been read yet, 'git fetch origin' may be all it
  takes. If this project's main branch has another name, say it once and every
  future session will use the answer:

    git config relevio.main origin/master

  That line is for a whole project. To answer for one run only, without
  recording anything, add --main <ref> to the command instead.`)
	}
	// The hint ends up in a command to copy, and git allows shell syntax in names.
	hint, note := r.here, "(that is the branch you are on, and it is usually the right one.)"
	if !plainRef.MatchString(hint) {
		why := "the branch you are on has special characters in its name"
		if hint == "" {
			why = "this checkout is not on a branch right now"
		}
		hint = "<the name of your main branch>"
		note = "(" + why + ", so relevio cannot suggest one:\n  put the name of your project's main branch there.)"
	}
	return base.Failf(`relevio needs to know this project's MAIN branch: the one that holds
  the finished work, which the others are eventually merged into. It compares
  every branch against that one to tell open work from work that is already
  done, and it will not guess, because guessing wrong would report unfinished
  work as finished.

  This repository has no remote, so there is nowhere to read it from. Say it
  once and every future session in this project will use the answer:

    git config relevio.main %s

  %s

  That line is for a whole project. To answer for one run only, without
  recording anything, add --main <branch> to the command instead.`, hint, note)
}
