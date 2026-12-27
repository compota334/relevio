#!/usr/bin/env bash
# relevio v0.25.4
# relevio: find this machine's build of the relevio program and run it.
#
# Every other .sh file of relevio is a door that comes through here. The program
# is one file per system, too big to keep in the repository: it is downloaded
# once per version from relevio's own GitHub release, and used only if its
# SHA-256 is the one written in relevio-checksums.txt, next to this file. After that
# nothing here touches the network.
#
# Usage: relevio.sh <command> [arguments]
#   RELEVIO_BIN=<path>  use that build instead (for developing relevio)
set -u
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export RELEVIO_SCRIPTS_DIR="$here"
if [ -n "${RELEVIO_BIN:-}" ]; then exec "$RELEVIO_BIN" "$@"; fi

fail() { echo "relevio: $1" >&2; exit 3; }
case "$(uname -s)" in
  Linux) os=linux ;; Darwin) os=darwin ;; MINGW*|MSYS*|CYGWIN*) os=windows ;;
  *) fail "there is no build for this system ($(uname -s))." ;;
esac
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;;
  *) fail "there is no build for this processor ($(uname -m))." ;;
esac
name="relevio-$os-$arch"; [ "$os" != windows ] || name="$name.exe"
version="$(sed -n '2s/^# relevio v//p' "${BASH_SOURCE[0]}")"
want="$(awk -v n="$name" '$2 == n { print $1; exit }' "$here/relevio-checksums.txt" 2>/dev/null)"
[ -n "$want" ] || fail "relevio-checksums.txt has no line for $name, so there is nothing to compare a download with. Reinstall relevio."
dir="${XDG_CACHE_HOME:-$HOME/.cache}/relevio/bin"
# The hash is part of the name: a file under it was checked when it was put there.
bin="$dir/${want:0:16}-$name"
if [ ! -x "$bin" ]; then
  mkdir -p "$dir" && chmod 700 "$dir" || fail "cannot write to $dir."
  tmp="$dir/.download.$$"; trap 'rm -f "$tmp"' EXIT
  url="${RELEVIO_DOWNLOAD_URL:-https://github.com/compota334/relevio/releases/download/v$version}/$name"
  curl -fsSL --retry 2 --max-time 120 -o "$tmp" "$url" 2>/dev/null \
    || fail "its program could not be downloaded from $url (no network, or GitHub did not answer). It tries again the next time."
  if command -v sha256sum >/dev/null 2>&1; then got="$(sha256sum "$tmp")"; else got="$(shasum -a 256 "$tmp")"; fi
  [ "${got%% *}" = "$want" ] || fail "the program downloaded from $url is not the one this version expects, so it was thrown away. Tell relevio's author."
  chmod 755 "$tmp" && mv "$tmp" "$bin" || fail "cannot write to $dir."
  trap - EXIT
fi
exec "$bin" "$@"
