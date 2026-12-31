# Credentials and signing

Where each key lies on the user's Mac, the team, the key ids, the commands to put a key in its place: `docs/mine.md` (not in git). Here is what holds for anybody who builds Hegemon.

- Signing is automatic (`-allowProvisioningUpdates`, the team in `ios/Local.xcconfig`) through the Apple ID signed in to Xcode. With "No Accounts" xcodebuild falls back to the wildcard profile, which has no push.
- App ids: `ai.semenov.hegemon` (push), `ai.semenov.hegemon.notify` (the extension that decrypts notifications), `ai.semenov.hegemon.widget` (the widget and the lock screen, `docs/lock-screen.md`), `ai.semenov.hegemon.share` ("Share", `docs/share.md`), `ai.semenov.hegemon.uitests`. The app and "Share" have a folder in common, the App Group `group.ai.semenov.hegemon`.
- The `hegemon` command is signed with the same team's "Apple Development" certificate, as `ai.semenov.hegemon.server` (`tools/sign.sh`, `docs/mac-permissions.md`); what others install, with "Developer ID Application" (`docs/release.md`).
- The relay's environment: `APNS_KEY` (the .p8 in base64), `APNS_KEY_ID`, `APNS_TEAM` for notifications, `GOOGLE_PUSH_KEY` (the JSON of a Firebase service account, in base64) for those on Android; `RESEND_KEY` and `MAIL_FROM` for the sign-in letters; `REPORT_MAIL`, where reports of problems go (`docs/control.md`). `OPENROUTER_KEY` isn't read any more (Dec 31), to be deleted with the next release (`docs/friends-plan.md`).
  Without one of them its part is off, and the relay says so at its start.
- Releases of the server are signed with a key of their own, its public half in `backend/release.go`. Lost, installed servers take no more updates (`docs/release.md`).
- The computer's key pair for the relay and its devices: `identity.json`, `devices.json`, `account.json` in the state folder (0600). `hegemon devices` lists them, `hegemon devices revoke <name|id>` removes one.
- The phone keeps its key in the keychain (service `ai.semenov.hegemon`); the Mac app in files, `~/Library/Application Support/ai.semenov.hegemon/keys` (a development build has no keychain).
