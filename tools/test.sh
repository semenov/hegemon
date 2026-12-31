#!/bin/zsh
# The backend's tests in 6 processes at once (each test has a state folder of its own): about 25 s instead
# of a minute and more. tools/test.sh [-race]; if some fail, the output of each part stays in the folder it names.
# In an agent's session it waits until the computer has room for it (backend/load.go).
if [[ -n $HEGEMON_CHAT && -z $HEGEMON_HEAVY ]] && hegemon load >/dev/null 2>&1; then
  exec hegemon heavy --memory 3G --disk 2G -- "${0:A}" "$@"
fi
cd "${0:A:h}/../backend" || exit 1
../tools/words.py || exit 1 # the words of the iPhone's app and of Android's, a second
out=$(mktemp -d "${HEGEMON_TMP:-${TMPDIR:-/tmp}}/hegemon-parts.XXXXXX") || exit 1
bad=1
pids=()
# The tests' program is 40 MB: 142 of them lay in the temporary folder by Dec 28.
trap 'kill $pids 2>/dev/null; rm -f $out/heg.test; [ $bad = 0 ] && rm -rf $out || rmdir $out 2>/dev/null' EXIT
trap 'exit 130' INT TERM HUP
../tools/go.sh test -c $1 -o $out/heg.test . || exit 1
$out/heg.test -test.list . | grep '^Test' | awk -v d=$out '{print > (d "/part." (NR%6))}'
for i in 0 1 2 3 4 5; do
  $out/heg.test -test.timeout 15m -test.run "^($(paste -sd'|' $out/part.$i))\$" > $out/part.$i.out 2>&1 &
  pids+=$!
done
failed=0
for p in $pids; do wait $p || failed=1; done
bad=$failed pids=()
grep -hE "^ *(--- FAIL|panic:|WARNING: DATA)|_test.go:[0-9]+: " $out/part.*.out | grep -v " POST \| PATCH \| GET " | cut -c1-400 | head -60
[ $bad = 0 ] && echo "ok" || echo "failed, see $out"
exit $bad
