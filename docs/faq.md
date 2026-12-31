# Frequently asked questions

Part of the [relevio](../README.md) documentation. The website takes this page as it is.

## FAQ

### Why does Claude Code delete my old conversations?

Claude Code deletes every conversation older than `cleanupPeriodDays`, which
is 30 days by default, silently and for every project on the machine. After
that, `claude --resume` cannot open it. You can raise it yourself in
`~/.claude/settings.json` (for example `"cleanupPeriodDays": 36500`, 100
years); relevio does that for you and tells you the value it had before. An
open Claude Code bug can still delete some conversations, so relevio also
offers an [encrypted archive](archive.md) that keeps a
copy of each one.

### How do I back up my Claude Code conversations?

With relevio, say "set up the encrypted copy". It starts with the ones you
already have, and adds each new one when its session ends. They are encrypted on your
computer and kept in `~/.relevio/`. If you want, a
copy also goes to your own Google Drive, Dropbox, Backblaze B2 or S3: through a folder that one of them
already syncs, or with `rclone`, a free program. You type two keys, once,
in your own terminal: a passphrase for every day, and a recovery key in case you forget it. If
you lose both, nobody can open the backup, relevio included. A lost conversation comes back
with one command, and `claude --resume` opens it again. It is optional and off until you ask
([details](archive.md)).

### How do I turn off auto-compact in Claude Code?

Claude Code has three automatic compactions: `autoCompactEnabled` (when the
window fills), `precomputeCompactionEnabled` and `idleCompaction` (a long
conversation left idle for about an hour). Setting all three to `false` in
your settings turns them off; relevio sets them for you
([details](reference.md#claude-codes-automatic-compaction-is-turned-off)).
With compaction off, an old conversation keeps its full detail and can be
reopened weeks later. If another settings file turns compaction back on
(since Claude Code v2.1.334 it then summarizes near 400K tokens on most 1M
models), relevio says which file and moves its warnings ahead of the summary
([details](reference.md#when-something-turns-it-back-on)).

### What happens when the context window fills up?

With auto-compact on, Claude Code replaces the conversation with a summary,
and the fine detail of the work (what was tried, what failed, what is half
done) is gone. The agent cannot see how full its own window is, so it may
start a large change at 85% and hit the wall in the middle. relevio tells the
agent its usage in tokens about every 10%, and at 80% has it close the session
with a written handoff while there is still room to do it well.

### How do I continue tomorrow without losing context?

End the session with a handoff: a dated file in `docs/handoff/` with what was
done (with commit hashes), what is pending and why. The next session opens
with `/relevio:kickoff`, which reads that handoff before touching code and goes on
from it. The old conversation itself stays reopenable with
`claude --resume <session-id>`, and `/relevio:revisit <topic>` finds it for you.

### Can a teammate go on from where my session stopped?

Yes. Your handoff is a file in the repo, so once it is pushed your teammate has it. When
they open a session on your branch with `/relevio:kickoff`, their agent reads it and goes on
from there. Each branch has its own handoffs, a board shows who has open work and where, and
the agent tells you when another open branch changes the files that it is about to edit. See
[docs/teams.md](teams.md).

### Can I share my conversations with my team?

Not with relevio. What the team shares is the handoff: what was done, what is pending, what was
decided and why. The full conversation stays on your computer, and so does its encrypted
backup unless you send it to your own cloud. A conversation can hold passwords and
private data that an agent read on the way, so relevio does not publish it.

### Does it work with ZCode or GLM models?

Yes. relevio runs as a plugin in [ZCode](install.md#zcode-zai-support), and GLM models
plugged into Claude Code are recognized with their real window size.

### Does it send my code or conversations anywhere?

No. relevio runs locally in your project and sends no code or conversation
anywhere. Out of the box, opening a session makes two network calls: a `git
fetch` from your project's own remotes, and reading relevio's published version
number from GitHub, to tell you when an update exists. The first session of each
version also downloads relevio's program from its GitHub release. The
encrypted archive stays in `~/.relevio/` unless you choose to keep a copy off
the machine or turn on timestamps (which send only fingerprints, never
content). relevio is free and open source under the [MIT](../LICENSE) license.
