#!/bin/zsh
# The Android app, android/ (docs/android.md, Building and checking). Everything goes through here: it knows where the SDK, Java and Gradle's
# cache are, waits for room on the computer, and gives each copy of the project an emulator of its own.
#   tools/android.sh build [release]     the app; prints where the APK is
#   tools/android.sh test                the words of both apps, then the tests that need no emulator; the window for Linux too
#   tools/android.sh emulator [29]       starts this copy's emulator (Android 16, or 29: Android 10, the oldest we take) and prints its serial
#   tools/android.sh run [29]            builds, installs and opens the app there
#   tools/android.sh shot <file.png>     a picture of its screen
#   tools/android.sh stop                shuts it down; by itself it goes after five minutes in which nobody called this script
#                                        for it, 20 s to a minute while something waits for memory (tools/sim-idle.py): build first, then "emulator"
#   tools/android.sh adb ... | gradle ...   either of them, set up
here=${0:A:h} root=${0:A:h:h}
export ANDROID_HOME=$HOME/Library/Android/sdk JAVA_HOME=/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home
# One for all the copies, and not the ~/.gradle of other projects. Gradle throws out by itself what nobody used for a month.
export GRADLE_USER_HOME=$HOME/Library/Caches/lunokod-gradle
# Our emulators lie apart from the user's and other projects' (~/.android/avd), so that none of theirs can be hit.
top=$HOME/.lunokod; [[ -d $HOME/.hegemon && ! -L $HOME/.hegemon ]] && top=$HOME/.hegemon # until the server has moved it (docs/renaming.md)
ours=$top/android project=${$(git -C $here rev-parse --path-format=absolute --git-common-dir):h:t}
export ANDROID_AVD_HOME=$ours/avd
n=${LUNOKOD_COPY:-0}
port=$((5600 + 2 * n)) serial=emulator-$((5600 + 2 * n))
adb=$ANDROID_HOME/platform-tools/adb
# A real phone instead, for "adb" and "shot" only: docs/android-cases.md, On a real phone
[[ -n $ANDROID_PHONE ]] && serial=$ANDROID_PHONE

# In an agent's session what is heavy waits for room (backend/load.go).
in_line() { [[ -n $LUNOKOD_CHAT && -z $LUNOKOD_HEAVY ]] && lunokod load >/dev/null 2>&1; }
gradle() {
  local need=2G; [[ "$*" = *(R|r)elease* || "$*" = *(M|m)easure* ]] && need=3.4G # measured: docs/testing.md, What heavy commands take
  local wait=(); in_line && wait=(lunokod heavy --memory $need --disk 3G --)
  $wait $root/android/gradlew -p $root/android --console=plain "$@"
}
build() { # debug or release
  gradle :app:assemble${(C)1} || return 1
  echo $root/android/app/build/outputs/apk/$1/app-$1.apk
}
running() { pgrep -f "qemu-system.* -port $port( |\$)"; }
on() { $adb -s $serial emu avd name 2>/dev/null | head -1 | tr -d '\r'; }
stop() {
  running >/dev/null || return 0
  $adb -s $serial emu kill >/dev/null 2>&1
  for i in {1..40}; do running >/dev/null || return 0; sleep 0.5; done
  running | xargs kill
}
emulator() { # an API level
  local image=google_apis
  [[ $1 = 36 ]] && image=google_apis_ps16k
  image="system-images;android-$1;$image;arm64-v8a"
  # vendor.img is the last to be unpacked: sdkmanager once stopped before it and called it a success
  [ -f $ANDROID_HOME/${image//;//}/vendor.img ] || { echo "Android $1 isn't here, or not whole: \$ANDROID_HOME/cmdline-tools/latest/bin/sdkmanager '$image'" >&2; return 1; }
  mkdir -p $ANDROID_AVD_HOME && touch $ours/$serial
  # Those of copies that are gone
  local old; for old in $ANDROID_AVD_HOME/{lunokod,hegemon}-*.ini(N); do
    old=${old:t:r}; local c=${${old#*-}%-*}
    [[ $c = 0 || $c = $n || -d $top/copies/$project-$c ]] || pgrep -f "qemu-system.* -avd $old " >/dev/null || { echo "deleting $old, its copy is gone" >&2; rm -rf $ANDROID_AVD_HOME/$old.avd $ANDROID_AVD_HOME/$old.ini; }
  done
  local avd=lunokod-$n-$1 before=hegemon-$n-$1
  if [[ -f $ANDROID_AVD_HOME/$before.ini && ! -f $ANDROID_AVD_HOME/$avd.ini ]]; then avd=$before; fi # made under the old name: it stays till its copy goes
  if running >/dev/null && [[ $(on) != $avd ]]; then stop || return 1; fi # one at a time, each takes gigabytes
  if ! running >/dev/null; then
    [ -f $ANDROID_AVD_HOME/$avd.ini ] || echo no | $ANDROID_HOME/cmdline-tools/latest/bin/avdmanager create avd --force -n $avd -k $image -d pixel_6 >/dev/null || return 1
    local make=(); in_line && make=(lunokod make --memory 4G --disk 5G --)
    if [[ $n != 0 ]] && in_line; then # three at most together, simulators too
      trap 'rm -f $top/sims/start-$$' EXIT
      python3 $here/sim-idle.py slot $$ $serial $n
    fi
    # Without a window, a snapshot (as large as its memory) or sound. It has nothing of our output: whoever asks for the serial would wait for its end.
    nohup $make $ANDROID_HOME/emulator/emulator -avd $avd -port $port -no-window -no-audio -no-boot-anim -no-snapshot -memory 2048 -gpu host </dev/null >$ours/$avd.log 2>&1 &!
    local maker=$!
    until running >/dev/null; do kill -0 $maker 2>/dev/null || { cat $ours/$avd.log >&2; return 1; }; sleep 1; done # it may wait for room
  fi
  local i; for i in {1..240}; do
    touch $ours/$serial
    [[ $($adb -s $serial shell getprop sys.boot_completed 2>/dev/null | tr -d '\r') = 1 ]] && break
    running >/dev/null || { cat $ours/$avd.log >&2; return 1; }
    [ $i = 240 ] && { echo "$avd didn't start in four minutes: $ours/$avd.log" >&2; return 1; }
    sleep 1
  done
  touch $ours/$serial
  # Shut down when nobody wants it: outlives this session and this folder, one for all emulators and simulators.
  (cd /; env -i HOME=$HOME PATH=$PATH ${SIM_ONLY:+SIM_ONLY=$SIM_ONLY} nohup python3 -c "$(<$here/sim-idle.py)" watch </dev/null >/dev/null 2>&1 &!)
}

[ -f $ours/$serial ] && touch $ours/$serial
case $1 in
  build) build ${2:-debug} ;;
  test) $here/words.py && gradle :app:testDebugUnitTest :desktop:test ;; # what they share is built for both
  emulator) emulator ${2:-36} && echo $serial ;;
  run)
    build debug && emulator ${2:-36} && $adb -s $serial install -r $root/android/app/build/outputs/apk/debug/app-debug.apk &&
      $adb -s $serial shell am start -W -n app.lunokod/.MainActivity && echo $serial ;;
  shot) $adb -s $serial exec-out screencap -p > $2 ;;
  stop) stop ;;
  adb) shift; $adb -s $serial "$@" ;;
  gradle) shift; gradle "$@" ;;
  *) sed -n 2,13p $0 >&2; exit 2 ;;
esac
