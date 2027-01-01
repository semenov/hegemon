#!/bin/bash
# The direct way and the relay's, for the UI test DirectWay (docs/testing.md): a relay, a server with a stand-in for Claude, and a gate before its direct
# port, which "away" shuts as leaving home does. tools/two-ways.sh <empty dir with relayd and lunokod> <port>; ends when <dir>/stop appears.
S=$1 PORT=$2 here=$(cd "$(dirname "$0")" && pwd)
export LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json PATH="$S/bin:$PATH"
mkdir -p "$S/state" "$S/data" "$S/bin" "$S/shots" "$S/projects/shop"
rm -f "$S/stop" "$S"/shots/ask-*
cp "$here/claude-mock.py" "$S/bin/claude"; chmod +x "$S/bin/claude"
python3 -c 'import json,sys; json.dump([{"say": " ".join(f"w{i}" for i in range(1, 1501)) + " end."}], open(sys.argv[1], "w"))' "$S/projects/shop/claude-mock.json"
git -C "$S/projects/shop" init -q
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\", \"mac_name\": \"studio\"}" > "$LUNOKOD_CONFIG"
relay_on() { PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" >> "$S/relay.log" 2>&1 & relay=$!; }
off() { [ -n "$1" ] && kill "$1" 2>/dev/null && wait "$1" 2>/dev/null; }
gate_on() { python3 "$here/two-ways-gate.py" "$at" $((PORT + 1)) "$direct" & gate=$!; }
LUNOKOD_AGENTS=staged "$S/lunokod" serve >> "$S/serve.log" 2>&1 & server=$!
trap 'off $gate; off $server; off $relay' EXIT
for _ in $(seq 40); do [ -e "$S/state/direct.json" ] && break; sleep 0.5; done
read -r direct at < <(python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); print(d["port"], (d["at"] or ["127.0.0.1"])[0])' "$S/state/direct.json")
[ "$at" = 127.0.0.1 ] && { echo "this computer is in no network"; exit 1; }
echo "{\"port\":$((PORT + 1)),\"at\":[\"$at\"]}" > "$S/state/direct.json" # devices are told of the gate
gate_on
"$S/lunokod" pair --no-wait | grep -o 'lunokod://[^ ]*' | head -1 > "$S/link.txt" # there's no relay yet
echo ready
while [ ! -e "$S/stop" ]; do
  for f in "$S"/shots/ask-*; do
    [ -e "$f" ] || continue
    what=${f##*/ask-}; echo "$(date +%T) $what"
    case $what in
      away) off $gate; gate= ;;
      home) gate_on ;;
      relay-on) relay_on ;;
      relay-off) off $relay; relay= ;;
    esac
    rm -f "$f"
  done
  sleep 0.2
done
