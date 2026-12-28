#!/bin/sh
# Writes start.png, home.png and limits.png beside this file.
cd "$(dirname "$0")" && python3 drafts.py
C="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
P=$(mktemp -d); trap 'rm -rf "$P"' EXIT
shot() { "$C" --headless=new --user-data-dir="$P/$1" --allow-file-access-from-files --hide-scrollbars --force-device-scale-factor=2 --window-size=900,$2 --screenshot="$PWD/$1.png" "file://$PWD/$1.html" >/dev/null 2>&1; }
shot start 1850 & shot home 1850 & shot limits 1310 & wait
rm -f start.html home.html limits.html
