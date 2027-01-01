#!/bin/bash
# For the UI test AnswerCut: a relay and a server of their own, a chat on tools/agy-mock.py that asks a question with its tool (a command would go past the gate, or to a paid judge), the simulator tied to it.
# The app is installed anew before it, else it's tied to earlier servers too. tools/answer-cut.sh <dir with relayd and lunokod> <port> <simulator>. Then it stops the relay when <dir>/cut appears, starts it at <dir>/mend, ends at <dir>/stop.
S=$1 PORT=$2 SIM=$3 ID=eeeeeeee-1111-4222-8333-444444444444
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$S/data" "$S/bin" "$S/projects/garden" "$S/state/chats"
cp "$here/agy-mock.py" "$S/bin/agy"; chmod +x "$S/bin/agy"
t=$(date -u +%Y-%m-%dT%H:%M:%SZ)
echo "{\"meta\":{\"id\":\"$ID\",\"project\":\"garden\",\"title\":\"garden\",\"created\":\"$t\",\"updated\":\"$t\",\"started\":true,\"model\":\"ag:gemini-helium-medium\",\"engine\":\"antigravity\"},\"items\":[]}" > "$S/state/chats/$ID.json"
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\"}" > "$S/config.json"
relay() { PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" >> "$S/relay.log" 2>&1 & r=$!; }
relay; sleep 1
export LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json
PATH=$S/bin:$PATH "$S/lunokod" serve > "$S/serve.log" 2>&1 & h=$!
trap 'kill $r $h 2>/dev/null' EXIT
for _ in $(seq 100); do grep -q "relay: connected" "$S/serve.log" && break; sleep 0.1; done
link() { "$S/lunokod" pair --no-wait | grep -o 'lunokod://[^ ]*' | head -1; }
xcrun simctl launch "$SIM" app.lunokod -pairLink "$(link)"
for _ in $(seq 100); do grep -q "relay: paired" "$S/serve.log" && break; sleep 0.1; done; sleep 2
(cd "$here/../backend" && LUNOKOD_E2E_LINK=$(link) LUNOKOD_SEND_CHAT=$ID LUNOKOD_SEND_TEXT='Ask me <<<[{"question":"Which gate?","options":["Red gate","Green gate"]}]>>>' ../tools/go.sh test -run TestSend -count=1 -timeout 60s . > "$S/send.log" 2>&1) &
touch "$S/ready"
while [ ! -e "$S/stop" ]; do
  [ -e "$S/cut" ] && { kill $r; wait $r 2>/dev/null; rm "$S/cut"; }
  [ -e "$S/mend" ] && { relay; sleep 1; rm "$S/mend"; }
  sleep 0.1
done
