#!/usr/bin/env bash
# relevio v0.25.4
# relevio: find this machine's build of the relevio program and run it.
#
# Every other .sh file of relevio is a door that comes through here. The program
# is one file per system, too big to keep in the repository: it is downloaded
# once per version from relevio's own GitHub release, and used only if its
# SHA-256 is the one written in relevio-checksums.txt, next to this file. After
# that nothing here touches the network.
#
# Usage: relevio.sh <command> [arguments]
#   RELEVIO_BIN=<path>  use that build instead (for developing relevio)
# Exit 3 when there is no program to run, with the reason on stderr.
set -u
VERSION=0.25.4
case "$0" in */*) here="$(cd "${0%/*}" && pwd)" ;; *) here="$PWD" ;; esac
export RELEVIO_SCRIPTS_DIR="$here"
if [ -n "${RELEVIO_BIN:-}" ]; then exec "$RELEVIO_BIN" "$@"; fi

# This runs on every tool call, so up to the last exec it starts no program:
# the system and the processor come from bash itself.
fail() { echo "relevio: $1" >&2; exit 3; }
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
dir="${XDG_CACHE_HOME:-$HOME/.cache}/relevio/bin"
# The hash is part of the name: a file under it was checked when it was put there.
bin="$dir/${want:0:16}-$name"
[ ! -x "$bin" ] || exec "$bin" "$@"

# Only what somebody is waiting for downloads. The meter and the session end run
# by themselves, many times: with a bad network each would stall the agent.
case "${1:-} ${2:-}" in
  "hook context-warn"|"hook session-end") fail "its program is not on this machine yet." ;;
esac
mkdir -p "$dir" 2>/dev/null && chmod 700 "$dir" 2>/dev/null || fail "cannot write to $dir."
tmp="$dir/.download.$$"; trap 'rm -f "$tmp"' EXIT
url="${RELEVIO_DOWNLOAD_URL:-https://github.com/compota334/relevio/releases/download/v$VERSION}/$name"
curl -fsSL --connect-timeout 10 --max-time 50 -o "$tmp" "$url" 2>/dev/null \
  || fail "its program could not be downloaded from $url (no network, or GitHub did not answer). The next session tries again."
if command -v sha256sum >/dev/null 2>&1; then got="$(sha256sum < "$tmp")"; else got="$(shasum -a 256 < "$tmp")"; fi
[ "${got%% *}" = "$want" ] || fail "the program downloaded from $url is not the one this version expects, so it was thrown away. Tell the user to report it to relevio's author."
chmod 755 "$tmp" && mv "$tmp" "$bin" || fail "cannot write to $dir."
trap - EXIT
exec "$bin" "$@"
