# Privacy: what relevio reads, keeps and sends

Part of the [relevio](../README.md) documentation. relevio has no server, no account and no
analytics. Its author receives nothing about you, your code or your conversations.

## What it reads, and why

| What | Why |
|---|---|
| How many tokens the open conversation has used, from the file where Claude Code keeps it | To tell the agent how much room is left |
| Your repository: branches, commits and `docs/handoff/` | To say where the work stood, and who else changes the same files |
| Which Claude Code sessions of this project are open, and their names | To name one that stopped halfway, and to say who leads |
| The conversations of this computer, whole. **Only if you set up the encrypted copy** | To encrypt them for you |
| On Linux: battery, temperature, memory and disk | To warn the agent. `"env": {"RELEVIO_COMPUTER": "off"}` turns it off |

## What it keeps, where, and for how long

| What | Where | Until |
|---|---|---|
| Handoffs and `docs/STATE.md` | Your repository, with your commits | You delete them |
| When each session began, and the index of handoffs | `.git/relevio/`, never committed | You delete the folder |
| Its program, and that you saw the welcome | relevio's folder in your user cache | You delete the folder |
| The encrypted copy (optional) | `~/.relevio/` | You delete it, or `relevio-archive.sh forget <id>` for one conversation |

It also changes four settings in Claude Code, so that conversations are neither deleted nor
summarized by themselves: [which ones, and how to undo it](reference.md#claude-codes-automatic-compaction-is-turned-off).
Conversations then stay on your computer, readable, for as long as you keep them.

## What goes out of your computer

Out of the box:

- `git fetch`, to the remotes that your project already has.
- A request to GitHub for the number of relevio's last version, and the download of its program,
  once for each version. GitHub sees your address, as with any download.
- The handoffs that the agent pushes to your own remote with your work. In a public repository
  they are public, so do not put secrets in them.

Only if you ask for it:

- **A copy of the encrypted archive in your own cloud**, with [rclone](https://rclone.org) or a
  folder that you already sync. It leaves encrypted, names included. relevio never gets the keys.
- **Timestamps**, which send a fingerprint of each conversation, and never its text, to the public
  calendars of [OpenTimestamps](https://opentimestamps.org). Checking one asks two public Bitcoin
  explorers.

What you write to the agent goes to Anthropic, or to the model that you use, as it does without
relevio. That is between you and them.

## Questions

Write to compota334@gmail.com, or open an [issue](https://github.com/compota334/relevio/issues).
For a security problem, see [SECURITY.md](../SECURITY.md).
