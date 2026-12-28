#!/bin/sh
# Prints the id of the simulator to use here, started: tools/sim.sh, or tools/sim.sh ipad. In the project's folder it's the "iPhone 17"
# (and an "iPad Pro 13-inch (M4)"), in a copy of it (HEGEMON_COPY is its number, backend/copies.go) one of its own, made the first time.
# These stay for the next task: make no others, each takes 3 to 5 GB. Those of copies that are gone are deleted here.
kind=${1:-iphone}
case $kind in
  iphone) name="iPhone 17" of="" type=iPhone-17 ;;
  ipad) name="iPad Pro 13-inch (M4)" of=" iPad" type=iPad-Pro-13-inch-M4-8GB ;;
  *) sed -n 2,4p "$0" >&2; exit 2 ;;
esac
[ -n "$HEGEMON_COPY" ] && name="Hegemon copy $HEGEMON_COPY$of"
copies=$HOME/.hegemon/copies
[ -d "$copies" ] && xcrun simctl list devices | sed -nE 's/^ *Hegemon copy ([0-9]+)( iPad)? \(([0-9A-F-]{36})\).*/\1 \3/p' | while read -r n id; do
  [ -d "$copies/hegemon-$n" ] || [ "$n" = "$HEGEMON_COPY" ] || { echo "deleting the simulator of copy $n, which is gone" >&2; xcrun simctl delete "$id"; }
done
id=$(xcrun simctl list devices available | awk -v n="$name (" '{ sub(/^ +/, "") } index($0, n) == 1 { r = substr($0, length(n) + 1); if (r ~ /^[0-9A-F-]+\)/) { sub(/\).*/, "", r); print r; exit } }')
if [ -z "$id" ]; then
  runtime=$(xcrun simctl list runtimes available | sed -n 's/^iOS.* - \(com\.apple[^ ]*\).*/\1/p' | tail -1)
  id=$(xcrun simctl create "$name" "com.apple.CoreSimulator.SimDeviceType.$type" "$runtime") || exit 1
fi
xcrun simctl bootstatus "$id" -b >/dev/null || exit 1
echo "$id"
