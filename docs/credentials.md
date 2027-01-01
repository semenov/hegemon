# Credentials and signing

Where each key lies on the user's Mac, the team, the key ids, the commands to put a key in its place: `docs/mine.md` (not in git). Here is what holds for anybody who builds Lunokod.

- Signing is automatic (`-allowProvisioningUpdates`, the team in `ios/Local.xcconfig`) through the Apple ID signed in to Xcode. With "No Accounts" xcodebuild falls back to the wildcard profile, which has no push.
- App ids: `app.lunokod` (push), `app.lunokod.notify` (the extension that decrypts notifications), `app.lunokod.widget` (the widget and the lock screen, `docs/lock-screen.md`), `app.lunokod.share` ("Share", `docs/share.md`), `app.lunokod.uitests`. The app and "Share" have a folder in common, the App Group `group.app.lunokod`.
- The `lunokod` command is signed with the same team's "Apple Development" certificate, as `app.lunokod.server` (`tools/sign.sh`, `docs/mac-permissions.md`); what others install, with "Developer ID Application" (`docs/release.md`).
- The relay's environment: `APNS_KEY` (the .p8 in base64), `APNS_KEY_ID`, `APNS_TEAM` for notifications, `GOOGLE_PUSH_KEY` (the JSON of a Firebase service account, in base64) for those on Android; `RESEND_KEY` and `MAIL_FROM` for the sign-in letters; `REPORT_MAIL`, where reports of problems go (`docs/control.md`). `OPENROUTER_KEY` isn't read any more (Dec 31), to be deleted with the next release (`docs/friends-plan.md`).
  Without one of them its part is off, and the relay says so at its start.
- Releases of the server are signed with a key of their own, its public half in `backend/release.go`. Lost, installed servers take no more updates (`docs/release.md`).
- The computer's key pair for the relay and its devices: `identity.json`, `devices.json`, `account.json` in the state folder (0600). `lunokod devices` lists them, `lunokod devices revoke <name|id>` removes one.
- The phone keeps its key in the keychain (service `app.lunokod`); the Mac app in files, `~/Library/Application Support/app.lunokod/keys` (a development build has no keychain).
- `app.lunokod.electron` and `app.lunokod.compose` are signed by hand with "Apple Development", with no app id at Apple: for this Mac only (`docs/electron-app.md`).
