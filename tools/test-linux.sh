#!/bin/zsh
# The backend's tests on Linux, in a container (Docker has to be running): tools/test-linux.sh [<test's regexp>]
# The code goes in read-only and is copied there; Go's build cache stays in the volume hegemon-linux-go.
# What needs macOS is skipped there. See docs/testing.md, Linux.
root=${0:A:h:h}
docker run --rm -v $root:/src:ro -v $(go env GOMODCACHE):/mod:ro -v hegemon-linux-go:/cache \
  -e GOMODCACHE=/mod -e GOCACHE=/cache -e GOFLAGS=-buildvcs=false -e ONLY="${1:-.}" golang:1.27 bash -c '
command -v python3 >/dev/null || { apt-get update -qq && apt-get install -y -qq python3 >/dev/null; } || exit 1
useradd -m me; mkdir /w; cp -R /src/backend /src/tools /w; chown -R me /w /cache
cat > /run.sh <<"S"
cd /w/backend && go build -o /tmp/hegemon . && go test -c -o /tmp/heg.test . || exit 1
/tmp/heg.test -test.list "$ONLY" | grep ^Test | awk "{print > (\"/tmp/part.\" (NR%4))}"
pids=; bad=0
for p in /tmp/part.?; do
  /tmp/heg.test -test.timeout 5m -test.run "^($(paste -sd"|" $p))\$" > $p.out 2>&1 & pids="$pids $!"
done
for p in $pids; do wait $p || bad=1; done
cat /tmp/part.*.out | grep -E "^ *(--- FAIL|panic:)|_test.go:[0-9]+: " | cut -c1-400 | head -60
[ $bad = 0 ] && echo ok || echo failed
exit $bad
S
exec su me -s /bin/bash -c "PATH=$PATH GOMODCACHE=/mod GOCACHE=/cache GOFLAGS=$GOFLAGS ONLY=\"$ONLY\" bash /run.sh"'
