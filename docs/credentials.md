# Credentials and signing

Where each key lives and what it can do (no secrets here; checked on Dec 8):

- Apple team `5453DCJL87`. Signing is
  automatic (`-allowProvisioningUpdates`) through the Apple ID signed in to Xcode → Settings →
  Accounts. Registering a new App ID or capability needs that login: with "No Accounts"
  xcodebuild falls back to the wildcard profile, which has no push. After an Xcode update the
  session can expire; signing in again in the GUI wasn't always enough for the command line
  (censorship's `12-hiddify-client-build.md`): remove the account and add it back.
- The `hegemon` command is signed with the same team's "Apple Development" certificate, as `ai.semenov.hegemon.server` (`tools/sign.sh`, `docs/mac-permissions.md`).
- App ids: `ai.semenov.hegemon` (push, development), `ai.semenov.hegemon.notify` (the extension that decrypts notifications, since Dec 24;
  Xcode registered it by itself), `ai.semenov.hegemon.uitests`. The old
  `ai.semenov.tower` App ID is still registered, unused.
- The team's APNs key (push only), `Y7LQW83QTG`: on the relay's server since Dec 24, in its environment (`APNS_KEY`, the .p8 file in
  base64, `APNS_KEY_ID`, `APNS_TEAM`; `homebase env --prod` from `relay/` lists the names, never add `--reveal`). homebase keeps it 0600 there,
  and in the encrypted nightly backups. The computers don't use it any more; `~/.config/hegemon/AuthKey_Y7LQW83QTG.p8` (0600) is a
  copy to put it there again, the original is in `~/Downloads` (Apple gives it once). To put it, with nothing printed:
  `homebase env set "APNS_KEY=$(base64 -i ~/.config/hegemon/AuthKey_Y7LQW83QTG.p8)" APNS_KEY_ID=Y7LQW83QTG APNS_TEAM=5453DCJL87 --prod >/dev/null`.
  It is not an App Store Connect API key and can't sign
  or upload. The team has no App Store Connect API keys (Team Keys: none on Dec 8); making one
  is App Store Connect → Users and Access → Integrations, with its Issuer ID for
  `-authenticationKeyIssuerID`.
- Letters of the sign-in go through Resend, from `login@hegemon.semenov.ai` (the project's own domain: the user, Dec 24): `RESEND_KEY` and `MAIL_FROM` in the relay's
  environment. The key, "hegemon" at Resend, can only send and only from that domain; it's nowhere else, a new one is made if it's lost. The user's master keys, `~/.resend_token` and
  `~/.cloudflare-token` (the DNS of semenov.ai), are for setting up only and never go to a server. "allo-server" and `allo.semenov.ai` there are Allo's.
- The domain's four records in Cloudflare (`resend._domainkey`, `send` twice, `rsend`, all under `hegemon`) have the comment "Resend: Hegemon sign-in letters". The relay's address has no record of
  its own, it's `*.semenov.ai`; Cloudflare still answers with that though there are names under `hegemon` (by the DNS's rules it might not have: checked before and after).
- OpenRouter's key, for the names of new projects: `OPENROUTER_KEY` in the relay's environment (since Dec 24), the same key as in `~/.openrouter_token`, which stays on the Mac for OpenCode's paid
  models and the gate. To put it: `homebase env set "OPENROUTER_KEY=$(cat ~/.openrouter_token)" --prod >/dev/null` from `relay/`. Without it the relay says "names of projects: off" at its start and answers 503, and names are made up.
- "Developer ID Application" (Dec 25), for what others install, and `notarytool`'s profile `hegemon`: both in the login keychain; the certificate's key also in `~/.config/hegemon/developer-id/key.pem` (secret). `docs/release.md`.
- The key releases of the server are signed with: `~/.config/hegemon/release.key` (0600; Dec 24), here only; its public half is in `backend/release.go`. Lost, installed servers take no more updates (`docs/release.md`).
- The email the computer is signed in with: `account.json`, beside `identity.json`.
- The Mac's identity (its key pair for the relay) and the paired devices: `identity.json`,
  `devices.json` in `~/Library/Application Support/hegemon` (0600). `hegemon devices` lists
  them, `hegemon devices revoke <name|id>` removes one.
- The phone keeps its key in the keychain (service `ai.semenov.hegemon`); the Mac app in files,
  `~/Library/Application Support/ai.semenov.hegemon/keys` (a development build has no keychain).
- `~/.openai_token`: the user's OpenAI key, for dictation only (paid by the minute).
- The relay's host, thor, is reached with homebase from this Mac only (its SSH key);
  `homebase deploy` from `relay/` (the auto-mode classifier asks for the user's word first).
