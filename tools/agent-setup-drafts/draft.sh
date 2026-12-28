#!/bin/sh
# Writes pick.png, signin.png and chat.png beside this file.
cd "$(dirname "$0")" && python3 drafts.py
C="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
P=$(mktemp -d); trap 'rm -rf "$P"' EXIT
shot() { "$C" --headless=new --user-data-dir="$P" --allow-file-access-from-files --hide-scrollbars --force-device-scale-factor=2 --window-size=900,$2 --screenshot="$PWD/$1.png" "file://$PWD/$1.html" >/dev/null 2>&1; }
shot pick 890; shot signin 1750; shot chat 890
rm -f pick.html signin.html chat.html
