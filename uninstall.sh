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
sum_of() { LC_ALL=C tr -d '\r' < "$1" | if command -v sha256sum >/dev/null 2>&1; then sha256sum; else shasum -a 256; fi | cut -d' ' -f1; }
# The numbers of the lines that are exactly $2, whatever their line ending. Files of the
# user are cut and joined with head and tail, which keep every byte on every system.
lines_of() { LC_ALL=C tr -d '\r\000' < "$1" | LC_ALL=C grep -nxE -- "$2" | cut -d: -f1 || true; }
# Takes one line out of a file, and leaves every other byte and the file's mode.
drop_line() {
  local new; new="$(mktemp)"
  { [ "$2" -eq 1 ] || head -n "$(($2 - 1))" "$1"; tail -n "+$(($2 + 1))" "$1"; } > "$new"
  cat "$new" > "$1"; rm "$new"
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

if not_ordinary .claude/settings.json; then
  fail ".claude/settings.json is a link, or is not an ordinary file, so relevio does not write it.
       Nothing was removed. Put an ordinary file there, and run this again."
fi

# --- 0. Claude Code's settings, while the program that can restore them is here ---
ASKER=.claude/scripts/relevio-settings.sh
CHANGED=""
if [ -f "$ASKER" ] && [ "$SETTINGS_TOO" = keep ]; then
  CHANGED="$(bash "$ASKER" changed 2>/dev/null)" || CHANGED="(relevio could not read which ones)"
elif [ -f "$ASKER" ]; then
  CHANGED="$(bash "$ASKER" changed 2>&1)" || fail "relevio could not look at what it changed in Claude Code's settings:
$CHANGED
       Nothing was removed. To go on and leave them as they are: --keep-settings"
  if [ -n "$CHANGED" ]; then
    echo "relevio changed this in Claude Code's settings, and it counts for all your projects:"
    printf '%s\n' "$CHANGED" | sed 's/^/  /'
    echo "If you put it back:"
    case "$CHANGED" in *cleanupPeriodDays*)
      echo "  - Claude Code deletes old conversations again (30 days, unless you had another number)."
      echo "    Copy ~/.claude/projects first if you want to keep them." ;;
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
    bash "$ASKER" restore || fail "the settings were not put back. Nothing was removed."
  fi
elif [ "$SETTINGS_TOO" = restore ] && [ ! -f .claude/scripts/relevio.sh ] && [ ! -f .claude/hooks/session-start.sh ]; then
  fail "relevio is not installed in this project, so there is nothing here to put the
       settings back with. Run this in a project that has it, or install it first. By hand:
       https://github.com/compota334/relevio/blob/main/docs/install.md#uninstall"
elif [ "$SETTINGS_TOO" = restore ]; then
  fail "this project has no $ASKER: relevio 0.33 and older cannot put the settings
       back. Nothing was removed. Update first (install.sh --update), then uninstall."
fi

# --- 1. Hooks and slash commands ---------------------------------------------
# Only what has exactly the content that relevio installed is deleted.
command -v sha256sum >/dev/null 2>&1 || command -v shasum >/dev/null 2>&1 \
  || fail "sha256sum or shasum is needed to tell relevio's files from yours. Nothing was removed."
INSTALLED=.claude/scripts/relevio-installed.txt
OWN_HOOKS=""   # hooks of the user's with the name of one of relevio's: they stay registered
as_installed() {
  local sum; sum="$(sum_of "$1")"
  case "$RELEASED" in *[[:space:]]"${sum:0:12}"[[:space:]]*) return 0 ;; esac
  [ -f "$INSTALLED" ] && [ ! -L "$INSTALLED" ] && [ -n "$(lines_of "$INSTALLED" "$sum  $1")" ]
}
for f in .claude/hooks/context-warn.sh .claude/hooks/session-start.sh .claude/hooks/session-end.sh .claude/hooks/turn-end.sh \
         .claude/commands/handoff.md .claude/commands/kickoff.md .claude/commands/revisit.md \
         .claude/scripts/relevio.sh .claude/scripts/relevio-checksums.txt .claude/scripts/relevio-*.sh .claude/scripts/relevio-*.py; do
  if [ -L "$f" ]; then info "KEPT: $f (it is a link, and relevio installs none)"
  elif [ ! -f "$f" ]; then continue
  elif as_installed "$f"; then rm "$f"; info "removed: $f"; continue
  elif carries_relevio "$f"; then
    info "KEPT: $f (it is relevio's, but was changed after relevio installed it. Without relevio it
        does not work: delete it if you do not want those changes)"
    continue
  else info "KEPT: $f (it is not relevio's: only the name is the same)"; fi
  case "$f" in .claude/hooks/*) OWN_HOOKS="$OWN_HOOKS ${f##*/} " ;; esac
done
if [ -f "$INSTALLED" ] && [ ! -L "$INSTALLED" ] && carries_relevio "$INSTALLED"; then rm "$INSTALLED"; info "removed: $INSTALLED"; fi
for f in .claude/hooks/.gitattributes .claude/scripts/.gitattributes; do
  [ -f "$f" ] && [ ! -L "$f" ] || continue
  ours="$(lines_of "$f" '(context-warn\.sh|session-start\.sh|session-end\.sh|turn-end\.sh|relevio\*) text eol=lf' | sort -rn)"
  [ -n "$ours" ] || continue
  for n in $ours; do drop_line "$f" "$n"; done
  [ -s "$f" ] || rm "$f"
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
# Over the file it came from, with the mode that one had.
replace_settings() {
  local beside="$SETTINGS.relevio.$$"
  cp -p "$SETTINGS" "$beside" && cat "$1" > "$beside" && mv "$beside" "$SETTINGS" \
    || { rm -f "$beside"; fail "could not write $SETTINGS"; }
  rm -f "$1"
}
if [ -f "$SETTINGS" ]; then
  command -v jq >/dev/null 2>&1 || fail "jq is required to clean $SETTINGS. Install it, or edit the file by hand."
  jq -e . "$SETTINGS" >/dev/null 2>&1 || fail "$SETTINGS is not valid JSON. Clean it by hand: remove the
       PostToolUse entry referencing context-warn.sh, the SessionStart entry
       referencing session-start.sh, the SessionEnd entry referencing
       session-end.sh and the Stop entry referencing turn-end.sh."
  TMP="$(mktemp)"
  # Drop relevio's hooks by their whole command, since somebody else's can have the
  # same file name, and only them: an entry can hold others. Then prune what that left
  # empty, and nothing that was empty already.
  jq --arg own "$OWN_HOOKS" '
    def ours($script): .command == "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/" + $script;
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
  ' "$SETTINGS" > "$TMP"
  if [ "$(cat "$TMP")" = "{}" ]; then
    rm "$SETTINGS" "$TMP"
    info "removed: $SETTINGS (nothing left in it)"
  elif cmp -s "$TMP" "$SETTINGS"; then
    rm "$TMP"
    info "unchanged: $SETTINGS (no relevio hooks registered)"
  else
    replace_settings "$TMP"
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
EXPOSED=""
if [ -L .gitignore ]; then
  info "unchanged: .gitignore (it is a link)"
elif [ -f .gitignore ] && start="$(lines_of .gitignore "$GI_START")" && [ -n "$start" ]; then
  start="${start%%[!0-9]*}"; end=""
  for n in $(lines_of .gitignore "$GI_END"); do [ "$n" -lt "$start" ] || { end="$n"; break; }; done
  # With no end marker, only the lines where relevio wrote its own can be its own.
  [ -n "$end" ] || end=$((start + 2))
  ours='\.claude/'
  [ -d docs/handoff ] || ours="\.claude/|docs/handoff/|$GI_START|$GI_END"
  changed=""
  for n in $(lines_of .gitignore "$ours" | sort -rn); do
    [ "$n" -ge "$start" ] && [ "$n" -le "$end" ] || continue
    drop_line .gitignore "$n"; changed=1
  done
  if [ ! -s .gitignore ]; then
    rm .gitignore; info "removed: .gitignore (it only contained the private-mode block)"
  elif [ -n "$changed" ]; then
    info "updated: .gitignore (relevio's own lines removed: its .claude/ line no longer hides that folder)"
  fi
fi
# The handoffs stay, and were private: if git sees them, the next "git add" takes them.
if [ -d docs/handoff ] && [ -n "${start:-}" ]; then
  EXPOSED="$(git ls-files --cached --others --exclude-standard -- docs/handoff 2>/dev/null | grep -v '/\.gitkeep$' || true)"
  if [ -z "$EXPOSED" ] && git check-ignore -q --no-index docs/handoff/2000-01-01_x.md 2>/dev/null; then
    info "KEPT: the docs/handoff/ line in .gitignore, because those handoffs are private and stay
        (git confirms that it ignores them). If you delete the folder, delete that line too"
  else
    [ -n "$EXPOSED" ] || EXPOSED="(any handoff written there)"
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
# What relevio set and was left is said, and not taken away in silence: that would turn
# Claude Code's deletion and its summaries back on.
if [ "$SETTINGS_TOO" = keep ] && [ -n "$CHANGED" ]; then
  echo "Kept in Claude Code's settings, as relevio left them:"
  printf '%s\n' "$CHANGED" | sed 's/^/  /'
  echo "Delete those lines in $CONFIG/settings.json for Claude Code's own values."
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
