#!/usr/bin/env bash
# Rebuild docs/assets/social-preview.png (1280x640) from social-preview.html.
#
#   bash tools/demo/make-social-preview.sh
#
# This chromium clips the bottom of the viewport, so it renders taller and
# ffmpeg crops. The snap build cannot write to /tmp, hence the raw file next
# to the page. Afterwards upload the PNG by hand: Settings, General, Social
# preview (GitHub has no API for it).
set -euo pipefail
assets="$(cd "$(dirname "$0")/../../docs/assets" && pwd)"
for t in chromium ffmpeg; do
  command -v "$t" >/dev/null || { echo "make-social-preview: '$t' is not installed" >&2; exit 1; }
done
raw="$assets/.social-preview-raw.png"
trap 'rm -f "$raw"' EXIT
chromium --headless=new --disable-gpu --hide-scrollbars --screenshot="$raw" \
  --window-size=1280,800 "file://$assets/social-preview.html" 2>/dev/null
ffmpeg -v error -y -i "$raw" -vf crop=1280:640:0:0 "$assets/social-preview.png"
echo "make-social-preview: wrote docs/assets/social-preview.png"
