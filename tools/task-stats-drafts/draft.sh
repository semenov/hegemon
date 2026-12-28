#!/bin/sh
# Writes history.png and stats.png beside this file.
cd "$(dirname "$0")" && export SCRATCH=$(mktemp -d) && trap 'rm -rf "$SCRATCH"' EXIT && python3 stats.py || exit 1
C="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
shot() { "$C" --headless=new --user-data-dir="$SCRATCH" --allow-file-access-from-files --hide-scrollbars --force-device-scale-factor=2 --window-size=900,$2 --screenshot="$PWD/$1.png" "file://$PWD/$1.html" >/dev/null 2>&1; }
shot history 1990; shot stats 1000
rm -f history.html stats.html
