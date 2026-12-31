#!/bin/bash
# A server and a relay for the UI test PushTap/testOver (docs/testing.md): notifications tapped with all kinds of things open.
# tools/push-tap.sh <empty dir with relayd and hegemon> <port> <simulator>; ends when <dir>/stop appears.
# The test writes what to send into <dir>/shots/push-<n>.json; here it's sent.
S=$1 PORT=$2 SIM=$3 here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$S/data" "$S/shots"; rm -f "$S/stop" "$S"/shots/push-*.json
python3 "$here/stage-inbox.py" "$S"
python3 - "$S" <<'PY'
import json, os, struct, sys, time, zlib
S = sys.argv[1]; atlas = f'{S}/projects/atlas'
w, h = 600, 400
part = lambda k, d: struct.pack('>I', len(d)) + k + d + struct.pack('>I', zlib.crc32(k + d))
open(atlas + '/map.png', 'wb').write(b'\x89PNG\r\n\x1a\n' + part(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 2, 0, 0, 0)) + part(b'IDAT', zlib.compress((b'\0' + b'\x5c\xf2\xcf' * w) * h)) + part(b'IEND', b''))
open(atlas + '/notes.md', 'w').write('# Notes\n\nOf the map.\n')
now = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
p = f'{S}/state/chats/dddddddd-1111-4222-8333-444444444444.json'; c = json.load(open(p))
c['items'] += [dict(id='y1', kind='user', ts=now, text='Show me the map', state='sent'),
               dict(id='y2', kind='text', ts=now, text='Here it is, with [the notes](notes.md).\n\n![The map](map.png)', state='done'), dict(id='y3', kind='turn', ts=now, duration_ms=1000)]
json.dump(c, open(p, 'w'))
os.makedirs(S + '/state/topics', exist_ok=True); os.makedirs(S + '/state/topic-folders/01bbbbbb', exist_ok=True)
t = '01bbbbbb-1111-4222-8333-444444444444'
json.dump(dict(meta=dict(id=t, project='topic/01bbbbbb', title='A router for the dacha', created=now, updated=now, started=True, prompt_rev=99, model='haiku', auto={}),
               items=[dict(id='p1', kind='user', ts=now, text='Which router?', state='sent'), dict(id='p2', kind='text', ts=now, text='One with an LTE modem.', state='done')]), open(f'{S}/state/topics/{t}.json', 'w'))
PY
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\", \"mac_name\": \"Scratch\"}" > "$S/config.json"
export TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json PATH=$S/bin:$PATH
unset HEGEMON_CHAT HEGEMON_SOCKET
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" > "$S/relay.log" 2>&1 & relay=$!
sleep 1; "$S/hegemon" serve > "$S/serve.log" 2>&1 & serve=$!
trap 'kill $serve $relay; wait' EXIT
sleep 3
xcrun simctl launch --terminate-running-process "$SIM" ai.semenov.hegemon -pairLink "$("$S/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*' | head -1)"
sleep 10; echo ready
while [ ! -e "$S/stop" ]; do
  for f in "$S"/shots/push-*.json; do
    [ -e "$f" ] || continue
    for i in 1 2 3; do xcrun simctl push "$SIM" ai.semenov.hegemon "$f" && break; sleep 1; done; rm -f "$f" # its first call after a while may fail
  done
  sleep 0.2
done
