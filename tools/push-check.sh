#!/bin/sh
# Real notifications through Apple to a simulator, with a relay and a server of its own: one the phone decrypts, and
# one it can't, which keeps the general text; then a tap on one opens its chat. Screenshots go to the folder it prints.
#   tools/push-check.sh <AuthKey_<key id>.p8> <team> [answer]
# answer: a question answered by its button with the app closed, another on a locked phone while the computer is away, and the
# work on the lock screen and in the Dynamic Island (docs/lock-screen.md). The agent is tools/claude-mock.py.
set -e
key=$1 team=$2 mode=${3:-real}
[ -f "$key" ] && [ -n "$team" ] || { sed -n 4,6p "$0"; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
port=${PUSH_CHECK_PORT:-$((18720 + ${LUNOKOD_COPY:-0}))}
dir=$(mktemp -d "${LUNOKOD_TMP:-/tmp}/lunokod-push.XXXXXX")
export LUNOKOD_STATE=$dir/state LUNOKOD_CONFIG=$dir/config.json
mkdir -p "$dir/state" "$dir/projects" "$dir/data"
echo "{\"projects_dir\":\"$dir/projects\",\"relay\":\"ws://127.0.0.1:$port\",\"mac_name\":\"Scratch\"}" > "$LUNOKOD_CONFIG"
chat=cccccccc-1111-4222-8333-444444444444 # a tap opens it
mkdir -p "$dir/state/chats" "$dir/projects/showcase"
python3 - "$dir/state/chats/$chat.json" $chat <<'PY'
import json, sys, time
now = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
json.dump(dict(meta=dict(id=sys.argv[2], project="showcase", title="showcase", created=now, updated=now),
               items=[dict(id="i0", kind="user", ts=now, text="Hello", state="sent"), dict(id="i1", kind="text", ts=now, text="The chat of the push", state="done")]), open(sys.argv[1], "w"))
PY
# The first question has a picture at each answer: they come with the notification, sealed (docs/lock-screen.md).
python3 - "$dir/projects/showcase" <<'PY'
import struct, sys, zlib
def part(kind, b): return struct.pack(">I", len(b)) + kind + b + struct.pack(">I", zlib.crc32(kind + b))
for name, color in (("blue", b"\x20\x60\xff"), ("green", b"\x20\xc0\x60")):
    open(f"{sys.argv[1]}/{name}.png", "wb").write(b"\x89PNG\r\n\x1a\n" + part(b"IHDR", struct.pack(">IIBBBBB", 400, 400, 8, 2, 0, 0, 0)) + part(b"IDAT", zlib.compress((b"\0" + color * 400) * 400)) + part(b"IEND", b""))
PY
(cd "$root/relay" && "$root/tools/go.sh" build -o "$dir/relay" .)
(cd "$root/backend" && "$root/tools/go.sh" build -o "$dir/lunokod" .)
id=$(basename "$key" .p8)
APNS_KEY=$(base64 -i "$key") APNS_KEY_ID=${id#AuthKey_} APNS_TEAM=$team PORT=$port DATA_DIR=$dir/data "$dir/relay" > "$dir/relay.log" 2>&1 &
relay=$!
sleep 1
if [ "$mode" = answer ]; then
  mkdir -p "$dir/bin"; cp "$root/tools/claude-mock.py" "$dir/bin/claude"; chmod +x "$dir/bin/claude"; ln -s "$dir/lunokod" "$dir/bin/lunokod"
  export PATH="$dir/bin:$PATH"
  unset LUNOKOD_CHAT LUNOKOD_TASK LUNOKOD_SOCKET # this session's own: it leads to the real server
fi
serve_on() { LUNOKOD_DEBUG=1 "$dir/lunokod" serve >> "$dir/serve.log" 2>&1 & echo $! > "$dir/serve.pid"; }
serve_on
trap 'touch "$dir/over"; kill $(cat "$dir/serve.pid") $relay 2>/dev/null; rm -f "$dir/relay" "$dir/lunokod"' EXIT
sleep 3
echo "in $dir"
link=$("$dir/lunokod" pair --no-wait | grep -o 'lunokod://[^ ]*')
sim=$("$root/tools/sim.sh") # only now: while this builds it could have been shut down
xcrun simctl uninstall "$sim" app.lunokod 2>/dev/null || true # so that it asks for permission
if [ "$mode" = answer ]; then (
  set +e
  said() { python3 - "$dir/state/chats/$chat.json" "$1" <<'PY'
import json, sys
said = {}
for path in (sys.argv[1], sys.argv[1][:-5] + ".tail"): # the end of a chat lies apart (docs/storage.md)
    try: lines = open(path).read().splitlines()
    except OSError: continue
    for line in lines:
        def look(x):
            if isinstance(x, dict):
                if x.get("kind") == "user" and x.get("text") == sys.argv[2]: said[x["id"]] = 1
                for v in x.values(): look(v)
            elif isinstance(x, list):
                for v in x: look(v)
        try: look(json.loads(line))
        except ValueError: pass # it's being written
print(len(said))
PY
  }
  while [ ! -f "$dir/over" ]; do
    for f in "$dir"/push-*; do
      [ -f "$f" ] || continue
      rm -f "$f"; echo "step ${f##*/push-}"
      case ${f##*/push-} in
        work) printf '%s\n' '<<<[{"cmd": "lunokod task step \"Reading the letters\" || exit 0; sleep 20; lunokod task step \"Sorting them by sender\"; sleep 900"}]>>>' | lunokod send showcase --from Check --task "Sort the letters" ;;
        ask1) printf '%s\n' '<<<[{"say": "The roof is next.\n\nWhich color for the roof?\n\n- → ![Blue](blue.png)\n- → ![Green](green.png)"}]>>>' | lunokod send showcase --from Check ;;
        ask2) printf '%s\n' '<<<[{"say": "The door is next.\n\nWhich color for the door?\n\n- → Red\n- → White"}]>>>' | lunokod send showcase --from Check ;;
        off) kill "$(cat "$dir/serve.pid")" ;;
        on) serve_on ;;
      esac
    done
    for w in Blue White; do [ "$(said $w)" = 0 ] || said $w > "$dir/got-$w"; done
    sleep 1
  done
) & else (
  while [ ! -f "$dir/push-real" ]; do sleep 1; done
  "$dir/lunokod" push-test "Read only here"
  while [ ! -f "$dir/push-sealed" ]; do sleep 1; done
  cp "$dir/state/devices.json" "$dir/devices.json"
  # The phone's key changed on the computer's side: the box is for another.
  python3 - "$dir/state/devices.json" <<'PY'
import base64, json, os, sys
d = json.load(open(sys.argv[1])); d[0]["key"] = base64.b64encode(b"\x09" + os.urandom(31)).decode(); json.dump(d, open(sys.argv[1], "w"))
PY
  "$dir/lunokod" push-test "Never seen"
  cp "$dir/devices.json" "$dir/state/devices.json"
  while [ ! -f "$dir/push-tap" ]; do sleep 1; done
  LUNOKOD_PUSH_CHAT=$chat "$dir/lunokod" push-test "Tap here"
) & fi
cd "$root/ios"
TEST_RUNNER_LUNOKOD_PAIR_LINK=$link TEST_RUNNER_LUNOKOD_SHOTS=$dir xcodebuild test -scheme Lunokod -destination "id=$sim" \
  -derivedDataPath build/sim -only-testing:LunokodUITests/PushTap/$([ "$mode" = answer ] && echo testAnswer || echo testReal)
