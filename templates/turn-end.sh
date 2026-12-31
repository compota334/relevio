#!/bin/bash
# relevio v0.33.0
# relevio: the end of a turn. It speaks only to a session that works alone. This is
# only the door: the work is done by the relevio program (internal/hooks/turn.go).
rel="${BASH_SOURCE[0]%/*}/../scripts/relevio.sh"
[ -r "$rel" ] || { cat >/dev/null; exit 0; }
# Never exit 2: the host would take it as an order to go on.
bash "$rel" hook turn-end 2>/dev/null
exit 0
