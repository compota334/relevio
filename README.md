# <picture><source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg"><img src="docs/assets/logo-light.svg" alt="relevio" height="52"></picture>

**Shared memory for Claude Code.** At the end of each session, the agent writes down what was
done, what is pending and why, in your repo. The next one starts from there: yours, a
teammate's or another agent's. Relevio also warns when two branches change the same files
and keeps every conversation, and it can back them up encrypted, so that only you can open them.

English · [Español](docs/i18n/README.es.md) · [Português](docs/i18n/README.pt-BR.md) · [简体中文](docs/i18n/README.zh-Hans.md) · [日本語](docs/i18n/README.ja.md) · [한국어](docs/i18n/README.ko.md) · [Русский](docs/i18n/README.ru.md) · [Українська](docs/i18n/README.uk.md)

[![Tests](https://github.com/compota334/relevio/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/compota334/relevio/actions/workflows/test.yml) [![Latest release](https://img.shields.io/github/v/release/compota334/relevio)](https://github.com/compota334/relevio/releases/latest) [![License: MIT](https://img.shields.io/github/license/compota334/relevio)](LICENSE)

![A real Claude Code session: Relevio introduces itself, /kickoff reads the note of the session before and fixes the first pending item, and the panel asks three questions that are answered with a key](docs/assets/demo.gif)

## Why

| Today | With relevio |
|---|---|
| Each session begins without knowing where the last one stopped, and you explain it again | It reads the note the last session left, and tells you where things stood |
| A long conversation is replaced by a summary, and what you agreed gets lost | Say yes once, and nothing is summarized on its own. Before the conversation is full, the agent writes down what matters, and you open a new one that goes on from there |
| Claude Code deletes conversations from the terminal after 30 days | Say yes once, and that deletion is turned off. If one is lost anyway, because of a bug or a broken disk, an encrypted backup can bring it back |
| Two people, or two agents, change the same files without knowing | Before its first edit, the agent looks for other branches with commits on those files, and tells you |
| You leave, and the agent stops at the first question | It goes on with what it can, and keeps its questions for you, together |

## What you get

- **A handoff for each session.** That is the note: what was done, what is pending, what you
  decided and what not to try again. The agent that did the work writes it, not a second model
  that summarizes it. You can read it and correct it like any file. Say "write the handoff"
  when you finish, or let relevio ask for it at about 80% of the conversation's limit.
- **Every conversation, kept.** You can reopen an old one weeks later and ask it why something
  was done that way. `/relevio:revisit` finds it by topic.
- **An encrypted backup of your chats** (optional). Say "set up the encrypted copy". It
  starts with the conversations you already have, and adds each new one when its session ends.
  All of it is encrypted on your computer. You choose if a copy also goes to your own Google
  Drive, Dropbox, Backblaze B2 or S3 (through a synced folder, or with `rclone`, a free program), with even the names encrypted, and you can bring it all
  back on a new computer. There are two keys, a passphrase and a recovery key, and only you
  have them: if you lose both, nobody can open it. [How it works](docs/archive.md).
- **One history for everybody who works on the project.** Handoffs travel with the code, in git. Once yours is pushed,
  a teammate can go on from where your session stopped. Ask for the board and you see each
  open branch that has a handoff: who, what and how far. The warning about files sees the
  commits of this computer and those already pushed. It does not see work without a commit, a
  teammate's commits that were not pushed, or two agents on the same branch. [For several people](docs/teams.md).
- **Work that goes on when you leave.** Say "I'm leaving, go on alone". The agent gets no new
  permissions, so one that it has to ask for can still stop it.
- **An agent that leads other agents** (team mode). One more file says where the whole project
  stands: what is open, who leads, what was decided and what waits for you. Relevio tells
  you which lines are out of date. The team here is made of agents, and not of people. [Two ways to work](#two-ways-to-work).
- **An agent that knows how much room it has left.** It cannot see that by itself. Relevio
  tells it, so that it does not start something big with no space to finish.

## What a handoff looks like

Real lines from this project, shortened and translated:

> **Pending, in order**
> 1. A project with no GitHub remote: the first `/kickoff` stops and asks for the main
>    branch. This changes an earlier decision, so ask before touching it.
>
> **Do not try again, and why**
> - A URL inside a failure reason: the message is cut at 150 characters, so it never
>   arrives whole.

You can read it, correct it, and review it in a pull request like any other file.

## What is shared, and what stays yours

| | Where it is | Who can read it | Encrypted |
|---|---|---|---|
| **Handoffs and project state** | In your repo: `docs/handoff/` and `docs/STATE.md` | Whoever can read the repo. **In a public repo, everybody** | No |
| **Full conversations** | On your computer, where Claude Code keeps them | You | No |
| **Encrypted backup** (optional) | On your computer, and in your own cloud if you want | Only someone with your keys | Yes. On your computer, a list of folder names and sizes is not |

Relevio does not share conversations between people: a teammate gets the handoff, which can
quote what you decided, and not the chat. It has no server and no account, and sends your code and conversations to nobody. Out of the box, it goes
online only to fetch from your own remotes, to see if there is a new version, and to download its
program once per version. [More](docs/faq.md#does-it-send-my-code-or-conversations-anywhere).

## Quick start

**You need:** Linux, macOS or Windows, and a project that is a git repository (`git init`
makes one). On Windows, [Git for Windows](https://git-scm.com/downloads/win). On Linux,
`curl`.

**The easy way:** paste this to Claude Code, and it installs it for you:

```text
Install the relevio plugin for me. Run: claude plugin marketplace add compota334/relevio
Then run: claude plugin install relevio@relevio
If this folder is not a git repository, explain what that is and offer to make it one.
```

**Or step by step:**

1. In Claude Code, type:

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. Open a **new session** and say hello. Relevio introduces itself in your language: what
   is on in this project, and what to say to turn on the rest.
3. Work as usual. When you are done, say "write the handoff". Next time, open a session
   with `/relevio:kickoff` and it goes on from there.

That is all for most projects. If yours has no remote, the agent asks once which branch is
the main one. To share relevio in one repo with other people, or to use it on ZCode or Codex:
[docs/install.md](docs/install.md).

## What it changes on your computer

- **Two habits of Claude Code, for all your projects, and only if you say yes.** In the first
  session it asks you: may Claude Code stop deleting old conversations, and stop replacing long
  ones with a summary? You can accept only one, and change your mind later. They are four lines in
  `~/.claude/settings.json`: [which ones](docs/reference.md#claude-codes-settings-only-if-you-say-yes).
  If your company manages those settings, the company's win.
- **Without automatic summaries, a full conversation stops.** That is why the agent is told to
  write the handoff well before. You can still type `/compact` when you want.
- **A program of about 7 MB**, downloaded from this repo's releases and used only if its
  fingerprint is the published one.
- **Commits in your repo:** the agent commits each handoff and pushes it with your work.
  In a client's repo, or if you want them only for you, do not install the plugin: use the
  [script installer with `--private`](docs/install.md#option-2-script-installer-one-repo-shared-with-your-team),
  which keeps them out of git with a few lines in `.gitignore`. Never both in one project.
- **To take it out:** first say "undo relevio's settings" in a session, then
  `claude plugin uninstall relevio@relevio`. Your handoffs and your backup stay:
  [what else does](docs/install.md#uninstall). Relevio is free and open source, under the MIT license.

## How it compares

| | What it is for | What relevio adds |
|---|---|---|
| **CLAUDE.md and auto memory** | Rules, preferences and lasting facts about the project | Where the work stands today. Use both |
| **`claude --resume`** | Reopening one conversation, on the computer that has it | A note that any session or teammate can start from. And the conversation is still there to resume |
| **claude-mem and other memory tools** | Recording everything on their own, and searching it | One note, written by who did the work, that you can check. It has no search over everything |

[Eight tools compared](https://compota334.github.io/relevio/articles/claude-code-session-memory-tools-compared/), with when to choose each one.

## Two ways to work

| | One agent at a time | Several agents (team mode) |
|---|---|---|
| **For** | You and one session | An agent that leads others, or several sessions at once |
| **How it starts** | On from the start | Say "turn on team mode". Ask "what is relevio?" and it tells you if this project would gain from it |
| **The next session knows** | What the last one left | Where the whole project stands, who leads, what is open and what waits for you |
| **What it adds** | A handoff for each session, in `docs/handoff/` | One more file, `docs/STATE.md`, which relevio checks so that it does not grow old |

You install the same thing for both, and you can change your mind: deleting `docs/STATE.md`
ends team mode. Relevio does not start agents or give them orders. That is up to you, Claude
Code or the tool you already use. Relevio keeps what they know from getting lost.
[More about team mode](docs/reference.md#team-mode-a-project-led-by-one-agent).

## Where it works

| | Handoffs and team mode | Context reports | Works alone, encrypted archive |
|---|---|---|---|
| **Claude Code** | Yes | Yes | Yes |
| **ZCode** | Yes; it cannot tell if the session that leads is still open | Yes, once you turn on its hooks; needs `python3` | No |
| **Codex** (experimental, not on Windows) | Yes; it cannot tell if the session that leads is still open | Yes | No |

## When it is not for you

- Your sessions are short and unrelated: there is nothing to hand over.
- You want one conversation to go on by itself when it is full: you can leave the automatic
  summary on, but relevio is made to start a fresh session from the handoff.
- You want something that launches and directs a fleet of agents: relevio does not.
- You want search over everything you ever did: a memory tool such as claude-mem does that.

## Documentation

- [Install, update, uninstall](docs/install.md), and what it puts in your project
- [How it works, day to day](docs/how-it-works.md)
- [Teams: branches, board and who touched what](docs/teams.md)
- [Reference: every message, setting and limit](docs/reference.md)
- [The encrypted archive](docs/archive.md)
- [Privacy: what it reads, keeps and sends](docs/privacy.md)
- [Questions](docs/faq.md)
- [How the ZCode port was measured](docs/2026-08-26_zcode-investigation.md)

Relevio is developed with relevio: its own [handoffs](docs/handoff/) and [state](docs/STATE.md)
are in this repository, in Spanish.

## Guides

Longer answers, with the manual fix first and the sources linked:

- [How to back up every Claude Code conversation, encrypted](https://compota334.github.io/relevio/articles/back-up-claude-code-conversations/)
- [How to run several Claude Code sessions on one project without losing track](https://compota334.github.io/relevio/articles/run-several-claude-code-sessions/)
- [How to stop parallel AI agents from overwriting each other's work](https://compota334.github.io/relevio/articles/stop-parallel-ai-agents-overwriting-work/)
- [How to leave Claude Code working on its own and find it done, not stuck](https://compota334.github.io/relevio/articles/leave-claude-code-working-alone/)
- [Claude Code deletes conversations after 30 days: the one-line fix](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)
- [How to recover deleted Claude Code conversations](https://compota334.github.io/relevio/articles/recover-deleted-claude-code-conversations/)
- [How to disable auto-compact in Claude Code (all three settings)](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/)
- [Claude Code context limit reached (Prompt is too long): how to fix it](https://compota334.github.io/relevio/articles/claude-code-context-window-full/)
- [How to continue yesterday's Claude Code session (and when you shouldn't)](https://compota334.github.io/relevio/articles/continue-claude-code-session-next-day/)
- [Claude Code handoff template: what to write, with good and bad examples](https://compota334.github.io/relevio/articles/claude-code-handoff-template/)
- [Claude Code memory between sessions: 8 tools compared](https://compota334.github.io/relevio/articles/claude-code-session-memory-tools-compared/)

## License

[MIT](LICENSE)
