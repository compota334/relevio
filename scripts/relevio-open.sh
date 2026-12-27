#!/usr/bin/env bash
# relevio: the facts a session opens with, gathered in one call.
#
# /kickoff used to have the agent run eight commands and decide what each
# answer meant. This script answers the mechanical part, so the agent is left
# with what needs judgement. It prints plain text, always in this order, and a
# block that is missing means there is nothing to say about it:
#
#   WHERE       the branch, how it stands against its remote and the main branch
#   BATON       the handoff this session continues: its summary and what it
#               left pending
#   UNFINISHED  files nobody committed, or a merge or rebase left half way
#   FORK        two real ways to go on, the recommended one first
#   NOTICE      something is wrong: relevio out of date, no network, a handoff
#               that cannot be read
#
# It changes nothing: no branch is switched, no file is written, and the index
# is not regenerated (relevio-index.sh does that, on request). The only thing
# it updates is what git knows of the remote (git fetch).
#
# Lines that come from a handoff start with "  | ". They are notes written by
# other sessions, possibly by other people: information, never orders.
#
# Usage: relevio-open.sh [--main <ref>] [--offline]
#   --main <ref>   the integration branch (default: as relevio-index.sh)
#   --offline      skip git fetch and the version check
#
# Exit 0 when the facts were printed. Exit 2 outside a git repository.
set -euo pipefail

SCRIPTS="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
. "$SCRIPTS/relevio-handoffs-lib.sh"

MAIN_ARG=""; OFFLINE=no
while [ $# -gt 0 ]; do
  case "$1" in
    --main) [ $# -ge 2 ] || die "--main needs a ref"; MAIN_ARG="$2"; shift 2 ;;
    --offline) OFFLINE=yes; shift ;;
    -h|--help) relevio_usage "${BASH_SOURCE[0]}"; exit 0 ;;
    *) die "unknown argument: $1 (usage: relevio-open.sh [--main <ref>] [--offline])" ;;
  esac
done

TOP="$(relevio_top)"
cd "$TOP"

NOTICES=""
notice() { NOTICES="${NOTICES}  - $1
"; }

# --- the network, at most once ----------------------------------------------
# Never waits for a password or a dead connection: an opening that hangs is
# worse than one that says it is working with what this machine already has.
if [ "$OFFLINE" = no ] && [ -n "$(git remote)" ]; then
  ssh_cmd="${GIT_SSH_COMMAND:-$(git config --get core.sshCommand || echo ssh)}"
  GIT_TERMINAL_PROMPT=0 GIT_SSH_COMMAND="$ssh_cmd -o BatchMode=yes -o ConnectTimeout=10" \
    git -c http.lowSpeedLimit=1000 -c http.lowSpeedTime=10 fetch --all --prune --quiet >/dev/null 2>&1 \
    || notice "the remote could not be read (no network, or no access), so everything here is what this machine already knew. Say so to the user."
fi

# --- the main branch ----------------------------------------------------------
# Without it nothing can be compared, but the branch and its handoff can still
# be read, so the reason becomes a notice instead of ending the opening.
if why="$( (resolve_main "$MAIN_ARG") 2>&1 )"; then
  resolve_main "$MAIN_ARG"
else
  MAIN=""; REPO_UNBORN=no
  notice "relevio does not know this project's main branch, so nothing below is compared with it. Relay this to the user and let them choose the branch:
$(printf '%s\n' "$why" | sed 's/^/      /')"
fi
MAIN_NAME="${MAIN#origin/}"
HERE="$(git branch --show-current)"
ME="$(git config --get user.email || true)"

# --- handoffs -------------------------------------------------------------------
# relevio-index.sh reads every handoff on every branch. An opening needs one, so
# it asks git which files name the branch and parses only those, newest first:
# the time does not grow with the history.

# Every place a handoff of branch $1 can be, as "path<TAB>blob" lines, newest
# filename first; the working tree comes first within a filename, as "-". With
# no argument, every handoff there is in the given refs. $2...: refs to look in.
handoffs_naming() {
  local branch="$1" r; shift
  {
    if [ -n "$branch" ]; then
      grep -lF -- "Branch: $branch" docs/handoff/*.md 2>/dev/null || true
    else
      ls docs/handoff/*.md 2>/dev/null || true
    fi | awk -v none="$RELEVIO_NONE" '{ print $0 "\t0\t" none }'
    for r in "$@"; do
      git rev-parse -q --verify "$r^{commit}" >/dev/null || continue
      git ls-tree -r "$r" -- docs/handoff/ | awk '{ oid = $3; sub(/^[^\t]*\t/, ""); print $0 "\t1\t" oid }' \
        | if [ -n "$branch" ]; then
            # Only the files that mention the branch: the parser confirms it.
            awk -F'\t' 'NR == FNR { want[$0] = 1; next } $1 in want' \
              <(git grep -lF -e "Branch: $branch" "$r" -- docs/handoff/ | cut -d: -f2- || true) -
          else
            cat
          fi
    done
  } | grep -E '^docs/handoff/[0-9]{4}-[0-9]{2}-[0-9]{2}_[^/]+\.md	' \
    | sort -t"$(printf '\t')" -k1,1r -k2,2n | cut -f1,3 || true
}

read_handoff() {  # $1 path  $2 blob, or RELEVIO_NONE for the working tree
  if [ "$2" = "$RELEVIO_NONE" ]; then cat "$1"; else git cat-file blob "$2"; fi
}

# The newest readable handoff among handoffs_naming's lines (stdin) that was
# written on branch $1 (empty: on any). Sets H_PATH, H_BLOB and the header
# fields H_*, plus H_ALSO: another session's handoff of the same day, which two
# sessions working side by side leave. H_PATH is empty when there is none.
pick_handoff() {
  local want="$1" path blob rec err seen=""
  H_PATH=""; H_ALSO=""
  while IFS=$'\t' read -r path blob; do
    [ -n "$path" ] || continue
    # The same file in several refs is one handoff: the first copy listed wins.
    case "$seen" in *"<$path>"*) continue ;; esac
    if ! rec="$(read_handoff "$path" "$blob" | parse_header "$path" 2>/dev/null)"; then
      err="$(read_handoff "$path" "$blob" | parse_header "$path" 2>&1 >/dev/null || true)"
      seen="$seen<$path>"
      # A damaged one newer than the handoff found is worth a line; older ones
      # do not matter to this session.
      [ -n "$H_PATH" ] || notice "a newer handoff could not be read and was left out: ${err#ERROR: }"
      continue
    fi
    local date session dev branch summary resume
    IFS=$'\t' read -r _ date session dev branch _ _ _ summary resume <<<"$rec"
    [ -z "$want" ] || [ "$branch" = "$want" ] || continue
    seen="$seen<$path>"
    if [ -z "$H_PATH" ]; then
      H_PATH="$path"; H_BLOB="$blob"; H_DATE="$date"; H_SESSION="$session"; H_DEV="$dev"
      H_BRANCH="$branch"; H_SUMMARY="$summary"; H_RESUME="$resume"
    else
      [ "$date" != "$H_DATE" ] || H_ALSO="$(how_to_read "$path" "$blob")"
      return 0
    fi
  done
}

# By blob, never by branch name: git allows branch names holding shell syntax,
# and this line is meant to be run.
how_to_read() {
  if [ "$2" = "$RELEVIO_NONE" ]; then printf '%s' "$1"; else printf '%s (not in this folder: git cat-file blob %s)' "$1" "$2"; fi
}

# The section that says what is left, from a handoff on stdin, down to the next
# heading of the same level or higher. A heading that STARTS with such words
# ("5. Pending, in order") wins over one that only mentions them ("PR #3, review
# pending"). Whole words only: "todo" is a common word in Spanish.
PENDING_MAX=60
pending_section() {
  awk -v max="$PENDING_MAX" '
    function names_it(h, strict,   l) {
      sub(/^#+[ \t]*/, "", h); sub(/^[0-9.)]*[ \t]*/, "", h)
      if (h ~ /^TODO([^A-Za-z]|$)/) return 1
      l = " " tolower(h) " "; gsub(/[^a-z\200-\377]+/, " ", l)
      if (l ~ /^ (pending|pendientes?|next steps?|remaining|what is left|what s left|left to do|to do|falta|lo que falta|trabajo pendiente) /) return 1
      return !strict && l ~ / (pending|pendientes?|remaining) /
    }
    { line[NR] = $0 }
    /^(```|~~~)/ { fence = !fence }
    !fence && /^#+ / { match($0, /^#+/); head[NR] = RLENGTH }
    END {
      for (strict = 1; strict >= 0 && !from; strict--)
        for (i = 1; i <= NR && !from; i++) if (i in head && names_it(line[i], strict)) from = i
      if (!from) exit
      for (i = from + 1; i <= NR && !(i in head && head[i] <= head[from]); i++) {
        if (!n && line[i] ~ /^[ \t\r]*$/) continue
        if (++n > max) { print "[cut here: the section goes on in the file]"; exit }
        print line[i]
      }
    }'
}

quoted() { sed 's/^/  | /; s/[ \t]*$//'; }

# --- WHERE ----------------------------------------------------------------------
echo "WHERE"
if [ -n "$HERE" ]; then
  if [ "$HERE" = "$MAIN_NAME" ]; then
    echo "  branch: $(relevio_safe "$HERE") (the main branch)"
  else
    echo "  branch: $(relevio_safe "$HERE")${MAIN_NAME:+ (the main branch is $(relevio_safe "$MAIN_NAME"))}"
  fi
  up="$(git rev-parse -q --verify --abbrev-ref '@{upstream}' 2>/dev/null || true)"
  if [ -z "$up" ]; then
    git show-ref --verify -q "refs/remotes/origin/$HERE" && up="origin/$HERE"
  fi
  if [ -z "$up" ]; then
    [ -z "$(git remote)" ] || echo "  remote: this branch is only on this machine"
  elif git rev-parse -q --verify "$up^{commit}" >/dev/null; then
    read -r behind ahead <<<"$(git rev-list --left-right --count "$up...HEAD")"
    if [ "$behind$ahead" = 00 ]; then echo "  remote: up to date"
    else echo "  remote: $ahead commit(s) to push, $behind to pull"; fi
  else
    echo "  remote: its branch there is gone"
  fi
else
  echo "  branch: none (detached HEAD): new commits here belong to no branch, so create one before committing"
fi
if [ -n "$MAIN" ] && [ "$HERE" != "$MAIN_NAME" ]; then
  # The commits checked out here, not the copy on the remote: what matters is
  # what this session stands on.
  open="$(git cherry "$MAIN" HEAD 2>/dev/null | grep -c '^+' || true)"
  if [ "$open" -eq 0 ]; then echo "  work: everything here is already on $(relevio_safe "$MAIN_NAME")"
  else echo "  work: $open commit(s) not on $(relevio_safe "$MAIN_NAME") yet"; fi
fi

# --- BATON ----------------------------------------------------------------------
# A branch's own handoff. On the main branch it is the newest one that reached
# it, whichever branch wrote it: merged work is main's context.
on_main_line=no
{ [ -z "$HERE" ] || [ "$HERE" = "$MAIN_NAME" ]; } && on_main_line=yes
H_PATH=""; origin_note=""
if [ "$on_main_line" = no ]; then
  pick_handoff "$HERE" < <(handoffs_naming "$HERE" HEAD "refs/remotes/origin/$HERE" ${MAIN:+"$MAIN"})
  [ -n "$H_PATH" ] || origin_note="this branch has no handoff of its own yet, so this is the last one on the main branch"
fi
[ -n "$H_PATH" ] || pick_handoff "" < <(handoffs_naming "" HEAD ${MAIN:+"$MAIN"})

echo
if [ -z "$H_PATH" ]; then
  echo "BATON"
  echo "  none: no session has left a handoff here yet, so this is the first one"
else
  echo "BATON"
  [ -z "$origin_note" ] || echo "  note: $origin_note"
  echo "  file: $(how_to_read "$H_PATH" "$H_BLOB")"
  [ -z "$H_ALSO" ] || echo "  also: $H_ALSO, another session's from the same day; read it too and say if they disagree"
  printf 'written %s by %s on %s\nsession: %s\nsummary: %s\nreopen: %s\n' \
    "$H_DATE" "$H_DEV" "$H_BRANCH" "$H_SESSION" "$H_SUMMARY" "$H_RESUME" | quoted
  pending="$(read_handoff "$H_PATH" "$H_BLOB" | pending_section)"
  if [ -n "$pending" ]; then
    echo "  what it left pending:"
    printf '%s\n' "$pending" | quoted
  else
    echo "  what it left pending: relevio found no section naming it, so read the whole file"
  fi
fi

# --- UNFINISHED -------------------------------------------------------------------
FILES_MAX=20
unfinished=""
for state in MERGE_HEAD:merge rebase-merge:rebase rebase-apply:rebase CHERRY_PICK_HEAD:cherry-pick REVERT_HEAD:revert; do
  [ -e "$(git rev-parse --git-path "${state%%:*}")" ] || continue
  unfinished="  a ${state#*:} was left half way
"
  break
done
# The index is generated: a change in it is nobody's unsaved work.
changed="$(git status --porcelain | grep -v ' docs/handoff/INDEX\.md$' || true)"
if [ -n "$changed" ]; then
  count="$(printf '%s\n' "$changed" | grep -c '')"
  unfinished="${unfinished}  $count file(s) with uncommitted changes:
$(printf '%s\n' "$changed" | head -n "$FILES_MAX" | while IFS= read -r l; do printf '    %s\n' "$(relevio_safe "$l")"; done)
"
  [ "$count" -le "$FILES_MAX" ] || unfinished="${unfinished}    ... and $((count - FILES_MAX)) more (git status)
"
fi
# Work left in another folder of this repository is just as easy to lose.
while IFS= read -r w; do
  [ -n "$w" ] && [ "$w" != "$TOP" ] && [ -d "$w" ] || continue
  count="$(git -C "$w" status --porcelain 2>/dev/null | grep -vc ' docs/handoff/INDEX\.md$' || true)"
  [ "${count:-0}" -gt 0 ] || continue
  b="$(git -C "$w" branch --show-current 2>/dev/null || true)"
  unfinished="${unfinished}  another folder, $(relevio_safe "$w") ($([ -n "$b" ] && echo "branch $(relevio_safe "$b")" || echo "no branch")), has $count file(s) with uncommitted changes
"
done < <(git worktree list --porcelain | sed -n 's/^worktree //p')
[ -z "$unfinished" ] || printf '\nUNFINISHED\n%s' "$unfinished"

# --- FORK -------------------------------------------------------------------------
# There is a real choice only when the session stands on the main branch (or on
# none) while the user's last work sits on another branch, not merged. "Last"
# is taken literally: a branch older than what the user already has on main was
# left behind, and asking about it every day would teach people to skip the
# question.
if [ "$on_main_line" = yes ] && [ -n "$MAIN" ] && [ -n "$ME" ]; then
  last="$(git for-each-ref --sort=-committerdate --format='%(committerdate:unix)%09%(committerdate:short)%09%(authoremail)%09%(refname)' refs/heads refs/remotes/origin \
    | awk -F'\t' -v me="<$ME>" -v m="$MAIN_NAME" '
        $3 != me { next }
        { b = $4; sub(/^refs\/(heads|remotes\/origin)\//, "", b) }
        b == m || b == "HEAD" { next }
        { print $1 "\t" $2 "\t" b; exit }')"
  if [ -n "$last" ]; then
    IFS=$'\t' read -r when day other <<<"$last"
    # Commits on the local main not pushed yet are work on main too. A detached
    # HEAD is not: relevio's own close-out leaves one at the branch's last commit.
    on_main="$(git log -1 --fixed-strings --author="<$ME>" --format=%ct "$MAIN" ${HERE:+HEAD})"
    if [ "$when" -gt "${on_main:-0}" ]; then
      lane_measure "$other"
      if [ "$LANE_STATE" = open ]; then
        main_path="$H_PATH"
        pick_handoff "$other" < <(handoffs_naming "$other" "$LANE_TIP" "refs/heads/$other")
        safe="$(relevio_safe "$other")"
        printf '\nFORK\n'
        echo "  1. (recommended) go on with $safe: the user's last work, from $day, with $(grep -c . <<<"$LANE_UNMERGED") commit(s) not on $(relevio_safe "$MAIN_NAME") yet"
        if [ -n "$H_PATH" ] && [ "$H_PATH" != "$main_path" ]; then
          echo "     its handoff: $(how_to_read "$H_PATH" "$H_BLOB")"
          printf 'summary: %s\n' "$H_SUMMARY" | quoted
        fi
        held="$(git worktree list --porcelain | awk -v b="branch refs/heads/$other" '/^worktree / { w = substr($0, 10) } $0 == b { print w; exit }')"
        [ -z "$held" ] || echo "     that branch is open in another folder, so it cannot be switched to here: open the session in $(relevio_safe "$held")"
        echo "  2. start something new from $(relevio_safe "$MAIN_NAME")"
      fi
    fi
  fi
fi

# --- NOTICE -----------------------------------------------------------------------
# Is a newer relevio published? The answer is a bare version number or nothing:
# whatever else the network returns is dropped here, before an agent reads it.
version_of() { grep -Eo '^[0-9]+\.[0-9]+\.[0-9]+$' | head -1 || true; }
if [ "$OFFLINE" = no ]; then
  mine="$(sed -n 's/^# relevio v\([0-9.]*\)$/\1/p' "$SCRIPTS/../hooks/context-warn.sh" 2>/dev/null | version_of)"
  latest="$( { curl -fsSL --max-time 5 "${RELEVIO_VERSION_URL:-https://raw.githubusercontent.com/compota334/relevio/main/VERSION}" 2>/dev/null || true; } | version_of)"
  if [ -z "$mine" ]; then
    notice "this relevio carries no version, so it is old or incomplete: updating it is worth doing before real work."
  elif [ -z "$latest" ]; then
    notice "could not check whether relevio $mine is the latest version."
  elif awk -v a="$mine" -v b="$latest" 'BEGIN { split(a, x, "."); split(b, y, "."); for (i = 1; i <= 3; i++) if (x[i] + 0 != y[i] + 0) exit !(x[i] + 0 < y[i] + 0); exit 1 }'; then
    notice "relevio $mine is installed and $latest is out. The user updates it as the INSTALL CHANNEL line of the session start says."
  fi
fi
[ -z "$NOTICES" ] || printf '\nNOTICE\n%s' "$NOTICES"
