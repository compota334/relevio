#!/usr/bin/env bash
# relevio installer
# Installs the session methodology for Claude Code into the CURRENT directory
# (your project root).
#
# relevio does NOT write to your CLAUDE.md. The methodology reaches the agent
# through two hooks and three slash commands, and nothing else is installed.
# CLAUDE.md is yours: relevio never reads it, never edits it and never depends
# on it. The exceptions are one-time MIGRATIONS: installs from v0.17 and
# earlier kept the methodology inside CLAUDE.md between markers, and v0.18-0.19
# installs shipped a relevio.md at the project root; --update removes both
# leftovers so you are not left running two copies of the rules.
set -euo pipefail

VERSION="0.33.0"
REPO_RAW="https://raw.githubusercontent.com/compota334/relevio/main"
TEMPLATES=(context-warn.sh session-start.sh session-end.sh turn-end.sh handoff.md kickoff.md revisit.md)
# Since v0.22 the library index is generated rather than hand-edited, so the
# commands need the generator next to them. These live in scripts/, not
# templates/: both install channels ship the same copy.
SCRIPTS=(relevio.sh relevio-checksums.txt relevio-index.sh relevio-trace.sh relevio-open.sh relevio-recap.sh relevio-areas.sh relevio-header.sh relevio-migrate.sh relevio-alone.sh relevio-state.sh relevio-welcome.sh relevio-panel.sh relevio-archive.sh)
# What earlier versions installed there and this one does not have.
OLD_SCRIPTS=(relevio-handoffs-lib.sh relevio-archive-remote.sh relevio-archive-stamps.sh relevio-ots-helper.py)
STAMPED=(context-warn.sh session-start.sh session-end.sh turn-end.sh)
# Legacy markers: only ever used to REMOVE the pre-v0.18 block from CLAUDE.md.
MARK_START="<!-- relevio:start -->"
MARK_END="<!-- relevio:end -->"
GI_START="# >>> relevio private mode >>>"
GI_END="# <<< relevio private mode <<<"

usage() {
  cat <<EOF
relevio v${VERSION} installer

Usage (from YOUR project root, which must be a git repository):
  curl -fsSL ${REPO_RAW}/install.sh | bash
  curl -fsSL ${REPO_RAW}/install.sh | bash -s -- --update
  bash /path/to/relevio/install.sh [--update|--force] [--private]

Options:
  --update   Upgrade an existing install to this version: refreshes the hooks
             and the slash commands. This is what you want to move from an
             older relevio to this one. All safety checks stay ON. It also
             removes leftovers from older layouts: the pre-v0.18 block inside
             CLAUDE.md (nothing else in that file is touched) and the
             v0.18-0.19 relevio.md at the project root.
  --force    Everything --update does, PLUS it overrides the safety check that
             stops the install when your CLAUDE.md already describes a session
             methodology of its own. Use only when you know that check is a
             false positive. Neither flag ever touches docs/handoff/.
  --private  Also add .claude/ and docs/handoff/ to .gitignore (solo mode:
             the methodology stays local, out of the repo). Without it, the
             files are left for you to commit (team mode).
  --help     This text.

WHAT BELONGS TO WHOM: the hooks in .claude/hooks/, the slash commands in
.claude/commands/ and the scripts in .claude/scripts/ are relevio's and are
REPLACED whole on --update, so never write your own instructions in them. CLAUDE.md is yours and relevio does not
touch it.

Uninstall:
  curl -fsSL ${REPO_RAW}/uninstall.sh | bash
EOF
}

FORCE=0
UPDATE=0
PRIVATE=0
for arg in "$@"; do
  case "$arg" in
    --force) FORCE=1; UPDATE=1 ;;   # --force is --update plus bypassing the guard
    --update) UPDATE=1 ;;
    --private) PRIVATE=1 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "ERROR: unknown argument: $arg (see --help)" >&2; exit 1 ;;
  esac
done

fail() { echo "ERROR: $*" >&2; exit 1; }
info() { echo "  $*"; }

echo "relevio v${VERSION} installer"
echo "Target project: $(pwd)"
echo

# --- Preconditions (fail loud, never install half-broken) -------------------
command -v jq >/dev/null 2>&1 || fail "jq is required (the hooks parse their input with it).
       Install it first: sudo apt install jq   |   brew install jq"
git rev-parse --is-inside-work-tree >/dev/null 2>&1 || fail "this directory is not a git repository.
       The methodology relies on commits, pushes and handoff history.
       cd into your project, or run 'git init' first."

# relevio no longer writes into CLAUDE.md, so it can no longer overwrite what
# you wrote there. But a CLAUDE.md that already defines a session methodology
# BY HAND still collides with the one relevio injects at session start: the
# agent ends up with two cycles and two handoff schemes and cannot tell which
# wins. Nothing is destroyed in that scenario, yet the agent is left
# incoherent, which is worse than not installing. Detect it before writing
# anything, and let the human resolve it.
# A CLAUDE.md that names relevio, or a project where relevio is already
# installed, is describing relevio's own cycle, not a second one: blocking it
# would block every update of a project that writes about relevio.
if [ "$FORCE" -ne 1 ] && [ -f CLAUDE.md ] && ! grep -qF "$MARK_START" CLAUDE.md \
   && ! grep -qi 'relevio' CLAUDE.md && ! grep -qs '^# relevio v' .claude/hooks/session-start.sh \
   && grep -qEi 'docs/handoff|/kickoff|/handoff' CLAUDE.md; then
  fail "CLAUDE.md already describes a session/handoff methodology of its own.
       relevio would inject a SECOND one at every session start, leaving your
       agent with two conflicting cycles and no way to tell which one wins.
       Nothing has been installed.

       Pick one:

       (a) KEEP YOURS as the source of truth: do not install relevio's
           methodology at all. If you only want the context-window hook, copy
           it yourself and register it:
             mkdir -p .claude/hooks
             cp <relevio>/templates/context-warn.sh .claude/hooks/
           then add it as a PostToolUse hook in .claude/settings.json. Port
           relevio's newer ideas into your own text by hand.

       (b) REPLACE yours with relevio's: delete the session methodology from
           CLAUDE.md, then re-run. relevio's rules live in its own hooks and
           slash commands, and from then on --update refreshes those alone
           while CLAUDE.md stays entirely yours.

       (c) FALSE POSITIVE (your CLAUDE.md mentions handoffs for unrelated
           reasons): re-run with --force to install anyway."
fi

# --- Locate templates: local clone, or fetch from GitHub --------------------
SRC="${BASH_SOURCE[0]:-}"
if [ -n "$SRC" ] && [ -f "$(dirname "$SRC")/templates/context-warn.sh" ]; then
  TPL="$(cd "$(dirname "$SRC")/templates" && pwd)"
  [ "$(dirname "$TPL")" = "$(pwd)" ] && fail "you are running the installer inside the relevio repo itself.
       cd into YOUR project first, then run: bash $(pwd)/install.sh"
  # Since v0.22 the installer also ships scripts/. Check it before using it:
  # without this the run dies on a bare 'cd: No such file or directory' from
  # somewhere in the middle of the file, with nothing naming relevio or the
  # actual problem.
  [ -d "$(dirname "$SRC")/scripts" ] || fail "this installer is v${VERSION}, which installs the handoff scripts, but there is no scripts/ directory next to it:
         $(cd "$(dirname "$SRC")" && pwd)
       Installer and payload come from different versions, so nothing was
       installed. Re-download a matching set (install.sh + templates/ +
       scripts/), or install from a full clone of the relevio repo."
  SCR="$(cd "$(dirname "$SRC")/scripts" && pwd)"
  info "using local templates: $TPL"
else
  command -v curl >/dev/null 2>&1 || fail "curl is required for the remote install."
  TPL="$(mktemp -d)"
  trap 'rm -rf "$TPL"' EXIT
  for f in "${TEMPLATES[@]}"; do
    curl -fsSL "$REPO_RAW/templates/$f" -o "$TPL/$f" \
      || fail "could not download $f from $REPO_RAW"
  done
  SCR="$TPL/scripts"
  mkdir -p "$SCR"
  for f in "${SCRIPTS[@]}"; do
    curl -fsSL "$REPO_RAW/scripts/$f" -o "$SCR/$f" \
      || fail "could not download $f from $REPO_RAW"
  done
  info "downloaded templates from GitHub"
fi

# The installed artifacts carry a version stamp so anyone can tell, offline and
# at a glance, which relevio a repo is running (a repo silently four versions
# behind is how a stale model table ends up lying about the context window).
# The stamps are the only copy the user ever sees, so a stamp that disagrees
# with this installer is a packaging bug: fail loud instead of stamping a lie.
for stamped in "${STAMPED[@]}"; do
  grep -qF "relevio v${VERSION}" "$TPL/$stamped" \
    || fail "template $stamped is not stamped 'relevio v${VERSION}'.
       This installer and its templates come from different versions, so the
       version recorded in your project would be wrong. Nothing was installed.
       Re-download a matching pair (installer + templates) and try again."
done

# The VERSION file at the repo root is what installed projects query to find out
# whether they are behind ("is there a newer relevio?"). If it disagreed with
# this installer it would tell every project the wrong answer, so it is checked
# with the same suspicion as the stamps. Only present in a local clone.
if [ -f "$(dirname "$TPL")/VERSION" ]; then
  published="$(tr -d '[:space:]' < "$(dirname "$TPL")/VERSION")"
  [ "$published" = "$VERSION" ] \
    || fail "the VERSION file says '$published' but this installer is v${VERSION}.
       VERSION is what other projects read to decide whether they are out of
       date, so a wrong value there misinforms every install. Nothing was
       installed. Make them match, then re-run."
fi
echo

# --- Helper: copy a template, refusing to clobber local edits ---------------
install_file() {
  local src="$1" dest="$2" mode="$3"
  if [ -f "$dest" ] && cmp -s "$src" "$dest"; then
    info "unchanged: $dest"
    return 0
  fi
  if [ -f "$dest" ] && [ "$UPDATE" -ne 1 ]; then
    fail "$dest already exists and differs from the template.
       Re-run with --update to refresh it to this version (any local edits you
       made to THIS file will be lost; your CLAUDE.md is not affected)."
  fi
  cp "$src" "$dest"
  chmod "$mode" "$dest"
  info "installed: $dest"
}

# --- 1. The hooks and slash commands ----------------------------------------
mkdir -p .claude/hooks .claude/commands
install_file "$TPL/context-warn.sh" .claude/hooks/context-warn.sh 755
install_file "$TPL/session-start.sh" .claude/hooks/session-start.sh 755
install_file "$TPL/session-end.sh" .claude/hooks/session-end.sh 755
install_file "$TPL/turn-end.sh" .claude/hooks/turn-end.sh 755
install_file "$TPL/handoff.md" .claude/commands/handoff.md 644
install_file "$TPL/kickoff.md" .claude/commands/kickoff.md 644
install_file "$TPL/revisit.md" .claude/commands/revisit.md 644
mkdir -p .claude/scripts
for f in "${SCRIPTS[@]}"; do
  mode=755; [ "$f" != relevio-checksums.txt ] || mode=644
  install_file "$SCR/$f" ".claude/scripts/$f" "$mode"
done
for f in "${OLD_SCRIPTS[@]}"; do
  [ -f ".claude/scripts/$f" ] || continue
  rm ".claude/scripts/$f"
  info "removed: .claude/scripts/$f (the relevio program does its work now)"
done
# Git for Windows often rewrites line endings on checkout, and bash cannot run the
# result: a teammate who cloned the project there would have relevio off in
# silence. Lines are added, never replaced: the file may be the user's.
for rule in "hooks/.gitattributes context-warn.sh session-start.sh session-end.sh turn-end.sh" "scripts/.gitattributes relevio*"; do
  attributes=".claude/${rule%% *}"
  set -f; for f in ${rule#* }; do
    grep -qxF "$f text eol=lf" "$attributes" 2>/dev/null && continue
    # A last line with no line break would swallow the first one added.
    [ ! -s "$attributes" ] || [ -z "$(tail -c 1 "$attributes")" ] || echo >> "$attributes"
    echo "$f text eol=lf" >> "$attributes"
    info "installed: $attributes: $f"
  done; set +f
done

# --- 2. Register the hooks in .claude/settings.json (merge, don't clobber) ---
# PostToolUse/context-warn.sh keeps the agent aware of its context window;
# SessionStart/session-start.sh delivers the session cycle at session start
# (without it the agent never learns the cycle exists); SessionEnd/
# session-end.sh archives each session as it closes, once the archive is set up;
# Stop/turn-end.sh keeps a session that works alone from going quiet.
SETTINGS=".claude/settings.json"
register_hook() {
  local event="$1" script="$2"
  local entry
  entry=$(jq -nc --arg cmd "\"\$CLAUDE_PROJECT_DIR\"/.claude/hooks/$script" \
    '{"matcher":"*","hooks":[{"type":"command","command":$cmd}]}')
  if [ ! -f "$SETTINGS" ]; then
    jq -n --arg ev "$event" --argjson e "$entry" '{"hooks":{($ev):[$e]}}' > "$SETTINGS"
    info "installed: $SETTINGS ($event registered)"
    return 0
  fi
  jq -e . "$SETTINGS" >/dev/null 2>&1 || fail "$SETTINGS exists but is not valid JSON. Fix it, then re-run."
  if jq -e --arg ev "$event" --arg s "$script" \
       '.hooks[$ev][]?.hooks[]?.command // empty | select(contains($s))' \
       "$SETTINGS" >/dev/null 2>&1; then
    info "unchanged: $SETTINGS ($event already registered)"
    return 0
  fi
  local tmp; tmp="$(mktemp)"
  jq --arg ev "$event" --argjson e "$entry" \
     '.hooks[$ev] = ((.hooks[$ev] // []) + [$e])' "$SETTINGS" > "$tmp"
  mv "$tmp" "$SETTINGS"
  info "updated: $SETTINGS ($event registered, existing settings preserved)"
}
register_hook PostToolUse context-warn.sh
register_hook SessionStart session-start.sh
register_hook SessionEnd session-end.sh
register_hook Stop turn-end.sh

# Claude Code runs three compaction paths on its own, all on by default:
# autoCompactEnabled (compact when the window fills), precomputeCompactionEnabled
# (precompute that summary in the background) and idleCompaction (compact a
# conversation left idle for about an hour, from v2.1.290). Each destroys the
# full, reopenable conversation relevio exists to keep, so the project turns
# all three off. Manual /compact stays available: it is the user's own act.
# Project scope on purpose: it is the file this installer already owns, it
# reaches every teammate who clones the repository in team mode, and it leaves
# the user's other projects alone. It is written whatever Claude Code version
# is installed: older versions ignore a key they do not know, and leaving it
# out would let a later update start compacting with no warning. An existing
# true is switched too: installing relevio in a project IS the decision not to
# have its conversations compacted, and the two cannot both hold. The
# installer says so when it does it.
ensure_compaction_off() {
  local todo k was tmp
  # One "key<TAB>previous value" line per key not already false: one read, then
  # at most one write for all of them.
  todo="$(jq -r '["autoCompactEnabled", "precomputeCompactionEnabled", "idleCompaction"][] as $k
    | select(.[$k] != false)
    | "\($k)\t\(if has($k) then (.[$k] | tojson) else "absent" end)"' "$SETTINGS")"
  if [ -z "$todo" ]; then
    info "unchanged: $SETTINGS (automatic compaction already off)"
    return 0
  fi
  tmp="$(mktemp)"
  printf '%s\n' "$todo" | cut -f1 \
    | jq -Rn --slurpfile doc "$SETTINGS" 'reduce inputs as $k ($doc[0]; .[$k] = false)' > "$tmp"
  mv "$tmp" "$SETTINGS"
  while IFS="$(printf '\t')" read -r k was; do
    if [ "$was" = absent ]; then
      info "updated: $SETTINGS ($k: false, so Claude Code does not compact this project's conversations on its own)"
    else
      info "updated: $SETTINGS ($k was $was, now false: relevio keeps
        conversations whole, and compaction would summarize them away)"
    fi
  done <<EOF
$todo
EOF
}
ensure_compaction_off

# --- 3. Migration: drop the pre-v0.18 block from CLAUDE.md ------------------
# Up to v0.17 the methodology lived inside CLAUDE.md between markers. Leaving
# that block behind would mean two copies of the rules in context, one of them
# frozen at whatever version it was installed at. It is removed rather than
# refreshed, because from now on CLAUDE.md belongs to the user alone.
#
# Balanced markers are a precondition, not an assumption: with a missing or
# duplicated marker there is no way to tell where the old block ends, and
# cutting blind would swallow whatever follows. Check first and refuse.
if [ -f CLAUDE.md ] && grep -qF "$MARK_START" CLAUDE.md; then
  if [ "$UPDATE" -eq 1 ]; then
    n_start=$(grep -cF "$MARK_START" CLAUDE.md || true)
    n_end=$(grep -cF "$MARK_END" CLAUDE.md || true)
    if [ "$n_start" -ne 1 ] || [ "$n_end" -ne 1 ]; then
      fail "CLAUDE.md contains $n_start relevio start marker(s) and $n_end end
       marker(s). Exactly one balanced pair is needed to know where the old
       block ends; with anything else, cutting it could delete your text.
       Nothing was changed in CLAUDE.md. Remove the leftover block by hand
       (everything from $MARK_START to $MARK_END), then re-run."
    fi
    l_start=$(grep -nF "$MARK_START" CLAUDE.md | cut -d: -f1)
    l_end=$(grep -nF "$MARK_END" CLAUDE.md | cut -d: -f1)
    if [ "$l_start" -ge "$l_end" ]; then
      fail "in CLAUDE.md the relevio end marker (line $l_end) comes before the
       start marker (line $l_start). Nothing was changed in CLAUDE.md. Fix the
       order by hand, then re-run."
    fi
    awk -v s="$MARK_START" -v e="$MARK_END" \
      'index($0,s){skip=1} !skip{print} index($0,e){skip=0}' CLAUDE.md > CLAUDE.md.tmp
    # If nothing but relevio's own scaffolding is left, the file IS relevio's
    # leftover (the installer created it in the first place) and an empty
    # "Instructions for agents" heading with no instructions under it would be
    # a lie. Anything the user wrote survives this test and keeps the file.
    # || true: under pipefail a grep matching no lines exits 1.
    LEFT="$(grep -v '^[[:space:]]*$' CLAUDE.md.tmp | grep -vx '# Instructions for agents' | wc -l)" || true
    if [ "$LEFT" -eq 0 ]; then
      rm CLAUDE.md CLAUDE.md.tmp
      info "removed: CLAUDE.md (it held nothing but relevio's old block; the
        methodology now lives in relevio's hooks and slash commands, and
        CLAUDE.md is yours to create if and when you want project instructions
        of your own)"
    else
      # The cut can leave a blank line where the block used to be. It is left
      # alone: those lines are now OUTSIDE anything relevio owns, and tidying
      # them would mean editing the user's file for cosmetics. This cannot
      # accumulate either, since the markers are gone after this single pass.
      mv CLAUDE.md.tmp CLAUDE.md
      info "updated: CLAUDE.md (relevio's old block removed; everything you
        wrote is untouched, and relevio will not write here again)"
    fi
  else
    info "NOTE: CLAUDE.md still holds relevio's pre-v0.18 block. Re-run with
        --update to remove it; until then the agent sees the rules twice."
  fi
fi

# --- 3b. Migration: drop the v0.18-0.19 relevio.md --------------------------
# Between v0.18 and v0.19 the methodology shipped as a relevio.md at the
# project root, injected at session start. Since v0.20 the hooks carry their
# messages themselves and no methodology file is installed; a leftover
# relevio.md would only mislead (an agent that reads it receives a second,
# stale set of rules, thresholds included). It is removed only when it is
# provably relevio's own file (its title line); a user file that happens to
# share the name is left alone, loudly.
if [ -f relevio.md ]; then
  if grep -qF 'Session methodology (relevio v' relevio.md; then
    if [ "$UPDATE" -eq 1 ]; then
      rm relevio.md
      info "removed: relevio.md (obsolete since v0.20: the hooks now carry the
        methodology themselves, so no file at the project root is needed)"
    else
      info "NOTE: relevio.md is from an older relevio (v0.18-0.19) and is now
        obsolete. Re-run with --update to remove it."
    fi
  else
    info "NOTE: a relevio.md exists at the project root but it is NOT relevio's
        file (its title line does not match), so it was left alone. Since
        v0.20 relevio installs no such file; if it is yours, consider renaming
        it so nobody mistakes it for relevio's."
  fi
fi

# --- 4. Handoff folder --------------------------------------------------------
mkdir -p docs/handoff
touch docs/handoff/.gitkeep

# Since v0.22 the index is generated from the handoff headers instead of being
# appended to by hand. Ask the generator itself whether this project's
# handoffs can be indexed, rather than guessing from the wording of the old
# template: the thing that actually needs converting is the handoff HEADERS,
# and this is the very check whose failure the note tells the user to fix, so
# the two cannot disagree. It reports the generator's own first line, because
# a stale header is the usual cause but not the only one. A diagnosis must
# never abort an install, and the installer never runs the conversion itself:
# rewriting a project's handoff history is the user's decision, not a side
# effect of an upgrade.
# Only when there is something to index. A brand new project has no handoffs,
# and telling it that its history needs converting would be a lie told at the
# worst possible moment.
if ls docs/handoff/[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]_*.md >/dev/null 2>&1 \
   && ! why="$(bash .claude/scripts/relevio-index.sh --stdout 2>&1 >/dev/null)"; then
  # The reason is quoted rather than assumed: a stale header is the common
  # cause, but so is a repo with no origin/main yet, and the two need
  # different fixes.
  info "NOTE: this project's handoffs cannot be indexed yet. The generator says:
          $(printf '%s' "$why" | head -1)
        If that line names a handoff file and a field, its header was written
        by relevio v0.21 or older. Convert this project once, from its root:
          bash .claude/scripts/relevio-migrate.sh   # updates the handoff headers
          bash .claude/scripts/relevio-index.sh     # rebuilds the index
        Review the diff and commit it. Handoffs that live on other branches
        are migrated by running the same pair on each of those branches.
        If it names a ref instead, fetch or set RELEVIO_MAIN as it says."
fi

# --- 5. Private mode (optional): keep the methodology out of the repo -------
# CLAUDE.md is deliberately NOT listed: it is yours, and whether it belongs in
# the repo is your call, not relevio's.
if [ "$PRIVATE" -eq 1 ]; then
  if [ -f .gitignore ] && grep -qF "$GI_START" .gitignore; then
    info "unchanged: .gitignore (private-mode block already present)"
  else
    { [ -f .gitignore ] && [ -s .gitignore ] && echo; cat <<EOF
$GI_START
.claude/
docs/handoff/
$GI_END
EOF
    } >> .gitignore
    info "updated: .gitignore (private mode: .claude/ and docs/handoff/ ignored)"
  fi
  TRACKED="$(git ls-files .claude docs/handoff 2>/dev/null | head -1 || true)"
  [ -n "$TRACKED" ] && info "NOTE: some of these files are already tracked by git; .gitignore does
        not untrack them. To untrack (keeping them on disk):
        git rm -r --cached .claude docs/handoff"
fi

# --- Done -------------------------------------------------------------------
cat <<'EOF'

Done. Next steps:

  1. Open a NEW session in this project and say hello: relevio introduces
     itself in the chat, with what is on and what to say to turn on the rest.
     (Its hooks load when a session starts, so an open one does not have it.)
  2. Per dev, once:
       - claude update            (old versions do not support the hooks)
       - /statusline              (see your own context % as the human)
       - window auto-detected per model (1M current, 200k Haiku) for the
         percentage; an unrecognized model gets a raw token count every 100k
         instead. Force percentage with "env": {"CLAUDE_CONTEXT_LIMIT": "..."}
       - custom warning thresholds? "CLAUDE_CONTEXT_WARN": "60,75"
  3. Team mode (default): commit .claude/settings.json, .claude/commands/,
     .claude/hooks/, .claude/scripts/ and docs/handoff/ so every dev's agent
     follows the same rules and shares the session history. Solo/private mode: re-run with
     --private to gitignore all of it instead.
  4. The hooks, slash commands and scripts are relevio's files and --update
     replaces them whole: put your own project instructions in CLAUDE.md, which relevio
     never touches. What relevio says to the agent, and when:
     https://github.com/compota334/relevio/blob/main/docs/reference.md
  5. To keep an encrypted copy of every conversation (outside the repository,
     so Claude Code's own cleanup cannot lose them), run once, in your own
     terminal, never through the agent:
       bash .claude/scripts/relevio-archive.sh setup
     On Windows run it with 'status' instead: it prints the setup command for
     PowerShell, which is where a key can be typed.

Daily cycle: start every session with /kickoff, close it with /handoff when
you decide the session ends (the context hook tells the agent when the window
needs it). The first session has no handoff yet: just start working.
EOF
