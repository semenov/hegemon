#!/bin/sh
# Go with a build cache of this project's own, kept under a limit: tools/go.sh build|test|vet|run ..., as `go` itself, from backend/ or relay/.
# Every change of the backend leaves some 70 MB of new files in Go's cache, and Go drops only what nobody used for 5 days: the Mac's shared
# cache grew by 14 GB a day (Dec 26). This one is for the project's folder and all its copies together. Before a run, what was used longest ago
# goes until HEGEMON_GO_CACHE_MB (3000) is left. What was used in the last hour stays whatever the size, so that a build going on beside this
# one doesn't lose its files: Go marks the use of a file once an hour, hence two hours below. A GOCACHE set by the caller is left alone.
if [ -z "$GOCACHE" ]; then
  case $(uname) in Darwin) caches=$HOME/Library/Caches ;; *) caches=${XDG_CACHE_HOME:-$HOME/.cache} ;; esac
  export GOCACHE="$caches/hegemon-go-build"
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
    }' "$GOCACHE" "${HEGEMON_GO_CACHE_MB:-3000}"
fi
exec go "$@"
