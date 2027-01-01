#!/bin/bash
# A relay with the computer's speech models on it and a server tied to the simulator, for the UI test SpeechThere (docs/testing.md), and what it asks for.
# tools/speech-there.sh <empty dir with relayd and lunokod> <port> <simulator>; ends when <dir>/stop appears. The app newly installed.
S=$1 PORT=$2 SIM=$3 M=$HOME/.lunokod/speech-model
# Its own folder for the model: else a scratch server takes the real one's.
export LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json LUNOKOD_HEARING=$S/state/hearing
mkdir -p "$S/state/chats" "$S/data/models" "$S/projects/shop" "$S/shots"
rm -f "$S/stop" "$S"/shots/ask-*
for v in hear-2 gigaam-v4-rnnt-640-int8 gigaam-multilingual-v2-640-int8 nemotron-3.5-560-int8 gigaam-v4-rnnt-640-fp16; do ln -sfn "$M/$v" "$S/data/models/$v"; done
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\", \"mac_name\": \"MacBook Pro\"}" > "$LUNOKOD_CONFIG"
ID=c5c5c5c5-1111-4222-8333-444444444444 NOW=$(date -u +%Y-%m-%dT%H:%M:%SZ)
echo "{\"meta\":{\"id\":\"$ID\",\"project\":\"shop\",\"title\":\"shop\",\"created\":\"$NOW\",\"updated\":\"$NOW\",\"started\":true,\"prompt_rev\":99},\"items\":[{\"id\":\"u1\",\"kind\":\"user\",\"text\":\"Hello\",\"ts\":\"$NOW\",\"state\":\"sent\"}]}" > "$S/state/chats/$ID.json"
on() { "$S/lunokod" serve >> "$S/serve.log" 2>&1 & server=$!; }
off() { kill "$1"; wait "$1" 2>/dev/null; }
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" >> "$S/relay.log" 2>&1 & relay=$!
trap 'off $server; off $relay' EXIT
sleep 1; on; sleep 3
link=$("$S/lunokod" pair --no-wait | grep -o 'lunokod://[^ ]*' | head -1)
xcrun simctl launch --terminate-running-process "$SIM" app.lunokod -pairLink "$link"
echo "ready LUNOKOD_CHAT=$ID"
while [ ! -e "$S/stop" ]; do
  for f in "$S"/shots/ask-*; do
    [ -e "$f" ] || continue
    echo "${f##*/ask-}"
    case ${f##*/ask-} in down) off $server ;; up) on; sleep 1 ;; esac
    rm -f "$f"
  done
  sleep 0.2
done
