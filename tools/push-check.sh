#!/bin/sh
# Real notifications through Apple to a simulator, with a relay and a server of its own: one the phone decrypts, and
# one it can't, which keeps the general text; then a tap on one opens its chat. Screenshots go to the folder it prints.
#   tools/push-check.sh <AuthKey_<key id>.p8> <team>
set -e
key=$1 team=$2
[ -f "$key" ] && [ -n "$team" ] || { sed -n 4p "$0"; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
port=${PUSH_CHECK_PORT:-$((18720 + ${HEGEMON_COPY:-0}))}
dir=$(mktemp -d "${HEGEMON_TMP:-/tmp}/hegemon-push.XXXXXX")
export TOWER_STATE=$dir/state TOWER_CONFIG=$dir/config.json
mkdir -p "$dir/state" "$dir/projects" "$dir/data"
echo "{\"projects_dir\":\"$dir/projects\",\"relay\":\"ws://127.0.0.1:$port\",\"mac_name\":\"Scratch\"}" > "$TOWER_CONFIG"
chat=cccccccc-1111-4222-8333-444444444444 # a tap opens it
mkdir -p "$dir/state/chats" "$dir/projects/showcase"
python3 - "$dir/state/chats/$chat.json" $chat <<'PY'
import json, sys, time
now = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
json.dump(dict(meta=dict(id=sys.argv[2], project="showcase", title="showcase", created=now, updated=now),
               items=[dict(id="i0", kind="user", ts=now, text="Hello", state="sent"), dict(id="i1", kind="text", ts=now, text="The chat of the push", state="done")]), open(sys.argv[1], "w"))
PY
(cd "$root/relay" && "$root/tools/go.sh" build -o "$dir/relay" .)
(cd "$root/backend" && "$root/tools/go.sh" build -o "$dir/hegemon" .)
id=$(basename "$key" .p8)
APNS_KEY=$(base64 -i "$key") APNS_KEY_ID=${id#AuthKey_} APNS_TEAM=$team PORT=$port DATA_DIR=$dir/data "$dir/relay" > "$dir/relay.log" 2>&1 &
relay=$!
sleep 1
TOWER_DEBUG=1 "$dir/hegemon" serve > "$dir/serve.log" 2>&1 &
serve=$!
trap 'kill $serve $relay 2>/dev/null; rm -f "$dir/relay" "$dir/hegemon"' EXIT
sleep 3
echo "in $dir"
link=$("$dir/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*')
sim=$("$root/tools/sim.sh") # only now: while this builds it could have been shut down
xcrun simctl uninstall "$sim" ai.semenov.hegemon 2>/dev/null || true # so that it asks for permission
(
  while [ ! -f "$dir/push-real" ]; do sleep 1; done
  "$dir/hegemon" push-test "Read only here"
  while [ ! -f "$dir/push-sealed" ]; do sleep 1; done
  cp "$dir/state/devices.json" "$dir/devices.json"
  # The phone's key changed on the computer's side: the box is for another.
  python3 - "$dir/state/devices.json" <<'PY'
import base64, json, os, sys
d = json.load(open(sys.argv[1])); d[0]["key"] = base64.b64encode(b"\x09" + os.urandom(31)).decode(); json.dump(d, open(sys.argv[1], "w"))
PY
  "$dir/hegemon" push-test "Never seen"
  cp "$dir/devices.json" "$dir/state/devices.json"
  while [ ! -f "$dir/push-tap" ]; do sleep 1; done
  TOWER_PUSH_CHAT=$chat "$dir/hegemon" push-test "Tap here"
) &
cd "$root/ios"
TEST_RUNNER_TOWER_PAIR_LINK=$link TEST_RUNNER_TOWER_SHOTS=$dir xcodebuild test -scheme Hegemon -destination "id=$sim" \
  -derivedDataPath build/sim -only-testing:HegemonUITests/PushTap/testReal
