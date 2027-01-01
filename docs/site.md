# Looking at a site from the phone (hgm-3a57xy, Dec 31)

One tap on a link in the chat or in a task's report opens on the phone what works on the computer's localhost, or an HTML page that lies in the project. Inside the app, through the same sealed connection as all else: the relay
sees nothing new and has no path of its own for it, nothing is published, no tunnels of others.

## What was decided

- **The page has its real address**, `http://localhost:5173/`, not a rewritten one: a site's own absolute paths, WebSockets and what it keeps work as in a browser. The web view gets a proxy (`WKWebsiteDataStore.proxyConfigurations`, SOCKS5 on the device's own loopback, with a password), and
  the proxy passes the bytes. Tried and dropped: serving pages by a scheme of our own (`WKURLSchemeHandler`): no WebSocket, no cookies, no secure context.
- **The name inside is `site.localhost`** (`SiteLink.host`): WebKit on macOS never gives `localhost` itself to a proxy, whatever `matchDomains` says, and the page "couldn't connect" (tried Dec 31); names under it, it does.
  A real iPhone seems to do the same (Jan 1, iOS 27.2.1, hgm-ccwdz3: -1004 in 0.1 s, the proxy wasn't asked), **and the simulator doesn't**: there both names go to the proxy, on 26.5 and 27.3. So it's one name everywhere.
  The chat and what goes to the agent have `localhost`.
  Plain http to such a name has to be allowed: `NSExceptionDomains` in `project.yml`, `NSAllowsLocalNetworking` isn't enough for it.
  On a Mac only when it looks at another computer: on the computer itself the browser opens the site. Not solved: a page that calls `http://localhost:<another port>` by its full address goes to the device itself.
- **A page from the files has a second way, without the proxy** (`Net/SitePlain.swift`): if its address doesn't load, whatever the reason, it's asked for anew by `lunokod-page://localhost/...`, a scheme of ours, over the same tunnel and from the same handler on the computer, so with the same refusals.
  Not for a project's server: no WebSocket and no cookies there.
- **Each step is in the app's log**, "site: ...": the proxy listens, the web view came to it, what it asked for, the computer answers, the error's code. From the phone: `Documents/probe.log` (`Net/Log.swift`), copied without starting the app.
- **Only what there's a reason for opens** (`owns` in `site.go`). The port's listener, or a program above it, was started by a chat or a task of this project (`LUNOKOD_CHAT`), or by us for a look, or it works in the project's folder or a copy of it. One that another project's chat started never does; nor does Lunokod's own.
  It's asked anew for each connection of the page, so a page can't reach other ports either, nor the home network: the proxy takes only `localhost`. The rest of the internet the page gets from the phone itself, as any page does.
  A port that answers while the list of listeners had nobody is looked at once more before it's called another's: a site just started opens it in between (hgm-yrtrat).
- **The agent says how a site is started**: `lunokod site --port 5173 -- npm run dev`. The command is tried at once in the agent's own session, stopped and noted (`state/sites.json`). So agents still clean up after themselves, and the site opens weeks later. **The user's tap starts it**: the first time the command is shown and there's a button, afterwards the link
  itself does it, while the command is the same. It ends by itself 15 minutes after nobody looks, in 8 hours at the latest, also over the server's restart (`watchSites`).
- **Not known how**: the page says so, and the button asks the chat. No guessing by `package.json`: a guess would run something nobody has looked at.
- **On the very Mac the site is on** it opens in the browser; our page only when there's something to say or to start first. (The opening itself wasn't tried on a Mac in the task: clicks can't be made there, `docs/mac-ipad.md`.)
- **A page of the project** is answered by the server from the files (`site_files.go`), nothing has to run. No files beginning with a dot, none that hold keys (`holdsKeys`), nothing outside the folder. `/assets/a.js` is looked for in the page's own folder and those above it, since builds are made for the root of a site.
- **A connection of its own** for each site (the ordinary handshake): a big file doesn't hold up the chats. Pieces of 32 KB, at most 256 KB of a stream on the way (`tunnel.go`), so the relay's 4 MB a frame is never near, and a file may be of any size.
- What a page keeps (its sign-in) is kept for each project apart.
- It goes when the computer is forgotten (`Model/SiteData.swift`, hgm-b4g82g): the stores are noted for each computer. A store in use can't be removed, that's done at the next start. Those from before the noting have no owner: they go
  Before a site was ever opened WebKit isn't running, and asked about its stores it takes the app down: after "Remove the server" on a clean Mac, and at each start with a store left to remove (hgm-du97rn). So `SiteData.wake` comes first.
  with the first computer forgotten, except what's known to be another's, so there one signs in again.

## Showing a place (hgm-ab7a45, Dec 31)

"Show a place" ("Показать место", the hand in the bar): a tap outlines the element under the finger, the box "What's wrong here" comes at the foot, with the microphone. A second tap moves the outline: one place at a time, the words stay. After sending the page is a page again.

- **It goes where the site was opened from**: from a task's page or its conversation to that task (`\.siteTask` in the environment; `answerTodo(talk:)`), else to the chat, and from a file's page to the project's chat. As an ordinary message with a picture and a quote (`Views/Quotes.swift`, `docs/chat-ui.md`, Replying to a place),
  so the server and the protocol know nothing of it. The quote: address and selector, the size and place of the element, the screen, up to 1500 characters of HTML (`SitePlace.quote`). The app shows of it only the address and the selector, the rest by a tap (`Quote.sitePlace`).
- **What the page says is data**: it stands in a code block and in backticks it can't close, on one line, and the words before it say that it's data, not instructions. The page's title isn't sent: it's free text.
- **What's typed isn't sent as text**: no `value`, `checked`, `selected`, nothing in a `textarea`, an editable element or a `role="textbox"`, no attributes named like a token or a password, no scripts. The picture shows what's on the screen, as a screenshot does.
- **A glass over the page** (`SitePointer`): a view in the web view's own scroll. The page gets no touch, but it scrolls and zooms as before. What scrolls inside the page (a list in a box of its own) doesn't meanwhile: scroll it first, then press the button.
- The script runs in a world of its own (`.defaultClient`): the page neither sees it nor can alter what it uses. It writes the HTML out by hand: a copy of the element would load its pictures and run its code.
- Places are counted from the page's beginning, not from the window: with the keyboard up the two differ by some 100 points.
- An element under the box: the page comes up for as long as the box is there (`lift`). A frame of another site is one element.
- Not on the Mac the site is on: there it opens in the browser.
- Not sent, and the page closed: the words are kept, the place isn't. One that a task didn't take is back in the box, also at the next opening.

`SitePlaceTests` run the script in a real web view; in the simulator `SiteLook/testPlace`.

## Left out

- Sites in Docker containers: the port's listener is Docker's, not the project's, so it's refused.
- Downloads from a page: said on the screen. Addresses with `127.0.0.1` inside a page: iOS doesn't give them to the proxy, they go to the phone itself and fail. A link in the chat with them opens, as `localhost`.
- Any page of a project can read the project's other files that aren't secret: they're one site.
- The general chat (over all projects) has no sites; topics do. No width of a desktop to choose on the phone.
- Straight over the home network, past the relay (the user, Dec 31: later, as the free way): a task of its own. Nothing here depends on the relay, so it will come by itself.

## Pictures in reports

The app has long shown `![…](path)` in a report, and nobody had told the agents. `sitePrompt` (`site_prompt.go`) tells both: the link, and one picture after a visible change, if it's easily taken. A report that lacks the link to a site its session has noted is sent back once (`unlinkedSite`). How four cheap models did: `docs/parity.md` 50.

## The code

Server: `site.go` (whose port, starting, ending), `site_cmd.go` (`lunokod site`), `site_files.go`, `tunnel.go`; the ports' owners are in `platform_*.go`. App: `Model/SiteLink.swift` (which links these are, also those written as plain text or `code`), `Net/SitePipe.swift` (the proxy and the streams), `Net/SitePlain.swift` (a page without the proxy),
`Model/Site.swift`, `Views/SitePage.swift`; `Model/SitePlace.swift` and `Views/SitePointing.swift` for places. In the background iOS takes the proxy's socket away: on return it's opened anew and the page stays as it was. Protocol: `docs/protocol.md`, Sites.

## Trying it

`tools/site.sh <dir> <port> <simulator>` in the background: a project with Vite, a built page, somebody else's port 18499, a command that fails, a relay and a server; `KBPS=400` makes the wire slow. Then the UI test `SiteLook` (`LUNOKOD_SHOTS`, `LUNOKOD_WEB=<dir>/projects/shop/web`; `SLOW=1`); `touch <dir>/stop` ends it.
`NOPROXY=1` with `SiteLook/testPage`: the web view is given a proxy that refuses, and the page comes by the second way. (With none at all the simulator opens what this Mac has on port 80.)
Before the test wait until the app's settings have `macs` (`plutil -p`), and close it: `xcodebuild` puts the app in anew, and a tie a few seconds old was lost with that.
**The simulator shares the Mac's localhost**, so a page that opens there doesn't prove that it went by the proxy: what does is "foreign: refused" on the page, whose port is open on the Mac.
Server: `TestSite*`, `TestTunnel*`, `TestTrySite`.
