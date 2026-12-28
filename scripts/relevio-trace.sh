#!/usr/bin/env bash
# relevio: which sessions touched a file or directory, and who has open work on it.
# Usage: relevio-trace.sh [--main <ref>] <path> [<path> ...]
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" trace "$@"
