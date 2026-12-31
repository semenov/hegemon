#!/bin/sh
# All the main screens of the iPad one after another, with pictures (HegemonUITests/WideWalk, docs/mac-ipad.md).
#   tools/stage-wide.sh serve <new empty dir> [more]    a relay and a server with tasks, questions, usage and a stand-in for Claude; stays, end it by its <dir>/pids.
#                                                `more`: other projects instead, with files, changes, sites, a long chat to search in and links to a file's line
#   tools/stage-wide.sh walk <dir> landscape|portrait|half|slim [part...]    the walk itself on this copy's iPad, by parts of about a minute; `Pair` first ties the app.
#                                                List Find Chat Chats Send; on a dir of `serve ... more`: Links Changes Place Sites. None named: all. WALK_LANG=de: another language
#   tools/stage-wide.sh link <dir>    a link to tie another app to it, the Mac's in the virtual Mac: its port has to be led there too (docs/vm.md)
# Built before: the server (backend/hegemon) and the app with its tests (xcodebuild build-for-testing into ios/build/sim).
set -e
root=$(cd "$(dirname "$0")/.." && pwd); P=$((18471 + 100 * ${HEGEMON_COPY:-0}))
mkdir -p "$2"; W=$(cd "$2" && pwd)
[ "$1 $3" = "serve more" ] && touch "$W/more"
[ -e "$W/more" ] && P=$((P + 50))
link() { TOWER_STATE=$W/state TOWER_CONFIG=$W/config.json "$W/bin/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*'; }
case $1 in
  serve)
    cd "$root"
    if [ -e "$W/more" ]; then
      for f in files changes search site; do python3 tools/stage-$f.py "$W" ru; done
      mkdir -p "$W/bin"; cp tools/claude-mock.py "$W/bin/claude"; chmod +x "$W/bin/claude"; (cd backend && ../tools/go.sh build -o "$W/bin/hegemon" .)
      python3 -c 'import json,sys,time; t=time.strftime("%Y-%m-%dT%H:%M:%SZ",time.gmtime()); i="aaaaaaa8-1111-4222-8333-444444444444"
json.dump(dict(meta=dict(id=i,project="around",title="around",created=t,updated=t,started=True,prompt_rev=99),items=[dict(id="l1",kind="user",text="Где это в коде?",ts=t,state="sent"),
 dict(id="l2",kind="text",ts=t,state="done",text="Вот [строка в большом файле](../hegemon/samples/big.go:3000), [несколько строк](../hegemon/samples/big.go:12-20), [заметки](../hegemon/README.md) и [их строка](../hegemon/README.md:5).")]),open(sys.argv[1]+"/state/chats/"+i+".json","w"))' "$W"
    else
      python3 tools/stage-column.py "$W"; python3 tools/stage-inbox.py "$W" ru pictures; python3 tools/stage-usage.py "$W"
      # One chat a project: the usage's garden is another one.
      sed -i '' 's/"project": "garden", "title": "garden"/"project": "kitchen", "title": "kitchen"/' "$W/state/chats/11111111-1111-4222-8333-444444444444.json"
    fi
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
    way=$3; shift 3
    # <dir>/a.wav, 16 kHz mono, if there is one: a dictation at the end.
    [ -e "$W/a.wav" ] && export TEST_RUNNER_TOWER_WAV="$W/a.wav"
    run() {
      TEST_RUNNER_TOWER_LANG=${WALK_LANG:-ru} TEST_RUNNER_TOWER_WALK=$way TEST_RUNNER_TOWER_RELAY=ws://127.0.0.1:$P TEST_RUNNER_TOWER_SHOTS="$W/shots" xcodebuild test-without-building \
        -xctestrun "$(ls build/sim/Build/Products/*.xctestrun | head -1)" -destination "id=$sim" -derivedDataPath build/sim "$@" 2>&1 |
        grep --line-buffered -E 'walk:|error|Test Case|EXECUTE'
    }
    # Apart and first: XCTest goes by the alphabet.
    [ "$1" = Pair ] && { shift; TEST_RUNNER_TOWER_LINK="$(link)" run -only-testing:HegemonUITests/WideWalk/testPair; [ $# = 0 ] && exit; }
    [ $# = 0 ] && { [ -e "$W/more" ] && set -- Links Changes Place Sites || set -- List Find Chat Chats Send; }
    for t in "$@"; do shift; set -- "$@" "-only-testing:HegemonUITests/WideWalk/test$t"; done
    run "$@" ;;
  *) sed -n 2,8p "$0" >&2; exit 2 ;;
esac
