#!/usr/bin/env bash
set -euo pipefail
cd /home/manuel/code/wesen/2026-05-19--recreate-berkeley-design
mkdir -p artifacts/screenshots artifacts/comparison
vhs ttmp/2026/05/19/TX02-TERM--recreate-tx-02-box-drawing-composition-in-terminal/scripts/06-capture-full-vhs.tape

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT
convert artifacts/screenshots/tx02-terminal-vhs-berkeley.gif -coalesce "$tmpdir/frame-%03d.png"
last_frame="$(find "$tmpdir" -name 'frame-*.png' | sort | tail -1)"
cp "$last_frame" artifacts/screenshots/tx02-terminal-vhs-berkeley.png

# Crop the VHS terminal frame to the composition region before making a side-by-side comparison.
convert artifacts/screenshots/tx02-terminal-vhs-berkeley.png -crop 1280x840+35+45 +repage artifacts/screenshots/tx02-terminal-vhs-berkeley-crop.png
convert artifacts/reference/goal-composition.png -resize 1100x1100 artifacts/comparison/reference-1100.png
convert artifacts/screenshots/tx02-terminal-vhs-berkeley-crop.png -resize 1100x1100 artifacts/comparison/terminal-vhs-berkeley-1100.png
convert +append artifacts/comparison/reference-1100.png artifacts/comparison/terminal-vhs-berkeley-1100.png artifacts/comparison/reference-vs-terminal-vhs-berkeley.png

file artifacts/screenshots/tx02-terminal-vhs-berkeley.gif \
  artifacts/screenshots/tx02-terminal-vhs-berkeley.png \
  artifacts/screenshots/tx02-terminal-vhs-berkeley-crop.png \
  artifacts/comparison/reference-vs-terminal-vhs-berkeley.png
