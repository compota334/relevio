#!/bin/bash
# relevio v0.34.0
# relevio: hand the session cycle to the agent. This is only the door: the work
# is done by the relevio program (internal/hooks/start.go).
rel="$(dirname "${BASH_SOURCE[0]}")/../scripts/relevio.sh"
if [ -r "$rel" ]; then
  { why="$(bash "$rel" hook session-start 2>&1 >&3)"; } 3>&1 && exit 0
else
  cat >/dev/null
  why="its scripts are NOT installed beside its hooks ($rel is missing). Reinstall relevio."
fi
# Nobody reads a failing hook's stderr, so relevio would be off in silence. This
# one message is built by hand: the reason made safe to go inside a JSON text.
why="${why#relevio: }"; why="${why:0:600}"
why="${why//\\/\\\\}"; why="${why//\"/\\\"}"; why="${why//[[:cntrl:]]/ }"
printf '%s\n' '{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"relevio is OFF in this session: '"$why"' There is no session cycle and there are no context reports until that is fixed. Tell the user in one line, with the reason, and that it takes a new session once fixed."}}'
