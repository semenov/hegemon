#!/bin/zsh
# The server's tests as on a Mac loaded by other tasks, without loading it: several copies of each at once, on the slow cores only.
# tools/test-slow.sh [-n 4] TestUndoInTurn TestAside ...; a line for each, the whole output stays in the folder it names if some fail.
# What fails now and then in tools/test.sh fails here nearly every time. docs/testing.md.
n=4
[[ $1 = -n ]] && { n=$2; shift 2; }
[[ $# -gt 0 && $n = <1-8> ]] || { echo "tools/test-slow.sh [-n <1 to 8>] <test>..." >&2; exit 2; }
cd "${0:A:h}/../backend" || exit 1
pids=()
out=$(mktemp -d "${LUNOKOD_TMP:-${TMPDIR:-/tmp}}/lunokod-slow.XXXXXX") || exit 1
trap 'kill $pids 2>/dev/null; rm -f $out/heg.test' EXIT
trap 'exit 130' INT TERM HUP
../tools/go.sh test -c -o $out/heg.test . || exit 1
for t in $@; do for i in {1..$n}; do
  taskpolicy -c background $out/heg.test -test.v -test.timeout 10m -test.run "^$t\$" > $out/$t.$i.out 2>&1 &
  pids+=$!
done; done
bad=0
for p in $pids; do wait $p || bad=1; done
pids=()
grep -HE '^--- (PASS|FAIL)|^panic:|^testing: warning|(never|being done): ' $out/*.out | sed "s|^$out/||" | cut -c1-240
[[ $bad = 0 ]] && rm -rf $out || echo "failed, see $out"
exit $bad
