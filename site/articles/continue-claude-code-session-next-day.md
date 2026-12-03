---
title: "How to continue a Claude Code session the next day without losing context"
published: false
description: "What claude --continue and claude --resume really restore, where they fall short, and how CLAUDE.md plus a handoff file carry context across sessions."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/continue-claude-code-session-next-day/
---

To continue a Claude Code session the next day, run `claude --continue` in the same project directory to reopen the most recent conversation, or `claude --resume` to pick an older one. That works as long as the transcript still exists and has not been compacted into a summary. For work that spans days, the reliable method is to keep durable project facts in `CLAUDE.md` and end each session with a short handoff file that the next session reads first.

## claude --continue vs --resume

Claude Code saves every conversation as you work, so you can return to it after closing the terminal. The [session docs](https://code.claude.com/docs/en/sessions) list the entry points:

- `claude --continue` (or `claude -c`) reopens the most recent session in the current directory.
- `claude --resume` (or `claude -r`) with no argument opens an interactive session picker.
- `claude --resume <name>` or `claude --resume <session-id>` resumes that session directly.
- `/resume` switches to another session from inside a running one; its alias is `/continue`.

So `--continue` is "pick up whatever I was doing last here", and `--resume` is "let me choose". The [CLI reference](https://code.claude.com/docs/en/cli-reference) adds a detail that matters for the next morning: `--continue` skips sessions created with `claude -p` or the Agent SDK. If yesterday's last run was a script, `--continue` will not open it; `claude --resume <session-id>` will.

Names make resuming easier than IDs. Start with `claude -n auth-refactor`, or rename mid-session with `/rename auth-refactor` ([commands reference](https://code.claude.com/docs/en/commands)), and tomorrow you type:

```bash
claude --resume auth-refactor
```

If you want to try a different direction without touching the original conversation, add `--fork-session`, which gives the resumed session a new ID:

```bash
claude --continue --fork-session
```

## What a resumed session actually restores

Per the [session docs](https://code.claude.com/docs/en/sessions#what-a-resumed-session-restores), resuming loads the conversation history (messages, tool calls and results), the model, and in most terminal cases the permission mode. Some launch flags are not restored and must be passed again, for example `--mcp-config`, `--add-dir`, `--settings` and `--allowedTools`. Background Bash and monitor tasks are not restored either.

There is one important exception in that history: if the session was compacted, it opens at a `Conversation compacted` row, and the messages that compaction summarized are not loaded again.

## The limits of resuming

Resuming is the right tool for yesterday's session. It gets weaker the further back you go:

1. **The transcript can be gone.** Transcripts live at `~/.claude/projects/<project>/<session-id>.jsonl`, and Claude Code deletes them after `cleanupPeriodDays`, 30 days by default ([where transcripts are stored](https://code.claude.com/docs/en/sessions#where-transcripts-are-stored)). After that, `--resume` cannot open it. Raising the setting is a one-line change ([how to stop the deletion](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)).
2. **The detail may already be a summary.** Auto-compact replaces a full context window with a summary, so what was tried, what failed and why a decision was made may not survive ([how to turn auto-compact off](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/)).
3. **A long transcript is a lot to reload.** A session that ended near the top of its window comes back near the top of its window, with little room for new work. The docs even describe a "Resume this conversation?" dialog that can appear on Pro, Max and Ultra plans when you resume a long conversation after a long break, estimating the share of your 5-hour usage limit it would use.

The third point is the one people underestimate. Reopening a week-old, nearly full session to continue working means paying for the whole history again and then running out of room halfway through the next task. A resumed old session is good for asking "why did we do X?"; it is a poor place to start new work.

## How to persist context across sessions

Two files do most of the work, and they hold different kinds of information.

**CLAUDE.md is for durable project facts.** The [memory docs](https://code.claude.com/docs/en/memory) say each session begins with a fresh context window, and that `CLAUDE.md` files carry knowledge across sessions. A project one lives at `./CLAUDE.md` or `./.claude/CLAUDE.md`, and the docs suggest it hold build and test commands, coding standards, architectural decisions, naming conventions and common workflows, kept under about 200 lines. `/init` creates one and `/memory` edits it. Facts that are true next month belong here.

**A handoff file is for session state.** "The migration is half written, the test for the retry path still fails, and we ruled out the queue approach because of ordering" is not a project rule. It is true today and stale in a week. Putting it in `CLAUDE.md` would load yesterday's state into every future session. It belongs in a dated note instead, for example:

```
docs/handoff/2026-12-03_retry-logic.md
```

Keep handoffs in the repository and commit them, so they travel with the code and survive whatever happens to `~/.claude`. Never overwrite an old one; the dates are what let the newest one be the starting point and the rest be history.

## How to write a good session handoff

A handoff is written for a reader with no memory of the session: the next agent, or you after a weekend. Write it before closing, while the understanding is still loaded, in roughly this order:

1. **Context**: what the work is and why, in two or three sentences.
2. **What was done, with commit hashes**: so the next session can check each claim against `git log` instead of trusting it.
3. **Files touched**: where to look first.
4. **Lessons learned**: only the ones that cost real effort.
5. **Pending work, in order**: the next step first, not an unsorted wish list.
6. **Why things were left open**: the reasoning, not just the title. "Retry fix pending" is a title; "the obvious fix breaks idempotency because the webhook can arrive twice" is reasoning.
7. **State git does not capture**: running services, which environment is the source of truth, long jobs that can be resumed.

The sixth item is the most valuable. The next session can re-read a file cheaply, but re-deriving that three approaches were already ruled out can cost it half a window.

Then start the next day with a fresh session whose first message is "read the latest handoff in `docs/handoff/` before touching any code". Keep yesterday's conversation available for questions with `claude --resume`.

## Is there built-in session handoff?

Not as of this writing. The feature request [anthropics/claude-code#11455](https://github.com/anthropics/claude-code/issues/11455), "Session Handoff / Continuity Support", opened in November 2025, describes exactly this problem (multi-day workflows that force you to re-brief Claude every morning) and is still open.

## Doing all of this automatically

I built [relevio](https://compota334.github.io/relevio/), a free and open source Claude Code plugin, to make this cycle the default. It:

- tells the agent how full its context window is, in tokens, about every 10%, and at 80% hands it the checklist to close with a handoff;
- writes handoffs to `docs/handoff/YYYY-MM-DD_<short-title>.md` with commit hashes, pending work and the reasoning behind anything left open, and catalogs them in `docs/handoff/INDEX.md`;
- gives you `/kickoff` to open the next session from the latest handoff of your branch, and `/handoff` to write one;
- records in each handoff a `Resume:` line with `claude --resume <session-id>`, and `/revisit <topic>` finds an old session and gives you that command;
- turns off the three automatic compactions and raises `cleanupPeriodDays` to 36500, and optionally keeps an encrypted copy of every conversation.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

Whether you use relevio or a handoff file written by hand, the habit is the same: end each session on purpose, and start the next one from a note instead of from a week of transcript.
