#!/usr/bin/env bash
# relevio: what it is and how it is set up here, for the agent to show the user.
# Usage: relevio-welcome.sh [--due]
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" welcome "$@"
