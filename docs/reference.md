# Relevio reference

Part of the [relevio](../README.md) documentation. How the context hook
measures the window, every message relevio sends the agent and when, and the
behavior details behind them.

## The core idea: never lose context again

Without a methodology, working with Claude Code for months looks like this: a
pile of conversations named "Untitled", most of them auto-compacted (their
detail destroyed by summarization), and no record of why anything was done the
way it was.

With relevio, your history becomes a complete, navigable archive:

- **Every conversation gets closed with a handoff** (at 80% of its window), renamed to
  `DD-MM-YY short-title`, and ends with a written handoff document. Your
  session list reads like a project logbook.
- **Every closed conversation keeps about a fifth of its context window free
  and is not compacted,** if you said yes to [no automatic
  summaries](#claude-codes-settings-only-if-you-say-yes). That remaining room is the point: you can REOPEN any old
  conversation weeks later and ask "why did we choose X here?" or "explain
  that bug you fixed", and the agent answers with the FULL original context
  still intact.
- **Handoffs accumulate in `docs/handoff/`**, dated, never overwritten. Each
  new session starts by reading the latest one, so no knowledge dies when a
  conversation ends.
- **Everything is cataloged.** `relevio-index.sh` builds the library index: one
  row per session linking its three records: the handoff file, the
  conversation name, and the commit range (`git log first..last` narrates the
  session's work commit by commit, since commit messages are themselves
  summaries of what was done).

The result: TOTAL history. The handoff folder is the written memory, the
index is the catalog, git history is the code trail, and the renamed
conversation list is the archive of complete, still-queryable sessions.
With automatic summaries off, nothing is lost to compaction.

## How the hook works

> **The design rule that protects you: relevio never guesses a window size.**
> The model table is a convenience, and a table always lags the next model
> launch. What does not age is the fallback: a model relevio cannot identify
> gets a plain running token count, never an invented percentage. That matters
> because a wrong window is worse than no window at all. It does not fail
> visibly; it quietly reports a number that looks right, and a session running
> a 1M model against an assumed 200k will announce "80%, start closing" at a
> real 17% and end hours early for no reason. A raw token count can never lie
> that way, which is why an unknown model gets one.

The hook reads the usage through one READER PER HOST AGENT, and everything
else (window table, bands, messages) is shared. On Claude Code, the reader
uses the JSONL transcript the host emits per session: the model and the token
usage come from the same record, the main agent's last answer, so a subagent
running on another model never changes the session's window; on ZCode, it queries ZCode's local usage database
(see [ZCode support](install.md#zcode-zai-support)); on a host it cannot read at all, it says so
loudly once instead of staying silent. On every tool call (PostToolUse,
matcher `*`), the hook reads the most recent usage; what it does with it
depends on whether it can size the window. For a model it recognizes it computes a percentage against that
model's REAL window (1M for current models, 200k for Haiku 4.5) and, if
measured usage ever exceeds that window, self-corrects to 1M with a loud
one-time notice (evidence beats a wrong assumption). For a model it does NOT
recognize it refuses to guess a size (that would be a silent fallback): it
reports the running token count on the first tool call and every 100k after
that. The agent, which knows its own window, reads the count against it and
tells the user when the window is nearly full; the user decides what happens
next. No percentage, no close-out and no STOP LAW. An explicit `CLAUDE_CONTEXT_LIMIT` overrides
detection and forces percentage mode. When a band is crossed it injects a
notice into the agent's context via `additionalContext`:

- **10, 20, 30, 40, 50, 60%**: informational checkpoints. No action required;
  they simply keep the agent aware of where it stands (without the hook, the
  model cannot see its own percentage at all).
- **70 and 80%** (or the custom `CLAUDE_CONTEXT_WARN` thresholds): the
  close-out warnings described in the cycle above.
- **85, 90, 95, 99%**: the revisit guards, ending in the STOP LAW.
- **Unrecognized model**: none of the above. Instead, a raw token count on the
  first tool call and every 100k after that; the agent reads it against its
  own window and tells the user when it is nearly full, and the user decides.

A marker file in `~/.cache/relevio/markers` guarantees each band fires only
once per session and window size (switching to a model with another window
starts its bands afresh, so its 80% notice still arrives), and
if one tool call jumps several bands at once, only the most serious one
speaks, so the agent is nudged, not spammed.

## Subagents

Sub-agents (the Task tool) and the session cycle complement each other, and
they do NOT interfere:

- Subagents have their own separate, ephemeral context windows. Work delegated
  to them barely consumes the main session's window (only their returned
  summary enters it), so delegating actually makes sessions last longer.
- **Subagents never write handoffs.** The handoff documents the main
  conversation, which already received every subagent's report. A subagent's
  context is discarded when it finishes and cannot be revisited, so anything
  important a subagent finds must come back in its summary to the main
  thread: that is what the handoff (and the archive) preserves.
- The context warnings do not reach subagents: the hook also runs for a
  subagent's tool calls, but it stays quiet there and spends no marker, so the
  main agent gets every warning on its own next tool call and a subagent will
  never try to close your session. If the main agent ends its turn without
  another tool call, the warning waits for the first one of the next turn.
- **Work the user should see is not a subagent.** A subagent is hidden inside the
  chat that launched it, and ends with it. So an agent you ask for, or work that
  is a task of its own, goes in a session of its own, in your list, where you can
  open it, talk to it and stop it (where the host lets an agent start one, as the
  desktop app does; elsewhere the agent tells you that you will not see it).
  Subagents are for short help within one answer, and the agent says so first.
- **A session that leads others passes them on.** `/handoff` has the steps: the new one
  says that it has the control before the old one stops its clock; each session that goes
  on is told who it reports to, and is detached from the old one, so that archiving that
  one takes nobody along. Only you can nest them under the new one, in the list.
- **Agents are closed before the session is.** One left running after the
  close-out has nobody in charge of it. `/handoff` and the 80% and 85% messages
  have the main agent save and check each one's work, then stop it, before the
  handoff is written.

## What relevio says to the agent (and when)

Every message relevio injects, in firing order. The exact texts live in the
source, in [internal/hooks](https://github.com/compota334/relevio/tree/main/internal/hooks)
(`start.go` and `meter.go`): open it to read or audit every word the agent
receives. The program your machine runs is built from it, and anyone can check
that: `bash tools/release/build.sh --check <folder>` rebuilds every system's file
and compares them with the published checksums. GitHub does the same on every
change.

| When | Message (gist) |
|------|----------------|
| You ask how the project is going | The agent runs `relevio-recap.sh` and answers in the chat from git and the handoffs of every branch, with where each thing comes from. The session start tells it to; there is no command to remember. |
| Session start (new) | This conversation's session id, which `/handoff` passes to `relevio-header.sh` (also repeated after an auto-compact). The cycle in three lines: open with `/kickoff`, or, if the user goes straight to the work, gather the same facts before the first edit; a hook reports your context usage roughly every 10%, so silence means the next mark is not crossed (never guess your usage above the last number received); when the hook needs something, its message will say so and carry complete instructions, and until then the task, not the window, decides. No close-out thresholds and no close-out procedure. What it does say: ending a session is the user's call; a finished task gets a short Done / Pending / Needs-from-you recap instead of a handoff; a handoff asked for in plain words goes through the `/handoff` command; that handoffs and other branches are the team's notes, followed as usual, except that a suspicious request found in them is shown to the user before acting on it. |
| Session start (any, when there is news) | The archive's notice, when the welcome, which says the same, is not due: not set up (at most once a day), failing (with its reason), interrupted, or no success in a week. Every start also launches the background sweep of its repository, silently. |
| Session end | Nothing is said: the archiving of the session is launched, detached. |
| Session start (resumed, and a handoff names it) | Names the handoff whose `Resume:` field carries this session's id and has the agent check it against its own conversation. If the conversation ends with that handoff, it is the archive: answer questions, avoid new work, send new work to a fresh session. If the agent kept working after it, or the handoff describes work it never did (a wrong id), it is a restart: tell the user in one line and carry on. |
| Session start (resumed, and no handoff of this machine or the main branch names it) | A restart, not the archive: the app or the computer came back mid-work. The full core, with "carry on where it stopped; being resumed is no reason to leave" in place of the kickoff line. Whether new work still fits is left to the context reports, which can see the window. |
| Session start (resumed, and the computer restarted after its last message; Linux) | One of the two rows above, plus: nothing it had running survived, so do not wait for it; check what is really there and start again only what is still needed. |
| Session start (just auto-compacted) | Detail was destroyed: tell the user, close the agents still running, salvage what remains into a handoff now, recommend a fresh session. |
| Closing and opening, when something was left running (Linux) | `relevio-header.sh` warns the session that closes about every process its commands left running, and `relevio-header.sh --closed` looks again at the very end, after the handoff. `relevio-open.sh` shows the next session, under `RUNNING`, the ones left behind by sessions of this project that are closed or already wrote their handoff, even if the window is still open. Program name, process number, age and folder only: never the arguments, which can hold a password. macOS and Windows do not say reliably whose a process is, so there the agent works from the handoff alone. |
| Opening, when other sessions of the project are open | `relevio-open.sh` names, under `ALSO OPEN`, the ones that wrote no handoff, with their branch and when they were last active: one may lead, or have stopped halfway. |
| Session start (new), when another session works alone | That you may be away: if the other one gave it the work, it reports to it, and does not wait for you or give you commands. |
| First tool call | One status line with a real number (percentage, used, free), even below 10%, so no session spends its opening stretch without a figure. In raw-count mode, the running token count instead. |
| 10-60% (every 10%) | A bare status line: the percentage, used and free tokens, "no action needed". Nothing else, on purpose: these fire six times, so anything they said would be the strongest anchor of all. |
| 70% (soft, configurable) | The sweet spot: maximum understanding loaded AND plenty of free tokens, so put that combination to work. Finish and polish what is open, new user requests welcome at any size, begin thinking about what the next session will need. Explicitly: nothing needs writing yet, a later message will say when. |
| 80% (hard, configurable) | The complete close-out checklist, first time it appears: close the agents still running (their work saved and checked, then stopped) and the session's timers and background tasks, or hand over the ones the user wants kept, bring the work to a coherent stopping point (nothing abandoned mid-change), write the handoff while the understanding is still loaded (structure included), run the project's checks, then commit everything and push, hand the user the close-out (on Claude Code two commands, `/rename` plus the kickoff; on ZCode, which has no rename command, the agent changes the title in ZCode's own database and asks you only if that fails). The dated name means closed, so the rename waits until nothing of the session is running and no question of it is pending, and sessions it started are detached first. Explicitly: the free tokens are enough to do it well, no rushing. |
| 85 / 90 / 95% | Escalating guards: at 85%, close any agent still running before anything else; short answers, no new work, remind the user the window is nearly full. |
| 99% | Full STOP: do not answer the pending request; warn that one more exchange may fill the window (with compaction off the next message fails as too long; with it on, the conversation is summarized) and wait for explicit confirmation. |
| End of a turn, only when the session works alone | Nothing, if something of its own is running and it has a clock too, or it ended and nothing is left. With no clock, it goes back once to set one. Otherwise it goes back once: go on with work that can go on, wait with something that will wake it, or put the session away. Once its time is up: put the session away, and start no other. |
| A tool call, only when the session works alone | The first one shows **you**, with no agent in between, that the mode is on, until when, and how to stop it. The first one after its time is up tells the agent to put the work away. If you ran `relevio-alone.sh stop`, each one ends the turn. |
| Unknown model | The raw token count on the first tool call and every 100k after, with the reasoning spelled out (relevio refuses to guess a window size). If the window is nearly full the agent tells the user, and the user decides. |
| Foreign host, session start | Some Claude-compatible harnesses (e.g. Devin) load `.claude/` hooks but send no transcript path, so usage cannot be measured there. The startup core then does NOT promise the report cadence: it says no usage reports will arrive, silence tells you nothing, and never guess a figure. |
| Foreign host, first tool call | One loud notice, once per session: usage reporting is OFF, no counts or warnings will come, the agent must use its own knowledge of its window to time the handoff and keep the user informed. Never silence: an agent waiting for reports that structurally cannot arrive is the exact failure relevio exists to prevent. |
| ZCode sessions | The same checkpoints and warnings, with the usage read from ZCode's local database instead of a transcript, and the close-out adapted to the host: unprefixed `/kickoff`, no `/rename` (the agent changes the title in ZCode's database, and asks the user to do it from the session list only if that fails). If that database (or python3) is unreachable, the loud OFF notice above fires instead of silence. |
| Errors | A misconfigured threshold variable, a `CLAUDE_CONTEXT_LIMIT` that is not a whole number, an impossible measured usage or a broken context math are each reported loudly, once, with warnings disabled rather than silently wrong. A private marker directory that is missing, a symlink or another user's turns reporting off with a message on every call. |

The design rule behind the dosing: **an instruction travels inside the
message that triggers it, never earlier**. The agent cannot anticipate a
close-out it has never heard of, so it works at full speed until the moment
the hook actually asks for something.

### What relevio says to you

Relevio speaks to the agent all the time, and to you three times, always in the chat and
through the agent, because that is where you are:

- **the first time**, it introduces itself: what is on in this project and what to say to
  turn on the rest. It ends with two questions about
  [Claude Code's settings](#claude-codes-settings-only-if-you-say-yes). In your next projects it
  only shows how each one is;
- **after an update**, what changed since the version you had, with what you have to do
  first. Skipped versions are added up;
- **when you ask** "what is relevio?" or how to use a part of it.

The agent takes it from `relevio-welcome.sh`, which looks up what is on each time. That it
was shown is written down in the clone, inside `.git`, and in relevio's cache folder on this
computer. While you are away no session shows it: it waits for you.

### The panel

Say "show me the panel" and the agent runs `relevio-panel.sh` and shows it in the chat:
what waits for you, the sessions at work, the open work, the commits of the last day and
how the computer is. Where the chat can draw, as in the desktop app, it is a board with
buttons. All of it is looked up at that moment.

To have it beside the chat, install the pane, which is a plugin of its own and needs
Claude Code 2.1.358 or later in the terminal:

```
/plugin marketplace add compota334/relevio
/plugin install relevio-panel@relevio
```

Then type `/relevio-panel` in a new session. It has three views: now, what is on, and
what's new. It looks again every 30 seconds and after the agent's tools, only once you
opened it. The pane is drawn at the side in Claude Code's full screen, and above your
message elsewhere.

What waits for you comes one question at a time: a number answers the one you see, and the
left and right arrows go to the others. One key puts your answers in the message box, and
another one adds what the agent recommends for the rest. Nothing is sent: you read them
there and press Enter. Each key is written beside its button, and Esc closes the pane.

The agent can change what the panel shows and in what order, and add a path, a tree, bars
or a few words of its own. Ask it to. It places what relevio measures but cannot write it,
and a drawing that is too big is refused with what to shorten. It is kept inside `.git`,
in this clone, and never committed. In a project with a `docs/STATE.md`, while the session
in charge is open, only that one writes it.

What relevio itself writes in the panel exists in English and Spanish. The panel's first
line says which. Until the agent writes one it goes by `LANG`, and is in English where that
is not set, as on Windows.

### When you leave it working alone

Tell the agent that you are leaving and that it should go on. It runs
`relevio-alone.sh on`, which prints how to work until you are back: ask now what it can
foresee, take the reversible way later, and write down every question for you with a
recommendation. It gets no permission it did not have.

From then on a turn has to end in one of two ways: **working**, with a clock that will wake it,
whatever else it has running (an answer that a network failure cuts is not taken up again by itself), or **ended**, after `relevio-alone.sh end`. That command
checks that the work was put away (nothing uncommitted, no process left running where relevio can see them, which is Linux, a handoff
that names the session, newer than the work and on the remote) and refuses while something
is missing. The agent, who knows what is its own, can accept what is right as it is, but
never the lack of a handoff.

Claude Code tells relevio, at the end of each turn, which tasks and clocks the session
has. When there is none and it did not end, relevio sends the agent back once, with what
to do: go on with other work, or close. A clock is enough the first time; one that wakes
the agent again with nothing changed in the project is not.

This is the one case in which the agent may close a session by itself: you allowed it by
leaving. If work is left when it closes, it passes it to a new session and stops only when
that one has begun: `relevio-alone.sh status` names, under `IN CHARGE`, the other open
sessions of the project that work alone.

**It always has a limit.** Say "until 9 in the morning" or "for 3 hours" (`on --until 09:00`,
`on --for 3h`). If you say nothing it is 12 hours, which covers a night from the evening to the
next morning; 7 days is the most. A session that takes over keeps the limit of the one before, so
a chain of them ends when the first would have, also if the first one already closed. Relevio does not
know which session opened another. So one that opens while any is alone, in any project, keeps that
limit from its first moment, also if you come back to the other one before it begins; if several are
alone, that of the one in the same project, and among several the latest. If that time is over before it begins, it does not begin. If it was
you who opened it, say so there: after `off`, `on` gives a new limit. When the time is up, relevio stops pushing the
agent on and tells it, once, to commit, write the handoff, start no other session and close. The
limit is a time of day kept in `.git/relevio/`, so restarting the computer changes nothing. If its
clock is set back to before the mode began, the time counts as over; set back less than that, the
limit comes later by as much (summer time and time zones do not count). `relevio-alone.sh status` shows
it, also from a terminal. To get more time once it is running or over, the session has to run `off`
first, which says that you are there.

**To stop it from outside**, in any terminal, in the project's folder:

```bash
bash <relevio's scripts>/relevio-alone.sh stop
```

It stops every session of the project that works alone, and one that was opened to take over and has
not begun yet. Each turn is cut when the command that it
is running ends, whether the agent wants to or not, and again if a clock wakes it. A command that is
already running in the background is not killed. The full path is in the notice you see when the
mode begins. Closing the session's window always works too.

When you write again, the agent turns it off, from whatever folder it stands in, and shows you what it
did and the questions together. That you are away is also written in Claude Code's folder, in
`relevio-alone/`, one small file for each session, because it [counts in every
project](#claude-codes-settings-only-if-you-say-yes). If it cannot be written, the mode is not turned on
and you are told. A file goes when its conversation no longer exists and it is over a month old. For every session of a project to start this way:
`git config relevio.alone true`. Each one then has 12 hours, or what is left to one that is already
working alone, in any project. A session that starts when that time is over begins a new one, because the setting
is your standing order.

**What relevio cannot prove.** The agent runs `on`, and relevio cannot check that it was you who
asked. Claude Code does not say who wrote a message: the hook that sees each one also runs for
scheduled prompts and for messages from other sessions, with no field that tells them apart, and
the format of its conversation files is internal ([hooks](https://code.claude.com/docs/en/hooks),
[sessions](https://code.claude.com/docs/en/sessions), read 2027-01-01). A permission question would
prove it, and would leave the session waiting all night if you had already gone. So relevio
reduces the harm instead: the agent is told that only your own message counts, you see a notice that
does not pass through the agent, there is always a limit, and the mode gives no permission. Planted
text that convinces the agent can still turn it on, or run `off` and begin again. What stops a harmful
command is Claude Code's permissions, not this mode.

With nobody to ask, a suspicious request found in what others wrote is not done: the agent writes
it down for you under "Pending" and goes on with other work.

Limits: Claude Code only (2.1.316 and later were tried). Relevio starts no session and
watches none. It sends the agent back once per turn, so one that insists on stopping
stops, and the next opening names what it left. Nothing runs between turns.

### Team mode: a project led by one agent

When one agent leads several sessions, the last handoff is not enough: it says what one
session left, not where the whole project stands. Say "turn on team mode", and
`relevio-state.sh init` adds one file for
that, `docs/STATE.md`, with four parts: what is being done **now**, the **open work**, what
is **waiting for the user**, and what is **in force** (decisions and facts, each with its
date and source). A session reads it at `/kickoff`, and learns from it which handoffs to
open for its task. The rules of the project stay in its `CLAUDE.md` or `AGENTS.md`.

A file like this is only worth reading while it is true, so:

- it holds only what is true now. What is done or replaced is deleted, and stays in git and
  in the handoffs;
- only one session writes in it, the one named under "In charge". The others ask for
  changes in their handoffs;
- it does not say whether a branch was merged. Relevio works that out each time;
- at the opening, relevio says what fell behind: a row whose branch was merged or is gone, a
  date that passed, an ID that is there twice, a handoff that does not exist, a newer
  version of the file on the main branch, and anything written where nobody checks it;
- it says whether the session in charge is still there. If it closed, the next one that
  goes on with its handoff takes over. If it wrote its handoff and its window is still open,
  the next one takes over only when you or that session pass it the control;
- it names every handoff of this branch and of the main one that is not in the state yet, until the session in charge reads it
  and says so with `relevio-state.sh taken <handoff>`. The file itself keeps which ones
  are in. Each is kept with its content, so one that changes later is named again.
  A date would not do: editing the file for something else is not reading them;
- at the close, `relevio-state.sh check --closing <session-id>` also finds what the
  newest handoff of that session left pending with no row here. A session that works alone cannot end before that
  is right.

The state shown is the one of the branch you are on. One that is newer on a branch not
merged yet is not mentioned from another.

Relevio finds what is old or repeated. A branch that was merged by a fast-forward looks the
same as one not started, so it is only mentioned. And relevio cannot see that two decisions, in different
words, say opposite things: that takes somebody who reads them.

The file is the switch, and it is committed, so the whole team has it. Without it nothing
changes, and a `docs/STATE.md` that the project already had is never read or touched.

### How the computer is doing

An agent that works for hours cannot see that the laptop was unplugged. On Linux every
context report ends with one line about the computer: power, processor, memory and
disk. What cannot be read is left out, never guessed. macOS and Windows have no such
line yet.

Reports can be an hour apart, so relevio also looks after a tool call, at most once a
minute, and says it at once, one time for each until it gets better, when:

- the computer starts running on battery;
- the battery is at 20% or less and not plugged in (change it with
  `"env": {"RELEVIO_BATTERY_LOW": "30"}` in your settings). This is the one that asks
  for something: commit what is in progress, stop what was left running, push;
- the processor spent 10% of the time slowed down by heat. A temperature by itself
  proves little: it jumps to the limit and back in seconds. Only Intel processors
  count this; on others the line still shows the temperature;
- programs waited for memory 10% of the last minute;
- less than 2 GB of disk are free.

Nothing stays running to watch: while the agent is idle, nobody looks.
`"env": {"RELEVIO_COMPUTER": "off"}` turns all of it off.

### How much text that is

Measured on relevio 0.28 and on 14 of its own long sessions (December 2026). The
messages the hooks inject added up to between 300 and 22,750 characters per
session: at about 4 characters per token (an estimate, not a count) that is around
1% or less of what the conversation held at its peak. The commands are read only
when they are used: `/kickoff` is 7,900 characters plus what it finds, usually
about 6,000, and `/handoff` is 14,300.

## Behavior details

### Debugging a wrong context percentage

`RELEVIO_DEBUG=1` makes the PostToolUse hook append one line per session to
`~/.cache/relevio/markers/claude-ctx-warn-<session>-debug.log` (or under
`$XDG_CACHE_HOME` when it is set) with the payload's model id, what
relevio resolved it to, the window it picked and the tokens it read. A model id
relevio does not recognize fails silently by design (it falls back to raw token
counts rather than inventing a window), so that line is the fastest way to see
whether an id is arriving in a shape the window table does not match.

### Hooks run without the executable bit

Some hosts install plugin files read-only: ZCode does, hooks included. Relevio's
manifest therefore invokes its hooks through an interpreter,
`bash "${CLAUDE_PLUGIN_ROOT}"/hooks/...`, which makes the executable bit
irrelevant rather than a silent prerequisite. If you see relevio's `.sh` files
sitting at `644` in a plugin cache, that is expected and nothing is broken. The
script installer still chmods its own copies, since it owns them.

### Claude Code's settings, only if you say yes

Two defaults of Claude Code destroy what relevio exists to keep: it deletes the conversations
that are over 30 days old, and it replaces a long one with a summary. Relevio asks you about
each in the first session, through the agent, and **writes nothing until you answer**. You can
say yes to one and no to the other.

| Question | If you say yes | If you say no |
|---|---|---|
| `keep-conversations` | `cleanupPeriodDays` is `36500` (100 years). You can reopen an old conversation, and they take up disk | Claude Code goes on deleting them, silently, and `claude --resume` cannot open them |
| `no-summaries` | `autoCompactEnabled`, `precomputeCompactionEnabled` and `idleCompaction` are `false`. No detail is lost, and a full conversation stops with an error: relevio asks for a handoff before that | Claude Code summarizes a long conversation when it fills, prepares that summary in the background, and does it also after about an hour idle |

`/compact` by hand works in both cases: typing it is your own decision. `autoCompactEnabled` decides:
with it at `false`, Claude Code does none of the three, whatever the other two say
(for the idle one, its [settings reference](https://code.claude.com/docs/en/settings-reference); for the one in
the background, the description of the key inside the program, 2.1.316; both read 2027-01-01).

- **Where:** your `~/.claude/settings.json` (or `$CLAUDE_CONFIG_DIR`), for all your projects,
  in both ways of installing relevio. The deletion runs over every project of the computer, and a
  project's file can be shared with people who were not asked.
- **Your answer** is kept in `relevio.json`, in the same folder, with what each setting had
  before. A no is not asked again. If you do not answer, nothing changes, and the question comes
  back only with the next thing relevio has to show you: another project, or an update.
- **Nobody there, nothing asked and nothing written.** Inside an agent's session relevio writes only if
  a person opened it (the terminal, VS Code or the desktop app, by `CLAUDE_CODE_ENTRYPOINT`) and you are
  not away. You are away from every project at once, from when you leave a session working alone:
  - that session writes nothing, from any folder, until it runs `off`: not when its time is over, nor when
    it ended or you stopped it;
  - no other session does either, because the first one may have opened it, in any project. Say in that
    session that you are there: the agent runs `off` and goes on. A session that you open once the
    absence ended and you were back (an `off`, in any session) does not need it. One that you opened
    during the absence does, also later.

  If it cannot be known, the answer is no, and the message says what to do. You can always run the
  command yourself, in a terminal of your own. This is a guard against mistakes, not a lock: what keeps an
  agent from running `off` by itself, or from hiding whose session it is, is only its instructions.
- **It says what is really so.** If a file with priority over yours says something else, it names that
  file and does not say "done".
- **If you change a value by hand later,** that is your decision: relevio leaves it, also when you undo the rest.
- **Your company wins.** If its managed settings (`managed-settings.json`, `managed-settings.d/` or
  the admin console) decide one of them, relevio does not ask about it, and says who decides and what is so now. Nothing you
  write in your own files changes it. A number of days that your company sets is also for the conversations of
  the desktop app.
- **The file:** every other key is kept, with its order and the file's mode, and none of their
  values is printed. It is read again right before it is replaced, so that an edit made at the same
  time is not lost. One that is not valid JSON, is read-only or is a symbolic link (usually a dotfiles
  manager's) is not written: relevio says what to write by hand. Two answers at once wait for each other.
- **A project's settings are read only from an ordinary file** of up to 8 MB: a repository could put a
  link there to something that never ends. Your own may be a link.
- Only on Claude Code: never on ZCode or Codex.

**To see it, change it or undo it,** say "what is relevio?", or run `relevio-settings.sh`, which is
with relevio's other scripts:

| Command | What it does |
|---|---|
| `relevio-settings.sh` | How each one stands, what it was before, and how many conversations would be deleted if you undo it |
| `relevio-settings.sh yes <name>` | Applies it. Both answers fit in one command: `yes keep-conversations no no-summaries` |
| `relevio-settings.sh no <name>` | Puts back exactly what was there, and does not ask again |
| `relevio-settings.sh restore` | Puts back everything relevio changed, before you [uninstall](install.md#uninstall) it |

**If you had relevio 0.33 or older,** it set these values without asking you. They stay, and relevio
tells you once what is set and how to undo it, once for your settings and once in each project. A program of
0.33 that is still in another project can set it again after your no: relevio then tells you that you said no
and it is set. Those versions kept no record, so a `36500`, or the
three `false` together, may also be yours, and what was there before is not known: undoing it goes back
to Claude Code's default. (The notice of the session that wrote them said the earlier value, if you
can still find that conversation.) The script installer wrote the three `false` in each project's
`.claude/settings.json`, which may be shared with a team: `relevio-settings.sh no no-summaries --project` takes them out of there.

Not every conversation that disappears was deleted by this setting. Claude Code has an open bug in
which transcripts were deleted even at 36500 or higher, apparently around updates and restarts
([anthropics/claude-code#41458](https://github.com/anthropics/claude-code/issues/41458)). Relevio's
[encrypted archive](archive.md) keeps a copy that Claude Code cannot delete. Sessions started or last
continued in the Claude desktop app are kept at any age since Claude Code v2.1.248, unless your company
sets `cleanupPeriodDays`.

#### When summaries are on

They are on if you said no, if you did not answer, or if a settings file with priority over yours
turns them on. The handoff then has to be asked for before the summary, so the context hook works
out, on every tool call, whether they are on and at which size, reading the same files in the same
order as Claude Code:

| Automatic summaries | What relevio measures against |
|---|---|
| off (your yes, or `DISABLE_COMPACT` / `DISABLE_AUTO_COMPACT`) | the model's window |
| on, with a size below the model's (`autoCompactWindow`, a `modelSettings` entry, `/autocompact 400k`, or `CLAUDE_CODE_AUTO_COMPACT_WINDOW`) | that size, so every report and the handoff request arrive before the summary |
| on, with the size on `auto` | 400K tokens on a larger model. It is an **estimate**, and the agent is told so: Anthropic sets the real size per model and account, relevio cannot read it, and since Claude Code v2.1.334 it is near 400K on most 1M models (the summary comes at about 367K) |

A version of Claude Code older than the model is another case: it takes its window for 200K, and summarizes
sooner. 2.1.316 does that with the models of the `opus-5-6` generation, and 2.1.354 knows them. With an older
version than 2.1.354, or one that cannot be read, relevio measures those models against 200K first.

Nothing stops for an estimate: its 95 and 99% warnings do not exist. If the conversation passes it
with no summary, the window was larger: relevio says so, and measures against the next size from
then on, up to the whole window. To avoid the estimate, give the size yourself, for example with `/autocompact 1M`. After a
summary the reports start again from the beginning.

The agent is told once in each session that summaries are on. It tells you only if you had asked for
none and another file wins over yours, with the name of that file. A hook cannot see the CLI's
`--settings` and `--autocompact` flags, so a session started with them may compact elsewhere.

### Who decides when a session ends

The user does. Relevio tells the agent, in the injected core, never to write a
handoff or suggest wrapping up on its own initiative: only when the user asks,
or when one of relevio's own messages says to in those words. Finishing a task
is explicitly not a reason.

This is the other half of a lesson learned in v0.20. Naming the close-out
thresholds up front made agents close at 40-60%, so the thresholds came out of
the core; but silence about WHEN is not silence about WHO, and agents were
later observed closing at half a window simply because the work was done. The
core now says nothing about when a session should end and is explicit about
whose call it is.

### A restart is not a revisit

A conversation can come back for two opposite reasons, and the host reports
both as a "resume". One is a session from the archive, reopened to ask about
it: it was closed near the top of its window, and new work would push it into
auto-compact. The other is a session that was never closed at all, picked up
again after the app or the computer restarted, possibly at 30% with a task
half done.

Relevio tells them apart by evidence rather than by guessing from the usage: a
closed session wrote a handoff, and that handoff's `Resume:` field carries the
session's id. If no handoff names it, the session was never closed, and the
agent is told to carry on where it stopped instead of sending the user to a new
session. Only the `Resume:` field counts, so a session merely mentioned in
another handoff's body is never mistaken for a closed one.

A handoff naming the id is strong evidence, not proof, and it was once treated
as proof. Two real situations produce it for a session that is still live: a
handoff written mid-session because the user asked, after which the work went
on; and a handoff that recorded the wrong id (before v0.24.5 the agent took it
from the newest transcript in the folder, which is the other conversation
whenever two are open). Agents restarted after a reboot were told they were in
the archive and stopped working. So relevio now names the handoff it found and
lets the agent decide, since only the agent can see its own conversation: if it
ends with that handoff, it is the archive; if work went on after it, or the
handoff describes work this conversation never did, it is a restart, and the
agent says so in one line and carries on. Erring towards "restart" is the cheap
mistake: the context reports still guard a window that really is full.

The search covers every branch of this machine and the main branch, not only the
current checkout, because a handoff lives on the branch that wrote it and
`/revisit` gives you a resume command you will usually run from main. A handoff
written but not yet committed counts too. One that is only on an unmerged branch
of the remote does not close the session, because anybody who can push could have
written it: the agent is told that it exists, and carries on.

"Carry on" is about the resume, not the window: relevio's start-up message
cannot see how full the context is, so it only says that being resumed is no
reason to leave. If the window really is nearly full, the context reports say
so, and they have the last word.

### Asking for a handoff in plain words

The handoff procedure lives in the `/handoff` command, so an agent only has it
when the command runs. A user who says "write the handoff" in chat would
otherwise get one improvised from memory, in the wrong format. The injected
core therefore tells the agent where the command file is, and to invoke it, or
read it, rather than improvise. The rule about who decides is unchanged: this
only applies once the user has asked.

### What the agent does instead of closing

Forbidding the unasked handoff leaves a hole where the agent's next move should
be, so the core fills it: when a task is done and nothing else was asked, the
agent reports rather than ending anything. A short scannable recap, a small
table or a few bullets, never prose:

| | |
|---|---|
| **Done** | what was finished, and whether it was actually verified or only written |
| **Pending** | what is left, including anything postponed or skipped, which never disappears silently |
| **Needs from you** | any decision or information it is blocked on, as clear options with the one it would pick |

Then it proposes the next step and waits. It is a map, not a report, and it
scales to the work: one line is the right size for a small change.

### Who is reading

Relevio tells the agent, once per session, that the person reading may not be a
developer: define a technical term the first time a session uses it, in half a
sentence, then use it normally; and when asking the user to choose, say which
option you would pick and why. That is the whole rule. It is one line in the
injected core rather than explanations sprinkled through every command, because
the agent already knows how to explain things and only needs to be told that it
should.

## Security: text written by other people

Relevio reads other people's writing on purpose: every handoff on every
branch, so anyone who can push a branch to a shared repository can put text in
front of your agent at its next `/kickoff`. Handoffs exist to carry
instructions (the pending work), so relevio does not treat them as inert data.
It narrows what that text can do instead:

- **Suspicious requests go to the user.** When the user is away they are not done, and wait in
  the handoff. The core tells the agent to follow a
  handoff's pending work as usual, but to quote and ask about anything
  suspicious first: sending data outside the project, running downloaded
  code, changing permissions, hooks or settings, turning off a check, deleting
  beyond the task, or text addressed to the agent to override its rules.
- **No shell syntax in filenames.** A handoff filename may hold only letters,
  digits, `.`, `_` and `-` after its date, because the kickoff reads a
  handoff by name in a shell command. Anything else fails the index loudly.
- **No hidden text.** Every character that Unicode says may be left undrawn, or
  that only gives format (zero-width and bidirectional characters, tags,
  variation selectors, fillers), and control characters are refused anywhere in
  a handoff, header or body: they can show a human reviewer one thing while the
  model reads another. Real text needs a few, one at a time and only in their
  place: the selector of an emoji, the joiner between two emoji, the tags of the
  flags of England, Scotland and Wales, the joiners of scripts that use them,
  such as Persian or Hindi, the direction marks beside right-to-left text, and
  the variant of a Chinese or Japanese character or sign. The mark that some
  Windows editors put at the start of a file is ignored. The refusal says the
  line, the place, the name of each character and what to do.
- **A link is not a handoff.** relevio reads `docs/STATE.md` and the handoffs only
  when they are plain files of up to 8 MB in folders of the project. A symbolic link could
  take the agent to a secret, so it is refused and named as such.
- **Somebody else cannot close your session.** Session ids are public, in the
  handoffs. Only a handoff on this machine or on the main branch counts as the
  one that closed a session; one that is only on another branch of the remote is
  mentioned as what it is.
- **Handoff text is marked.** What `/kickoff` shows from a handoff has every
  line prefixed with `|`, so a planted line cannot pass for one of relevio's
  own. So is the file's name in the message that opens a resumed session. Elsewhere
  the names of files and branches are printed as they are, without spaces or
  signs, and the agent is told that they are only names.
- **Errors never echo.** A malformed header is reported by file, line and
  field, never by repeating the offending value, so a planted line cannot
  reach the agent in the voice of relevio's own tooling. The one exception is a
  hidden character, which nobody could find otherwise: it is placed by the word
  before it, one word, cut short, in quotes and made printable.
- **Commands are rebuilt, not copied.** `/revisit` builds `claude --resume`
  from the session id alone; the version check in `relevio-open.sh` lets through
  only a bare `X.Y.Z` from the network.

A repository can also carry Claude Code settings. Those are outside what relevio
can defend: see [SECURITY.md](../SECURITY.md#a-repository-that-you-do-not-trust).

What this does not cover is inherent to any plugin: whoever controls this
repository controls the code that runs on every tool call of every install.
The defence there is the maintainer's GitHub account, and on your side,
reading what an update changes before taking it.

## Agent operators: when the "user" is itself an agent

The framework also works when Claude Code is driven not by a human but by
another agent (an operator running Claude Code on a VPS as if it were the
user). The cycle is unchanged; the operator plays the human role:

- It must drive an interactive Claude Code session (a PTY or tmux pane), so
  slash commands like `/kickoff`, `/handoff` and `/rename` work. The context
  hook itself also fires in non-interactive runs.
- The close-out instructions the inner agent produces are for the operator to
  EXECUTE, not display: send `/rename <Session name>`, close the session,
  open a new one, send `/kickoff`. `/handoff` says this explicitly, so the
  inner agent knows its "user" may be an operator.
- The operator's uppercase name (e.g. `HERMES`) is the `Dev:` in handoff
  headers, which keeps human and agent sessions distinguishable in the index.
- The operator answers the inner agent's questions (branch choice, unclear
  state) exactly as a human would; if it cannot answer, it should stop and
  escalate to its own owner rather than guess.
