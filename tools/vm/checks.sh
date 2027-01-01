# What's tried in the virtual Mac (tools/vm.sh test [part ...]; docs/vm.md). Each part gets a new machine:
#   terminal  the one command in Terminal: the QR code read from its screen by "a phone" (this folder's simulator); the server
#             killed and the Mac restarted; an update, one that's bad and is taken back; removing, with the chats kept and without
#   app       the Mac app from nothing: Install, the agents (the real Claude Code installed, its sign-in begun); macOS's question about Documents, and that an update
#             doesn't bring it back; the app quit and opened; "This Mac" in the settings, Remove
#   server    "This Mac" in the settings with real clicks: Restart, also with an agent at work; the server hung, stopped, failing, with no
#             network; the log; an update
#   other     the Mac app as a screen for another computer (a server on this Mac), by digits; then a phone to the virtual Mac by digits,
#             the devices, one taken off and connected again
#   site      what's out now, from lunokod.semenov.ai through the real relay, with keys of its own and no email; then this folder's over it
#   renamed   a server from before Jan 1, 2027, when it was Hegemon inside, updates: a bad version is taken back, a good one goes over to the
#             new name with the chats, the keys and the devices. LUNOKOD_VM_DATA=<folder>: more for its state, a copy of real chats, say
#   cut       the same by `make install`, and the server is killed all the while it goes over; then the old app gives way to the new
PARTS="terminal app server other site renamed cut"
HG='~/.local/bin/lunokod'
STATE='~/Library/Application\ Support/lunokod'
OLD='~/Library/Application\ Support/hegemon' # before Jan 1, 2027 (docs/renaming.md)
SHOTS=${LUNOKOD_VM_SHOTS:-$V/shots}

good=0 wrong=0
ok() { good=$((good + 1)); echo "  ✓ $*"; }
no() { wrong=$((wrong + 1)); echo "  ✗ $*"; screen shot "$SHOTS/$part-failed-$wrong.png" 2>/dev/null; }
is() { local what=$1; shift; if "$@" >"$RUN/said" 2>&1; then ok "$what"; else no "$what: $(tail -3 "$RUN/said" | cut -c1-300 | tr '\n' ' ')"; fi; } # <what it means> <command>
isnt() { local what=$1; shift; if "$@" >"$RUN/said" 2>&1; then no "$what"; else ok "$what"; fi; }
soon() { # <seconds> <command>: until it goes
  local end=$(($(date +%s) + $1)); shift
  until "$@"; do [ "$(date +%s)" -lt $end ] || return 1; sleep 1; done
}
shot() { screen shot "$SHOTS/$part-$1.png"; }
need() { is "$@"; [ $wrong = 0 ] || return 1; } # the rest of the part is of no use without it

server_pid() { into "launchctl list app.lunokod.server 2>/dev/null | sed -n 's/.*\"PID\" = \([0-9]*\);/\1/p'"; }
runs() { # [version]: the service is at work and answers
  local p; p=$(server_pid); [ -n "$p" ] || { echo "no service"; return 1; }
  into "$HG devices >/dev/null && $HG version" | grep -q "lunokod ${1:-[0-9]}" || { echo "$(into "$HG version")"; return 1; }
}
moved() { local p; p=$(server_pid); [ -n "$p" ] && [ "$p" != "$1" ]; } # another process than this one
link() { into "$HG pair --no-wait" | grep -oE '(lunokod|hegemon)://[^ ]*' | head -1; } # the second: 0.1.2 and before
digits() { into "$HG pair --no-wait" | grep -oE '[0-9]{3} [0-9]{3} [0-9]{3}' | head -1 | tr -d ' '; }
devices() { into "$HG devices"; }
has_device() { devices | grep -q "$1"; }

# As a phone would, through the relay: a call, or a message for a new chat of the project demo.
call() { LUNOKOD_E2E_LINK=$(link) LUNOKOD_SEND_CALL="$*" "$W/client.test" -test.run 'TestSend$' -test.timeout 30s 2>&1 | grep -a '^CALL'; }
tell() {
  into 'mkdir -p ~/Dev/demo'
  LUNOKOD_E2E_LINK=$(link) LUNOKOD_SEND_PROJECT=demo LUNOKOD_SEND_MODEL=none LUNOKOD_SEND_TEXT=$1 "$W/client.test" -test.run 'TestSend$' -test.timeout 30s 2>&1 | grep -a '^CHAT'
}
chats_say() { into "grep -rqs '$1' $STATE/chats $STATE/tails $STATE/pages $OLD/chats $OLD/tails"; }
stand_in() { # and the server looks again what agents there are, as by "Check again" in the app
  put "$here/vm/claude.pl" .local/bin && into 'mv ~/.local/bin/claude.pl ~/.local/bin/claude' && soon 45 eval 'call POST /api/agents | grep -q "id:claude [^]]*state:ready"'
}

letter() { # opens the link of the last letter in Safari there and presses the button, for an app or a terminal that waits
  soon 15 test -s "$W/letter.txt" || return 1
  into "open '$(grep -oE 'http://127[^ ]*signin#[^ ]*' "$W/letter.txt" | tail -1)'"
  # Not by the button's name alone: the terminal says "press Let it in" too, while Safari is still opening.
  screen wait "It has to show this number" 60 && screen click "Let it in" 5 && screen wait "It's in" 20
  local r=$?
  shot letter; into 'pkill -x Safari; true'
  return $r
}

app_opens() { into "open /Applications/Lunokod.app --args -relay ws://127.0.0.1:$RELAY -installFrom http://127.0.0.1:$RELAY"; }
app_quits() { into 'osascript -e "quit app id \"app.lunokod\""' ; soon 10 into '! pgrep -qx Lunokod'; }
past_agents() { # <Later|Done>: the button is under the agents, Done once one is ready; a wheel can't be turned there
  screen drag 2604,600 2604,1500; screen click "$1" 8
}
settings_end() { screen click 927,170; screen wait "Agent and model" 15 && screen drag 1999,560 1999,1500 && screen wait "The server works" 10; }

phone() { # <test> [VAR=value ...]: one of the UI tests on this folder's simulator
  local name=$1 v; shift
  local e=(TEST_RUNNER_LUNOKOD_RELAY=ws://127.0.0.1:$RELAY "TEST_RUNNER_LUNOKOD_SHOTS=$W/asks")
  for v in "$@"; do e+=("TEST_RUNNER_$v"); done
  mkdir -p "$W/asks"
  env "${e[@]}" xcodebuild test-without-building -project "$root/ios/Lunokod.xcodeproj" -scheme Lunokod -destination "platform=iOS Simulator,id=$SIM" \
    -derivedDataPath "$root/ios/build/sim" -only-testing:LunokodUITests/$name > "$W/phone.log" 2>&1
  local r=$?
  cp "$W"/asks/*.png "$SHOTS" 2>/dev/null
  [ $r = 0 ] || { grep -E "error: -|failed" "$W/phone.log" | head -3; return 1; }
}
phone_new() { xcrun simctl uninstall "$SIM" app.lunokod; }

builds() { # what's needed from outside: there's no Xcode there
  local pids= p
  mkdir -p "$W"
  (cd "$root/backend" && "$root/tools/go.sh" test -c -o "$W/client.test" .) & pids="$pids $!"
  (cd "$root/ios" && xcodegen generate) >/dev/null || die "xcodegen makes no project" # each time: main may have brought files
  if [[ " $* " =~ " app " || " $* " =~ " server " || " $* " =~ " other " || " $* " =~ " cut " ]]; then
    (cd "$root/ios" && xcodebuild -scheme Lunokod -configuration Debug -destination 'platform=macOS,variant=Mac Catalyst' -derivedDataPath build/mac -allowProvisioningUpdates build) \
      > "$W/build-mac.log" 2>&1 & pids="$pids $!"
  fi
  if [[ " $* " =~ " terminal " || " $* " =~ " other " ]]; then
    SIM=$("$root/tools/sim.sh")
    (cd "$root/ios" && xcodebuild build-for-testing -scheme Lunokod -configuration Debug -destination "platform=iOS Simulator,id=$SIM" -derivedDataPath build/sim) \
      > "$W/build-sim.log" 2>&1 & pids="$pids $!"
  fi
  for p in $pids; do wait "$p" || die "it doesn't build: $W/build-*.log"; done
}

checks() { # [part ...]
  [ $# -gt 0 ] || set -- $PARTS
  for part; do [[ " $PARTS " =~ " $part " ]] || die "no part $part; there are: $PARTS"; done
  mkdir -p "$SHOTS"
  world; builds "$@"
  local all=0
  for part; do
    echo "$part: $(date +%T)"
    rm -f "${SHOTS:?}/$part"-*.png "$SHOTS/$part.log"
    latest 9.0.1; : > "$W/letter.txt"
    relay_on; new; good=0 wrong=0
    "part_$part"
    all=$((all + wrong))
    [ $wrong = 0 ] || into "cat ~/Library/Logs/lunokod.log || cat ~/Library/Logs/hegemon.log" > "$SHOTS/$part.log" 2>/dev/null
    echo "$part: $good went well, $wrong didn't"
  done
  echo "pictures of its screen: $SHOTS"
  [ $all = 0 ]
}

part_terminal() {
  isnt "nothing of ours is there" into "ls -d ~/.local/bin/lunokod ~/Library/LaunchAgents/app.lunokod.server.plist $STATE"
  into "mkdir -p ~/.config/lunokod; echo '{\"relay\": \"ws://127.0.0.1:$RELAY\"}' > ~/.config/lunokod/config.json; open -a Terminal"
  screen wait "admin@" 30 >/dev/null
  screen type "curl -fsSL http://127.0.0.1:$RELAY/install | LUNOKOD_FROM=http://127.0.0.1:$RELAY sh
"
  need "the one command in Terminal installs it and shows a QR code that can be read whole" soon 60 screen qr || return
  shot qr
  local l; l=$(screen qr 2>/dev/null) || l=$(link)
  phone_new
  is "a phone is connected by that code" phone FromOutside/testFirst "LUNOKOD_LINK=$l"
  is "and it's in the list of devices" has_device iphone

  is "the service runs, of version 9.0.1" runs 9.0.1
  screen type "$HG login boris@example.com
"
  is "signing in by email: the letter's page lets the computer in" letter
  local p; p=$(server_pid); into "kill -9 $p"
  is "killed, it's started again" soon 30 moved "$p"
  is "a new agent is found" stand_in
  tell '<<<[{"say":"remember the lighthouse"}]>>>' >/dev/null
  is "an agent answers" soon 20 chats_say lighthouse
  sleep 2; reboot
  is "after the Mac's restart it runs by itself" soon 60 runs 9.0.1
  is "with the chat and the phone" eval 'chats_say lighthouse && has_device iphone'

  latest 9.0.2; p=$(server_pid)
  is "lunokod update takes the newer version" into "$HG update"
  is "the server goes over to it by itself" soon 120 moved "$p"
  is "it runs, of version 9.0.2" soon 20 runs 9.0.2
  sleep 25; latest 9.0.3; p=$(server_pid) # 20 s of steady work are asked of a new version
  into "$HG update" >/dev/null
  is "a version that dies at its start is put in place" soon 60 eval "into '$HG version' | grep -q 9.0.3"
  is "and doesn't stay up" soon 60 eval '[ -z "$(server_pid)" ]'
  is "and the one before comes back" soon 300 runs 9.0.2
  is "the bad one isn't taken again" eval "into '$HG update' | grep -q latest"
  is "the chat is still there" chats_say lighthouse

  is "removing it, with the chats kept" into "$HG uninstall --keep-chats"
  isnt "no service and no program is left" into 'pgrep -x lunokod || ls ~/.local/bin/lunokod ~/Library/LaunchAgents/app.lunokod.server.plist'
  is "the chats are" chats_say lighthouse
  latest 9.0.2
  is "installed again, as the app does it" eval "into 'curl -fsSL http://127.0.0.1:$RELAY/install | LUNOKOD_FROM=http://127.0.0.1:$RELAY sh -s -- --json' | grep '\"done\":\"9.0.2\"'"
  is "with the chat, the phone and the email" eval 'chats_say lighthouse && has_device iphone && into "grep -q boris@example.com '"$STATE"'/account.json"'
  is "removing it with the chats" into "$HG uninstall --delete-chats"
  into 'pgrep -x lunokod; ls -d ~/.local/bin/lunokod ~/.local/bin/lunokod.old ~/Library/LaunchAgents/app.lunokod.server.plist ~/Library/Logs/lunokod.log ~/Library/Logs/lunokod.log.1 ~/.config/lunokod '"$STATE"' 2>/dev/null' > "$RUN/left"
  is "leaves nothing: $(tr '\n' ' ' < "$RUN/left")" test ! -s "$RUN/left"
  is "and the relay has forgotten the computer" eval "! grep -q boris@example.com '$W/data/accounts.json'"
}

put_app() {
  put "$root/ios/build/mac/Build/Products/Debug-maccatalyst/Lunokod.app" /Applications
  into "mkdir -p ~/.config/lunokod; echo '{\"relay\": \"ws://127.0.0.1:$RELAY\"}' > ~/.config/lunokod/config.json"
  app_opens
}

part_app() {
  put_app
  need "a new app offers to install the server" screen wait "Install on this Mac" 60 || return
  shot first
  screen click "Install on this Mac" 5
  need "Install puts the server on this Mac, connects to it and asks for an agent, with a word about git" screen wait "This Mac has no git" 60 || return
  shot agents
  screen click "Install git" 5
  is "the button for git: Apple's window comes, before ours" screen wait "Would you like to install the tools" 20
  shot git; screen click "Cancel @ Install" 5
  # The real Claude Code by its own installer, and its own sign-in as far as its page: nobody signs in.
  screen click "Claude Code, Anthropic" 5
  is "Claude is installed from the page and its sign-in begins" screen wait "Signing in to Claude" 180
  is "the browser opens on the agent's own page" soon 60 into 'pgrep -x Safari'
  sleep 5; shot signin-page
  into 'pkill -x Safari; open -a Lunokod'
  is "the app waits, and can be told to stop" screen click Cancel 20
  is "back to the subscriptions" screen wait "left to sign in" 20
  shot signin-off
  past_agents Later
  is "then the list" screen wait "Your first project" 15
  shot list
  is "the app is in the list of devices" has_device mac
  app_quits; sleep 15
  is "the app quit, the server runs on" runs 9.0.1
  app_opens
  is "opened again, it's connected at once" screen wait "Your first project" 30

  is "a new agent is found" stand_in
  into 'echo hello > ~/Documents/lighthouse.txt'
  tell '<<<[{"cmd":"ls ~/Documents"},{"say":"that is all"}]>>>' >/dev/null
  is "an agent in Documents: macOS asks, in lunokod's name" screen wait "would like to access" 30
  shot documents
  screen click Allow 5
  is "allowed, the agent sees the file" soon 20 chats_say lighthouse.txt
  latest 9.0.2; local p; p=$(server_pid); into "$HG update" >/dev/null
  is "an update" soon 120 moved "$p"
  tell '<<<[{"cmd":"cat ~/Documents/lighthouse.txt | tr a-z A-Z"},{"say":"read it"}]>>>' >/dev/null
  is "after it macOS doesn't ask again" soon 20 chats_say HELLO

  is "the settings have This Mac with the server" settings_end
  shot settings
  screen click Remove 5; screen wait "Remove the server from this Mac" 10 >/dev/null; shot remove
  screen click "Remove @ Cancel" 5
  is "Remove there: the app begins from the start" screen wait "Install on this Mac" 60
  isnt "the server is gone" into 'pgrep -x lunokod || ls ~/.local/bin/lunokod'
  is "the chats aren't" chats_say lighthouse.txt
}

part_server() {
  local p
  into "mkdir -p ~/.config/lunokod ~/Dev/demo ~/Dev/shop; echo '{\"relay\": \"ws://127.0.0.1:$RELAY\"}' > ~/.config/lunokod/config.json"
  into "curl -fsSL http://127.0.0.1:$RELAY/install | LUNOKOD_FROM=http://127.0.0.1:$RELAY sh -s -- --json" >/dev/null
  stand_in
  put_app
  is "the app connects by itself" screen wait "About all projects" 60 # nobody has talked yet: the projects are there, not folded
  need "the settings say the server works" settings_end || return
  shot works
  p=$(server_pid); screen click "Restart" 5
  is "Restart, nobody at work: at once" soon 40 moved "$p"
  is "and it works again" screen wait "The server works" 30

  tell '<<<[{"cmd":"sleep 100"},{"say":"woke up"}]>>>' >/dev/null
  p=$(server_pid); sleep 4; screen click "Restart" 5
  is "with an agent at work it asks, and says who" screen wait "At work now" 10
  shot asks
  screen click "Restart @ Cancel" 5; sleep 3; shot restarting
  is "then restarts within a minute" soon 80 moved "$p"
  is "and works again" screen wait "The server works" 30

  screen click "Save @ Log" 5
  is "the log is saved where one says" screen wait "lunokod-log" 15
  shot save; screen key cmd+shift+g; sleep 1; screen type "~/Dev"; sleep 1; screen key return; sleep 1; screen key return; sleep 3
  into 'cat ~/Dev/lunokod-log.txt' > "$SHOTS/server-log.txt"
  is "it has the server's words" grep -q "loaded . chats" "$SHOTS/server-log.txt"
  isnt "and no names, paths or commands" grep -E "demo|/Users|sleep 100|woke" "$SHOTS/server-log.txt"
  screen click "Open @ Log" 5
  is "Open shows it" soon 15 into 'pgrep -x Console'
  into 'pkill -x Console; open -a Lunokod'

  soon 70 eval '[ $(into "ps -o etime= -p $(server_pid)" | tr -d " :" | sed "s/^0*//") -gt 100 ]' # over a minute old, or it's "starting"
  p=$(server_pid); into "kill -STOP $p"
  is "hung: it says so" screen wait "The server doesn't answer" 30
  shot hangs; screen click "Restart @ The server doesn't answer" 5
  is "Restart ends it and starts another" soon 60 moved "$p"
  is "that works" screen wait "The server works" 30
  into 'launchctl bootout gui/$(id -u)/app.lunokod.server'
  is "stopped: it says so" screen wait "The server is stopped" 30
  shot stopped; screen click "Start @ The server is stopped" 5
  is "Start starts it" soon 30 eval '[ -n "$(server_pid)" ]'
  is "it works" screen wait "The server works" 30

  latest 9.0.2; screen key cmd+q
  is "Cmd-Q quits with the settings open" soon 10 into '! pgrep -qx Lunokod'
  app_quits; app_opens; screen wait "About all projects" 30 >/dev/null; settings_end
  is "a newer version is out" screen wait "9.0.2 is out" 30
  shot update; screen click "Update" 5
  is "Update puts it there, and the server goes over at once" soon 60 runs 9.0.2
  is "it says the version" screen wait "Version 9.0.2" 40

  kill $relay # no network; the app here goes to the server directly (docs/devices.md), so only the settings tell of it
  is "no connection: the settings say so, the server is alive" screen wait "connection to the internet" 90
  shot offline
  screen key esc; sleep 1
  into "mv ~/.local/bin/lunokod ~/good; printf '#!/bin/sh\n[ \"\$1\" = serve ] && exit 1\nexec ~/good \"\$@\"\n' > ~/.local/bin/lunokod; chmod +x ~/.local/bin/lunokod; kill -9 $(server_pid)"
  is "one that ends at its start: it says so" screen wait "The server doesn't start" 60
  shot fails
  into 'mv ~/good ~/.local/bin/lunokod'; screen click "Try again" 5
  is "mended, it starts" screen wait "The server works" 60

  relay_on; app_quits; into "open /Applications/Lunokod.app --args -relay ws://127.0.0.1:$RELAY -AppleLanguages '(ru)'" # to look at
  screen wait "Расход" 40 >/dev/null; screen click 927,170; screen wait "Агент и модель" 15 >/dev/null; screen drag 1999,560 1999,1500
  is "in Russian too" screen wait "Сервер работает" 15
  shot russian
  tell '<<<[{"cmd":"sleep 100"},{"say":"woke up"}]>>>' >/dev/null
  sleep 4; screen click "Перезапустить" 5
  is "the question in Russian" screen wait "Сейчас работают" 10
  shot russian-asks
}

part_other() {
  # Another computer: a server of its own on this Mac, on the same trial relay.
  local o=$W/other d
  mkdir -p "$o/state" "$o/projects" "$o/home/.local/bin"
  cp "$here/vm/claude.pl" "$o/home/.local/bin/claude" # not this Mac's agents, with their logins and limits
  echo "{\"relay\": \"ws://127.0.0.1:$RELAY\", \"projects_dir\": \"$o/projects\", \"mac_name\": \"Lighthouse\"}" > "$o/config.json"
  gzip -dc "$W/files/download/v9.0.2/lunokod-darwin-arm64.gz" > "$o/lunokod"; chmod +x "$o/lunokod"
  local alone=(env -i HOME="$o/home" PATH="$o/home/.local/bin:/usr/bin:/bin:/usr/sbin:/sbin" LUNOKOD_STATE="$o/state" LUNOKOD_CONFIG="$o/config.json" "$o/lunokod")
  there() { "${alone[@]}" "$@"; }
  "${alone[@]}" serve > "$o/log" 2>&1 & helpers="$helpers $!"
  put_app
  need "a new app offers to install the server" screen wait "Install on this Mac" 60 || return
  screen click "The agents are on another computer"
  is "the other way: a command and nine boxes" screen wait "Type the digits" 10
  shot other
  d=$(there pair --no-wait | grep -oE '[0-9]{3} [0-9]{3} [0-9]{3}' | head -1 | tr -d ' ')
  screen click 1513,1023; sleep 1; screen type "$d"; sleep 1; shot digits
  screen click "Connect" 5
  is "the digits connect it to the other computer, and it asks to work directly" screen wait "Work directly at home" 40
  shot directly
  screen click "Continue" 5; screen click "Allow" 10 # macOS's own question about the local network
  is "the other computer's agent is ready: it begins at once" screen wait "Usage" 40
  is "whose name is over the list" screen wait Lighthouse 15
  shot lighthouse
  isnt "nothing was put on this Mac" into 'ls ~/.local/bin/lunokod'
  screen click 927,170; screen wait "Agent and model" 15 >/dev/null; screen drag 1999,560 1999,1500
  is "This Mac in the settings: no server, Install" screen wait "No server here" 15
  shot only-a-screen; screen key esc; sleep 1
  local me; me=$(there devices | grep -oE '[0-9a-f]{16}' | head -1)
  is "taken off there" there devices revoke "$me"
  is "the app says so" screen wait "no longer connected" 30
  shot removed

  into "curl -fsSL http://127.0.0.1:$RELAY/install | LUNOKOD_FROM=http://127.0.0.1:$RELAY sh -s -- --json" >/dev/null
  phone_new
  is "a phone by digits: wrong ones are refused, right ones connect" phone Connecting/testDigits "LUNOKOD_DIGITS=$(digits)"
  is "it's in the list of devices" has_device iphone
  is "the phone shows the devices and a code for another" phone Connecting/testDevices
  answer_asks & local asks=$!
  is "taken off, the phone says so, and a new code brings it back" phone Connecting/testRemoved
  kill $asks 2>/dev/null
  is "once, not twice" eval '[ "$(devices | grep -c iphone)" = 1 ]'
}

answer_asks() { # what testRemoved asks of the computer (as tools/break-connection.sh)
  while sleep 0.3; do
    [ -e "$W/asks/ask-revoke" ] && { into "$HG devices revoke $(devices | awk '/iphone/' | grep -oE '[0-9a-f]{16}' | head -1)"; rm -f "$W/asks/ask-revoke"; }
    [ -e "$W/asks/ask-code" ] && { digits > "$W/asks/code.txt"; rm -f "$W/asks/ask-code"; }
  done >/dev/null 2>&1
}

old_pid() { into "launchctl list ai.semenov.hegemon 2>/dev/null | sed -n 's/.*\"PID\" = \([0-9]*\);/\1/p'"; }
was_hegemon() { # the old one installed, with a device, a chat and what LUNOKOD_VM_DATA has
  into "mkdir -p ~/.config/hegemon ~/.local/bin ~/Dev/demo ~/.hegemon/topics/one; echo '{\"relay\": \"ws://127.0.0.1:$RELAY\"}' > ~/.config/hegemon/config.json; echo kept > ~/.config/hegemon/other.key; echo kept > ~/.hegemon/topics/one/file"
  if [ -n "${LUNOKOD_VM_DATA:-}" ]; then tar -C "$LUNOKOD_VM_DATA" -cf - . | into "mkdir -p -m 700 $OLD && tar -C $OLD -xf -" || return 1; fi
  put "$W/old/hegemon" .local/bin && put "$here/vm/claude.pl" .local/bin && into 'mv ~/.local/bin/claude.pl ~/.local/bin/claude; ln -s hegemon ~/.local/bin/tower; ~/.local/bin/hegemon install' || return 1
  soon 60 into '~/.local/bin/hegemon devices' || return 1
  soon 60 old_tell || { echo "no first chat"; return 1; }
  soon 30 into "grep -rqs lighthouse $OLD/chats $OLD/tails" || { echo "no answer"; return 1; }
  sleep 8; into "cd $OLD && $(names) " > "$W/before"; into "shasum < $OLD/identity.json; ~/.local/bin/hegemon devices | wc -l" > "$W/before-keys"
  [ -s "$W/before" ]
}
old_tell() {
  local l; l=$(into '~/.local/bin/hegemon pair --no-wait' | grep -o 'hegemon://[^ ]*' | head -1)
  LUNOKOD_E2E_LINK=$l LUNOKOD_SEND_PROJECT=demo LUNOKOD_SEND_MODEL=none LUNOKOD_SEND_TEXT='<<<[{"say":"remember the lighthouse"}]>>>' "$W/client.test" -test.run 'TestSend$' -test.timeout 30s 2>&1 | grep -a '^CHAT'
}
names() { # not a .tail: its lines go into the .json as the chat is read
  echo "find chats tails tasks topics rooms files secrets images usage inbox.json devices.json -type f ! -name '.*' ! -name '*.tmp' ! -name '*.tail' 2>/dev/null | sort"; }
went_over() { # all that the new name promises
  is "it runs under the new name" soon 90 runs "$1"
  is "the old service is gone, its file too" into '! launchctl list ai.semenov.hegemon >/dev/null 2>&1 && ! ls ~/Library/LaunchAgents/ai.semenov.hegemon.plist 2>/dev/null'
  is "one server" eval '[ "$(into "pgrep -fl \"(lunokod|hegemon) serve\" | wc -l" | tr -d " ")" = 1 ]'
  is "the folders are the new ones, with links at the old" into "cd ~ && for p in .config/@ .@ Library/Logs/@.log 'Library/Application Support/@'; do o=\$(echo \"\$p\" | sed s/@/hegemon/) n=\$(echo \"\$p\" | sed s/@/lunokod/); [ -e \"\$n\" ] && [ ! -L \"\$n\" ] && [ -L \"\$o\" ] && [ \"\$o\" -ef \"\$n\" ] || { echo \"\$p\"; exit 1; }; done"
  is "what else lay there came along" into 'cat ~/.config/lunokod/other.key ~/.lunokod/topics/one/file ~/.config/hegemon/other.key'
  into "cd $STATE && $(names)" > "$W/after"
  is "every file of the chats and tasks is there ($(wc -l < "$W/before" | tr -d ' '))" eval '[ -z "$(comm -23 "$W/before" "$W/after")" ] || { comm -23 "$W/before" "$W/after"; false; }'
  into "shasum < $STATE/identity.json; $HG devices | wc -l" > "$W/after-keys"
  is "the keys and the devices are the same" cmp "$W/before-keys" "$W/after-keys"
  is "every chat is read" eval '[ "$(into "grep -ohE \"loaded [0-9]+ chats\" ~/Library/Logs/lunokod.log | tail -1")" = "loaded $(into "ls $STATE/chats/*.json" | wc -l | tr -d " ") chats" ]'
  is "the old commands answer" into '~/.local/bin/hegemon devices && ~/.local/bin/tower devices && [ "$(readlink ~/.local/bin/hegemon)" = lunokod ]'
  tell '<<<[{"cmd":"echo $HEGEMON_CHAT | wc -c; command -v hegemon lunokod"},{"say":"still burning"}]>>>' >/dev/null
  is "an agent answers in it" soon 20 chats_say "still burning"
  into "shasum < $STATE/identity.json; $HG devices | wc -l" > "$W/before-keys" # that message came from a new device
}

part_renamed() {
  need "a server from before the new name works" was_hegemon || return
  local p; p=$(old_pid)
  latest 9.0.3; into '~/.local/bin/hegemon update' >/dev/null
  is "a version that dies at its start is put in place" soon 60 eval "into '~/.local/bin/hegemon version' | grep -q 9.0.3"
  is "and the one before comes back, by its own name" soon 400 eval 'into "~/.local/bin/hegemon version" | grep -q 9.0.0 && [ -n "$(old_pid)" ] && into "~/.local/bin/hegemon devices"'
  latest 9.0.1
  need "it updates as it always did" into '~/.local/bin/hegemon update' || return
  soon 200 eval '[ -n "$(server_pid)" ]'
  went_over 9.0.1
  reboot
  is "after the Mac's restart it runs by itself" soon 60 runs 9.0.1
  latest 9.0.2; p=$(server_pid)
  is "the next update" into "$HG update"
  is "is gone over to" soon 200 moved "$p"
  went_over 9.0.2
  into 'setopt nonomatch; '"$HG"' uninstall --delete-chats; ls -d ~/.local/bin/{lunokod,hegemon,tower}* ~/Library/LaunchAgents/*{lunokod,hegemon}* ~/Library/Logs/{lunokod,hegemon}* ~/.config/{lunokod,hegemon} ~/Library/Application\ Support/{lunokod,hegemon} 2>/dev/null' > "$RUN/left"
  cat "$RUN/left" | sed 's/^/    left after removing: /'
}

part_cut() {
  need "a server from before the new name works" was_hegemon || return
  local app=
  if [ -d "${LUNOKOD_VM_OLD_APP:-/Applications/Hegemon.app}" ]; then # the app from before, if this Mac has one still
    app=1; put "${LUNOKOD_VM_OLD_APP:-/Applications/Hegemon.app}" /Applications; into "open /Applications/Hegemon.app --args -relay ws://127.0.0.1:$RELAY"
    is "the app from before connects" soon 60 into '~/.local/bin/hegemon devices | grep -qi mac'
    sleep 5; shot old-app; into 'osascript -e "quit app id \"ai.semenov.hegemon\""'; sleep 3
    into "shasum < $OLD/identity.json; ~/.local/bin/hegemon devices | wc -l" > "$W/before-keys"
  fi
  gzip -dc "$W/files/download/v9.0.1/lunokod-darwin-arm64.gz" > "$W/lunokod"; chmod +x "$W/lunokod"; put "$W/lunokod" new
  # As the Makefile does it.
  into 'cd ~/.local/bin && mv ~/new/lunokod lunokod && for n in hegemon tower; do ln -sfn lunokod .$n.link && mv -f .$n.link $n; done'
  is "it begins to go over" soon 300 into 'test -e ~/Library/LaunchAgents/app.lunokod.server.plist'
  into 'for i in $(seq 150); do pkill -9 -f "(lunokod|hegemon) serve"; sleep 0.$((RANDOM % 9 + 1)); done; true'
  ok "killed again and again while it goes over"
  went_over 9.0.1
  into "cat ~/Library/Logs/lunokod.log" | grep "the new name" | cut -c21-180 | sort | uniq -c
  [ -n "$app" ] || return
  put "$root/ios/build/mac/Build/Products/Debug-maccatalyst/Lunokod.app" /Applications
  app_opens; sleep 20; shot new-app
  into "shasum < $STATE/identity.json; $HG devices | wc -l" > "$W/after-keys"
  is "the new app is the same device, tied already" cmp "$W/before-keys" "$W/after-keys"
  is "it took over the folder of the one before" into 'cd ~/Library/Application\ Support && [ -L ai.semenov.hegemon ] && [ -d app.lunokod/keys ]'
  into "$HG devices" | sed 's/^/    /'
}

part_site() {
  into 'curl -fsSL https://lunokod.semenov.ai/install | sh' > "$RUN/installed" 2>&1
  need "the command from the site installs what's out" into "$HG devices" || { cat "$RUN/installed"; return; }
  echo "    $(into "$HG version")"
  is "reachable through the real relay" eval 'soon 20 call GET /api/version | grep -q "CALL 200"'
  is "a new agent is found" stand_in
  tell '<<<[{"say":"remember the lighthouse"}]>>>' >/dev/null
  is "an agent answers" soon 20 chats_say lighthouse
  local p; p=$(server_pid) # none: what's out was still Hegemon inside
  into "curl -fsSL http://127.0.0.1:$RELAY/install | LUNOKOD_FROM=http://127.0.0.1:$RELAY sh" > "$RUN/installed" 2>&1
  is "this folder's version goes over it" soon 120 moved "$p"
  is "and runs" soon 90 runs 9.0.1
  isnt "nothing of the old service is left" into 'launchctl list ai.semenov.hegemon || ls ~/Library/LaunchAgents/ai.semenov.hegemon.plist'
  is "with the chat, still reachable" eval 'chats_say lighthouse && soon 20 call GET /api/version | grep -q "CALL 200"'
  is "removed with the chats" into "$HG uninstall --delete-chats"
}
