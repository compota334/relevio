---
title: "How to run several Claude Code sessions on one project without losing track"
published: false
description: "Which of Claude Code's ways to work in parallel to use, how to keep each session apart, and one file that says where the whole project stands."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/run-several-claude-code-sessions/
---

Give each session its own copy of the repo and one task it can finish alone:

```bash
claude --worktree login
```

Run it again in another terminal with another name. Each session gets its own folder under `.claude/worktrees/` and its own branch, named `worktree-login` in this case ([docs](https://code.claude.com/docs/en/worktrees)). Two sessions no longer edit the same file on disk. The new branch starts from your main branch as it is on the remote, so push first what the session needs to see.

That keeps the files apart. It does not tell you where the project stands after a day with four sessions. For that, keep one short file in the repo that only one session edits. Both halves are below.

## Pick the way that fits the work

These are the main ones. Claude Code's [own comparison](https://code.claude.com/docs/en/agents) has two more, projects and dynamic workflows, for bigger jobs.

- **Subagents** work inside one session and return a summary. Use them when only the result matters.
- **Agent view**, opened with `claude agents`, is one screen to start and watch background sessions. By default, each one moves to its own worktree before it edits. It is a research preview.
- **Agent teams** have a lead session that hands out tasks to others. They are experimental and off by default, and they do not put each member in its own worktree.
- **Sessions you run yourself**, one per terminal or window, each in a worktree. You are the one who coordinates.

All of them use more tokens than one session. That pays off on independent tasks, and rarely on one tangled task.

## Cut the work so that sessions do not wait for each other

A task is good for its own session when you can say these three things about it:

- What done looks like, in a way that can be checked: a test that passes, a page that loads.
- Which folders it may change.
- What it must not touch, or must ask about first.

If two tasks need the same file, they are one task, or one goes after the other. If a session needs to know what another one found, give that a place to be written down.

## Write down where the project stands, in one file

A new session does not know what the others learned. You can reopen an old conversation, but nobody reads four of them to find out what is left. Paste this in `docs/STATE.md`, commit it, and keep it short:

```text
## Now
Goal: <what we are doing this week>
In charge: <the one session that edits this file>

## Open work
| ID | What | Branch | Next step |
|---|---|---|---|

## Waiting for me
| ID | Question | What you would do |
|---|---|---|

## Decided
| What | When | Why |
|---|---|---|
```

Three rules keep it useful:

1. **One session writes it.** The others put what has to change in the note they leave when they end. With two writers you get two versions, and neither is right.
2. **Only what is true now.** What is done gets deleted. Git and the notes keep the history.
3. **Do not write what git knows.** "Not merged yet" can be false an hour later. Ask git.

Then begin each session with: "Read docs/STATE.md and the last note of your branch before you start." Each worktree has its own copy of the file, as old as its branch, so the version on main is the one that counts.

The weak point is rule 2. A file like this gets old without anyone noticing: a row whose branch was merged last week, a question you already answered. An agent reads it and believes it. Check it every time you open it.

## Collect the questions

With several sessions, they all end up waiting for you. Tell each one not to stop at the first doubt: take the way that can be undone, write the question down with a recommendation, and go on. Then answer them all together, instead of jumping between windows.

## Before you merge

Merge one branch at a time and run the tests after each one. Two branches can pass on their own and fail together without a single conflict: one renames a function, and the other adds a new call to the old name.

If you want the next session to start well, have each one end with a [handoff note](https://compota334.github.io/relevio/articles/claude-code-handoff-template/) before you close it.

## If you would rather not do this by hand

I built [relevio](https://compota334.github.io/relevio/), a free Claude Code plugin, because my own state files kept growing old. When you close a session, the agent writes a handoff and commits it to the repo. Team mode adds a `docs/STATE.md` like the one above. When a session opens with `/relevio:kickoff`, relevio says what fell behind in it: a branch that was already merged, a date that passed, a handoff that the session in charge has not taken in yet. It does not see that two decisions contradict each other, and it does not launch or direct agents: for that, use any of the options above.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

Then open a new session and say "turn on team mode". If you already made the `docs/STATE.md` above, rename it first, for example to `docs/STATE-old.md`, and ask the agent to copy its rows into the new one: relevio does not touch a file that it did not write.
