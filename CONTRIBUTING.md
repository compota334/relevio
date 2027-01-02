# Contributing to relevio

Thank you for looking. Ideas, problems and questions are as useful as code, in **English or
Spanish**: open an [issue](https://github.com/compota334/relevio/issues/new/choose).

The history of this project, its pull requests and its [handoffs](docs/handoff/) are in Spanish,
because its author works in Spanish. The code, its comments and the documentation are in English.
A pull request in either language is fine.

## Before you write code

Open an issue first if the change is more than a small fix. Relevio leaves some things out on
purpose, and it would be a pity if you built one of them.
[docs/STATE.md](docs/STATE.md) says what is open and what was decided.

## Run it

You need the Go version that [go.mod](go.mod) names, `jq` and Python 3.

```bash
go vet ./... && go test ./...
go build -o /tmp/relevio ./cmd/relevio
RELEVIO_BIN=/tmp/relevio bash tests/install.sh
```

The last one takes several minutes. It also builds the website and checks its eight languages.
To try your copy in Claude Code, from another project:

```bash
RELEVIO_BIN=/tmp/relevio claude --plugin-dir /path/to/relevio
```

## What a pull request needs

- It says what changes for the person who uses relevio, and how you tried it.
- A test that fails without the change.
- If it changes `README.md`, `docs/faq.md` or an article, the translations too. If you do not
  speak those languages, say so in the pull request.

A security problem does not go in an issue: see [SECURITY.md](SECURITY.md).
