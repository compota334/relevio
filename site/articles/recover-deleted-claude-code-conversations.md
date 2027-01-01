---
title: "How to recover deleted Claude Code conversations"
published: false
description: "claude --resume can't find an old session? What is recoverable after Claude Code's cleanup, where to look for a copy, and how to put it back."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/recover-deleted-claude-code-conversations/
---

Short answer: only if a copy of the file exists somewhere else. Claude Code has no trash folder and no undo for the transcripts its cleanup deletes. If a backup, a filesystem snapshot or a synced folder caught the file before it was deleted, you can put it back and `claude --resume` will open it. If nothing did, the conversation is gone, even if some list still shows it.

Before you go looking, stop the cleanup from taking more. Add this to `~/.claude/settings.json` (create the file if it does not exist):

```json
{
  "cleanupPeriodDays": 36500
}
```

That is 100 years. It has to be your user settings, not a project's `.claude/settings.json`, because the cleanup runs over every project on the machine. If your organization sets `cleanupPeriodDays` in managed settings, theirs wins.

## Why the conversation disappeared

Claude Code stores each conversation as a plain file, `~/.claude/projects/<project>/<session>.jsonl`, named after the session id. A `<session>/` folder next to it holds the session's `subagents/` and `tool-results/`.

A cleanup step deletes those files once they are older than `cleanupPeriodDays`. The default is 30 days. The minimum is 1, and `0` is rejected as invalid ([Claude Code docs: application data](https://code.claude.com/docs/en/claude-directory#application-data)). There is no warning. Simon Willison called it "a nasty default behavior" in October 2025 ([Don't let Claude Code delete your session logs](https://simonwillison.net/2025/Oct/22/claude-code-logs/)).

Since Claude Code v2.1.248, sessions you started or last continued in the Claude desktop app are kept at any age, unless managed settings set `cleanupPeriodDays`. Terminal and IDE sessions are the ones that get deleted.

## It is still listed, but resume says "session not found"

A list entry is metadata. The conversation lived in the `.jsonl` file, and the list does not notice when that file goes away. Two reports show how far this goes:

- In [anthropics/claude-code#62959](https://github.com/anthropics/claude-code/issues/62959) (Claude Desktop on Windows, Claude Code 2.1.149), the sidebar kept showing sessions the 30-day cleanup had deleted, and clicking one gave "session not found on disk". The reporter counted 26 broken entries out of 38. A bot closed the issue for inactivity; it was not fixed.
- In [#41458](https://github.com/anthropics/claude-code/issues/41458), `sessions-index.json` files still listed 490 sessions whose `.jsonl` files were all missing.

If the file is not on disk, the entry will not bring it back.

## See what is still on disk

How many transcripts you have, and how much space they use:

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

Each project gets a folder named after its path, with the separators turned into dashes: `/home/user/work/my-repo` becomes `-home-user-work-my-repo`. To list one project's transcripts, oldest first:

```bash
ls -ltr ~/.claude/projects/-home-user-work-my-repo/*.jsonl | head
```

If the oldest one is about 30 days old, the cleanup has been running. To find a conversation by something you remember from it:

```bash
grep -l 'a phrase you remember' ~/.claude/projects/*/*.jsonl
```

One file the cleanup leaves alone is `~/.claude/history.jsonl`. It keeps the prompts you typed, with timestamp and project path, until you delete it (the docs mention one exception: a HIPAA configuration trims it too). It has none of Claude's answers or tool output, but it tells you which sessions existed and what you asked in them, which helps when you are hunting through backups:

```bash
grep 'my-repo' ~/.claude/history.jsonl | tail -20
```

## Look for a copy in your backups

Anything that copied your home folder before the deletion might have it:

- Time Machine on macOS, File History or Previous Versions on Windows, a filesystem snapshot on Linux.
- A backup program you run yourself, or a dotfiles repository.
- A cloud-synced folder, if `~/.claude` or a copy of it was inside one.

You want `~/.claude/projects/<project>/` as it was before the conversation passed 30 days (or whatever your `cleanupPeriodDays` was). `.claude` is a hidden folder, so first check that the backup included it at all. Restore to a temporary location, not straight into `~/.claude`.

## Put the file back so claude --resume opens it

1. Make sure `cleanupPeriodDays` is raised first (top of this page). An old file put back under the 30-day default is eligible for the next cleanup.
2. Copy it to its own project folder under its original name: `~/.claude/projects/<project>/<session>.jsonl`. Bring the `<session>/` folder too if the backup has it.
3. Do not end up with two files for the same session id; that breaks `--resume`. If a different file with that id is already there, move it aside rather than deleting it.
4. Resume from the project's directory:

```bash
cd ~/work/my-repo && claude --resume <session-id>
```

## The setting is not a guarantee

Raising `cleanupPeriodDays` stops the routine 30-day deletion. It has not stopped every deletion:

- [#41458](https://github.com/anthropics/claude-code/issues/41458), still open, reports those 490 sessions deleted while `cleanupPeriodDays: 99999` sat in `~/.claude/settings.json` the whole time, with hourly git backups of the file as evidence. One cause the reporter suggests is a version upgrade that ran the cleanup without reading the user's settings, falling back to 30 days. That is unconfirmed.
- [#62476](https://github.com/anthropics/claude-code/issues/62476), also open, asks for a different default, a warning before deletion, and a trash folder.

So if a conversation matters, keep a copy outside `~/.claude/projects`, where the cleanup never looks, and make it run more often than the cleanup deletes. Any of the backups above will do.

More on the cleanup itself: [Claude Code deletes conversations after 30 days: the one-line fix](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/). If what you lost was the context inside a session that is still there, that is auto-compact, a different problem: [how to disable auto-compact](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/).

## If you want this automated

Disclosure: I built [relevio](https://compota334.github.io/relevio/), a free, MIT-licensed Claude Code plugin, after losing conversations this way. For this problem it does two things.

If you say yes, it sets `cleanupPeriodDays` to 36500 in your user settings, and it can put back the value from before.

It also offers an optional encrypted archive of every conversation in `~/.relevio/`, outside `~/.claude`, encrypted with [age](https://age-encryption.org). Each session is archived when it ends, and each session start sweeps for any that were missed. `restore <id>` checks every file before moving anything, follows the rules in the list above, and prints the `cd ... && claude --resume <id>` line to run ([how the archive works](https://github.com/compota334/relevio/blob/main/docs/archive.md)).

What it will not do: bring back anything deleted before the archive existed. And the archive is off until you set it up, in one of two ways. With a passphrase, you choose it in your own terminal and get a recovery key shown once; lose both and the archive cannot be opened by anyone, relevio included. With `setup --keychain` there is nothing to type, because the keys stay in your computer's keychain; lose the computer and you lose the archive, unless you first saved keys of your own and set up a copy elsewhere.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
