#!/bin/sh
# For when the user doesn't want to wait: onto a new version the server restarts by itself, in ten
# minutes at most (docs/restart.md).
# Restarts the real `hegemon serve` without losing anything: it gets SIGUSR1, waits until no chat
# has been busy for a few seconds (a minute at most: what is cut off goes on by itself after the
# start), saves the chats, stops the Claudes and exits; launchd (KeepAlive) starts it again.
# Sessions from the phone are its children, so run this detached from one of them; the restart comes
# after that answer ends.
#   python3 -c 'import os,sys; os.setsid(); os.execv(sys.argv[1], sys.argv[1:])' tools/restart-serve.sh &
# (Before Dec 18 it waited a fixed delay and then killed the server: a message sent in that
# moment was lost.) The LaunchAgent comes from `hegemon install`; the one from before the rename
# (ai.semenov.tower) is replaced by it. A `hegemon serve` started by hand (nohup from backend/)
# is stopped the same way; if the LaunchAgent is installed, it takes over then.
delay=${1:-2}
if [ "$(uname)" = Linux ]; then # systemd starts it again (docs/linux.md)
  sleep "$delay"
  kill -USR1 "$(systemctl --user show -p MainPID --value hegemon.service)"
  exit
fi
label=ai.semenov.hegemon
agent="$HOME/Library/LaunchAgents/$label.plist"
domain="gui/$(id -u)"
backend=$(cd "$(dirname "$0")/../backend" && pwd)
log=/tmp/hegemon-restart.log
sleep "$delay"
for p in $(ps ax -o pid=,command= | awk '($2 == "./hegemon" || $2 == "./tower") && $3 == "serve" && NF == 3 {print $1}'); do
  ps eww "$p" | grep -q TOWER_STATE= && continue   # a test server
  echo "$(date '+%F %T') stopping $p when idle" >> $log
  kill -USR1 "$p"
  while kill -0 "$p" 2>/dev/null; do sleep 0.5; done
done
if [ -f "$HOME/Library/LaunchAgents/ai.semenov.tower.plist" ]; then
  # Stop the old one first: the folders move when hegemon starts, with nothing writing to them.
  launchctl bootout "$domain/ai.semenov.tower" >> $log 2>&1
  "$HOME/.local/bin/hegemon" install >> $log 2>&1
  echo "$(date '+%F %T') moved to $label" >> $log
  exit
fi
if [ -f "$agent" ]; then
  pidof() { launchctl print "$domain/$label" 2>/dev/null | awk '$1 == "pid" && $2 == "=" {print $3; exit}'; }
  old=$(pidof)
  if launchctl print "$domain/$label" >/dev/null 2>&1; then
    launchctl kill SIGUSR1 "$domain/$label" >> $log 2>&1
  else
    launchctl bootstrap "$domain" "$agent" >> $log 2>&1
  fi
  echo "$(date '+%F %T') asked to restart when idle" >> $log
  [ -n "$old" ] || exit
  # Wait for it to go (it waits for idle chats, a minute at most), then for launchd to start it
  # again. On Dec 23 it didn't: after `make install` launchd refused the new binary 70 times,
  # "spawn failed", last exit code 78 (EX_CONFIG), most likely the code requirement it took from the
  # old one (an ad-hoc signed Go build changes with every build). `hegemon install` registers the
  # job anew, which took the new binary then.
  while kill -0 "$old" 2>/dev/null; do sleep 1; done
  echo "$(date '+%F %T') stopped" >> $log
  i=0
  while [ $i -lt 30 ]; do
    new=$(pidof)
    if [ -n "$new" ] && [ "$new" != "$old" ]; then
      echo "$(date '+%F %T') started again ($new)" >> $log
      exit
    fi
    sleep 1; i=$((i + 1))
  done
  echo "$(date '+%F %T') launchd didn't start it ($(launchctl print "$domain/$label" 2>&1 | grep -m1 'last exit code' | xargs)): registering it again" >> $log
  "$HOME/.local/bin/hegemon" install >> $log 2>&1
  sleep 3
  echo "$(date '+%F %T') now: $(pidof)" >> $log
  exit
fi
cd "$backend" || exit 1
nohup ./hegemon serve >> "$HOME/Library/Logs/hegemon.log" 2>&1 &
echo "$(date '+%F %T') started $!" >> $log
