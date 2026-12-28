#!/bin/sh
# Writes first.png, button.png and folders.png beside this file.
cd "$(dirname "$0")" && python3 drafts.py
C="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
P=$(mktemp -d); trap 'rm -rf "$P"' EXIT
shot() { "$C" --headless=new --user-data-dir="$P" --allow-file-access-from-files --hide-scrollbars --force-device-scale-factor=2 --window-size=900,$2 --screenshot="$PWD/$1.png" "file://$PWD/$1.html" >/dev/null 2>&1; }
shot first 890; shot button 1750; shot folders 1750
rm -f first.html button.html folders.html
