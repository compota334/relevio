---
title: "Claude Code session memory and handoff tools compared"
published: false
description: "Eight ways to carry context from one Claude Code session to the next, from built-in auto memory to handoff plugins, described from their own docs."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/claude-code-session-memory-tools-compared/
---

Every Claude Code session starts with an empty context window, and the tools that fix that fall into two families. **Memory tools** record what happens and load it back automatically: Anthropic's built-in auto memory, claude-mem and claude-remember. **Handoff tools** have the agent write a document at the end of a session that the next one starts from: claude-handoff, cc-handoff, auto-handoff, handover and relevio. If you want the model to remember without you doing anything, pick from the first family; if you want a deliberate, readable note at each session boundary, pick from the second.

Disclosure: I built relevio, one of the tools below. Every description here comes from the tool's own README or docs, read on December 3, 2026, and star counts are from the GitHub API as of December 2026.

## Claude Code's built-in memory (CLAUDE.md and auto memory)

- **What it is:** two mechanisms in Claude Code itself. CLAUDE.md files hold instructions you write; auto memory holds notes Claude writes itself from your corrections and preferences ([docs](https://code.claude.com/docs/en/memory)).
- **Where state lives:** CLAUDE.md in `~/.claude/CLAUDE.md` (you, all projects) or `./CLAUDE.md` (the project, shared through git). Auto memory in `~/.claude/projects/<project>/memory/`, machine-local and shared by all worktrees of a repository.
- **How it starts a new session:** CLAUDE.md loads in every session; with auto memory on, the first 200 lines or 25KB of `MEMORY.md` load at session start.
- **Install:** nothing to install. Auto memory is on by default in local sessions; `/memory` toggles it, or set `autoMemoryEnabled: false`.
- **License:** part of Claude Code.

## claude-mem

- **What it is:** a plugin that "runs a second agent beside it that takes notes while it works" ([README](https://github.com/thedotmack/claude-mem)). Hooks hand each tool call to a local worker, an observer turns that activity into observations, and the agent searches them through MCP tools and a mem-search skill.
- **Where state lives:** SQLite at `~/.claude-mem/claude-mem.db`, with Chroma adding semantic search on top of keyword search. Cloud sync is opt-in; anonymous usage analytics are on by default and can be disabled.
- **How it starts a new session:** the agent gets a compact index of relevant observations and fetches details on demand. Memory injection starts on the second session in a project.
- **Install:** `npx claude-mem install`, or `/plugin marketplace add thedotmack/claude-mem` then `/plugin install claude-mem`. It works with Claude Code, Codex, Cursor, OpenCode and other agents. The observer can run on a hosted service (30-day trial), your own OpenRouter or Gemini key, or your Anthropic plan.
- **License:** Apache-2.0. 121,580 stars as of December 2026.

## claude-remember

- **What it is:** a plugin that saves sessions automatically, compresses them through Haiku into layered daily summaries, and loads them back at session start ([README](https://github.com/Digital-Process-Tools/claude-remember)).
- **Where state lives:** `.remember/` inside the project by default, or `~/.remember/<slug>/` in external storage mode. Files include `remember.md` (the handoff note from the last session), `now.md`, `today-*.md`, `recent.md` and `archive.md`.
- **How it starts a new session:** a SessionStart hook injects those files into context, with no prompt from you.
- **Install:** `/plugin marketplace add Digital-Process-Tools/claude-marketplace` then `/plugin install remember@dpt-plugins`. Needs Python 3.9+, `jq` and a Claude CLI with Haiku access; the README estimates under $0.01 per session save.
- **License:** a custom "Community License" (free for personal, educational and internal business use, per its LICENSE file). 219 stars as of December 2026.

## claude-handoff (392fyc)

- **What it is:** a `/handoff` skill that synthesizes the conversation into a self-contained "Starting Prompt" and can launch the next session for you ([README](https://github.com/392fyc/claude-handoff)).
- **Where state lives:** `~/.claude/projects/<encoded-cwd>/memory/session-handoff.md`, inside Claude Code's auto memory folder.
- **How it starts a new session:** it optionally opens a new terminal tab running `claude`, and a SessionStart hook injects the handoff document as context. It runs only when you type `/handoff`.
- **Install:** `claude plugin marketplace add 392fyc/claude-handoff` then `claude plugin install claude-handoff@claude-handoff`. Python 3.8+, standard library only.
- **License:** MIT.

## cc-handoff (rhuss)

- **What it is:** a plugin whose `/handoff` writes a narrative document with five sections: Session Summary, Key Decisions, Unfinished Work, Context & Gotchas, and Next Steps ([README](https://github.com/rhuss/cc-handoff)).
- **Where state lives:** `~/.claude/handoffs/<project>/`, with YAML front matter (project, timestamp, branch, summary). Loaded handoffs move to `consumed/`, and retention limits are configurable.
- **How it starts a new session:** a SessionStart hook tells you how many handoffs are pending; you say "load handoff" or "load latest handoff".
- **Install:** clone the repository and run `make install`.
- **License:** Apache-2.0.

## auto-handoff (obie)

- **What it is:** a plugin that runs a handoff command after a session has been idle for 50 minutes, while the one-hour prompt cache is still warm ([README](https://github.com/obie/auto-handoff)).
- **Where state lives:** the bundled skill writes `docs/handoffs/<timestamp>-<slug>.md` (goal, status, decisions, dead ends, files, next steps, open questions) and commits nothing.
- **How it starts a new session:** a fresh session resumes from that file; the idle time and the command are configurable, so it can trigger another handoff tool.
- **Install:** `/plugin marketplace add obie/auto-handoff` then `/plugin install auto-handoff@auto-handoff`. It uses the function hooks plugin API, which the README describes as early access.
- **License:** MIT. 106 stars as of December 2026.

## handover (marcj)

- **What it is:** a `/handover` skill meant for use around 80% context, plus a `/takeover` skill to recover a session closed without one and an optional statusline showing context usage ([README](https://github.com/marcj/handover)).
- **Where state lives:** one living document, `.claude/handover.md`, that accumulates learnings, dead ends and a generation log across sessions. Each handover also makes a WIP commit.
- **How it starts a new session:** you tell the next agent to read `.claude/handover.md`, which includes an init checklist.
- **Install:** ask Claude to install it from the repository, or copy the skill files into `.claude/skills/` by hand.
- **License:** MIT, as stated in the README.

## relevio

- **What it is:** a plugin that makes every session end with a written handoff the next one starts from ([README](https://github.com/compota334/relevio)). It turns off Claude Code's 30-day conversation deletion (`cleanupPeriodDays` to 36500) and its three automatic compactions, and tells the agent its context usage in tokens about every 10%, with the close-out checklist arriving at 80%.
- **Where state lives:** one dated file per session in `docs/handoff/`, committed to git. Its header (date, branch, commit range, touched areas, the `claude --resume` command) is computed from git, and a generated `INDEX.md` catalogs every handoff on every branch. An optional archive keeps an age-encrypted copy of every conversation in `~/.relevio/`.
- **How it starts a new session:** `/relevio:kickoff` reads the latest handoff of your branch, shows a board of open work per branch, and asks which branch to continue on. Teams get one lane per branch ([teams](https://github.com/compota334/relevio/blob/main/docs/teams.md)).
- **Install:** the plugin commands at the end of this article, or a script installer that commits it into one repository. Needs Linux or macOS, a git repository and `jq`.
- **License:** MIT.

## When relevio is the wrong choice

- **You want search over past sessions.** relevio has no semantic or full-text search; `/revisit` finds sessions through the handoff index. claude-mem offers keyword and semantic search.
- **You want memory the model writes automatically.** relevio writes nothing until a handoff is asked for. Auto memory, claude-mem and claude-remember record as you work.
- **You are not in a git repository, or you are on Windows.** relevio needs a git repository and supports Linux and macOS.
- **You want sessions to keep going by themselves.** relevio deliberately turns compaction off, so a session that fills its window stops instead of being summarized ([why](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/)).
- **You use agents other than Claude Code and ZCode.** claude-mem also supports Codex, Cursor, OpenCode and other agents.

## How to choose

- If you want zero setup and short, durable preferences, use CLAUDE.md and auto memory.
- If you want automatic capture plus search across many agents, use claude-mem.
- If you want automatic layered summaries stored in the project folder, use claude-remember.
- If you want `/handoff` to open the next session for you, use 392fyc/claude-handoff.
- If you want handoffs kept outside the repository and loaded on request, use cc-handoff.
- If you walk away from sessions and want a handoff written before the cache expires, use auto-handoff.
- If you want one living document that accumulates learnings, use marcj/handover.
- If you want per-session handoffs in git with git-computed headers, no compaction or 30-day deletion, and per-branch lanes for a team, use relevio.

These tools are not exclusive: CLAUDE.md works alongside any of them, and auto-handoff can trigger another plugin's handoff command. Whatever you choose, check that old conversations survive Claude Code's default 30-day cleanup ([details](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)).

## Trying relevio

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
