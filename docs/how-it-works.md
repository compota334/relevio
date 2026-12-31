# How relevio works, day to day

Part of the [relevio](../README.md) documentation. Every message relevio sends, and how it
measures the window, is in [reference.md](reference.md).


## What you will see

The agent cannot see how full its own context window is. relevio tells it, on
its first tool call and then about every 10%:

```
CONTEXT: 8% of your context window used: 83247 of 1000000 tokens, 916753 still free.
This is your first report; the next one arrives when you cross 10%, and silence
until then means you have not. Status update, no action needed.
```

On Linux the same message says how the computer is doing, and an extra one comes
right away when it runs on battery, the battery is low, heat is slowing the
processor down, or memory or disk run short
([details](reference.md#how-the-computer-is-doing)):

```
COMPUTER: plugged in, battery 80%; processor 80 C, busy; 8.4 of 16 GB of memory free; 35 GB of disk free.
```

Ask for the team board and you get one row per open branch, generated from
every handoff on every branch:

```
| Branch | Dev(s) | Last handoff | Areas | Ahead of main | Note |
|--------|--------|--------------|-------|---------------|------|
| `session-archive` | NICO | 2026-11-26_relevio-v0250-prueba-real-con-backblaze-b2.md | .claude-plugin, README.md, VERSION, commands, docs, hooks, +10 more | 39 |  |
```

## What the methodology makes your agent do

- **Open with the baton.** `/kickoff` reads the latest handoff of your branch
  before touching code and goes on from there. It asks which branch to work on
  only when your last work was left on another one, not merged yet.
- **Stay aware of the window.** The agent cannot see its own context
  percentage; the hook tells it, roughly every 10%, stating used AND free
  tokens (a bare percentage reads as scarcer than it is). The checkpoints
  carry numbers and nothing else (no instructions attached), and the agent
  knows the cadence, so silence between reports means "the next mark is not
  crossed yet" instead of room for anxious guessing.
- **Use the sweet spot at 70%.** The soft warning reframes instead of
  braking: maximum understanding loaded plus plenty of free window is the
  most productive stretch of the session. Finish and polish what is open;
  new user requests stay welcome at any size. Writing the handoff is
  explicitly NOT asked for yet.
- **Close before the wall.** At 80% the full close-out checklist arrives (its
  first appearance: nothing before it teaches the close-out): close the agents
  still running, bring the work to a coherent stopping point, then a dated
  handoff with commit hashes, lessons and pending work in order, the
  regenerated index, the commit and push (after the handoff, never cutting work
  mid-change), and literal copy-paste instructions for the human.
- **Never work in an archived session.** A conversation closed with a handoff
  is an archive to ask questions of. One that was merely interrupted (the app
  or the computer restarted mid-work) is not: the agent carries on where it
  stopped. Guards fire at 85/90/95%, and at 99% a STOP LAW halts the agent
  until you confirm.

## The cycle

```
new session, first message: /kickoff, with your task if you have one
  -> agent gathers the facts in one call: your branch, its latest handoff
     (not the newest in the repo, which is probably somebody else's lane; on
     a brand new branch it reads main's and says so), what was left pending,
     and files nobody committed
  -> it tells you in a few lines where the work stood and starts on your task;
     with no task, it lists what is left and waits
  -> it asks which branch to work on only when there is a real choice: you are
     on main and your last work sits on another branch, not merged. It never
     switches on its own
  -> before the first edit it checks who else is on those files, and tells
     you if another open branch changes them too
  -> work (checkpoints every 10% keep the agent aware: used and free tokens,
     no instructions attached; the agent knows the cadence, so silence
     means the next mark is not crossed yet)
  -> hook at 70%: the sweet spot. Max understanding loaded + plenty of free
     window: finish and polish what is open, new requests welcome at any
     size; the handoff is explicitly NOT asked for yet
  -> hook at 80%: the full close-out checklist arrives, its first appearance,
     starting with closing the agents and background tasks still running,
     or handing over the ones you want kept;
     there are still ~200k free tokens, so it says no rushing, and the
     commit comes AFTER the handoff, never cutting work mid-change
  -> agent writes docs/handoff/YYYY-MM-DD_<short-title>.md (same title as the
     session name). relevio-header.sh prints its metadata header with Date,
     Dev, Branch, Commits, Areas and Resume already computed; the agent fills
     in Session, Topics and Summary. It checks the header, commits, pushes
  -> you rename the session (/rename DD-MM-YY short-title, the exact Session
     name from the header) and open a new one with /kickoff
  -> the old conversation stays intact in your list: reopen it any time
  -> repeat
```

Handoff rules (the agent gets them from the 80% warning and `/handoff`):

- **A first page that is always the same**: where it stands, what is pending (in
  order), what the user decided (quoted), what not to try again and why, and
  what was not verified. The next session is shown it whole. Everything else
  goes under Detail and is opened when a task needs it: what was done (with
  commit hashes), files touched, lessons learned (only real ones), and any
  state git does not capture (running services, which environment is the source
  of truth, resumable long jobs).
- **Instructions travel with the event, never before** (the anti-anticipation
  rule): an agent that learns the close-out rules, or the threshold numbers,
  at minute zero anchors on them and starts closing before any warning
  arrives, wasting the very window the thresholds protect (observed in real
  sessions: agents "wrapping up" at 60%). So the session-start core names
  no threshold and teaches no close-out (it only says that ending a session is
  the user's call), the checkpoints carry numbers and nothing else, and
  each warning carries its own complete instructions the first time they are
  needed. The one number the core DOES announce is the checkpoint cadence
  (every 10%): it turns silence into information (no new report = the next
  mark is not crossed), which stops the agent from guessing it is near the
  limit when it is not.
- **What the close preserves is the DERIVED understanding**: the next session
  can re-read a file cheaply, but re-deriving "why the obvious fix fails" or
  "these three approaches are already ruled out" costs it half a window.
  That is why the handoff records the reasoning behind anything left open,
  not just its title.
- **Handoffs accumulate**: never delete or overwrite old ones; that is why
  they carry dates. The newest is the starting point, the rest is history.
- **Close-out is literal**: the agent ends every session with copy-paste
  instructions for the human, each command in its own one-click-copyable code
  block (rename the session with `/rename`; open a new one whose first message
  is `/kickoff`). The close-out also names the branch it worked on (see [docs/teams.md](teams.md)).

## Revisiting old conversations

Every handoff header records a `Resume:` line with the literal command to
reopen its conversation: `claude --resume <session-id>` (run from the project
root). In the Claude Code UI you can simply click the conversation in the
session list (it has the same name as the handoff's `Session` field). The
`/revisit <topic>` command searches the library and hands you the right
resume command, built from the session id alone: the rest of the `Resume:`
line is free text written by whoever closed that session, so it is never
passed on as a command. An operator agent ([docs/reference.md](reference.md#agent-operators-when-the-user-is-itself-an-agent)) reopens sessions the same way,
by running `claude --resume <session-id>`. If Claude Code no longer has the
conversation, `/revisit` looks for it in the encrypted archive and gives you
the `restore` command to run in your terminal.

A revisited session is for asking, not for working: it reopens near the top
of its context window. The hook fires guard warnings at 85, 90, 95 and 99%;
the 99% one is a full STOP: the agent must not answer, must warn (in the
user's language) that one more exchange may fill the window, and must
wait for explicit confirmation to continue.

## Tests

```
bash tests/install.sh
```

Asserts the properties the installer promises. Idempotency first: running it
twice in a row must leave the second run with an **empty git diff**. It exists
because the installed section once drifted by one blank line on every single
re-run, so `--update` always reported a change even when nothing had changed,
and a diff that is always dirty is a diff people stop reading. It also checks
that the migrations keep the user's text intact, that nothing the agent
receives before a close-out warning names the thresholds or teaches the
close-out (the anti-anticipation rule), and that every injected message stays
under the size Claude Code will deliver (past that cap the tail is dropped with
no error). Since v0.22 it also builds a small team repository (a bare origin,
one merged branch and one open one, each closing a session) and asserts what
the lane board, the catalog, the trace and the header parser do with it,
including that a malformed header aborts the run naming the file and the field
and leaves the previous index untouched.
