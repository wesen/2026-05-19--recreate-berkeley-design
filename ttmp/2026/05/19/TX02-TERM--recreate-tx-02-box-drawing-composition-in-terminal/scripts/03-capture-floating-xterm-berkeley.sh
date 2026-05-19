#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="/home/manuel/code/wesen/2026-05-19--recreate-berkeley-design"
TITLE="TX02-TERM-BERKELEY-XTERM"
OUT="${1:-$REPO_ROOT/artifacts/screenshots/tx02-terminal-xterm-berkeley.png}"
RUNNER="$REPO_ROOT/ttmp/2026/05/19/TX02-TERM--recreate-tx-02-box-drawing-composition-in-terminal/scripts/02-run-terminal-renderer.sh"

mkdir -p "$(dirname "$OUT")"

if command -v xdotool >/dev/null 2>&1; then
  while read -r wid; do
    [[ -n "$wid" ]] && xdotool windowclose "$wid" || true
  done < <(xdotool search --name "$TITLE" 2>/dev/null || true)
fi
sleep 0.5

xterm \
  -T "$TITLE" \
  -geometry 122x52 \
  -fa "Berkeley Mono" \
  -fs 10 \
  -bg white \
  -fg black \
  -e "$RUNNER" \
  >/tmp/tx02-xterm.out 2>/tmp/tx02-xterm.err &

sleep 2
wid="$(xdotool search --name "$TITLE" | tail -1)"
xdotool windowactivate "$wid" || true

# The machine uses i3; without floating mode the terminal tiles too narrowly and wraps.
i3-msg "[title=\"$TITLE\"] floating enable, resize set 1500 900, move position center" >/tmp/tx02-i3-xterm-msg.out
sleep 1

import -window "$wid" "$OUT"
file "$OUT"
