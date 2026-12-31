#!/bin/zsh
# The app's logic over a bad network, with relays and servers of its own (docs/testing.md, A bad network): what comes out is a table, a line a case.
# tools/bad-net.sh [testLift testHotel ...]; all of them take some 4 minutes: 7 parts at once, each with a stand of its own, since most of a case is waiting.
# tools/bad-net.sh --screen: the UI test BadNet in the simulator (the app left, closed, begun again), its picture into $HEGEMON_TMP.
# The table needs no simulator, touches neither the real server nor the Mac's network. BAD_NET_BIN=<folder with relayd and hegemon>: those, not this folder's.
cd "${0:A:h}/.." || exit 1
S=$(mktemp -d "${HEGEMON_TMP:-${TMPDIR:-/tmp}}/bad-net.XXXXXX") first=$((18480 + 100 * ${HEGEMON_COPY:-0})) most=7 bad=1
mkdir $S/bin
if [[ -n $BAD_NET_BIN ]]; then cp $BAD_NET_BIN/{relayd,hegemon} $S/bin/ || exit 1
else (cd relay && ../tools/go.sh build -o $S/bin/relayd .) && (cd backend && ../tools/go.sh build -o $S/bin/hegemon .) || exit 1; fi
stands=()
trap 'kill $stands 2>/dev/null; wait; [[ $bad = 0 ]] && rm -rf $S || echo "logs: $S"' EXIT
if [[ $1 = --screen ]]; then
  t=(-scheme Hegemon -derivedDataPath build/sim -jobs 6)
  (cd ios && xcodegen generate --quiet --use-cache && xcodebuild build-for-testing $t -destination 'generic/platform=iOS Simulator' > $S/build.log 2>&1) ||
    { grep -E 'error: ' $S/build.log | sort -u | head; exit 1; }
  (( first += 80 )); mkdir $S/1; cp -c $S/bin/* $S/1/
  python3 -u tools/bad-net.py $S/1 $first > $S/1/orders.log 2>&1 & stands+=$!
  for _ in {1..200}; do grep -qx ready $S/1/orders.log && break; sleep 0.3; done
  sim=$(tools/sim.sh) || exit 1
  xcrun simctl uninstall $sim ai.semenov.hegemon
  (cd ios && TEST_RUNNER_BAD_NET=$first TEST_RUNNER_TOWER_SHOTS=${HEGEMON_TMP:-$S} xcodebuild test-without-building $t -destination id=$sim \
    -only-testing:HegemonUITests/BadNet -resultBundlePath $S/result.xcresult > $S/test.log 2>&1); bad=$?
  grep -hE '^/.*error: |^S2 there|Executed' $S/test.log | sed "s|$PWD/||" | sort -u; (( bad )) || echo ok
  exit $bad
fi
(cd ios && xcodegen generate --quiet --use-cache && xcodebuild build-for-testing -jobs 6 -scheme HegemonTests -destination 'platform=macOS,variant=Mac Catalyst' \
  -derivedDataPath build/tests > $S/build.log 2>&1) || { grep -E 'error: ' $S/build.log | sort -u | head -20; exit 1; }
run=(ios/build/tests/Build/Products/HegemonTests_*.xctestrun(om))
cases=($@); [[ -z $cases ]] && cases=($(grep -oE 'func test[A-Za-z]+' ios/HegemonTests/BadNetTests.swift | cut -c6-))
(( most = $#cases < most ? $#cases : most ))
touch $S/table; echo "case | online, s | message there | answer whole | how often | its state | what the screen said"
tests=()
for n in {1..$most}; do
  d=$S/$n port=$((first + 10 * (n - 1))); mkdir -p $d/home/Library/Logs; cp -c $S/bin/* $d/
  python3 -u tools/bad-net.py $d $port > $d/orders.log 2>&1 & stands+=$!
  only=(); for ((i = n; i <= $#cases; i += most)); do only+=(-only-testing:HegemonTests/BadNetTests/$cases[i]); done
  (
    for _ in {1..200}; do grep -qx ready $d/orders.log && break; sleep 0.3; done
    TEST_RUNNER_CFFIXED_USER_HOME=$d/home TEST_RUNNER_BAD_NET=$port TEST_RUNNER_BAD_NET_TABLE=$S/table xcodebuild test-without-building -xctestrun $run[1] \
      -destination 'platform=macOS,variant=Mac Catalyst' -derivedDataPath $d/derived -resultBundlePath $d/result.xcresult $only > $d/test.log 2>&1
  ) & tests+=$!
done
tail -f $S/table & seen=$!
bad=0; for t in $tests; do wait $t || bad=1; done
sleep 0.3; kill $seen
grep -hE '^/.*error: |unexpectedly exited|Restarting after' $S/*/test.log | sed "s|$PWD/||" | cut -c1-300 | sort -u
echo "$(grep -c . $S/table) of $#cases"; (( bad )) || echo ok
exit $bad
