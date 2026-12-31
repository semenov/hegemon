#!/bin/sh
# All the main screens of the iPad one after another, with pictures (HegemonUITests/WideWalk, docs/mac-ipad.md).
#   tools/stage-wide.sh serve <new empty dir>    a relay and a server with tasks, questions, usage and a stand-in for Claude; stays, end it by its <dir>/pids
#   tools/stage-wide.sh walk <dir> landscape|portrait|half|slim [new]    the walk itself on this copy's iPad, 5 minutes; `new` ties the app first
#   tools/stage-wide.sh link <dir>    a link to tie another app to it, the Mac's in the virtual Mac: its port has to be led there too (docs/vm.md)
# Built before: the server (backend/hegemon) and the app with its tests (xcodebuild build-for-testing into ios/build/sim).
set -e
root=$(cd "$(dirname "$0")/.." && pwd); P=$((18471 + 100 * ${HEGEMON_COPY:-0}))
mkdir -p "$2"; W=$(cd "$2" && pwd)
link() { TOWER_STATE=$W/state TOWER_CONFIG=$W/config.json "$W/bin/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*'; }
case $1 in
  serve)
    cd "$root"
    python3 tools/stage-column.py "$W"; python3 tools/stage-inbox.py "$W" ru; python3 tools/stage-usage.py "$W"
    # One chat a project: the usage's garden is another one.
    sed -i '' 's/"project": "garden", "title": "garden"/"project": "kitchen", "title": "kitchen"/' "$W/state/chats/11111111-1111-4222-8333-444444444444.json"
    mkdir -p "$W/projects/kitchen" "$W/data" "$W/shots"
    python3 -c 'import json,sys; p=sys.argv[1]; c=json.load(open(p)); c["relay"]=sys.argv[2]; json.dump(c,open(p,"w"))' "$W/config.json" "ws://127.0.0.1:$P"
    (cd relay && ../tools/go.sh build -o "$W/relayd" .)
    PORT=$P DATA_DIR=$W/data MAIL_FILE=$W/letter.txt PUBLIC_URL=http://127.0.0.1:$P "$W/relayd" > "$W/relay.log" 2>&1 & R=$!
    env -u HEGEMON_CHAT -u HEGEMON_SOCKET -u HEGEMON_COPY PATH="$W/bin:$PATH" TOWER_AGENTS=staged TOWER_STATE="$W/state" TOWER_CONFIG="$W/config.json" "$W/bin/hegemon" serve > "$W/serve.log" 2>&1 & S=$!
    echo "$R $S" > "$W/pids"; trap 'kill $R $S 2>/dev/null' EXIT; trap 'exit 0' TERM INT
    echo "on: relay ws://127.0.0.1:$P"; wait ;;
  link) link ;;
  walk)
    sim=$("$root/tools/sim.sh" ipad | tail -1); cd "$root/ios"
    xcrun simctl install "$sim" build/sim/Build/Products/Debug-iphonesimulator/Hegemon.app
    xcrun simctl privacy "$sim" grant microphone ai.semenov.hegemon
    # XCUITest's own pictures of landscape are cut: the test asks for one by a file, and simctl takes it.
    (while :; do
      for f in "$W"/shots/*.want; do [ -e "$f" ] && { xcrun simctl io "$sim" screenshot "${f%.want}.png" >/dev/null 2>&1; rm -f "$f"; }; done
      sleep 0.2
    done) & shooter=$!
    trap 'kill $shooter' EXIT
    [ "$4" = new ] && export TEST_RUNNER_TOWER_LINK="$(link)"
    # <dir>/a.wav, 16 kHz mono, if there is one: a dictation at the end.
    [ -e "$W/a.wav" ] && export TEST_RUNNER_TOWER_WAV="$W/a.wav"
    TEST_RUNNER_TOWER_WALK=$3 TEST_RUNNER_TOWER_RELAY=ws://127.0.0.1:$P TEST_RUNNER_TOWER_SHOTS="$W/shots" xcodebuild test-without-building \
      -xctestrun "$(ls build/sim/Build/Products/*.xctestrun | head -1)" -destination "id=$sim" -derivedDataPath build/sim -only-testing:HegemonUITests/WideWalk/testWalk 2>&1 |
      grep --line-buffered -E 'walk:|error|Test Case|EXECUTE' ;;
  *) sed -n 2,6p "$0" >&2; exit 2 ;;
esac
