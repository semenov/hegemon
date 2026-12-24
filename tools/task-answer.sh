#!/bin/bash
# A server and a relay of their own for the UI test TaskAnswer (docs/testing.md): tasks in every state, a `claude` that only
# writes down what it's sent. tools/task-answer.sh <empty dir with relayd and hegemon> <port> <simulator>; ends when <dir>/stop appears.
S=$1 PORT=$2 SIM=$3
mkdir -p "$S"/{data,shots,bin,state/chats,state/tasks,projects/hegemon,projects/meds}; rm -f "$S/stop" "$S/sent"
printf '#!/bin/sh\nexec cat >> "%s"\n' "$S/sent" > "$S/bin/claude"; chmod +x "$S/bin/claude"
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\", \"mac_name\": \"Scratch\"}" > "$S/config.json"
python3 "$(dirname "$0")/stage-tasks.py" "$S"
python3 - "$S/state/" <<'PY'
import json, sys
S = sys.argv[1]
def change(f, **k):
    d = json.load(open(S + f)); d.update(k); json.dump(d, open(S + f, 'w'), ensure_ascii=False)
change('tasks/hgm-uuzmj6.json', go=True)        # one being done
for x in 'xtz35c', 'k7f3xq': change(f'tasks/hgm-{x}.json', auto=False)
c = json.load(open(S + 'chats/bbbbbbbb-1111-4222-8333-444444444444.json'))
c['meta']['auto'] = {}                          # its answered task goes at once
json.dump(c, open(S + 'chats/bbbbbbbb-1111-4222-8333-444444444444.json', 'w'), ensure_ascii=False)
PY
export TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json PATH=$S/bin:$PATH
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" >> "$S/relay.log" 2>&1 & relay=$!
sleep 1
"$S/hegemon" serve >> "$S/serve.log" 2>&1 & server=$!
trap 'kill $server $relay' EXIT
sleep 3
xcrun simctl launch --terminate-running-process "$SIM" ai.semenov.hegemon -pairLink "$("$S/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*' | head -1)"
sleep 8; echo ready
while [ ! -e "$S/stop" ]; do
  [ -e "$S/shots/ask-off" ] && { kill $server; wait $server 2>/dev/null; rm "$S/shots/ask-off"; } # testBack
  sleep 0.3
done
