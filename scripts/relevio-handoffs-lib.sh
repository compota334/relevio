#!/usr/bin/env bash
# relevio: shared library for the handoff scripts (relevio-index.sh,
# relevio-trace.sh, relevio-open.sh, relevio-areas.sh, relevio-header.sh,
# relevio-migrate.sh).
# Source it, do not run it.
#
# Everything here is POSIX awk + bash 3.2 + git. No jq, no GNU-only flags,
# no `tac`, no `sort -V`, no `sed -i`, no `readlink -f`: the scripts run on
# Linux and on macOS with its stock bash 3.2 and BSD awk.
#
# The design rule is fail-loud: a malformed handoff header aborts the whole
# run naming the file and the field. Nothing is guessed, nothing is skipped
# silently, and no output file is touched until every header has parsed.

[ "${BASH_SOURCE[0]}" != "${0}" ] || {
  echo "relevio-handoffs-lib.sh is a library: run relevio-open.sh, relevio-index.sh, relevio-trace.sh, relevio-areas.sh, relevio-header.sh or relevio-migrate.sh instead." >&2
  exit 2
}

# The nine header fields, in canonical order. Order is NOT enforced when
# parsing (an agent may reorder without breaking the catalog); this list is
# what the parser requires to be present, what relevio-migrate.sh writes, and
# what the /handoff command documents.
RELEVIO_FIELDS="Session Date Dev Branch Commits Areas Resume Topics Summary"

# INVARIANT for every tab-separated record in these scripts: NO FIELD IS EVER
# EMPTY. Tab is an IFS *whitespace* character, so bash's `read` collapses runs
# of tabs into one delimiter and silently shifts every later field left. A
# record with an empty field is therefore misread, not merely blank. Where a
# value can legitimately be absent, emit RELEVIO_NONE and map it back after
# reading.
RELEVIO_NONE="-"

# Byte ordering everywhere. `sort` collates differently per locale, and the same
# commits must give the same index on every machine.
export LC_ALL=C

# A handoff's path. The date in front is what makes filename order chronological.
RELEVIO_HANDOFF_RE='docs/handoff/[0-9]{4}-[0-9]{2}-[0-9]{2}_[^/]+\.md'

# The version stamped in this install, or RELEVIO_NONE. The hooks sit beside
# the scripts in both install channels.
relevio_version() {
  sed -n 's/^# relevio v//p' "$(dirname "${BASH_SOURCE[0]}")/../hooks/session-start.sh" 2>/dev/null | head -1 | grep . || echo "$RELEVIO_NONE"
}

die() { echo "ERROR: $*" >&2; exit 2; }

# The repository root, from anywhere inside it (a worktree included).
relevio_top() {
  git rev-parse --show-toplevel 2>/dev/null \
    || die "not inside a git repository. relevio keeps its handoffs in git: run 'git init' in the project folder (or open the session inside the repository) and try again."
}

# Print a script's banner comment as its usage text. Derived from the file, so
# editing a banner can never leave the help truncated or over-long.
relevio_usage() {
  sed -n '2,/^[^#]/p' "$1" | sed -n 's/^# \{0,1\}//p'
}

# Join stdin lines into the catalog's list form, "a, b, c". One definition,
# because the parser splits Areas on the same separator.
join_csv() { paste -sd, - | sed 's/,/, /g'; }

# --- the integration branch -------------------------------------------------
# Everything the board reports (merged / open / ahead) is measured against
# this ref. There is no fallback to a guess: if it cannot be found, the run
# stops and says which ref it looked for and how to point it elsewhere.
# Precedence: an explicit --main, then the environment, then the project's own
# recorded answer, then the remote's default branch. The git-config step is
# what keeps a repo with no remote from having to be told again on every
# single run, and it is a setting rather than a guess: somebody decided it once
# and the repo remembers.
# Sets MAIN, the ref to compare with, and MAIN_NAME, the bare branch name behind
# it, whatever form the ref was given in (origin/x, upstream/x, @{u}, refs/...).
resolve_main() {
  MAIN_NAME=""
  load_refs
  MAIN="${1:-${RELEVIO_MAIN:-}}"
  [ -n "$MAIN" ] || MAIN="$(git config --get relevio.main 2>/dev/null || true)"
  # A repository with no commits at all has no branches to compare, so there
  # is no integration branch to find and no lane that could be open. This is
  # a real state (a brand new repo closing its first session), not a missing
  # ref: the catalog still gets built, the board is empty and says why.
  REPO_UNBORN=no
  if [ -z "$MAIN" ] && [ -z "$(git for-each-ref --count=1 refs/heads refs/remotes)" ]; then
    MAIN=""; REPO_UNBORN=yes
    return 0
  fi
  if [ -z "$MAIN" ]; then
    if git show-ref --verify -q refs/remotes/origin/main; then
      MAIN=origin/main
    elif MAIN="$(git symbolic-ref -q --short refs/remotes/origin/HEAD 2>/dev/null)" && [ -n "$MAIN" ]; then
      : # origin/HEAD told us the default branch
    else
      # `git branch --show-current` is empty on a detached HEAD, where
      # `rev-parse --abbrev-ref HEAD` would hand back the literal string "HEAD"
      # and invite the user to record it.
      RELEVIO_BRANCH_HINT="$(git branch --show-current 2>/dev/null || true)"
      # It ends up in a command to copy, and git allows shell syntax in names.
      RELEVIO_HINT_WHY="this checkout is not on a branch right now"
      case "$RELEVIO_BRANCH_HINT" in *[!A-Za-z0-9._/-]*)
        RELEVIO_BRANCH_HINT=""; RELEVIO_HINT_WHY="the branch you are on has special characters in its name" ;;
      esac
      if [ -n "$RELEVIO_BRANCH_HINT" ]; then
        RELEVIO_HINT_NOTE="
  (that is the branch you are on, and it is usually the right one.)
"
      else
        RELEVIO_BRANCH_HINT="<the name of your main branch>"
        RELEVIO_HINT_NOTE="
  ($RELEVIO_HINT_WHY, so relevio cannot suggest one:
  put the name of your project's main branch there.)
"
      fi
      if [ -z "$(git remote 2>/dev/null)" ]; then
        # No remote at all, so "fetch first" would be useless advice. Tell it
        # to record its own integration branch once, in the repo.
        die "relevio needs to know this project's MAIN branch: the one that holds
  the finished work, which the others are eventually merged into. It compares
  every branch against that one to tell open work from work that is already
  done, and it will not guess, because guessing wrong would report unfinished
  work as finished.

  This repository has no remote, so there is nowhere to read it from. Say it
  once and every future session in this project will use the answer:

    git config relevio.main $RELEVIO_BRANCH_HINT
$RELEVIO_HINT_NOTE
  That line is for a whole project. To answer for one run only, without
  recording anything, add --main <branch> to the command instead."
      fi
      die "relevio needs to know this project's MAIN branch: the one that holds
  the finished work, which the others are eventually merged into. It looked for
  refs/remotes/origin/main and there is none.

  If the remote simply has not been read yet, 'git fetch origin' may be all it
  takes. If this project's main branch has another name, say it once and every
  future session will use the answer:

    git config relevio.main origin/master

  That line is for a whole project. To answer for one run only, without
  recording anything, add --main <ref> to the command instead."
    fi
  fi
  # HEAD and its relatives resolve fine, which is exactly the danger: they mean
  # "wherever this checkout happens to be standing", so the board would compare
  # every branch against a different commit each day and report merged/open at
  # random. relevio's own close-out leaves worktrees on a detached HEAD, so this
  # is a normal state here, not an exotic one. Refuse the value whichever of the
  # three sources supplied it.
  case "$MAIN" in
    # @{u} / @{upstream} / @{push} are stable aliases for the branch's tracked
    # remote branch, which is exactly the kind of answer this setting wants.
    *@\{u\}|*@\{upstream\}|*@\{push\}) : ;;
    # Everything else with @{...} is a reflog: "where this ref pointed N steps
    # ago", which moves with every commit and every switch. It resolves without
    # complaint, so it has to be refused by name.
    HEAD|HEAD[~^]*|@|@[~^]*|*@\{*)
      die "relevio was told the main branch is '$MAIN', which is not a branch at
  all: it names wherever a checkout happens to be standing, or where a ref used
  to point, and both move as you work. Comparing against a moving target would
  report the same work as finished one day and unfinished the next.

  Name the branch itself, for example:

    git config relevio.main main

  (if it was recorded before, 'git config --unset relevio.main' clears it)." ;;
  esac
  git rev-parse --verify -q "$MAIN^{commit}" >/dev/null \
    || die "integration branch '$MAIN' does not resolve to a commit. It came from $(
         [ -n "${1:-}" ] && echo '--main' \
         || { [ -n "${RELEVIO_MAIN:-}" ] && echo 'RELEVIO_MAIN'; } \
         || echo 'git config relevio.main')."
  MAIN_NAME="$(git rev-parse --symbolic-full-name "$MAIN" 2>/dev/null || true)"
  case "$MAIN_NAME" in
    refs/heads/*) MAIN_NAME="${MAIN_NAME#refs/heads/}" ;;
    refs/remotes/*/*) MAIN_NAME="${MAIN_NAME#refs/remotes/*/}" ;;
    *) MAIN_NAME="$MAIN" ;;  # a tag or a commit: no branch carries that name
  esac
}

# --- finding the handoff files ---------------------------------------------
# One walk of every ref, resolving BOTH questions at once: which handoff paths
# exist anywhere in history, and which commit to read each of them from.
# --diff-filter=d excludes deletions, so the newest commit listed for a path is
# guaranteed to still carry the blob. Doing this per file instead would mean
# one full ref walk per handoff, which is the common case for a team whose
# handoffs live on each other's branches.
# Sets HANDOFF_REFS to "path<TAB>source<TAB>where<TAB>content hash" lines, sorted
# by path.
scan_handoffs() {
  local worktree pairs wt
  worktree="$( cd "$TOP" && ls docs/handoff/*.md 2>/dev/null | grep -E "^$RELEVIO_HANDOFF_RE\$" || true )"
  # The records below are separated by control characters, so a name holding one
  # could pass for several fields. Refused before any record is built.
  ! grep -q '[[:cntrl:]]' <<<"$worktree" \
    || die "a file in docs/handoff has a control character in its name. Rename it: only letters, digits, '.', '_' and '-' are allowed after the date."

  # Every handoff at the TIP of every ref, as "path<TAB>blob".
  #
  # Tips, not history: an older version of a handoff is superseded by the
  # branch that carries it, so walking history would resurrect pre-edit copies
  # as if they were separate sessions.
  #
  # Per ref rather than per path: two devs on two branches routinely choose the
  # same filename, since it is only the date plus a title slug and neither can
  # see the other's branch. Collapsing by path would drop one of those
  # sessions, and with it its whole lane, which is the one thing this index
  # must never do. Deduping by (path, blob) instead means the same handoff seen
  # from five refs collapses to one row, while two different handoffs sharing a
  # filename both survive, told apart by their Branch and Dev columns.
  # ONE ref per branch NAME, remote-tracking preferred (branch_tip's rule, for
  # the same reason: the remote is what the team can see). Scanning both
  # refs/heads/x and refs/remotes/origin/x would resurrect the older side of a
  # stale local branch as though it were a second session.
  # The optional quotes: git prints a path holding non-ASCII or control bytes
  # quoted and escaped. Such a name must reach parse_header, whose filename
  # whitelist refuses it out loud, instead of failing this match and dropping
  # out of the catalog without a word.
  pairs="$(
    { git for-each-ref --format='%(refname:short)' refs/heads
      git for-each-ref --format='%(refname:short)' refs/remotes/origin | sed 's|^origin/||'
    } 2>/dev/null | sort -u \
      | while IFS= read -r b; do
          [ -n "$b" ] && [ "$b" != HEAD ] || continue
          r="$(branch_tip "$b")"
          [ -n "$r" ] || continue
          git ls-tree -r "$r" -- docs/handoff/ 2>/dev/null \
            | awk -v b="$b" '$2 == "blob" { oid = $3; sub(/^[^	]*	/, ""); print $0 "	" oid "	" b }'
        done \
      | grep -E '^"?'"$RELEVIO_HANDOFF_RE"'"?	' || true
  )"

  # A handoff being written right now exists only in the working tree:
  # /handoff regenerates the index before it commits.
  #
  # Every line becomes "path<TAB>source<TAB>key<TAB>where": source is how to
  # read it (the sentinel for the working tree, a blob oid for a ref), key is
  # the content hash the dedupe runs on, and where names the branch it was
  # found on. "where" exists for the error messages: a handoff that fails on a
  # stale branch must be reported THERE, because the copy of the same file in
  # the user's own checkout is usually fine, and an error pointing at a file
  # that looks correct is an error nobody can act on. No field is ever empty
  # (see the RELEVIO_NONE invariant).
  wt=""
  if [ -n "$worktree" ]; then
    # paste's default delimiter is a tab and awk's "\t" is one everywhere, so
    # nothing here leans on sed's GNU-only reading of "\t".
    wt="$(paste <(printf '%s\n' "$worktree") \
                <(cd "$TOP" && printf '%s\n' "$worktree" | git hash-object --stdin-paths) \
      | awk -F'\t' -v none="$RELEVIO_NONE" '{ print $1 "\t" none "\t" $2 "\tworking tree" }')"
  fi

  # Working-tree entries first, so identical content on disk wins over a ref
  # copy and is read from disk. Note what is NOT done here: a path present in
  # the working tree does not suppress OTHER content at the same path, because
  # that other content may be a different dev's session under the same name.
  HANDOFF_REFS="$(
    { [ -n "$wt" ] && printf '%s\n' "$wt"
      [ -n "$pairs" ] && printf '%s\n' "$pairs" | awk -F'\t' 'NF == 3 { print $1 "\t" $2 "\t" $2 "\t" $3 }'
      true; } \
      | awk -F'\t' 'NF == 4 && $3 != "" && !seen[$1 FS $3]++ { print $1 "\t" $2 "\t" $4 "\t" $3 }' \
      | sort -t"$(printf '\t')" -k1,1 -s
  )"
}

# --- the header parser ------------------------------------------------------
# Handoffs are written by other people, on other branches, and both the index
# and the error messages below end up in an agent's context. So nothing a
# handoff contains is ever echoed back in an error: the messages name the
# file, the line or the field, and the reason, never the offending value. A
# planted line must not reach the agent in the voice of relevio's own tooling.
#
# A path or branch name made printable for a message: anything outside a
# plain filename alphabet becomes "?".
relevio_safe() { printf '%s' "${1//[!A-Za-z0-9._\/ -]/?}"; }

# Characters that hide or disguise text from a human reader while the model
# still reads them, as bytes (the parser runs under LC_ALL=C):
#   U+200B zero-width space, U+2028 and U+2029 line and paragraph separators
#   (they break a line where a reviewer's editor shows none), U+202A-U+202E and U+2066-U+2069 bidirectional
#   controls (they reorder what a reviewer sees), U+2060 word joiner, U+FEFF
#   zero-width no-break space, U+E0000-U+E007F tag characters (invisible ASCII
#   look-alikes, the "ASCII smuggling" channel), and the C1 controls.
# Left out on purpose: U+200C and U+200D (ZWNJ and ZWJ), which real text needs
# (emoji sequences, several scripts) and which cannot carry text by themselves.
RELEVIO_HIDDEN='\342\200[\213\250-\256]|\342\201[\240\246-\251]|\357\273\277|\363\240[\200-\201]|\302[\200-\237]'

# Reads a handoff on stdin, prints ONE tab-separated record on stdout:
#   path  date  session  dev  branch  areas  commits  topics  summary  resume
# Exit 2 with "ERROR: <path>: <field>: <reason>" on stderr otherwise.
parse_header() {
  local label="$1" safe rec date branch
  safe="$(relevio_safe "$label")"
  # The filename reaches commands the agent runs (the kickoff reads a handoff
  # by name), and git allows names such as "x$(cmd).md". A whitelist, so a
  # name can never carry shell syntax, quotes or invisible characters.
  case "${label##*/}" in
    *[!A-Za-z0-9._-]*)
      echo "ERROR: $safe: filename: only letters, digits, '.', '_' and '-' are allowed after the date (rename the file)" >&2
      return 2 ;;
  esac
  rec="$(awk -v F="$safe" -v fields="$RELEVIO_FIELDS" -v hidden="$RELEVIO_HIDDEN" '
    function fail(m) { printf("ERROR: %s: %s\n", F, m) > "/dev/stderr"; failed = 1; exit 2 }
    BEGIN { n = split(fields, want, " "); for (i = 1; i <= n; i++) allowed[want[i]] = 1 }
    # The body is not parsed, but it is read by the next agent just the same,
    # so it gets the same hidden-text check as the header. Tab and CR are the
    # only control characters a text file legitimately carries.
    body {
      if ($0 ~ hidden) fail("line " NR " contains an invisible or bidirectional Unicode character, which can hide text from a human reader")
      l = $0; gsub(/[\t\r]/, "", l)
      if (l ~ /[[:cntrl:]]/) fail("line " NR " contains a control character")
      next
    }
    /^[ \t\r]*$/ { body = 1; next }
    {
      if (NR > 20) fail("header block not terminated by a blank line within 20 lines")
      line = $0
      sub(/[ \t\r]+$/, "", line)      # trailing whitespace carries no meaning
      if (line ~ hidden) fail("line " NR " contains an invisible or bidirectional Unicode character, which can hide text from a human reader")
      if (line !~ /^[A-Za-z]+: .+$/)
        fail("line " NR " is not \"Key: value\"")
      k = line; sub(/:.*/, "", k)
      # Checked first, so that every message below names a known field: an
      # unknown key is text from the handoff, and is never repeated back.
      if (!(k in allowed)) fail("line " NR " has an unknown header field (allowed: " fields ")")
      v = line; sub(/^[A-Za-z]+: /, "", v)
      if (v ~ /^[ \t]/) fail(k ": value starts with whitespace (one space after the colon, and no wrapped lines)")
      if (v ~ /\t/)     fail(k ": value contains a tab")
      if (v ~ /[[:cntrl:]]/) fail(k ": value contains a control character")
      if (v ~ /\|/)     fail(k ": value contains \"|\", which would break the index table")
      # relevio-header.sh prints these for the agent to replace.
      if (v ~ /^<fill in/) fail(k ": still holds the \"<fill in: ...>\" placeholder from relevio-header.sh")
      if (k in seen)    fail(k ": duplicated")
      seen[k] = 1; val[k] = v
    }
    END {
      # fail() exits; inside END that ends the program, and inside a rule it
      # jumps here, which is what this one guard catches.
      if (failed) exit 2
      # End of input ends the header just as a blank line does: a handoff that
      # is only a header is bare, not malformed, and refusing it would mean
      # reporting a missing newline as a broken file.
      for (i = 1; i <= n; i++)
        if (!(want[i] in seen)) {
          if (want[i] == "Areas")
            fail("missing field Areas: this header predates relevio v0.22. Run relevio-migrate.sh to convert it (it derives Areas from the commit range).")
          fail("missing field " want[i])
        }
      if (val["Date"] !~ /^[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]$/)
        fail("Date: is not YYYY-MM-DD")
      if (val["Branch"] ~ /^(origin|refs)\//)
        fail("Branch: must be a bare branch name, not a ref path such as origin/x")
      if (val["Branch"] ~ /[ ()]/)
        fail("Branch: must be a bare branch name, with no spaces or parentheses; move the explanation into the body. A header written before relevio v0.22 is converted by relevio-migrate.sh.")
      if (val["Commits"] != "none") {
        if (val["Commits"] !~ /^[0-9a-f]+\.\.[0-9a-f]+$/)
          fail("Commits: must be <first>..<last> with bare hashes, or exactly \"none\" (a suffix such as \"(10 commits)\" is the pre-v0.22 form: run relevio-migrate.sh)")
        i = index(val["Commits"], "..")
        a = substr(val["Commits"], 1, i - 1); b = substr(val["Commits"], i + 2)
        if (length(a) < 7 || length(a) > 40 || length(b) < 7 || length(b) > 40)
          fail("Commits: hashes must be 7 to 40 hex characters")
      }
      if (val["Areas"] != "none") {
        m = split(val["Areas"], items, ",")
        for (j = 1; j <= m; j++) {
          it = items[j]; sub(/^[ \t]+/, "", it); sub(/[ \t]+$/, "", it)
          if (it == "") fail("Areas: item " j " is empty (a stray comma?)")
          if (it ~ /^\//) fail("Areas: item " j " must be a path relative to the repository root")
          # No whitelist on the item itself. Areas are real folder names, and
          # real folders are called "backend chacras" or "diseño":
          # relevio-areas.sh derives them from git and was producing values
          # this parser then rejected. What breaks anything is already refused
          # for every field above (tab, "|", control and hidden characters),
          # and the comma is the item separator.
        }
      }
      printf("%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", F, val["Date"], val["Session"],
             val["Dev"], val["Branch"], val["Areas"], val["Commits"], val["Topics"],
             val["Summary"], val["Resume"])
    }')" || return 2
  [ -n "$rec" ] || return 2

  # Two checks awk cannot make on its own.
  IFS='	' read -r _ date _ _ branch _ <<EOF
$rec
EOF
  case "${label##*/}" in
    "$date"_*) : ;;
    *) echo "ERROR: $safe: Date: disagrees with the filename (the catalog is ordered by filename, so they must match)" >&2; return 2 ;;
  esac
  # Names made only of plain words are always valid; git is asked about the rest.
  [[ "$branch" != HEAD && "$branch" =~ ^[A-Za-z0-9][A-Za-z0-9_-]*(/[A-Za-z0-9][A-Za-z0-9_-]*)*$ ]] \
    || git check-ref-format --branch "$branch" >/dev/null 2>&1 \
    || { echo "ERROR: $safe: Branch: is not a valid git branch name" >&2; return 2; }
  printf '%s\n' "$rec"
}

# --- the catalog ------------------------------------------------------------
# CATALOG holds one tab-separated record per handoff, ordered by filename
# (which starts with the date, so it is chronological). Any parse failure
# aborts the whole load: a partial catalog would silently drop a session.
# Was this exact content once the integration branch's version of this file,
# since replaced there? True means the copy is simply out of date. Only a ref
# copy qualifies (the caller checks), and never the integration branch's own
# current version: that one failing is a real failure.
replaced_on_main() {  # $1 = path, $2 = blob oid
  local now
  [ "$REPO_UNBORN" = yes ] && return 1
  now="$(git rev-parse -q --verify "$MAIN:$1" 2>/dev/null)" || return 1
  [ "$now" != "$2" ] || return 1
  # --raw lists ":oldmode newmode oldsha newsha status" for every change to
  # the path on the integration branch's history; a match in either sha
  # column means the content was once there.
  git log "$MAIN" --no-abbrev --format= --raw -- "$1" 2>/dev/null \
    | awk -v b="$2" '$3 == b || $4 == b { found = 1 } END { exit !found }'
}

# Is a malformed copy this checkout's own problem? It is when it sits in the
# working tree, at the tip of the branch checked out here, or on the
# integration branch: those are the copies this user can fix, and the run stops
# until they do. A copy that exists only on somebody else's branch is theirs.
# Stopping for it used to freeze the board for a whole team over one
# developer's slip, so it is left out of the catalog and LISTED instead (the
# index renders it under "Needs fixing"): visible, never silent, and not a
# reason to block everyone else.
handoff_is_ours() {  # $1 path  $2 blob, or RELEVIO_NONE for the working tree  $3 branch found on
  local here
  [ "$2" = "$RELEVIO_NONE" ] && return 0
  here="$(git branch --show-current 2>/dev/null || true)"
  [ -n "$here" ] && [ "$3" = "$here" ] && return 0
  [ "$REPO_UNBORN" != yes ] && [ "$3" = "$MAIN_NAME" ] && return 0
  # The scan records ONE branch per distinct content, so the same broken copy
  # may also sit here or on the integration branch under another name.
  [ "$(git rev-parse -q --verify "HEAD:$1" 2>/dev/null)" = "$2" ] && return 0
  [ "$REPO_UNBORN" != yes ] && [ "$(git rev-parse -q --verify "$MAIN:$1" 2>/dev/null)" = "$2" ] && return 0
  return 1
}

read_handoff() {  # $1 path  $2 blob, or RELEVIO_NONE for the working tree
  if [ "$2" = "$RELEVIO_NONE" ]; then cat "$TOP/$1"; else git cat-file blob "$2"; fi
}

# What relevio remembers about this clone, shared by all its worktrees: inside
# .git, so nothing here is ever committed, and all of it can be deleted.
relevio_state_dir() { printf '%s/relevio' "$(cd "$(git rev-parse --git-common-dir)" && pwd)"; }

# --- the parse cache --------------------------------------------------------
# Parsing one handoff costs a few processes, and a project with a thousand of
# them paid that on every run. git already names each version of a file by its
# content, so a version parsed once is never parsed again. One line per version:
#   path US hash US ok US record US .     or    path US hash US bad US identity US reason US .
# The file starts with the hash of this library: a changed parser starts over.
# It is a copy, never the truth: a line that is not whole counts as missing, and
# with no file, or one that cannot be written, everything is parsed again and the
# result is the same.
US=$'\037'
parse_cached() {  # sets PARSED, one line per HANDOFF_REFS entry not repeated
  local dir file stamp known="" missing p c where key content out fid new=""
  dir="$(relevio_state_dir)"; file="$dir/handoffs.cache"
  stamp="$(git hash-object --no-filters "${BASH_SOURCE[0]}")"
  if [ -f "$file" ] && [ -r "$file" ]; then
    known="$(cat "$file")"
    if [ "${known%%$'\n'*}" = "$stamp" ]; then
      known="$(awk -F"$US" '
        NR == 1 || $NF != "." { next }
        $3 == "ok"  { if (NF != 5 || split($4, f, "\t") != 10) next; for (i in f) if (f[i] == "") next }
        $3 == "bad" { if (NF != 6 || $5 == "") next }
        $3 == "ok" || $3 == "bad" { print substr($0, 1, length($0) - 2) }' <<<"$known")"
    else known=""; fi
  fi
  missing="$(awk -F'\t' -v us="$US" '
    FNR == NR { split($0, k, us); have[k[1] us k[2]] = 1; next }
    !(($1 us $4) in have) && !seen[$1 us $4]++' <(printf '%s\n' "$known") <(printf '%s\n' "$HANDOFF_REFS"))"
  while IFS=$'\t' read -r p c where key; do
    [ -n "$p" ] || continue
    content="$(read_handoff "$p" "$c")" || exit 2
    # parse_header prints the record on stdout OR the reason on stderr, never
    # both, so one capture serves for either outcome. An `if`, not a bare
    # assignment: under `set -e` a failing substitution would abort the run
    # before the failure could be judged.
    if out="$(printf '%s\n' "$content" | parse_header "$p" 2>&1)"; then
      new="${new}${p}${US}${key}${US}ok${US}${out}
"
    else
      # The copy's identity, read leniently, since the strict parse refused it.
      fid="$(printf '%s\n' "$content" | awk '
        /^[ \t]*$/ { exit }
        { l = $0; sub(/[ \t]+$/, "", l); gsub(/[[:cntrl:]]/, "?", l) }
        index(l, "Date: ")    == 1 { d = substr(l, 7) }
        index(l, "Session: ") == 1 { s = substr(l, 10) }
        index(l, "Dev: ")     == 1 { v = substr(l, 6) }
        END { printf("%s\t%s\t%s", d, s, v) }')"
      new="${new}${p}${US}${key}${US}bad${US}${fid}${US}${out}
"
    fi
  done <<<"$missing"
  # Only what the refs still hold is kept, so the file does not grow forever.
  PARSED="$(awk -F"$US" '
    FNR == NR { split($0, r, "\t"); want[r[1] FS r[4]] = 1; next }
    ($1 FS $2) in want && !seen[$1 FS $2]++' <(printf '%s\n' "$HANDOFF_REFS") <(printf '%s\n%s' "$known" "$new"))"
  [ -n "$new" ] || return 0
  { mkdir -p "$dir" && [ ! -d "$file" ] && { printf '%s\n' "$stamp"; sed "s/\$/$US./" <<<"$PARSED"; } > "$file.$$" && mv "$file.$$" "$file"; } 2>/dev/null || rm -f "$file.$$" 2>/dev/null || true
}

# Does any handoff, on any branch or not committed yet, name session $1 as its
# own? Every ref is searched: a handoff lives on the branch that wrote it, which
# is not always the one the session ended on. hooks/session-start.sh asks the
# same question (it cannot source this file) and must give the same answer.
# The lines are collected once: searching every branch per session took minutes.
handoff_names_session() {
  local refs
  if [ -z "${RELEVIO_RESUMES+set}" ]; then
    refs="$(git for-each-ref --format='%(refname)' refs/heads refs/remotes)"
    # shellcheck disable=SC2086  # one argument per ref
    RELEVIO_RESUMES="$(grep -hsE '^Resume: ' "$TOP"/docs/handoff/[0-9]*_*.md
      [ -z "$refs" ] || git grep -hE '^Resume: ' $refs -- docs/handoff/ 2>/dev/null
      true)"
  fi
  grep -qF -- "$1" <<<"$RELEVIO_RESUMES"
}

load_catalog() {
  # Unit separator (0x1F) between the fields of a failure record. Not tab:
  # tab is IFS whitespace, so an empty field would collapse and shift.
  local p c where fid err idents parsed_paths joined
  local bad="" shown="" fatal=0 d rest ses dev
  scan_handoffs
  CATALOG=""
  CATALOG_COUNT=0
  # Copies left out because a newer copy of the same handoff was indexed.
  # Counted and shown by relevio-index.sh: skipping them is correct, skipping
  # them where nobody can see it is how the index once hid 63 sessions.
  SUPERSEDED=0
  # Malformed handoffs that only exist on other developers' branches: left out
  # of the catalog and listed by the caller, never fatal (see handoff_is_ours).
  NEEDS_FIX=""
  NEEDS_FIX_COUNT=0
  [ -n "$HANDOFF_REFS" ] || return 0
  parse_cached
  # One line per entry, in HANDOFF_REFS order: "c" a session for the catalog,
  # "p" a path that parsed somewhere, "b" a copy that failed.
  #
  # A session is identified by its date, its conversation name and its dev.
  # Two devs who happen to choose the same filename on different branches
  # differ here and both belong in the catalog; the same session found at
  # five branch tips, or in a pre- and a post-migration copy, does not.
  joined="$(awk -v us="$US" '
    FNR == NR { split($0, k, us); id = k[1] us k[2]; body[id] = substr($0, length(id) + 2); next }
    { split($0, r, "\t"); v = body[r[1] us r[4]]; split(v, k, us)
      if (k[1] == "ok") {
        print "p" us r[1]
        split(k[2], f, "\t")
        if (!seen[f[2] "\t" f[3] "\t" f[4]]++) print "c" us k[2]
      } else print "b" us k[2] us r[1] us r[2] us r[3] us k[3] }' \
    <(printf '%s\n' "$PARSED") <(printf '%s\n' "$HANDOFF_REFS"))"
  CATALOG="$(sed -n "s/^c$US//p" <<<"$joined")"
  if [ -n "$CATALOG" ]; then
    CATALOG_COUNT="$(grep -c '' <<<"$CATALOG")"
    CATALOG="$CATALOG
"
  fi
  # Copies that failed are not fatal yet: the same handoff sits at several
  # branch tips, and a stale branch may still carry an old copy of a session
  # that has since been migrated. Decided below, with every copy seen.
  bad="$(sed -n "s/^b$US//p" <<<"$joined")"
  if [ -n "$bad" ]; then
    idents="$(printf '%s' "$CATALOG" | cut -f2,3,4 | sed 's/^/</; s/$/>/')"
    parsed_paths="$(sed -n "s/^p$US//p" <<<"$joined" | sort -u | sed 's/^/</; s/$/>/')"
  fi

  # Judge every copy that failed. A failing copy is EXCUSED, meaning it is an
  # older copy of a handoff that was indexed from a newer one, when:
  #   - its session identity (date, session, dev) matches an indexed session:
  #     the same session in an older format, e.g. before its migration; or
  #   - it has no complete identity at all AND the same file was indexed from
  #     another branch. A handoff with no Date/Session/Dev lines predates
  #     relevio's metadata header entirely ("# Handoff - PROJECT - DATE"), so
  #     identity cannot be compared, and a file that old cannot be some other
  #     dev's current session, since every relevio handoff has those lines.
  #     This is the case that broke a real repo whose stale branches held 434
  #     such copies of already-migrated handoffs.
  #   - this exact content was once the integration branch's version of the
  #     file, and the integration branch has since replaced it. That is the
  #     literal definition of an outdated copy, and git answers it exactly, so
  #     nothing has to be guessed from the shape of the header. It catches a
  #     half-migrated copy whose identity no longer matches, e.g. "Dev: Enzo B"
  #     left on a release branch after main normalized it to "Dev: ENZO".
  # Anything else is a real malformed handoff. If it is ours (handoff_is_ours),
# report it and write nothing; if it lives only on another developer's
# branch, list it in NEEDS_FIX and carry on.
  # A modern copy with a complete identity is never excused by path alone:
  # a different dev's session that merely shares the filename was never on
  # the integration branch, so none of these rules can hide it.
  #
  # This loop reads a heredoc on purpose. It was a pipeline ending in
  # `| grep -q FATAL && exit 2`, which under `set -o pipefail` failed OPEN:
  # grep -q stops at the first match, the loop still writing dies of SIGPIPE,
  # and the exit never runs. Fail-loud must not depend on how many things are
  # wrong.
  if [ -n "$bad" ]; then
    while IFS="$US" read -r fid p c where err; do
      [ -n "$err" ] || continue
      case "$idents" in *"<$fid>"*) SUPERSEDED=$((SUPERSEDED + 1)); continue ;; esac
      # Split the identity by parameter expansion, not IFS: an empty field
      # would collapse under IFS=tab and shift the others.
      d="${fid%%$'\t'*}"; rest="${fid#*$'\t'}"; ses="${rest%%$'\t'*}"; dev="${rest#*$'\t'}"
      if [ -z "$d" ] || [ -z "$ses" ] || [ -z "$dev" ]; then
        case "$parsed_paths" in *"<$p>"*) SUPERSEDED=$((SUPERSEDED + 1)); continue ;; esac
      fi
      if [ "$c" != "$RELEVIO_NONE" ] && replaced_on_main "$p" "$c"; then
        SUPERSEDED=$((SUPERSEDED + 1)); continue
      fi
      # Name the branch. The copy of this file in the user's own checkout is
      # often fine, and an error pointing at a file that looks correct is one
      # nobody can act on.
      # parse_header names the file in its printable form, so the match does too.
      [ "$where" = "working tree" ] \
        || err="${err/"$(relevio_safe "$p")":/$(relevio_safe "$p") (on branch $(relevio_safe "$where")):}"
      case "$shown" in *"<$err>"*) continue ;; esac
      shown="$shown<$err>"
      if [ -z "$d" ] && [ -z "$ses" ] && [ -z "$dev" ]; then
        err="$err (it has no relevio metadata header at all, so it predates relevio's format and no indexed copy supersedes it: give it a header by hand, or remove it)"
      fi
      if handoff_is_ours "$p" "$c" "$where"; then
        printf '%s\n' "$err" >&2
        fatal=1
      else
        NEEDS_FIX="${NEEDS_FIX}${err}
"
        NEEDS_FIX_COUNT=$((NEEDS_FIX_COUNT + 1))
      fi
    done <<EOF
$bad
EOF
  fi
  [ "$fatal" -eq 0 ] || exit 2
  return 0
}

# --- branches ---------------------------------------------------------------
# The ref to measure a branch by. The remote-tracking ref wins when it exists,
# because that is the branch the rest of the team can actually see; a
# local-only branch still counts as a lane (flagged as such), and a branch
# that exists nowhere is gone. The one exception is a local branch that is
# strictly ahead of its remote: it holds everything the team can see plus work
# not pushed yet, and measuring the remote copy hid that work from its own
# author. A local copy that is behind, or diverged (rebased elsewhere), loses.
#
# Asked once per branch by every script, so it reads the list of refs that
# resolve_main loaded instead of starting git several times per branch.
load_refs() {
  RELEVIO_REFS="
$(git for-each-ref --format='%(refname) %(objectname)' refs/heads refs/remotes/origin 2>/dev/null)
"
}
# Cut from the end, not from the start: "#*pattern" tries every prefix again, and
# with a few hundred branches one lookup took seconds.
ref_id() {  # sets REF_ID to the commit of ref $1, or to nothing
  local before="${RELEVIO_REFS%%"
$1 "*}"
  REF_ID=""
  [ "${#before}" -lt "${#RELEVIO_REFS}" ] || return 0
  REF_ID="${RELEVIO_REFS:$((${#before} + ${#1} + 2)):70}"
  REF_ID="${REF_ID%%"
"*}"
}
branch_tip() {
  local here there
  ref_id "refs/heads/$1"; here="$REF_ID"
  ref_id "refs/remotes/origin/$1"; there="$REF_ID"
  if [ -z "$there" ]; then echo "${here:+$1}"; return 0; fi
  if [ -n "$here" ] && [ "$here" != "$there" ] && git merge-base --is-ancestor "$there" "$here" 2>/dev/null; then
    echo "$1"; return 0
  fi
  echo "origin/$1"
}

# lane_measure <branch>: the single definition of what an active lane is. The
# board keeps the `open` ones and counts their unmerged commits, the trace
# labels every row with the state; two copies of this decision would let the
# board and the trace disagree about the same branch, which is the one thing
# a board must never do. Sets three globals instead of printing, so it is
# called directly, never inside $( ) (where a die would end only a subshell):
#   LANE_STATE     gone | merged | open
#   LANE_TIP       the ref measured (empty when gone)
#   LANE_UNMERGED  the branch's commits whose change is not on main, one hash
#                  per line (empty unless open; commits that change nothing
#                  are never in it)
# Merged is measured by content (`git cherry`, a patch-id per commit), not by
# hash: a PR merged by rebase lands every commit on main under a NEW hash, and
# an ancestry test alone reported the branch open forever. Merge commits are
# not counted (cherry skips them): a merge from main is main's work. An
# ancestor of main is merged without computing patch-ids, which is the common
# case and the cheap one for an old branch far behind main.
# Known limit: a squash merge folds the commits into one patch that matches
# none of them, so a squashed branch still counts as open.
lane_measure() {
  LANE_STATE=gone; LANE_TIP=""; LANE_UNMERGED=""
  [ "$REPO_UNBORN" = yes ] && return 0
  # Most branches of an old project are gone: answered without a process.
  case "$RELEVIO_REFS" in *"
refs/heads/$1 "*|*"
refs/remotes/origin/$1 "*) ;; *) return 0 ;; esac
  LANE_TIP="$(branch_tip "$1")"
  [ -n "$LANE_TIP" ] || return 0
  unmerged_commits "$LANE_TIP"
  LANE_UNMERGED="$UNMERGED"
  LANE_STATE=merged
  [ -z "$LANE_UNMERGED" ] || LANE_STATE=open
}

# Sets UNMERGED to the commits of ref $1 whose change is not on main, as
# lane_measure defines it. Called directly, never inside $( ), like it.
unmerged_commits() {
  local c h rc
  UNMERGED=""
  git merge-base --is-ancestor "$1" "$MAIN" 2>/dev/null && return 0
  c="$(git cherry "$MAIN" "$1" 2>/dev/null)" || die "git cherry could not compare $(relevio_safe "$1") with $MAIN."
  for h in $(awk '$1 == "+" { print $2 }' <<<"$c"); do
    # An empty commit (--allow-empty) has no patch-id, so cherry always lists
    # it; it carries no change, so nothing of it can be missing from main.
    # --quiet still prints the commit id of a single-commit diff-tree, and
    # this runs inside board_rows' output: silence it.
    rc=0; git diff-tree --quiet --no-commit-id --root -r "$h" >/dev/null || rc=$?
    case "$rc" in
      0) continue ;;
      1) UNMERGED="${UNMERGED}${h}
" ;;
      *) die "git diff-tree could not read commit $h of $(relevio_safe "$1")." ;;
    esac
  done
}

# The devs who closed a session on a branch, as "ANA, NICO".
devs_of() {
  printf '%s' "$CATALOG" | awk -F'\t' -v b="$1" '$5 == b { print $4 }' | sort -u | join_csv
}

# `Commits: a..b` names an INCLUSIVE range: the session's first commit is `a`.
# git's `a..b` excludes `a`, so every lookup resolves it as `a^..b` (or just
# `b` when `a` is a root commit). Prints nothing when the hashes no longer
# resolve, which happens after a rebase or a squash merge.
range_of() {
  local c="$1" first last
  [ "$c" = "none" ] && return 0
  first="${c%%..*}"; last="${c##*..}"
  git rev-parse --verify -q "$first^{commit}" >/dev/null 2>&1 || return 0
  git rev-parse --verify -q "$last^{commit}"  >/dev/null 2>&1 || return 0
  if git rev-parse --verify -q "$first^{commit}^" >/dev/null 2>&1; then
    echo "$first^..$last"
  else
    echo "$last"
  fi
}

# The paths a commit range touched, as an Areas value. The single definition of
# that derivation: relevio-header.sh calls it at close-out and relevio-areas.sh
# exposes it for fixing a header by hand, so nobody re-types the pipeline, drops
# the `^` and silently loses the session's own first commit. Returns 1 when the range no longer
# resolves, so the caller can report it instead of inventing a value.
areas_for_range() {
  local range
  [ "$1" = none ] && { echo none; return 0; }
  range="$(range_of "$1")"
  [ -n "$range" ] || return 1
  git log --format= --name-only "$range" 2>/dev/null | areas_from_paths
}

# The same value for an explicit list of commits (as arguments), which is what
# relevio-header.sh has: a session's own commits are not always a contiguous
# range, since a teammate's commit pulled in mid-session sits between them.
areas_for_commits() {
  [ $# -gt 0 ] || { echo none; return 0; }
  git log --no-walk=unsorted --format= --name-only "$@" 2>/dev/null | areas_from_paths
}

# Changed paths on stdin -> the Areas value. One collapse rule for both callers.
areas_from_paths() {
  local a
  a="$(cut -d/ -f1-2 | sort -u | grep -v '^$' || true)"
  # A session that touched dozens of files makes an unreadable row; those
  # collapse to their top-level directory.
  if [ "$(printf '%s\n' "$a" | grep -c '')" -gt 12 ]; then
    a="$(printf '%s\n' "$a" | cut -d/ -f1 | sort -u)"
  fi
  a="$(printf '%s' "$a" | join_csv)"
  printf '%s\n' "${a:-none}"
}

# The distinct branches in the catalog, minus the integration branch itself.
catalog_branches() {
  printf '%s' "$CATALOG" | awk -F'\t' -v m="$MAIN_NAME" '$5 != "" && $5 != m { print $5 }' | sort -u
}

# One tab-separated board row per ACTIVE lane:
#   branch  devs  last_date  last_file  areas  ahead  note
# Merged and deleted branches drop off by design: the board answers "what is
# open right now", the catalog keeps the history.
board_rows() {
  local b ahead areas last note rows=""
  for b in $(catalog_branches); do
    lane_measure "$b"
    [ "$LANE_STATE" = open ] || continue
    ahead="$(grep -c . <<<"$LANE_UNMERGED")"
    # One pass for both fields of the branch's last record.
    last="$(printf '%s' "$CATALOG" | awk -F'\t' -v b="$b" '$5 == b { d = $2; p = $1 } END { sub(/.*\//, "", p); print d "\t" p }')"
    # The board is meant to be scanned, so a lane that touched thirty paths
    # shows the first few and says how many it left out; the catalog row below
    # still carries the full list.
    areas="$(printf '%s' "$CATALOG" | awk -F'\t' -v b="$b" '$5 == b && $6 != "none" { print $6 }' \
      | tr ',' '\n' | sed 's/^ *//; s/ *$//' | grep -v '^$' | sort -u \
      | awk 'NR <= 6 { out = (NR == 1 ? $0 : out ", " $0) }
             END { if (NR == 0) print "none"; else print (NR > 6 ? out ", +" NR - 6 " more" : out) }')"
    case "$LANE_TIP" in
      origin/*) note="" ;;
      *) note="local only"; ! git show-ref --verify -q "refs/remotes/origin/$b" || note="commits not pushed" ;;
    esac
    rows="${rows}${b}	$(devs_of "$b")	${last}	${areas}	${ahead}	${note}
"
  done
  # Most recent lane first: the board is read top-down.
  printf '%s' "$rows" | grep -v '^$' | sort -t'	' -k3,3r -k1,1 || true
}
