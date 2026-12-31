#!/bin/bash
# The game as apps for the simulators: build.sh <folder for City.app and CityWatch.app>. No Xcode project: a file of Swift each.
set -e; cd "$(dirname "$0")"; to=$1; mkdir -p "$to"
app() { # name, sdk, target, source, id, more of Info.plist
  local d="$to/$1.app"; rm -rf "$d"; mkdir -p "$d"
  xcrun --sdk $2 swiftc -parse-as-library -O -target $3 "$4" -o "$d/$1"
  cat > "$d/Info.plist" <<P
<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleIdentifier</key><string>$5</string><key>CFBundleName</key><string>$1</string><key>CFBundleDisplayName</key><string>Захвати город</string>
<key>CFBundleExecutable</key><string>$1</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>1.0</string><key>CFBundleVersion</key><string>1</string>$6</dict></plist>
P
}
app City iphonesimulator arm64-apple-ios17.0-simulator Phone.swift film.city '<key>UILaunchScreen</key><dict/><key>MinimumOSVersion</key><string>17.0</string><key>UIDeviceFamily</key><array><integer>1</integer></array><key>UISupportedInterfaceOrientations</key><array><string>UIInterfaceOrientationPortrait</string></array><key>CFBundleIcons</key><dict><key>CFBundlePrimaryIcon</key><dict><key>CFBundleIconFiles</key><array><string>Icon</string></array></dict></dict>'
app CityWatch watchsimulator arm64-apple-watchos10.0-simulator Watch.swift film.city.watch '<key>WKApplication</key><true/><key>WKWatchOnly</key><true/><key>MinimumOSVersion</key><string>10.0</string><key>UIDeviceFamily</key><array><integer>4</integer></array>'
mkdir "$to/City.app/page"; cp index.html rivals.js skyline.js "$to/City.app/page/"
swift Icon.swift "$to/icons"; for k in 2 3; do sips -z $((60*k)) $((60*k)) "$to/icons/block.png" --out "$to/City.app/Icon@${k}x.png" >/dev/null; done
for a in City CityWatch; do codesign -s - -f "$to/$a.app" 2>/dev/null; done
