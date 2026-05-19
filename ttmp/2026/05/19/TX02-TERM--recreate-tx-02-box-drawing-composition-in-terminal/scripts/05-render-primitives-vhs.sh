#!/usr/bin/env bash
set -euo pipefail
cd /home/manuel/code/wesen/2026-05-19--recreate-berkeley-design
mkdir -p artifacts/screenshots
vhs ttmp/2026/05/19/TX02-TERM--recreate-tx-02-box-drawing-composition-in-terminal/scripts/04-capture-primitives-vhs.tape
# Extract a static review screenshot from the generated GIF.
# VHS writes optimized partial frames, so coalesce before selecting the final frame.
tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT
convert artifacts/screenshots/primitives-berkeley.gif -coalesce "$tmpdir/frame-%03d.png"
last_frame="$(find "$tmpdir" -name 'frame-*.png' | sort | tail -1)"
cp "$last_frame" artifacts/screenshots/primitives-berkeley.png
file artifacts/screenshots/primitives-berkeley.gif artifacts/screenshots/primitives-berkeley.png
