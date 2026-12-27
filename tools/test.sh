#!/bin/zsh
# The backend's tests in 6 processes at once (each test has a state folder of its own): about 25 s instead
# of a minute and more. tools/test.sh [-race]; each part's output stays in the folder it names.
cd "${0:A:h}/../backend" || exit 1
out=$(mktemp -d)
../tools/go.sh test -c $1 -o $out/heg.test . || exit 1
$out/heg.test -test.list . | grep '^Test' | awk -v d=$out '{print > (d "/part." (NR%6))}'
pids=()
for i in 0 1 2 3 4 5; do
  $out/heg.test -test.timeout 15m -test.run "^($(paste -sd'|' $out/part.$i))\$" > $out/part.$i.out 2>&1 &
  pids+=$!
done
bad=0
for p in $pids; do wait $p || bad=1; done
grep -hE "^ *(--- FAIL|panic:|WARNING: DATA)|_test.go:[0-9]+: " $out/part.*.out | grep -v " POST \| PATCH \| GET " | cut -c1-400 | head -60
[ $bad = 0 ] && echo "ok" || echo "failed, see $out"
exit $bad
