# Privacy: what relevio reads, keeps and sends

Part of the [relevio](../README.md) documentation. Relevio has no server, no account and no
analytics. Its author receives nothing about you, your code or your conversations.

## What it reads, and why

| What | Why |
|---|---|
| The files where Claude Code or Codex keeps this project's conversations, and ZCode's usage database: tokens, model, times, branch, folder and title. Out of the box, relevio keeps none of their text | To tell the agent how much room is left, and to name a session that stopped halfway |
| Your repository: branches, commits and `docs/handoff/` | To say where the work stood, and who else changes the same files |
| Which Claude Code sessions of this project are open, and their names | To say who leads, and who else is working |
| Claude Code's settings: yours, the project's and those your company manages | To see if a conversation will be deleted or summarized |
| On Linux: the environment of your own running processes, only to find the ones that a Claude Code session started. Of those, the name, number, age and folder, and never their arguments. No setting turns this off | To name what a session left running |
| The conversations of this computer, whole. **Only if you set up the encrypted copy**, or set `RELEVIO_ARCHIVE_AUTO=1`, which sets it up by itself | To encrypt them for you |
| On Linux: battery, temperature, memory, disk and when the computer started | To warn the agent. `"env": {"RELEVIO_COMPUTER": "off"}` turns the first four off |

## What it keeps, where, and for how long

| What | Where | Until |
|---|---|---|
| Handoffs, with your short name, the number of the session and your decisions in your own words, and `docs/STATE.md` | Your repository, with your commits | You delete them |
| When each session began (about a month), whether it works alone and until when, and the index of handoffs | `.git/relevio/`, never committed | You delete the folder |
| Which sessions you left working alone, until when and in which folder, which ones opened meanwhile, and when you were back | `~/.claude/relevio-alone/` | A month after the conversation is deleted, or you delete the folder |
| Its program, that you saw the welcome, and small marks for each session (days) | `~/.cache/relevio/` | You delete the folder |
| Your answers about Claude Code's settings, and what those settings had before | `~/.claude/relevio.json` | You delete the file |
| The encrypted copy (optional) | `~/.relevio/` | You delete it, or `relevio-archive.sh forget <id>` for one conversation. If you chose the keychain, its keys are there, and your cloud's key is in rclone's settings: delete those too |

If you say yes, it also changes four settings of Claude Code, for all your projects, so that
conversations are neither deleted nor summarized by themselves: [which ones, and how to undo it](reference.md#claude-codes-settings-only-if-you-say-yes).
Conversations then stay on your computer, readable, for as long as you keep them.

On ZCode, which has no command to name a session, the handoff has the agent write the session's
title in ZCode's own database.

## What goes out of your computer

Out of the box:

- `git fetch --all --prune`, to the remotes that your project already has, each time work is
  opened with `/kickoff` or you ask how the project is going. `--prune` makes git forget its
  copies (`origin/...`) of branches that were deleted there, so that they do not count as open
  work. Your own branches and tags are never deleted: in a clone that fetches over them (a
  mirror), relevio leaves `--prune` out.
- At that same moment, a request to GitHub for the number of relevio's last version. And once for
  each version, the download of its program. GitHub sees your address, as with any download.
- The handoffs that the agent pushes to your own remote with your work. In a public repository
  they are public, so do not put secrets in them.

Only if you ask for it:

- **A copy of the encrypted archive in your own cloud**, with [rclone](https://rclone.org) or a
  folder that you already sync. It leaves encrypted, names included. The keys are made and used on
  your computer, and relevio's author never gets them. Your provider sees how many files there
  are and how big.
- **Timestamps**, which send one fingerprint for a group of conversations, and never their text,
  to public calendars that follow [OpenTimestamps](https://opentimestamps.org): its own, Eternity
  Wall's and Catallaxy's. Checking one asks blockstream.info and mempool.space.

What you write to the agent goes to Anthropic, or to the model that you use, as it does without
relevio. That is between you and them.

## Questions

Write to compota334@gmail.com, or open an [issue](https://github.com/compota334/relevio/issues).
For a security problem, see [SECURITY.md](../SECURITY.md).
