#!/bin/sh
# Prints the id of the simulator to use here, started: tools/sim.sh, or tools/sim.sh ipad, or tools/sim.sh duo. In the project's folder it's the "iPhone 17"
# (an "iPad Pro 13-inch (M4)", an "iPhone Duo"), in a copy of it (HEGEMON_COPY is its number, backend/copies.go) one of its own, made the first time.
# These stay for the next task, for some hours (backend/copy_devices.go): make no others, each takes 3 to 5 GB. Those of copies that are gone
# are deleted here.
# A copy's is shut down once nobody has used it for five minutes, or for 20 s to a minute while something waits for memory (tools/sim-idle.py).
# Its apps and data stay, and this script starts it again in seconds: so build first, and run it anew before each piece of work, not once for all.
# Three at most are on together, Android's emulators too: the next waits here.
kind=${1:-iphone}
case $kind in
  iphone) name="iPhone 17" of="" type=iPhone-17 ;;
  ipad) name="iPad Pro 13-inch (M4)" of=" iPad" type=iPad-Pro-13-inch-M4-8GB ;;
  duo) name="iPhone Duo" of=" Duo" type=iPhone-Duo ;; # it folds (docs/duo.md), from iOS 27.1
  *) sed -n 2,7p "$0" >&2; exit 2 ;;
esac
here=$(cd "$(dirname "$0")" && pwd)
[ -n "$HEGEMON_COPY" ] && name="Hegemon copy $HEGEMON_COPY$of"
copies=$HOME/.hegemon/copies
[ -d "$copies" ] && xcrun simctl list devices | sed -nE 's/^ *Hegemon copy ([0-9]+)( iPad| Duo)? \(([0-9A-F-]{36})\).*/\1 \3/p' | while read -r n id; do
  [ -d "$copies/hegemon-$n" ] || [ "$n" = "$HEGEMON_COPY" ] || { echo "deleting the simulator of copy $n, which is gone" >&2; xcrun simctl delete "$id"; }
done
find_id() { xcrun simctl list devices "$1" | awk -v n="$name (" '{ sub(/^ +/, "") } index($0, n) == 1 { r = substr($0, length(n) + 1); if (r ~ /^[0-9A-F-]+\)/) { sub(/\).*/, "", r); print r; exit } }'; }
id=$(find_id available)
if [ -z "$id" ]; then
  runtime=$(xcrun simctl list runtimes available | sed -n 's/^iOS.* - \(com\.apple[^ ]*\).*/\1/p' | tail -1)
  id=$(xcrun simctl create "$name" "com.apple.CoreSimulator.SimDeviceType.$type" "$runtime") || exit 1
fi
if [ -n "$HEGEMON_COPY" ]; then
  mkdir -p "$HOME/.hegemon/sims" && touch "$HOME/.hegemon/sims/$id" # it's wanted now
  # Of its own, for all the copies' simulators, whoever started them, with nothing of this session's or this folder's about it: it outlives both.
  # Nothing of it may keep our output open: $(tools/sim.sh) would wait for its end.
  (cd /; exec </dev/null >/dev/null 2>&1; env -i HOME="$HOME" PATH="$PATH" ${SIM_ONLY:+SIM_ONLY="$SIM_ONLY"} nohup python3 -c "$(cat "$here/sim-idle.py")" watch &)
fi
# It takes gigabytes: in an agent's session it waits for room like a build (backend/load.go), a minute or many, so with a long timeout.
if [ -z "$(find_id booted)" ] && [ -n "$HEGEMON_CHAT" ] && [ -z "$HEGEMON_HEAVY" ] && hegemon load >/dev/null 2>&1; then
  if [ -n "$HEGEMON_COPY" ]; then
    trap 'rm -f "$HOME/.hegemon/sims/start-$$"' EXIT
    python3 "$here/sim-idle.py" slot $$ "$id" "$HEGEMON_COPY"
  fi
  hegemon heavy --memory 4G --disk 3G -- xcrun simctl bootstatus "$id" -b >/dev/null || exit 1
else
  xcrun simctl bootstatus "$id" -b >/dev/null || exit 1
fi
[ -n "$HEGEMON_COPY" ] && touch "$HOME/.hegemon/sims/$id"
echo "$id"
