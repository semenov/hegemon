#!/bin/sh
# run.sh <serial> <timeout s> <extras...>
ADB=~/Library/Android/sdk/platform-tools/adb; S=$1; T=$2; shift 2
$ADB -s $S logcat -c; $ADB -s $S shell am force-stop probe.androidplan; $ADB -s $S shell am start -W -n probe.androidplan/probe.Main "$@" | grep TotalTime
i=0; while [ $i -lt $T ]; do $ADB -s $S logcat -d -s PROBE:I AndroidRuntime:E | grep -qE "PROBE.*: done|FATAL" && break; sleep 1; i=$((i+1)); done
$ADB -s $S logcat -d -s PROBE:I AndroidRuntime:E | grep -E "PROBE|Runtime" | cut -c32- | head -60
