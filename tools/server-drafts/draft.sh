#!/bin/sh
# Writes variants.png and states.png beside this file.
cd "$(dirname "$0")" && python3 drafts.py
C="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
P=$(mktemp -d); trap 'rm -rf "$P"' EXIT
shot() { "$C" --headless=new --user-data-dir="$P/$1" --allow-file-access-from-files --hide-scrollbars --force-device-scale-factor=2 --window-size=1080,$2 --screenshot="$PWD/$1.png" "file://$PWD/$1.html" >/dev/null 2>&1; }
shot variants 750 & shot states 1640 & wait
rm -f variants.html states.html
