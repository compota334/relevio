#!/bin/bash
# relevio v0.26.0
# relevio: archive this session as it ends. This is only the door: the work is
# done by the relevio program (internal/hooks/end.go). Nobody reads its output.
rel="$(dirname "${BASH_SOURCE[0]}")/../scripts/relevio.sh"
[ -r "$rel" ] || { cat >/dev/null; exit 0; }
bash "$rel" hook session-end >/dev/null 2>&1
exit 0
