---
title: "Claude Code memory between sessions: 8 tools compared"
published: false
description: "Claude Code forgets everything between sessions. Eight tools that fix it, from built-in auto memory to handoff plugins, and which one fits your case."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/claude-code-session-memory-tools-compared/
---

Every new Claude Code session starts with an empty context window. The tools that fix this come in two kinds. Memory tools record what happens as you work and load it back on their own: Claude Code's built-in auto memory, claude-mem and claude-remember. Handoff tools have the agent write a note at the end of a session, and the next session starts from that note: claude-handoff, cc-handoff, auto-handoff, handover and relevio.

If you want it to just remember, with no effort from you, pick a memory tool. If you would rather have a readable note at each session boundary that you can check and correct, pick a handoff tool.

The short version, by situation:

- Zero setup, and you mostly need preferences and project rules to stick: CLAUDE.md plus auto memory, already in Claude Code.
- Automatic capture with search, and you also use Codex, Cursor or OpenCode: claude-mem.
- Automatic daily summaries stored inside the project folder: claude-remember.
- A `/handoff` command that also opens the next session for you: claude-handoff.
- Handoffs kept outside the repo and loaded only when you ask: cc-handoff.
- You often walk away mid-session: auto-handoff writes one after 50 idle minutes.
- One running document of learnings and dead ends: handover.
- One handoff per session committed to git, with per-branch lanes for a team, and compaction and the 30-day deletion turned off: relevio.

The eight side by side:

| Tool | Who writes the notes, and when | Where they are kept |
|---|---|---|
| **CLAUDE.md and auto memory** | You write the first; Claude writes the second as you work | In the repo, and in `~/.claude/projects/<project>/memory/` |
| **claude-mem** | A second agent, as you work | A database, `~/.claude-mem/claude-mem.db` |
| **claude-remember** | Haiku, as daily summaries | `.remember/` in the project |
| **claude-handoff** | The agent, when you type `/handoff` | `~/.claude/projects/<encoded-cwd>/memory/` |
| **cc-handoff** | The agent, when you type `/handoff` | `~/.claude/handoffs/<project>/` |
| **auto-handoff** | The agent, after 50 idle minutes | `docs/handoffs/`, not committed |
| **handover** | The agent, when you type `/handover` | One file, `.claude/handover.md` |
| **Relevio** | The agent, when the session ends | `docs/handoff/`, committed to git |

Disclosure: I built relevio. To keep this fair, every description below comes from each tool's own README or docs, read on December 3, 2026 (relevio's was updated on December 30). Star counts are from the GitHub API, December 2026.

## Built-in: CLAUDE.md and auto memory

Claude Code has two mechanisms of its own ([docs](https://code.claude.com/docs/en/memory)). CLAUDE.md holds instructions you write: `~/.claude/CLAUDE.md` for all your projects, `./CLAUDE.md` for one project, shared through git. It loads in every session.

Auto memory holds notes Claude writes itself from your corrections and preferences. It lives in `~/.claude/projects/<project>/memory/`, stays on your machine, and is shared by all worktrees of a repository. At session start the first 200 lines or 25KB of `MEMORY.md` load. It is on by default in local sessions; `/memory` toggles it, or set `autoMemoryEnabled: false`.

Nothing to install, and it works alongside every tool below. It is built for durable facts about you and the project, not for "where did I leave off yesterday".

## claude-mem

The heavyweight of the group, with 121,580 stars. It "runs a second agent beside it that takes notes while it works" ([README](https://github.com/thedotmack/claude-mem)). Hooks hand each tool call to a local worker, an observer turns that activity into observations, and the agent searches them through MCP tools and a mem-search skill. A new session gets a compact index of relevant observations and fetches details on demand. Memory injection starts on the second session in a project.

Storage is SQLite at `~/.claude-mem/claude-mem.db`, with Chroma adding semantic search on top of keyword search. Cloud sync is opt-in. Anonymous usage analytics are on by default and can be turned off, which is worth knowing before you install.

Install with `npx claude-mem install`, or `/plugin marketplace add thedotmack/claude-mem` then `/plugin install claude-mem`. The observer can run on a hosted service (30-day trial), your own OpenRouter or Gemini key, or your Anthropic plan. It also works with Codex, Cursor, OpenCode and other agents. Apache-2.0.

## claude-remember

Saves sessions automatically, compresses them through Haiku into layered daily summaries, and a SessionStart hook loads them back without you asking ([README](https://github.com/Digital-Process-Tools/claude-remember)). Files live in `.remember/` inside the project (or `~/.remember/<slug>/` in external storage mode): `remember.md` is the note from the last session, then `now.md`, `today-*.md`, `recent.md` and `archive.md`.

Install with `/plugin marketplace add Digital-Process-Tools/claude-marketplace` then `/plugin install remember@dpt-plugins`. Needs Python 3.9+, `jq` and a Claude CLI with Haiku access; the README estimates under $0.01 per session save. The license is a custom "Community License", free for personal, educational and internal business use per its LICENSE file, so read it if that matters to you. 219 stars.

## claude-handoff (392fyc)

A `/handoff` skill that turns the conversation into a self-contained "Starting Prompt" ([README](https://github.com/392fyc/claude-handoff)). It saves it to `~/.claude/projects/<encoded-cwd>/memory/session-handoff.md`, inside auto memory's folder. It can open a new terminal tab running `claude`, and a SessionStart hook injects the handoff there. It only runs when you type `/handoff`.

Install with `claude plugin marketplace add 392fyc/claude-handoff` then `claude plugin install claude-handoff@claude-handoff`. Python 3.8+, standard library only. MIT.

## cc-handoff (rhuss)

`/handoff` writes a narrative document with five sections: Session Summary, Key Decisions, Unfinished Work, Context & Gotchas, and Next Steps ([README](https://github.com/rhuss/cc-handoff)). Handoffs go to `~/.claude/handoffs/<project>/` with YAML front matter (project, timestamp, branch, summary), so they stay out of your repo. At session start a hook tells you how many are pending, and you say "load handoff" or "load latest handoff". Loaded ones move to `consumed/`; retention limits are configurable.

Install by cloning the repository and running `make install`. Apache-2.0.

## auto-handoff (obie)

This one solves a specific problem: you step away and the session goes cold. After 50 idle minutes, while the one-hour prompt cache is still warm, it runs a handoff command ([README](https://github.com/obie/auto-handoff)). The bundled skill writes `docs/handoffs/<timestamp>-<slug>.md` (goal, status, decisions, dead ends, files, next steps, open questions) and commits nothing. The idle time and the command are configurable, so it can trigger another tool's handoff instead.

Install with `/plugin marketplace add obie/auto-handoff` then `/plugin install auto-handoff@auto-handoff`. It uses the function hooks plugin API, which the README calls early access. MIT, 106 stars.

## handover (marcj)

Instead of one file per session, handover keeps one living document, `.claude/handover.md`, that accumulates learnings, dead ends and a generation log ([README](https://github.com/marcj/handover)). You run `/handover` at around 80% context; each run also makes a WIP commit. If a session closed without one, `/takeover` recovers it. There is an optional statusline showing context usage. The next agent starts when you tell it to read `.claude/handover.md`, which includes an init checklist.

Install by asking Claude to install it from the repository, or copy the skill files into `.claude/skills/`. MIT, per the README.

## Relevio

Mine, so read this one with that in mind ([README](https://github.com/compota334/relevio)). Every session ends with a written handoff, one dated file per session in `docs/handoff/`, committed to git. The header (date, branch, commit range, touched areas, the `claude --resume` command) is computed from git rather than written by the model, and a generated index, kept out of your commits, lists every handoff on every branch.

If you say yes, it also changes two Claude Code defaults: it sets `cleanupPeriodDays` to 36500 so conversations are not deleted after 30 days, and it turns off the three automatic compactions. It tells the agent its context usage in tokens about every 10%, and the close-out checklist arrives at 80%. An optional archive keeps an age-encrypted copy of every conversation in `~/.relevio/`.

To start, `/relevio:kickoff` reads the latest handoff of your branch and goes on from it, and asks which branch to continue only when your last work was left on another one. On a team each branch is its own lane ([teams](https://github.com/compota334/relevio/blob/main/docs/teams.md)). Runs on Linux, macOS and Windows; needs a git repository. Besides Claude Code it works in ZCode, and in Codex as an experiment. MIT.

## When relevio is the wrong pick

- You want to search past sessions. Relevio has no semantic or full-text search; `/relevio:revisit` finds sessions through the handoff index. claude-mem has keyword and semantic search.
- You want memory that writes itself. Relevio writes a handoff only when a session ends, when you ask for it or its 80% warning prompts the agent. Auto memory, claude-mem and claude-remember record as you go.
- You are not in a git repository. Relevio's handoffs live in git.
- You want long sessions to keep going on their own. Relevio advises you to turn compaction off, and then a session that fills its window stops instead of being summarized ([why](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/)).
- You use Cursor, OpenCode or another agent besides Claude Code and ZCode. Relevio's Codex support is experimental: tried inside a real Codex on Linux with a simulated model, not yet in daily work, and the encrypted archive does not keep Codex conversations. claude-mem covers Codex, Cursor, OpenCode and others.

## Mixing them

These tools are not exclusive. CLAUDE.md works with any of them, and auto-handoff can trigger another plugin's handoff command. Whatever you pick, check that your old conversations survive Claude Code's default 30-day cleanup ([details](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)).

To try relevio:

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
