#!/bin/bash
# relevio v0.25.4
# relevio: the context meter, run after every tool call. This is only the door:
# the work is done by the relevio program (internal/hooks/meter.go).
rel="$(dirname "${BASH_SOURCE[0]}")/../scripts/relevio.sh"
# With no program the session start already said relevio is off: stay quiet.
[ -r "$rel" ] || { cat >/dev/null; exit 0; }
{ why="$(bash "$rel" hook context-warn 2>&1 >&3)"; } 3>&1
case $? in 0|3) exit 0 ;; esac
printf '%s\n' "$why" >&2; exit 1
