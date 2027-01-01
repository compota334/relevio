#!/usr/bin/env bash
# relevio: work alone while the user is away, and stop doing so.
# Usage: relevio-alone.sh on [--for 3h | --until 09:00]|off|status|stop|close|end [--as-is] [session-id]
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" alone "$@"
