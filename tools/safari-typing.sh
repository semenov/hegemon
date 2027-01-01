#!/bin/bash
# The page's box in the simulator's Safari with the keyboard on the screen: the UI test SafariTyping, built by itself without the app.
# tools/safari-typing.sh <scratch dir: state and config.json of a server that runs, lunokod in bin/> <a chat's id>. Pictures are in <dir>/shots. A minute, the first time two.
S=$1 CHAT=$2 HERE=$(cd "$(dirname "$0")/.." && pwd)
export LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json LUNOKOD_SOCKET=$S/state/local.sock
mkdir -p "$S/shots" "$S/ui"
cat > "$S/ui/project.yml" <<END
name: SafariTyping
targets:
  SafariTyping:
    type: bundle.ui-testing
    platform: iOS
    deploymentTarget: "18.0"
    sources: [{path: $HERE/ios/LunokodUITests/SafariTyping.swift}]
    settings: {"ARCHS[sdk=iphonesimulator*]": arm64, GENERATE_INFOPLIST_FILE: YES, PRODUCT_BUNDLE_IDENTIFIER: ai.semenov.safarityping, SWIFT_VERSION: "5.0", CODE_SIGNING_ALLOWED: NO}
schemes:
  SafariTyping: {build: {targets: {SafariTyping: [test]}}, test: {targets: [SafariTyping]}}
END
cd "$S/ui" && xcodegen generate -q || exit 1
xcode() { xcodebuild "$1" -project SafariTyping.xcodeproj -scheme SafariTyping -destination "$2" -derivedDataPath "$S/ui/build" -jobs 6 2>&1; }
xcode build-for-testing "generic/platform=iOS Simulator" > "$S/ui/build.log" || { tail -40 "$S/ui/build.log"; exit 1; }
SIM=$("$HERE/tools/sim.sh") || exit 1
defaults write com.apple.iphonesimulator ConnectHardwareKeyboard -bool false # else the keyboard doesn't come up
link=$(env -u LUNOKOD_CHAT "$S/bin/lunokod" web --link | grep -o 'http://[^ ]*#[^ ]*') || exit 1
TEST_RUNNER_LUNOKOD_PAGE=$link TEST_RUNNER_LUNOKOD_CHAT=$CHAT TEST_RUNNER_LUNOKOD_SHOTS=$S/shots xcode test-without-building "id=$SIM"
