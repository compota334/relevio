---
title: "How to continue yesterday's Claude Code session (and when you shouldn't)"
published: false
description: "claude --continue reopens your last session, claude --resume lets you pick one. What they restore, what they lose, and a better way to start day two."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/continue-claude-code-session-next-day/
---

Open a terminal in the same project directory and run:

```bash
claude --continue
```

That reopens the most recent conversation in that directory. If yesterday's session wasn't the last one, run `claude --resume` instead and pick it from the list.

That's usually all you need. The rest of this page is about the cases where it doesn't work, and why for multi-day work you may not want to reopen the old session at all.

## If --continue opens the wrong session, or nothing

A few things trip people up, all from the [session docs](https://code.claude.com/docs/en/sessions) and the [CLI reference](https://code.claude.com/docs/en/cli-reference):

- **Wrong directory.** `--continue` (or `-c`) only looks at sessions from the directory you're in.
- **Your last run was a script.** `--continue` skips sessions created with `claude -p` or the Agent SDK. Use `claude --resume <session-id>` for those.
- **You're already inside Claude Code.** Type `/resume` (alias `/continue`) to switch sessions without quitting.
- **The transcript is gone.** Transcripts live in `~/.claude/projects/<project>/<session-id>.jsonl` and are deleted after `cleanupPeriodDays`, 30 days by default ([details](https://code.claude.com/docs/en/sessions#where-transcripts-are-stored)). Past that, there is nothing to resume. Raising the setting is a one-line change ([how to stop the deletion](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)).

To make tomorrow easier, name the session. Start with `claude -n auth-refactor`, or run `/rename auth-refactor` mid-session ([commands reference](https://code.claude.com/docs/en/commands)). Then:

```bash
claude --resume auth-refactor
```

If you want to try a different approach without touching the original conversation, `claude --continue --fork-session` resumes it under a new session ID.

## What comes back and what doesn't

Resuming loads the conversation history (messages, tool calls and their results), the model, and in most terminal cases the permission mode ([what a resumed session restores](https://code.claude.com/docs/en/sessions#what-a-resumed-session-restores)).

It does not restore some launch flags, such as `--mcp-config`, `--add-dir`, `--settings` and `--allowedTools`. Pass them again. Background Bash and monitor tasks don't come back either.

And if the session was compacted, it opens at a `Conversation compacted` row. Whatever got summarized is not loaded again. That summary is often where the useful part went: what you tried, what failed, why you picked one approach over another ([how to turn auto-compact off](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/)).

## Why reopening a long session is a bad place to start work

A session that ended near the top of its context window comes back near the top of its context window. You pay to reload all of it, and then you have little room left for today's task. The docs even mention a "Resume this conversation?" dialog that can appear on Pro, Max and Ultra plans when you resume a long conversation after a long break, with an estimate of how much of your 5-hour usage limit it would use.

So: resume the old session when you want to ask it something ("why did we drop the queue approach?"). For new work, start a fresh session and give it a short written summary of where things stand.

## The two files that carry context between days

Each session starts with an empty context window. The [memory docs](https://code.claude.com/docs/en/memory) point to `CLAUDE.md` for what should carry over. Split what you know into two kinds:

**Facts that will still be true next month** go in `CLAUDE.md` (at `./CLAUDE.md` or `./.claude/CLAUDE.md`): build and test commands, conventions, architectural decisions. The docs suggest keeping it under about 200 lines. `/init` creates one and `/memory` edits it.

**Where today's work stands** goes in a dated note, for example `docs/handoff/2026-12-03_retry-logic.md`. "The migration is half written, the retry test still fails, and the queue approach is out because of ordering" is true today and wrong next week. In `CLAUDE.md` it would be loaded into every future session.

Commit the handoffs. They then travel with the code and don't depend on what happens to `~/.claude`. Don't overwrite old ones; the newest is where you start, the rest are history.

## What to put in the handoff

Write it before you close the session, while Claude still has everything loaded. Ask it to cover:

1. What the work is and why, in two or three sentences.
2. What got done, with commit hashes, so the next session can check against `git log` instead of trusting the note.
3. Which files were touched.
4. Lessons that cost real effort, and only those.
5. Pending work, next step first.
6. Why each open item is still open.
7. Anything git doesn't show: running services, which environment is the source of truth, long jobs that can be resumed.

Item 6 is the one that saves the most time. "Retry fix pending" tells the next session nothing. "The obvious fix breaks idempotency because the webhook can arrive twice" saves it from rediscovering that the hard way. Rereading a file is cheap; rediscovering three dead ends is not.

Next morning, open a fresh session and make the first message: "read the latest handoff in `docs/handoff/` before touching any code." Yesterday's conversation is still there for questions via `claude --resume`.

There is no built-in handoff feature as of this writing. The request is [anthropics/claude-code#11455](https://github.com/anthropics/claude-code/issues/11455), "Session Handoff / Continuity Support", opened in November 2025.

## If you'd rather not do this by hand

I wrote [relevio](https://compota334.github.io/relevio/), a free, open source Claude Code plugin, to make this routine automatic. What it does:

- Tells the agent how full its context window is, in tokens, about every 10%, and at 80% gives it the checklist to close the session with a handoff.
- Writes handoffs to `docs/handoff/YYYY-MM-DD_<short-title>.md` and builds an index of all of them.
- `/relevio:kickoff` opens a session from the latest handoff of your branch; `/relevio:handoff` writes one.
- Each handoff records the `claude --resume <session-id>` command for its conversation, and `/relevio:revisit <topic>` finds an old session for you.
- Has the agent stop its subagents, timers and background tasks before closing, or write down in the handoff the ones you want kept. On Linux it also names any process a closed session left running.
- Turns off Claude Code's three automatic compactions, raises `cleanupPeriodDays` to 36500, and can optionally keep an encrypted copy of every conversation.

It doesn't change what `--resume` restores, and the handoff is still written by the agent, so it is only as good as what the session knew. What relevio adds is the timing and the routine: the warning comes while there is still room to write it.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
