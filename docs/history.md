# Hegemon became Lunokod: only the name one sees

On Dec 31 (hgm-pbpyws; the user: "Yes, we take Lunokod"). Written in Latin letters in every language, said «Лунокод».

- **Changed**: what a person reads. The name under the icon, the apps' and the server's texts, notifications, the widget, "Share", the relay's pages, letters and policy, the App Store card, the film's `name`, what the agents are told
  (`nameNote`, `nameRev` for chats that go on). In the translations it's `{app}`; in the code's English and Russian it stands as it is.
- **Left on purpose**, since chats, keys, pairing and permissions hang on them: the command `hegemon`, the ids `ai.semenov.hegemon*`, `hegemon://`, the folders, the keychain groups, the repository, the projects' names,
  `hegemon-note` and `hegemon-silent`, `HEGEMON_*` and `TOWER_*`, Xcode's project, targets and module, the simulators "Hegemon copy <n>", the commits "Unfinished work, put aside by Hegemon" (`wipSubject`: compared with those that are there).
- **On the Mac the file is still `/Applications/Hegemon.app`** and its program `Hegemon`: `tools/deliver.py`, the Dock's place and `open` know it by that, and another file name would leave a second app beside it. The Finder, the Dock and the menu say Lunokod:
  `LSHasLocalizedDisplayName`, a `CFBundleDisplayName` that is the file's name (only on the Mac), the real one in each `InfoPlist.strings`. Without any of the three the Finder shows the file's name.
- Texts saved before with the old name are still translated (`ServerText.say`, both apps). `namesUs` knows both names.
- iOS may go on showing the old name on notifications for a while, as it did with Tower: it keeps it by the bundle id.
- The relay's `MAIL_FROM` has the sender's name in it, outside the repository: "Lunokod" since the relay's deployment on Dec 31 (hgm-6mvkx4), the address in it as before.

## Addresses, since Dec 31 (hgm-8euemj)

- **https://lunokod.app** is the site: a project of its own, `~/Dev/hegemon-site`, app `hegemon-site` in homebase. `www.` and the site's pages on the relay's two names lead there by 301. The domain is bought at Spaceship, its DNS is at Cloudflare ("DNS only").
- **https://lunokod.semenov.ai** is the relay, app `lunokod` in homebase (`homebase rename`; the user: "the app on semenov.ai is to be renamed to Lunokod too"). It answers only `[deploy].paths` of `relay/homebase.toml`; the volume is still `ship-tower-data`.
- **https://hegemon.semenov.ai** is its name before, an alias of the same container, not a redirect. **Never remove it** (`homebase alias rm`): installed apps, computers with an older version, links and scanned codes are there.
- The apps and the server put the old address over to the new one, in what's kept and in links (`oldRelays`, on Android `Relay.now`), so nothing is tied anew and a link from an older computer isn't "another server".
- A path that the relay doesn't take is the site's, which answers 404 to what isn't its own: a 301 kept by a browser would hide `/android` once the relay has it.
- Letters still come from `login@hegemon.semenov.ai`: another domain has to be set up at Resend first.

# Tower became Hegemon: names, addresses, folders

Renamed from Tower on Dec 7 (the user asked; first the app and the folder). Hegemon now: the app's
name and icon, the Xcode project, target and scheme (`ios/Hegemon`, `HegemonUITests`),
`/Applications/Hegemon.app`, the folder `~/Dev/hegemon`. On Dec 8 the rest followed (the user
asked, though it meant pairing again: iOS kept showing "Tower" with the old icon on
notifications, cached per bundle id): the bundle id `ai.semenov.hegemon` (was `ai.semenov.tower`;
a new app to iOS, so a new keychain key, push topic and Mac app settings), `hegemon://` pair links
(`tower://` still opens the app), the command `hegemon` (`tower` a link to it), the launchd job
`ai.semenov.hegemon` (`hegemon install` replaces `ai.semenov.tower`), `~/.config/hegemon`,
`~/Library/Application Support/hegemon`, `~/Library/Logs/hegemon.log`. The first start moved the
old folders there (`moveFromTower`) and left symlinks at the old paths: chats and Claude's
memory name files by them. The Mac app keeps its key in `Application Support/ai.semenov.hegemon/keys`
(not `Hegemon/`: the disk ignores case, that's the server's folder). Still "tower": the relay's
volume, `TOWER_*` variables, the Go module.
The relay moved to `hegemon.semenov.ai` on Dec 8 (`homebase rename`, homebase 0.9.0);
`tower.semenov.ai` was an alias of it for the switch (not a redirect: WebSockets don't follow
one) and was removed the same night (`homebase alias rm`); the Mac's config and the apps' saved
Macs move to the new address by themselves (`oldRelays`). Only this Mac deploys with homebase. Prose below still
says "Tower" for the whole thing.

On Dec 25 the relay gave up the root of `hegemon.semenov.ai` and all paths outside
`[deploy].paths` in `relay/homebase.toml` for the site, a project of its own. Keep that list in sync with
`relay/main.go` when adding routes. The old landing page is still served by Go directly.
Homebase returns 404 at the root until the site is deployed.

How the notes began (from CLAUDE.md, until Dec 31): "Experimental iPhone chat for Claude Code sessions on the Mac, a sibling of `~/Dev/hangar`
(the same E2E crypto; its own relay `wss://hegemon.semenov.ai` in `relay/`, which began as hangar's). If it turns out well it may be
merged into hangar." It was called Tower until Dec 7: "Tower" and "tower" in the notes, `TOWER_*` variables, the Go module and the
relay's volume mean this project.

On Dec 31 the app became Lunokod for people, and on Jan 1, 2027 inside too: `docs/renaming.md`. What is above is as it was.
