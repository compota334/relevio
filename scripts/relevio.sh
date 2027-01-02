#!/usr/bin/env bash
# relevio v0.35.0
# relevio: find this machine's build of the relevio program and run it.
#
# Every other .sh file of relevio is a door that comes through here. The program
# is one file per system, too big to keep in the repository: it is downloaded
# once per version from relevio's own GitHub release, and used only if its
# SHA-256 is the one written in relevio-checksums.txt, next to this file. Each
# session start checks it again. After that nothing here touches the network.
#
# Usage: relevio.sh <command> [arguments]
#   RELEVIO_BIN=<path>  use that build instead (for developing relevio)
# Exit 3 when there is no program to run, with the reason on stderr.
set -u
VERSION=0.35.0
case "$0" in */*) here="$(cd "${0%/*}" && pwd)" ;; *) here="$PWD" ;; esac
export RELEVIO_SCRIPTS_DIR="$here"
# This runs on every tool call, so up to the last exec it starts no program:
# the system and the processor come from bash itself.
fail() { echo "relevio: $1" >&2; exit 3; }
# A relative folder would be another one in each project, with whatever it holds.
# C:/ is a folder from the root on Windows only.
cache="${XDG_CACHE_HOME:-$HOME/.cache}"
case "$OSTYPE" in msys*|cygwin*|win32*) root='[A-Za-z]:[/\\]*' ;; *) root='/*' ;; esac
case "$cache" in
  /*|$root) ;;
  *) fail "XDG_CACHE_HOME is not a path from the root, so relevio will not keep or run its program there. Set it to a full path, or unset it." ;;
esac
if [ -n "${RELEVIO_BIN:-}" ]; then exec "$RELEVIO_BIN" "$@"; fi

case "$OSTYPE" in
  linux*) os=linux ;; darwin*) os=darwin ;; msys*|cygwin*|win32*) os=windows ;;
  *) fail "there is no build for this system ($OSTYPE)." ;;
esac
case "$HOSTTYPE" in
  x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;;
  *) fail "there is no build for this processor ($HOSTTYPE)." ;;
esac
name="relevio-$os-$arch"; [ "$os" != windows ] || name="$name.exe"
want=""
if [ -r "$here/relevio-checksums.txt" ]; then
  while read -r sum file; do [ "$file" != "$name" ] || want="$sum"; done < "$here/relevio-checksums.txt"
fi
[ -n "$want" ] || fail "relevio-checksums.txt has no line for $name, so there is nothing to compare a download with. Reinstall relevio."
dir="$cache/relevio/bin"
# The hash is part of the name: a file under it was checked when it was put there.
bin="$dir/${want:0:16}-$name"
sum_of() { if command -v sha256sum >/dev/null 2>&1; then sha256sum < "$1"; else shasum -a 256 < "$1"; fi; }
# Once per session, and not on each call: it reads the whole program.
if [ "${1:-} ${2:-}" = "hook session-start" ] && [ -x "$bin" ]; then
  got=""; [ ! -f "$bin" ] || got="$(sum_of "$bin" 2>/dev/null)" && [ -n "$got" ] || fail "its program, $bin, could not be checked (sha256sum or shasum is needed), so it was not run."
  if [ "${got%% *}" != "$want" ]; then
    rm -f "$bin" 2>/dev/null; gone="It was removed, and a new session downloads a good one."
    [ ! -e "$bin" ] || gone="It could not be removed: that file has to be deleted by hand."
    fail "its program, $bin, changed after it was downloaded and checked, so it was not run. $gone Tell the user that something on this computer changed it."
  fi
fi
[ ! -x "$bin" ] || exec "$bin" "$@"

# Downloads the program. $1 is how many seconds it may take, empty for as long as
# it needs; a connection that sends nothing for a minute is given up either way.
download() {
  mkdir -p "$dir" 2>/dev/null && chmod 700 "$dir" 2>/dev/null || fail "cannot write to $dir."
  tmp="$dir/.download.$$"; trap 'rm -f "$tmp"' EXIT
  curl -fsSL --connect-timeout 10 --speed-limit 1 --speed-time 60 ${1:+--max-time "$1"} -o "$tmp" "$url" 2>/dev/null || return 1
  got="$(sum_of "$tmp")"
  [ "${got%% *}" = "$want" ] || fail "the program downloaded from $url is not the one this version expects, so it was thrown away. Tell the user to report it to relevio's author."
  chmod 755 "$tmp" && mv "$tmp" "$bin" || fail "cannot write to $dir."
  trap - EXIT
}
# The same with nobody waiting. The mark keeps the tool calls that come meanwhile
# from starting it again, and spaces the attempts when there is no network.
mark="$dir/.fetching-${want:0:16}"
download_later() {
  mkdir -p "$dir" 2>/dev/null && chmod 700 "$dir" 2>/dev/null || return 0
  [ -z "$(find "$mark" -mmin +30 2>/dev/null)" ] || rm -f "$mark"
  ( set -C; : > "$mark" ) 2>/dev/null || return 0
  nohup bash "$here/relevio.sh" download </dev/null >/dev/null 2>&1 &
}
url="${RELEVIO_DOWNLOAD_URL:-https://github.com/compota334/relevio/releases/download/v$VERSION}/$name"
command -v curl >/dev/null 2>&1 || fail "curl is missing, and relevio needs it to download its program. Install it (Ubuntu and Debian: sudo apt install curl)."

case "${1:-} ${2:-}" in
  # These two run by themselves, many times, and must never hold up the agent. The
  # meter gets here when relevio is updated under an open session, which was told
  # that silence means a low usage: it has to come back without anybody's help.
  "hook context-warn") download_later; fail "its program is not on this machine yet." ;;
  "hook session-end"|"hook turn-end") fail "its program is not on this machine yet." ;;
  "download ") download "" && rm -f "$mark"; exit 0 ;;
esac
download 50 || { download_later; fail "its program could not be downloaded from $url in time (no network, a slow one, or GitHub did not answer). It goes on trying in the background: a new session in a few minutes should find it."; }
rm -f "$mark"
exec "$bin" "$@"
