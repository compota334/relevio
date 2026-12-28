#!/usr/bin/env bash
# relevio: an encrypted archive of every Claude Code conversation on this
# machine, so a session Claude Code deleted can be put back and resumed.
# Usage: relevio-archive.sh <command>  (--help lists them, guide explains them)
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" archive "$@"
