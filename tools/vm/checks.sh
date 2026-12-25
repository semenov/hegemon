# What's tried in the virtual Mac (tools/vm.sh test [part ...]; docs/vm.md). Each part gets a new machine:
#   terminal  the one command in Terminal: the email, the QR code read from its screen by "a phone" (this folder's simulator); the server
#             killed and the Mac restarted; an update, one that's bad and is taken back; removing, with the chats kept and without
#   app       the Mac app from nothing: "On this Mac", the email, the agents (the real Claude Code installed, its sign-in begun); macOS's question about Documents, and that an update
#             doesn't bring it back; the app quit and opened; "This Mac" in the settings, Remove
#   server    "This Mac" in the settings with real clicks: Restart, also with an agent at work; the server hung, stopped, failing, with no
#             network; another folder for new projects; the log; an update
#   other     the Mac app as a screen for another computer (a server on this Mac), by digits; then a phone to the virtual Mac by digits,
#             the devices, one taken off and connected again
#   site      what's out now, from hegemon.semenov.ai through the real relay, with keys of its own and no email; then this folder's over it
PARTS="terminal app server other site"
HG='~/.local/bin/hegemon'
STATE='~/Library/Application\ Support/hegemon'
SHOTS=${HEGEMON_VM_SHOTS:-$V/shots}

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

server_pid() { into "launchctl list ai.semenov.hegemon 2>/dev/null | sed -n 's/.*\"PID\" = \([0-9]*\);/\1/p'"; }
runs() { # [version]: the service is at work and answers
  local p; p=$(server_pid); [ -n "$p" ] || { echo "no service"; return 1; }
  into "$HG devices >/dev/null && $HG version" | grep -q "hegemon ${1:-[0-9]}" || { echo "$(into "$HG version")"; return 1; }
}
moved() { local p; p=$(server_pid); [ -n "$p" ] && [ "$p" != "$1" ]; } # another process than this one
link() { into "$HG pair --no-wait" | grep -o 'hegemon://[^ ]*' | head -1; }
digits() { into "$HG pair --no-wait" | grep -oE '[0-9]{3} [0-9]{3} [0-9]{3}' | head -1 | tr -d ' '; }
devices() { into "$HG devices"; }
has_device() { devices | grep -q "$1"; }

# As a phone would, through the relay: a call, or a message for a new chat of the project demo.
call() { TOWER_E2E_LINK=$(link) TOWER_SEND_CALL="$*" "$W/client.test" -test.run 'TestSend$' -test.timeout 30s 2>&1 | grep -a '^CALL'; }
tell() {
  into 'mkdir -p ~/Dev/demo'
  TOWER_E2E_LINK=$(link) TOWER_SEND_PROJECT=demo TOWER_SEND_MODEL=none TOWER_SEND_TEXT=$1 "$W/client.test" -test.run 'TestSend$' -test.timeout 30s 2>&1 | grep -a '^CHAT'
}
chats_say() { into "grep -rqs '$1' $STATE/chats $STATE/tails $STATE/pages"; }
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

app_opens() { into "open /Applications/Hegemon.app --args -relay ws://127.0.0.1:$RELAY -installFrom http://127.0.0.1:$RELAY"; }
app_quits() { into 'osascript -e "quit app \"Hegemon\""' ; soon 10 into '! pgrep -qx Hegemon'; }
past_agents() { # <Later|Done>: the button is under the agents, Done once one is ready; a wheel can't be turned there
  screen drag 2604,600 2604,1500; screen click "$1" 8
}
settings_end() { screen click 927,170; screen wait "Answer language" 15 && screen drag 1952,560 1952,1500 && screen wait "The server works" 10; }

phone() { # <test> [VAR=value ...]: one of the UI tests on this folder's simulator
  local name=$1 v; shift
  local e=(TEST_RUNNER_TOWER_RELAY=ws://127.0.0.1:$RELAY "TEST_RUNNER_TOWER_SHOTS=$W/asks")
  for v in "$@"; do e+=("TEST_RUNNER_$v"); done
  mkdir -p "$W/asks"
  env "${e[@]}" xcodebuild test-without-building -project "$root/ios/Hegemon.xcodeproj" -scheme Hegemon -destination "platform=iOS Simulator,id=$SIM" \
    -derivedDataPath "$root/ios/build/sim" -only-testing:HegemonUITests/$name > "$W/phone.log" 2>&1
  local r=$?
  cp "$W"/asks/*.png "$SHOTS" 2>/dev/null
  [ $r = 0 ] || { grep -E "error: -|failed" "$W/phone.log" | head -3; return 1; }
}
phone_new() { xcrun simctl uninstall "$SIM" ai.semenov.hegemon; }

builds() { # what's needed from outside: there's no Xcode there
  local pids= p
  mkdir -p "$W"
  (cd "$root/backend" && go test -c -o "$W/client.test" .) & pids="$pids $!"
  (cd "$root/ios" && xcodegen generate) >/dev/null || die "xcodegen makes no project" # each time: main may have brought files
  if [[ " $* " =~ " app " || " $* " =~ " server " || " $* " =~ " other " ]]; then
    (cd "$root/ios" && xcodebuild -scheme Hegemon -configuration Debug -destination 'platform=macOS,variant=Mac Catalyst' -derivedDataPath build/mac -allowProvisioningUpdates build) \
      > "$W/build-mac.log" 2>&1 & pids="$pids $!"
  fi
  if [[ " $* " =~ " terminal " || " $* " =~ " other " ]]; then
    SIM=$("$root/tools/sim.sh")
    (cd "$root/ios" && xcodebuild build-for-testing -scheme Hegemon -configuration Debug -destination "platform=iOS Simulator,id=$SIM" -derivedDataPath build/sim) \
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
    [ $wrong = 0 ] || into "cat ~/Library/Logs/hegemon.log" > "$SHOTS/$part.log" 2>/dev/null
    echo "$part: $good went well, $wrong didn't"
  done
  echo "pictures of its screen: $SHOTS"
  [ $all = 0 ]
}

part_terminal() {
  isnt "nothing of ours is there" into "ls -d ~/.local/bin/hegemon ~/Library/LaunchAgents/ai.semenov.hegemon.plist $STATE"
  into "mkdir -p ~/.config/hegemon; echo '{\"relay\": \"ws://127.0.0.1:$RELAY\"}' > ~/.config/hegemon/config.json; open -a Terminal"
  screen wait "admin@" 30 >/dev/null
  screen type "curl -fsSL http://127.0.0.1:$RELAY/install | HEGEMON_FROM=http://127.0.0.1:$RELAY sh
"
  need "the one command in Terminal installs it and asks for the email" screen wait "Your email" 60 || return
  shot installed
  screen type "boris@example.com
"
  is "the letter's page lets the computer in" letter
  is "then it shows a QR code that can be read whole" soon 15 screen qr
  shot qr
  local l; l=$(screen qr 2>/dev/null) || l=$(link)
  phone_new
  is "a phone is connected by that code" phone FromOutside/testFirst "TOWER_LINK=$l"
  is "and it's in the list of devices" has_device iphone

  is "the service runs, of version 9.0.1" runs 9.0.1
  local p; p=$(server_pid); into "kill -9 $p"
  is "killed, it's started again" soon 30 moved "$p"
  is "a new agent is found" stand_in
  tell '<<<[{"say":"remember the lighthouse"}]>>>' >/dev/null
  is "an agent answers" soon 20 chats_say lighthouse
  sleep 2; reboot
  is "after the Mac's restart it runs by itself" soon 60 runs 9.0.1
  is "with the chat and the phone" eval 'chats_say lighthouse && has_device iphone'

  latest 9.0.2; p=$(server_pid)
  is "hegemon update takes the newer version" into "$HG update"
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
  isnt "no service and no program is left" into 'pgrep -x hegemon || ls ~/.local/bin/hegemon ~/Library/LaunchAgents/ai.semenov.hegemon.plist'
  is "the chats are" chats_say lighthouse
  latest 9.0.2
  is "installed again, as the app does it" eval "into 'curl -fsSL http://127.0.0.1:$RELAY/install | HEGEMON_FROM=http://127.0.0.1:$RELAY sh -s -- --json' | grep '\"done\":\"9.0.2\"'"
  is "with the chat, the phone and the email" eval 'chats_say lighthouse && has_device iphone && into "grep -q boris@example.com '"$STATE"'/account.json"'
  is "removing it with the chats" into "$HG uninstall --delete-chats"
  into 'pgrep -x hegemon; ls -d ~/.local/bin/hegemon ~/.local/bin/hegemon.old ~/Library/LaunchAgents/ai.semenov.hegemon.plist ~/Library/Logs/hegemon.log ~/Library/Logs/hegemon.log.1 ~/.config/hegemon '"$STATE"' 2>/dev/null' > "$RUN/left"
  is "leaves nothing: $(tr '\n' ' ' < "$RUN/left")" test ! -s "$RUN/left"
  is "and the relay has forgotten the computer" eval "! grep -q boris@example.com '$W/data/accounts.json'"
}

put_app() {
  put "$root/ios/build/mac/Build/Products/Debug-maccatalyst/Hegemon.app" /Applications
  into "mkdir -p ~/.config/hegemon; echo '{\"relay\": \"ws://127.0.0.1:$RELAY\"}' > ~/.config/hegemon/config.json"
  app_opens
}

part_app() {
  put_app
  need "a new app asks where the agents will work" screen wait "Where will the agents work" 60 || return
  shot first
  screen click Install 5
  need "Install puts the server on this Mac and connects to it" screen wait "The computer's email" 60 || return
  screen click "you@example.com"; screen type "vera@example.com"; screen click "Send the letter"
  is "the letter's page lets the computer in" letter
  into 'open -a Hegemon'
  is "the app says so" screen click Next 20
  is "the agents' page, with a word about git" screen wait "no git on this Mac" 20
  shot agents
  # The real Claude Code by its own installer, and its own sign-in as far as its page: nobody signs in.
  screen click "Claude Code, Anthropic" 5
  is "Claude is installed from the page and its sign-in begins" screen wait "Signing in to Claude" 180
  is "the browser opens on the agent's own page" soon 60 into 'pgrep -x Safari'
  sleep 5; shot signin-page
  into 'pkill -x Safari; open -a Hegemon'
  is "the app waits, and can be told to stop" screen click Cancel 20
  is "back to the subscriptions" screen wait "left to sign in" 20
  shot signin-off
  past_agents Later
  is "then the list" screen wait "No chats yet" 15
  shot list
  is "the app is in the list of devices" has_device mac
  app_quits; sleep 15
  is "the app quit, the server runs on" runs 9.0.1
  app_opens
  is "opened again, it's connected at once" screen wait "No chats yet" 30

  is "a new agent is found" stand_in
  into 'echo hello > ~/Documents/lighthouse.txt'
  tell '<<<[{"cmd":"ls ~/Documents"},{"say":"that is all"}]>>>' >/dev/null
  is "an agent in Documents: macOS asks, in hegemon's name" screen wait "would like to access" 30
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
  screen click "Remove" 5
  is "Remove there: the app begins from the start" screen wait "Where will the agents work" 60
  isnt "the server is gone" into 'pgrep -x hegemon || ls ~/.local/bin/hegemon'
  is "the chats aren't" chats_say lighthouse.txt
}

part_server() {
  local p
  into "mkdir -p ~/.config/hegemon ~/Dev/demo ~/Dev/shop ~/Projects/old; echo '{\"relay\": \"ws://127.0.0.1:$RELAY\"}' > ~/.config/hegemon/config.json"
  into "curl -fsSL http://127.0.0.1:$RELAY/install | HEGEMON_FROM=http://127.0.0.1:$RELAY sh -s -- --json" >/dev/null
  stand_in
  put_app
  is "the app connects by itself" screen wait "Planning" 60 # nobody has talked yet: the projects are there, not folded into "All projects"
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

  screen click "Change" 5; sleep 2
  screen key cmd+shift+g; sleep 1; screen type "~/Projects"; sleep 1; screen key return; sleep 1; shot folder; screen key return
  is "another folder: it says what becomes of the projects" screen wait "New projects in" 15
  shot folder-asks
  is "and nothing has changed yet" eval "into '$HG folder' | grep -qx '~/Dev'"
  screen click "Change @ Cancel" 5
  is "changed" screen wait "Go to ~/Projects" 15
  into "$HG projects" > "$RUN/projects"
  is "all the projects are on the list" eval 'grep -q "demo (~/Dev/demo)" "$RUN/projects" && grep -q "^- shop" "$RUN/projects" && grep -q "^- old" "$RUN/projects"'
  screen click "Change" 5; sleep 2
  screen key cmd+shift+g; sleep 1; screen type "~/Documents"; sleep 1; screen key return; sleep 1; screen key return
  is "Documents are refused, with why" screen wait "That folder won't do" 15
  shot folder-refused; screen key space; sleep 1

  screen click "Save @ Log" 5
  is "the log is saved where one says" screen wait "hegemon-log" 15
  shot save; screen key cmd+shift+g; sleep 1; screen type "~/Projects"; sleep 1; screen key return; sleep 1; screen key return; sleep 3
  into 'cat ~/Projects/hegemon-log.txt' > "$SHOTS/server-log.txt"
  is "it has the server's words" grep -q "loaded . chats" "$SHOTS/server-log.txt"
  isnt "and no names, paths or commands" grep -E "demo|/Users|sleep 100|woke" "$SHOTS/server-log.txt"
  screen click "Open @ Log" 5
  is "Open shows it" soon 15 into 'pgrep -x Console'
  into 'pkill -x Console; open -a Hegemon'

  soon 70 eval '[ $(into "ps -o etime= -p $(server_pid)" | tr -d " :" | sed "s/^0*//") -gt 100 ]' # over a minute old, or it's "starting"
  p=$(server_pid); into "kill -STOP $p"
  is "hung: it says so" screen wait "The server doesn't answer" 30
  shot hangs; screen click "Restart @ The server doesn't answer" 5
  is "Restart ends it and starts another" soon 60 moved "$p"
  is "that works" screen wait "The server works" 30
  into 'launchctl bootout gui/$(id -u)/ai.semenov.hegemon'
  is "stopped: it says so" screen wait "The server is stopped" 30
  shot stopped; screen click "Start @ The server is stopped" 5
  is "Start starts it" soon 30 eval '[ -n "$(server_pid)" ]'
  is "it works" screen wait "The server works" 30

  latest 9.0.2; screen key cmd+q
  is "Cmd-Q quits with the settings open" soon 10 into '! pgrep -qx Hegemon'
  app_quits; app_opens; screen wait "All projects" 30 >/dev/null; settings_end
  is "a newer version is out" screen wait "9.0.2 is out" 30
  shot update; screen click "Update" 5
  is "Update puts it there, and the server goes over at once" soon 60 runs 9.0.2
  is "it says the version" screen wait "Version 9.0.2" 40

  screen key esc; sleep 1
  kill $relay # no network
  is "no connection: the list shows this Mac's server is alive" screen wait "connection to the internet" 90
  shot offline
  into "mv ~/.local/bin/hegemon ~/good; printf '#!/bin/sh\n[ \"\$1\" = serve ] && exit 1\nexec ~/good \"\$@\"\n' > ~/.local/bin/hegemon; chmod +x ~/.local/bin/hegemon; kill -9 $(server_pid)"
  is "one that ends at its start: it says so" screen wait "The server doesn't start" 60
  shot fails
  into 'mv ~/good ~/.local/bin/hegemon'; screen click "Try again" 5
  is "mended, it starts" screen wait "The server works" 60

  relay_on; app_quits; into "open /Applications/Hegemon.app --args -relay ws://127.0.0.1:$RELAY -AppleLanguages '(ru)'" # to look at
  screen wait "Все проекты" 40 >/dev/null; screen click 927,170; screen wait "Язык ответов" 15 >/dev/null; screen drag 1952,560 1952,1500
  is "in Russian too" screen wait "Сервер работает" 15
  shot russian
}

part_other() {
  # Another computer: a server of its own on this Mac, on the same trial relay.
  local o=$W/other d
  mkdir -p "$o/state" "$o/projects" "$o/home/.local/bin"
  cp "$here/vm/claude.pl" "$o/home/.local/bin/claude" # not this Mac's agents, with their logins and limits
  echo "{\"relay\": \"ws://127.0.0.1:$RELAY\", \"projects_dir\": \"$o/projects\", \"mac_name\": \"Lighthouse\"}" > "$o/config.json"
  gzip -dc "$W/files/download/v9.0.2/hegemon-darwin-arm64.gz" > "$o/hegemon"; chmod +x "$o/hegemon"
  local alone=(env -i HOME="$o/home" PATH="$o/home/.local/bin:/usr/bin:/bin:/usr/sbin:/sbin" TOWER_STATE="$o/state" TOWER_CONFIG="$o/config.json" "$o/hegemon")
  there() { "${alone[@]}" "$@"; }
  "${alone[@]}" serve > "$o/log" 2>&1 & helpers="$helpers $!"
  put_app
  need "a new app asks where the agents will work" screen wait "Where will the agents work" 60 || return
  screen click "Show how to connect"
  is "the other card: a command and nine boxes" screen wait "Type the digits" 10
  shot other
  d=$(there pair --no-wait | grep -oE '[0-9]{3} [0-9]{3} [0-9]{3}' | head -1 | tr -d ' ')
  screen click 1513,1101; sleep 1; screen type "$d"; sleep 1; shot digits
  screen click "Connect" 5
  is "the digits connect it to the other computer" screen wait "Agents" 30
  past_agents Done
  is "whose name is over the list" screen wait Lighthouse 15
  shot lighthouse
  isnt "nothing was put on this Mac" into 'ls ~/.local/bin/hegemon'
  screen click 927,170; screen wait "Answer language" 15 >/dev/null; screen drag 1952,560 1952,1500
  is "This Mac in the settings: no server, Install" screen wait "No server here" 15
  shot only-a-screen; screen key esc; sleep 1
  local me; me=$(there devices | grep -oE '[0-9a-f]{16}' | head -1)
  is "taken off there" there devices revoke "$me"
  is "the app says so" screen wait "no longer connected" 30
  shot removed

  into "curl -fsSL http://127.0.0.1:$RELAY/install | HEGEMON_FROM=http://127.0.0.1:$RELAY sh -s -- --json" >/dev/null
  phone_new
  is "a phone by digits: wrong ones are refused, right ones connect" phone Connecting/testDigits "TOWER_DIGITS=$(digits)"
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

part_site() {
  into 'curl -fsSL https://hegemon.semenov.ai/install | sh' > "$RUN/installed" 2>&1
  need "the command from the site installs what's out" runs || { cat "$RUN/installed"; return; }
  echo "    $(into "$HG version")"
  is "reachable through the real relay" eval 'soon 20 call GET /api/version | grep -q "CALL 200"'
  is "a new agent is found" stand_in
  tell '<<<[{"say":"remember the lighthouse"}]>>>' >/dev/null
  is "an agent answers" soon 20 chats_say lighthouse
  local p; p=$(server_pid)
  into "curl -fsSL http://127.0.0.1:$RELAY/install | HEGEMON_FROM=http://127.0.0.1:$RELAY sh" > "$RUN/installed" 2>&1
  is "this folder's version goes over it" soon 120 moved "$p"
  is "and runs" soon 20 runs 9.0.1
  is "with the chat, still reachable" eval 'chats_say lighthouse && soon 20 call GET /api/version | grep -q "CALL 200"'
  is "removed with the chats" into "$HG uninstall --delete-chats"
}
