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
