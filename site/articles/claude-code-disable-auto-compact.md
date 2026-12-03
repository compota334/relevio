---
title: "How to turn off auto-compact in Claude Code, and what to do instead"
published: false
description: "The three settings that make Claude Code summarize your conversation behind your back, how to turn all of them off, and how to work once the session can no longer compact itself."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/
---

You come back to a long Claude Code session and find "Compacted" at the top. The conversation is still there, but what the agent knew is now a summary: which approaches it tried, which ones failed, the exact error messages, why a decision went one way. The next answers are built on that summary, and the detail does not come back.

That is auto-compact. Claude Code does it to keep a session going when the context window fills up. If you would rather keep the full detail and decide yourself when a session ends, you can turn it off.

## The three automatic compactions

Claude Code does not compact in one way but in three, and all three are on by default:

- `autoCompactEnabled`: compacts the conversation when the context window fills.
- `precomputeCompactionEnabled`: writes that summary in the background before it is needed. You see it as "Compacted using a summary written while you were away".
- `idleCompaction`: since v2.1.290, compacts a long conversation left idle for about an hour, shortly before its prompt cache expires. You see it as "Compacted while idle".

Turning off only the first one still leaves the other two.

## How to turn them off

Add the three keys to a settings file:

```json
{
  "autoCompactEnabled": false,
  "precomputeCompactionEnabled": false,
  "idleCompaction": false
}
```

Where you put them decides where they apply:

- `~/.claude/settings.json` applies to every project on your machine.
- A project's `.claude/settings.json` applies to that project, and to every teammate who clones it if the file is committed.

Write all three even if your Claude Code version does not know one of them yet. Older versions ignore a key they do not recognize, and having it there means a later update cannot start compacting without warning. Keep the other keys of the file as they are.

Typing `/compact` yourself still works: that is your own decision, not an automatic one.

## What changes once it is off

With automatic compaction off, a session that fills its context window **stops with an error instead of being summarized**. That is the trade: you keep every detail, but nothing rescues a session that runs into the wall.

Two things make that harder than it sounds:

- **The agent cannot see how full its window is.** You can see a percentage in your statusline; the model cannot. It will start a large refactor at 85% and run out halfway through.
- **The end comes in the middle of work.** The last thing in the window is usually a half-finished change, not a tidy summary of where things stand.

There are also reports of Claude Code clearing old tool results in long sessions through mechanisms these three keys do not control ([anthropics/claude-code#42542](https://github.com/anthropics/claude-code/issues/42542)), so a very long session can lose detail even with compaction off.

## What to do instead: end sessions on purpose

The habit that replaces auto-compact is simple: close the session yourself while there is still room, and leave a note for the next one.

1. When the window is around 80% full, stop starting new work and bring what is open to a coherent point.
2. Ask the agent to write a handoff: what was done (with commit hashes), what is pending and in what order, and why anything was left open. Save it as a dated file in the repository, so it travels with the code.
3. Start the next session by having the agent read that file before touching any code.

The old conversation stays on disk with its full detail, so you can reopen it later with `claude --resume` and ask why something was done, as long as Claude Code has not deleted it: by default it deletes conversations older than 30 days, controlled by `cleanupPeriodDays` ([how to stop that](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)).

## Doing all of this automatically

I built [relevio](https://compota334.github.io/relevio/), a free and open source Claude Code plugin, to make that cycle the default. It:

- turns off the three automatic compactions and raises `cleanupPeriodDays`, and tells you the values they had before;
- tells the agent how full its context window is, in tokens, about every 10%, and at 80% hands it the checklist to close with a handoff;
- gives you `/kickoff` to open the next session from the latest handoff, and `/handoff` to write one;
- optionally keeps an encrypted copy of every conversation outside `~/.claude`.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

Turn compaction off by hand or with relevio, but pair it with the habit of ending sessions on purpose: without it, you trade a summary for an error.
