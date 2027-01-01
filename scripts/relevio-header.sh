#!/usr/bin/env bash
# relevio: print the metadata header for this session's handoff, and its outline.
# Usage: relevio-header.sh <session-id> [--since <date>]
#        relevio-header.sh --no-session-id [--since <date>]
#        relevio-header.sh --closed <session-id>
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" header "$@"
