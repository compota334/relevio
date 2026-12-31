#!/usr/bin/env bash
# relevio: work alone while the user is away, and stop doing so.
# Usage: relevio-alone.sh on|off|status|close|end [--as-is] [session-id]
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" alone "$@"
