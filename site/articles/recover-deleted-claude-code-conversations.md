---
title: "Can you recover deleted Claude Code conversations?"
published: false
description: "What is really recoverable after Claude Code's cleanup deleted a transcript, how to check what is left, how to put a copy back for claude --resume, and how to stop it."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/recover-deleted-claude-code-conversations/
---

Usually not. Once Claude Code's cleanup has deleted a conversation's transcript file, there is no built-in undo: no trash folder, no restore command. You can only get a conversation back from **a copy that already existed before the deletion**: a backup, a Time Machine or other filesystem snapshot, a synced folder, or an archive. If you have none, the conversation is gone, even if Claude Code still lists it.

The rest of this article covers where the files live, how to see what is left, how to look for an older copy, how to put one back so `claude --resume` opens it, and how to keep this from happening again.

## Claude Code conversation history disappeared: what happened

Claude Code saves every conversation as a plain file, `~/.claude/projects/<project>/<session>.jsonl`, where `<session>` is the session id. Next to it, a `<session>/` folder holds that session's `subagents/` and `tool-results/`.

A cleanup step deletes those files once they are older than the `cleanupPeriodDays` setting. **The default is 30 days**, the minimum is 1, and `0` is rejected as invalid ([Claude Code docs: application data](https://code.claude.com/docs/en/claude-directory#application-data)). It happens with no warning; Simon Willison called it "a nasty default behavior" back in October 2025 ([Don't let Claude Code delete your session logs](https://simonwillison.net/2025/Oct/22/claude-code-logs/)).

Sessions you started or last continued in the Claude desktop app are kept at any age since Claude Code v2.1.248, unless your organization's managed settings set `cleanupPeriodDays`. The ones at risk are terminal and IDE sessions.

## claude --resume session not found, but the session is still listed

A session can still show up in a list after its file is gone, and that is not a sign it can be recovered:

- In [anthropics/claude-code#62959](https://github.com/anthropics/claude-code/issues/62959) (Claude Desktop on Windows, Claude Code 2.1.149), the sidebar kept showing sessions whose transcripts the 30-day cleanup had deleted; clicking one gave "session not found on disk". The reporter counted 26 broken entries out of 38. The issue was closed by a bot for inactivity, not fixed.
- In [#41458](https://github.com/anthropics/claude-code/issues/41458), `sessions-index.json` files still listed 490 sessions whose `.jsonl` files were all missing.

The entry is metadata left behind; the conversation itself was in the deleted file. Trust the file, not the list.

## Check what is left on disk

Count your transcripts and see how much space they take:

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

Each project has its own folder, named after the project's path with the separators turned into dashes (the docs show `/home/user/work/my-repo` stored as `-home-user-work-my-repo`). List one project's transcripts, oldest first:

```bash
ls -ltr ~/.claude/projects/-home-user-work-my-repo/*.jsonl | head
```

If the oldest file is about 30 days old, the cleanup has been running. To find a conversation by something you remember saying in it:

```bash
grep -l 'a phrase you remember' ~/.claude/projects/*/*.jsonl
```

One file survives the cleanup: `~/.claude/history.jsonl`, which keeps **the prompts you typed**, with timestamp and project path, until you delete it (the docs note one exception: under a HIPAA configuration it is trimmed too). It does not hold Claude's answers or tool output, but it can tell you which sessions existed and what you asked in them:

```bash
grep 'my-repo' ~/.claude/history.jsonl | tail -20
```

## Check whether a backup has an older copy

If the file is not on disk, look in every place that might have copied your home folder before the deletion:

- Your operating system's backup or snapshot tool (Time Machine on macOS, File History or Previous Versions on Windows, a filesystem snapshot on Linux).
- A backup program you run yourself, or a git repository of your dotfiles.
- A cloud-synced folder, if `~/.claude` (or a copy of it) was inside one.

What you are looking for is the path `~/.claude/projects/<project>/` as it was on a date before the conversation turned 30 days old (or whatever your `cleanupPeriodDays` was). `.claude` is a hidden folder, so first check that your backup included it at all. Restore the file to a temporary location first, not straight into `~/.claude`.

## Put a recovered .jsonl back so claude --resume opens it

The restore that [relevio's archive](https://github.com/compota334/relevio/blob/main/docs/archive.md) performs shows what a working restore needs:

1. **Raise `cleanupPeriodDays` first** (next section). An old file put back under the 30-day default is a candidate for the next cleanup.
2. **Put the file back in its own project folder, under its original name**: `~/.claude/projects/<project>/<session>.jsonl`. Bring its `<session>/` folder (`subagents/`, `tool-results/`) too, if your backup has it.
3. **Never leave two copies of the same session id.** relevio's restore refuses to create a second copy because it breaks `--resume`; if a different file with that id already exists, move it aside instead of deleting it.
4. **Resume from the project's directory**, with the session id:

```bash
cd ~/work/my-repo && claude --resume <session-id>
```

## Claude Code chat history gone after update: how to prevent it

Open `~/.claude/settings.json` and set a very large whole number:

```json
{
  "cleanupPeriodDays": 36500
}
```

36500 days is 100 years. Put it in your user settings, not in one project's `.claude/settings.json`: the cleanup runs over every project on the machine. If your organization sets `cleanupPeriodDays` in managed settings, that value wins over yours.

This stops the routine 30-day deletion, but it is not a guarantee:

- [#41458](https://github.com/anthropics/claude-code/issues/41458), still open, reports 490 sessions deleted with `cleanupPeriodDays: 99999` set in `~/.claude/settings.json` the whole time, with hourly git backups of the file as evidence. Among the possible causes, the reporter names a version upgrade that ran the cleanup without the user's settings, falling back to 30 days.
- [#62476](https://github.com/anthropics/claude-code/issues/62476), also open, asks for the default to change, for a warning before deletion, and for deleted transcripts to go to a trash folder instead.

So the only full protection today is **a copy outside `~/.claude/projects`**, where the cleanup never looks. Any of the backups listed above counts, as long as it runs more often than the cleanup deletes. For the related problem of auto-compact summarizing away what a session knew, see [how to turn off auto-compact](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/), and for more on the cleanup itself, [Claude Code deletes your conversations after 30 days](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/).

## Doing all of this automatically

Disclosure: I built [relevio](https://compota334.github.io/relevio/), a free and open source (MIT) Claude Code plugin, after losing conversations this way. Relevant here:

- It sets `cleanupPeriodDays` to 36500 in your user settings and tells you the value it had before.
- It offers an **optional encrypted archive** of every conversation in `~/.relevio/`, outside `~/.claude`, encrypted with [age](https://age-encryption.org). Each session is archived as it ends, and every session start sweeps for any that were missed.
- `restore <id>` puts a lost session back, checks every file before moving anything, and prints the exact `cd ... && claude --resume <id>` line.
- The archive needs setup from your own terminal: you choose a passphrase and get a recovery key shown once. **If you lose both, the archive is gone**; nobody, relevio included, can open it.
- It cannot bring back a conversation deleted before the archive existed.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

Whatever you use, make the copy before you need it: recovery only ever works from a copy that already exists.
