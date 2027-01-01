---
title: "How to disable auto-compact in Claude Code (all three settings)"
published: false
description: "Claude Code compacts in three ways, not one. The settings that turn all three off, where to put them, and what breaks once you do."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/
---

Put this in `~/.claude/settings.json`, next to whatever keys are already there:

```json
{
  "autoCompactEnabled": false,
  "precomputeCompactionEnabled": false,
  "idleCompaction": false
}
```

That file covers every project on your machine. If you only want it for one repository, use that project's `.claude/settings.json` instead; if you commit that file, everyone who clones the repo gets the same behaviour.

Typing `/compact` yourself still works. These keys only stop Claude Code from doing it on its own.

## Why three keys and not one

Most answers you will find mention `autoCompactEnabled` and stop there. In current versions that one is enough: with it off, Claude Code does none of the three (I checked v2.1.316). I set the other two as well, so that they stay off if somebody turns the first one back on. All three are on by default:

- `autoCompactEnabled` summarizes the conversation when the context window fills.
- `precomputeCompactionEnabled` writes that summary in the background, before it is needed. If you have seen "Compacted using a summary written while you were away", this is the one.
- `idleCompaction` (since v2.1.290) compacts a long conversation you left idle for about an hour, shortly before its prompt cache expires. It shows up as "Compacted while idle".

If your Claude Code version is older and does not know one of these keys, add it anyway. Older versions ignore keys they do not recognize, and having it in place means a later update cannot quietly start compacting again.

## What you give up

With compaction off, a session that fills its context window stops with an error. Nothing summarizes it and carries on. That is the deal: you keep the full conversation, and you also lose the safety net.

The catch is that the model cannot see how full its own window is. You can, in your statusline. It cannot, so it will happily start a large refactor at 85% and run out in the middle of it, leaving a half-applied change as the last thing in the session.

Turning these keys off also does not guarantee a long session keeps every detail. There are reports of old tool results being cleared in long sessions by a mechanism these settings do not control ([anthropics/claude-code#42542](https://github.com/anthropics/claude-code/issues/42542)).

## Ending sessions yourself

So the replacement for auto-compact is to stop before the wall and leave a note for the next session:

1. Around 80% full, stop starting new work and bring whatever is open to a point where it makes sense.
2. Ask the agent for a handoff: what was done (with commit hashes), what is pending and in what order, and why anything was left open. Save it as a dated file in the repository so it travels with the code.
3. Open the next session by having the agent read that file before it touches any code.

The old conversation stays on disk in full, so you can reopen it with `claude --resume` and ask why something was done. That works until Claude Code deletes it: by default it removes conversations older than 30 days, controlled by `cleanupPeriodDays` ([how to stop that](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)).

## If you want this set up for you

I wrote [relevio](https://compota334.github.io/relevio/), a free, open source Claude Code plugin, to make the steps above the default. If you say yes, it sets the three keys to `false` and raises `cleanupPeriodDays`, and it can put back the values they had before. It reports the context usage to the agent in tokens about every 10% and, at 80%, gives it the checklist for closing with a handoff. `/relevio:handoff` writes one and `/relevio:kickoff` starts the next session from the latest. There is also an optional encrypted archive that keeps a copy of every conversation outside `~/.claude`.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

It does not make the window any bigger: if the agent pushes on past the warnings, the session still ends in an error. What it changes is that stopping early becomes the routine instead of something you have to remember.
