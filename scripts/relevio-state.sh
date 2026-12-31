#!/usr/bin/env bash
# relevio: the project's state in one file, for a project led by an orchestrator.
# Usage: relevio-state.sh init | check [--closing <session-id>] [--main <ref>]
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" state "$@"
