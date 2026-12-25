#!/bin/sh
# Prints the id of the simulator to use here: the "iPhone 17" in the project's folder, in a copy of it
# (HEGEMON_COPY is its number, backend/copies.go) one of its own, made the first time and started.
name="iPhone 17"
[ -n "$HEGEMON_COPY" ] && name="Hegemon copy $HEGEMON_COPY"
id=$(xcrun simctl list devices available | sed -n "s/^ *$name (\([0-9A-F-]*\)).*/\1/p" | head -1)
if [ -z "$id" ]; then
  runtime=$(xcrun simctl list runtimes available | sed -n 's/^iOS.* - \(com\.apple[^ ]*\).*/\1/p' | tail -1)
  id=$(xcrun simctl create "$name" com.apple.CoreSimulator.SimDeviceType.iPhone-17 "$runtime") || exit 1
fi
xcrun simctl bootstatus "$id" -b >/dev/null || exit 1
echo "$id"
