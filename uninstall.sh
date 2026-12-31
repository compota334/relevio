#!/usr/bin/env bash
# relevio uninstaller
# Removes everything install.sh added to the CURRENT directory, EXCEPT
# docs/handoff/ (your history) which is always kept.
#
# CLAUDE.md is yours and is left alone, with one exception: an install from
# v0.17 or earlier kept relevio's methodology inside it between markers, and
# that block is removed here too. Nothing outside the markers is touched.
#
# Usage (from your project root):
#   curl -fsSL https://raw.githubusercontent.com/compota334/relevio/main/uninstall.sh | bash
#   bash /path/to/relevio/uninstall.sh
set -euo pipefail

MARK_START="<!-- relevio:start -->"
MARK_END="<!-- relevio:end -->"
GI_START="# >>> relevio private mode >>>"
GI_END="# <<< relevio private mode <<<"

fail() { echo "ERROR: $*" >&2; exit 1; }
info() { echo "  $*"; }

echo "relevio uninstaller"
echo "Target project: $(pwd)"
echo

# --- 1. Hooks and slash commands ---------------------------------------------
for f in .claude/hooks/context-warn.sh .claude/hooks/session-start.sh .claude/hooks/session-end.sh .claude/hooks/turn-end.sh \
         .claude/commands/handoff.md .claude/commands/kickoff.md .claude/commands/revisit.md \
         .claude/scripts/relevio.sh .claude/scripts/relevio-checksums.txt .claude/scripts/relevio-*.sh .claude/scripts/relevio-*.py; do
  if [ -f "$f" ]; then rm "$f"; info "removed: $f"; fi
done
for f in .claude/hooks/.gitattributes .claude/scripts/.gitattributes; do
  [ -f "$f" ] || continue
  left="$(grep -vxE '(context-warn\.sh|session-start\.sh|session-end\.sh|turn-end\.sh|relevio\*) text eol=lf' "$f" || true)"
  if [ -n "$left" ]; then printf '%s\n' "$left" > "$f"; else rm "$f"; fi
  info "removed: relevio's lines in $f"
done
rmdir .claude/hooks .claude/commands .claude/scripts 2>/dev/null || true
# The session records, the index and its cache live in git's own directory, never in the
# repository's files, so nothing else would ever remove them.
if GITCOMMON="$(git rev-parse --git-common-dir 2>/dev/null)" && [ -d "$GITCOMMON/relevio" ]; then
  rm -rf "$GITCOMMON/relevio"; info "removed: $GITCOMMON/relevio (relevio's local state: session records, index, cache)"
fi

# Legacy: v0.18-0.19 installs shipped a relevio.md at the project root. Remove
# it only when it is provably relevio's (its title line); since v0.20 relevio
# installs no such file, so a non-matching one is the user's and stays.
if [ -f relevio.md ]; then
  if grep -qF 'Session methodology (relevio v' relevio.md; then
    rm relevio.md; info "removed: relevio.md (legacy v0.18-0.19 methodology file)"
  else
    info "unchanged: relevio.md (not relevio's file: its title line does not match)"
  fi
fi

# --- 2. Hook registrations in .claude/settings.json -------------------------
SETTINGS=".claude/settings.json"
if [ -f "$SETTINGS" ]; then
  command -v jq >/dev/null 2>&1 || fail "jq is required to clean $SETTINGS. Install it, or edit the file by hand."
  jq -e . "$SETTINGS" >/dev/null 2>&1 || fail "$SETTINGS is not valid JSON. Clean it by hand: remove the
       PostToolUse entry referencing context-warn.sh, the SessionStart entry
       referencing session-start.sh, the SessionEnd entry referencing
       session-end.sh and the Stop entry referencing turn-end.sh."
  TMP="$(mktemp)"
  # Drop relevio's entries from its events, then prune whatever is left empty
  # so an uninstall does not leave hollow scaffolding behind.
  jq '
    def drop($ev; $needle):
      if .hooks[$ev] then
        .hooks[$ev] = [ .hooks[$ev][]
          | select(((.hooks // []) | map(.command // "") | any(contains($needle))) | not) ]
        | if .hooks[$ev] == [] then del(.hooks[$ev]) else . end
      else . end;
    drop("PostToolUse"; "context-warn.sh")
    | drop("SessionStart"; "session-start.sh")
    | drop("SessionEnd"; "session-end.sh")
    | drop("Stop"; "turn-end.sh")
    | if .hooks == {} then del(.hooks) else . end
  ' "$SETTINGS" > "$TMP"
  if [ "$(cat "$TMP")" = "{}" ]; then
    rm "$SETTINGS" "$TMP"
    info "removed: $SETTINGS (nothing left in it)"
  elif cmp -s "$TMP" "$SETTINGS"; then
    rm "$TMP"
    info "unchanged: $SETTINGS (no relevio hooks registered)"
  else
    mv "$TMP" "$SETTINGS"
    info "updated: $SETTINGS (relevio hooks unregistered, rest preserved)"
  fi
fi
rmdir .claude 2>/dev/null || true

# --- 3. Legacy CLAUDE.md block (installs from v0.17 and earlier) ------------
if [ -f CLAUDE.md ] && grep -qF "$MARK_START" CLAUDE.md; then
  awk -v s="$MARK_START" -v e="$MARK_END" \
    'index($0,s){skip=1} !skip{print} index($0,e){skip=0}' CLAUDE.md > CLAUDE.md.tmp
  # || true: under pipefail, a grep with no surviving lines exits 1 and would
  # kill the script right when CLAUDE.md contains nothing but our old section.
  LEFT="$(grep -v '^[[:space:]]*$' CLAUDE.md.tmp | grep -vx '# Instructions for agents' | wc -l)" || true
  if [ "$LEFT" -eq 0 ]; then
    rm CLAUDE.md CLAUDE.md.tmp
    info "removed: CLAUDE.md (it only contained relevio's old section)"
  else
    mv CLAUDE.md.tmp CLAUDE.md
    info "updated: CLAUDE.md (relevio's old section removed, your content kept)"
  fi
else
  info "unchanged: CLAUDE.md (nothing of relevio's in it)"
fi

# --- 4. Private-mode block in .gitignore -------------------------------------
if [ -f .gitignore ] && grep -qF "$GI_START" .gitignore; then
  awk -v s="$GI_START" -v e="$GI_END" \
    'index($0,s){skip=1} !skip{print} index($0,e){skip=0}' .gitignore > .gitignore.tmp
  if [ -s .gitignore.tmp ]; then
    mv .gitignore.tmp .gitignore
    info "updated: .gitignore (private-mode block removed)"
  else
    rm .gitignore .gitignore.tmp
    info "removed: .gitignore (it only contained the private-mode block)"
  fi
fi

# --- Done --------------------------------------------------------------------
echo
echo "Done. docs/handoff/ was KEPT on purpose: it is your project's history."
echo "Delete it yourself only if you are sure you want to lose it."
# The session archive is the user's, across every project: never removed here.
if [ -d "${RELEVIO_HOME:-$HOME/.relevio}" ]; then
  echo "Kept: ${RELEVIO_HOME:-$HOME/.relevio} (your encrypted conversation archive and its keys, shared by"
  echo "every project). Delete it yourself only if you want it gone."
fi
# The compaction keys are left where they are, deliberately: they may be the
# user's as much as relevio's, and removing them would quietly turn Claude
# Code's automatic compaction back on. Saying so beats a silent leftover.
if [ -f .claude/settings.json ] && jq -e 'has("autoCompactEnabled") or has("precomputeCompactionEnabled") or has("idleCompaction")' .claude/settings.json >/dev/null 2>&1; then
  echo "The compaction settings (autoCompactEnabled, precomputeCompactionEnabled,"
  echo "idleCompaction) in .claude/settings.json were also KEPT: remove them yourself"
  echo "if you want Claude Code to compact conversations on its own again."
fi
