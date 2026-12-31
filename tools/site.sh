#!/bin/bash
# A project with sites, a server and a relay for the UI test SiteLook (docs/site.md, Trying it). tools/site.sh <scratch dir> <port> <simulator> [app id]
# <port>+1 is a wire between the app and the relay: KBPS=<n> makes it as slow as a bad network, 150 ms away. Ends when <dir>/stop appears.
S=$1 PORT=$2 SIM=$3 APP=${4:-ai.semenov.hegemon}; HERE=$(cd "$(dirname "$0")/.." && pwd)
export TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json
unset HEGEMON_CHAT HEGEMON_TASK # what runs from here isn't a chat's
mkdir -p "$S/state/chats" "$S/state/tasks" "$S/data" "$S/projects" "$S/shots"; rm -f "$S/stop"
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\", \"mac_name\": \"base\"}" > "$TOWER_CONFIG"
python3 "$HERE/tools/stage-site.py" "$S" || exit 1
(cd "$HERE/relay" && ../tools/go.sh build -o "$S/relayd" .) && (cd "$HERE/backend" && ../tools/go.sh build -o "$S/hegemon" .) || exit 1
off() { kill "$1" 2>/dev/null; wait "$1" 2>/dev/null; }
sites() { python3 -c 'import json,sys; [print(s["pid"]) for s in json.load(open(sys.argv[1])) if s.get("pid")]' "$S/state/sites.json" | while read -r p; do kill -TERM "-$p"; done; } # they outlive a server on purpose
trap 'off $server; sites; off $wire; off $relay; off $far' EXIT
mkdir -p "$S/far"; echo "somebody else's" > "$S/far/index.html"
(cd "$S/far" && exec python3 -m http.server 18499 --bind 127.0.0.1) >> "$S/far.log" 2>&1 & far=$!
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" >> "$S/relay.log" 2>&1 & relay=$!
python3 -u - "$PORT" "${KBPS:-0}" >> "$S/wire.log" 2>&1 <<'PY' & wire=$!
import asyncio, sys
port, kbps = int(sys.argv[1]), int(sys.argv[2])
async def pump(r, w):
    try:
        while d := await r.read(4096 if kbps else 65536):
            if kbps: await asyncio.sleep(len(d) / 125 / kbps)
            w.write(d); await w.drain()
    finally: w.close()
async def one(r, w):
    if kbps: await asyncio.sleep(0.15)
    r2, w2 = await asyncio.open_connection("127.0.0.1", port, limit=16384 if kbps else 65536)
    await asyncio.gather(pump(r, w2), pump(r2, w), return_exceptions=True)
async def main():
    async with await asyncio.start_server(one, "127.0.0.1", port + 1, limit=16384 if kbps else 65536) as s: await s.serve_forever()
asyncio.run(main())
PY
mkdir -p "$S/bin"; cp "$HERE/tools/claude-mock.py" "$S/bin/claude"; chmod +x "$S/bin/claude" # what's written from the page is answered by nobody
sleep 1; PATH=$S/bin:$PATH "$S/hegemon" serve >> "$S/serve.log" 2>&1 & server=$!
sleep 4
link=$("$S/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*' | head -1)
xcrun simctl launch --terminate-running-process "$SIM" "$APP" -pairLink "${link/$PORT/$((PORT + 1))}"
echo ready
while [ ! -e "$S/stop" ]; do sleep 0.3; done
