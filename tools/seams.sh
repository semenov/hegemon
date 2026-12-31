#!/bin/bash
# What the UI test Seams goes through (docs/testing.md): a server that crashes under a queue of messages, notifications answered too late, a project deleted
# and brought back. tools/seams.sh <empty dir with relayd and hegemon> <port> <simulator>; ends when <dir>/stop appears. It writes to <dir>/shots.
S=$1 PORT=$2 SIM=$3 here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$S/data" "$S/shots"; rm -f "$S/stop" "$S"/shots/ask-*
python3 "$here/stage-inbox.py" "$S"
cp "$S/hegemon" "$S/bin/hegemon"
echo '[{"sleep": 12}, {"say": "Done with that one."}]' > "$S/projects/mimic/claude-mock.json"
python3 - "$S/state/chats/dddddddd-2222-4222-8333-444444444444.json" <<'PY' # its tasks have stopped, for another reason than the old notification's
import json, sys, time
c = json.load(open(sys.argv[1])); c["meta"]["auto"] = dict(on=True, paused=True, why="main is broken", why_at=int(time.time() * 1000)); json.dump(c, open(sys.argv[1], "w"))
PY
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\", \"mac_name\": \"Scratch\"}" > "$S/config.json"
export TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json PATH=$S/bin:$PATH
unset HEGEMON_CHAT HEGEMON_SOCKET HEGEMON_TASK
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" > "$S/relay.log" 2>&1 & relay=$!
serve_on() { "$S/hegemon" serve >> "$S/serve.log" 2>&1 & serve=$!; }
sleep 1; serve_on
trap 'kill $serve $relay; wait' EXIT
sleep 3
xcrun simctl launch --terminate-running-process "$SIM" ai.semenov.hegemon -pairLink "$("$S/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*' | head -1)"
sleep 10; echo ready
while [ ! -e "$S/stop" ]; do
  for f in "$S"/shots/ask-*; do
    [ -e "$f" ] || continue
    what=${f##*/ask-}; echo "$what"
    case $what in
      crash) kill -9 "$serve"; wait "$serve" 2>/dev/null; sleep 3; serve_on ;;
      note*) python3 - "$f" "$S" > "$S/note.json" <<'PY'
import hashlib, json, re, sys
d = json.load(open(sys.argv[1])); mac = re.search(r"relay: connected to \S+ as (\w+)", open(sys.argv[2] + "/serve.log").read())[1]
category = "h-" + hashlib.sha256("\n".join([d["do"], "en"] + d.get("picks", [])).encode()).digest()[:12].hex() # NoteButtons.category
print(json.dumps(dict(d, mac=mac, aps=dict(alert=dict(title=d.pop("title"), body="Which way?"), sound="default", category=category))))
PY
        for i in 1 2 3; do xcrun simctl push "$SIM" ai.semenov.hegemon "$S/note.json" && break; sleep 1; done ;;
    esac
    rm -f "$f"
  done
  cp "$S/heard.txt" "$S/shots/heard.txt" 2>/dev/null
  sleep 0.3
done
