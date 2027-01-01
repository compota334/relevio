---
title: "Claude Code deletes conversations after 30 days: the one-line fix"
published: false
description: "claude --resume can't find an old session? Claude Code deletes transcripts after 30 days by default. How to stop it, and what the fix misses."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/
---

If `claude --resume` no longer lists a conversation from last month, Claude Code deleted it. By default it removes every transcript older than 30 days, controlled by the `cleanupPeriodDays` setting. To stop it, add this to `~/.claude/settings.json` (create the file if it doesn't exist):

```json
{
  "cleanupPeriodDays": 36500
}
```

That's 100 years. If the file already has other keys, leave them alone and add this one.

A few things that trip people up:

1. **It has to go in your user settings**, not in a project's `.claude/settings.json`. The cleanup runs over every project on the machine, so a value set in one project leaves the others unprotected.
2. **Use a plain whole number.** Not `"30"` in quotes, not a fraction. `0` is rejected as invalid.
3. **If your company manages Claude Code, its value wins.** A `cleanupPeriodDays` in `managed-settings.json` or pushed from the admin console overrides whatever you put in your own file.

Sessions started or last continued in the Claude desktop app are kept at any age since Claude Code v2.1.248. The ones at risk are terminal and IDE sessions.

## Why this happens

Each conversation is a `.jsonl` file under `~/.claude/projects/<project>/`. A cleanup step deletes the ones older than `cleanupPeriodDays`. It doesn't ask, doesn't warn, and there's no trash folder. Once the file is gone, `--resume` has nothing to open.

For a five-minute question that doesn't matter. For the session where you and the agent spent an afternoon working out why a module is built the way it is, it means that reasoning quietly expires a month later.

To see what you still have:

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

If nothing is much older than a month, the cleanup has been doing its job.

## If the conversation is already gone

Changing the setting doesn't bring anything back. Your only real chance is a backup of `~/.claude/projects` from before the file was deleted (Time Machine, a disk snapshot, a sync folder). I wrote up [how to look for one and restore it](https://compota334.github.io/relevio/articles/recover-deleted-claude-code-conversations/) separately.

## The setting isn't a guarantee

The fix stops the routine 30-day deletion. It doesn't cover everything: [anthropics/claude-code#41458](https://github.com/anthropics/claude-code/issues/41458), still open, reports transcripts deleted even with the value at 36500 or higher, apparently around updates and restarts.

So if a conversation really matters, keep a copy somewhere outside `~/.claude/projects`. Claude Code's cleanup never looks anywhere else.

## A related trap: auto-compact

A transcript you kept is only useful if it still has the detail. When a conversation fills the context window, Claude Code's auto-compact replaces it with a summary, and what you tried, what failed and why you chose one approach are gone from it. There are three automatic compactions (`autoCompactEnabled`, `precomputeCompactionEnabled` and `idleCompaction`), and setting all three to `false` turns them off. [More on that, and what to do instead](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/).

## If you'd rather not manage this by hand

I kept losing sessions this way, so I built [relevio](https://compota334.github.io/relevio/), a free, open source Claude Code plugin. On the first session it asks you, and if you say yes it sets `cleanupPeriodDays` to 36500 and turns off the three compactions. It can put the old values back. It also has the agent end each session with a dated handoff note in your repo that the next session reads first, and it can keep an encrypted copy of every conversation outside `~/.claude` that you can restore so `claude --resume` opens it again.

What it can't do: override a value your organization sets in managed settings, or recover a conversation that was deleted before you set up the archive.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

Either way, change the setting now. Your oldest conversations are already on the 30-day clock.
