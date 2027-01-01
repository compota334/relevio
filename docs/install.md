# Installing relevio

Part of the [relevio](../README.md) documentation.

There are two ways to get relevio: as a **Claude Code plugin** (simplest,
follows you across every project) or with the **script installer** (installs
into one repo, so a team can commit and share it).

## Option 1: Claude Code plugin (simplest)

Inside any Claude Code session, run:

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

The first session downloads relevio's own program for your system (about 7 MB) and checks
its fingerprint; if it cannot, it says so. On Linux that needs `curl`
(`sudo apt install curl`).

That's it: the context hook and the commands are active in every project you
open. On Claude Code, plugin commands are namespaced: use `/relevio:kickoff`,
`/relevio:handoff` and `/relevio:revisit`. On ZCode they register WITHOUT the
prefix: plain `/kickoff`, `/handoff` and `/revisit` (the hooks name the right
variant for the host at runtime). `docs/handoff/` is created in each project
the first time you close a session there.

The plugin ships the same SessionStart hook as the installer, arming the agent
with the methodology at the start of EVERY session, kickoff or not. The
injected message adapts to how the session started: a fresh session gets the
operational core, a conversation reopened from the archive gets the revisit
rules automatically (ask, don't work), one resumed after a restart carries on
where it stopped, and a session that just auto-compacted is told to salvage
what remains into a handoff.

The difference from the script installer is only where the methodology lives:
the plugin keeps it inside itself and writes nothing into your project, so
there is no `.claude/` to commit. Use the installer below
when a team should share one methodology and one handoff history, committed
with the code. **Do not run both in the same project**: each injects the
methodology at session start, so the agent would receive it twice, in possibly
different versions. `/kickoff` detects this and tells you to drop one.

## Option 2: script installer (one repo, shared with your team)

From your project root (must be a git repository). The installer itself needs
`jq` (Linux: `sudo apt install jq`, macOS: `brew install jq`, Windows:
`winget install jqlang.jq`), and on Windows runs in Git Bash:

```bash
cd /path/to/your/project
curl -fsSL https://raw.githubusercontent.com/compota334/relevio/main/install.sh | bash
```

Or from a local clone:

```bash
git clone https://github.com/compota334/relevio.git
cd /path/to/your/project
bash /path/to/relevio/install.sh
```

The installer is idempotent: re-running it changes nothing unless something is
actually out of date, so a re-run leaves a clean `git diff`. To upgrade an
existing install to a newer relevio, pass `--update`:

```bash
curl -fsSL https://raw.githubusercontent.com/compota334/relevio/main/install.sh | bash -s -- --update
```

`/kickoff` tells you when that is needed: it compares the version stamped in
your install against the published one and speaks up when yours is behind, or
when it could not check (so a failed lookup never passes as "up to date").

By default the installed files are left for you to commit (shared:
every dev's agent follows the same rules and the handoff history is shared).
Working solo, or don't want the methodology in the repo? Add `--private`:
it also writes a marked block to `.gitignore` so `.claude/` and
`docs/handoff/` stay local, and the same two lines to the clone's own `.git/info/exclude`, which counts on
every branch: one that does not have that block yet would show them. It checks with git that they do, and fails if another rule of your
`.gitignore` shows them again.

If the project already has a file of its own with the name of one of relevio's (say, your own
`.claude/commands/handoff.md`), the installer names every one of them and stops before it changes
anything. No option overwrites them: rename yours first. It also stops there, with nothing changed,
if `.claude/settings.json` is not valid JSON (a comment in it is enough), or if a file that it has to
write is read-only, a link, or in a folder that is one: relevio neither follows a link nor replaces it.
The uninstaller does the same. It runs nothing of the project's: what it needs to read and restore your
settings is relevio's own, downloaded again if it is not beside it.

### Several people in one repo, step by step

1. **One person** runs the installer above in the repo, commits `.claude/` and pushes. Nobody
   else installs anything.
2. **The others** pull and open a new Claude Code session. relevio is on. The first session on
   each computer downloads its program, and asks that person about Claude Code's settings,
   which are their own and not the repo's. On Linux it needs `curl`, and on Windows, Git for Windows.
3. **Everybody** works on a branch of their own, and says "write the handoff" at the end. The
   agent commits it and pushes it with the work.
4. To go on from someone else's work, open a session on their branch and type `/kickoff`.

Whoever already had the plugin turns it off in this project, so that relevio does not run twice.
The encrypted copy is each person's own: each one sets it up on their computer, or not.

## Installing into a project that already has its own instructions

The methodology lives in relevio's own hooks and slash commands under
`.claude/`. Whatever instructions the project already carries are left
exactly as they were.

The one case that needs a human decision is a project that already describes a
session/handoff methodology **written by hand**. The agent would then receive
two cycles and two handoff schemes with no way to tell which one wins, so the
installer stops **before writing anything** and asks you to pick: keep yours
and install only the context hook by hand, delete yours to adopt relevio's, or
pass `--force` if it is a false positive.

> Upgrading from v0.17 or earlier? Back then the methodology was appended into
> `CLAUDE.md` between markers. `install.sh --update` removes that old block and
> cuts nothing else, so everything you wrote around it stays byte for byte.
> From v0.18-0.19? Those versions shipped a `relevio.md` at the project root;
> `--update` removes it too (the hooks now carry the methodology themselves),
> and only when its title line proves it is relevio's file.

## Upgrading an existing install

Run the installer again with `--update`. It refreshes the hooks
and the slash commands to the new version, with every safety check still on.
`--force` is `--update` plus overriding the check above, so reach for it only
when you know that check is a false positive.

**Which version am I on?** The installed files carry a stamp: the first lines of
`.claude/hooks/context-warn.sh` and `.claude/hooks/session-start.sh` both read
`relevio vX.Y.Z`, so you can check
offline with `grep -m1 'relevio v' .claude/hooks/context-warn.sh`. No stamp at
all means the install predates version stamping and is well behind.
This matters more than it looks: a stale install runs stale rules, and an
out-of-date model table is how the hook ends up reporting a context percentage
that is simply wrong.

## After installing

- Restart Claude Code in the project (hooks load when a session starts).
- Per dev, once: run `claude update` (old versions do not support the hook)
  and `/statusline` (so the human sees the context % too). The hook maps the
  model to its real context window (1M for current models, 200k for Haiku 4.5) and
  warns by percentage; a model it does not recognize gets its raw token count
  every 100k instead of a guessed size. Force percentage mode (or fix a
  mis-detected known model) with
  `"env": {"CLAUDE_CONTEXT_LIMIT": "1000000"}` in your
  `.claude/settings.local.json`. To change the warning thresholds, set
  `"CLAUDE_CONTEXT_WARN": "60,75"` the same way (default `"70,80"`).
- Decide with your team whether the installed files get **committed** (shared
  methodology, recommended for teams: everyone's agent follows the same rules)
  or **gitignored** (personal setup). Same for `docs/handoff/`: commit it as
  shared team history, or ignore it as private notes.

## What gets installed (into your project)

| File | Purpose |
|------|---------|
| `.claude/hooks/context-warn.sh` | PostToolUse hook: reads token usage from the transcript and keeps the agent aware of its window. A first report on the first tool call, informational checkpoints every 10% (10-60%), close-out warnings at 70% and 80%, revisit guards at 85/90/95/99% (each once per session). |
| `.claude/settings.json` | Hook registration (merged into your existing settings, never clobbered). |
| `.claude/commands/kickoff.md` | The `/kickoff` slash command: opens a session (reads the latest handoff **of your branch**, says where the work stood, and starts on what you asked; before the first edit it checks whether another open branch changes the same files). It asks only when there are two real ways to go on. |
| `.claude/commands/handoff.md` | The `/handoff` slash command: closes a session (writes the dated handoff with its metadata header, regenerates the index, hands over the literal close-out steps). |
| `.claude/commands/revisit.md` | The `/revisit` slash command: finds an old session in the library and returns the `claude --resume <session-id>` command to reopen its conversation. |
| `.claude/hooks/session-end.sh` | SessionEnd hook: launches the archiving of the session that just ended, detached, and prints nothing. A no-op until the archive is set up. |
| `.claude/hooks/turn-end.sh` | Stop hook: silent, except in a session you left working alone, which it keeps from going quiet until its time is up. |
| `.claude/hooks/session-start.sh` | SessionStart hook: tells the agent the session cycle at the start of every session (open with `/kickoff`; a hook will speak when it needs something). It names no close-out threshold and teaches no close-out procedure: those travel inside the warning that triggers them, so the agent cannot anticipate them. What it does say is that ending a session is the user's call. A conversation reopened from the archive gets the revisit rules instead, one resumed after a restart carries on, and one that just auto-compacted is told to salvage what remains into a handoff. |
| `.claude/hooks/.gitattributes`, `.claude/scripts/.gitattributes` | They keep the line endings that bash needs, so that the hooks work for somebody who clones the project on Windows. Your own lines in them are kept. |
| `.claude/scripts/relevio-installed.txt` | The SHA-256 of each file above that relevio copied, so that the uninstaller can tell its files from yours. |
| `docs/handoff/` | Where handoffs live. They accumulate; the newest one is the next session's starting point. |
| `.claude/scripts/relevio.sh` | Finds relevio's program for this system and runs it. Every other `.sh` file here is a door that goes through it. Downloads it once per version, and only runs it if its SHA-256 is the one in `relevio-checksums.txt`, which it checks again at each session start. |
| `.claude/scripts/relevio-index.sh` | Builds the library index from the header of every handoff on every branch, inside `.git` (or in `docs/handoff/INDEX.md`, to see it on GitHub, after `git config relevio.publishIndex true`). Fails loud naming the file and field if a header is malformed. |
| `.claude/scripts/relevio-open.sh` | Gathers what `/kickoff` opens with, in one call: the branch, its handoff and what it left pending, uncommitted files, a session that stopped without handing off (with the command that reopens it), and anything wrong. Changes nothing. |
| `.claude/scripts/relevio-recap.sh` | What the agent reads when you ask "how are we doing?": what reached the main branch, what each open branch left pending and what was committed after, what was decided and what nobody verified. The answer comes in the chat; nothing is written. |
| `.claude/scripts/relevio-trace.sh` | Answers "which sessions touched this path, and who has unmerged work on it right now". |
| `.claude/scripts/relevio-areas.sh` | Derives a handoff's `Areas:` value from a commit range, for fixing a header by hand. At close-out `relevio-header.sh` computes it with the same code, so the inclusive-range subtlety is handled in one place. |
| `.claude/scripts/relevio-header.sh` | Prints a session's handoff header with the mechanical fields (date, dev, branch, commits, areas, resume) computed, so the agent writes only the title, topics and summary. |
| `.claude/scripts/relevio-alone.sh` | Turns on and off, for one session, working alone while you are away, until a limit. The agent runs it when you say you are leaving, and when you are back. You can run its `stop` and `status` in a terminal. |
| `.claude/scripts/relevio-welcome.sh` | What the agent shows you the first time, after an update, or when you ask "what is relevio?": what is on in this project and what to say to turn on the rest. |
| `.claude/scripts/relevio-settings.sh` | Shows, applies and undoes what relevio changes in [Claude Code's own settings](reference.md#claude-codes-settings-only-if-you-say-yes), after you said yes. |
| `.claude/scripts/relevio-panel.sh` | The project's panel, measured each time: what waits for you, who is working, what is open and what was finished. Ask "show me the panel", or [see it beside the chat](reference.md#the-panel). |
| `.claude/scripts/relevio-state.sh` | Team mode, for a project where one agent leads others, and only if it is asked for: keeps the project's state in `docs/STATE.md` and says what in it is old. |
| `.claude/scripts/relevio-migrate.sh` | One-time conversion of pre-v0.22 handoff headers. Run once per repo when upgrading. |
| `.claude/scripts/relevio-archive.sh` | The encrypted conversation archive: setup, backfill, status, list, restore, keys, forget, the copy off this machine and the timestamps. See [Archiving every conversation](archive.md). |
| `docs/handoff/README.md` | A short note for whoever opens the folder without knowing relevio. Written once, with the first handoff. |

> **About `docs/handoff/` in this repository:** relevio is developed with
> relevio. Those notes (in Spanish) are this project's own session history,
> not something the installer ships. The same goes for its [state](STATE.md).

## ZCode (Z.ai) support

relevio also runs inside [ZCode](https://zcode.z.ai), Z.ai's agentic desktop
environment, as a plugin. ZCode's plugin format is Claude Code-compatible
(same manifest fallback, same `hooks/hooks.json` shape, same
`CLAUDE_PLUGIN_ROOT` variable), so the same plugin works on both hosts.

To install: in ZCode go to **Settings -> Plugins**, add
`compota334/relevio` as a marketplace, and install **relevio** from it. Then
enable hooks (they are off by default): put `{"hooks": {"enabled": true}}`
in `~/.zcode/cli/config.json`, and restart ZCode completely (plugins and
hooks resolve at startup).

How it measures usage there: ZCode sends a `transcript_path` in its hook
payloads, but that file is a throwaway per-event copy of recent messages
with NO token data in it, so relevio ignores it and instead queries ZCode's
local usage database (`~/.zcode/cli/db/db.sqlite`, read-only, keyed by the
session id the payload carries). This requires `python3` on the PATH. If the
database or python3 is missing, relevio says so loudly once per session
instead of failing silently; a nonstandard database location can be pointed
at with the `RELEVIO_ZCODE_DB` environment variable. GLM models get their
real windows, which ZCode makes smaller for some (GLM-5.4 gets 500k there); an unrecognized model gets the raw running count, as
always. Note that ZCode ignores project-level hooks by design, so the script
installer does NOT work there: the plugin is the only path.

The GLM Coding Plan also works in the opposite direction: GLM models plugged
into CLAUDE CODE itself (via Z.ai's Anthropic-compatible endpoint) are
recognized by the same window table, with no extra setup.

The measurements behind the port are in
[docs/2026-08-26_zcode-investigation.md](2026-08-26_zcode-investigation.md).

## Codex (experimental)

OpenAI's Codex CLI installs Claude Code plugins as they are: `/plugins`, add the
`compota334/relevio` marketplace, install relevio, and approve its hooks when Codex
asks (it runs none before that). Codex writes down the exact size of its window, so
the percentages need no table of models. What differs there:

- The close-out names no `/rename`, and the handoff's `Resume` line is
  `codex resume <id>`.
- Codex summarizes a conversation at 90% of its window and has no switch to turn
  that off. The handoff is asked for at 80%, before that.
- relevio changes no setting of Codex, and the encrypted archive does not keep its
  conversations.
- Codex does not list a plugin's commands. Ask for "the kickoff" or "a handoff" in
  plain words: the agent is told which file to follow.

Tried inside a real Codex (0.179.0, Linux) with a simulated model: the session
start, the reports, the 80% notice, a resumed session and a compaction all reach
the agent. Not tried yet in daily work. On Windows, Codex runs hooks
through `cmd.exe`, where relevio's are not expected to start.

## Upgrading from v0.21 or older

Until v0.21 the handoff header was read by people only, so `Branch:` could
carry prose and `Commits:` a `(10 commits)` suffix. Since v0.22 that header is
parsed, and it needs those values bare plus a new `Areas:` field. There is no
tolerant parser for the old shape: there is one migration, run once per repo.

```
bash .claude/scripts/relevio-migrate.sh
```

The installer tells you when a project needs this: after copying its files it
asks the generator whether the handoffs can be indexed, and prints the
generator's own reason if they cannot.

It leaves `Branch` bare and moves the explanation into the body as a
`Branch note:` line, drops the `Commits` suffix, and derives `Areas` from the
commit range with git. It never invents a value: if a range no longer resolves
because the history was rebased or squashed, it reports that file and leaves it
for you. Then rebuild the index, which checks the result, and commit the
converted handoffs:

```
bash .claude/scripts/relevio-index.sh
```

Handoffs that live on other branches are migrated by running the same pair on
each of those branches, which is also where that fix belongs: the commit that
carries a handoff is the commit that should carry its migration.

## Uninstall

What relevio changed in Claude Code's settings counts for all your projects, so put it back while
relevio is still there. Once back, Claude Code deletes old conversations again the next time it
starts: **copy `~/.claude/projects` first** if you want to keep them.

### The plugin

Claude Code runs nothing when a plugin is uninstalled, so the order matters:

1. In a session, say "undo relevio's settings". The agent shows you what changes, and runs
   `relevio-settings.sh restore` after your yes.
2. `claude plugin uninstall relevio@relevio`
3. Close your open sessions, and delete what stays outside your projects:
   `rm -rf ~/.cache/relevio ~/.claude/relevio.json ~/.claude/relevio-alone` (its program, your answers, and
   which sessions you left working alone).
4. In each project, `rm -rf .git/relevio` (the index and the session records).

If it is already uninstalled, take the lines out of `~/.claude/settings.json` by hand:
[which ones](reference.md#claude-codes-settings-only-if-you-say-yes). What they had before is in
`~/.claude/relevio.json`.

### The script installer

```bash
cd /path/to/your/project
curl -fsSL https://raw.githubusercontent.com/compota334/relevio/main/uninstall.sh | bash
```

It asks you, in the terminal, if it puts Claude Code's settings back. Where nobody can answer it
removes nothing until you say which: add `-s -- --restore-settings` or `-s -- --keep-settings`
after `bash`. For an install of
0.33 or older, which kept no record, it says so, and puts back Claude Code's own values.
If your own `settings.json` is not valid JSON, it stops and says so, unless you add `--keep-settings`.

It removes the hooks, the commands, the scripts, the settings entries and relevio's own lines in
`.gitignore`, preserving everything else you had in those files. A file is deleted only if its
content is exactly what relevio installed, in this version or any older one. One that you changed,
one of yours with the same name, or a link stays, and the uninstaller names it and says why (plus
the legacy `relevio.md` of v0.18-0.19 installs, removed only when its title
line proves it is relevio's). `docs/handoff/` is always KEPT: it is your
project's history. So is `~/.relevio`, the encrypted archive and its keys,
shared by every project: delete it yourself only if you want it gone. The downloaded program in
`~/.cache/relevio` is removed, and a project that still uses relevio downloads it again. Your
answers, in `~/.claude/relevio.json`, stay, and so do `docs/STATE.md` (team mode) and relevio's keys in this
clone's git configuration (`git config --local --remove-section relevio` takes them out). The
uninstaller names each one. In a `--private` install the `docs/handoff/` line stays in `.gitignore`
while the folder is there, so that your private handoffs are not committed by accident. The
uninstaller asks git if it really ignores them, and warns you, with their names, if it does not.
`~/.claude/relevio-alone/`, which says what sessions of any project you left working alone, stays too.
