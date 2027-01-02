#!/usr/bin/env bash
# Rebuild docs/assets/demo.gif (and demo.mp4, for the website) from a REAL
# Claude Code session: demo-project.sh makes a small project whose last session
# left a handoff, record.py opens claude there in a pseudo-terminal and asks what
# relevio is, does a kickoff with a task and answers in the panel, render.py draws each screen, ffmpeg turns the frames into a
# GIF and the GIF into a video.
#
#   bash tools/demo/make-gif.sh
#
# It runs a real session (it costs tokens and appears in your session list) in
# auto permission mode, because nobody is there to answer a permission prompt.
# The first time it stops: Claude Code asks whether you trust the demo folder, and
# only you answer that. Run claude in tools/demo/shop-api, say yes, leave, and run
# this again.
# Needs: claude, ffmpeg, uv, and the DejaVu and Noto fonts. pyte is pinned:
# render.py overrides its SGR parsing to keep faint text.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/../.." && pwd)"
for t in claude ffmpeg uv; do
  command -v "$t" >/dev/null || { echo "make-gif: '$t' is not installed" >&2; exit 1; }
done
venv="$here/.venv"
[ -x "$venv/bin/python" ] || uv venv -q "$venv"
VIRTUAL_ENV="$venv" uv pip install -q pyte==0.8.2 pillow==13.0.0 fonttools==4.68.0
work="$(mktemp -d)"
project="$here/shop-api" # made again every time, and left there: see above
rm -rf "$project"
trap 'rm -rf "$work"' EXIT
bash "$here/demo-project.sh" "$repo" "$project"
# An archive of its own: the one of this computer says how many conversations it has.
RELEVIO_HOME="$work/archive" python3 "$here/record.py" "$project" "$repo/panel" "$work/demo.cast" \
  "say: what is relevio?" \
  "say: /kickoff do the first pending item. Reply in English, short" \
  "say: /relevio-panel" "keys: 1 right y"
[ -z "${KEEP_CAST:-}" ] || cp "$work/demo.cast" "$KEEP_CAST"
"$venv/bin/python" "$here/render.py" "$work/demo.cast" "$work/frames"
# 8 frames per second, 800 px wide and 64 colors keep the GIF small: the plugin
# copies the whole repository on every install.
(cd "$work/frames" && ffmpeg -v error -y -f concat -safe 0 -i list.txt \
  -vf "fps=8,scale=800:-1:flags=lanczos,split[a][b];[a]palettegen=max_colors=64:stats_mode=diff[p];[b][p]paletteuse=dither=none:diff_mode=rectangle" \
  -loop 0 "$repo/docs/assets/demo.gif"
# The website's video comes from the same pictures and not from the GIF, which has few colors and half the size.
ffmpeg -v error -y -f concat -safe 0 -i list.txt -movflags +faststart -pix_fmt yuv420p \
  -vf "fps=12,scale=1600:-2:flags=lanczos" -c:v libx264 -crf 24 -preset veryslow -tune animation "$repo/docs/assets/demo.mp4")
# What a page shows before it plays: the panel, which is near the end.
last="$(ffprobe -v error -show_entries format=duration -of csv=p=0 "$repo/docs/assets/demo.mp4")"
ffmpeg -v error -y -ss "$(awk "BEGIN { print $last - 9.5 }")" -i "$repo/docs/assets/demo.mp4" -frames:v 1 -q:v 4 "$repo/docs/assets/demo.jpg"
echo "make-gif: wrote docs/assets/demo.gif ($(du -h "$repo/docs/assets/demo.gif" | cut -f1)) and demo.mp4 ($(du -h "$repo/docs/assets/demo.mp4" | cut -f1)). Look at them before committing: they show whatever the session printed."
