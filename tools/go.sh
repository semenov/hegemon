#!/bin/sh
# Go with a build cache of this project's own, kept under a limit: tools/go.sh build|test|vet|run ..., as `go` itself, from backend/ or relay/.
# Every change of the backend leaves some 70 MB of new files in Go's cache, and Go drops only what nobody used for 5 days: the Mac's shared
# cache grew by 14 GB a day (Dec 26). This one is for the project's folder and all its copies together. Before a run, what was used longest ago
# goes until LUNOKOD_GO_CACHE_MB (3000) is left. What was used in the last hour stays whatever the size, so that a build going on beside this
# one doesn't lose its files: Go marks the use of a file once an hour, hence two hours below. A GOCACHE set by the caller is left alone.
# All of the server's tests in an agent's session go by tools/test.sh instead: 88 s, not 171, and nothing when just this has passed already
# (hgm-t573fr: 50 such runs in five days, 146 minutes). With -race: tools/test-there.sh. Not what asks for something of its own.
if [ "$1" = test ] && [ -n "$LUNOKOD_CHAT" ] && [ -z "$CI" ]; then
  here=$(cd "$(dirname "$0")/.." && pwd -P) whole=1 race=
  [ "$(pwd -P)" = "$here/backend" ] || whole=
  shift
  for a in "$@"; do
    case $a in
      -race|--race) race=1 ;;
      .|./...|-v|--v|-v=true|-count=1|--count=1|-failfast|-timeout=*|--timeout=*|-p=*|-parallel=*) ;;
      -count|-timeout|-p|-parallel) ;; # the number comes as a word of its own
      [0-9]*) ;;
      *) whole= ;; # -run, -c, -bench, -list, -json, a file, another package...
    esac
  done
  case " $* " in *" -count "[!1]*|*" -count 1"[0-9]*) whole= ;; esac # many times over, on purpose
  if [ -n "$whole" ] && [ -n "$race" ]; then
    echo "All the server's tests with -race run on GitHub's machines, not here: commit, then tools/test-there.sh (3 minutes, in the background). One test: add -run. Should GitHub be down: tools/test.sh -race" >&2
    exit 2
  fi
  if [ -n "$whole" ]; then
    echo "all the server's tests: by tools/test.sh (in parts at once, and only if just this hasn't passed yet)" >&2
    exec "$here/tools/test.sh"
  fi
  set -- test "$@"
fi
if [ -z "$GOCACHE" ]; then
  case $(uname) in Darwin) caches=$HOME/Library/Caches ;; *) caches=${XDG_CACHE_HOME:-$HOME/.cache} ;; esac
  export GOCACHE="$caches/lunokod-go-build"
  mkdir -p "$GOCACHE" && perl -e '
    my ($dir, $most) = ($ARGV[0], $ARGV[1] * 1e6); my ($sum, @old) = (0);
    chdir $dir or exit;
    for my $f (glob "[0-9a-f][0-9a-f]/*-[ad]") { # a folder is a program kept by "go run"
      my @s = stat $f or next; my $size = $s[7];
      if (-d _) { $size = 0; $size += -s $_ || 0 for glob "$f/*" }
      $sum += $size; push @old, [$s[9], $size, $f] if $s[9] < time - 7200;
    }
    for (sort { $a->[0] <=> $b->[0] } @old) {
      last if $sum <= $most;
      my $f = $_->[2]; if (-d $f) { unlink glob "$f/*"; rmdir $f } else { unlink $f }
      $sum -= $_->[1];
    }' "$GOCACHE" "${LUNOKOD_GO_CACHE_MB:-3000}"
fi
exec go "$@"
