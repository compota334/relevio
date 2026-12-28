#!/usr/bin/env bash
# relevio: the few helpers the encrypted archive's scripts share, the last part of
# relevio still in bash. Handoffs are read by the relevio program
# (internal/handoff). Source it, do not run it.

[ "${BASH_SOURCE[0]}" != "${0}" ] || {
  echo "relevio-handoffs-lib.sh is a library for relevio-archive.sh: run that one instead." >&2
  exit 2
}

# INVARIANT for every tab-separated record in these scripts: NO FIELD IS EVER
# EMPTY. Tab is an IFS *whitespace* character, so bash's `read` collapses runs
# of tabs into one delimiter and silently shifts every later field left. A
# record with an empty field is therefore misread, not merely blank. Where a
# value can legitimately be absent, emit RELEVIO_NONE and map it back after
# reading.
RELEVIO_NONE="-"

# Byte ordering everywhere: the same files must list the same on every machine.
export LC_ALL=C

# The version stamped in this install, or RELEVIO_NONE. The hooks sit beside
# the scripts in both install channels.
relevio_version() {
  sed -n 's/^# relevio v//p' "$(dirname "${BASH_SOURCE[0]}")/../hooks/session-start.sh" 2>/dev/null | head -1 | grep . || echo "$RELEVIO_NONE"
}

die() { echo "ERROR: $*" >&2; exit 2; }

# Print a script's banner comment as its usage text. Derived from the file, so
# editing a banner can never leave the help truncated or over-long.
relevio_usage() {
  sed -n '2,/^[^#]/p' "$1" | sed -n 's/^# \{0,1\}//p'
}

# A path or branch name made printable for a message: anything outside a
# plain filename alphabet becomes "?".
relevio_safe() { printf '%s' "${1//[!A-Za-z0-9._\/ -]/?}"; }
