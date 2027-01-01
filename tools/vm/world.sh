# What the virtual Mac installs from and connects through (tools/vm.sh reads this in): a relay and releases of our own, on this Mac's
# 127.0.0.1, and at the same addresses in the virtual one by ssh. So a link made there works in this Mac's simulator too, and a debug
# build of the app takes it (ws:// only to 127.0.0.1). Releases are built from this folder, signed with a key made for the occasion:
#   9.0.1 and 9.0.2 work; 9.0.3 passes its trial and then dies at every start, to see it taken back.
RELAY=18480 FILES=18481
W=$RUN/world

world() {
  mkdir -p "$W/data" "$W/files/latest"
  (cd "$root/relay" && "$root/tools/go.sh" build -o "$W/relayd" .) || die "the relay doesn't build"
  local public v to
  public=$(cd "$root/tools/release" && "$root/tools/go.sh" run . key "$W/key") || die "no trial key"
  python3 -Ic 'import sys
s = open(sys.argv[1]).read(); at = "\tcase \"serve\":\n"
assert at in s, "main.go has no serve to break"
open(sys.argv[2], "w").write(s.replace(at, at + "\t\tos.Exit(1)\n", 1))' "$root/backend/main.go" "$W/dies.go" || die "no version that dies"
  echo "{\"Replace\": {\"$root/backend/main.go\": \"$W/dies.go\"}}" > "$W/dies.json"
  for v in 9.0.1 9.0.2 9.0.3; do
    to=$W/files/download/v$v
    mkdir -p "$to"
    (cd "$root/backend" && CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 "$root/tools/go.sh" build -trimpath $([ $v = 9.0.3 ] && echo "-overlay=$W/dies.json") \
      -ldflags="-s -w -X main.version=$v -X main.releaseKey=$public" -o "$to/lunokod-darwin-arm64" .) || die "the server doesn't build"
    # For the film (docs/film.md) unsigned: macOS's notice about a program in the background says the name in the certificate.
    [ -n "${LUNOKOD_VM_UNSIGNED:-}" ] || "$root/tools/sign.sh" "$to/lunokod-darwin-arm64" || die "the server isn't signed"
    gzip -9n "$to/lunokod-darwin-arm64"
    cp "$to/lunokod-darwin-arm64.gz" "$to/hegemon-darwin-arm64.gz" # as tools/release.sh has it, for 9.0.0
    (cd "$root/tools/release" && "$root/tools/go.sh" run . list "$W/key" $v "$(date +%F)" trial "$to") || die "no list for $v"
  done
  # 9.0.0 is the last one that was Hegemon inside (docs/renaming.md), for the parts that go over from it.
  mkdir -p "$W/old" && git -C "$root" archive 4acfa8ce backend tools/sign.sh | tar -x -C "$W/old" &&
    (cd "$W/old/backend" && CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 "$root/tools/go.sh" build -trimpath -ldflags="-s -w -X main.version=9.0.0 -X main.releaseKey=$public" -o "$W/old/hegemon" .) &&
    sh "$W/old/tools/sign.sh" "$W/old/hegemon" || die "the version from before the new name doesn't build"
  latest 9.0.1
  python3 -I -m http.server $FILES --bind 127.0.0.1 --directory "$W/files" > "$W/files.log" 2>&1 &
  helpers=$!
  relay_on
}

relay_on() { # again too, after a part that ended it to be without a network
  curl -s -o /dev/null "http://127.0.0.1:$RELAY/healthz" && return
  PORT=$RELAY DATA_DIR=$W/data MAIL_FILE=$W/letter.txt PUBLIC_URL=http://127.0.0.1:$RELAY RELEASES_URL=http://127.0.0.1:$FILES "$W/relayd" >> "$W/relay.log" 2>&1 &
  relay=$!
  helpers="$helpers $relay"
}

latest() { ln -sfn "../download/v$1" "$W/files/latest/download"; } # the version that's out

# The two ports in the virtual Mac; made at each start of it, so again after `reboot`. Ends by itself within a minute of the machine.
tunnel() {
  local i
  for i in 1 2 3 4 5 6; do # just started, on a busy Mac, it may be slower than one try waits
    ssh "${opts[@]}" -f -N -o ExitOnForwardFailure=yes -R $RELAY:127.0.0.1:$RELAY -R $FILES:127.0.0.1:$FILES "admin@$(ip)" && return
    sleep 5
  done
  die "no way from the virtual Mac to the trial relay"
}

world_ends() {
  [ -n "${helpers:-}" ] && kill $helpers 2>/dev/null
  helpers=
}
