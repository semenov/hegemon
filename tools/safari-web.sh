#!/bin/bash
# The page for other devices in the simulator's Safari (docs/web-app.md, Trying it): a relay and a server of its own, the page, and the UI test
# SafariWeb, built by itself without the app. tools/safari-web.sh <scratch dir with relayd and lunokod> <port>; the page is on port + 1. The simulator is
# tools/sim.sh's, taken once all is built: it may wait for room, minutes.
S=$1 PORT=$2 HERE=$(cd "$(dirname "$0")/.." && pwd) PAGE=http://127.0.0.1:$(($2 + 1))
export LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json LUNOKOD_SOCKET=$S/state/local.sock
mkdir -p "$S/state" "$S/data" "$S/projects/showcase" "$S/shots" "$S/ui"
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\"}" > "$LUNOKOD_CONFIG"
trap 'kill $relay $server $page 2>/dev/null; wait $relay $server $page 2>/dev/null' EXIT
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT WEB_ORIGIN=$PAGE "$S/relayd" > "$S/relay.log" 2>&1 & relay=$!
sleep 1
"$S/lunokod" serve > "$S/serve.log" 2>&1 & server=$!
python3 -u "$HERE/tools/web-remote.py" serve $((PORT + 1)) "ws://127.0.0.1:$PORT" > "$S/page.log" 2>&1 & page=$!
for _ in $(seq 60); do curl -sfo /dev/null "$PAGE/" && break; sleep 1; done
cat > "$S/ui/project.yml" <<END
name: SafariWeb
targets:
  SafariWeb:
    type: bundle.ui-testing
    platform: iOS
    deploymentTarget: "18.0"
    sources: [{path: $HERE/ios/LunokodUITests/SafariWeb.swift}]
    settings: {"ARCHS[sdk=iphonesimulator*]": arm64, GENERATE_INFOPLIST_FILE: YES, PRODUCT_BUNDLE_IDENTIFIER: ai.semenov.safariweb, SWIFT_VERSION: "5.0", CODE_SIGNING_ALLOWED: NO}
schemes:
  SafariWeb: {build: {targets: {SafariWeb: [test]}}, test: {targets: [SafariWeb]}}
END
cd "$S/ui" && xcodegen generate -q || exit 1
xcode() { xcodebuild "$1" -project SafariWeb.xcodeproj -scheme SafariWeb -destination "$2" -derivedDataPath "$S/ui/build" -jobs 6 2>&1; }
xcode build-for-testing "generic/platform=iOS Simulator" || exit 1
SIM=$("$HERE/tools/sim.sh") || exit 1
"$S/lunokod" pair --no-wait | grep -oE '[0-9]{3} [0-9]{3} [0-9]{3}' | head -1 > "$S/shots/code.txt"
TEST_RUNNER_LUNOKOD_PAGE=$PAGE/ TEST_RUNNER_LUNOKOD_SHOTS=$S/shots xcode test-without-building "id=$SIM"
said=$?
"$S/lunokod" devices
exit $said
