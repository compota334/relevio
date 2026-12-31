---
title: "How to leave Claude Code working on its own and find it done, not stuck"
published: false
description: "Why an unattended Claude Code session stops soon after you leave, what to say before you go, and what to check when you are back."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/leave-claude-code-working-alone/
---

Before you leave, send this and wait for the answer:

```text
I'm leaving for a few hours. Before I go, ask me every question you can foresee.
After that, work alone until the plan is finished:
- If a doubt comes up, take the way that can be undone, write the question down
  with what you would do, and go on.
- Do not push to main, deploy, or delete anything that cannot be recovered.
- Commit after each step that passes the tests.
- End with a note: what is done, what you did not check, and all your questions.
```

The first line matters most: a question that it asks now does not stop it later. Then check that it will not wait for a permission and that the computer will not go to sleep. Both are below.

## Why it stops when you leave

There are four usual reasons:

1. **It asked you something.** The message above is for that.
2. **It waits for a permission.** See the next section.
3. **It ended its turn.** Claude finished a step, wrote a summary and stopped, as it does when you are there. A numbered plan with a clear end helps: "you are done when all of these pass".
4. **The computer went to sleep.** A session in your terminal needs the machine on and awake. Turn sleep off for the night, or use a [cloud task](https://code.claude.com/docs/en/routines) (a research preview), which runs without your computer on a clone of your repo.

## Permissions, without opening the door to everything

In [auto mode](https://code.claude.com/docs/en/permission-modes) a second model reviews actions in your place, so Claude asks you far less. Since version 2.1.283, sessions in the terminal and in VS Code start in it unless your settings say otherwise. Before you rely on it overnight:

- **It can still stop.** After 3 blocked actions in a row, or 20 in total, it goes back to asking you.
- **It lets Claude push.** By default, a push to any branch of the repo you are in normally goes through without asking.
- **What you say counts.** "Don't push" in the conversation works as a limit.
- **What you say can be lost.** The limit is read from the conversation each time. If a long session gets summarized and that message goes away, so can the limit. Put what matters in a deny rule too, in `.claude/settings.json`:

```json
{
  "permissions": {
    "deny": ["Bash(git push *)", "Bash(npm publish *)"]
  }
}
```

This stops a command written as `git push`, to any branch, also inside a longer one such as `npm test && git push`. It matches the text, so `git -C . push` still gets through ([docs](https://code.claude.com/docs/en/permissions)). For a push that must never happen, protect the branch on the server, or leave the machine without the credentials.

Do not use `bypassPermissions` on your own machine for this. The docs keep it for isolated containers and virtual machines.

## Give it a way to know that it is right

Nobody is there to say "that does not look right". Something has to: tests, a type checker, a script that loads the page. If the task has nothing of the kind, make that its first step. Without a check, it can go on in the wrong direction for hours.

Keep the work on a branch of its own, too. If the night went badly, you can drop the branch.

## Start with room in the context window

A session that is already long can reach its limit while you sleep. Claude Code then replaces the conversation with a summary, and details from the beginning can be lost. `/context` shows how full it is. Start long work in a fresh session. If you are in the middle of something, have it write a [handoff](https://compota334.github.io/relevio/articles/claude-code-handoff-template/) and open a new one from there.

## When you are back

In this order:

1. Read its questions, before the code. They tell you where it guessed.
2. Read what it says it did not check.
3. Run the tests yourself, on the last commit.
4. `git log --stat main..` shows what it committed, and `git status` what it did not. Look for files that you did not expect.

If there is no note at the end, take the work as unfinished, and start from the last commit that passes the tests.

## If you do this often

[relevio](https://compota334.github.io/relevio/), a free Claude Code plugin that I build, has a mode for this. You say "I'm leaving, go on alone", and the agent is told to ask what it can foresee and to write down later questions for you. If a turn ends with nothing running that would wake the agent, and the session was not closed, relevio sends it back, once per turn. If it insists on stopping, it stops. relevio does not mark the session as ended until a handoff that names it is committed. With the deny rule above, that handoff stays on your computer until you push it. The mode gives the agent no new permissions, cannot wake a computer that went to sleep, and works only on Claude Code.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
