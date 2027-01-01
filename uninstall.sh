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

# The file that this is, or nothing when it comes through a pipe. Inside a function bash
# gives a name there in both cases, and the folder of that name would be the project's.
SELF="${BASH_SOURCE[0]:-}"
# Read whole before anything runs: through a pipe, a download that is cut would run half.
main() {
# A project can name a program of its own there, and git would run it.
git() { command git -c core.fsmonitor=false "$@"; }

REPO_RAW="https://raw.githubusercontent.com/compota334/relevio/main"

MARK_START="[[:space:]]*<!-- (relevio|claude-baton):start -->[[:space:]]*"
MARK_END="[[:space:]]*<!-- (relevio|claude-baton):end -->[[:space:]]*"
GI_START="# >>> (relevio|claude-baton) private mode >>>"
GI_END="# <<< (relevio|claude-baton) private mode <<<"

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
# The files of every version up to 0.33.0, which left no list of what they installed: the
# first 12 digits of the SHA-256 of each, without \r. It does not grow: later versions
# write .claude/scripts/relevio-installed.txt.
RELEASED="
002b8e0f771f 036a98375133 03a552b1393c 03cac1bbf757 046ac028e5f5 05030861eb8e 0a2a81e9f0ca
0b4f8ff805a4 0bf547a13f34 0d902392792a 0d94b7403646 0db3fa32c9fb 0de7acaaa43e 0e04bdc0fb2c
0e18cf85cc47 0e51665889ab 0e7e9a3b5a81 0ed774f62de2 0fa751688f74 0fd740ad4969 102127a78e3d
1035ec2deae4 10d002509d24 1392583573af 1454a3c381f9 1458375bcb79 1477f80cd79d 15167ed06d69
16140dfe9a99 16ebc14e5470 17ab2d43b6fe 186ffcdb4466 1c29072b3d00 1c5c43f2077e 1c8d76b2e8ef
1d30c4cacb16 1f2b70b0166f 1f7ce6cdcb44 210fb48b6986 222f1e05e0e0 24b5f3a6b100 2729e9f00847
2741986449c4 2abb0343c2c2 2b2df5b45c43 2b89877d3a44 2c376cfbc781 2d5cc4bc8e50 2d8a700e1111
2eff2d18629f 2f4819940c82 2fb49b4ed756 30258a001801 3075b55b1fa4 310eebb1c25f 3129069e7b48
32ec31f0c22e 34962760fc7f 35486be587a4 35b3e9704891 36641cb4f714 39b4d996e3d6 3a1506b9f665
3b5a681f0562 3c4dc142128c 3c79a7e1af7a 3d1060128e42 3d2cf9679309 3d311c9f16d9 3dbec6784182
409e573b642e 40bdf0b1b045 40d214316b3c 41acc4d4d16d 425cb3f4ba27 43a4f36d13b2 43df41596bfe
4452fcd17bfa 44b98edbd9b7 4554876fe779 4554f87efed7 46c9560fb0aa 473b2acf7ff4 47c0f38eb377
48bbc90137ff 4a3f640d7924 4a6ce280af6d 4cb156dd883c 4cda5d224081 4e358bcf504d 4ef778d0b175
4f48ca7fa30a 520038617d32 52298661c6ee 52e061b7791d 53db4919c53b 5543cea3054b 5598f5e4c061
55ca65d8deb1 55f5f2d6f281 562c6b4e4884 58f2c4a03df8 59902ae019ba 5b1717665c4e 5b818645e3d5
5bd0098480a5 5cd97f1e1f6a 5d4412aec56f 5e39dd31b8a3 5f02c735750a 5f5db2883cfb 5fbfe2c314ca
615d68ed05c6 61dfff2b5fa8 63541f94e0ff 6395a0478f00 69409d1b8f80 698133442e55 6b6e5d2004b5
6b921fc635cb 6caf5ade49d6 6d6190055e7d 6d69f85cfa4e 7024950ad2a3 70712f958520 731ebd8e9d32
769daf8c5f0a 7715c690d496 787801530e7a 78e0940181da 7a9a032c7602 7bb58dd364a4 7c390f20bc05
7c851069b0b4 80c072c788f0 818236cb80cd 826021540848 8409ee19c1d1 8451e7f9a3f8 845d8a7d79f3
8532870d6257 8535bd421380 857fd8dc52ef 863ed4913e16 872bab3af657 875dda4aa621 88d875804bf2
89eefbbd7f44 8c25e2b8c7fb 8d2ff2bc68eb 8eeef748b216 8eef1d45a49a 901417d6d8af 921b3053d029
92fcce979d77 95a6a1784293 985aca8f86ad 988d331901c6 9a460b62bf2e 9b684ba58c25 9c0e9da63859
9c5735082d02 9ce238086647 9d813b3188ea 9df8dd1c08d4 9e2062726275 9f494b69e78e a29ddda3c975
a2ba7e288ddb a65097e47934 a822814f9899 aa96f5e5a451 ab72e7f44072 aba0a5c76cd5 ac272a8cf555
acbaf1dbe93f acdedbc7b2dc ace97c40b6aa ad5a91e999b5 ad5bae663984 ae6f67a42520 afe4ca9802bc
b0b05b7cc205 b0ba5837cf9f b13b02163fbe b2314c2bdf34 b26c6721772c b4a58405c9c8 b530ee9411be
b591a50182ef b9725ac4ca17 b99301ef436c b9fb38a337e7 bbb524cb6dc4 bcb2b8077785 bcb4eed70622
bd6c0dc4d266 be3c7e158a1a be7b07e8fed8 be85de7cbeda bf17a650b93a c134301816d9 c27f77622e58
c35341926ac9 c39409d82e88 c4f609286365 c67e23115003 c8a813c24742 c923877404ef c98d27af2271
ca743240b19a cae39dee3c44 cafe1abdc79d cb19a54d6472 cdb50bcf0654 cffd668397bb d07881818a14
d2ecb0e7f004 d3f1e610e774 d4934f18a987 d59f6ffb3ba0 d660a3356e98 d6b627822c87 d6cfdacdc3d2
d734e7f19751 dad86a40ee4d db10c0b646bc dba8ff66fb94 dbe1e3bbadaa dbebaab6cbf5 dbff17a372cb
dc4e2ccad35e dd06260cd8c8 dddb41892865 ddf38258bb8d deb0d3cb0900 deeca97e58fc dfa5663ec00a
e04cb5180b9a e1c55606ec1a e25eda7ee614 e2d8572f351f e4a87fa8d6bf e4b6bd846427 e57dd20b8238
e5a08d706846 e656d488e84c e664104731a3 e74815361871 e7e5c96ab859 e8e31dee773e e8ff86c0b3b2
e9d8abd80ae8 ea805933861a ebaaa582bae8 ebc8aceecdd1 ece36a6dfce0 eeae47ab4d08 ef851b13202f
f0fda7005bdd f236114136aa f3079d9c52fa f32429728c9d f3551952caba f3bbd5dbb087 f3e639b572c8
f4122fcff8cb f4252b7ca672 f4426ee3d623 f4adc5c8b9c4 f79fb4dac414 f7f0007f1e58 f8a967728578
f8f1e8c21fb0 f92f40f53b38 f9efa154c8b8 fa5f2ba84104 fabd91183b4c fb2e015e6460 fc8511166642
fd0ad513a52c ffe77af9a8f3
"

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

# --- What is there, looked at whole before the first change --------------------
# Only what has exactly the content that relevio installed is deleted.
command -v sha256sum >/dev/null 2>&1 || command -v shasum >/dev/null 2>&1 \
  || fail "sha256sum or shasum is needed to tell relevio's files from yours. Nothing was removed."
command -v jq >/dev/null 2>&1 || fail "jq is required to read Claude Code's settings. Nothing was removed. Install it, and run this again."
INSTALLED=.claude/scripts/relevio-installed.txt
DELETE=() KEPT=""
OWN_HOOKS=""   # hooks of the user's with the name of one of relevio's: they stay registered
LISTED=""; if [ -f "$INSTALLED" ] && [ ! -L "$INSTALLED" ]; then LISTED="$(LC_ALL=C tr -d '\r\000' < "$INSTALLED")"; fi
as_installed() {
  local sum; sum="$(sum_of "$1")"
  case "$RELEASED" in *[[:space:]]"${sum:0:12}"[[:space:]]*) return 0 ;; esac
  case $'\n'"$LISTED"$'\n' in *$'\n'"$sum  $1"$'\n'*) ;; *) return 1 ;; esac
}
keep() { KEPT="$KEPT$(info "KEPT: $1 ($2)")
"; }
for f in .claude/hooks/context-warn.sh .claude/hooks/session-start.sh .claude/hooks/session-end.sh .claude/hooks/turn-end.sh \
         .claude/commands/handoff.md .claude/commands/kickoff.md .claude/commands/revisit.md \
         .claude/scripts/relevio.sh .claude/scripts/relevio-checksums.txt .claude/scripts/relevio-*.sh .claude/scripts/relevio-*.py; do
  if [ -L "$f" ]; then keep "$f" "it is a link, and relevio installs none"
  elif [ ! -f "$f" ]; then continue
  elif as_installed "$f"; then
    DELETE+=("$f"); { [ -w "${f%/*}" ] && ! behind_link "$f"; } || must_write "$f"
    continue
  elif carries_relevio "$f"; then
    keep "$f" "it is relevio's, but was changed after relevio installed it. Without relevio it
        does not work: delete it if you do not want those changes"
    continue
  else keep "$f" "it is not relevio's: only the name is the same"; fi
  case "$f" in .claude/hooks/*) OWN_HOOKS="$OWN_HOOKS ${f##*/} " ;; esac
done
# Takes lines out by their numbers, given from the last one to the first so that none
# moves before its turn, and the ones that are together in one go.
drop_each() {
  local file="$1" from="" to="" n; shift
  for n in "$@" -1; do
    if [ -n "$from" ] && [ "$n" -eq $((from - 1)) ]; then from="$n"; continue; fi
    [ -z "$from" ] || drop_lines "$file" "$from" "$to"
    from="$n" to="$n"
  done
}
attributes_of() {
  [ ! -f "$1" ] || lines_of "$1" '(context-warn\.sh|session-start\.sh|session-end\.sh|turn-end\.sh|relevio\*) text eol=lf' | sort -rn
}
ATTRIBUTES=""
for f in .claude/hooks/.gitattributes .claude/scripts/.gitattributes; do [ -z "$(attributes_of "$f")" ] || { ATTRIBUTES=1; must_write "$f"; }; done
find_old_block
[ -z "$FROM" ] || must_write CLAUDE.md
# The lines of .gitignore that are relevio's own. The one of docs/handoff/ stays while the
# folder does, and while git has the file: then it is that of every copy of the project, and
# private handoffs are only in the copy where they were written.
PRIVATE="" GI_OURS="" GI_SHARED="" GI_LINE=""
if [ -f .gitignore ] && PRIVATE="$(lines_of .gitignore "$GI_START")" && [ -n "$PRIVATE" ]; then
  PRIVATE="${PRIVATE%%[!0-9]*}"; end=""
  for n in $(lines_of .gitignore "$GI_END"); do [ "$n" -lt "$PRIVATE" ] || { end="$n"; break; }; done
  # With no end marker, only the lines where relevio wrote its own can be its own.
  [ -n "$end" ] || end=$((PRIVATE + 2))
  ours='\.claude/'
  if git ls-files --error-unmatch .gitignore >/dev/null 2>&1; then GI_SHARED=1; fi
  [ -d docs/handoff ] || [ -n "$GI_SHARED" ] || ours="\.claude/|docs/handoff/|$GI_START|$GI_END"
  for n in $(lines_of .gitignore "$ours" | sort -rn); do
    if [ "$n" -ge "$PRIVATE" ] && [ "$n" -le "$end" ]; then GI_OURS="$GI_OURS $n"; fi
  done
fi
[ -z "$GI_OURS" ] || must_write .gitignore
GI_LINE="$PRIVATE"
# Its .claude/ line goes, and the other stays: every branch and worktree of the clone uses it.
EX_OURS=""
if [ -n "$EXCLUDE" ] && [ -f "$EXCLUDE" ]; then
  ex_line() { LC_ALL=C tr -d '\r\000' < "$EXCLUDE" | grep -nxF "$(excluded "$1")" | cut -d: -f1 | sort -rn || true; }
  EX_OURS="$(ex_line .claude/)"
  [ -z "$EX_OURS" ] || must_write_exclude
  [ -z "$(ex_line docs/handoff/)" ] || PRIVATE="${PRIVATE:-1}"
fi
SETTINGS=".claude/settings.json" CLEAN="" OWN_TMP=""
trap 'rm -f "$CLEAN"; [ -z "$OWN_TMP" ] || rm -rf "$OWN_TMP"' EXIT
# Drop relevio's hooks and only them: an entry can hold others. Then prune what that left
# empty, and nothing that was empty already.
without_hooks() {
  json_object "$1" && jq_text --arg own "$OWN_HOOKS" "$HOOK_JQ"'
    def drop($ev; $script):
      if ($own | contains(" " + $script + " ")) then .
      elif (.hooks[$ev] | type) == "array" and any(.hooks[$ev][].hooks[]?; ours($script)) then
        .hooks[$ev] |= map(if any(.hooks[]?; ours($script)) then .hooks |= map(select(ours($script) | not)) | select(.hooks != []) else . end)
        | if .hooks[$ev] == [] then del(.hooks[$ev]) else . end
      else . end;
    drop("PostToolUse"; "context-warn.sh")
    | drop("SessionStart"; "session-start.sh")
    | drop("SessionEnd"; "session-end.sh")
    | drop("Stop"; "turn-end.sh")
    | if .hooks == {} then del(.hooks) else . end
  ' < "$1" > "$CLEAN" 2>/dev/null
}
names_hooks() { ! cmp -s <(jq -S . "$1") <(jq -S . "$CLEAN"); }
CLEAN="$(mktemp)" REGISTERED=""
for f in "$SETTINGS" .claude/settings.local.json; do
  if not_ordinary "$f"; then
    # Somebody's own link, with nothing of relevio's in it, is nobody's problem here.
    if [ "$f" = "$SETTINGS" ] || grep -qs '\.claude/hooks/' "$f"; then must_write "$f"; fi
  elif [ -f "$f" ] && ! blank "$f"; then
    without_hooks "$f" || fail "$f cannot be read as Claude Code's settings (a comment in it is enough).
       Nothing was removed. Fix it, and run this again."
    if names_hooks "$f"; then REGISTERED=1; must_write "$f"; fi
  fi
done
if [ -z "$FROM$GI_OURS$REGISTERED$KEPT$ATTRIBUTES$EX_OURS" ] && [ "${#DELETE[@]}" -eq 0 ] && [ ! -f "$INSTALLED" ] && [ ! -f relevio.md ]; then
  fail "relevio is not installed in this project ($(pwd)), so nothing was removed. Run this from
       the folder where it was installed. To put back Claude Code's settings by hand:
       https://github.com/compota334/relevio/blob/main/docs/install.md#uninstall"
fi
[ -z "$BLOCKED" ] || fail "relevio would have to change these files, and it neither follows a link nor replaces it:$BLOCKED
       Nothing was removed. Put an ordinary file that can be written in each place, then
       run this again."

# --- 0. Claude Code's settings, while the program that can restore them is here ---
# What looks and restores is relevio's own program, from the copy that this script is in or
# from where it was downloaded. The one in .claude/scripts is never run: it belongs to the
# project, and one that somebody else prepared could have anything in it.
OWN=""
own_asker() {
  local f top; top="$(git rev-parse --show-toplevel 2>/dev/null)" || top="$(pwd)"
  in_project() { case "$1/" in "$(cd "$top" && pwd -P)"/*|"$(pwd -P)"/*) return 0 ;; esac; return 1; }
  # A copy of this script that somebody put in the project has the project's files beside it.
  if in_project "$(cd "$(dirname "${SELF:-.}")" && pwd -P)"; then SELF=""; fi
  if [ -n "$SELF" ] && [ -f "$(dirname "$SELF")/scripts/relevio-settings.sh" ]; then
    OWN="$(cd "$(dirname "$SELF")/scripts" && pwd -P)"
    if in_project "$OWN"; then OWN=""; else return 0; fi
  fi
  command -v curl >/dev/null 2>&1 || { echo "curl is required to get relevio's own program."; return 1; }
  OWN_TMP="$(mktemp -d)"; OWN="$OWN_TMP"
  for f in relevio-settings.sh relevio.sh relevio-checksums.txt; do
    curl -fsSL "$REPO_RAW/scripts/$f" -o "$OWN/$f" 2>/dev/null || { echo "could not download $f from $REPO_RAW"; return 1; }
  done
}
# Whether there can be anything of relevio's in Claude Code's settings. If not, its program
# is not needed.
may_have_changed() {
  local f
  [ ! -e "$CONFIG/relevio.json" ] || return 0
  for f in "$CONFIG/settings.json" "$SETTINGS"; do
    [ -e "$f" ] && { [ ! -f "$f" ] || grep -q '[^[:space:]]' "$f"; } || continue
    json_object "$f" && jq -e '.cleanupPeriodDays != 36500 and .autoCompactEnabled != false' "$f" >/dev/null 2>&1 || return 0
  done
  return 1
}
ask() { bash "$OWN/relevio-settings.sh" "$@"; }
CHANGED=""
CONFIG="${CLAUDE_CONFIG_DIR:-$HOME/.claude}"
if ! may_have_changed; then :
elif [ "$SETTINGS_TOO" = keep ]; then
  own_asker >/dev/null && CHANGED="$(ask changed 2>/dev/null)" || CHANGED="(relevio could not read which ones)"
else
  own_asker || fail "without it relevio cannot look at what it changed in Claude Code's settings.
       Nothing was removed. To go on and leave them as they are: --keep-settings"
  CHANGED="$(ask changed 2>&1)" || fail "relevio could not look at what it changed in Claude Code's settings:
$CHANGED
       Nothing was removed. To go on and leave them as they are: --keep-settings"
  if [ -n "$CHANGED" ]; then
    echo "relevio changed this in Claude Code's settings:"
    printf '%s\n' "$CHANGED" | sed 's/^/  /'
    echo "If you put it back:"
    case "$CHANGED" in *cleanupPeriodDays*)
      echo "  - Claude Code deletes old conversations again (30 days, unless you had another number)."
      echo "    Copy $CONFIG/projects first if you want to keep them." ;;
    esac
    case "$CHANGED" in *Compact*|*no-summaries*) echo "  - Claude Code replaces long conversations with a summary again." ;; esac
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
    ask restore || fail "the settings were not put back. Nothing was removed."
  fi
fi

# --- 1. Hook registrations, before the files that they name ------------------
drop_leftovers
for f in "$SETTINGS" .claude/settings.local.json; do
  [ -f "$f" ] && [ ! -L "$f" ] && ! blank "$f" || continue
  # Again: putting the settings back can have changed this file too.
  without_hooks "$f" || fail "$f changed meanwhile, and cannot be read now. Fix it, and run this again."
  if [ "$(cat "$CLEAN")" = "{}" ] && { [ "$f" = "$SETTINGS" ] || names_hooks "$f"; }; then rm -f "$f"; info "removed: $f (nothing left in it)"
  elif names_hooks "$f"; then
    replace_file "$f" "$CLEAN"
    info "updated: $f (relevio hooks unregistered, rest preserved)"
  elif [ "$f" = "$SETTINGS" ]; then info "unchanged: $f (no relevio hooks registered)"; fi
done

# A command that does more than run one of them is the user's to take apart.
still_named() {
  local f script d
  for f in "$SETTINGS" .claude/settings.local.json; do
    [ -f "$f" ] && ! blank "$f" || continue
    for d in ${DELETE[@]+"${DELETE[@]}"}; do
      case "$d" in .claude/hooks/*) script="${d##*/}" ;; *) continue ;; esac
      if jq_text -e --arg script "$script" "$HOOK_JQ"' any(.hooks[]?[]?.hooks[]?; names($script))' < "$f" >/dev/null 2>&1; then
        info "NOTE: $f still runs .claude/hooks/$script, in a command that is not written as relevio
        does, so it was left. That file is gone: take the command out, or Claude Code shows an error"
      fi
    done
  done
}
still_named

# --- 2. Hooks and slash commands ---------------------------------------------
for f in ${DELETE[@]+"${DELETE[@]}"}; do rm -f "$f"; info "removed: $f"; done
[ -z "$KEPT" ] || printf '%s' "$KEPT"
for f in .claude/hooks/.gitattributes .claude/scripts/.gitattributes; do
  ours="$(attributes_of "$f")"; [ -n "$ours" ] || continue
  # shellcheck disable=SC2086  # one argument for each number
  drop_each "$f" $ours
  [ -s "$f" ] || rm "$f"
  info "removed: relevio's lines in $f"
done
# The session records, the index and its cache live in git's own directory, never in the
# repository's files, so nothing else would ever remove them.
# Every worktree of the clone shares them, and every folder of it where relevio is installed.
in_another_folder() {
  local top hook here; here="$(pwd -P)/.claude/hooks/session-start.sh"
  while read -r top; do
    while read -r hook; do
      if [ "$hook" != "$here" ]; then echo "${hook%/.claude/hooks/*}"; return 0; fi
    done < <(cd "$top" 2>/dev/null && find "$(pwd -P)" -maxdepth 7 \( -name node_modules -o -name .git -o -name .venv \) -prune -o -path '*/.claude/hooks/session-start.sh' -type f -print 2>/dev/null)
  done < <(git worktree list --porcelain | tr -d '\r' | sed -n 's/^worktree //p')
  return 1
}
if GITCOMMON="$(git rev-parse --git-common-dir 2>/dev/null)" && [ -d "$GITCOMMON/relevio" ] && top="$(in_another_folder)"; then
  info "KEPT: $GITCOMMON/relevio (session records, index, cache), because $top still has relevio"
elif [ -n "$GITCOMMON" ] && [ -d "$GITCOMMON/relevio" ]; then
  rm -rf "$GITCOMMON/relevio"; info "removed: $GITCOMMON/relevio (relevio's local state: session records, index, cache)"
fi

# Legacy: v0.18-0.19 installs shipped a relevio.md at the project root. Remove
# it only when it is provably relevio's (its title line); since v0.20 relevio
# installs no such file, so a non-matching one is the user's and stays.
if [ -L relevio.md ]; then info "KEPT: relevio.md (it is a link, and relevio installs none)"
elif [ -f relevio.md ]; then
  if grep -qF 'Session methodology (relevio v' relevio.md; then
    save_copy relevio.md; rm relevio.md; info "removed: relevio.md (legacy v0.18-0.19 methodology file)"
  else
    info "unchanged: relevio.md (not relevio's file: its title line does not match)"
  fi
fi

# --- 3. Legacy CLAUDE.md block (installs from v0.17 and earlier) ------------
if [ -n "$FROM" ]; then cut_old_block
else info "unchanged: CLAUDE.md (nothing of relevio's in it)"; fi

# --- 4. Private-mode block in .gitignore -------------------------------------
# shellcheck disable=SC2086  # one argument for each number
drop_each .gitignore $GI_OURS
if [ -n "$GI_OURS" ] && [ ! -s .gitignore ]; then
  rm .gitignore; info "removed: .gitignore (it only contained the private-mode block)"
elif [ -n "$GI_OURS" ]; then
  info "updated: .gitignore (relevio's own lines removed: its .claude/ line no longer hides that folder)"
fi
if [ -n "$EX_OURS" ]; then
  # shellcheck disable=SC2086  # one argument for each number
  drop_each "$EXCLUDE" $EX_OURS
  info "updated: $EXCLUDE (.claude/ is no longer hidden there; docs/handoff/ is)"
fi
if [ -n "$GI_SHARED" ] && [ ! -d docs/handoff ]; then
  info "KEPT: the docs/handoff/ line in .gitignore. This copy of the project has no handoffs, but
        another one can have private ones, and they would be seen there. Delete it once none has"
fi
# The handoffs stay, and were private: if git sees them, the next "git add" takes them.
EXPOSED=""
if [ -d docs/handoff ] && [ -n "$PRIVATE" ]; then
  EXPOSED="$(git ls-files --cached --others --exclude-standard -- docs/handoff 2>/dev/null | grep -v '/\.gitkeep$' || true)"
  if [ -z "$EXPOSED" ] && git check-ignore -q --no-index docs/handoff/2000-01-01_x.md 2>/dev/null; then
    info "KEPT: the docs/handoff/ line in $([ -n "$GI_LINE" ] && echo .gitignore || echo "$EXCLUDE"), because those handoffs are private and stay
        (git confirms that it ignores them). If you delete the folder, delete that line too"
  else
    [ -n "$EXPOSED" ] || EXPOSED="(any handoff written there)"
  fi
fi

# The last one: while it is here, running this again finishes what a cut left half done.
if [ -f "$INSTALLED" ] && [ ! -L "$INSTALLED" ] && carries_relevio "$INSTALLED"; then rm -f "$INSTALLED"; info "removed: $INSTALLED"; fi
rmdir .claude/hooks .claude/commands .claude/scripts .claude 2>/dev/null || true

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
# relevio keeps nothing in a relative one: it would be a folder of this project.
case "$CACHE" in /*|[A-Za-z]:[/\\]*) ;; *) CACHE="" ;; esac
if [ -n "$CACHE" ] && [ -d "$CACHE" ]; then
  if rm -rf "$CACHE" 2>/dev/null; then
    echo "Removed: $CACHE (relevio's downloaded program and its session marks). A project"
    echo "that still uses relevio downloads the program again."
  else
    echo "NOT removed: $CACHE, because something is using it. Close Claude Code and delete it."
  fi
fi
if [ -f "$CONFIG/relevio.json" ]; then
  echo "Kept: $CONFIG/relevio.json (your answers about Claude Code's settings, shared by every"
  echo "project). Delete it once no project of yours uses relevio."
fi
if [ -d "$CONFIG/relevio-alone" ]; then
  echo "Kept: $CONFIG/relevio-alone (which sessions you left working alone, shared by every"
  echo "project). Delete it once no project of yours uses relevio."
fi
# What relevio set and was left is said, and not taken away in silence: that would turn
# Claude Code's deletion and its summaries back on.
if [ "$SETTINGS_TOO" = keep ] && [ -n "$CHANGED" ]; then
  echo "Kept in Claude Code's settings, as relevio left them:"
  printf '%s\n' "$CHANGED" | sed 's/^/  /'
  echo "Delete those lines in $CONFIG/settings.json, or in the file that they name, for Claude Code's own values."
fi
if [ -z "$CHANGED" ] && [ -f "$SETTINGS" ] && jq -e '.idleCompaction == false' "$SETTINGS" >/dev/null 2>&1; then
  echo "Kept: \"idleCompaction\": false in $SETTINGS. relevio 0.24 wrote it, unless it was you. Delete that"
  echo "line and Claude Code summarizes again the long conversations that were left idle."
fi
if [ -f docs/STATE.md ]; then
  echo "Kept: docs/STATE.md (the state of the project, of the team mode). Delete it if you do not want it."
fi
if left="$(git config --local --name-only --get-regexp '^relevio\.' 2>/dev/null)"; then
  echo "Kept in this clone's git configuration: $(printf '%s' "$left" | tr '\n' ' ')"
  echo "To take them out: git config --local --remove-section relevio"
fi
if [ -n "$EXPOSED" ]; then
  { echo
    echo "WARNING: docs/handoff/ should be private, and git does NOT ignore it. It can see:"
    head -n 5 <<<"$EXPOSED" | sed 's/^/  /'
    echo "Before your next commit, add this line at the end of .gitignore:  docs/handoff/"
    echo "What git already tracks also needs:  git rm -r --cached docs/handoff"
  } >&2
fi
}
main "$@"
