---
title: "Claude Code context limit reached (Prompt is too long): how to fix it"
published: false
description: "Claude Code stopped with Prompt is too long or Context limit reached? Run /compact or /clear. Why auto-compact sometimes misses, and how to avoid the wall."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/claude-code-context-window-full/
---

Type `/compact` and send your message again. If that fails too, type `/clear` and start a fresh conversation (`/resume` can bring the old one back later).

That is the whole fix. Your conversation plus whatever you attached got bigger than the model's context window, so the request was rejected. The rest of this page is about the cases where that fix does not work, why auto-compact did not save you, and how to stop hitting this in the middle of a task.

## If /compact doesn't work

The error has a few variants, and the wording tells you which situation you are in:

- `Context limit reached · /compact or /clear to continue` is the normal case. Compact or clear.
- The same message ending in `auto-compact is off · /config to turn it on` means auto-compact is turned off in your settings. Compacting by hand still works.
- `Prompt is too long · automatic compaction failed: <some other error>` means compaction ran and hit something else, like an unavailable model or an auth failure. According to the [error reference](https://code.claude.com/docs/en/errors), `/compact` will keep failing on that same error until you fix it, so fix the named error first.
- A message saying the conversation "cannot be compacted" means there is only one exchange, so there is nothing earlier to summarize. Use `/clear` and resend with less pasted text, smaller attachments or fewer tools.
- `Input is too long for requested model` is the Amazon Bedrock version of the same thing.

If you stopped Claude while it was compacting, nothing was compacted. The conversation is unchanged and still needs it.

## Why auto-compact didn't fire

Auto-compact is on by default and is supposed to summarize the conversation before you reach this point. Sometimes it doesn't, and you are not imagining it. There are public reports:

- [#66144](https://github.com/anthropics/claude-code/issues/66144) (open, v2.1.168): context hits 100%, no auto-compact, the session stalls until a manual `/compact`. The reporter says it has happened for about 12 versions and that instructions in `CLAUDE.md` didn't help.
- [#63015](https://github.com/anthropics/claude-code/issues/63015) (open, v2.1.153): the status line said 100% used while the reporter's own count against 200K said about 90%, and no compaction happened. Manual `/compact` worked.
- [#46348](https://github.com/anthropics/claude-code/issues/46348) (closed, v2.1.100): repeated `Prompt is too long` after a large attachment. The reporter's theory is that one big paste jumped past the threshold in a single step.

Part of the confusion is that "100%" can mean two different things. In a local session the status line's `used_percentage` is measured against the auto-compact window when auto-compact is on, and against the full context window when it is off (before v2.1.336 it was always the full window). So 100% may mean "at the compaction point", not "at the model's limit". If two tools show you different numbers, check which one each is measuring before deciding what is broken.

The threshold itself is set per model. The [model configuration page](https://code.claude.com/docs/en/model-config) says current models with a native 1M window compact near 400K tokens, while Sonnet 4.6 and Opus 4.6 without extended context (and any model with `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`) compact at the 200K boundary. You can move it with `/autocompact 500k`, the `autoCompactWindow` setting, `claude --autocompact 500k` for one launch, or `CLAUDE_CODE_AUTO_COMPACT_WINDOW`.

## See what is eating the window

Run `/context`. It draws your current usage as a colored grid, suggests what to trim, and if you are already over the limit it says by how much, for example `Context exceeds the 200k-token limit by 94k tokens`.

If you want the number in front of you all the time, set up a status line with `/statusline`. It receives `context_window.used_percentage` and `context_window.remaining_percentage` on every update ([status line docs](https://code.claude.com/docs/en/statusline)).

## Compacting without losing the part you need

A plain `/compact` lets the summarizer decide what matters. You can do better. These come from the [context window guide](https://code.claude.com/docs/en/context-window):

1. Tell it what to keep: `/compact focus on the auth bug fix`.
2. Summarize only part of the conversation: `/rewind`, pick a message, then **Summarize from here** or **Summarize up to here**.
3. Free space without summarizing anything: turn off MCP servers you are not using with `/mcp disable <name>`, and trim oversized `CLAUDE.md` files (`/context` shows which ones are heavy).

Know what you lose. After compaction Claude Code reloads the project-root `CLAUDE.md` and auto memory and re-reads up to five recently modified files. Everything else, including what you tried, what failed and why, becomes a summary. There is also a report of old tool results being cleared in long sessions with no compaction notice at all ([#42542](https://github.com/anthropics/claude-code/issues/42542)).

## Stop hitting the wall mid-task

The annoying part is that this never happens at a good moment. The model can't see how full its own context is, so it will happily start a big refactor at 85% and run out halfway through.

What works is ending the session yourself while there is still room. Around 80%, stop starting new things and finish what is open. Then ask the agent to write a short handoff file in the repo: what got done (with commit hashes), what is left and in what order, and why anything was left open. Start the next session by having it read that file before touching code. A fresh session with a good note usually beats a compacted one.

If you also want old conversations to stay reopenable with full detail through `claude --resume`, [turn auto-compact off](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/) and [stop Claude Code from deleting transcripts after 30 days](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/).

## If you want that done for you

I got tired of doing the above by hand, so I built [relevio](https://compota334.github.io/relevio/), a free, open source Claude Code plugin. It tells the agent how full its window is, in used and free tokens, on its first tool call and then about every 10%. At 80% it hands the agent the checklist for closing with a dated handoff, it warns again at 85, 90 and 95%, and at 99% it stops the agent until you confirm. If you say yes, it also turns off Claude Code's three automatic compactions and raises `cleanupPeriodDays`, and it can put back the values they had before. `/relevio:kickoff` opens the next session from the latest handoff.

What it doesn't do: make the context window bigger, or fix the auto-compact bugs above. It just makes sure the session ends on purpose instead of by surprise.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
