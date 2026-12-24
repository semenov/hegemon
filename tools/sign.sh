#!/bin/sh
# Signs the hegemon command with the Mac's own certificate ("Apple Development", the one Xcode made),
# so that macOS knows every build for the same program. Go signs ad hoc: there the program is
# its hash, so after each build macOS forgot what the user had allowed (Documents, Photos, the
# microphone) and asked again (docs/credentials.md). The requirement names the team, not the
# certificate, which is renewed every year. Without a certificate the build stays as it is.
#   tools/sign.sh <file>
[ "$(uname)" = Darwin ] || exit 0 # nothing to sign elsewhere
file=$1
id=ai.semenov.hegemon.server # not the app's, ai.semenov.hegemon

warn() {
  echo "warning: $1. $file keeps its ad hoc signature, so macOS will ask again for access to Documents, Photos and so on." >&2
  rm -f "$file.sign"
  exit 0
}
# A locked keychain asks on the Mac's screen and waits: not for long.
sign() { perl -e 'alarm 30; exec @ARGV' codesign --force --timestamp=none --sign "$cert" --identifier $id "$@" "$file.sign" 2>/dev/null; }

cert=$(security find-identity -v -p codesigning 2>/dev/null | awk '/"Apple Development/ {print $2; exit}')
[ -n "$cert" ] || warn "no Apple Development certificate in the keychain"
cp "$file" "$file.sign" && sign || warn "couldn't sign with the certificate"
team=$(codesign -dv "$file.sign" 2>&1 | sed -n 's/^TeamIdentifier=//p')
case $team in *[!A-Z0-9]* | "") warn "the certificate has no team" ;; esac
req="identifier \"$id\" and anchor apple generic and certificate 1[field.1.2.840.113635.100.6.2.1] exists and certificate leaf[subject.OU] = \"$team\""
sign -r="designated => $req" && codesign --verify --strict -R="$req" "$file.sign" 2>/dev/null || warn "couldn't sign with the certificate"
mv -f "$file.sign" "$file"
echo "signed as $id, team $team"
