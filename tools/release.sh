#!/bin/sh
# A release of the server, for others' computers (docs/release.md): builds it for Macs and Linux, signs, has Apple check it,
# and publishes. From main, committed and pushed, once the check on GitHub has passed on that very commit.
#   tools/release.sh <version>            only builds, into dist/<version>, and says what's missing
#   tools/release.sh <version> --publish  also publishes to GitHub Releases: only with the user's yes
# For a trial: RELEASE_KEY (another key's file), OUT (another folder).
set -eu
cd "$(dirname "$0")/.."
version=${1:-} publish=${2:-}
echo "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || { echo "usage: tools/release.sh <1.2.3> [--publish]" >&2; exit 2; }
[ -z "$publish" ] || [ "$publish" = --publish ] || { echo "release: unknown $publish" >&2; exit 2; }
key=${RELEASE_KEY:-$HOME/.config/lunokod/release.key}
out=${OUT:-dist/$version}
commit=$(git rev-parse --short=12 HEAD)
stop() { echo "release: $*" >&2; exit 1; }

if [ -n "$publish" ]; then
  [ -z "${RELEASE_KEY:-}" ] || stop "a trial key isn't for publishing"
  [ -z "$(git status --porcelain -- backend tools relay | grep -v 'relay/homebase.toml')" ] || stop "something isn't committed"
  git fetch -q origin main
  [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || stop "HEAD isn't origin/main: publish what's in main and pushed"
  # The server's only: Android's releases, android-v…, lie beside them
  last=$(gh release list -R semenov/lunokod --limit 100 --json tagName -q '[.[].tagName | select(startswith("v"))][0] // ""')
  [ -z "$last" ] || [ "$(printf '%s\nv%s\n' "$last" "$version" | sort -V | tail -1)" = "v$version" ] && [ "$last" != "v$version" ] || stop "$last is out already"
  # The latest check of this very commit; one that failed and passed when run again counts as passed.
  check=$(gh run list -R semenov/lunokod --workflow check.yml --commit "$(git rev-parse HEAD)" --limit 1 --json status,conclusion,url -q '.[] | "\(.status) \(.conclusion) \(.url)"') || stop "GitHub doesn't say whether the check has passed"
  case "$check" in
    "completed success "*) echo "the check has passed: ${check##* }" ;;
    "") stop "no check of $commit yet: gh workflow run check.yml -R semenov/lunokod --ref main, some 5 to 20 minutes, then again" ;;
    completed*) stop "the check of $commit hasn't passed: ${check##* }" ;;
    *) stop "the check of $commit is still going: ${check##* }" ;;
  esac
fi

[ -f "$key" ] || stop "no key $key (cd tools/release && go run . key <file> makes one; it has to be the one in backend/release.go)"
public=$(cd tools/release && ../go.sh run . key "$key")
if [ -z "${RELEASE_KEY:-}" ]; then
  grep -q "releaseKey = \"$public\"" backend/release.go || stop "$key isn't the key in backend/release.go: nobody's server would take it"
fi

rm -rf "$out"; mkdir -p "$out"; out=$(cd "$out" && pwd)
echo "building"
builds=
for t in darwin-arm64 darwin-amd64 linux-amd64 linux-arm64; do
  (cd backend && CGO_ENABLED=0 GOOS=${t%-*} GOARCH=${t#*-} ../tools/go.sh build -trimpath \
    -ldflags="-s -w -X main.version=$version -X main.releaseKey=$public" -o "$out/lunokod-$t" .) &
  builds="$builds $!"
done
for b in $builds; do wait "$b" || stop "it doesn't build"; done

# Apple's part: without it macOS asks about Documents, Photos and so on again after each update, and calls the developer unknown.
missing=
cert=$(security find-identity -v -p codesigning | awk '/"Developer ID Application/ {print $2; exit}')
macs="$out/lunokod-darwin-arm64 $out/lunokod-darwin-amd64"
if [ -n "$cert" ]; then
  for f in $macs; do
    codesign --force --timestamp --options runtime --identifier app.lunokod.server --sign "$cert" "$f"
    codesign --verify --strict "$f"
  done
  if xcrun notarytool history --keychain-profile hegemon >/dev/null 2>&1; then
    echo "Apple is checking it (minutes)"
    zip -qj "$out/notarize.zip" $macs
    xcrun notarytool submit "$out/notarize.zip" --keychain-profile hegemon --wait | tee "$out/notarize.log"
    grep -q 'status: Accepted' "$out/notarize.log" || stop "Apple didn't accept it: xcrun notarytool log <id> --keychain-profile hegemon"
    rm "$out/notarize.zip" "$out/notarize.log"
  else
    missing="no login for notarization in the keychain (profile hegemon)"
  fi
else
  missing="no Developer ID Application certificate in the keychain"
fi

for f in "$out"/lunokod-*; do gzip -9n "$f"; done
# The same under the name that versions up to 0.1.2 ask for (docs/renaming.md)
for f in "$out"/lunokod-*.gz; do cp "$f" "$out/hegemon-${f##*/lunokod-}"; done
(cd tools/release && ../go.sh run . list "$key" "$version" "$(date +%F)" "$commit" "$out")
# The licenses of what's linked in ask to go along with it.
(cd backend && for os in darwin linux; do GOOS=$os go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}	{{.Dir}}{{end}}{{end}}' .; done) | sort -u |
  while IFS='	' read -r name dir; do
    printf '==== %s\n\n' "$name"; found=
    for l in "$dir"/LICENSE* "$dir"/COPYING*; do [ -f "$l" ] && cat "$l" && found=1; done
    [ -n "$found" ] || echo "release: no license found for $name" >&2
    echo
  done > "$out/THIRD-PARTY.txt"
golicense=$(go env GOROOT)/LICENSE
[ -f "$golicense" ] || golicense=$(go env GOROOT)/../LICENSE # Homebrew's
{ printf '==== Go\n\n'; cat "$golicense"; printf '\n==== Lunokod\n\n'; cat NOTICE; printf '\n==== The page in the browser\n\n'; cat backend/web/licenses.txt backend/web/fonts/OFL-*.txt; printf '\n==== Apache License 2.0\n\n'; cat LICENSE; } >> "$out/THIRD-PARTY.txt"
ls -lh "$out"
[ -z "$missing" ] || echo "NOT READY for others' Macs: $missing (docs/release.md)"
[ -n "$publish" ] || { echo "built, not published"; exit; }
[ -z "$missing" ] || stop "not published"
gh release create "v$version" -R semenov/lunokod --target "$(git rev-parse HEAD)" --title "Lunokod $version" --notes "On a Mac or Linux: \`curl -fsSL https://lunokod.semenov.ai/install | sh\`. An installed Lunokod updates by itself." "$out"/*
echo "published; servers go over to it by themselves within six hours"
