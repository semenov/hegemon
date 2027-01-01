#!/bin/bash
# What a chat of big pictures takes of the phone's memory: PicturesMemory in the simulator, measured at each of its marks.
# tools/pictures-memory.sh <scratch dir with bin/relayd and bin/lunokod, staged by stage-pictures.py> <port> <sim> <Build/Products dir>
S=$1 PORT=$2 SIM=$3 P=$4 APP=app.lunokod
export LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json LUNOKOD_AGENTS=staged
mkdir -p "$S/data" "$S/shots"; rm -f "$S"/shots/*
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\"}" > "$LUNOKOD_CONFIG"
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/bin/relayd" > "$S/relay.log" 2>&1 & relay=$!
sleep 1; "$S/bin/lunokod" serve > "$S/serve.log" 2>&1 & server=$!
trap 'kill $server $relay; wait 2>/dev/null' EXIT
sleep 3
xcrun simctl install "$SIM" "$P/Debug-iphonesimulator/Lunokod.app"
xcrun simctl privacy "$SIM" grant all $APP 2>/dev/null
xcrun simctl launch --terminate-running-process "$SIM" $APP -pairLink "$("$S/bin/lunokod" pair --no-wait | grep -o 'lunokod://[^ ]*' | head -1)"; sleep 8
TEST_RUNNER_LUNOKOD_CHAT=ddddddd1-1111-4222-8333-444444444444 TEST_RUNNER_LUNOKOD_SHOTS=$S/shots TEST_RUNNER_LUNOKOD_COUNT=$(ls "$S"/projects/pictures/*.png | wc -l | tr -d ' ') \
  xcodebuild test-without-building -xctestrun "$(ls "$P"/*.xctestrun | head -1)" -destination "id=$SIM" -derivedDataPath "$S/dd" \
  -only-testing:LunokodUITests/PicturesMemory > "$S/ui.log" 2>&1 & ui=$!
while kill -0 $ui 2>/dev/null; do
  for f in "$S"/shots/ask-*; do
    [ -e "$f" ] || continue
        pid=$(xcrun simctl spawn "$SIM" launchctl list | awk -v a="$APP" 'index($3, "UIKitApplication:" a "[") { print $1 }')
    # What the Simulator's "Simulate Memory Warning" does.
    [[ $f = *5-warned ]] && { xcrun lldb --batch -p "$pid" -o 'expr -l objc -- (void)[(id)[(id)NSClassFromString(@"UIApplication") sharedApplication] _performMemoryWarning]' > "$S/lldb.log" 2>&1; sleep 3; }
    echo "${f##*/ask-}: $(footprint "$pid" | grep -E 'phys_footprint:|^ *phys_footprint_peak:' | tr -s ' ' | paste -sd' ' -)"
    rm -f "$f"
  done
  sleep 0.3
done
grep -E "error:|Executed|SUCCEEDED|FAILED" "$S/ui.log" | sort -u | head
