#!/bin/sh
# Lunokod's window for Linux (docs/linux-app.md): built on the Mac, or on Linux itself with a JDK 21.
#   tools/linux-app.sh [arm64|x64]        the window as a folder; prints where it is. Without a word: both, on Linux this computer's own
#   tools/linux-app.sh put <me@machine>   the same, and put there as ~/.local/share/lunokod, started by ~/.local/share/lunokod/lunokod
cd "$(dirname "$0")/.." || exit 1
build() {
  if [ "$(uname)" = Darwin ]; then tools/android.sh gradle :desktop:window "-Pfor=linux-$1"; else android/gradlew -p android --console=plain :desktop:window "-Pfor=linux-$1"; fi >&2 || exit 1
  echo "$PWD/android/desktop/build/window/linux-$1"
}
kind() { case $1 in aarch64 | arm64) echo arm64 ;; x86_64) echo x64 ;; *) echo "linux-app: neither x86_64 nor arm64: $1" >&2; exit 1 ;; esac; }
case $1 in
  arm64 | x64) build "$1" ;;
  put)
    k=$(kind "$(ssh "$2" uname -m)") && dir=$(build "$k") || exit 1
    # Beside the one that's there: a window that's open goes on with the old files
    tar cf - -C "$dir" . | ssh "$2" 'd=~/.local/share; rm -rf $d/lunokod.new && mkdir -p $d/lunokod.new && tar xf - -C $d/lunokod.new 2>/dev/null && rm -rf $d/lunokod.old && { [ ! -e $d/lunokod ] || mv $d/lunokod $d/lunokod.old; } && mv $d/lunokod.new $d/lunokod && rm -rf $d/lunokod.old' || exit 1
    echo "there: ~/.local/share/lunokod/lunokod" ;;
  "") if [ "$(uname)" = Linux ]; then build "$(kind "$(uname -m)")"; else build arm64; build x64; fi ;;
  *) sed -n 2,4p "$0"; exit 1 ;;
esac
