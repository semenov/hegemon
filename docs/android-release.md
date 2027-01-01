# The app for Android as a file: signing, updating itself, the page (hgm-cy4p4n, Dec 31)

Step 9 of `docs/android.md`, all but the release itself: **nothing is published** (0.1.2 came out without it: the key has no second copy off this Mac yet, `docs/mine.md`). The relay has the page, silent until `appsOut` has "android".
Which way of giving it out and why, Google's rules of 2027: `docs/android.md`, Giving it to friends.

## The signed build

`tools/android-release.py`, some two minutes: builds the release, signs it, checks it (name, print of the key, alignment to 16 KB) and leaves in `dist/android-<version>`: `hegemon-android.apk` (14.5 MB), `android.txt` (version, SHA-256, size, date, commit) and `THIRD-PARTY.txt`.

- **The key**: `docs/mine.md` says where. Gradle never sees it: `build release` is signed with the debug key as before, and only this script puts ours on, with `apksigner`. So no build of a task can leave the password in a cache.
  The key's print stands in `relay/android.go`; the script refuses a file signed with another one, and makes no key by itself.
- **The version** is `versionName` in `android/app/build.gradle.kts`, raised by hand. Android's own number comes from it (0.1.0 is 1000, 1.2.3 is 1002003). `-PappVersion=` is for trials.
- `BuildConfig.RELEASED` is true only in that build: one from the sources has another key, can't be renewed from here, and says "from where you got this one".
- **Schemes v2 and v3**: v3 lets the key be changed for a new one some day, on phones that have the app.
- **No job on GitHub**: `--publish` runs the app's tests here first. Planned once for step 9, it would only have made the server's release wait for one more machine.

## A release

Only with the user's yes, each time. In this order:

1. The privacy policy (`relay/privacy.*.md`) speaks of iPhone, iPad and Mac only: add Android, notifications through Google, and that the file and updates come from GitHub, which sees the phone's address. The start page's first line too (`landingHTML`).
2. The second copy of the key has to be off this Mac (`docs/mine.md`).
3. `tools/android-release.py --publish`, from main, pushed: a release `android-v0.1.0` at GitHub, beside the server's.
4. `"android": "0.1.0"` into `appsOut` (`relay/about.go`), commit, deploy the relay. **That makes it public**: the page, the file under `/dl`, the word on the start page and on the code's page, and "0.1.0 is out" in the apps. Before it all of them are 404 or silent, so the relay can be deployed for other reasons.
   In the same commit `"/android"` and `"/.well-known/assetlinks.json"` go into `paths` of `relay/homebase.toml`: what isn't listed there never reaches the relay (404, seen Dec 31).
5. From an Android phone: the page, the installation, and that a scanned code opens the app without the page (below).

- **"Latest" at GitHub is the server's**: servers update themselves by it. Android's releases are made with `--latest=false` and tags of their own, and `/dl/latest/hegemon-android.apk` is answered from `appsOut`, not by GitHub (`relay/releases.go`). `tools/release.sh` looks at tags with `v` only. Never publish one for Android by hand without `--latest=false`: every server would look for its file there.

## Updating itself

`model/AppUpdate.kt`, `views/UpdateViews.kt`. That a newer one is out the app hears from the computer (`app_version`, from the relay's `appsOut`); the button is where it's said: in the settings, and over the list when the app is too old to be let in, where the computer can't say anything.

1. `/dl/latest/android.txt` from our own relay (`Relay.forCodes`), whatever relay the computer uses: the version, sum and size.
2. The file, into `noBackupFilesDir/update`; it goes on from where it broke off. The sum is checked, then that it's this app, a later one, signed with the same key. Android checks the last by itself and refuses; ours only says it in words.
3. Without the permission to install apps: "Install 0.1.1" leads to the system's switch, and back from there it goes on by itself. Android may end the app as the switch is turned: the file stays, and so does the button.
4. `PackageInstaller`. On Android 12 and newer an app may renew itself without the system's question; Android 10 and 11 ask each time. The app is ended by it, and nobody may open it again but the person; the text says so.

- `android.txt` isn't signed as the server's `release.txt` is: whoever changes it and the file still can't sign the app, and Android puts nothing else over it. The first installation has HTTPS only, as the server's.
- **For Google Play** all of it has to go: both permissions, `UpdateSaid` and the button (Play forbids it, **assumed**). Not built: Play isn't decided.

## The page and the links

- `/android` (`relay/android.go`), both languages, by `?lang=` or the browser's. The start page and the code's page (on an Android only) link to it. What stands between `<!--android` and `android-->` in a page is shown once the app is out (`withAndroid`).
- **`/.well-known/assetlinks.json`** names the app and its key, so a scanned code (`https://lunokod.semenov.ai/pair#…`) opens the app without the page. Android asks for it when the app is installed: one installed before the relay has it, and one signed with the debug key, goes by the page's button. Another relay's codes always do.

## Trying it

- `tools/android-update.py <dir>`: a relay (`ANDROID_OUT=0.1.1`, `RELEASES_URL`: both for trials only) and two debug builds on the emulator, from "0.1.1 is out" to the new one still being tied. `UpdateTest`: broken off, damaged, no space, no permission, the app ended.
- A debug build has the button with `--ez updates true` only.
- The page: `ANDROID_OUT=0.1.0 PORT=… DATA_DIR=… relayd`, then `/android?lang=ru`.

