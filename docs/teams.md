# relevio for teams

Part of the [relevio](../README.md) documentation. How several developers and
agents share one handoff history: one lane per branch, a generated board,
computed headers, the surface trace, and worktrees.

## One lane per branch, and a board for the team

A handoff is committed like any other file, so it lands on whatever branch the
session was working on. With one dev on one branch that is invisible. With a
team it is the whole problem: the newest handoff in the repo belongs to
whoever closed last, which is usually not you, and it is often not even in
your working tree.

So relevio does not have "the latest handoff". It has **one lane per branch**,
plus a board listing the lanes. `relevio-index.sh` builds it from the header of
every handoff at the tip of every branch, and it has two parts:

- **Active lanes**: one row per branch that still has open work (it exists and
  is not merged into `origin/main`), with the dev who owns it, the areas it
  touches and how far ahead of main it is. This is the team board.
  "Merged" and "ahead" are measured by content (`git cherry`), not by commit
  hash, so a PR merged with "Rebase and merge" leaves the board even though
  its commits reached main under new hashes. A squash merge folds the
  commits into one that matches none of them, so a squashed branch stays on
  the board until it is deleted.
- **Catalog**: every session ever closed, on any branch, oldest first.
- **Needs fixing** (only when there is something to fix): handoffs whose
  header is malformed and that exist only on OTHER developers' branches. They
  are left out of the catalog until their owner fixes them, and they do not
  stop the index. A malformed handoff in your own working tree, on the branch
  you have checked out, or on main still stops it, naming the file and the
  field: that one is yours to fix. Before v0.24.5 any malformed handoff anywhere
  stopped everyone, so one developer's slip froze the board for a whole team.

`/kickoff` does not show the board: it tells you when somebody else's open work
touches yours, and the board is there when you ask for it. It reads the latest
handoff of **your** branch. A brand new branch has none, so it reads main's last handoff and says in plain words that it is
doing so, instead of handing you a stranger's lane as if it were yours.

The file is generated and lives inside `.git` (`relevio/INDEX.md`), so it never
shows up as a change, never conflicts, and is never somebody else's stale copy:
it is a view of the repository as you last fetched it. The script says where it
wrote it. To read it on GitHub, run `git config relevio.publishIndex true` once in
the clone that publishes it: the script then writes `docs/handoff/INDEX.md`, to be
committed. If git ever reports a conflict there, run the script again and commit
the result.

Reading a handoff once is enough: relevio remembers each version by git's own
content hash, in `.git/relevio/handoffs.cache`. Delete it whenever you like; the
next run builds it again.

## The header is computed, not typed

Six of the nine header fields are facts, and agents writing them by hand got
them wrong in ways no parser can catch: copying the previous handoff's header
as a template, not knowing where their own session began, spelling the dev's
name differently each time, and taking the session id from "the newest
transcript in the project folder", which is the OTHER conversation whenever two
are open in one project. A wrong id is worse than a typo: it makes a live
session look archived the next time it is resumed.

So the session-start hook tells the agent its session id (the host's payload
carries it) and records, once per session, the time and the commit it started
on. The record lives in git's own directory (`.git/relevio/sessions/`), so it
is never committed and every worktree of the clone sees it; a restart keeps the
first record. At close-out `relevio-header.sh <session-id>` turns that into:

| Field | Where it comes from |
|-------|---------------------|
| `Date` | today |
| `Dev` | `git config relevio.dev`, set once per clone. Without it, the name on your last handoff, else git's `user.name`, and the script says which it used |
| `Branch` | the branch checked out (a detached HEAD is refused) |
| `Commits` | the commits on that branch that you committed since the session began; teammates' commits pulled in meanwhile are left out |
| `Areas` | the paths those commits touched |
| `Resume` | `claude --resume <id>`, or the `sess_` id on ZCode |

The agent writes only `Session`, `Topics` and `Summary`, which the script
prints as `<fill in: ...>` placeholders; the index refuses a header that still
holds one. A session that began before v0.24.5 has no record and no id line:
the script says so, and the agent asks the user for the start (`--since`) and,
if needed, records no id (`--no-session-id`) in the open.

One trade-off, stated plainly: a handoff survives only while git can reach it.
Delete an unmerged branch and its handoff leaves the index with it. Push and
merge, or lose it. That was already true when the index was hand-written, since
the row lived on that branch too.

## Repositories without a remote

The board measures "merged" and "ahead" against an integration branch, and by
default that is `origin/main`. A repository with no remote has none, so relevio
asks once and the repository remembers:

```bash
git config relevio.main main
```

Every later session uses it. relevio never guesses this: which branch the work
integrates into is a decision, not something to infer from the branch list. It
also refuses `HEAD` and its relatives as an answer, whichever way they were
supplied: they name wherever a checkout is standing right now, so the board
would compare against a different commit each day. This matters here more than
it sounds, because relevio's own close-out leaves worktrees on a detached HEAD. A
one-off override is `--main <ref>` or the `RELEVIO_MAIN` environment variable,
and both win over the recorded value.

## Tracing who touched a surface

The other half of the problem is time, not just branches. When you open a new
branch you are usually about to edit code that other sessions, on other
branches, touched weeks ago. Their reasoning is in their handoffs, and you have
no way to know which ones. `relevio-trace.sh` answers exactly that:

```
$ bash .claude/scripts/relevio-trace.sh src/auth

## src/auth

| Kind      | Branch      | Handoff / tip                | Dev  | Commits touching | Note           |
|-----------|-------------|------------------------------|------|------------------|----------------|
| OPEN WORK | `feat-sso`  | origin/feat-sso              | ANA  | 6                | collision risk |
| handoff   | `main`      | 2026-08-17_auth-rewrite.md   | NICO | 11               | merged         |
```

`handoff` rows are past sessions whose commit range touched
that path: read them before you undo their reasoning. `OPEN WORK` rows are
unmerged branches changing the same surface right now, which is the collision
you cannot see from your own branch because their commits are not in main and
therefore not in yours either. A `THIS BRANCH` row is your own open work, shown
so the count is complete: it is not a collision. `/kickoff` has the agent run this before its first
edit, for the files your task needs, and tell you only if somebody is there.

## Worktrees and parallel sessions

Running parallel sessions in git worktrees is fully supported, with one rule:
git allows a branch to be checked out in only ONE worktree, so a finished
session must not keep its branch hostage. The close-out handles it: after the
final commit and push, a session running in a worktree runs `git switch
--detach`. That frees the branch instantly for future sessions, while the
worktree directory stays alive, pinned at the session's final commit, so the
closed conversation can still be revisited with its exact code state. If a
closed session is later asked to write more code anyway, it must not commit on
that detached HEAD (such commits belong to no branch): it creates a fresh
worktree or asks first. On the opening side, `/kickoff` names the
folder when the branch your last work sits on is open in another worktree
(open the session there: git will not check it out twice), and lists every
worktree holding uncommitted files, so work left behind in another folder
shows up at the start. Those files are named for the user to decide about,
never touched.

A session can also stop without handing off: the connection drops, the laptop
closes. Its conversation still holds everything, so the next opening names it,
with `claude --resume <id>` ready to copy. That happens only when it left commits
that are not on main or files nobody committed, no later handoff covers it, and
nobody has it open. `relevio-open.sh --dismiss <id>` silences one for good.
