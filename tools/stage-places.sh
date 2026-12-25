#!/bin/bash
# A relay and a server with a home of made-up folders, for the UI test ConnectFolder (docs/testing.md).
# tools/stage-places.sh <empty dir with relayd and hegemon> <port>; writes <dir>/digits.txt, moves work/api away and back when the test asks; ends when <dir>/stop appears.
S=$(cd "$1" && pwd -P) PORT=$2 H=$S/home
mkdir -p "$S/data" "$S/shots" "$S/state"; rm -f "$S/stop" "$S"/shots/ask-*
mkdir -p "$H"/Dev/notes "$H"/work/{api,flower-shop,mobile,"Макеты"} "$H"/work/api/docs "$H"/sites/{old-site,blog} "$H"/Documents/{Диплом,Letters} "$H"/{Desktop,Music,empty,.claude/projects,.codex/sessions/2026/08/14}
for d in work/api work/flower-shop work/mobile sites/old-site Documents/Диплом Dev/notes; do git -C "$H/$d" init -q; echo "# $(basename "$d")" > "$H/$d/README.md"; done
echo "{\"projects\": {\"$H/work/flower-shop\": {}, \"$H/Documents/Диплом\": {}, \"$H/sites/old-site\": {}}}" > "$H/.claude.json"
enc() { python3 -c 'import re,sys; print(re.sub(r"[^a-zA-Z0-9]", "-", sys.argv[1]))' "$1"; }
for d in work/flower-shop Documents/Диплом sites/old-site; do mkdir -p "$H/.claude/projects/$(enc "$H/$d")"; done
touch -t "$(date -v-1d +%Y%m%d%H%M)" "$H/.claude/projects/$(enc "$H/Documents/Диплом")"
touch -t "$(date -v-130d +%Y%m%d%H%M)" "$H/.claude/projects/$(enc "$H/sites/old-site")"
echo "{\"payload\": {\"cwd\": \"$H/work/flower-shop\"}}" > "$H/.codex/sessions/2026/08/14/rollout-2026-08-14T10-00-00-x.jsonl"
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$H/Dev\", \"mac_name\": \"MacBook Air\"}" > "$S/config.json"
export HOME=$H CODEX_HOME=$H/.codex TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json
unset XDG_DATA_HOME
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" >> "$S/relay.log" 2>&1 & relay=$!
sleep 1
"$S/hegemon" serve >> "$S/serve.log" 2>&1 & serve=$!
trap 'kill $serve $relay; wait 2>/dev/null' EXIT
sleep 3
"$S/hegemon" pair --no-wait | grep -oE '[0-9]{3} [0-9]{3} [0-9]{3}' | head -1 | tr -d ' ' > "$S/digits.txt"
echo "ready $(cat "$S/digits.txt")"
while [ ! -e "$S/stop" ]; do
  if [ -e "$S/shots/ask-move" ]; then mkdir -p "$H/moved"; mv "$H/work/api" "$H/moved/backend"; rm "$S/shots/ask-move"; echo moved; fi
  sleep 0.2
done
