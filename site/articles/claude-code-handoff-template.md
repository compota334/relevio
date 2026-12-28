---
title: "Claude Code handoff template: what to write, with good and bad examples"
published: false
description: "A copy-paste handoff template for Claude Code, and the difference between a note the next session can start from and one it has to investigate."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/claude-code-handoff-template/
---

Paste this at the end of a Claude Code session, while it still has everything loaded:

```text
Write a handoff for the next session in docs/handoff/YYYY-MM-DD_<topic>.md and
commit it. Use exactly these headings. Where there is nothing to say, write "None".

## Where it stands
Two or three sentences someone could read cold.

## Pending, in order
Numbered, the next thing first, each with enough detail to start on it.

## Decided by the user
What I decided, quoting my words and the question they answered.

## Do not try again, and why
What you ruled out, and why the obvious fix does not work.

## Not verified
What you believe but did not check.

## Detail
What was done, with commit hashes, and anything git does not show.
```

Tomorrow, open a new session and start with: "Read the latest handoff in `docs/handoff/` and go on from its first pending item."

That's the whole method. The rest of this page is why those headings and not others, with examples from real handoffs of an open source project (translated and shortened).

## Bad and good, side by side

**Pending work.** Bad:

```text
- Fix the retry bug
- Finish the docs
```

The next session has to find out which bug, where, and what "finish" means. Good:

```text
1. A project with no GitHub remote: the first run stops and asks for the main
   branch. If there is only one local branch, use it. This changes an earlier
   decision, so ask before touching it.
```

It says what happens, what to do, and the one thing to be careful about.

**Dead ends.** Bad:

```text
The error messages were tricky.
```

Good:

```text
An error message has two hidden limits, 200 characters in the status file and
150 in the start notice. A URL inside a failure reason never arrives whole.
```

The first one is a feeling. The second one saves an afternoon.

**Decisions.** Bad:

```text
The index is no longer committed.
```

A new session reads that, sees a missing file, and helpfully adds it back. Good:

```text
Asked "do we take the index out of git?", they answered "yes, take it out".
```

Quoting the question matters as much as the answer. A yes with no question can be stretched to cover almost anything.

## The heading people leave out

"Not verified" feels like admitting something. It's the one that stops a guess from turning into a fact.

A session writes "the Windows build works". It meant that the build finished. The next session reads "works", tells you Windows is supported, and the one after that puts it in the README. Nobody lied at any point. If the first note had said "it compiles for Windows; nobody has run it there", the chain stops.

## What to leave out

- **What git already knows.** Name the commit. A list of changed files goes stale and `git show` doesn't.
- **What belongs in `CLAUDE.md`.** Build commands and conventions are true next month. A handoff is true tomorrow.
- **A story of the session.** The next one needs where things stand, not the order you got there.

If the first page can't be read in a minute, move things under Detail. The next session opens that part only when a task needs it.

## Check the note before you trust it

A handoff is a claim made at a moment. Work may have gone on afterwards: a commit after the note, a merge by a teammate. Before starting on item 1, have the agent compare:

```bash
git log --oneline "$(git log -1 --format=%H -- docs/handoff)"..HEAD
```

Those are the commits newer than the last handoff. If one of them already did item 1, you've just saved yourself from doing it twice.

## Who should write it

The session that did the work. A second model reading the transcript can list what changed, but the reason an approach was dropped is often in the reasoning, not in a file. It also costs tokens every time.

Write it before the window is full. A session at 95% has room for a few hasty lines. At 80% it has room to do it properly ([what happens at the limit](https://compota334.github.io/relevio/articles/claude-code-context-window-full/)).

## Doing it without remembering

You can keep the prompt above in a slash command and that may be all you need. I wrote [relevio](https://compota334.github.io/relevio/), a free, open source Claude Code plugin, because I kept forgetting to run mine in time. It tells the agent how full its window is, asks for the handoff at 80%, prints these headings with the date, branch and commits already filled in, and hands the first page to the next session, together with the commits made since. If a session dies before writing one, the next session names it and gives you the command to reopen it.

It writes Markdown files in your repo. There is no service to run and no second model to pay for. The examples above are from [its own handoffs](https://github.com/compota334/relevio/tree/main/docs/handoff), which are public (in Spanish).
