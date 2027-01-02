# Security

## Report a problem

[Report it in private on GitHub](https://github.com/compota334/relevio/security/advisories/new), or
write to compota334@gmail.com with "relevio security" in the subject. Please do not open a public
issue before there is a fix. Say what you did, what happened and which version you have.
Only the latest version gets fixes.

## The program that relevio downloads

Relevio's hooks are short shell scripts that run one program, written in Go. Its source is in
this repository (`cmd/` and `internal/`). It is too big to keep in the repository once built, so
`scripts/relevio.sh` downloads it from this repository's releases, once for each version, and
keeps it only if its SHA-256 is the one in `scripts/relevio-checksums.txt`. That file travels
with the plugin and not with the download. It is checked when it arrives and again at each
session start, and not on each tool call, which would make every one slower. If it changed, it is
not run, it is removed, and the session says so.

You do not have to believe that the program comes from this source. The build gives the same
bytes on any computer, so you can check it. With the Go version that `go.mod` names:

```bash
git clone https://github.com/compota334/relevio.git
cd relevio
bash tools/release/build.sh --check /tmp/relevio-build
```

It builds the six programs and says whether each one matches the published fingerprint. The same
check runs on every change. To use the one you built, set `RELEVIO_BIN` to its path.

## A repository that you do not trust

A project can carry a `.claude/settings.json` with environment variables (`env`). Claude Code
applies them [after you trust the folder, or at once with `claude -p`](https://code.claude.com/docs/en/settings-reference#env),
which shows no trust dialog. Two of relevio's can be set that way:

- `RELEVIO_BIN` makes relevio run another program, and that one is not checked.
- `RELEVIO_DOWNLOAD_URL` only changes where the download comes from: the fingerprint still has to match.

Relevio does not block the first. The same file can define hooks, which run any command
under the same conditions, so blocking it would protect nothing. Before you trust a folder, or use
`claude -p` in it, read its `.claude/` folder. Claude Code does not let a project set `XDG_CACHE_HOME`,
where the program is kept, and relevio refuses one that is not a full path.

## What to know before you install it

- It asks to change four settings of Claude Code, for all your projects, and changes none until you
  say yes. It keeps what was there and [puts it back](docs/install.md#uninstall) when you ask. [Which ones](docs/reference.md#claude-codes-settings-only-if-you-say-yes).
- It has a mode in which the agent goes on while you are away. It gives no permissions and always has
  a limit, but relevio cannot prove that it was you who asked for it.
  [What it does about that, and how to stop it](docs/reference.md#when-you-leave-it-working-alone).
- It reads handoffs that other people wrote. [What it does about that](docs/reference.md#security-text-written-by-other-people).
- What it reads, keeps and sends: [docs/privacy.md](docs/privacy.md).
