#!/bin/sh
# Restarts the real `tower serve` after a delay. Sessions from the phone are its children, so
# run this detached from one of them: it waits for the answer to finish before the restart.
#   python3 -c 'import os,sys; os.setsid(); os.execv(sys.argv[1], sys.argv[1:])' tools/restart-serve.sh 30 &
delay=${1:-30}
backend=$(cd "$(dirname "$0")/../backend" && pwd)
log=/tmp/tower-restart.log
sleep "$delay"
for p in $(ps ax -o pid=,command= | awk '$2 == "./tower" && $3 == "serve" && NF == 3 {print $1}'); do
  ps eww "$p" | grep -q TOWER_STATE= && continue   # a test server
  echo "$(date '+%F %T') stopping $p" >> $log
  kill "$p"
  while kill -0 "$p" 2>/dev/null; do sleep 0.2; done
done
cd "$backend" || exit 1
nohup ./tower serve >> "$HOME/Library/Logs/tower.log" 2>&1 &
echo "$(date '+%F %T') started $!" >> $log
