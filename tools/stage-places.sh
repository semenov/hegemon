#!/bin/bash
# A relay and a server with a home of made-up folders, one of them (work/api) a project already, for the UI test ConnectedProject (docs/testing.md).
# tools/stage-places.sh <empty dir with relayd, lunokod and client.test (../tools/go.sh test -c in backend)> <port>; writes <dir>/digits.txt, moves work/api away and says where it is when the test asks; ends when <dir>/stop appears.
S=$(cd "$1" && pwd -P) PORT=$2 H=$S/home
mkdir -p "$S/data" "$S/shots" "$S/state"; rm -f "$S/stop" "$S"/shots/ask-*
mkdir -p "$H"/Dev/notes "$H"/work/api/docs
for d in work/api Dev/notes; do git -C "$H/$d" init -q; echo "# $(basename "$d")" > "$H/$d/README.md"; done
# As `lunokod add` leaves it: a task's session may not run that itself.
echo "{\"api\": {\"path\": \"$H/work/api\", \"copies\": \"api-abc123\", \"added\": $(date +%s)000}}" > "$S/state/places.json"
echo "{\"relay\": \"ws://127.0.0.1:$PORT\", \"projects_dir\": \"$H/Dev\", \"mac_name\": \"MacBook Air\"}" > "$S/config.json"
export HOME=$H CODEX_HOME=$H/.codex LUNOKOD_STATE=$S/state LUNOKOD_CONFIG=$S/config.json
unset XDG_DATA_HOME
PORT=$PORT DATA_DIR=$S/data MAIL_FILE=$S/letter.txt PUBLIC_URL=http://127.0.0.1:$PORT "$S/relayd" >> "$S/relay.log" 2>&1 & relay=$!
sleep 1
"$S/lunokod" serve >> "$S/serve.log" 2>&1 & serve=$!
trap 'kill $serve $relay; wait 2>/dev/null' EXIT
sleep 3
"$S/lunokod" pair --no-wait | grep -oE '[0-9]{3} [0-9]{3} [0-9]{3}' | head -1 | tr -d ' ' > "$S/digits.txt"
echo "ready $(cat "$S/digits.txt")"
while [ ! -e "$S/stop" ]; do
  # A folder past Lunokod, for testFolders.
  if [ -e "$S/shots/ask-new" ]; then mkdir "$H/Dev/fresh"; rm "$S/shots/ask-new"; echo new; fi
  if [ -e "$S/shots/ask-rename" ]; then mv "$H/Dev/fresh" "$H/Dev/newer"; rm "$S/shots/ask-rename"; echo renamed; fi
  if [ -e "$S/shots/ask-delete" ]; then rm -r "$H/Dev/newer"; rm "$S/shots/ask-delete"; echo deleted; fi
  if [ -e "$S/shots/ask-move" ]; then mkdir -p "$H/moved"; mv "$H/work/api" "$H/moved/backend"; rm "$S/shots/ask-move"; echo moved; fi
  if [ -e "$S/shots/ask-place" ]; then 
    link=$("$S/lunokod" pair --no-wait | grep -o 'lunokod://[^ ]*' | head -1) # `lunokod add <the new place> --as <project>`, by its call
    LUNOKOD_E2E_LINK=$link LUNOKOD_SEND_CALL="POST /api/projects/api%20%D0%9C%D0%B0%D0%B3%D0%B0%D0%B7%D0%B8%D0%BD%D0%B0/place {\"path\": \"$H/moved/backend\"}" "$S/client.test" -test.run 'TestSend$' | grep -a CALL
    rm "$S/shots/ask-place"; fi
  sleep 0.2
done
