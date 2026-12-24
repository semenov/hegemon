#!/bin/bash
# Breaks and mends the connection for the UI test Connecting/testWhy (docs/testing.md): a relay and a server of its own.
# tools/break-connection.sh <scratch dir with relayd and hegemon> <port> <simulator>; ends when <dir>/stop appears.
S=$1 PORT=$2 SIM=$3
export TOWER_STATE=$S/state TOWER_CONFIG=$S/config.json
mkdir -p "$S/state" "$S/data" "$S/projects" "$S/shots"
rm -f "$S/stop" "$S"/shots/ask-*
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$S/projects\"}" > "$TOWER_CONFIG"
relay_on() { PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" >> "$S/relay.log" 2>&1 & relay=$!; }
server_on() { "$S/hegemon" serve >> "$S/serve.log" 2>&1 & server=$!; }
off() { kill "$1"; wait "$1" 2>/dev/null; }
trap 'off $server; off $relay' EXIT
relay_on; sleep 1; server_on; sleep 3
xcrun simctl launch --terminate-running-process "$SIM" ai.semenov.hegemon -pairLink "$("$S/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*' | head -1)"
echo ready
while [ ! -e "$S/stop" ]; do
  for f in "$S"/shots/ask-*; do
    [ -e "$f" ] || continue
    what=${f##*/ask-}; echo "$what"
    case $what in
      blink) off $server; server_on ;;
      server-off) off $server ;;
      server-on) server_on ;;
      relay-off) off $relay ;;
      relay-on) relay_on ;;
      revoke) "$S/hegemon" devices | tee "$S/devices.txt"; "$S/hegemon" devices revoke "$(xcrun simctl list devices | sed -n "s/^ *\(.*\) ($SIM).*/\1/p")" ;;
      code) "$S/hegemon" pair --no-wait | tee "$S/pair.txt" | grep -oE '[0-9]{3} [0-9]{3} [0-9]{3}' | head -1 > "$S/shots/code.txt" ;;
      link-bad) xcrun simctl openurl "$SIM" "hegemon://pair?relay=ws://127.0.0.1:$PORT&mac=0123456789abcdef0123456789abcdef&key=$(head -c 32 /dev/zero | base64 | tr '+/' '-_' | tr -d =)&secret=AAAA&name=Office" & ;;
    esac
    rm -f "$f"
  done
  sleep 0.3
done
