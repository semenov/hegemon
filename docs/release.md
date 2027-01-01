# Installing with one command, updates, releases (hgm-dw8y3b, Dec 24)

The user: "perhaps we'll install it from the terminal, and the app will just run the terminal's command". So the server isn't built into the
Mac app. For the user's own Mac nothing changes: `make install`, as before.

```sh
curl -fsSL https://lunokod.semenov.ai/install | sh                  # a Mac (13+, Apple or Intel) or Linux with systemd (amd64, arm64)
curl -fsSL https://lunokod.semenov.ai/install | sh -s -- --json     # asks nothing, for the app
curl -fsSL https://lunokod.semenov.ai/install | sh -s -- --window   # Linux: the window alone (docs/linux-app.md, The package); on a desktop it comes with the first command
~/.local/bin/hegemon uninstall                                      # asks about the chats; --keep-chats, --delete-chats
```

**0.1.1 is out since Dec 25** (0.1.0 the same day, earlier), each with the user's yes for that one. Each next release needs a yes of its own.

## How it goes

- `relay/install.sh`, given out at `/install`: which system and processor (a shell under Rosetta too), `release.txt`, the file, its SHA-256; then `hegemon setup` of the
  downloaded program does the rest (`backend/setup.go`). No root: `~/.local/bin/hegemon`, or where the service's file says it is. Everything is in a function called on the last line, so a script cut off on the way does nothing.
- **Run again it updates.** A server at work isn't stopped: it goes over to the new file by itself (`docs/restart.md`). The same version: nothing happens; with no service, it's registered again.
- **One built from the sources** (no number stamped in, `hegemon version` says so) is refused, code `built`; `--replace` puts the released one over it.
- In a terminal it goes on with the code for a phone (the script itself is the shell's input, so questions go to `/dev/tty`). With no terminal it says which commands are next.
- PATH for the service: in a terminal the shell's. The app has only the system's bare one, so with `--json` the user's shell is asked, as in a new window (`shellPath`, 10 s at most).

## For the app: `--json`

A line of JSON each: `{"step":"download"}`, `check`, `place` (only when the program changes), `service` (only when the service isn't running), `running`; then
`{"done":"0.1.0","was":"","later":false,"signed_in":false,"notes":[{"code":"git","text":"..."}],"program":"..."}`, exit 0. `done` comes once the server answers on its socket, so the app can tie itself at once.
`later`: an update, and the server was at work. Notes, what's left to do: `git` (none there), on Linux `linger`, `bubblewrap`.
Or `{"error":"<code>","text":"<English>"}`, exit 1: `system` (too old, another processor), `root`, `network`, `damaged`, `write`, `built`, `login` (Linux, after su or sudo: the user's systemd doesn't run, nothing was put in place; `docs/linux.md`), `service`, `start` (it doesn't stay up), `other`.

**The Mac app can run it** (checked in a Catalyst build of its own started by `open`): it's not in a sandbox; Catalyst has no `Process`, `posix_spawn` works. `InstallHere.run` (`ios/Hegemon/Net/InstallHere.swift`) does that and gives the steps; then
`ThisMac.link()` ties the app. The first launch and the settings call it (`docs/first-launch.md`). `-installHere <address> -installLog <file>` runs it at a debug build's start.
An app in a sandbox (the App Store) couldn't: then only the command to copy.

## Updates (`backend/release.go`)

- A released server looks every 6 hours (first 2 min after a start). A newer one is downloaded, its sum checked, tried on a copy of the chats (`tryNew`), put in place; the restart is `update.go`'s, within ten minutes.
  `hegemon update` does it now. `"updates": "off"` in `config.json` stops the looking.
- What couldn't be installed (the folder isn't this user's, the trial failed) is in the log and in `GET /api/version`: `version`, `newer`, `newer_why`; the app shows it in the settings (`docs/versions.md`).
- **`release.txt` is signed** (Ed25519, `release.txt.sig`), and servers take only what's signed with the key whose public half is in `release.go`. So whoever gets into GitHub or the relay can't put a program on others' computers. The script at the
  first installation can't check that (macOS's openssl doesn't know Ed25519): there it's HTTPS and the sum.
- **A version that dies at its start is taken back** (`watchNew`): the one before stays beside it as `hegemon.old` for two minutes; if the new one doesn't stay up 20 s in a row within 2 min, the old one is put back and that number is never
  tried again (`bad-release` in the state folder). What it did to the saved chats meanwhile isn't undone; it writes them so that the old one reads them (`docs/storage.md`).
- One built from the sources has no number: it doesn't look, and nothing is put over it, also when it was put over a released one.

## Where the files are

GitHub Releases of semenov/hegemon (public, free, no limit on traffic). Everybody asks `https://lunokod.semenov.ai/dl/<version or latest>/<file>`, which only redirects (`relay/releases.go`), so the relay gives out a few KB and
the files can be moved without anybody's server noticing. Some 8 MB each (0.1.2; the Mac app says the size at the first launch, `FirstLaunchView.swift`). `RELEASES_URL` in the relay's environment: another place, for a trial.

The app for Android lies beside them, `android-v…`, the window for Linux, `linux-v…`, and the Mac app, `mac-v…`, never as GitHub's "latest": `docs/android-release.md`, `docs/linux-app.md`, The Mac app below.

## Making a release

1. In main, pushed: `tools/release.sh 0.1.0` builds into `dist/0.1.0`, says what's missing.
2. The check on GitHub, by hand, on that same commit: `gh workflow run check.yml --ref main`, 5 to 20 minutes, in the background, longer when GitHub has no free Mac (0.1.1: twice not, then `gh run rerun <id> --failed`) (`docs/testing.md`, GitHub). It costs nothing and publishes nothing, so it needs no yes. If main moves on
   meanwhile, the check has to be run again: nothing is merged between it and the release.
3. **With the user's yes**: `tools/release.sh 0.1.0 --publish`. It refuses what isn't main, a commit whose latest check hasn't passed (none, still going, failed), a number that isn't higher, or Macs' files not signed and checked by Apple.
4. What changed, in words for people, nothing of the user's: `gh release edit v0.1.1 --notes-file <file>` right after; the script only writes the install command. English, a short Russian part at the end. The files: `docs/releases/`.
   README.md too: what it says of the released version (the browser's page isn't in 0.1.1, the start of a new project's first message goes to the relay with it), and how one gets the apps.
   The same in `manual/en/privacy.md` and `what-is-lunokod.md` (the exception for 0.1.1 goes with the next release), then the site: `docs/manual.md`.
5. Look at what's out: `tools/vm.sh test site` (a clean Mac), and an update of the version before. For that `tools/vm.sh up` and that version installed with a chat *before* publishing, then `hegemon update` there.
   The site (`~/Dev/hegemon-site`) says what the command does: if that changed, `hegemon task need hegemon-site`.
6. The relay, if it changed (`git log <its last deploy>.. -- relay`): deployed before the servers and the apps (`docs/versions.md`). "Report a problem" is there since the evening of Dec 31, but `REPORT_MAIL` isn't set (`docs/mine.md`): the reports only wait on its disk. What else the first friend waits for: `docs/letters.md`.
7. Servers go over within six hours. A bad one: release a higher number; deleting it from GitHub only stops new downloads.

- **The key**: `~/.config/hegemon/release.key` (0600), on this Mac only, made Dec 24. It signs the window's list for Linux too. Lost, no installed server or window takes an update any more, everybody has to run the command again. A copy belongs in the user's password manager. `HOME`'s other files there aren't ours to print.
- `THIRD-PARTY.txt` in the release: licenses of what's linked in, and `NOTICE`. HEIC on Linux: patents, `docs/linux.md`.

## The license (hgm-zmssu9, Dec 31)

- **Apache 2.0**, the whole repository: the user's "Да, Apache 2.0" to opening the code to anybody, for paid products too. `LICENSE` is Apache's text untouched, or GitHub doesn't recognize it. The holder is "The Lunokod Authors", in `NOTICE`: no personal name or email anywhere.
- The name and the sign aren't given with it (section 6 of the license; a line in `NOTICE` and `README.md`).
- `THIRD-PARTY.md` lists what's others' in the repository and in the builds. **A new library, font, picture, sound or copied text: look at its license first.** MIT, BSD, ISC, Apache, OFL (fonts) fit; GPL, AGPL and "non-commercial" don't. Then a line there.
- What has to go along with a build: the browser's page has `web/public/licenses.txt` (the build drops React's notice), the APK `assets/licenses/`, a release `THIRD-PARTY.txt`.
  The Linux window's package has `THIRD-PARTY.txt` (`NOTICE` in it) and Java's own texts in `java/legal`: its GPL 2 comes with the Classpath Exception, which lets a program lie beside it.
- The repository is public with all its history: no keys, ids of devices, emails or other projects' matters in files or commit messages (`docs/mine.md` is for those). Looked through on Dec 31, no keys found.

## The Mac app (hgm-du97rn, Jan 1)

**`tools/mac-release.py`**, in the background: the Release build for Apple's and Intel's processors, signed with the Developer ID, checked by Apple (notarization, which publishes nothing), with Apple's ticket stapled, into `dist/mac-<version>`:
`lunokod-mac.zip` and `mac.txt` (version, SHA-256, size, date, commit). `--publish`, only with the user's yes: `mac-v<version>` at GitHub. Till `"mac"` is in `appsOut` (`relay/about.go`) `/dl/latest/lunokod-mac.zip` is 404.

- **macOS 15 or later** (iOS 18's Catalyst), while the server goes from 13 on: on 13 and 14 there's the browser's page.
- No provisioning profile and no change in Apple's account: the microphone is the only entitlement. One that needs a profile (push, a keychain group) would change that.
- It doesn't update itself: the settings say that a newer one is out and to install it from where this one came. By hand: unpack, over the old one.
- In the zip it's `Hegemon.app`, and the Finder shows "Lunokod" (`docs/history.md`).

## For TestFlight (hgm-mc88zf, Dec 31)

**`tools/archive.py`**, in the background: archives the Release build for iPhone and iPad into `ios/build/archive/Hegemon.xcarchive` and checks that all App Store Connect asks for is in it, a line for each.
It sends nothing and changes nothing at Apple. `--check <archive>`: only the check. What it looks at, and why it's so:

- **The build's number** has to be higher with each upload, the same in the app and its three extensions. It's the time, UTC: `20261231.1405`, given to `xcodebuild` for all targets at once, so nothing in git changes and no copy or
  branch can make a lower one. The builds for our own devices stay at 1. The version (`MARKETING_VERSION`) is raised by hand.
- **The privacy manifests**, `PrivacyInfo.xcprivacy`: the app's and one of "Share", as each bundle answers for its own calls. The script looks into each finished program for the calls Apple wants a reason for, and fails when one isn't
  declared, or is declared and not used: a new call (a file's date, free space, the time since the start) needs its line there. HegemonNotify and HegemonWidget call none, so they have none. Code
  compiled into "Share" that only the app calls (`ShareQueue.all`, the files' dates) isn't in its program, so it isn't declared there.
  One thing Apple's reasons don't name: `Model/Language.swift` reads the system's languages from the global domain of UserDefaults, and CA92.1 is for the app's own values only. No reason fits, an
  upload's scan can't see it, `Locale.preferredLanguages` would give the app's own choice instead. Left so.
- **What's collected** is told from the relay (`relay/accounts.go`, `reports.go`): the email, the numbers of computers and devices, their names; a report of a problem and the logs with it. Chats go through sealed, so they aren't
  collected in Apple's sense. The answers in App Store Connect (App Privacy) have to be the same. When the relay begins to keep something else, change both.
- **Encryption**: `ITSAppUsesNonExemptEncryption: false`, so App Store Connect doesn't ask at each build. We do encrypt end to end, but every algorithm is CryptoKit's, a part of Apple's system (X25519, P-256, ChaCha20-Poly1305,
  HKDF, SHA-256): that kind is exempt. Apple's pages say it of "encryption that's built into the operating system", without naming CryptoKit, and mention that the exempt may owe the US a
  self-classification report at the year's end (not looked into). The code's exchange (CPace, `Net/PairCode.swift`) is made of the same. A library with encryption of its own, or an algorithm written
  by us, would change the answer; the script fails on
  any library that isn't the system's.
- **The icon** has no alpha channel, though it was opaque with one too: `tools/Icon.swift` writes it so.

**Sending it, only with the user's yes**, each time. Not tried yet: it needs the app made in App Store Connect and a distribution certificate, which Xcode makes in the account by itself at the export (a change there, so part of the same yes).
`options.plist`: a dict with `method` = `app-store-connect`, `destination` = `upload`, `teamID` = the team (`docs/mine.md`), `manageAppVersionAndBuildNumber` = false (or Xcode puts a number of its own).

```sh
xcodebuild -exportArchive -archivePath ios/build/archive/Hegemon.xcarchive -exportOptionsPlist options.plist -exportPath <a folder> -allowProvisioningUpdates
```

Until then the archive is signed for development; the export signs it anew, and only then `aps-environment` becomes `production`, which `Push.env` of a Release build already counts on.
What Apple itself says to an upload (its own scan, the name, the agreements) can be seen only there. What else its reviewers will want: `hegemon task show hgm-rucv7r`.

## Apple's signature for others' Macs

Downloaded by `curl` the program runs without it (no quarantine mark, so Gatekeeper isn't asked), but then every update is a new program to macOS: it asks about Documents, Photos and so on again (`docs/mac-permissions.md`),
and "Background items" calls the developer unknown. So `--publish` insists on it.

There since Dec 25: the certificate "Developer ID Application" in the login keychain (its key and request: `~/.config/hegemon/developer-id`, `key.pem` is secret), and the login for notarization, profile `hegemon` of `notarytool`, also in the keychain. The first time `codesign` uses a new key macOS asks on the screen for the Mac's
password and `codesign` hangs meanwhile: only the user can answer, "Always Allow" (Dec 25). Don't go round it with the key's file. If they have to be made anew, the user does:

1. Xcode → Settings → Accounts → the team → Manage Certificates → + → **Developer ID Application**.
2. account.apple.com → Sign-In and Security → App-Specific Passwords → one named "hegemon".
3. In Terminal, the password typed when it asks: `xcrun notarytool store-credentials hegemon --apple-id <their Apple ID> --team-id <team>` (the team: `docs/mine.md`).

The hardened runtime is on; a bare program can't have Apple's ticket stapled, macOS asks for it online.

## Homebrew

Not now: many don't have it. Later a formula of our own tap could give the same files; then updates are brew's, and `"updates": "off"`.

## Trying it

- **On a clean Mac**: `tools/vm.sh test` (`docs/vm.md`), a virtual one: the command, the service, restarts, an update, a bad version, removing. Before a release run all of it. What follows is for looking at one thing on this Mac.

- **On a Mac without touching the real server**: a scratch `HOME` and `TOWER_SERVICE=<a label of its own>`, both (`trialKept` refuses one without the other: a trial with the real home would have deleted the real log). `env -i`, or a chat's
  own variables go along. `config.json` there with the trial relay's address *first*. The relay with `RELEASES_URL` to a folder served over HTTP (`latest/download/`, `download/v0.0.1/`), `MAIL_FILE`; releases by `RELEASE_KEY=<a trial key> OUT=<folder> tools/release.sh 0.0.1`.
  `HEGEMON_FROM` is the script's address; `TOWER_RELEASE_EVERY=20s` looks often. In that `HOME`, stand-ins for `claude`, `codex`, `agy`, `opencode` first in PATH (by `.zprofile`).
- For Linux alone don't use `tools/release.sh`: it signs the Macs' files and sends them to Apple. `go build` with its `-ldflags` for linux, `gzip -9n`, then `go run . list <key> <version> <date> <commit> <folder>` in `tools/release`.
- The app: a build with `PRODUCT_BUNDLE_IDENTIFIER` of its own, signed ad hoc, and `CFFIXED_USER_HOME` besides `HOME`, or it ties itself to the real server.
