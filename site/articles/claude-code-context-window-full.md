---
title: "Claude Code context window full: what happens and how to keep working"
published: false
description: "What Prompt is too long and Context limit reached mean in Claude Code, why auto-compact sometimes does not fire, and how to keep working without losing the thread."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/claude-code-context-window-full/
---

When the Claude Code context window is full, the next request is too big for the model and fails with `Prompt is too long`, which an interactive session shows as `Context limit reached · /compact or /clear to continue`. With auto-compact on (the default), Claude Code normally summarizes the conversation before that point and carries on; with it off, or when it fails to trigger, you have to run `/compact` or `/clear` yourself. The cost of either rescue is the same: the detailed conversation is replaced by a summary, or by nothing.

## Quick answer

- Run `/context` to see what is filling the window.
- Run `/compact` to summarize earlier turns and free space, or `/clear` to start a new conversation.
- If you use auto-compact and it did not fire, you are not alone: there are open reports of exactly that.
- Better: close the session on purpose before the window fills, with a written note for the next one.

## What does "Prompt is too long" mean?

The [Claude Code error reference](https://code.claude.com/docs/en/errors) defines it plainly: the conversation plus attached files exceeds the model's context window. The same condition appears under several wordings:

- `Prompt is too long` in `-p` output and in the transcript.
- `Context limit reached · /compact or /clear to continue` in an interactive session.
- `Context limit reached · /compact or /clear to continue · auto-compact is off · /config to turn it on` when you turned auto-compact off in your user settings.
- `Prompt is too long · automatic compaction failed: <the underlying error>` when compaction ran and failed, for example on an unavailable model or an authentication failure. The docs say to resolve the named error first, because `/compact` fails on the same error until you do.
- `Input is too long for requested model` on Amazon Bedrock, handled the same way.

There is also a case compaction cannot fix. If the conversation is a single exchange, there are no earlier turns to summarize, and the message says the conversation "cannot be compacted". The docs point you to `/clear` and resending with less pasted text, smaller attachments, or fewer tools.

## How do I see how full the context window is?

Two places, one for you and one for scripts:

- `/context` is documented in the [commands reference](https://code.claude.com/docs/en/commands) as "Visualize current context usage as a colored grid". It adds optimization suggestions, and when the conversation is past the limit it prints a warning such as `Context exceeds the 200k-token limit by 94k tokens`.
- The [status line](https://code.claude.com/docs/en/statusline) receives a JSON object on every update with `context_window.used_percentage`, `context_window.remaining_percentage`, `context_window.context_window_size` and `context_window.total_input_tokens`. `/statusline` sets one up.

One detail matters when reading that percentage. In a local session, `used_percentage` is measured against your **auto-compact window**, or against the full `context_window_size` when auto-compact is off. Before v2.1.336 it was always measured against the full window. So 100% can mean "at the compaction point", not "at the model's limit".

## What does "context left until auto-compact" mean?

The docs I checked do not define that exact string, so I will not guess at its wording. What they do define is the threshold it counts toward. The [model configuration page](https://code.claude.com/docs/en/model-config) calls it the auto-compact window: how full the context window can get before Claude Code compacts. By default:

- Current models with a native 1M window compact near 400K tokens (`auto` at 400K runs at about 367K).
- Sonnet 4.6 and Opus 4.6 without extended context compact at the 200K boundary.
- With `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`, 1M models compact at the 200K boundary too.

You can move it with `/autocompact 500k`, the `autoCompactWindow` setting, `claude --autocompact 500k` for one launch, or the `CLAUDE_CODE_AUTO_COMPACT_WINDOW` variable.

## Auto compact does not trigger at 100%

This is the case that hurts most, because it looks like a safety net that is not there. Several reports describe it, and they do not all agree on the cause:

- [anthropics/claude-code#66144](https://github.com/anthropics/claude-code/issues/66144) (open, v2.1.168): the context reaches 100%, auto-compact does not run, and the session stops until a manual `/compact`. The reporter says it has happened for roughly the last 12 versions and that instructions in `CLAUDE.md` did not change it.
- [#63015](https://github.com/anthropics/claude-code/issues/63015) (open, v2.1.153): Claude Code's own status line read "100% context used" while the reporter's raw count against 200K read about 90%, and the transcript showed no compaction event. Manual `/compact` worked.
- [#46348](https://github.com/anthropics/claude-code/issues/46348) (now closed, v2.1.100): repeated `Prompt is too long` errors instead of compaction, after a large attachment. The reporter suspects that one big paste jumped past the limit at once.

The two percentages in #63015 are the same distinction as above: one measured against the auto-compact window, one against the full window. If your numbers disagree, check which one each tool shows before deciding what is broken.

The documented fix in all cases is the same: run `/compact` (or `/clear`) and send the message again. If the error appeared right after you stopped Claude while it was compacting, the docs say the conversation is unchanged and still needs compacting.

## Claude Code ran out of context mid-task: what now?

A full window rarely arrives at a tidy moment. The model cannot see its own context percentage, only you can, so it will start a large change late in the window and hit the limit halfway. What you can do, from the [context window guide](https://code.claude.com/docs/en/context-window) and the error reference:

1. **Keep the important part.** `/compact focus on the auth bug fix` tells the summary what to keep instead of letting it guess.
2. **Summarize only part.** `/rewind`, pick a message, and choose **Summarize from here** or **Summarize up to here**.
3. **Free space without summarizing.** Disable unused MCP servers with `/mcp disable <name>` and trim large `CLAUDE.md` files; `/context` shows which ones are heavy.
4. **Start over.** `/clear` starts an empty conversation; `/resume` brings the old one back.

Know what a summary keeps. Per the docs, after compaction Claude Code re-injects the project-root `CLAUDE.md` and auto memory, and re-reads up to five recently modified files. The conversation itself, meaning what was tried, what failed and why, becomes a summary. There are also reports of old tool results being cleared silently in long sessions without any compaction notice ([#42542](https://github.com/anthropics/claude-code/issues/42542)).

## A better habit: close the session before the wall

Every option above is a rescue after the window is full. The alternative is to end sessions on purpose while there is still room:

1. When the window is around 80% full, stop starting new work and bring what is open to a coherent point.
2. Have the agent write a handoff: what was done (with commit hashes), what is pending and in what order, and why anything was left open. Save it as a dated file in the repository.
3. Start the next session by reading that file before touching code.

If you want the full conversation to survive too, turn auto-compact off ([how, and what changes](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/)) and make sure Claude Code does not delete old transcripts after 30 days ([how to stop that](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)). Then the old session stays reopenable with `claude --resume`, with its detail intact.

## Doing all of this automatically

I built [relevio](https://compota334.github.io/relevio/), a free and open source Claude Code plugin, so a session never runs into the wall by surprise. It:

- tells the agent how full its context window is, in used and free tokens, on its first tool call and then about every 10%;
- at 80% hands the agent the checklist to close with a dated handoff, with room left to do it well;
- warns at 85, 90 and 95%, and at 99% stops the agent until you confirm;
- turns off the three automatic compactions and raises `cleanupPeriodDays`, telling you the values they had before;
- gives you `/kickoff` to open the next session from the latest handoff.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

Whether you use it or not, run `/context` today and see how close your current session already is.
