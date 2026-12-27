#!/usr/bin/env bash
# Build the relevio program for every system and write their checksums.
#
#   bash tools/release/build.sh <out dir>          build and update the checksums
#   bash tools/release/build.sh --check <out dir>  build and compare with them
#
# The same source and the same Go version give the same bytes on any machine, so
# anyone can run --check and confirm that the published files come from this
# code. scripts/relevio.sh refuses a download whose checksum is not listed.
set -euo pipefail
check=no; [ "${1:-}" != --check ] || { check=yes; shift; }
out="${1:?usage: build.sh [--check] <out dir>}"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
want="$(sed -n 's/^toolchain go//p' "$root/go.mod")"
have="$(cd "$root" && go env GOVERSION)"
[ "$have" = "go$want" ] || { echo "build.sh: needs Go $want (go.mod), found $have: another version gives other bytes" >&2; exit 1; }
mkdir -p "$out"; out="$(cd "$out" && pwd)"
cd "$root"
export CGO_ENABLED=0 GOFLAGS= GOAMD64=v1 GOARM64=v8.0
for t in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  name="relevio-${t%/*}-${t#*/}"; [ "${t%/*}" != windows ] || name="$name.exe"
  GOOS="${t%/*}" GOARCH="${t#*/}" go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o "$out/$name" ./cmd/relevio
done
sums="$(cd "$out" && for f in relevio-*; do
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$f"; else shasum -a 256 "$f"; fi
done | awk '{ sub(/^\*/, "", $2); print $1 "  " $2 }')"
if [ "$check" = yes ]; then
  diff <(printf '%s\n' "$sums") scripts/relevio-checksums.txt \
    && echo "build.sh: every file matches scripts/relevio-checksums.txt"
else
  printf '%s\n' "$sums" > scripts/relevio-checksums.txt
  echo "build.sh: wrote scripts/relevio-checksums.txt"
fi
