#!/bin/sh
# Restarts the real `tower serve` after a delay. Sessions from the phone are its children, so
# run this detached from one of them: it waits for the answer to finish before the restart.
#   python3 -c 'import os,sys; os.setsid(); os.execv(sys.argv[1], sys.argv[1:])' tools/restart-serve.sh 30 &
# With the LaunchAgent (`tower install`) launchd restarts it. A `tower serve` started by hand
# (nohup from backend/) is stopped first; if the LaunchAgent is installed, it takes over then.
delay=${1:-30}
label=ai.semenov.tower
agent="$HOME/Library/LaunchAgents/$label.plist"
domain="gui/$(id -u)"
backend=$(cd "$(dirname "$0")/../backend" && pwd)
log=/tmp/tower-restart.log
sleep "$delay"
for p in $(ps ax -o pid=,command= | awk '$2 == "./tower" && $3 == "serve" && NF == 3 {print $1}'); do
  ps eww "$p" | grep -q TOWER_STATE= && continue   # a test server
  echo "$(date '+%F %T') stopping $p" >> $log
  kill "$p"
  while kill -0 "$p" 2>/dev/null; do sleep 0.2; done
done
if [ -f "$agent" ]; then
  if launchctl print "$domain/$label" >/dev/null 2>&1; then
    launchctl kickstart -k "$domain/$label" >> $log 2>&1
  else
    launchctl bootstrap "$domain" "$agent" >> $log 2>&1
  fi
  echo "$(date '+%F %T') restarted by launchd" >> $log
  exit
fi
cd "$backend" || exit 1
nohup ./tower serve >> "$HOME/Library/Logs/tower.log" 2>&1 &
echo "$(date '+%F %T') started $!" >> $log
