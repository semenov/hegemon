#!/bin/bash
# A server and a relay for the UI test Versions (docs/testing.md), and a wire between the phone and the relay that loses an answer when asked.
# tools/versions.sh <scratch dir with relayd and hegemon> <port> <simulator> [app id]; <port>+1 is the wire's. Ends when <dir>/stop appears.
# hegemon there may be any version's, a released one too: how the two get along is what it's for.
S=$1 PORT=$2 SIM=$3 APP=${4:-ai.semenov.hegemon}
export TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json
mkdir -p "$S/state" "$S/data" "$S/projects" "$S/shots"
rm -f "$S/stop" "$S"/shots/ask-*
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\", \"mac_name\": \"base\"}" > "$TOWER_CONFIG"
off() { kill "$1"; wait "$1" 2>/dev/null; }
trap 'off $server; off $wire; off $relay' EXIT
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" >> "$S/relay.log" 2>&1 & relay=$!
python3 -u - "$PORT" "$S/shots/ask-lose" >> "$S/wire.log" 2>&1 <<'PY' & wire=$!
import asyncio, os, sys
port, ask = int(sys.argv[1]), sys.argv[2]
async def one(r, w):
    r2, w2 = await asyncio.open_connection("127.0.0.1", port)
    lose = False
    async def up():
        nonlocal lose
        while d := await r.read(65536):
            w2.write(d); await w2.drain()
            if len(d) > 60 and os.path.exists(ask): # a request: it arrives, its answer doesn't, and a second later the connection is gone
                os.remove(ask); lose = True
                print("losing the answer to", len(d), "bytes")
                await asyncio.sleep(1); break
        w.close(); w2.close()
    async def down():
        while d := await r2.read(65536):
            if not lose: w.write(d); await w.drain()
        w.close()
    await asyncio.gather(up(), down(), return_exceptions=True)
async def main():
    async with await asyncio.start_server(one, "127.0.0.1", port + 1) as s: await s.serve_forever()
asyncio.run(main())
PY
sleep 1; "$S/hegemon" serve >> "$S/serve.log" 2>&1 & server=$!
sleep 4
link=$("$S/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*' | head -1)
xcrun simctl launch --terminate-running-process "$SIM" "$APP" -pairLink "${link/$PORT/$((PORT + 1))}"
echo ready
while [ ! -e "$S/stop" ]; do sleep 0.3; done
