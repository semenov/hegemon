#!/bin/bash
# The app as somebody with few projects and agents sees it: a relay and a server of their own, the app installed anew and tied.
# tools/person.sh <dir with relayd and hegemon> <port> <simulator, or - when the app is tied to it already> <case of stage-person.py> [app arguments]
# The server's keys stay from case to case. Stop it with: kill $(cat <dir>/pids)
S=$1 PORT=$2 SIM=$3 CASE=$4; shift 4
here=$(cd "$(dirname "$0")" && pwd)
[ -e "$S/pids" ] && kill $(cat "$S/pids") 2>/dev/null; sleep 1
mkdir -p "$S/data" "$S/shots"
python3 "$here/stage-person.py" "$S" "$CASE" || exit 1
cp "$S/hegemon" "$S/bin/hegemon"
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\", \"mac_name\": \"MacBook Air\"}" > "$S/config.json"
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT nohup "$S/relayd" > "$S/relay.log" 2>&1 & r=$!
sleep 1
export TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json
PATH=$S/bin:$PATH TOWER_AGENTS=staged nohup "$S/bin/hegemon" serve > "$S/serve.log" 2>&1 &
echo "$r $!" > "$S/pids"
for _ in $(seq 50); do grep -q "relay: connected" "$S/serve.log" && break; sleep 0.1; done
[ "$SIM" = - ] && exit # the app is tied already
link=$("$S/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*' | head -1)
app=${APP:-$here/../ios/build/sim/Build/Products/Debug-iphonesimulator/Hegemon.app}
xcrun simctl uninstall "$SIM" ai.semenov.hegemon; xcrun simctl install "$SIM" "$app"
xcrun simctl launch "$SIM" ai.semenov.hegemon -pairLink "$link" "$@"
for _ in $(seq 100); do grep -q "relay: paired" "$S/serve.log" && break; sleep 0.1; done; sleep 3
