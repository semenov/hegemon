#!/bin/sh
# Walks the app on the simulator by commands, without a build for each step (ios/LunokodUITests/Drive.swift has the words).
#   tools/drive.sh start <dir> <folder with *.xctestrun> <simulator> &   once; ends by itself after 15 minutes of quiet
#   tools/drive.sh <dir> <<< "tap list.settings
#   shot settings"                                                        runs the lines, pictures go to <dir>/<name>.png
if [ "$1" = start ]; then
  mkdir -p "$2"; rm -f "$2/do" "$2/done"
  TEST_RUNNER_LUNOKOD_DRIVE=$2 exec xcodebuild test-without-building -xctestrun "$(ls "$3"/*.xctestrun | head -1)" -destination "id=$4" -only-testing:LunokodUITests/Drive/testDrive > "$2/drive.log" 2>&1
fi
rm -f "$1/done"; cat > "$1/do.part"; mv "$1/do.part" "$1/do"
i=0; while [ ! -e "$1/done" ]; do i=$((i + 1)); [ $i -gt 1500 ] && { echo "no answer"; exit 1; }; sleep 0.2; done
cat "$1/done"
