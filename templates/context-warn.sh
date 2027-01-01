#!/bin/bash
# relevio v0.34.0
# relevio: the context meter, run after every tool call. This is only the door:
# the work is done by the relevio program (internal/hooks/meter.go).
rel="${BASH_SOURCE[0]%/*}/../scripts/relevio.sh"
# With no program (3) the session start said relevio is off, or an update is on its
# way: relevio.sh is getting it. Stay quiet.
[ -r "$rel" ] || { cat >/dev/null; exit 0; }
{ why="$(bash "$rel" hook context-warn 2>&1 >&3)"; } 3>&1
case $? in 0|3) exit 0 ;; esac
printf '%s\n' "$why" >&2; exit 1
