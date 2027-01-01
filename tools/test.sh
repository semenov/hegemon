#!/bin/zsh
# The backend's tests in 6 processes at once (each test has a state folder of its own): about 25 s instead
# of a minute and more. tools/test.sh [-race] [--again]; if some fail, the output of each part stays in the folder it names.
# Just what's here has passed already, in this copy or another: it says so and runs nothing (--again does). What fails is tried three times
# more by itself, as a loaded computer makes some fail; only what passes all three counts, and it's named. docs/testing.md, What loads the Mac.
# With -race rather tools/test-there.sh: on GitHub's machines, for nothing. In an agent's session it waits until the computer has room for it
# (backend/load.go).
me=${0:A} race= again= # before the cd: after it a relative $0 leads elsewhere
cd "${me:h}/../backend" || exit 1
for a in "$@"; do
  case $a in -race) race=-race ;; --again) again=1 ;; *) echo "tools/test.sh [-race] [--again]" >&2; exit 2 ;; esac
done
# The state of all that the tests may read, committed or not: everything in the project but the apps' own files, the relay's tests among it.
# Of the apps only what the server's tests read (`grep '"../ios' *_test.go`), and TestPassedKey fails when one is missing here.
state() {
  local index=$(mktemp "${LUNOKOD_TMP:-${TMPDIR:-/tmp}}/index.XXXXXX") tree
  cp "$(git rev-parse --absolute-git-dir)/index" $index 2>/dev/null
  tree=$(cd .. && export GIT_INDEX_FILE=$index && git add -A . 2>/dev/null && git write-tree 2>/dev/null)
  rm -f $index $index.lock
  [[ -n $tree ]] || return 1
  # The apps' words in the other languages (backend/words/app-*.json) are looked at by tools/words.py, not by these.
  { git ls-tree $tree | grep -vE $'\t(ios|android|web|docs|backend|\\.github)$'
    git ls-tree -r $tree -- backend | grep -v $'\tbackend/words/app-'
    git ls-tree -r $tree -- docs/protocol.md ios/Lunokod/Model/Versions.swift ios/Lunokod/Model/RowByRow.swift
    cat ../docs/mine.md 2>/dev/null; go version; sw_vers 2>/dev/null; } | git hash-object --stdin
}
passed=$HOME/Library/Caches/lunokod-tests-passed
[[ $(uname) = Darwin ]] || passed=${XDG_CACHE_HOME:-$HOME/.cache}/lunokod-tests-passed
if [[ -z $LUNOKOD_HEAVY || -z $LUNOKOD_WORDS ]]; then
  ../tools/words.py || exit 1 # the words of the iPhone's app, of Android's and of the browser's page, a second
  python3 ../tools/old-name.py || exit 1 # the names from before: only where docs/renaming.md has them, a second
  ../tools/web.sh --check || exit 1 # the browser's page in the server is the one in web/, an instant
  ../tools/manual.py || exit 1 # the docs for people: links, pictures, the words of the screens, a second
  python3 ../tools/notes-check.py || exit 1 # the notes: CLAUDE.md's size, files that are named but gone, a second
  [[ $(uname) != Darwin ]] || python3 ../tools/sim-idle-check.py || exit 1 # who shuts down unused simulators, a second
  if [[ -z $again ]] && key=$(state) && [[ -e $passed/$key-race || -z $race && -e $passed/$key ]]; then
    echo "ok: just this has passed already, nothing the tests look at has changed since (--again runs them all the same)"
    exit 0
  fi
fi
if [[ -n $LUNOKOD_CHAT && -z $LUNOKOD_HEAVY ]] && lunokod load >/dev/null 2>&1; then
  LUNOKOD_WORDS=1 exec lunokod heavy --memory ${${race:+3G}:-1.5G} --disk 2G -- "$me" "$@"
fi
key=$(state) # what's tried is what's here now
out=$(mktemp -d "${LUNOKOD_TMP:-${TMPDIR:-/tmp}}/lunokod-parts.XXXXXX") || exit 1
bad=1
pids=()
# The tests' program is 40 MB: 142 of them lay in the temporary folder by Dec 28.
trap 'kill $pids 2>/dev/null; rm -f $out/heg.test; [ $bad = 0 ] && rm -rf $out || rmdir $out 2>/dev/null' EXIT
trap 'exit 130' INT TERM HUP
../tools/go.sh test -c $race -o $out/heg.test . || exit 1
$out/heg.test -test.list . | grep '^Test' | awk -v d=$out '{print > (d "/part." (NR%6))}'
for i in 0 1 2 3 4 5; do
  $out/heg.test -test.timeout 15m -test.run "^($(paste -sd'|' $out/part.$i))\$" > $out/part.$i.out 2>&1 &
  pids+=$!
done
failed=0
for p in $pids; do wait $p || failed=1; done
bad=$failed pids=()
grep -hE "^ *(--- FAIL|panic:|WARNING: DATA)|_test.go:[0-9]+: " $out/part.*.out | grep -v " POST \| PATCH \| GET " | cut -c1-400 | head -60
fell=($(sed -nE 's/^--- FAIL: (Test[A-Za-z0-9_]*).*/\1/p' $out/part.*.out | sort -u))
# Never after a data race, a crash or a hang: those are real whatever the load.
if [[ $bad != 0 && $#fell -gt 0 && $#fell -le 5 ]] && ! grep -qhE '^(panic:|fatal error:|WARNING: DATA RACE)|test timed out' $out/part.*.out; then
  echo "again by themselves, three times: $fell"
  if $out/heg.test -test.timeout 10m -test.count 3 -test.run "^(${(j:|:)fell})\$" > $out/again.out 2>&1; then
    bad=0
    echo "passed all three times: the computer was loaded, or they are unsteady. Say so in the report if your change touches what they check: $fell"
  else
    grep -hE "^ *(--- FAIL|panic:|WARNING: DATA)|_test.go:[0-9]+: " $out/again.out | cut -c1-400 | head -30
  fi
fi
if [ $bad = 0 ]; then
  if [[ -n $key && $#fell = 0 && $key = $(state) ]]; then # not when something was changed meanwhile
    mkdir -p $passed && touch $passed/$key${race:+-race} && find $passed -type f -mtime +7 -delete
  fi
  echo ok
else
  echo "failed, see $out"
fi
exit $bad
