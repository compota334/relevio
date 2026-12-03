---
title: "Claude Code deletes your conversations after 30 days: how to stop it"
published: false
description: "Why claude --resume suddenly cannot find an old session, what cleanupPeriodDays does, the one-line fix, and what the fix does not cover."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/
---

You try to reopen a conversation from last month with `claude --resume`, and it is not in the list. You did not delete it. Claude Code did.

Claude Code keeps every conversation as a transcript file in `~/.claude/projects/`. A cleanup step runs on its own and **deletes every transcript older than `cleanupPeriodDays`, which is 30 days by default**. There is no prompt, no warning and no trash folder. Once the file is gone, `claude --resume` cannot open that conversation again.

Sessions started or last continued in the Claude desktop app are kept at any age since Claude Code v2.1.248; the ones at risk are terminal and IDE sessions.

For a throwaway chat that is fine. For a session where you and the agent spent hours deciding how a module should work, it means the reasoning behind your code disappears a month later.

## The fix: raise cleanupPeriodDays

Open `~/.claude/settings.json` (create it if it does not exist) and set a very large value:

```json
{
  "cleanupPeriodDays": 36500
}
```

36500 days is 100 years. Three details matter:

1. **Put it in your user settings, not in a project's `.claude/settings.json`.** The cleanup runs over every project on the machine, so a value set inside one project does not protect the others.
2. **Use a whole number.** A string such as `"30"` or a fraction is not what you want there.
3. **If your organization manages Claude Code, its setting wins.** A `cleanupPeriodDays` in `managed-settings.json` (or pushed from the admin console) applies whatever your own file says.

Keep the other keys of your settings file as they are; you are only adding one.

## What the fix does not cover

Raising the value stops the routine 30-day deletion. It does not stop every way a transcript can disappear:

- There are open reports of transcripts being deleted even with the setting at 36500 or higher, apparently around updates and restarts ([anthropics/claude-code#41458](https://github.com/anthropics/claude-code/issues/41458)), and of cleanup removing sessions newer than the configured period ([#59248](https://github.com/anthropics/claude-code/issues/59248)).
- A transcript that was already deleted does not come back.

So if a conversation really matters, the only full protection today is **a copy of it outside `~/.claude/projects`**, where Claude Code's cleanup never looks.

## Check what you still have

To see how many conversations Claude Code is keeping right now, and how much space they use:

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

If the oldest files are about a month old, the cleanup has been running.

## The other half of the problem: auto-compact

Keeping the transcript is only useful if the transcript still has the detail. When a conversation fills the context window, Claude Code's **auto-compact** replaces it with a summary, and what was tried, what failed and why a decision was made are no longer there. Claude Code has three automatic compactions (`autoCompactEnabled`, `precomputeCompactionEnabled` and `idleCompaction`); setting all three to `false` turns them off ([how, and what to do instead](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/)).

With compaction off, a long session ends when the window is full, so it pays to close it on purpose before that: write down what was done and what is pending, and start the next session from that note.

## Doing all of this automatically

I built [relevio](https://compota334.github.io/relevio/), a free and open source Claude Code plugin, to stop losing sessions this way. It:

- sets `cleanupPeriodDays` to 36500 and turns off the three automatic compactions, and tells you the values they had before;
- tells the agent how full its context window is, in tokens, about every 10%, since the model cannot see that itself;
- ends each session with a dated handoff file in your repository, which the next session reads before touching code;
- optionally keeps an encrypted copy of every conversation outside `~/.claude`, which can be put back so `claude --resume` opens it again.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

Whether you use it or just change the setting by hand, change it today: the 30-day clock is already running on your oldest conversations.
