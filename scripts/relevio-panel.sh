#!/usr/bin/env bash
# relevio: the project's panel, measured now, for the chat or for the pane beside it.
# Usage: relevio-panel.sh [--json|guide|draw|set|reset]
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" panel "$@"
