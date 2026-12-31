# relevio

**The shared memory of your team of agents.** relevio gives Claude Code sessions one place
to hand work over: what is done, what is pending, who is on what and what waits for you.
Written in Markdown by the agent that did the work, inside your repo. For one session or
for many. No second model, no database, no service left running.

English · [Español](docs/i18n/README.es.md) · [Português](docs/i18n/README.pt-BR.md) · [简体中文](docs/i18n/README.zh-Hans.md) · [日本語](docs/i18n/README.ja.md) · [한국어](docs/i18n/README.ko.md) · [Русский](docs/i18n/README.ru.md) · [Українська](docs/i18n/README.uk.md)

![A real Claude Code session opening with /kickoff: it reads the last handoff, checks the branch, the version and the archive, lists the pending work and asks where to continue](docs/assets/demo.gif)

## Why

Every session starts from zero. With one agent, you explain again what yesterday's session
knew. With several, they redo each other's work, change the same files, and leave questions
for you in windows you already closed.

relevio makes each session end with a **handoff**: a short file with what was done, what is
pending and why. The next session starts from it, whoever opens it.

## What a handoff looks like

A real one from this project, shortened and translated:

> **Pending, in order**
> 1. A project with no GitHub remote: the first `/kickoff` stops and asks for the main
>    branch. This changes an earlier decision, so ask before touching it.
>
> **Do not try again, and why**
> - A URL inside a failure reason: the message is cut at 150 characters, so it never
>   arrives whole.

You can read it, correct it, and review it in a pull request like any other file.

## Quick start

**You need:** Linux, macOS or Windows, and a project that is a git repository (`git init`
makes one). On Windows, [Git for Windows](https://git-scm.com/downloads/win). On Linux,
`curl`.

1. In Claude Code:

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. Open a **new session** and say hello. relevio introduces itself in your language: what
   is on in this project, and what to say to turn on the rest.
3. Work as usual. When you are done, say "write the handoff". Next time, open a session
   with `/relevio:kickoff` and it goes on from there.

That is all for most projects. If yours has no remote, the agent asks once which branch is
the main one. To share relevio in one repo with other people, or to use it on ZCode or Codex:
[docs/install.md](docs/install.md).

## Two ways to work

| | One agent at a time | Team mode |
|---|---|---|
| **For** | You and one session | An agent that leads others, or several sessions at once |
| **How it starts** | On from the start | Say "turn on team mode". Ask "what is relevio?" and it tells you if this project would gain from it |
| **The next session knows** | What the last one left | Where the whole project stands, who leads, what is open and what waits for you |
| **What it adds** | A handoff for each session, in `docs/handoff/` | One more file, `docs/STATE.md`, which relevio checks so that it does not grow old |

You install the same thing for both, and you can change your mind: deleting `docs/STATE.md`
ends team mode. relevio does not start agents or give them orders. That is up to you, Claude
Code or the tool you already use. relevio keeps what they know from getting lost.
[More about team mode](docs/reference.md#team-mode-a-project-led-by-one-agent).

## What you get

- **Handoffs written by the one who knows.** When the conversation is 80% full, or when you
  ask, the same agent that did the work writes it down. No other model summarizes it.
- **Fewer collisions.** Before the first edit, the agent checks if another open branch has
  commits that change the same files. It works best with one branch per session. A board shows
  the branches that have a handoff: who, what and how far.
- **An agent that knows how much room it has.** It cannot see its own context window.
  relevio tells it.
- **Work that goes on when you leave.** Say "I'm leaving, go on alone": your questions wait
  for you, together (Claude Code).
- **Conversations that stay.** Claude Code deletes terminal sessions after 30 days and
  replaces long ones with a summary. relevio changes both settings and tells you. An
  encrypted archive is optional.

## Where it works

| | Handoffs and team mode | Context reports | Works alone, encrypted archive |
|---|---|---|---|
| **Claude Code** | Yes | Yes | Yes |
| **ZCode** | Yes; it cannot tell if the session that leads is still open | Yes, once you turn on its hooks; needs `python3` | No |
| **Codex** (experimental, not on Windows) | Yes; it cannot tell if the session that leads is still open | Yes | No |

## When it is not for you

- Your sessions are short and unrelated: there is nothing to hand over.
- You want one conversation to go on by itself when it is full: relevio turns the automatic
  summary off on purpose, and starts a fresh session from the handoff.
- You want something that launches and directs a fleet of agents: relevio does not.
- You want search over everything you ever did: a memory tool such as claude-mem does that.

## Your data

relevio has no server and sends your code and conversations to nobody. Handoffs are files in
your repo: the agent commits and pushes them to your own remote, so **in a public repo they
are public**. relevio goes online to fetch from your remotes, to see if there is a new version,
and to download its program once per version, checked against a published fingerprint. The
optional archive can also keep an encrypted copy where you choose. [More](docs/faq.md#does-it-send-my-code-or-conversations-anywhere).

## Documentation

- [Install, update, uninstall](docs/install.md), and what it puts in your project
- [How it works, day to day](docs/how-it-works.md)
- [Teams: branches, board and who touched what](docs/teams.md)
- [Reference: every message, setting and limit](docs/reference.md)
- [The encrypted archive](docs/archive.md)
- [Questions](docs/faq.md)
- [How the ZCode port was measured](docs/2026-08-26_zcode-investigation.md)

relevio is developed with relevio: its own [handoffs](docs/handoff/) and [state](docs/STATE.md)
are in this repository, in Spanish.

## Guides

Longer answers, with the manual fix first and the sources linked:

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
