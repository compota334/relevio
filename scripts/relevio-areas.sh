#!/usr/bin/env bash
# relevio: print the Areas value for a handoff's commit range.
# Usage: relevio-areas.sh <first>..<last>
#        relevio-areas.sh none
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" areas "$@"
