#!/bin/bash
# A clean Mac in a window that isn't there, to try installing and connecting for real (docs/vm.md).
#   tools/vm.sh setup             once: Tart and the image, ~36 GB in ~/.lunokod/vm
#   tools/vm.sh test [part ...]   a new Mac, the checks (tools/vm/checks.sh), and it's thrown away; --keep leaves it on
#   tools/vm.sh up                a new Mac to try things by hand; on until `down`, run it in the background
#   tools/vm.sh ssh [command]     in it, as its user (admin, password admin)
#   tools/vm.sh put <file or folder>... <folder there>
#   tools/vm.sh screen shot|texts|qr|wait|click|double|right|type|key|drag ...   its screen (tools/vm/screen.swift)
#   tools/vm.sh reboot | down
#   tools/vm.sh remove            all of it, the image too
# There's one for everybody: test and up hold it by `lunokod use mac-vm` themselves.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(dirname "$here")
V=${LUNOKOD_VM_DIR:-$HOME/.lunokod/vm}
export TART_HOME=$V/home
TART=$V/tart.app/Contents/MacOS/tart
TART_VERSION=2.43.0 TART_SUM=5816bc7d7c292bea1255a0f6a394d3765b07fe776ed899cf8e8de4459a2c1411
IMAGE=${LUNOKOD_VM_IMAGE:-ghcr.io/cirruslabs/macos-golden-gate-vanilla:latest}
NAME=lunokod-clean
RUN=$V/run # what the running one has: its screen's address, its IP, its key

die() { echo "vm: $*" >&2; exit 1; }
hold() { # runs this script again, once nobody else uses the virtual Mac
  [ -n "${LUNOKOD_VM_HELD:-}" ] && return
  LUNOKOD_VM_HELD=1 exec lunokod use mac-vm -- "$here/vm.sh" "$@"
}
opts=(-i "$RUN/key" -o IdentitiesOnly=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR -o ConnectTimeout=5 -o ServerAliveInterval=15)
ip() { "$TART" ip "$NAME" 2>/dev/null; }
into() { ssh "${opts[@]}" "admin@$(ip)" "$@"; }
is_on() { "$TART" list --format json 2>/dev/null | python3 -Ic 'import json,sys; sys.exit(not any(v["Name"]==sys.argv[1] and v["State"]=="running" for v in json.load(sys.stdin)))' "$NAME"; }

. "$here/vm/world.sh"

screen() {
  local bin=$V/bin/screen src=$here/vm/screen.swift
  if [ ! -x "$bin" ] || [ "$src" -nt "$bin" ]; then
    mkdir -p "$V/bin"
    swiftc -O -enable-bare-slash-regex -o "$bin.new" "$src" 2>"$V/bin/swiftc.log" && mv "$bin.new" "$bin" || die "screen.swift doesn't build: $V/bin/swiftc.log"
  fi
  "$bin" "$(cat "$RUN/screen")" "$@"
}

get_tart() {
  [ -x "$TART" ] && return
  mkdir -p "$V/dl" && curl -fL -o "$V/dl/tart.tar.gz" "https://github.com/openai/tart/releases/download/$TART_VERSION/tart.tar.gz" || die "Tart can't be downloaded"
  [ "$(shasum -a 256 < "$V/dl/tart.tar.gz" | cut -d' ' -f1)" = $TART_SUM ] || die "Tart came damaged"
  tar xzf "$V/dl/tart.tar.gz" -C "$V" tart.app && rm -r "$V/dl"
}

boot() { # starts the machine without a window and waits until it answers and its user is in
  mkdir -p "$RUN"
  "$TART" run --no-graphics --vnc-experimental --no-audio --no-clipboard "$NAME" > "$RUN/tart.log" 2>&1 &
  machine=$!
  local i
  for i in $(seq 60); do
    grep -oE 'vnc://[^ ]*[0-9]' "$RUN/tart.log" | head -1 > "$RUN/screen"
    [ -s "$RUN/screen" ] && break
    kill -0 $machine 2>/dev/null || die "it doesn't start: $(cat "$RUN/tart.log")"
    sleep 1
  done
  answers || die "it doesn't answer; $RUN/tart.log"
  tunnel
}

answers() {
  local i
  for i in $(seq 90); do
    if [ -n "$(ip)" ]; then
      if [ ! -e "$RUN/key.in" ]; then
        printf '#!/bin/sh\necho admin\n' > "$RUN/ask"; chmod 700 "$RUN/ask"
        SSH_ASKPASS=$RUN/ask SSH_ASKPASS_REQUIRE=force ssh -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR -o ConnectTimeout=5 -o PubkeyAuthentication=no "admin@$(ip)" \
          'mkdir -p -m 700 ~/.ssh; cat >> ~/.ssh/authorized_keys' < "$RUN/key.pub" 2>/dev/null && touch "$RUN/key.in"
      fi
      # The Finder is there: the user is logged in, so services can be registered.
      into 'pgrep -x Finder >/dev/null' 2>/dev/null && return 0
    fi
    sleep 2
  done
  return 1
}

new() { # the machine; what it installs from stays from the one before
  [ -x "$TART" ] && "$TART" list -q 2>/dev/null | grep -qF "${IMAGE%%:*}" || die "no image yet: tools/vm.sh setup"
  off
  mkdir -p -m 700 "$RUN"; rm -f "$RUN/key" "$RUN/key.pub" "$RUN/key.in"
  ssh-keygen -q -t ed25519 -N '' -f "$RUN/key"
  "$TART" clone "$IMAGE" "$NAME" && "$TART" set "$NAME" --cpu 4 --memory "${LUNOKOD_VM_MEMORY:-6144}" --display 1440x900 || die "the image can't be copied"
  boot
  # The image has Gatekeeper off; on a Mac of somebody's it's on.
  into 'sudo spctl --global-enable; sudo mdutil -a -i off >/dev/null 2>&1; true'
}

off() {
  is_on && "$TART" stop "$NAME" --timeout 5 >/dev/null 2>&1
  "$TART" delete "$NAME" 2>/dev/null
}

put() { # <file or folder>... <folder there>
  local to=${!#} f
  for f in "${@:1:$#-1}"; do tar -C "$(dirname "$f")" -cf - "$(basename "$f")" | into "mkdir -p '$to' && tar -C '$to' -xf -" || return 1; done
}

throw() {
  world_ends
  off
  rm -rf "${RUN:?}"
}

reboot() {
  local was; was=$(into 'sysctl -n kern.boottime' 2>/dev/null)
  into 'sudo shutdown -r now' >/dev/null 2>&1
  local i now
  for i in $(seq 90); do
    sleep 2
    now=$(into 'sysctl -n kern.boottime' 2>/dev/null)
    [ -n "$now" ] && [ "$now" != "$was" ] && answers && tunnel && return 0
  done
  die "it didn't come back after a restart"
}

cmd=${1:-help}; [ $# -gt 0 ] && shift
case $cmd in
  setup) get_tart; "$TART" pull "$IMAGE" && du -sh "$V" ;;
  up)
    hold up "$@"
    trap throw EXIT; trap 'exit 130' INT TERM HUP
    throw; world; new; echo "on: tools/vm.sh ssh, screen, down"; wait $machine ;;
  test)
    keep=; [ "${1:-}" = --keep ] && { keep=1; shift; }
    hold test ${keep:+--keep} "$@"
    trap throw EXIT; trap 'exit 130' INT TERM HUP
    throw; . "$here/vm/checks.sh"
    checks "$@"; bad=$?
    [ -n "$keep" ] && is_on && { echo "left on until tools/vm.sh down"; wait $machine; }
    exit $bad ;;
  ssh) into "$@" ;;
  put) put "$@" ;;
  screen) screen "$@" ;;
  reboot) reboot ;;
  down) is_on && "$TART" stop "$NAME" ;; # `up` or `test` throws it away then
  remove) [ -d "$V" ] && { [ -x "$TART" ] && throw; rm -rf "${V:?}"; echo "removed $V"; } ;;
  *) sed -n '2,13s/^# \{0,1\}//p' "$0"; [ "$cmd" = help ] ;;
esac
