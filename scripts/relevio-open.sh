#!/usr/bin/env bash
# relevio: the facts a session opens with, gathered in one call (--help says which).
# Usage: relevio-open.sh [--main <ref>] [--offline]
#        relevio-open.sh --dismiss <session-id>
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" open "$@"
