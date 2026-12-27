#!/bin/bash
# relevio v0.25.4
# relevio: context warning for the agent.
# The model is blind to its own window %: this hook un-blinds it by reading the
# usage from the transcript and injecting a notice via additionalContext
# (PostToolUse). Each band warns ONCE per session and window size.
#
# DESIGN RULE (anti-anticipation): every instruction travels WITH the event
# that triggers it, never before. The checkpoints are a bare number with no
# talk of closing (a negation like "not a close signal" still plants the
# idea); the soft message frames the moment as the session's sweet spot (max
# understanding loaded + plenty of room) without asking for the handoff; the
# hard message carries the FULL close-out checklist, because it is the first
# time the agent needs it. An agent that learns the close-out early starts
# anticipating it (observed: sessions closing at 60% because they knew a
# warning existed at 70%).
#
# Every percentage message states used AND free tokens: agents that only see
# a percentage overestimate how full they are (observed: an agent at 30%
# recommending closure "to be safe"); the absolute free count makes the
# remaining room concrete. The window is never presented as a reason to act:
# the task decides, the hook only informs, and instructions arrive only in
# the message of the band that needs them.
#
# The usage is read by ONE READER PER HOST AGENT (Claude Code: the session's
# JSONL transcript; ZCode: its local SQLite usage table), and everything from
# the window table down is shared. A host relevio cannot read at all fails
# loud, once, instead of leaving the agent waiting for reports forever.
#
# Two modes, chosen by whether the model's window size is known:
#
# PERCENTAGE mode (window size known -- see resolution below). Bands:
# informational checkpoints every 10% from 10 to 60%, soft/hard close-out
# thresholds (default 70,80; CLAUDE_CONTEXT_WARN), plus fixed guards at 85,
# 90, 95 and 99%. At 99% the agent must stop and ask before continuing. If
# several bands are crossed in one jump, only the most serious one speaks;
# the rest are marked silently.
#
# RAW-COUNT mode (window size UNKNOWN). The hook does NOT invent a window:
# faking a percentage against an assumed size is a silent fallback, and
# fail-loud forbids it (a wrong limit either screams STOP LAW at a real 20% or
# stays mute past a real 100%). It just reports the running token count once per
# 100k and leaves the judgement to the agent, which knows its own real window
# and decides when to hand off. No percentage, no close-out, no STOP LAW.
#
# Config (via env, e.g. "env" in .claude/settings.local.json):
#   CLAUDE_CONTEXT_LIMIT  window size in tokens; overrides model detection and
#                         forces PERCENTAGE mode (set it to give an unknown
#                         model a percentage instead of the raw count)
#   CLAUDE_CONTEXT_WARN   "soft,hard" percentages (default "70,80")
#
# Portable: Linux and macOS (no tac, no GNU-only flags). Requires jq.
# Without jq the session-start hook already told the agent that relevio is
# off and how to fix it; here, stay quiet instead of failing on every tool call.
command -v jq >/dev/null 2>&1 || { cat >/dev/null; exit 0; }
INPUT=$(cat)
# One jq for every field: this runs on each tool call. One value per line, not
# @tsv, which would double the backslashes of a path.
{ IFS= read -r AGENT_ID; IFS= read -r TRANSCRIPT; IFS= read -r SESSION; IFS= read -r PAYLOAD_MODEL; } < <(
  echo "$INPUT" | jq -r '(.agent_id // ""), (.transcript_path // ""), (.session_id // "nosession"), (.model // "")')
# A SUBAGENT's tool calls run this hook too, with the MAIN session's id and
# transcript. Speaking here would hand the main agent's notice to the subagent
# and spend its once-marker, so leave before anything is said or marked: the
# main agent hears it on its own next tool call (the end of the Agent call it
# is waiting on is one). agent_id marks a subagent; agent_type does not, a main
# session opened with --agent carries it too (measured on Claude Code 2.1.316
# and 2.1.354).
[ -n "$AGENT_ID" ] && exit 0

# Marker filenames must survive ANY session_id a host may send: a "/" in the
# id used to make every marker write fail, which silenced every band AND the
# fail-loud notice below. Everything outside [A-Za-z0-9._-] becomes "_" for
# the marker name only; the raw id still keys the ZCode db query.
SAFE_SESSION="${SESSION//[!A-Za-z0-9._-]/_}"

# --- Resolve the HOST once; everything else derives from it -----------------
# Measured on ZCode 3.9.1 (2026-08-26): ZCode is fingerprinted by its
# builtin:* payload model AND by its throwaway per-event transcript path
# (/tmp/zcode-claude-hook-*/); either marker suffices, so if a future ZCode
# drops one of them the other still routes correctly. ZCode also sets
# CLAUDE_PLUGIN_ROOT, which is why its checks come first. ZCode registers
# plugin commands WITHOUT the prefix (/kickoff) and has no rename command;
# Claude Code namespaces plugin commands (/relevio:kickoff) and has /rename;
# the script install uses plain names.
HOST=script
case "$TRANSCRIPT" in */zcode-claude-hook-*) HOST=zcode ;; esac
[ "${PAYLOAD_MODEL#builtin:}" != "$PAYLOAD_MODEL" ] && HOST=zcode
[ "$HOST" = script ] && [ -n "${CLAUDE_PLUGIN_ROOT:-}" ] && HOST=plugin
KICKOFF="/kickoff"
[ "$HOST" = plugin ] && KICKOFF="/relevio:kickoff"
# --- Where relevio's handoff scripts live -----------------------------------
# Resolved from THIS script's own location, which needs no environment
# variable and is therefore the one method that works on every host: the hooks
# and the scripts are siblings in BOTH install channels, <plugin root>/hooks
# beside <plugin root>/scripts, or .claude/hooks beside .claude/scripts.
# Measured on ZCode (2026-09, plugin install of v0.22.0): CLAUDE_PLUGIN_ROOT
# reaches plugin HOOKS but is UNSET in the shell the agent's Bash tool opens,
# so the slash commands cannot resolve this for themselves. They are told the
# path from here instead. Empty means the scripts are not installed beside
# these hooks, and the messages say so rather than naming a path that is not
# there.
RELEVIO_SCRIPTS="$(cd "$(dirname "${BASH_SOURCE[0]}")/../scripts" 2>/dev/null && pwd)"
# -r, not -x: ZCode installs plugin files WITHOUT the executable bit (its own
# hook guide lists that as a known pitfall and says to run them through an
# interpreter, which is what every caller here does), so executability is
# not evidence of anything.
[ -r "${RELEVIO_SCRIPTS:-/nonexistent}/relevio-index.sh" ] || RELEVIO_SCRIPTS=""
INDEX_CMD="bash \"$RELEVIO_SCRIPTS/relevio-index.sh\""
HEADER_CMD="bash \"$RELEVIO_SCRIPTS/relevio-header.sh\""
if [ -z "$RELEVIO_SCRIPTS" ]; then
  INDEX_CMD="relevio-index.sh (NOT FOUND beside relevio's hooks: report that, do not hand-edit INDEX.md and do not assume the install is out of date)"
  HEADER_CMD="relevio-header.sh (NOT FOUND beside relevio's hooks)"
fi


# COMPACT_NOTE (set further down, once per session) rides on the first message
# this hook emits, so a session where automatic compaction is on hears about it
# together with its first report, never one tool call later.
COMPACT_NOTE=""
emit() {
  local msg="$1"
  if [ -n "$COMPACT_NOTE" ]; then
    msg="$COMPACT_NOTE${1:+

$1}"
    COMPACT_NOTE=""
  fi
  jq -n --arg msg "$msg" \
    '{"hookSpecificOutput":{"hookEventName":"PostToolUse","additionalContext":$msg}}'
}
# Whatever path the hook leaves by, a pending note is said: its once-marker is
# already spent, so dropping it here would lose it for the whole session.
trap '[ -z "$COMPACT_NOTE" ] || emit ""' EXIT
# The once-per-session markers live in the user's own cache directory. Shared
# /tmp names were guessable, so another account on the machine could create a
# marker first and silence a warning band, or plant a symlink there; a
# directory under $HOME is out of their reach. session-start.sh prunes old
# markers. If the directory still cannot be made safe, say so rather than run
# with markers someone else may control (with no safe marker there is no way
# to say it only once, so it is said on each call until fixed).
MARK_DIR="${XDG_CACHE_HOME:-$HOME/.cache}/relevio/markers"
mkdir -p "$MARK_DIR" 2>/dev/null && chmod 700 "$MARK_DIR" 2>/dev/null
if [ -L "$MARK_DIR" ] || [ ! -d "$MARK_DIR" ] || [ ! -O "$MARK_DIR" ]; then
  emit "relevio: its private marker directory ($MARK_DIR) is missing, is a symlink, or belongs to another user, so context-window reporting is OFF until it is fixed. Tell the user."
  exit 0
fi
once() {
  local mark="$MARK_DIR/claude-ctx-warn-${SAFE_SESSION}-$1"
  [ -f "$mark" ] && return 1
  touch "$mark"
}
# The one loud OFF notice, shared by every structural failure to read usage:
# fired once per session, never silence (an agent waiting for reports that
# cannot arrive is the exact failure relevio exists to prevent). The handoff
# pointer must travel in this very message, like the RAW-COUNT notice: no
# later band will ever fire in this host to carry it.
off_notice() {
  once foreign || exit 0
  emit "relevio: $1 Usage reporting is OFF for this whole session: no token counts and no percentage warnings will arrive, and silence tells you NOTHING about the window. Never guess or invent a usage figure. You know your own model and window: use that knowledge to decide when to wrap up the session with a handoff (write it in docs/handoff/, regenerate the index with $INDEX_CMD, commit and push, then a fresh session), and keep the user informed of where things stand."
  exit 0
}

# --- Read the usage: one reader per host agent ------------------------------
# Everything below the readers (window resolution, bands, messages) is
# host-agnostic: it only needs USED (tokens, integer) and MODEL (the bare id).
# Each reader fills them or handles its own failure; a reader that cannot possibly work fails
# LOUD via off_notice, a merely-empty read this early in the session stays
# quiet and retries on the next tool call.
USED=""; MODEL=""
if [ "$HOST" = zcode ]; then
  # ZCode (Z.ai): the payload names a builtin model. Its transcript_path is
  # a DECOY for usage purposes (a throwaway per-event temp file with no
  # token data inside; measured, see docs/2026-08-26_zcode-investigation.md),
  # so the real usage is read from ZCode's local SQLite, keyed by the
  # session_id the payload carries. Latest computed_total_tokens (input +
  # output of the last model call) is the context size right now. python3
  # instead of the sqlite3 CLI: the CLI is often absent, python3 rarely is.
  ZCODE_DB="${RELEVIO_ZCODE_DB:-$HOME/.zcode/cli/db/db.sqlite}"
  [ -f "$ZCODE_DB" ] || off_notice "this is a ZCode session, but ZCode's usage database is not where relevio expects it (${ZCODE_DB}), so context-window usage cannot be measured. Point RELEVIO_ZCODE_DB at the db.sqlite to fix it."
  command -v python3 >/dev/null 2>&1 || off_notice "this is a ZCode session, but python3 is not available, and relevio needs it to read ZCode's usage database, so context-window usage cannot be measured."
  # The path is percent-quoted before entering the URI: sqlite's URI parser
  # percent-DECODES it, so a raw path containing %xx or ? would silently
  # resolve to a different file and fail on a perfectly healthy db.
  USED=$(python3 - "$ZCODE_DB" "$SESSION" <<'PY' 2>/dev/null
import sqlite3, sys
from urllib.parse import quote
con = sqlite3.connect('file:%s?mode=ro' % quote(sys.argv[1]), uri=True)
row = con.execute(
    'SELECT computed_total_tokens FROM model_usage'
    ' WHERE session_id=? ORDER BY rowid DESC LIMIT 1',
    (sys.argv[2],)).fetchone()
print(row[0] if row and row[0] is not None else '')
PY
) || off_notice "this is a ZCode session, but reading ZCode's usage database failed (${ZCODE_DB}), so context-window usage cannot be measured."
  # An empty result with a healthy db is the normal early-turn state (no
  # model call recorded yet): stay quiet, the next tool call retries.
  # ZCode composes its payload model id out of three things its own database
  # keeps in separate columns: provider_id, model_id and variant. Undo that
  # composition before the exact match, or a real GLM-5.3 session arrives as
  # "glm-5.3-max", misses the table and silently loses its percentage.
  #   - the provider prefix ("builtin:zai/", "builtin:", "zai/") is not part of
  #     the model's identity;
  #   - -low / -high / -max are REASONING EFFORT levels, not models. Z.ai's own
  #     documentation (docs.z.ai/guides/llm/glm-5.3, read 2026-09-13) lists them
  #     as effort levels of one model and gives GLM-5.3 a single 1M window, so
  #     stripping the suffix reads the host's own concatenation back, it does
  #     not guess at an unknown model.
  # Anything left unrecognized still falls to RAW-COUNT, as before.
  MODEL="$(printf '%s' "$PAYLOAD_MODEL" \
    | tr '[:upper:]' '[:lower:]' \
    | sed -E 's#^builtin:##; s#^[a-z0-9_-]+/##; s#-(low|high|max)$##')"
elif [ -n "$TRANSCRIPT" ]; then
  # Claude Code: usage lives in the session's JSONL transcript. A path that
  # is present but points to a missing file is transient, not structural:
  # stay quiet.
  [ ! -f "$TRANSCRIPT" ] && exit 0
  # Model and usage come from the SAME record, the main agent's last answer,
  # read as JSON. Never search the file for "model" or "input_tokens" as text:
  # the line that launches a subagent carries the Agent tool's own
  # "model":"haiku", and the line that ends it carries the subagent's usage.
  # Skipped: subagent answers (isSidechain), the "<synthetic>" placeholder
  # Claude Code writes when a request fails, and lines that are not whole JSON
  # (the piece's cut first line, a last line still being written).
  # grep only spares jq the lines that cannot be an answer (tool output is most
  # of the file); which record counts, and what it says, is decided by jq.
  last_answer() { # prints "tokens<TAB>model", or nothing if there is no answer
    LC_ALL=C grep -a '"assistant"' | jq -nRr '
      last(inputs | fromjson? | (
        select(.type == "assistant" and .isSidechain != true)
        | .message | select(.model != "<synthetic>")
        | [(.usage | (.input_tokens // 0) + (.cache_read_input_tokens // 0)
            + (.cache_creation_input_tokens // 0)), .model // ""]
        | select(.[0] > 0))?)
      | select(. != null) | @tsv' 2>/dev/null
  }
  # This runs on every tool call and a transcript reaches tens of MB, so it is
  # read from the end, in growing pieces, until one holds an answer.
  SIZE=$(( $(wc -c < "$TRANSCRIPT") )); PIECE=262144
  while :; do
    ANSWER="$(tail -c "$PIECE" "$TRANSCRIPT" | last_answer)"
    [ -z "$ANSWER" ] && [ "$PIECE" -lt "$SIZE" ] || break
    PIECE=$(( PIECE * 4 ))
  done
  IFS="$(printf '\t')" read -r USED MODEL <<<"$ANSWER"
else
  # FOREIGN HOST: no transcript_path at all means a host relevio does not
  # know how to read (e.g. Devin loads .claude/ hooks but sends no
  # transcript). session-start armed the agent with a methodology whose
  # reports would then never arrive: say so, loudly, once.
  off_notice "this host agent sends no transcript path in its hook payloads, so relevio cannot measure context-window usage here."
fi
[[ "$USED" =~ ^[0-9]+$ ]] || exit 0
[ "$USED" -eq 0 ] && exit 0

# Resolve the context-window size, in precedence order:
# 1) explicit CLAUDE_CONTEXT_LIMIT always wins (forces PERCENTAGE mode);
# 2) else map the session's MODEL (set by the reader above) to its real
#    window (Anthropic catalog as of 2026-12: current models are 1M, Haiku 5.5
#    included, and Haiku 4.5 is 200k; the [1m] tag catches any 1M session
#    whose exact id is not listed; GLM windows per Z.ai's catalog as of 2026-08);
# 3) UNKNOWN model => leave LIMIT empty and drop to RAW-COUNT mode below. We do
#    NOT fall back to a guessed size: assuming 200k (or any number) is the
#    silent fallback fail-loud forbids -- a model relevio cannot identify gets
#    raw token counts, and the agent applies its own window knowledge.
LIMIT="${CLAUDE_CONTEXT_LIMIT:-}"
# Validated before any arithmetic: bash evaluates $(...) hidden inside an
# array subscript in $(( )), so a value such as a[$(cmd)] would RUN cmd on
# every tool call. The value is not echoed back, for the same reason.
if [ -n "$LIMIT" ] && ! [[ "$LIMIT" =~ ^[1-9][0-9]*$ ]]; then
  once config && emit "relevio: CLAUDE_CONTEXT_LIMIT is invalid: it must be a whole number of tokens, such as 1000000. Context warnings are DISABLED until it is fixed; tell the user."
  exit 0
fi
if [ -z "$LIMIT" ]; then
  case "$MODEL" in
    # The [1m] group goes FIRST: a haiku id carrying the 1M tag must resolve
    # to 1M, so the tag outranks the family name.
    *\[1m\]*|*fable*|*mythos*|*opus-5*|*sonnet-5*|*haiku-5*|*opus-4-6*|*opus-4-7*|*opus-4-8*|*sonnet-4-6*)
              LIMIT=1000000 ;;
    *haiku-4-5*) LIMIT=200000 ;;
    # GLM (Z.ai): the GLM Coding Plan plugs these models into Claude Code, so
    # sessions carry glm ids in the transcript. Matched EXACTLY
    # (the whole id), not loosely: GLM variants differ in window size
    # (4.5-air is 128k, 4.6 is 200k, 5.2/5.3 are 1M per Z.ai's catalog as of
    # 2026-08), so a loose *glm-5.2* could catch a future -air variant with a
    # different window. An unlisted glm id drops to RAW-COUNT mode, as any
    # unknown model does.
    glm-5.2|glm-5.3) LIMIT=1000000 ;;
    glm-5.1|glm-4.6) LIMIT=200000 ;;
  esac
fi

# --- Automatic compaction: does Claude Code summarize this session early? ---
# relevio turns Claude Code's automatic compaction off (install.sh on the
# script channel, session-start.sh on the plugin channel): a summary destroys
# the detail a handoff needs. A settings layer relevio does not write can turn
# it back on: a project's settings.local.json, an organization's managed
# settings, or a project's settings.json on the plugin channel. When it is on,
# the conversation is summarized as it nears the AUTO-COMPACT WINDOW, which can
# sit far below the model's context window: since Claude Code v2.1.334
# (2026-12-01) the "auto" window is near 400K on most 1M models. Percentages
# measured against 1M would then ask for the handoff at 800K, long after the
# conversation was summarized at about 367K.
#
# So, on Claude Code only (ZCode has no such settings):
#   - compaction OFF: nothing changes;
#   - ON with an explicit window (a size in settings or in
#     CLAUDE_CODE_AUTO_COMPACT_WINDOW) below LIMIT: that window becomes LIMIT,
#     so every band fires before Claude Code compacts;
#   - ON with the window on "auto": Claude Code takes the size from Anthropic's
#     servers, per model and account, and relevio cannot read it. No number is
#     guessed: percentages stay on the context window, and the note says loudly
#     that the summary may come first.
# Every ON case carries a one-time note naming the layer that turned it on.
#
# Resolution mirrors Claude Code 2.1.321 (read in its binary, 2026-12-15):
#   - DISABLE_COMPACT or DISABLE_AUTO_COMPACT in the environment turn it off
#     whatever the files say (a settings.json "env" reaches hooks too);
#   - else autoCompactEnabled from the highest layer that sets it, default on:
#     ~/.claude.json (legacy) < user settings.json < project .claude/settings.json
#     < project .claude/settings.local.json < managed settings;
#   - the window: CLAUDE_CODE_AUTO_COMPACT_WINDOW, else the settings layers from
#     low to high, where a layer with a top-level autoCompactWindow resets the
#     per-model map to its own and a layer without one merges its modelSettings
#     in; the model's own entry wins over the top-level value. Keys are
#     canonical model names, which also match their dated, [1m], Bedrock and
#     Vertex spellings. CLAUDE_AUTOCOMPACT_PCT_OVERRIDE moves the trigger to a
#     percentage of that window.
#   - Invisible to a hook: the CLI's --settings and --autocompact flags. A
#     session started with them may compact elsewhere than computed here.
# A settings file that is not a valid JSON object is skipped, as Claude Code
# skips it. The managed sources are the ones session-start.sh reads, and the
# last one that sets a key wins: drop-ins over managed-settings.json, and the
# admin console's remote-settings.json over both.
# This runs on every tool call, so it costs one jq: every file is passed to it
# raw and parsed inside, and the case tests below fork nothing.
truthy() { case "$1" in 1|[Tt][Rr][Uu][Ee]|[Yy][Ee][Ss]|[Oo][Nn]) return 0 ;; esac; return 1; }
compaction_state() { # prints "off", or "on<TAB>layer<TAB>source<TAB>window|auto<TAB>window source"
  local cfg proj mdir f src n=0
  local -a sources args
  cfg="${CLAUDE_CONFIG_DIR:-$HOME/.claude}"
  proj="${CLAUDE_PROJECT_DIR:-$(echo "$INPUT" | jq -r '.cwd // empty')}"
  proj="${proj:-$PWD}"
  case "${OSTYPE:-}" in
    darwin*) mdir="/Library/Application Support/ClaudeCode" ;;
    *) mdir="/etc/claude-code" ;;
  esac
  mdir="${RELEVIO_MANAGED_DIR:-$mdir}"
  # Lowest layer first, as "label:path". "legacy" carries only
  # autoCompactEnabled. An array, because the macOS managed path has a space.
  sources=("legacy:${CLAUDE_CONFIG_DIR:-$HOME}/.claude.json" "user:$cfg/settings.json"
           "project:$proj/.claude/settings.json" "local:$proj/.claude/settings.local.json"
           "managed:$mdir/managed-settings.json")
  for f in "$mdir"/managed-settings.d/*.json; do sources+=("managed:$f"); done
  sources+=("managed:$cfg/remote-settings.json")
  for src in "${sources[@]}"; do
    f="${src#*:}"
    [ -f "$f" ] && [ -r "$f" ] || continue
    args+=(--rawfile "r$n" "$f" --arg "p$n" "$f" --arg "l$n" "${src%%:*}")
    n=$((n + 1))
  done
  jq -rn --argjson n "$n" "${args[@]}" --arg model "$1" --arg env "${CLAUDE_CODE_AUTO_COMPACT_WINDOW:-}" '
    def canon: ascii_downcase | sub("\\[1m\\]$"; "") | sub("^(global|us|eu|apac)\\."; "")
      | sub("^anthropic\\."; "") | sub("-v[0-9]+(:[0-9]+)?$"; "") | sub("@[0-9]{8}$"; "") | sub("-[0-9]{8}$"; "");
    # A size as Claude Code reads it: tokens, a k or M suffix, and (settings
    # only) a bare 100-1000 meaning thousands; clamped to 100K-1M.
    def size($bare):
      (if type == "number" then .
       elif type == "string" then (ascii_downcase | gsub("^\\s+|\\s+$"; "")) as $s
         | if $s == "auto" then "auto"
           else ($s[-1:] | if . == "m" then 1000000 elif . == "k" then 1000 else null end) as $mul
             | (if $mul then ($s[:-1] | tonumber? // null) | (if . then . * $mul else null end) else ($s | tonumber? // null) end) as $n
             | if $n != null and $mul == null and $bare and $n >= 100 and $n <= 1000 then $n * 1000 else $n end
           end
       else null end)
      | if . == "auto" or . == null then . elif . < 1 then null
        elif . < 100000 then 100000 elif . > 1000000 then 1000000 else floor end;
    [range($n) as $i | $ARGS.named as $a
      | $a["r\($i)"] | fromjson? | select(type == "object") | {
        file: $a["p\($i)"], label: $a["l\($i)"],
        on: (.autoCompactEnabled | if type == "boolean" then . else null end),
        window: .autoCompactWindow,
        models: (.modelSettings | if type == "object" then
          [to_entries[] | select((.value | type) == "object" and (.value | has("autoCompactWindow")))
            | {key, value: .value.autoCompactWindow}] else [] end)}] as $L
    | ([$L[] | select(.on != null)] | last) as $top
    | if $top != null and $top.on == false then "off"
      else
        (if $top == null then "Claude Code itself (no settings file sets autoCompactEnabled, and it defaults to on)"
         else $top.file end) as $src
        | ($model | canon) as $m
        | (reduce ($L[] | select(.label != "legacy")) as $l ({d: null, by: {}};
             ([$l.models[] | {key: (.key | canon), value, exact: (.key == (.key | canon))}]
              | sort_by(.exact) | map({key, value}) | from_entries) as $mine
             | ($mine | has($m)) as $here
             | if $l.window != null
               then {d: $l.window, file: $l.file, by: $mine, byfile: (if $here then $l.file else null end)}
               else .by += $mine | .byfile = (if $here then $l.file else .byfile end) end)) as $s
        | ($env | if . == "" then null else size(false) end) as $ev
        | if $ev != null and $ev != "auto" then [$src, $ev, "CLAUDE_CODE_AUTO_COMPACT_WINDOW"]
          elif ($s.by | has($m)) then [$src, ($s.by[$m] | size(true) // "auto"), "modelSettings for \($m) in \($s.byfile // $s.file)"]
          elif $s.d != null then [$src, ($s.d | size(true) // "auto"), "autoCompactWindow in \($s.file)"]
          else [$src, "auto", "no setting gives it a size"] end
        | "on\t\($top.label // "default")\t" + (map(tostring) | join("\t"))
      end' 2>/dev/null
}
# Skipped where it cannot matter: on ZCode, with compaction turned off by the
# environment, and in RAW-COUNT mode once the note was said (with no LIMIT
# there is nothing to move). With a LIMIT it runs on every call, because a
# window changed mid-session (/autocompact) must move the bands at once.
MARK_WINDOW=""  # the window the band marks belong to, when it is not LIMIT
if [ "$HOST" != zcode ] && [ -n "$TRANSCRIPT" ] \
   && ! truthy "${DISABLE_COMPACT:-}" && ! truthy "${DISABLE_AUTO_COMPACT:-}" \
   && { [ -n "$LIMIT" ] || [ ! -f "$MARK_DIR/claude-ctx-warn-${SAFE_SESSION}-compact" ]; }; then
  CSTATE="$(compaction_state "$MODEL")"
  case "$CSTATE" in
    off) ;;
    "")  # jq failed on its own program: never read that as "off".
      once compact && COMPACT_NOTE="relevio: it could not work out whether Claude Code compacts this conversation on its own (its jq, $(jq --version 2>/dev/null || echo unknown), failed on the settings check; relevio needs jq 1.6 or later). If automatic compaction is on, the percentages below may ask for the handoff after the conversation was already summarized. Tell the user in one line." ;;
    on*)
      IFS="$(printf '\t')" read -r _ CLAYER CSRC CWIN CWSRC <<EOF
$CSTATE
EOF
      CWHY="relevio sets it off, because a summary destroys the detail a handoff needs"
      CON="relevio: automatic compaction is ON in this session: $CSRC turns it on ($CWHY)."
      case "$CLAYER" in
        managed) CFIX="ask whoever manages that file to set \"autoCompactEnabled\": false (managed settings win over every other settings file)" ;;
        default) CFIX="set \"autoCompactEnabled\": false in the user's or the project's settings.json" ;;
        *)       CFIX="set \"autoCompactEnabled\": false in that file" ;;
      esac
      CTELL="Tell the user in one line; to prevent the summary, $CFIX."
      if [ "$CWIN" = auto ]; then
        CMID="Its auto-compact window is on \"auto\" ($CWSRC): Claude Code takes that size from Anthropic for each model, and since Claude Code v2.1.334 it is near 400K tokens on most 1M-token models. relevio cannot read it and will not guess it, so the percentages it reports are measured against the model's full context window${LIMIT:+ of $LIMIT tokens}, and Claude Code may summarize this conversation long before they reach the marks where relevio asks for the handoff."
        CTELL="Tell the user in one line, with the two fixes: $CFIX, or give the window an explicit size (\"autoCompactWindow\": \"1M\" in settings, or /autocompact 1M) so relevio can measure against it."
      else
        PCT_OVR="${CLAUDE_AUTOCOMPACT_PCT_OVERRIDE:-}"
        if [[ "$PCT_OVR" =~ ^[0-9]+$ ]] && [ "$PCT_OVR" -ge 1 ] && [ "$PCT_OVR" -le 100 ]; then
          CWIN=$(( CWIN * PCT_OVR / 100 )); CWSRC="$CWSRC, triggered at ${PCT_OVR}% by CLAUDE_AUTOCOMPACT_PCT_OVERRIDE"
        fi
        CMID="Claude Code will summarize this conversation as it nears its auto-compact window of $CWIN tokens ($CWSRC)${LIMIT:+, and the percentages relevio reports stay on the $LIMIT-token context window}."
        if [ -n "$LIMIT" ] && [ "$CWIN" -lt "$LIMIT" ]; then
          if [ "$USED" -lt "$CWIN" ]; then
            CMID="Claude Code will summarize this conversation as it nears its auto-compact window of $CWIN tokens ($CWSRC), before the model's $LIMIT-token context window fills. The percentages relevio reports are therefore measured against $CWIN tokens, so every report and the handoff request arrive before that summary."
            LIMIT="$CWIN"
          else
            # Already past the window: Claude Code keeps a resumed conversation
            # on its full window until it compacts, so LIMIT stays as it is.
            # The marks stay on CWIN: a session that got here by growing was
            # measured against it, and re-arming them on LIMIT would follow
            # the 99% STOP with a "40%, no action needed".
            MARK_WINDOW="$CWIN"
            CMID="Its auto-compact window is $CWIN tokens ($CWSRC), and this conversation is already past it (Claude Code keeps a resumed conversation on the full window until it compacts), so the percentages relevio reports stay on the $LIMIT-token context window and Claude Code may summarize it at any moment."
          fi
        fi
      fi
      once compact && COMPACT_NOTE="$CON $CMID $CTELL" ;;
  esac
fi

# RELEVIO_DEBUG=1 writes what the hook actually resolved, once per session. The
# model string is the thing that goes wrong silently: an id the table does not
# recognize produces no error, just a session that never sees a percentage. One
# line here answers it without forensics on the host's database.
if [ -n "${RELEVIO_DEBUG:-}" ] && once debug; then
  printf 'relevio %s host=%s payload_model=%s resolved_model=%s limit=%s used=%s\n' \
    "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" "$HOST" "${PAYLOAD_MODEL:-<none>}" \
    "${MODEL:-<none>}" "${LIMIT:-<raw-count>}" "${USED:-<none>}" \
    >> "$MARK_DIR/claude-ctx-warn-${SAFE_SESSION}-debug.log" 2>/dev/null || true
fi

# RAW-COUNT mode: unknown window. Report the current 100k mark once. Only the
# mark just crossed speaks; usage climbs, so lower marks are already behind us.
# No percentage, no close-out thresholds, no STOP LAW: the decision is the
# agent's, since it -- not this hook -- knows the model's real window size.
if [ -z "$LIMIT" ]; then
  HUNDREDS=$(( USED / 100000 ))
  # The first report fires on the first readable tool call, even below the
  # first 100k mark: the core promises the agent a real number almost at once,
  # and an agent left without one rations its work out of fear of the window.
  # Below 100k HUNDREDS is 0, so the marker is k0: no special case needed.
  once "k${HUNDREDS}" || exit 0
  # This message used to tell the agent to "use this running count to decide
  # when to close the session", i.e. it handed the agent the very decision the
  # core says is not its to make. Raw-count mode was every ZCode session before
  # the model-string fix, so agents there were told, every 100k tokens, to
  # decide when to close: that is how sessions ended at half a window. The
  # agent does know its window here, so it reads the count against it; if the
  # window is nearly full it tells the user, and the user decides.
  emit "CONTEXT: ${USED} tokens of your context window used so far. relevio does not recognize this session's model, so it cannot compute a percentage of the context window, and it will not guess one (a wrong guess would either fire false alarms or stay silent past the real ceiling); it reports this running count on your first tool call and then at every 100k mark. You know your own window size, so read the count against it. If it tells you the window is nearly full, say so to the user in one line and let them decide what happens next: ending the session is still not your call. To get percentages instead, set \"env\": {\"CLAUDE_CONTEXT_LIMIT\": \"<tokens>\"} in .claude/settings.local.json."
  exit 0
fi

# Close-out wording per host (HOST and KICKOFF resolved at the top): ZCode
# has no rename command, so it gets one command plus a UI-rename request;
# both Claude Code modes get the two-command close-out with the host's
# kickoff name interpolated.
if [ "$HOST" = zcode ]; then
  STEP4="4. Rename this ZCode task YOURSELF, then give the user the close-out. The title lives in ZCode's local database: ~/.zcode/cli/db/db.sqlite, table session, column title; the current task is the newest row (time_updated) whose directory equals this project's cwd. Update its title to 'DD-MM-YY <short-title>' and its time_title_updated to now-in-epoch-ms (python3 + sqlite3, busy_timeout 5000). FAIL LOUD: if the update does not affect exactly one row, or the row's OLD title does not look like this conversation, STOP and ask the user to rename via right-click on the task -> Rename task instead. The row's id (sess_...) is what the Resume: header line records. Then give '${KICKOFF}', in its own fenced code block so they copy it in one click, to send as the first message of a NEW session. State the branch you worked on and the handoff filename."
else
  STEP4="4. Give the user the close-out, two commands, EACH in its own fenced code block so they copy it in one click: '/rename DD-MM-YY <short-title>' to rename this session, and '${KICKOFF}' as the first message of a NEW session. State the branch you worked on and the handoff filename."
fi

# --- PERCENTAGE mode (window size known) ---
WARN="${CLAUDE_CONTEXT_WARN:-70,80}"
SOFT="${WARN%%,*}"
HARD="${WARN##*,}"
if ! [[ "$SOFT" =~ ^[0-9]+$ && "$HARD" =~ ^[0-9]+$ ]] || [ "$SOFT" -ge "$HARD" ]; then
  # Loud, but once: a misconfigured hook must not fake-work silently.
  once config && emit "relevio: CLAUDE_CONTEXT_WARN is invalid (\"$WARN\"). Expected two increasing percentages like \"70,80\". Context warnings are DISABLED until it is fixed; tell the user."
  exit 0
fi

# Backstop: if USED exceeds LIMIT the limit is PROVABLY wrong (a real window
# cannot be over 100% full). Correct it to 1M and say so once, loudly, instead
# of firing false alarms (evidence beats config, including a wrong explicit
# CLAUDE_CONTEXT_LIMIT).
if [ "$USED" -gt "$LIMIT" ]; then
  if [ "$USED" -le 1000000 ]; then
    once limitfix && emit "relevio: measured usage (${USED} tokens) exceeds the assumed context window of ${LIMIT} tokens, which is impossible in a real window; this session clearly runs a 1M-token window${CLAUDE_CONTEXT_LIMIT:+ (your explicit CLAUDE_CONTEXT_LIMIT=${CLAUDE_CONTEXT_LIMIT} looks wrong)}. Percentages now use 1,000,000 for this session. Tell the user to make it permanent with \"env\": {\"CLAUDE_CONTEXT_LIMIT\": \"1000000\"} in .claude/settings.local.json." && exit 0
    LIMIT=1000000
  else
    once config && emit "relevio: measured usage (${USED} tokens) exceeds even a 1M window. The context math is broken in this environment; warnings are DISABLED for this session. Tell the user."
    exit 0
  fi
fi
PCT=$(( USED * 100 / LIMIT ))
FREE=$(( LIMIT - USED ))

# Mark every band crossed; speak only the most serious one not yet emitted
# (info bands come first so soft/hard/guards win when crossed together). A
# mark belongs to the window it was measured against: when the model or the
# compaction window changes mid-session, the marks spent on the old window must
# not silence the new one's, the handoff request above all.
NAMES=(i10 i20 i30 i40 i50 i60 soft hard g85 g90 g95 g99)
LEVELS=(10 20 30 40 50 60 "$SOFT" "$HARD" 85 90 95 99)
TOP=""
for i in "${!NAMES[@]}"; do
  [ "$PCT" -ge "${LEVELS[$i]}" ] || continue
  once "${NAMES[$i]}-${MARK_WINDOW:-$LIMIT}" && TOP="${NAMES[$i]}"
done
# Below the first band there is nothing to report, EXCEPT once: the core
# promises the agent a real number on its first tool call, and the first band
# may be 100k tokens away. Without this, a session spent its opening stretch
# with no figure at all, which is exactly where agents started rationing work.
if [ -z "$TOP" ]; then
  [ "$PCT" -lt "${LEVELS[0]}" ] && once i0 && TOP=i0
fi
[ -z "$TOP" ] && exit 0

case "$TOP" in
  i0)   emit "CONTEXT: ${PCT}% of your context window used: ${USED} of ${LIMIT} tokens, ${FREE} still free. This is your first report; the next one arrives when you cross ${LEVELS[0]}%, and silence until then means you have not. Status update, no action needed." ;;
  i10|i20|i30|i40|i50|i60)
        emit "CONTEXT: ${PCT}% of your context window used: ${USED} of ${LIMIT} tokens, ${FREE} still free. Status update, no action needed." ;;
  soft) emit "CONTEXT: ${PCT}% of your context window used: ${USED} of ${LIMIT} tokens, ${FREE} still free; you passed the ${SOFT}% mark. You are in the sweet spot of the session: a full session's worth of hard-won understanding is loaded in your context, AND a large share of the window (${FREE} tokens) is still free. That combination is at its peak right now, so put it to work:
- Focus on finishing and polishing what is already in progress, committing completed items as you go.
- New requests from the user are welcome at any size: the user decides what is worth starting, and the token count above tells you how much room there is; size your approach to it.
- Begin thinking about what you would hand off to the next session: what was done, what is pending, and any reasoning or understanding built up this session that would be hard to reconstruct from scratch (approaches you ruled out, subtle couplings you found, why the obvious fix does not work).
Nothing needs to be written down yet: a later message will tell you when to write the handoff, with complete instructions. Until then, keep working." ;;
  hard) emit "CONTEXT: ${PCT}% of your context window used: ${USED} of ${LIMIT} tokens, ${FREE} still free; you passed the ${HARD}% mark. Time to close the session, and ${FREE} tokens is enough room to do it well: no rushing, no skipped steps.
1. Bring the work in progress to a coherent, safe stopping point at full quality (do not abandon anything mid-change). Start nothing new after this.
2. Then write the handoff, while this session's understanding is still fully loaded, to docs/handoff/YYYY-MM-DD_<short-title>.md: what was done this session (cite the hashes of commits already made, so the next session can read the work with git log), lessons learned (only real problems that took several attempts to solve; never invent one), pending work in priority order, and for anything left open that depended on understanding built up this session (approaches you tried and ruled out, why the obvious fix does not work, a subtle coupling you found), the REASONING and not just the title: the next session can re-read files cheaply, but cannot cheaply re-derive your conclusions. Commit the finished work first, then start the handoff with the header printed by '$HEADER_CMD <session-id>' (the id is on relevio's \"SESSION ID\" line): it computes Date, Dev, Branch, Commits, Areas and Resume, and you fill in only Session, Topics and Summary. Never type those six fields by hand or copy them from an earlier handoff. Below the header it prints five headings and \"Detail\": the next session is shown those five whole, so fill them first (where it stands; pending, in order; what the user decided, quoted; what not to try again and why; what was not verified) and put everything else under Detail. Then regenerate the index with $INDEX_CMD: docs/handoff/INDEX.md is generated, never hand-edited, and the script names the file and field if a header is malformed.
3. Run the project's checks (type-check, linter, tests: see CLAUDE.md), then commit everything, work and handoff included, and push.
$STEP4" ;;
  g85)  emit "CONTEXT: ${PCT}% of your context window used: ${USED} of ${LIMIT} tokens, ${FREE} still free. If a handoff has already been written for this session, keep answers short and do no new work: the window is nearly full. If NO handoff exists yet, write it NOW: docs/handoff/YYYY-MM-DD_<short-title>.md, its header printed by '$HEADER_CMD <session-id>', with what was done (commit hashes), lessons that cost real effort, pending work in order and the reasoning behind anything left open; then regenerate the index with $INDEX_CMD; commit and push." ;;
  g90)  emit "CONTEXT: ${PCT}% of your context window used: ${USED} of ${LIMIT} tokens, ${FREE} still free. The window is nearly full. Answer briefly, do not read files or start anything new, and remind the user in your reply that this conversation is nearly full and new work belongs in a fresh session." ;;
  g95)  emit "CONTEXT: ${PCT}% of your context window used: ${USED} of ${LIMIT} tokens, only ${FREE} still free. The window is about to fill. Give only short answers and warn the user in EVERY reply that this conversation is about to run out of room." ;;
  g99)  emit "STOP: ${PCT}% of your context window used: ${USED} of ${LIMIT} tokens, only ${FREE} still free. Do NOT answer the user's pending request. Reply ONLY, in the user's language, that this conversation reached 99% of its context window, that one more exchange may fill it (with automatic compaction off, as relevio sets it on Claude Code, the next message then fails as too long; with compaction on, the conversation is summarized and loses its remaining detail), and ask if they are SURE they want to continue. Then wait for their explicit confirmation before doing anything else." ;;
esac
exit 0
