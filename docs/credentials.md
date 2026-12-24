# Credentials and signing

Where each key lives and what it can do (no secrets here; checked on Dec 8):

- Apple team `5453DCJL87` (`apns_team` in `~/.config/hegemon/config.json`). Signing is
  automatic (`-allowProvisioningUpdates`) through the Apple ID signed in to Xcode → Settings →
  Accounts. Registering a new App ID or capability needs that login: with "No Accounts"
  xcodebuild falls back to the wildcard profile, which has no push. After an Xcode update the
  session can expire; signing in again in the GUI wasn't always enough for the command line
  (censorship's `12-hiddify-client-build.md`): remove the account and add it back.
- The `hegemon` command is signed with the same team's "Apple Development" certificate, as `ai.semenov.hegemon.server` (`tools/sign.sh`, `docs/mac-permissions.md`).
- App ids: `ai.semenov.hegemon` (push, development), `ai.semenov.hegemon.uitests`. The old
  `ai.semenov.tower` App ID is still registered, unused.
- `AuthKey_Y7LQW83QTG.p8`: the team's APNs key (push only), a copy in `~/.config/hegemon/`
  (0600; the original in `~/Downloads`). It is not an App Store Connect API key and can't sign
  or upload. The team has no App Store Connect API keys (Team Keys: none on Dec 8); making one
  is App Store Connect → Users and Access → Integrations, with its Issuer ID for
  `-authenticationKeyIssuerID`.
- The Mac's identity (its key pair for the relay) and the paired devices: `identity.json`,
  `devices.json` in `~/Library/Application Support/hegemon` (0600). `hegemon devices` lists
  them, `hegemon devices revoke <name|id>` removes one.
- The phone keeps its key in the keychain (service `ai.semenov.hegemon`); the Mac app in files,
  `~/Library/Application Support/ai.semenov.hegemon/keys` (a development build has no keychain).
- `~/.openai_token`: the user's OpenAI key, for dictation only (paid by the minute).
- The relay's host, thor, is reached with homebase from this Mac only (its SSH key);
  `homebase deploy` from `relay/` (the auto-mode classifier asks for the user's word first).
