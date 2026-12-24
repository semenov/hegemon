#!/bin/bash
# Two servers and a relay of their own for the UI test SeveralComputers (docs/testing.md), and what it asks for.
# tools/two-computers.sh <empty dir with relayd and hegemon> <port> <simulator>; ends when <dir>/stop appears.
S=$1 PORT=$2 SIM=$3
mkdir -p "$S/data" "$S/shots"; rm -f "$S/stop" "$S"/shots/ask-*
python3 "$(dirname "$0")/stage-two.py" "$S"
for b in a b; do
  mkdir -p "$S/$b/state"
  echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/$b/projects\", \"mac_name\": \"$([ $b = a ] && echo "MacBook Pro" || echo base)\"}" > "$S/$b/config.json"
done
on() { TOWER_STATE=$S/$1/state TOWER_CONFIG=$S/$1/config.json "$S/hegemon" serve >> "$S/$1.log" 2>&1 & eval "$1=$!"; }
off() { kill "$1"; wait "$1" 2>/dev/null; }
cli() { b=$1; shift; TOWER_STATE=$S/$b/state TOWER_CONFIG=$S/$b/config.json "$S/hegemon" "$@"; }
link() { cli "$1" pair --no-wait | grep -o 'hegemon://[^ ]*' | head -1; }
mac() { link "$1" | grep -o 'mac=[0-9a-f]*' | cut -d= -f2; }
push() { # <a|b> <chat> [task]
  echo "{\"aps\":{\"alert\":{\"title\":\"From $1\",\"body\":\"Done.\"}},\"mac\":\"$(mac $1)\",\"chat\":\"$2\"${3:+,\"task\":\"$3\"}}" | xcrun simctl push "$SIM" ai.semenov.hegemon -
}
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" >> "$S/relay.log" 2>&1 & relay=$!
trap 'off $a; off $b; off $relay' EXIT
sleep 1; on a; on b; sleep 3
for x in a b; do xcrun simctl launch --terminate-running-process "$SIM" ai.semenov.hegemon -pairLink "$(link $x)"; sleep 7; done
echo ready
while [ ! -e "$S/stop" ]; do
  for f in "$S"/shots/ask-*; do
    [ -e "$f" ] || continue
    what=${f##*/ask-}; echo "$what"
    case $what in
      push-a-chat) push a a2000000-1111-4222-8333-444444444444 ;;
      push-b-chat) push b b2000000-1111-4222-8333-444444444445 ;;
      push-a-task) push a a1000000-1111-4222-8333-444444444444 T-aa11aa ;;
      a-off) off $a ;;
      a-on) on a; sleep 2 ;;
      code) cli b pair --no-wait | grep -oE '[0-9]{3} [0-9]{3} [0-9]{3}' | head -1 > "$S/shots/code.txt" ;;
      devices) sleep 1; for x in a b; do echo "$x:"; cli $x devices; done | tee "$S/devices.txt" ;;
    esac
    rm -f "$f"
  done
  sleep 0.2
done
