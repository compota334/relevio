---
description: Close a session - write the dated handoff, regenerate the lane index, hand over the close-out steps
---

This command runs when the USER asks for it, or when a relevio message told
you in those words to close the session. Finishing a task is not one of those
reasons. If you reached this on your own initiative, stop and ask the user
first: a session with window left is worth keeping, and a handoff nobody
wanted costs them the rest of it.

Before writing anything, close this session's agents. One that already finished
needs nothing. For each one still running:

1. Tell it to save its work and to stop its own background tasks. In a folder of
   its own, that is a commit, and a push if the project has a remote. In THIS
   session's folder it commits nothing: it tells you which files it changed, and
   you commit them with your own work.
2. Check it yourself, do not take its word: in its own folder,
   `git status --short` prints nothing and no commit is left unpushed; in yours,
   the files it named are there.
3. Stop it. If its folder is a worktree made for it and its work is already in your
   branch, remove the folder: `git worktree remove <folder>`, never with `--force`.
   If git refuses, leave it, and name it in the handoff.

If other sessions that you lead go on working, keep the clock that watches them:
it stops in "Passing the control", below, and not before (if you work alone,
where `relevio-alone.sh close` says or, with nobody to pass to, before its `end`).

Then stop this session's own timers (wake-ups, loops, scheduled prompts) and
background tasks (scripts, servers, watchers), except a job the user wants left
running. The next session has to be able to take that one over, so it goes first
under "Pending": what it does, its process number, how to check on it, how to
stop it, and when it is over. A timer cannot be handed over, because it dies with
this conversation: write what it was for, and the next session sets its own. What
an agent left half done goes in the handoff, with its branch. If one will not
save or stop, tell the user which one and what is at risk, and wait. If nobody is there to answer, write the handoff
anyway, with that agent, its branch and the risk first under "Pending". Never
give the close-out commands while an agent is running.

Write a handoff for the next agent: you are passing the baton. Sessions close
BEFORE auto-compact so the conversation keeps its full context and stays
reopenable; the handoff is the written memory the next session starts from.

The folder is `docs/handoff/` (create it if it does not exist).
Naming: `YYYY-MM-DD_<short-title>.md`, where `<short-title>` is a short
kebab-case slug of what the session did, the SAME title the session name
carries (postmortem-style: date plus topic). No author and no "handoff"
suffix in the filename: the folder already says what it is, and the author
belongs in the metadata header below. Only if that exact filename already
exists (same date, same title), append the next letter in alphabetical order
(`_B`, `_C`, ...) to keep them ordered.

Start the file with its metadata header. A script parses it to build the
library index: one `Key: value` line per field, nothing else in the block,
and anything you want to explain goes in the body rather than in a field.
Do not write the header by hand, and never copy it from an earlier handoff:
relevio computes the mechanical fields for you.

    S=<the path from relevio's "WHERE THE SCRIPTS ARE" line>
    bash "$S/relevio-header.sh" <session-id>

`<session-id>` is the id relevio gave you at session start, on the line
beginning "SESSION ID". Run it once the session's work is committed (the
handoff goes in a commit of its own right after), so that the
range ends at your last real commit. The script prints the header's
nine lines, and below them the outline of the body:

    Session: <fill in: ...>
    Date: YYYY-MM-DD
    Dev: NAME
    Branch: <the branch checked out here>
    Commits: <first>..<last>, or none
    Areas: <the paths those commits touched>, or none
    Resume: claude --resume <session-id>
    Topics: <fill in: ...>
    Summary: <fill in: ...>

Send its output straight into the new file (`... > docs/handoff/<file>`), so
nothing is retyped, and replace only the three `<fill in: ...>` values:
`Session` (see below), `Topics` (comma-separated lowercase tags) and
`Summary` (one line, with no vertical bar character). The index refuses a
header that still holds a placeholder.

The other six are facts, so they come from git and from relevio's record of
when this session began: `Commits` holds the commits you made on this branch
since then, and `Areas` the paths they touched, which is what lets a future
session on another branch discover that you were here. `Resume` is built from
the id, and it lets anyone (human or operator agent) reopen this exact
conversation later, from this project's root, with its full context intact.

When the script warns that something is STILL RUNNING (Linux only), deal with it
before going on: stop it, or hand it over as said above.

When the script stops, it says what is missing, and the answer comes from the
user, not from a guess:
- no dev name anywhere: ask the user for their short name and record it once for
  this clone with the `git config relevio.dev <NAME>` line the script prints;
- no "SESSION ID" line in your context, or no record of when the session
  began (both mean it started before relevio v0.24.5): ask the user when the
  session started and rerun with `--since "<date>"`, adding
  `--no-session-id` if there is no id;
- a detached HEAD: switch to the branch the work lives on first.

When the script says it took `Dev` from somewhere, tell the user in one line.

If nobody is there to answer (an unattended run), a handoff with a stated doubt
is worth more than none: for a missing start, give `--since` the time your
conversation began, as well as you can tell, and write under `## Not verified`
that it is an estimate. Never invent the `Dev` name.

`Session` is the exact name this conversation will get with `/rename`: `DD-MM-YY`
plus the same title words as the filename. It ties the handoff to
the conversation in the Claude Code session list, so anyone reading the
handoff later can find and reopen the original conversation, with its full
context, for questions.

Then write the body. The script printed its outline under the header: a first
page of five fixed headings, and `## Detail`. The next session is shown the
first page whole and opens the detail only when it needs it, so the first page
has to stand on its own. Keep the headings in English, exactly as printed, and
write the text under them in the language this project's handoffs use. Where
there is nothing to say, write "None" rather than inventing something: an empty
heading looks forgotten.

- `## Where it stands`: two or three sentences a person could read cold.
- `## Pending, in order`: numbered, the next thing first, each with enough to
  start on it. Include what you postponed.
- `## Decided by the user`: what they decided, each with their own words quoted
  and the question it answered. The next session must not reopen these.
- `## Do not try again, and why`: approaches you ruled out and the reason the
  obvious fix does not work. It is what costs the next session most to
  rediscover.
- `## Not verified`: what you believe but did not check, and what was never run.

Keep apart what you checked from what you think, and say "it is not clear"
instead of guessing. Do not retell what git already tells: name the commit.

- `## Detail`: as long as it needs to be, and no longer. The general context,
  what was done (with commit hashes) and how it was checked, the main files, the
  couplings you only noticed after reading several of them, the lessons that took
  several attempts (only real ones; never invent one), and the state git does not
  capture. Use `###` headings inside it.

If you received a previous handoff, carry over what is still open or still
true, so the next session does not have to read two. Do not repeat what relevio
or the project's CLAUDE.md already says: the next agent reads those too.
Handoffs ACCUMULATE: never delete or overwrite older ones (that is why they
carry dates); yours becomes the new starting point and the old ones remain as
history.

Keep the whole file plain text. When you paste a log or test output, strip
its terminal color codes and any other control characters: the index refuses
a handoff that carries them, body included, because they can show a human
reviewer something different from what the next agent reads.

Also record any operational state that git does not capture: services or jobs
left running, which database or environment is the source of truth right now,
and any long process in progress with the information needed to resume it.

If the opening showed a `STATE` block, the project keeps its state in
`docs/STATE.md`, and only the session named there under "In charge" writes in it.
- **You are not that session:** do not touch the file. Start each item under
  "Pending, in order" with the ID of its row, or with "new:" if it has none.
- **You are:** bring it up to date now, in the same commit as the handoff. Delete the
  rows of what is done, move what the user answered to "In force" with their words,
  delete what that replaces, and change "Updated". Every item under "Pending, in
  order" starts with the ID of its row. Then, until it says it is up to date:

      bash "$S/relevio-state.sh" check --closing <session-id>

After writing the handoff, run the index script. It checks the header you just
wrote, and rebuilds the library index from the header of every handoff on every
branch. The index is generated and lives inside `.git`, so there is nothing to
commit and nothing to edit, unless this project publishes it (then the script
says it wrote `docs/handoff/INDEX.md`: commit that file too).

    S=<the path from relevio's "WHERE THE SCRIPTS ARE" line>
    bash "$S/relevio-index.sh"

`$S` is the path relevio named at session start, on the line beginning "WHERE
THE SCRIPTS ARE". Use it verbatim rather than deriving it from an environment
variable: on some hosts (ZCode, measured) the shell your Bash tool opens has
none. If that line is missing from your context, find the directory with the
fallback loop in the kickoff command, and if nothing is found say so and stop
instead of concluding the install is out of date. The script FAILS LOUD naming
the file and the field when a header is malformed. If it fails on the handoff you
just wrote, fix that header and rerun. If it fails on somebody else's handoff,
tell the user and leave the file alone; if the message says the header
predates v0.22, the fix is `relevio-migrate.sh` (same `$S`), which is the
user's call, not yours.

Finally, close with LITERAL instructions the user can copy (assume an
inexperienced user):
1. Commit and push all verified work and the handoff together (if the machine
   has more than one GitHub account, check first that the active one is correct
   for this repo). If the index script said it wrote `docs/handoff/README.md`,
   or that an old `docs/handoff/INDEX.md` has to leave git, do that in the same
   commit and tell the user in one line. This push is what makes the handoff
   visible to the next session, so it MUST happen before the later steps. Say
   which branch you pushed to. In a project that publishes the index, a rebase
   may report a conflict on INDEX.md: do not resolve it; run the index script
   again, `git add docs/handoff/INDEX.md`, and continue the rebase.
2. If this session runs inside a git worktree (check: the path from
   `git rev-parse --git-dir` contains `/worktrees/`), release the branch NOW,
   AFTER the push succeeded: run `git switch --detach`. Git allows a branch to
   be checked out in only one worktree, so without this the branch stays
   locked for every future session. Detaching frees it instantly while the
   worktree directory stays alive, pinned at this session's final commit, so
   this conversation remains revisitable. Tell the user you did it.
3. The dated name says that a session is CLOSED, so it comes last: only when
   nothing of this session is running and no question of it waits for an answer
   here (one written under pending in the handoff does not count).
   Check it, in a command of its own: `bash "$S/relevio-header.sh" --closed <session-id>`
   names the processes still running, also the ones your agents started. Until
   it finds none but what the handoff names, it keeps the name it has. If it
   started other sessions that go on working, do "Passing the control", below,
   first: until then they keep waking this one, and archiving it can take them
   along.
4. If you are working alone (relevio said the user is away), nobody would copy
   anything: run `bash "$S/relevio-alone.sh" close`, follow it, and skip the rest.
   Otherwise, close with TWO commands, and put EACH in its own fenced code block so the
   user copies it in one click, never buried inline in a sentence:
   - To rename this session: say "Copy and paste this into this same chat and
     press Enter:" then a code block with `/rename <the exact Session name from
     the header>`. If your host gives you a tool that renames this session, use it
     yourself instead, and leave this block out.
   - To open the next one: say "Then close this conversation, open a NEW one, and
     paste this as the first message:" then a code block with just
     `/relevio:kickoff` (it already finds and reads the latest handoff on its
     own). Apart from the block, state the branch this session worked on and the
     handoff file, so the next session can reconcile even if it opens on a
     different branch: e.g. "This session worked on branch `<branch>` (handoff
     `docs/handoff/<file just created>`); /relevio:kickoff will read it and
     confirm the branch with you before continuing."

HOST NOTE (ZCode): if this session runs inside ZCode rather than Claude Code,
adapt the close-out. ZCode registers plugin commands WITHOUT the prefix, so
the kickoff command there is `/kickoff` (never `/relevio:kickoff`). ZCode
calls sessions "tasks" and has no `/rename` command, but unlike Claude Code
YOU can rename the task yourself: the title lives in ZCode's local database,
and the current task is the newest session row for this project directory.
Skip the /rename code block and run this instead (put the exact `Session`
name from the header as the second argument; avoid apostrophes in it):

    python3 -c "
    import sqlite3, os, sys, time
    con = sqlite3.connect(os.path.expanduser('~/.zcode/cli/db/db.sqlite'), timeout=5)
    con.execute('PRAGMA busy_timeout=5000')
    row = con.execute('SELECT id, title FROM session WHERE directory=?'
                      ' ORDER BY time_updated DESC LIMIT 1', (sys.argv[1],)).fetchone()
    assert row, 'no ZCode session found for this directory'
    cur = con.execute('UPDATE session SET title=?, time_title_updated=? WHERE id=?',
                      (sys.argv[2], str(int(time.time()*1000)), row[0]))
    con.commit()
    assert cur.rowcount == 1, 'expected 1 row, got %d' % cur.rowcount
    print('renamed', row[0], 'from', repr(row[1]), 'to', repr(sys.argv[2]))
    " "$PWD" "26-08-26 example-title"

   FAIL LOUD: if the script errors, or the printed OLD title does not look
   like this conversation's current title (with two ZCode tasks open in the
   SAME project the newest row can be the other one), do NOT retry blindly:
   tell the user to rename manually (right-click the task -> Rename task)
   with the exact `Session` name. The `sess_...` id the script prints is
   the same id relevio gave you at session start, which `relevio-header.sh`
   records in the `Resume:` line (`claude --resume` does not apply on ZCode:
   the conversation reopens from ZCode's task list).

## Passing the control

Only with the user there (if you work alone, 'relevio-alone.sh close' says how), and
when this session leads others that go on working, or the user wants a new one to
lead. Do it yourself, in this order: nothing is left without somebody in
charge, and the user has nothing to chase.

1. In the handoff, under "Pending", name each session that goes on: its title,
   its id (the one that your host's tool for messages takes, which may not be the
   one of `Resume`), its branch, what it is doing and what it will deliver. Push it.
2. Open the new one, in the user's list, never as a subagent, with the kickoff
   command, the branch and the handoff. If the user prefers to open it, or your
   host cannot, give them that first message, and find it in the list yourself. Name
   it for what it leads, in their language, if your host lets you, so that nobody
   writes to another `/kickoff`. The dated name is only for the close.
   Write to it: it takes the control, and it answers when it has it. Give it your
   own id as that tool takes it too, and never one made from the id of `Resume`.
3. Until it answers, keep your clock and your name. Nobody else is looking. If it
   has not answered when the clock wakes you, look at it, and tell the user what
   it waits for.
4. Then, for each session that goes on: tell it that it reports to the new one,
   by its id, each time it ends or needs something, since the host will not tell
   the new one by itself, and that it writes no more here: each message spends the
   window that this session keeps free to answer the user. Then detach it from this one. If that is refused, ask
   it to detach itself. Detach the new one too, and tell it that the others know.
5. Look at the list. If one is still under this one, tell the user which, and not
   to archive this session yet: it could take that one along. Then stop your clock
   and go on with the close. Do not give the user the `/kickoff` block: name the
   session that leads now, or there would be two.

**If you are one of those that report to another**, and your work goes on in a new
session: tell the one that leads which one replaces you, and tell the new one who
leads, both by their id. Otherwise it goes on writing to you.

The new one cannot put them under itself: only the user can, in the list, and it
changes only how it looks.

## After the close

A closed session still answers. When the user writes here again, even months
later, to ask why something was done, tell them: the part of the window left free
is for that. If what wakes you is not the user (a message from another agent, a
clock, a task that ended), start no work: say in one line that this session is
closed and which handoff goes on.

After this close-out, if the user asks you to write or edit MORE code in this
same session: do NOT code in place. If you detached in step 2 you are on a
detached HEAD, where new commits belong to no branch and get silently lost.
Re-establish a branch first (a fresh worktree, or ask the user where to work),
and remind them that new work belongs in a new session started with the
kickoff command (`/relevio:kickoff`; plain `/kickoff` on ZCode).

If the "user" is itself an operator agent driving the host, these close-out
instructions are for IT to execute, not to display: it sends the rename (the
`/rename` command on Claude Code; on ZCode, renaming happens in the UI or is
skipped), closes the session, opens a new one, and sends the host's kickoff
command (`/relevio:kickoff` on Claude Code, `/kickoff` on ZCode).
