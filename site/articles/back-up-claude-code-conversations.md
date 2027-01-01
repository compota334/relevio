---
title: "How to back up every Claude Code conversation, encrypted"
published: false
description: "Claude Code keeps your chats in plain files and deletes them after 30 days. Back them up encrypted, by hand or automatically, and restore one."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/articles/back-up-claude-code-conversations/
---

Your conversations are plain files in `~/.claude/projects/`. With [age](https://age-encryption.org), a small encryption tool, one command makes an encrypted copy of all of them (Linux and macOS):

```bash
tar -czf - -C ~/.claude projects | age -p -o claude-chats-$(date +%F).tar.gz.age
```

It asks for a passphrase, or invents one if you press Enter. Keep it in a password manager: without it, nobody can open the file. Install age with `sudo apt install age` or `brew install age`.

That is a copy of today. Below: how to stop Claude Code from deleting the originals, how to make the copy by itself, how to restore one conversation, and a plugin that does all of it.

## First, stop the deletion

Claude Code deletes the conversations of the terminal and the IDE after 30 days. Put this in `~/.claude/settings.json`:

```json
{
  "cleanupPeriodDays": 36500
}
```

That is 100 years. Never use `0`: it is not valid. [More about this setting](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/). It removes the usual cause, but a file can still disappear because of a bug, a broken disk or a deleted folder. That is what the copy is for.

## Why encrypt it

A conversation holds what Claude read: your code, the output of commands, sometimes a password that was in a file. In `~/.claude` all of it is readable text. A copy in Google Drive or on a USB disk takes that text outside your computer, so encrypt it before it leaves.

## Make the copy by itself

A passphrase needs somebody to type it. For a copy with nobody there, use a pair of keys. The public one encrypts, and only the private one opens:

```bash
age-keygen -o claude-backup-key.txt
```

It prints the public key, which begins with `age1`. Do it outside any synced folder or git repository. Move `claude-backup-key.txt` to your password manager and delete it from the computer. Then run this every day, with `cron` or `launchd`, and with your own public key and folder:

```bash
mkdir -p ~/Backups
tar -czf - -C ~/.claude projects | age -r age1yourpublickey -o ~/Backups/claude-chats-$(date +%F).tar.gz.age
```

Point it at a folder that Google Drive, Dropbox or Syncthing already copies, and you have one outside the computer too. In a crontab, write `\%F` instead of `%F`, because `%` has a meaning of its own there. `cron` and `launchd` do not look where Homebrew installs programs, so write the full path that `command -v age` prints. Then run the scheduled job once, and check that the file is there: a job like this fails without telling anybody.

The weak side: every file is a whole copy, so they add up. Delete old ones, and check that the newest is really there.

## Restore one conversation

Open the copy in a new folder, and not on top of `~/.claude`. Choose a place outside any synced folder or git repository, because what comes out is readable:

```bash
mkdir restored
age -d claude-chats-2026-12-31.tar.gz.age | tar -xzf - -C restored
```

With a key pair, it is `age -d -i claude-backup-key.txt`. Then copy the file `<session-id>.jsonl`, and the folder with the same name if there is one, to the same project folder in `~/.claude/projects/`. From that project's folder, `claude --resume <session-id>` opens it. If you do not know which one it is, `grep -l 'a phrase you remember' restored/projects/*/*.jsonl` finds it.

Delete `restored` when you finish. Try all of this once before you need it. A backup that nobody opened is a guess.

## If you want it done for you

I build [relevio](https://compota334.github.io/relevio/), a free plugin for Claude Code. If you say yes, it raises the 30 days for you. If you say "set up the encrypted copy", it also:

- begins with the conversations you already have, and adds each new one when its session ends, with age, on your computer, with subagents and tool results included;
- keeps one file for each conversation, so you can bring back only one;
- sends a copy to your own Google Drive, Dropbox, Backblaze B2 or S3 if you ask (through a synced folder, or with `rclone`), with the names encrypted too, and checks that it arrived whole;
- brings everything back on a new computer.

You type a passphrase and a recovery key once, in your own terminal, and nobody else has them. If you lose both, the copy cannot be opened. The bundles are ordinary age files, so you can open them without relevio.

What it does not do: search inside old conversations, share them with your team, or keep those of Codex or ZCode. For the team it has something else, a [handoff](https://compota334.github.io/relevio/articles/claude-code-handoff-template/) that each session leaves in the repo.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
