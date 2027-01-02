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

# The file that this is, or nothing when it comes through a pipe. Inside a function bash
# gives a name there in both cases, and the folder of that name would be the project's.
SELF="${BASH_SOURCE[0]:-}"
# Read whole before anything runs: through a pipe, a download that is cut would run half.
main() {
# A project can name a program of its own there, and git would run it.
git() { command git -c core.fsmonitor=false "$@"; }

VERSION="0.35.0"
REPO_RAW="https://raw.githubusercontent.com/compota334/relevio/main"
TEMPLATES=(context-warn.sh session-start.sh session-end.sh turn-end.sh handoff.md kickoff.md revisit.md)
# Since v0.22 the library index is generated rather than hand-edited, so the
# commands need the generator next to them. These live in scripts/, not
# templates/: both install channels ship the same copy.
SCRIPTS=(relevio.sh relevio-checksums.txt relevio-index.sh relevio-trace.sh relevio-open.sh relevio-recap.sh relevio-areas.sh relevio-header.sh relevio-migrate.sh relevio-alone.sh relevio-state.sh relevio-welcome.sh relevio-settings.sh relevio-panel.sh relevio-archive.sh)
# What earlier versions installed there and this one does not have.
OLD_SCRIPTS=(relevio-handoffs-lib.sh relevio-archive-remote.sh relevio-archive-stamps.sh relevio-ots-helper.py)
HOOKS=("PostToolUse context-warn.sh" "SessionStart session-start.sh" "SessionEnd session-end.sh" "Stop turn-end.sh")
STAMPED=("${HOOKS[@]#* }")
# Legacy markers, as grep -E reads them: only ever used to REMOVE the pre-v0.18 block from CLAUDE.md.
MARK_START="[[:space:]]*<!-- (relevio|claude-baton):start -->[[:space:]]*"
MARK_END="[[:space:]]*<!-- (relevio|claude-baton):end -->[[:space:]]*"
# What is written; GI_MARK is what is looked for.
GI_START="# >>> relevio private mode >>>"
GI_END="# <<< relevio private mode <<<"
GI_MARK="# >>> (relevio|claude-baton) private mode >>>"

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
REPLACED whole on --update, so never write your own instructions in them. A file
of your own with the name of one of them stops the install instead. CLAUDE.md is yours and relevio does not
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
# A link is usually a dotfiles manager's, and its file is not in this project; one that
# leads to a pipe would never finish reading.
not_ordinary() { [ -L "$1" ] || { [ -e "$1" ] && [ ! -f "$1" ]; }; }
# The same function is in install.sh and uninstall.sh, which are downloaded alone. Every
# version ever released opens its files with one of these lines.
carries_relevio() {
  case "$1" in
    *.md) LC_ALL=C grep -qE '^(This command runs when the USER asks for it, or when a relevio message told|Write a handoff for the next agent, following the (relevio handoff|"Sessions and handoffs")|Open this session following the (relevio cycle|"Sessions and handoffs" convention)|Find an old session in the library and give back the exact command to reopen)' "$1" ;;
    *) LC_ALL=C grep -qE '^(# relevio( v|: | archive: )|# claude-baton: |"""relevio: |[0-9a-f]{64}  relevio-)' <<<"$(head -n 3 "$1" | LC_ALL=C tr -d '\000')" ;;
  esac
}
# Without the \r that a Windows checkout adds.
sum_of() {
  local sum; sum="$(LC_ALL=C tr -d '\r' < "$1" | if command -v sha256sum >/dev/null 2>&1; then sha256sum; else shasum -a 256; fi)" || return 1
  echo "${sum%% *}"
}
# The numbers of the lines that are exactly $2, whatever their line ending. Files of the
# user are cut and joined with head and tail, which keep every byte on every system.
lines_of() { LC_ALL=C tr -d '\r\000' < "$1" | LC_ALL=C grep -nxE -- "$2" | cut -d: -f1 || true; }
# A repository can commit a folder that is a link, and then its files are somewhere else.
behind_link() {
  local dir="$1"
  while case "$dir" in */*) ;; *) return 1 ;; esac; do
    dir="${dir%/*}"; [ ! -L "$dir" ] || return 0
  done
}
# One rule for every file that is about to be written: it is an ordinary one, in its own
# place, that can be written. What is not goes to BLOCKED, which stops everything while
# nothing has changed yet.
BLOCKED=""
must_write() {
  local dir="$1" why=""
  while [ ! -e "$dir" ] || [ "$dir" = "$1" ]; do
    case "$dir" in */*) dir="${dir%/*}" ;; *) dir=.; break ;; esac
  done
  if not_ordinary "$1"; then why="it is a link, or not an ordinary file"
  elif behind_link "$1"; then why="one of its folders is a link"
  elif [ -e "$1" ] && [ ! -w "$1" ]; then why="it is read-only"
  elif [ ! -w "$dir" ]; then why="its folder is read-only"; fi
  [ -z "$why" ] || BLOCKED="$BLOCKED
         $1 ($why)"
}
# jq with its text as it is written. Git Bash on Windows takes what looks like a path in an
# argument, as the /.claude/hooks/ of a hook's command, for one of its own, and puts
# "C:/Program Files/Git" before it. The file comes by the input: its name is not translated then.
jq_text() { MSYS2_ARG_CONV_EXCL='*' jq "$@"; }
# One JSON object and nothing else: with a comment in it, jq cannot read the file.
json_object() { [ -f "$1" ] && jq -es 'length == 1 and (.[0] | type == "object")' "$1" >/dev/null 2>&1; }
# Puts the content of $2 in $1, whole or not at all. A file that was there keeps its mode.
replace_file() {
  local beside; beside="$(mktemp "$1.relevio-tmp-XXXXXX")" && { if [ -e "$1" ]; then cp -p "$1" "$beside"; else chmod 644 "$beside"; fi; } \
    && cat "$2" > "$beside" && mv -f "$beside" "$1" || { rm -f "$beside"; fail "could not write $1"; }
  rm -f "$2"
}
# Takes the lines $2 to $3 out of a file, and leaves every other byte.
drop_lines() {
  local new; new="$(mktemp)"
  { [ "$2" -eq 1 ] || head -n "$(($2 - 1))" "$1"; tail -n "+$(($3 + 1))" "$1"; } > "$new"
  replace_file "$1" "$new"
}
# A kill can leave the copies that are written beside a file before they take its place.
drop_leftovers() {
  local f
  for f in .claude/*.relevio-tmp-?????? .gitignore.relevio-tmp-?????? CLAUDE.md.relevio-tmp-?????? \
           .claude/hooks/*.relevio-tmp-?????? .claude/commands/*.relevio-tmp-?????? .claude/scripts/*.relevio-tmp-??????; do
    if [ -f "$f" ] && [ ! -L "$f" ]; then rm -f "$f"; fi
  done
}
# Before something that may have the user's words in it goes: a copy where git does not see it.
save_copy() {
  local dir copy; dir="$(git rev-parse --git-common-dir 2>/dev/null)" || dir=.
  copy="$(mktemp "$dir/$1.before-relevio.XXXXXX")" && cp "$1" "$copy" || fail "could not save a copy of $1, so it was left as it is"
  info "saved: $copy ($1 as it was, in case you had written something in it)"
}
# ours: a command that is only a hook of relevio, in the ways that people write it. names:
# one that runs it in any other way (up to 0.33, on Windows, a folder of Git's went in the
# middle, and the hook never ran: that one is relevio's too), which only its author can take apart. One of somebody
# else's can have the same file name in another folder.
HOOK_JQ='def file($script): "\\.claude/hooks/" + ($script | gsub("\\."; "\\."));
  def text: .command // "" | tostring;
  def ours($script): text | test("^((ba)?sh )?\"?(\\$\\{?CLAUDE_PROJECT_DIR\\}?\"?([A-Za-z]:/[^\"]*)?/|\\./)?" + file($script) + "\"?$");
  def names($script): text | test("CLAUDE_PROJECT_DIR[^/]*/" + file($script) + "($|[^A-Za-z0-9._-])")
    or contains($ENV.PWD + "/.claude/hooks/" + $script) or test("(^|[ \"\u0027])(\\./)?" + file($script) + "($|[^A-Za-z0-9._-])");'
# A settings file with nothing in it is what Claude Code takes for no settings.
blank() { [ -f "$1" ] && ! grep -q '[^[:space:]]' "$1"; }
# What --private hides is also in the clone's own list, which counts on every branch: one
# without these lines in its .gitignore would show private handoffs. From the top folder.
EXCLUDE="$(git rev-parse --git-path info/exclude 2>/dev/null || true)"
# It is in git's own folder, which no repository can commit, and its path can be a whole one:
# the folders above it are the user's, and may well be links.
must_write_exclude() {
  if not_ordinary "$EXCLUDE" || { [ -e "$EXCLUDE" ] && [ ! -w "$EXCLUDE" ]; }; then BLOCKED="$BLOCKED
         $EXCLUDE (it is a link, or not an ordinary file, or it is read-only)"; fi
}
excluded() { # usage: excluded <folder>: its line
  printf '/%s%s\n' "$(git rev-parse --show-prefix 2>/dev/null | sed 's/[][\\*?]/\\&/g')" "$1"
}
# The block that v0.17 and older (v0.3 and older under another name) kept in CLAUDE.md:
# its first and last line in FROM and TO, or FROM empty. Without one whole pair of markers
# nobody can tell where it ends, and a guess would delete the user's text.
find_old_block() {
  FROM="" TO=""
  [ -f CLAUDE.md ] || return 0
  FROM="$(lines_of CLAUDE.md "$MARK_START")"; TO="$(lines_of CLAUDE.md "$MARK_END")"
  [ -n "$FROM" ] || return 0
  case "$FROM:$TO" in
    *[!0-9:]*|*:) ;;
    *) [ "$FROM" -ge "$TO" ] || return 0 ;;
  esac
  fail "CLAUDE.md has relevio's old block, without one start marker and then one end marker, so
       relevio cannot tell where the block ends and your text begins. Nothing was changed.
       Take the block out by hand (from <!-- relevio:start --> to <!-- relevio:end -->, which
       may be missing), then run this again."
}
# Cuts it, and deletes the file when that leaves nothing that somebody wrote.
cut_old_block() {
  save_copy CLAUDE.md
  drop_lines CLAUDE.md "$FROM" "$TO"
  if [ -n "$(LC_ALL=C tr -d '\r' < CLAUDE.md | LC_ALL=C grep -av '^[[:space:]]*$' | LC_ALL=C grep -avx '# Instructions for agents' || true)" ]; then
    info "updated: CLAUDE.md (relevio's old block removed; everything you wrote is untouched)"
  else
    rm CLAUDE.md; info "removed: CLAUDE.md (it held nothing but relevio's old block)"
  fi
}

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
if [ "$FORCE" -ne 1 ] && [ -f CLAUDE.md ] && [ -z "$(lines_of CLAUDE.md "$MARK_START")" ] \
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
SRC="$SELF"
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

# --- What is already there, looked at whole before the first change ---------
INSTALLED=.claude/scripts/relevio-installed.txt   # what the uninstaller deletes by
each_file() { # usage: each_file <function>, called with the source, the destination and the mode
  local f
  for f in "${STAMPED[@]}"; do "$1" "$TPL/$f" ".claude/hooks/$f" 755; done
  for f in handoff.md kickoff.md revisit.md; do "$1" "$TPL/$f" ".claude/commands/$f" 644; done
  for f in "${SCRIPTS[@]}"; do
    if [ "$f" = relevio-checksums.txt ]; then "$1" "$SCR/$f" ".claude/scripts/$f" 644
    else "$1" "$SCR/$f" ".claude/scripts/$f" 755; fi
  done
}
FOREIGN="" OLDER=""
look_at() {
  if [ -f "$2" ] && [ ! -L "$2" ]; then
    if cmp -s "$1" "$2"; then return 0
    elif carries_relevio "$2"; then OLDER="$OLDER
         $2"
    else FOREIGN="$FOREIGN
         $2"; fi
  fi
  must_write "$2"
}
each_file look_at
must_write "$INSTALLED"
if [ -f "$INSTALLED" ] && ! carries_relevio "$INSTALLED"; then FOREIGN="$FOREIGN
         $INSTALLED"; fi
[ -z "$FOREIGN" ] || fail "relevio installs files with these names, and the ones here are not relevio's:$FOREIGN
       Nothing was installed or changed. Rename or move them (and the lines of
       .claude/settings.json that name them), then run this again. No option
       overwrites them."
[ -z "$OLDER" ] || [ "$UPDATE" -eq 1 ] || fail "these files of relevio are already here, and differ from this version's:$OLDER
       Nothing was installed or changed. Re-run with --update to refresh them
       (any edits you made to THESE files will be lost; your CLAUDE.md is not
       affected)."
sum_of "$TPL/handoff.md" >/dev/null 2>&1 || fail "sha256sum or shasum is needed. Nothing was installed."
for f in .claude/hooks/.gitattributes .claude/scripts/.gitattributes docs/handoff/.gitkeep; do must_write "$f"; done
[ "$PRIVATE" -eq 0 ] || { must_write .gitignore; must_write_exclude; }
for f in "${OLD_SCRIPTS[@]}"; do [ ! -e ".claude/scripts/$f" ] || must_write ".claude/scripts/$f"; done
FROM=""; [ "$UPDATE" -eq 0 ] || find_old_block
[ -z "$FROM" ] || must_write CLAUDE.md
old_methodology() { [ -f relevio.md ] && grep -qF 'Session methodology (relevio v' relevio.md; }
if [ "$UPDATE" -eq 1 ] && old_methodology; then must_write relevio.md; fi
SETTINGS=".claude/settings.json"
registered() { # also in the file that is only this person's
  local f
  for f in "$SETTINGS" .claude/settings.local.json; do
    if [ -f "$f" ] && jq_text -e --arg ev "$1" --arg script "$2" "$HOOK_JQ"' any(.hooks[$ev][]?.hooks[]?; names($script))' < "$f" >/dev/null 2>&1; then return 0; fi
  done
  return 1
}
if [ ! -f "$SETTINGS" ] || [ -L "$SETTINGS" ] || blank "$SETTINGS"; then must_write "$SETTINGS"
else
  json_object "$SETTINGS" || fail "$SETTINGS exists but is not valid JSON (a comment in it is enough). Nothing was
       installed or changed. Fix it, then re-run."
  jq -e '.hooks | . == null or (type == "object" and all(.[]; . == null or type == "array"))' "$SETTINGS" >/dev/null \
    || fail "the hooks in $SETTINGS do not have the shape that Claude Code reads. Nothing was
       installed or changed. Fix them, then re-run."
  for h in "${HOOKS[@]}"; do registered "${h% *}" "${h#* }" || { must_write "$SETTINGS"; break; }; done
fi
[ -z "$BLOCKED" ] || fail "relevio would have to write these files, and it neither follows a link nor replaces it:$BLOCKED
       Nothing was installed or changed. Put an ordinary file that can be written in
       each place, then run this again."

install_file() {
  local src="$1" dest="$2" mode="$3"
  if [ -f "$dest" ] && cmp -s "$src" "$dest"; then
    info "unchanged: $dest"
    return 0
  fi
  # Whole or not at all: half a file would not be known as relevio's.
  local beside; beside="$(mktemp "$dest.relevio-tmp-XXXXXX")" && cp "$src" "$beside" && chmod "$mode" "$beside" && mv -f "$beside" "$dest" \
    || { rm -f "$beside"; fail "could not write $dest. Run this again once it can be written."; }
  info "installed: $dest"
}

# --- 1. The hooks and slash commands ----------------------------------------
mkdir -p .claude/hooks .claude/commands .claude/scripts
drop_leftovers
# Written first: whatever a cut leaves half done can still be uninstalled.
record() { echo "$(sum_of "$1")  $2"; }
list="$(mktemp)"
{ echo "# relevio: what it installed here. The uninstaller deletes only what still has this content."
  each_file record; } > "$list"
replace_file "$INSTALLED" "$list"
each_file install_file
for f in "${OLD_SCRIPTS[@]}"; do
  [ -f ".claude/scripts/$f" ] && [ ! -L ".claude/scripts/$f" ] && carries_relevio ".claude/scripts/$f" || continue
  rm ".claude/scripts/$f"
  info "removed: .claude/scripts/$f (the relevio program does its work now)"
done
# Git for Windows often rewrites line endings on checkout, and bash cannot run the
# result: a teammate who cloned the project there would have relevio off in
# silence. Lines are added, never replaced: the file may be the user's.
for rule in "hooks/.gitattributes ${STAMPED[*]}" "scripts/.gitattributes relevio*"; do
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
register_hook() {
  local event="$1" script="$2"
  local entry
  if registered "$event" "$script"; then
    info "unchanged: $SETTINGS ($event already registered)"
    return 0
  fi
  entry=$(jq_text -nc --arg cmd "\"\$CLAUDE_PROJECT_DIR\"/.claude/hooks/$script" \
    '{"matcher":"*","hooks":[{"type":"command","command":$cmd}]}')
  local tmp; tmp="$(mktemp)"
  if [ ! -f "$SETTINGS" ] || blank "$SETTINGS"; then
    jq_text -n --arg ev "$event" --argjson e "$entry" '{"hooks":{($ev):[$e]}}' > "$tmp"
    replace_file "$SETTINGS" "$tmp"
    info "installed: $SETTINGS ($event registered)"
    return 0
  fi
  # Nothing that runs is registered, so what is ours here is the one that never ran.
  jq_text --arg ev "$event" --arg script "$script" --argjson e "$entry" "$HOOK_JQ"'
     .hooks[$ev] = ([(.hooks[$ev] // [])[] | if any(.hooks[]?; ours($script)) then .hooks |= map(select(ours($script) | not)) | select(.hooks != []) else . end] + [$e])' < "$SETTINGS" > "$tmp"
  replace_file "$SETTINGS" "$tmp"
  info "updated: $SETTINGS ($event registered, existing settings preserved)"
}
for h in "${HOOKS[@]}"; do register_hook "${h% *}" "${h#* }"; done

# Nothing else is written there: how Claude Code deletes and summarizes
# conversations is each person's setting, and relevio asks them in the first session.

# --- 3. Migration: drop the pre-v0.18 block from CLAUDE.md ------------------
# Up to v0.17 the methodology lived inside CLAUDE.md between markers. Leaving
# that block behind would mean two copies of the rules in context, one of them
# frozen at whatever version it was installed at. It is removed rather than
# refreshed, because from now on CLAUDE.md belongs to the user alone.
#
# Whether it can be cut was checked at the start.
if [ -n "$FROM" ]; then cut_old_block
elif [ -f CLAUDE.md ] && [ -n "$(lines_of CLAUDE.md "$MARK_START")" ]; then
  info "NOTE: CLAUDE.md still holds relevio's pre-v0.18 block. Re-run with
        --update to remove it; until then the agent sees the rules twice."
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
  if old_methodology; then
    if [ "$UPDATE" -eq 1 ]; then
      save_copy relevio.md; rm relevio.md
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
  # What git does is looked at, not the marker: an uninstall leaves the marker with only
  # docs/handoff/ in it. Only this project's own rules count, not those of the computer.
  lacking() { # the lines that .gitignore still needs
    local f
    for f in hooks/session-start.sh commands/handoff.md scripts/relevio.sh settings.json; do
      git -c core.excludesFile= check-ignore -q --no-index ".claude/$f" || { echo '.claude/'; break; }
    done
    git -c core.excludesFile= check-ignore -q --no-index docs/handoff/2000-01-01_x.md || echo 'docs/handoff/'
  }
  missing="$(lacking)"
  if [ -z "$missing" ]; then
    info "unchanged: .gitignore (.claude/ and docs/handoff/ are already ignored)"
  else
    at=""; [ ! -f .gitignore ] || at="$(lines_of .gitignore "$GI_MARK")"; at="${at%%[!0-9]*}"
    # One that is in the block or after it, and does nothing because of a later rule, is not
    # repeated. One from before the block is: the rule that undoes it can be in between.
    if [ -n "$at" ]; then
      missing="$(while read -r line; do tail -n "+$at" .gitignore | LC_ALL=C tr -d '\r' | grep -xF "$line" >/dev/null || echo "$line"; done <<<"$missing")"
    fi
    new="$(mktemp)"
    if [ -n "$at" ]; then
      { head -n "$at" .gitignore
        [ -z "$(head -n "$at" .gitignore | tail -c 1)" ] || echo
        [ -z "$missing" ] || printf '%s\n' "$missing"
        tail -n "+$((at + 1))" .gitignore; } > "$new"
    else
      { [ ! -s .gitignore ] || { cat .gitignore; echo; }
        printf '%s\n' "$GI_START" "$missing" "$GI_END"; } > "$new"
    fi
    replace_file .gitignore "$new"
    [ -z "$(lacking)" ] \
      || fail "relevio is installed, but NOT private: another line of .gitignore (one that starts
       with !) makes git see .claude/ or docs/handoff/ again. Do not commit until you take
       that line out. To see which one:
         git check-ignore -v --no-index .claude/hooks/session-start.sh docs/handoff/2000-01-01_x.md"
    info "updated: .gitignore (private mode: .claude/ and docs/handoff/ ignored)"
  fi
  if [ -n "$EXCLUDE" ]; then
    missing="$(for f in .claude/ docs/handoff/; do grep -qsxF "$(excluded "$f")" "$EXCLUDE" || excluded "$f"; done)"
    if [ -n "$missing" ]; then
      new="$(mktemp)"
      { [ ! -s "$EXCLUDE" ] || { cat "$EXCLUDE"; [ -z "$(tail -c 1 "$EXCLUDE")" ] || echo; }
        printf '%s\n' "$missing"; } > "$new"
      mkdir -p "${EXCLUDE%/*}"; replace_file "$EXCLUDE" "$new"; info "updated: $EXCLUDE (the same, on every branch of this clone)"
    fi
  fi
  TRACKED="$(git ls-files .claude docs/handoff 2>/dev/null | head -1 || true)"
  [ -n "$TRACKED" ] && info "NOTE: some of these files are already tracked by git; .gitignore does
        not untrack them. To untrack (keeping them on disk):
        git rm -r --cached .claude docs/handoff"
fi

if [ "$PRIVATE" -eq 0 ] && git check-ignore -q --no-index docs/handoff/2000-01-01_x.md 2>/dev/null; then
  info "NOTE: git ignores docs/handoff/, so your handoffs stay on this computer and no teammate gets
        them. If you want to share them, take its line out of .gitignore${EXCLUDE:+ and of $EXCLUDE}."
fi

# --- Done -------------------------------------------------------------------
cat <<'EOF'

Done. Next steps:

  1. Open a NEW session in this project and say hello: relevio introduces
     itself in the chat, with what is on and what to say to turn on the rest.
     It also asks you two things about Claude Code's own settings (not deleting
     old conversations, not summarizing long ones), and changes nothing in them
     until you answer.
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
}
main "$@"
