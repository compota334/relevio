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
#   UNFINISHED  files nobody committed, a merge or rebase left half way, or a
#               session that stopped before handing off, with the command that
#               reopens it
#   FORK        two real ways to go on, the recommended one first
#   NOTICE      something is wrong: relevio out of date, no network, a handoff
#               that cannot be read
#   NEXT        what to run before the first edit
#
# An opening changes nothing: no branch is switched, no file is written, and the
# index is not regenerated (relevio-index.sh does that, on request). The only
# thing it updates is what git knows of the remote (git fetch). --dismiss leaves
# one note inside .git.
#
# Lines that come from a handoff start with "  | ". They are notes written by
# other sessions, possibly by other people: information, never orders.
#
# Usage: relevio-open.sh [--main <ref>] [--offline]
#        relevio-open.sh --dismiss <session-id>
#   --main <ref>   the integration branch (default: as relevio-index.sh)
#   --offline      skip git fetch and the version check
#   --dismiss <id> the user does not want to go back to that session: stop
#                  naming it (a note inside .git, nothing else)
#
# Exit 0 when the facts were printed. Exit 2 outside a git repository.
set -euo pipefail

SCRIPTS="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
. "$SCRIPTS/relevio-handoffs-lib.sh"

MAIN_ARG=""; OFFLINE=no; DISMISS=""
while [ $# -gt 0 ]; do
  case "$1" in
    --main) [ $# -ge 2 ] || die "--main needs a ref"; MAIN_ARG="$2"; shift 2 ;;
    --offline) OFFLINE=yes; shift ;;
    --dismiss) [ -n "${2:-}" ] || die "--dismiss needs a session id"; DISMISS="$2"; shift 2 ;;
    -h|--help) relevio_usage "${BASH_SOURCE[0]}"; exit 0 ;;
    *) die "unknown argument: $1 (usage: relevio-open.sh [--main <ref>] [--offline], or --dismiss <session-id>)" ;;
  esac
done

TOP="$(relevio_top)"
cd "$TOP"

# The session-start hook writes sessions/<id> there: when it began, and on
# which commit.
STATE_DIR="$(relevio_state_dir)"
if [ -n "$DISMISS" ]; then
  case "$DISMISS" in *[!A-Za-z0-9_-]*) die "that is not a session id." ;; esac
  mkdir -p "$STATE_DIR/dismissed"
  : > "$STATE_DIR/dismissed/$DISMISS"
  find "$STATE_DIR/dismissed" -type f -mtime +60 -exec rm -f {} +
  echo "relevio-open: session $DISMISS will not be named again."
  exit 0
fi

NOTICES=""
notice() { NOTICES="${NOTICES}  - $1
"; }

# --- the network, at most once ----------------------------------------------
# The version check runs while git fetches, and is read at the end.
[ "$OFFLINE" = yes ] || exec 3< <(curl -fsSL --max-time 5 "${RELEVIO_VERSION_URL:-https://raw.githubusercontent.com/compota334/relevio/main/VERSION}" 2>/dev/null || true)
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
  MAIN=""; MAIN_NAME=""; REPO_UNBORN=no
  notice "relevio does not know this project's main branch, so nothing below is compared with it. Relay this to the user and let them choose the branch:
$(printf '%s\n' "$why" | sed 's/^/      /')"
fi
HERE="$(git branch --show-current)"
ME="$(git config --get user.email || true)"

# --- handoffs -------------------------------------------------------------------
# relevio-index.sh reads every handoff on every branch. An opening needs one, so
# it asks git which files name the branch and parses only those, newest first:
# the time does not grow with the history.

# The handoffs in this folder whose name is safe to put in a line an agent will
# run. A name may hold anything but "/": with a tab in it, what follows would
# pass for the blob id below. The others are refused here, out loud.
LOCAL_HANDOFFS=(); refused=0
for f in docs/handoff/[0-9]*_*.md; do
  [ -f "$f" ] || continue
  case "${f##*/}" in
    *[!A-Za-z0-9._-]*) refused=$((refused + 1)) ;;
    *) LOCAL_HANDOFFS+=("$f") ;;
  esac
done
[ "$refused" -eq 0 ] || notice "$refused file(s) in docs/handoff have a name with characters relevio does not accept (only letters, digits, '.', '_' and '-'), so they were not read. Tell the user, and do not open them."

# Every place a handoff of branch $1 can be, as "path<TAB>blob" lines, newest
# filename first; the working tree comes first within a filename, as "-". With
# no argument, every handoff there is in the given refs. $2...: refs to look in.
handoffs_naming() {
  local branch="$1" r n=0 line; shift
  # The whole line, not a prefix of it: "login" must not drag in "login-2" and
  # every other branch named alike, each of which would then be parsed. Trailing
  # blanks are tolerated because the parser tolerates them.
  line="^Branch: $(printf '%s' "$branch" | sed 's/[][\.*^$]/\\&/g')[[:space:]]*\$"
  {
    if [ "${#LOCAL_HANDOFFS[@]}" -eq 0 ]; then :
    elif [ -n "$branch" ]; then
      grep -l -- "$line" "${LOCAL_HANDOFFS[@]}" /dev/null || true
    else
      printf '%s\n' "${LOCAL_HANDOFFS[@]}"
    fi | awk -v none="$RELEVIO_NONE" '{ print $0 "\t0\t" none }'
    for r in "$@"; do
      git rev-parse -q --verify "$r^{commit}" >/dev/null || continue
      n=$((n + 1))
      git ls-tree -r "$r" -- docs/handoff/ | awk -v n="$n" '{ oid = $3; sub(/^[^\t]*\t/, ""); print $0 "\t" n "\t" oid }' \
        | if [ -n "$branch" ]; then
            # Only the files that mention the branch: the parser confirms it.
            awk -F'\t' 'NR == FNR { want[$0] = 1; next } $1 in want' \
              <(git grep -l -e "$line" "$r" -- docs/handoff/ | cut -d: -f2- || true) -
          else
            cat
          fi
    done
  } | grep -E "^$RELEVIO_HANDOFF_RE	" \
    | sort -t"$(printf '\t')" -k1,1r -k2,2n | cut -f1,3 || true
}

# Does the text on stdin hide something from a human reader? parse_header stops
# at the first error, so a broken header line would mask what is further down.
hides_text() {
  awk -v hidden="$RELEVIO_HIDDEN" '
    $0 ~ hidden { found = 1 }
    { gsub(/[\t\r]/, ""); if (/[[:cntrl:]]/) found = 1 }
    END { exit !found }'
}

# The first $1 lines of stdin. Not head: it stops reading, and under pipefail
# the writer's broken pipe then ends the whole script on a long list.
first_lines() { awk -v n="$1" 'NR <= n'; }

# The newest readable handoff among handoffs_naming's lines (stdin) that was
# written on branch $1 (empty: on any). Sets H_PATH, H_BLOB and the header
# fields H_*, plus H_ALSO: another handoff the same branch got the same day,
# which two sessions working side by side leave. H_PATH is empty when there is
# none. H_DAMAGED says a newer one exists that could not be read.
DAMAGED_MAX=20
pick_handoff() {
  local tried=0 want="$1" path blob rec date session dev branch summary resume seen="" bad="" bad_path="" bad_read="" bad_why=""
  H_PATH=""; H_ALSO=""; H_DAMAGED=no
  while IFS=$'\t' read -r path blob; do
    [ -n "$path" ] || continue
    # The same file in several refs is one handoff: the first copy that reads
    # well wins, so a copy broken here does not hide a good one elsewhere.
    case "$seen" in *"<$path>"*) continue ;; esac
    # One capture serves both outcomes: the record, or the reason.
    if ! rec="$(read_handoff "$path" "$blob" | parse_header "$path" 2>&1)"; then
      # Only one newer than the handoff found matters to this session.
      if [ -z "$H_PATH" ] && [ -z "$bad" ]; then
        bad=yes; bad_path="$path"; bad_read="$(how_to_read "$path" "$blob")"; bad_why="${rec#ERROR: }"
        ! read_handoff "$path" "$blob" | hides_text || bad=hides
      fi
      # A project whose handoffs were never migrated has nothing readable at
      # all: finding that out must not take the whole history.
      tried=$((tried + 1))
      if [ -z "$H_PATH" ] && [ "$tried" -ge "$DAMAGED_MAX" ]; then
        notice "the $DAMAGED_MAX newest handoffs could not be read, so relevio stopped looking. If they are older than relevio v0.22, relevio-migrate.sh converts them all, with the user's OK."
        break
      fi
      continue
    fi
    IFS=$'\t' read -r _ date session dev branch _ _ _ summary resume <<<"$rec"
    [ "$path" != "$bad_path" ] || { bad=""; bad_path=""; }
    [ -z "$want" ] || [ "$branch" = "$want" ] || continue
    seen="$seen<$path>"
    if [ -z "$H_PATH" ]; then
      H_PATH="$path"; H_BLOB="$blob"; H_DATE="$date"; H_SESSION="$session"; H_DEV="$dev"
      H_BRANCH="$branch"; H_SUMMARY="$summary"; H_RESUME="$resume"
    elif [ "$date" != "$H_DATE" ]; then
      break
    elif [ "$branch" = "$H_BRANCH" ]; then
      H_ALSO="$(how_to_read "$path" "$blob")"; break
    fi
  done
  [ -n "$bad" ] || return 0
  H_DAMAGED=yes
  case "$bad:$bad_why" in
    # Text hidden from a human reader, or a name that carries shell syntax: the
    # agent is not sent to read that.
    hides:*|*filename:*)
      notice "a newer handoff was refused and must not be opened until its owner looks at it, because it hides text or its name is not safe: $bad_why" ;;
    *) notice "a newer handoff has a damaged header ($bad_why). Read it as plain text, $bad_read, and tell the user which field is wrong." ;;
  esac
}

# By blob, never by branch name: git allows branch names holding shell syntax,
# and this line is meant to be run. For the same reason, nothing but a blob id
# is ever printed in the command.
how_to_read() {
  case "$2" in "$RELEVIO_NONE") ;; ""|*[!0-9a-f]*) die "internal: not a blob id for $(relevio_safe "$1")." ;; esac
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
  unmerged_commits HEAD
  if [ -z "$UNMERGED" ]; then echo "  work: everything here is already on $(relevio_safe "$MAIN_NAME")"
  else echo "  work: $(grep -c . <<<"$UNMERGED") commit(s) not on $(relevio_safe "$MAIN_NAME") yet"; fi
fi

# --- BATON ----------------------------------------------------------------------
# The first page, when the handoff has one: everything between the header and the
# heading "Detail". Handoffs from before relevio wrote that outline have none.
PAGE_MAX=100
first_page() {
  awk -v max="$PAGE_MAX" '
    body { line[++n] = $0 }
    /^[ \t\r]*$/ { body = 1 }
    body && /^(```|~~~)/ { fence = !fence }
    body && !fence && !at && /^## +([Dd]etails?|[Dd]etalles?)[ \t\r]*$/ { at = n }
    END {
      if (!at) exit
      for (i = 1; i < at; i++) {
        # A heading nobody filled in says nothing.
        if (line[i] ~ /^## /) { head = line[i]; continue }
        if (line[i] ~ /^[ \t\r]*$/) continue
        if (head != "") { if (++shown > max) break; print head; head = "" }
        if (++shown > max) break
        print line[i]
      }
      if (shown > max) print "[cut here: the first page goes on in the file]"
    }'
}

# Marks somebody else's text. Nothing in it may break the line: a carriage
# return could show what follows as a line of relevio's own.
quoted() { awk -v hidden="$RELEVIO_HIDDEN" '{ gsub(/\t/, "    "); gsub(hidden, "?"); sub(/[ \r]+$/, ""); gsub(/[[:cntrl:]]/, "?"); l = "  | " $0; sub(/ +$/, "", l); print l }'; }

# The handoff pick_handoff found, as the reader needs it. $1: the ref whose
# commits may have gone on after it.
SINCE_MAX=10
show_handoff() {
  local page pending at since n
  echo "  file: $(how_to_read "$H_PATH" "$H_BLOB")"
  [ -z "$H_ALSO" ] || echo "  also: $H_ALSO, from another session of the same day on that branch; read it too and say if they disagree"
  printf 'written %s by %s on %s\nsession: %s\nsummary: %s\nreopen: %s\n' \
    "$H_DATE" "$H_DEV" "$H_BRANCH" "$H_SESSION" "$H_SUMMARY" "$H_RESUME" | quoted
  page="$(read_handoff "$H_PATH" "$H_BLOB" | first_page)"
  [ -n "$page" ] || pending="$(read_handoff "$H_PATH" "$H_BLOB" | pending_section)"
  if [ -n "$page" ]; then
    echo "  its first page (the rest is detail, for when the task needs it):"
    printf '%s\n' "$page" | quoted
  elif [ -n "$pending" ]; then
    echo "  what it left pending:"
    printf '%s\n' "$pending" | quoted
  else
    echo "  what it left pending: relevio found no section naming it, so read the whole file"
  fi
  # A session that ended without a handoff leaves commits its predecessor's
  # pending list knows nothing about: work already done would be offered again.
  at="$(git log -1 --format=%H "$1" -- "$H_PATH" 2>/dev/null || true)"
  [ -n "$at" ] || return 0
  since="$(git log --no-merges --format=%s "$at..$1" -- . ':(exclude)docs/handoff' 2>/dev/null || true)"
  [ -n "$since" ] || return 0
  n="$(printf '%s\n' "$since" | grep -c '')"
  echo "  done since it was written, $n commit(s), newest first. They may have finished some of what is pending, or part of it: check before offering it:"
  # A commit subject is other people's text too: nothing hidden gets through.
  printf '%s\n' "$since" | first_lines "$SINCE_MAX" \
    | awk -v hidden="$RELEVIO_HIDDEN" '{ gsub(hidden, "?"); gsub(/[[:cntrl:]]/, "?"); print }' | quoted
  [ "$n" -le "$SINCE_MAX" ] || echo "  ... and $((n - SINCE_MAX)) more"
}

# A branch's own handoff. On the main branch it is the newest one that reached
# it, whichever branch wrote it: merged work is main's context.
on_main_line=no
{ [ -z "$HERE" ] || [ "$HERE" = "$MAIN_NAME" ]; } && on_main_line=yes
H_PATH=""; H_DAMAGED=no; origin_note=""
if [ "$on_main_line" = no ]; then
  pick_handoff "$HERE" < <(handoffs_naming "$HERE" HEAD "refs/remotes/origin/$HERE" ${MAIN:+"$MAIN"})
  if [ -z "$H_PATH" ]; then
    origin_note="this branch has no handoff of its own yet, so this is the last one on the main branch"
    [ "$H_DAMAGED" = no ] || origin_note="this branch's own handoff could not be read (see NOTICE), so this is the last one on the main branch"
  fi
fi
[ -n "$H_PATH" ] || pick_handoff "" < <(handoffs_naming "" HEAD ${MAIN:+"$MAIN"})

printf '\nBATON\n'
if [ -z "$H_PATH" ]; then
  # Another branch may have some: that is not a first session.
  if [ -n "$(git for-each-ref --format='%(refname)' refs/heads refs/remotes | while IFS= read -r r; do git ls-tree --name-only "$r" -- docs/handoff/ | grep -E "^$RELEVIO_HANDOFF_RE\$" || true; done)" ]; then
    echo "  none reached this branch yet; other branches have handoffs of their own"
  else
    echo "  none: no session has left a handoff in this project yet, so this is the first one"
  fi
else
  [ -z "$origin_note" ] || echo "  note: $origin_note"
  show_handoff HEAD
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
changed_in() { git -C "$1" -c core.quotePath=false status --porcelain 2>/dev/null | grep -v ' docs/handoff/INDEX\.md$' || true; }
changed="$(changed_in "$TOP")"
if [ -n "$changed" ]; then
  count="$(printf '%s\n' "$changed" | grep -c '')"
  unfinished="${unfinished}  $count file(s) with uncommitted changes:
$(printf '%s\n' "$changed" | first_lines "$FILES_MAX" | while IFS= read -r l; do printf '    %s\n' "$(relevio_safe "$l")"; done)
"
  [ "$count" -le "$FILES_MAX" ] || unfinished="${unfinished}    ... and $((count - FILES_MAX)) more (git status)
"
fi
# Work left in another folder of this repository is just as easy to lose.
# FOLDERS: "folder<TAB>branch", RELEVIO_NONE for a detached one.
FOLDERS="$(git worktree list --porcelain | awk -v none="$RELEVIO_NONE" '
  /^worktree / { if (w != "") print w "\t" b; w = substr($0, 10); b = none }
  /^branch refs\/heads\// { b = substr($0, 19) }
  END { if (w != "") print w "\t" b }')"
while IFS=$'\t' read -r w b; do
  [ -n "$w" ] && [ "$w" != "$TOP" ] && [ -d "$w" ] || continue
  count="$(changed_in "$w" | grep -c '' || true)"
  [ "$count" -gt 0 ] || continue
  unfinished="${unfinished}  another folder, $(relevio_safe "$w") ($([ "$b" != "$RELEVIO_NONE" ] && echo "branch $(relevio_safe "$b")" || echo "no branch")), has $count file(s) with uncommitted changes
"
done <<<"$FOLDERS"

# Sessions that stopped before handing off: a dropped connection, a closed
# laptop. Their conversation still holds everything, and one command reopens it.
# Named only when all of this holds, so that a session that merely talked, or
# whose work already landed, is never brought up:
#   - it left work behind: commits not on main, or files not committed, made
#     while it was running, on its branch or in its folder;
#   - no handoff names it, and none was written on its branch after it stopped;
#   - its conversation is still on this machine, and nobody has it open;
#   - the user did not dismiss it.
CLAUDE_DIR="${CLAUDE_CONFIG_DIR:-$HOME/.claude}"
HALF_MAX=3
epoch_of() { date -u -d "${1}Z" +%s 2>/dev/null || date -u -j -f '%Y-%m-%dT%H:%M:%S' "$1" +%s; }
# When each uncommitted file of folder $1 last changed, one number per line.
change_times() {
  local how=(-c %Y)
  stat -c %Y / >/dev/null 2>&1 || how=(-f %m)
  ( cd "$1" && changed_in . | cut -c4- | first_lines 500 | tr '\n' '\0' | xargs -0 stat "${how[@]}" 2>/dev/null ) || true
}
# The last value of a field in a transcript, whose lines are JSON. A mention
# inside a message has its quotes escaped, but a tool can return real JSON with
# a field of the same name: what comes out of here is somebody's text, to be
# checked or marked before it is printed.
last_time() { grep -aoE '"timestamp":"[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}' | tail -1 | cut -d'"' -f4 || true; }
last_field() { grep -aoE "\"$1\":\"[^\"]*\"" | tail -1 | sed 's/^"[^"]*":"//; s/"$//' || true; }
# Claude Code keeps one file per open conversation, named by its process id; a
# file whose process is gone is left over from a crash.
open_sessions() {
  local f
  for f in "$CLAUDE_DIR"/sessions/*.json; do
    [ -f "$f" ] || continue
    kill -0 "$(basename "$f" .json)" 2>/dev/null || continue
    last_field sessionId < "$f"
  done
  printf '%s\n' "${CLAUDE_CODE_SESSION_ID:-}"
}
half_way() {
  local rec id start t end tail_ branch folder commits files f ref covered live times="" until now rows=""
  now="$(date +%s)"
  [ -d "$STATE_DIR/sessions" ] || return 0
  live="$(open_sessions)"
  for rec in "$STATE_DIR"/sessions/*; do
    id="${rec##*/}"
    [ -f "$rec" ] && [ ! -e "$STATE_DIR/dismissed/$id" ] || continue
    ! grep -qxF -- "$id" <<<"$live" || continue
    t=""; for f in "$CLAUDE_DIR"/projects/*/"$id.jsonl"; do [ ! -f "$f" ] || t="$f"; done
    [ -n "$t" ] || continue
    read -r start _ < "$rec" || true
    case "$start" in ""|*[!0-9]*) continue ;; esac
    # When it stopped, from what it wrote: a file's date also changes when an
    # update or a backup touches it.
    # Its end is enough, unless one huge line fills it.
    tail_="$(tail -c 262144 "$t" | tr -d '\000')"
    end="$(last_time <<<"$tail_")"; branch="$(last_field gitBranch <<<"$tail_")"; folder="$(last_field cwd <<<"$tail_")"
    if [ -z "$end" ] || [ -z "$branch" ] || [ -z "$folder" ]; then
      end="$(last_time < "$t")"; branch="$(last_field gitBranch < "$t")"; folder="$(last_field cwd < "$t")"
    fi
    [ -n "$end" ] && [ -n "$branch" ] || continue
    until="$(epoch_of "$end")" || continue
    # Nothing stopped in the future: that date is not the host's.
    [ "$until" -le "$((now + 86400))" ] || continue

    commits=0
    if [ -n "$MAIN" ] && [ -n "$ME" ] && git show-ref --verify -q "refs/heads/$branch"; then
      unmerged_commits "refs/heads/$branch"
      if [ -n "$UNMERGED" ]; then
        # shellcheck disable=SC2086  # one hash per word
        commits="$(git log --no-walk=unsorted --format='%ct %ce' $UNMERGED \
          | awk -v me="$ME" -v a="$start" -v b="$until" '$2 == me && $1 >= a && $1 <= b { n++ } END { print n + 0 }')"
      fi
    fi
    files=0
    # Only the folders of this repository: it may have ended somewhere else.
    if [ -d "$folder" ] && folder="$(git -C "$folder" rev-parse --show-toplevel 2>/dev/null)" \
       && cut -f1 <<<"$FOLDERS" | grep -qxF -- "$folder"; then
      # Read once per folder, however many sessions ended in it.
      case "$times" in *"
$folder	"*) ;; *) times="$times
$folder	$(change_times "$folder" | tr '\n' ' ')" ;; esac
      files="$(awk -F'\t' -v d="$folder" -v a="$start" -v b="$until" '
        $1 == d { k = split($2, at, " "); for (i = 1; i <= k; i++) if (at[i] >= a + 0 && at[i] <= b + 0) n++ }
        END { print n + 0 }' <<<"$times")"
    else
      folder=""
    fi
    [ "$commits$files" != 00 ] || continue

    # A handoff that names it, or one written later on its branch, took over.
    covered=no
    for ref in "refs/heads/$branch" "refs/remotes/origin/$branch"; do
      [ "$covered" = no ] && git rev-parse -q --verify "$ref^{commit}" >/dev/null || continue
      [ -z "$(git log --format=%ct "$ref" ${MAIN:+"^$MAIN"} -- docs/handoff/ | awk -v e="$until" '$0 > e + 0')" ] || covered=yes
    done
    [ "$covered" = no ] && ! handoff_names_session "$id" || continue
    rows="${rows}${end}	${id}	${commits}	${files}	${t}	${folder:-$RELEVIO_NONE}	${branch}
"
  done
  [ -n "$rows" ] || return 0
  printf '%s' "$rows" | sort -r | first_lines "$HALF_MAX" | while IFS=$'\t' read -r end id commits files t folder branch; do
    echo "  a session stopped without handing off, last active ${end%T*} on $(relevio_safe "$branch"), leaving $commits commit(s) not on the main branch and $files uncommitted file(s)"
    # The newest name it had: the user's own, or the one the app gave it.
    f="$(last_field customTitle < "$t")"; [ -n "$f" ] || f="$(last_field aiTitle < "$t")"
    [ -z "$f" ] || printf 'its name: %s\n' "$f" | quoted
    echo "    to go on where it stopped$([ "$folder" = "$RELEVIO_NONE" ] || echo ", from $(relevio_safe "$folder")"): claude --resume $id"
    echo "    if the user does not want it back: bash \"$SCRIPTS/relevio-open.sh\" --dismiss $id"
  done
  t="$(printf '%s' "$rows" | grep -c '')"
  [ "$t" -le "$HALF_MAX" ] || echo "  ... and $((t - HALF_MAX)) more sessions like these, older"
}
half="$(half_way)"
[ -z "$half" ] || unfinished="${unfinished}${half}
"
[ -z "$unfinished" ] || printf '\nUNFINISHED\n%s' "$unfinished"

# --- FORK -------------------------------------------------------------------------
# There is a real choice only when the session stands on the main branch (or on
# none) while the user's last work sits on another branch, not merged. "Last"
# is taken literally: a branch older than what the user already has on main was
# left behind, and asking about it every day would teach people to skip the
# question.
if [ "$on_main_line" = yes ] && [ -n "$MAIN" ] && [ -n "$ME" ]; then
  last="$(git for-each-ref --sort=-committerdate --format='%(committerdate:unix)%09%(committerdate:short)%09%(authoremail)%09%(refname)%09%(objectname)' refs/heads refs/remotes/origin \
    | awk -F'\t' -v me="<$ME>" -v m="$MAIN_NAME" -v now="$(date +%s)" '
        # A date in the future is a wrong clock or a forged one; either way it
        # would stay "the last work" forever.
        done || $3 != me || $1 > now + 86400 { next }
        { b = $4; sub(/^refs\/(heads|remotes\/origin)\//, "", b) }
        b == m || b == "HEAD" { next }
        { print $1 "\t" $2 "\t" b "\t" $5; done = 1 }')"
  if [ -n "$last" ]; then
    IFS=$'\t' read -r when day other tip <<<"$last"
    # Commits on the local main not pushed yet are work on main too. A detached
    # HEAD is not: relevio's own close-out leaves one at the branch's last commit.
    on_main="$(git log -1 --fixed-strings --author="<$ME>" --format=%ct "$MAIN" ${HERE:+HEAD})"
    if [ "$when" -gt "${on_main:-0}" ]; then
      lane_measure "$other"
      if [ "$LANE_STATE" = open ]; then
        pick_handoff "$other" < <(handoffs_naming "$other" "$LANE_TIP" "refs/heads/$other")
        safe="$(relevio_safe "$other")"
        # An author's email is whatever the committer typed. Commits held by a
        # local branch are the user's own; ones seen only on the remote are not
        # vouched for.
        if git merge-base --is-ancestor "$tip" "refs/heads/$other" 2>/dev/null; then
          whose="(recommended) go on with $safe: the user's last work"
        else
          whose="go on with $safe: it is on the remote and not on this machine, its last commit carries the user's email, and only the user can say it is theirs"
        fi
        printf '\nFORK\n'
        echo "  1. $whose, from $day, with $(grep -c . <<<"$LANE_UNMERGED") commit(s) not on $(relevio_safe "$MAIN_NAME") yet"
        [ -z "$H_PATH" ] || show_handoff "$LANE_TIP"
        held="$(awk -F'\t' -v b="$other" '$2 == b { print $1; exit }' <<<"$FOLDERS")"
        [ -z "$held" ] || echo "  that branch is open in another folder, so it cannot be switched to here: open the session in $(relevio_safe "$held")"
        [ -z "$changed" ] || echo "  this folder has uncommitted files, so do not switch over them: that branch can be opened in a folder of its own (git worktree add)"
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
  mine="$(relevio_version | version_of)"
  latest="$(version_of <&3)"; exec 3<&-
  if [ -z "$mine" ]; then
    notice "this relevio carries no version, so it is old or incomplete: updating it is worth doing before real work."
  elif [ -z "$latest" ]; then
    notice "could not check whether relevio $mine is the latest version."
  elif awk -v a="$mine" -v b="$latest" 'BEGIN { split(a, x, "."); split(b, y, "."); for (i = 1; i <= 3; i++) if (x[i] + 0 != y[i] + 0) exit !(x[i] + 0 < y[i] + 0); exit 1 }'; then
    notice "relevio $mine is installed and $latest is out. The user updates it as the INSTALL CHANNEL line of the session start says."
  fi
fi
[ -z "$NOTICES" ] || printf '\nNOTICE\n%s' "$NOTICES"

# --- NEXT -------------------------------------------------------------------------
# Said here, not only in /kickoff, because a session may open without it.
printf '\nNEXT\n  before the first edit, see who else is on those files: bash "%s/relevio-trace.sh" <file> [<file> ...]\n' "$SCRIPTS"
[ -z "$changed" ] || echo "  leave the uncommitted files as they are: work alongside them, and never discard, stash or commit them"
