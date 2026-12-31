#!/bin/zsh
# The app's logic without a screen, a simulator or a server, right on the Mac (ios/HegemonTests, docs/testing.md): some 15 s after a change, a minute
# or two the first time in a copy. After every change of the app. tools/test-app.sh [LostTests | LostTests/testAway ...]: only these.
me=${0:A} # before the cd: after it a relative $0 leads elsewhere
cd "${me:h}/../ios" || exit 1
../tools/inset-check.py || exit 1 # what makes a chat's scroll lag, no time at all
# What it compiles, all but the first time: only what has changed, so it's no heavy command then.
if [[ ! -d build/tests/Build/Products && -n $HEGEMON_CHAT && -z $HEGEMON_HEAVY ]] && hegemon load >/dev/null 2>&1; then
  exec hegemon heavy --memory 3.3G --disk 3G -- "$me" "$@"
fi
xcodegen generate --quiet --use-cache || exit 1 # the project isn't in git, and a new file has to get into it
out=$(mktemp -d "${HEGEMON_TMP:-${TMPDIR:-/tmp}}/hegemon-app.XXXXXX") || exit 1
trap 'rm -rf $out/home; [[ $bad = 0 ]] && rm -rf $out' EXIT
mkdir -p $out/home/Library/Logs
bad=1
only=(); for t in "$@"; do only+=(-only-testing:HegemonTests/$t); done
# A home folder of its own: the real Mac app's log and keys are in the user's.
TEST_RUNNER_CFFIXED_USER_HOME=$out/home xcodebuild test -jobs 6 -scheme HegemonTests -destination 'platform=macOS,variant=Mac Catalyst' \
  -derivedDataPath build/tests -resultBundlePath $out/result.xcresult $only > $out/log 2>&1
bad=$?
grep -E '^/.*error: |^error: |^xcodebuild: error|Fatal error|unexpectedly exited|Restarting after' $out/log | sed "s|${PWD:h}/||" | cut -c1-500 | sort -u | head -40
grep -E 'Executed [0-9]+ tests?' $out/log | tail -1 | sed 's/^[[:space:]]*//'
[[ $bad = 0 ]] && echo ok || echo "failed, see $out/log"
exit $bad
