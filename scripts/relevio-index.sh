#!/usr/bin/env bash
# relevio: build the library index from every handoff on every branch.
# Usage: relevio-index.sh [--main <ref>] [--stdout]
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" index "$@"
