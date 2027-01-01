# Security

## Report a problem

[Report it in private on GitHub](https://github.com/compota334/relevio/security/advisories/new), or
write to compota334@gmail.com with "relevio security" in the subject. Please do not open a public
issue before there is a fix. Say what you did, what happened and which version you have.
Only the latest version gets fixes.

## The program that relevio downloads

relevio's hooks are short shell scripts that run one program, written in Go. Its source is in
this repository (`cmd/` and `internal/`). It is too big to keep in the repository once built, so
`scripts/relevio.sh` downloads it from this repository's releases, once for each version, and
keeps it only if its SHA-256 is the one in `scripts/relevio-checksums.txt`. That file travels
with the plugin and not with the download. It is checked when it arrives, and not each time it
runs.

You do not have to believe that the program comes from this source. The build gives the same
bytes on any computer, so you can check it. With the Go version that `go.mod` names:

```bash
git clone https://github.com/compota334/relevio.git
cd relevio
bash tools/release/build.sh --check /tmp/relevio-build
```

It builds the six programs and says whether each one matches the published fingerprint. The same
check runs on every change. To use the one you built, set `RELEVIO_BIN` to its path.

## What to know before you install it

- It asks to change four settings of Claude Code, for all your projects, and changes none until you
  say yes. It keeps what was there and [puts it back](docs/install.md#uninstall) when you ask. [Which ones](docs/reference.md#claude-codes-settings-only-if-you-say-yes).
- It reads handoffs that other people wrote. [What it does about that](docs/reference.md#security-text-written-by-other-people).
- What it reads, keeps and sends: [docs/privacy.md](docs/privacy.md).
