#!/bin/bash
# For the UI test CrashCut: a relay and a server of their own, a chat on tools/claude-mock.py whose answer takes long, the simulator tied to it. The server is killed (-9) and
# started anew when <dir>/shots/ask-crash appears. tools/crash-cut.sh <empty dir with relayd and hegemon> <port> <simulator>; the app is newly installed; ends at <dir>/stop.
S=$1 PORT=$2 SIM=$3 ID=cccccccc-1111-4222-8333-444444444444 here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$S/data" "$S/bin" "$S/shots" "$S/projects/garden" "$S/state/chats"; rm -f "$S/stop" "$S"/shots/ask-*
cp "$here/claude-mock.py" "$S/bin/claude"; cp "$S/hegemon" "$S/bin/hegemon"; chmod +x "$S/bin/claude"
echo '[{"say": "The first coat is on."}, {"sleep": 25}, {"say": "Done with that one."}]' > "$S/projects/garden/claude-mock.json"
t=$(date -u +%Y-%m-%dT%H:%M:%SZ)
echo "{\"meta\":{\"id\":\"$ID\",\"project\":\"garden\",\"title\":\"garden\",\"created\":\"$t\",\"updated\":\"$t\"},\"items\":[]}" > "$S/state/chats/$ID.json"
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\", \"mac_name\": \"Scratch\"}" > "$S/config.json"
export TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json TOWER_AGENTS=staged PATH=$S/bin:$PATH
unset HEGEMON_CHAT HEGEMON_SOCKET HEGEMON_TASK
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" > "$S/relay.log" 2>&1 & relay=$!
serve_on() { "$S/hegemon" serve >> "$S/serve.log" 2>&1 & serve=$!; }
sleep 1; serve_on
trap 'kill $serve $relay; wait' EXIT
sleep 3
xcrun simctl launch --terminate-running-process "$SIM" ai.semenov.hegemon -pairLink "$("$S/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*' | head -1)"
sleep 8; echo ready; touch "$S/ready"
while [ ! -e "$S/stop" ]; do
  [ -e "$S/shots/ask-crash" ] && { kill -9 "$serve"; wait "$serve" 2>/dev/null; sleep 2; serve_on; rm "$S/shots/ask-crash"; }
  sleep 0.3
done
