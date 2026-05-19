#!/usr/bin/env bash
set -euo pipefail
cd /home/manuel/code/wesen/2026-05-19--recreate-berkeley-design
printf '\033[H\033[2J'
go run ./cmd/tx02term --no-clear
printf '\n\nTX02 terminal recreation — press Ctrl+C to close\n'
sleep 300
