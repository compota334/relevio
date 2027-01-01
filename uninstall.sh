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
#   bash /path/to/relevio/uninstall.sh [--restore-settings|--keep-settings]
#
# What relevio changed in Claude Code's settings, after you said yes, counts for
# all your projects: with no option you are asked in the terminal, and where nobody
# can be asked nothing is removed until one of the two is given.
#   --restore-settings  put back what was there before
#   --keep-settings     leave them as they are
set -euo pipefail

MARK_START="<!-- relevio:start -->"
MARK_END="<!-- relevio:end -->"
GI_START="# >>> relevio private mode >>>"
GI_END="# <<< relevio private mode <<<"

fail() { echo "ERROR: $*" >&2; exit 1; }
info() { echo "  $*"; }

SETTINGS_TOO=""
for arg in "$@"; do
  case "$arg" in
    --restore-settings) SETTINGS_TOO=restore ;;
    --keep-settings) SETTINGS_TOO=keep ;;
    *) fail "unknown argument: $arg (--restore-settings or --keep-settings)" ;;
  esac
done

echo "relevio uninstaller"
echo "Target project: $(pwd)"
echo

# --- 0. Claude Code's settings, while the program that can restore them is here ---
ASKER=.claude/scripts/relevio-settings.sh
CHANGED=""
if [ -f "$ASKER" ] && [ "$SETTINGS_TOO" != keep ]; then
  CHANGED="$(bash "$ASKER" changed 2>&1)" || fail "relevio could not look at what it changed in Claude Code's settings:
$CHANGED
       Nothing was removed. To go on and leave them as they are: --keep-settings"
  if [ -n "$CHANGED" ]; then
    echo "relevio changed this in Claude Code's settings, and it counts for all your projects:"
    printf '%s\n' "$CHANGED" | sed 's/^/  /'
    echo "Put back, Claude Code deletes old conversations again (30 days, unless you had another"
    echo "number) and summarizes long ones. Copy ~/.claude/projects first if you want to keep them."
    if [ -z "$SETTINGS_TOO" ]; then
      # Under "curl | bash" the standard input is this script, so the answer comes
      # from the terminal itself.
      if [ -t 1 ] && { : < /dev/tty; } 2>/dev/null; then
        printf 'Put back what was there before? [y/n] '
        read -r reply < /dev/tty || reply=""
        case "$reply" in
          [Yy]*) SETTINGS_TOO=restore ;;
          [Nn]*) SETTINGS_TOO=keep ;;
          *) fail "that is neither yes nor no. Nothing was removed." ;;
        esac
      else
        fail "nobody can be asked here. Nothing was removed. Run it again with --restore-settings
       to put back what was there before, or with --keep-settings to leave it."
      fi
    fi
  fi
  if [ -n "$CHANGED" ] && [ "$SETTINGS_TOO" = restore ]; then
    bash "$ASKER" restore || fail "the settings were not put back. Nothing was removed."
  fi
elif [ "$SETTINGS_TOO" = restore ]; then
  fail "this project has no $ASKER: relevio 0.33 and older cannot put the settings
       back. Nothing was removed. Update first (install.sh --update), then uninstall."
fi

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
# The program is a download, shared by every project of this computer: one that
# still uses relevio gets it again by itself.
CACHE="${XDG_CACHE_HOME:-$HOME/.cache}/relevio"
if [ -d "$CACHE" ]; then
  if rm -rf "$CACHE" 2>/dev/null; then
    echo "Removed: $CACHE (relevio's downloaded program and its session marks). A project"
    echo "that still uses relevio downloads the program again."
  else
    echo "NOT removed: $CACHE, because something is using it. Close Claude Code and delete it."
  fi
fi
CONFIG="${CLAUDE_CONFIG_DIR:-$HOME/.claude}"
if [ -f "$CONFIG/relevio.json" ]; then
  echo "Kept: $CONFIG/relevio.json (your answers about Claude Code's settings, shared by every"
  echo "project). Delete it once no project of yours uses relevio."
fi
# What is still set is said and not taken away in silence: that would turn Claude
# Code's deletion and its summaries back on.
for f in .claude/settings.json "$CONFIG/settings.json"; do
  [ "$SETTINGS_TOO" != restore ] || break
  [ -f "$f" ] || continue
  left="$(jq -r '. as $o | ["cleanupPeriodDays", "autoCompactEnabled", "precomputeCompactionEnabled", "idleCompaction"]
    | map(select(. as $k | $o | has($k))) | join(", ")' "$f" 2>/dev/null)" || continue
  [ -z "$left" ] || echo "Still set in $f: $left. Delete those lines for Claude Code's own values."
done
