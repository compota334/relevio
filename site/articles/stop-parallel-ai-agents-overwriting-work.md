---
title: "How to stop parallel AI agents from overwriting each other's work"
published: false
description: "Two agents, one file, and one of them can lose its work. Separate folders, a check before the first edit, and what a clean merge does not tell you."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/stop-parallel-ai-agents-overwriting-work/
---

Put each agent in its own git worktree. Two agents in one folder share the same files on disk, so one can overwrite what the other just wrote:

```bash
git worktree add ../myapp-login -b login
git worktree add ../myapp-payments -b payments
```

Open one agent in each folder. Claude Code can do it for you with `claude --worktree login`, which names the branch `worktree-login` ([docs](https://code.claude.com/docs/en/worktrees)), and other coding agents work in any folder you open.

Now nobody overwrites anybody, but the collision can still come at the merge, when both are finished. The rest of this page is about finding it before that.

## See which files two branches both changed

This lists the files that both branches changed since they parted from `main` (in bash or zsh):

```bash
comm -12 \
  <(git diff --name-only main...login | sort) \
  <(git diff --name-only main...payments | sort)
```

An empty answer means that no file was changed by both. Run it before you give an agent a new task, not only before the merge. It reads commits only: ask each agent to commit often, or its work is invisible here.

## Ask git if they would conflict, without merging

With git 2.38 or later:

```bash
git merge-tree --write-tree --name-only login payments
```

It tries the merge without touching your files or branches. The first line is always the id of the result. If there are conflicts, the files are listed under it and the exit code is 1. If there are none, that line is all you get and the exit code is 0. It also reads commits only.

## No conflict does not mean it works

Git compares lines, not meaning. These can merge cleanly and break:

- One agent renames a function. The other adds a new call to the old name, in another file.
- Both add a database migration with the same number, in files with different names.
- One removes a dependency that nothing used. The other starts to use it in a new file.
- One changes what a function returns. The other builds on the old behavior.

So merge one branch at a time and run the tests after each one, on the merged code. Tests that pass on each branch do not prove that the two work together.

## Give each agent a territory

Many collisions can be avoided when you hand out the work. Tell each agent, in its first message:

```text
You work on branch login. You may change src/auth/ and its tests.
Another agent is working in src/payments/. If you need to change anything
outside your folders, stop and tell me what and why.
Commit after each step that works.
```

Some files attract everybody: routes, translations, the main configuration, the package list. Give them to one agent, or let them be changed only at the end.

In Claude Code's agent teams this matters more, because their members are not put in separate worktrees. The [docs](https://code.claude.com/docs/en/agent-teams) warn that two of them editing one file leads to overwrites.

## Have the agent check before its first edit

So that you do not have to remember it, put it in `CLAUDE.md` or `AGENTS.md`:

```text
Before your first edit, run `git fetch` and list the branches that are not
merged into main. If one of them changes a file you are about to edit, tell
me which branch and which file before you go on.
```

It is an instruction and not a lock, so an agent can skip it. It sees only what was committed, and from other computers only what was pushed.

## If you want that check done for you

[relevio](https://compota334.github.io/relevio/), a free plugin that I build for Claude Code, gives the agent a script for that check and tells it to run it before the first edit. It lists the open branches with commits that change the same files, and who is on them if they left a handoff. It compares the changes and not the commit ids, so a branch merged with a rebase normally raises no false alarm. One merged with a squash still can. It is also an instruction, so it blocks nothing, and it cannot see work that nobody committed, or two agents on the same branch.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
