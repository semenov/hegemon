# The protocol between an app, the relay and the computer (hgm-3mjprm, Dec 29)

What an app has to do to work with a Lunokod server, told so that one can be written without reading ours. The next one is to be Android (the user, Dec 29: Windows and Linux
perhaps never, "but Android will have to be made, it seems"). Written from the code of both sides, as of server API 16. What's wrong with it, and what to change before a second app: `docs/protocol-review.md`.

`TestProtocolDoc` (`backend/protocol_doc_test.go`) fails when a path, an event, a field of the main types or a relay's address isn't named here. It can't tell whether what's written is true: change this file with the code.

**Examples**: `protocol/` has what the server really sends, with invented contents, and what an app has to make of it: vectors for all the encryption, a chat with every kind of item, its events, the list and its changes, answers. The server's tests and ours read them; a new app's tests should be the third (`protocol/README.md`).

Words: **computer** is the machine with the server (`lunokod serve`; "mac" in names on the wire, also for Linux), **device** the phone, tablet or desktop app ("phone" on the wire), **relay** the server between them.
‖ joins bytes. base64 is the ordinary one with padding, base64url is without padding.

## In short

1. The device has an X25519 key of its own for each computer. It's tied once: by a link (QR code) or nine digits.
2. For each connection it opens a WebSocket to the relay, names the computer's ID, and does a handshake of two messages. From then on every message is encrypted between the device and the computer.
3. Inside are JSON requests with answers, like HTTP, and messages the computer sends by itself for what the device has subscribed to: the list of everything, and each open chat.
4. Files go around this, through the relay's store, encrypted with a key that goes in a message.
5. While the app sleeps there are only notifications, encrypted too, through the relay and the phone maker's service.

# Connection

## The relay

The address is in the link that ties a device; by default `wss://lunokod.semenov.ai`. For the HTTP paths the same host with `https`.

| Path | Who | What |
|---|---|---|
| `GET /v1/phone?id=<computer>` | device | WebSocket to that computer |
| `GET /v1/mac?id=<computer>` | computer | its own WebSocket, one for all its devices |
| `GET /v1/code/{room}` | device | `{"mac":"<computer>"}` for the digits; 404 unknown |
| `PUT`, `GET`, `DELETE /v1/blobs/{id}` | both | files, by a token the computer signed |
| `GET /v1/model/{version}/{file...}` | device | the speech model's files, by such a token; `Range` works |
| `POST /v1/push` | computer | a notification for a device |
| `POST /v1/computer/{op}` | computer | `signin`, `account`, `signout`, `erase`, `devices`, `code`: its email, the digits' room |
| `POST /v1/computer/name` | computer | only servers up to 0.1.1: a name for a project |
| `POST /v1/signin/{op}` | web page | `look`, `confirm`: the link in the sign-in letter |
| `POST /v1/report` | device | "Report a problem": a letter to us (Reports) |
| `GET /v1/about` | computer | what this relay can (The relay's word of itself) |
| `GET /healthz` | anybody | `{"ok":true}` |
| `GET /{$}`, `GET /pair`, `GET /signin`, `GET /privacy` | browser | pages: about, open the link in the app, confirm the email, the privacy policy; `?lang=en` or `ru`, else the browser's |
| `GET /install`, `GET /dl/{version}/{file}` | terminal, the app for Android | the installer, the released servers, the app's file |
| `GET /android`, `GET /.well-known/assetlinks.json` | browser, Android | how to install the app; which app may open `/pair`. 404 until it's released |

An app needs `phone`, `code`, `blobs` and, for dictation, `model`. The rest of this section is for them; the computer's side is at the end of the document.

**The device's socket.** One binary WebSocket message is one encrypted message, both ways. No subprotocol, no headers. At most 4 MB a message, or the connection is closed.
The relay pings every 25 s and drops who doesn't answer in 15 s. Close codes:

- **4404** the computer isn't connected ("mac offline", "mac went offline"). Not an error of the app's: say that the computer is off or asleep, and go on trying.
- **4429** too many devices of this computer are connected (32).
- **Say the first message of the handshake at once.** Until the computer's `welcome` a connection is a stranger to the relay (`docs/devices.md`, A computer's places): messages of 8 KB at most, four of them, 25 s from connecting, and when very many come it may be cut with no code. Connect again.
- 1000 "closed by mac": the computer closed this device's channel, and said why before (below).
- HTTP 400 instead of a socket: the ID isn't 32 hex digits. 429 with `Retry-After`: too many connections from this network.
- A connection cut with no code: the device was more than 16 MB behind, or the network broke. Connect again.

**What the relay sees**: the computer's ID; in the handshake, which is in the open, the device's permanent public key, the app's version and, when it's tied, the device's name and kind; when and how much is sent, the addresses on the network. It never sees a message,
a file's contents or name, or a notification's text.

**An error of its HTTP paths** is `{"error":"<English>","code":…}`: `bad_request` 400, `forbidden` 403 (the token), `not_found` 404, `refused` 409, `gone` 410, `too_big` 413, `too_many` 429, `not_ready` 503 (the computer isn't connected, or the relay hasn't what it takes),
`full` 507, `failed` for the rest. A relay from before Dec 31 gives no code: the status says the same.

**Reports.** `POST /v1/report`, no token, so that it works with no computer: `{"id","words","mail"?,"attached"?}` → `{"ok":true}`. `id`: 32 random hex digits, the same when the same report is sent again (it's taken once). `words`: what the person wrote, up to 8000 characters. `mail`: where to answer.
`attached`: versions and logs, just as the person was shown them, with no names, paths or messages. All together up to 256 KB. 400 something's wrong with it, 413, 429, 507; 404: a relay from before it. The relay reads this: it's the one thing an app sends it in the open, so only on the person's own tap.

**The relay's word of itself**, `GET /v1/about` → `{"api":1,"can":["files","model","digits","report","erase","mail","apple_live","apple_push"],"frame":4194304,"apps":{"ios":"0.3.1"}}`. The computer asks as it connects and tells its devices in `GET /api/version`, so an app needn't. `can`: `mail` it can send letters, `erase` it can delete an email whole, `apple_push` and `google_push` notifications by Apple and by Google, `apple_live` the lock screen and the widget on an iPhone (Notifications);
`frame` the longest message in bytes; `apps` the version last released of each app. 404: a relay from before Dec 31.

## Tying a device

**The link**: `lunokod://pair?relay=<wss address>&mac=<ID>&key=<base64url, 32 bytes>&secret=<base64url, 16 bytes>&name=<the computer's name>`. The QR code has it as a web page, `https://<relay>/pair#<the same query>`
(what's after # never reaches the server; the page opens the app). Good for 10 minutes and one device; up to five at once.
`mac` is the computer's ID, 32 hex digits; `key` its permanent X25519 public key; `secret` is what proves that this device saw the code.

An app has to check it, since anybody can write such a link: the relay is `wss://<host>` with no path; the ID is 32 hex digits; when a link was opened (not scanned or typed) through a relay that isn't Lunokod's own, ask and name the relay;
**when this computer is known already and the key or the relay differ, always ask** (`docs/devices.md`, Links and errors).

The device makes an X25519 key pair for this computer, keeps the private one in the system's safe place, not in backups, and connects with `pair` instead of `hello` (next section). Then it keeps: relay, ID, key, name. The secret isn't needed again.
Tied anew with the same key, it stays the same device.

**The digits**: `481 052 937`; the last six are the secret, all before them the room (three or more). `GET /v1/code/481` gives the ID. Then on `/v1/phone?id=<ID>`, unencrypted JSON messages, bytes in base64:

| | |
|---|---|
| device → | `{"t":"code","room":"481","share":Ya}` |
| ← computer | `{"t":"code","share":Yb}` |
| device → | `{"t":"proof","proof":HMAC-SHA256(k1, "device")}` |
| ← computer | `{"t":"link","box":nonce ‖ ciphertext ‖ tag}`: the link above, ChaCha20-Poly1305 with k2 |

It's CPace on P-256 with x-coordinates only (32 bytes each), so that a relay in the middle can only guess, and three wrong guesses end the code:

- `ctx` = "hegemon-code-v1". The generator's x: for a counter byte 0, 1, 2…: SHA-256(ctx, the secret's six digits, the room, the ID, each as text with its length before it as a big-endian u16; then the counter), the first that is on the curve; its y is the even one.
  `TestCodeVector` (`backend/code_test.go`) has the precise bytes: go by it. A share that isn't on the curve is refused.
- `Ya` = x(a·G), `Yb` = x(b·G), `Z` = x(a·b·G). Salt = SHA-256(ctx ‖ Ya ‖ Yb). k1, k2 = HKDF-SHA256(Z, salt, info "proof" and "link"), 32 bytes.
- An error comes as `{"t":"error","code":…,"error":…}`. Then the device ties itself with the link as if it had scanned it, over a new connection.

**In the same network** the link has `at=<port>,<address>,…,<name>.local` too: tie the device there first (Directly, below), so that it works without the relay.

## The handshake

Two JSON messages in the open, the device first; `key`, `eph`, `proof` in base64:

```json
{"t":"hello","key":"<device's permanent public key>","eph":"<a key for this connection>","compress":["deflate"],"parts":true,"client":"android","app":"0.1.0","api":1}
{"t":"pair","key":"…","eph":"…","compress":["deflate"],"parts":true,"client":"android","app":"0.1.0","api":1,"name":"Anna's phone","kind":"android","proof":"…"}
{"t":"welcome","eph":"<the computer's key for this connection>","name":"studio","api":15,"run":"k3j9…","compress":"deflate","parts":true}
{"t":"error","code":"not_paired","error":"not paired"}
```

- `kind`: `iphone`, `ipad`, `mac`, `android`, `linux` (the window there). `name`: 40 characters at most, and a second "Anna's phone" becomes "Anna's phone 2". `proof` = HMAC-SHA256(secret, "hangar-pair-v1" ‖ key ‖ eph).
- `client` is which app this is, `ios` (the iPad too), `mac`, `android`, `linux`: a new app takes a name of its own, `a-z`, 16 at most. By it the computer knows which numbers and which releases are its (Versions). Without it (apps from before Dec 31) the computer goes by the device's kind.
- `api` in the welcome is what the server can do, in the hello what the app can show (Versions). `run` is new with each start of the server. `compress` is there only if the computer takes it.
- **Errors** by their `code`: `not_paired`, the device was removed: say so, stop trying, offer to tie it again. `app_too_old`: the page that says to update the app (Versions). `pairing_over`: the link is used up or older than ten minutes. `wrong_digits`. `bad_handshake`: something in it can't be read. `failed`.
  Any other: show `error`, a sentence in English. A server from before Dec 31 gives no `code`: there "not paired" is the first, and what begins with "This app is too old" the second; both sentences stay as they are.
- Give up after 15 s.

**Keys**: IKM = DH(device permanent, computer permanent) ‖ DH(eph, eph) ‖ DH(device eph, computer permanent), each X25519, 32 bytes, from the device's side.
Salt = SHA-256("hangar-v1" ‖ device key ‖ device eph ‖ computer eph). Two keys by HKDF-SHA256, 32 bytes: info "phone→mac" for what the device sends, "mac→phone" for what it receives (UTF-8, with the arrow U+2192).
Whoever holds only the relay can't make them; an old connection can't be read with permanent keys stolen later. The words "hangar" and "tower" stay: they're in the keys, not a name to show.

**A message**: nonce ‖ ciphertext ‖ tag, ChaCha20-Poly1305 without additional data. The nonce is 4 zero bytes and a 64-bit big-endian counter, from 0, one for each direction. The receiver takes only a counter that isn't lower than the next expected one: decrypt each message once and in order.
With `deflate` agreed, the plaintext begins with a byte: 0, the rest is as it is; 1, the rest is raw DEFLATE (no zlib header; `Inflater(true)` on Android). An app may always send 0. Without `deflate` that byte isn't there.

**Parts** (since Dec 31), if the hello has `parts` and the welcome too; only with `deflate`. A long message goes in several frames: 2, a part and more follow; 3, the last part. What follows these bytes, put together, is the message with its own first byte (0 or 1).
- To the device: in parts of 32 KB, one message after another; only `{"t":"got"}` may come between. Any part counts as a sign of life, and an answer behind a long message isn't late while parts come. The app may refuse more than 64 MB.
- From the device: its parts up to 32 KB (ours 16), 48 MB in all, one long message at a time; short ones may go between. The computer says `{"t":"got"}` for each part. No more than a few without it (ours 4), or pings and short messages wait behind for minutes.
- Without `parts` a message is one frame, 4 MB at most. An app with pictures needs parts: over 30 KB/s a picture in one frame looks like a dead connection to everybody. Why: `docs/bad-network.md`.

**When the computer closes the channel** (the device was removed, a frame it couldn't read) it says so sealed, `{"t":"error","code":"not_paired","error":"not paired"}` with no `id`, then the same in the open for old apps, then closes. After the handshake only the sealed one counts; the open one may be anybody's, so it's a lost connection.

## Directly

A computer in the same network can be reached past the relay (since Dec 31). `direct` in `GET /api/version` is `{port, at: [private IPv4 addresses, then perhaps a <name>.local]}`, absent if it doesn't listen; keep it for the next time. Take only private addresses and `.local` names from a link.

- `ws://<address>:<port>/v1/phone`, one WebSocket for this device. The handshake, the encryption and all messages are the same. The hello or `pair` has one more field, `to` = the first 16 bytes of SHA-256("hegemon-direct-v1" ‖ the computer's ID as text ‖ `eph`), base64. Without the right one the connection ends without a word: it's another computer, or not for you.
- The first message within 10 s. No digits here (`code`): they need the relay. 429: too many that haven't said who they are.
- **The welcome isn't proof that it's the computer**: anybody at that address can say it, and answer pings. Send `{"id":0,"method":"GET","path":"/api/version"}` right after it, sealed, and take the direct way, or a tying by it, only when a sealed answer has opened, within 3 s. Otherwise close it and go by the relay; tying, with the same `pair`, and if that says `pairing_over`, once with `hello`: the computer may have taken the device and only its answer was lost. The counters go on from there.
- The computer waits 20 s for the first sealed message, which may be 64 KB at most; the hello 8 KB. After it there's no limit of time.
- `not_paired` said here isn't proof, it comes before the encryption: believe it only if the relay can't be reached.
- Files: `url` in the answers to `POST /api/uploads` and `…/file` leads to the computer itself then, by http. The same requests, nothing else to do.
- Which way, and going from one to the other: `docs/devices.md`, Directly. Subscribe anew after it, with `after`; `run` and `key` hold for both ways.
- Notifications go through the relay always.

## A browser on the computer itself

The page the server gives at `http://127.0.0.1:47434` (`backend/web.go`, `docs/web-app.md`) has a door of its own, `ws://127.0.0.1:47434/door`, for that page alone: `Host` and `Origin` must be its. No relay, no handshake, nothing leaves the computer. Text messages, JSON.

- The computer: `{"t":"who","nonce":"<hex>"}`. The browser within 10 s: `{"t":"me","key":"<P-256 point, 65 bytes, base64>","sign":"<ECDSA with SHA-256, r‖s, base64>","ticket"?}`, signed over `hegemon-web-v1\n<nonce>\n<origin>`. `ticket` is the word from the link of `lunokod web`, needed once.
- `{"t":"welcome","name","api","run","system","version","page"}` (`version`: of Lunokod there, empty when built from the sources; another `page` than before: load the page again), or `{"t":"no","why":"unknown"|"ticket"}` and the end.
- Then requests and subscriptions as below, unpacked. Only what's in `webCalls`; the rest is 403. `PATCH /api/settings` takes only `model`, `effort`, `push_done`, `stay_awake`, `pace`, and `PATCH /api/chats/:id` only `model`, `effort`, `go_on`.
- `GET /api/devices` → `{computer, devices}`, without the account. `POST /api/unpair` takes off the browser that asks, no other; its connection ends.
- Files as below (Files), by addresses of the same origin, `http://127.0.0.1:47434/v1/blobs/<id>`, with the words the requests give. `Origin` must be the page's; only a GET may be without one.

**From another device** the same page, at an address of its own, is a device like the others: the relay, the handshake, digits or a link, with `"client":"web"` and `"kind":"browser"`. The computer gives it only what's in `webCalls` and `POST /api/unpair`, else 403, and no sites (`tun`). Dictation too, but `DELETE /api/hearing`, removing a model, is only for the page on the computer (`webHere`). Unseen for 90 days it's off the list.
The relay lets a page in only from its `WEB_ORIGIN`: `Origin` on `/v1/phone`, CORS on `/v1/code` and `/v1/blobs`. Without it no page at all. Apps say no `Origin`.

## Staying connected

- **One connection a computer.** When it breaks: again after 0.5 s, doubling to 3 s, while the app is in front, and at once when the network changes. An opening that hangs gets another beside it every 4 s, the first to come through is taken; 15 s for all. Then subscribe again (below): what was missed comes by itself.
  **All subscriptions on one connection**, none repeated over another by itself: broken in the middle, begin with the list again. Ours (till Dec 31) sent the chat's once more over the new one, said "connected", and the list stood still until the next break (hgm-eyszqm; `subscribeAll` in `Store.swift`, `LostTests/testBreaksWhileSubscribing`).
- Before a request on a connection quiet for 12 s ours sends a ping and waits 4 s; phones hold on to dead sockets for minutes. While the app is in front it also asks `GET /api/version` every 15 s, and pings when an answer being written says nothing for 4 s.
- **The relay answers pings for a computer that isn't there.** A request without an answer for 8 s, and nothing else from the computer: ask it `GET /api/version`, and after 6 s of silence open a new connection; then it's known.
- A message that couldn't go for want of a connection goes again by itself with the same `client_id`, for 10 minutes; ours waits on the phone's disk (`docs/bad-network.md`).
- A few seconds without a connection aren't worth a word on the screen: ours waits before it says so.
- **In the background** ours stops asking and doesn't reconnect; iOS freezes it and the socket dies by itself, and notifications take over. Android may leave the process running: there the app has to close the socket itself, or everything goes on being sent to a screen nobody looks at.
  Nothing in the protocol needs a service that holds a connection.
- Several computers: each its own key, connection and state. The one on the screen is subscribed (going over to another: `UNSUB`); the others are asked `GET /api/version` for what waits there.

# Requests

`{"id":7,"method":"POST","path":"/api/chats/3f2a…/messages","body":{…},"key":"<UUID>"}` → `{"id":7,"status":200,"body":…}`. `id` is a number of the app's own, new for each request on a connection; answers come in any order. Queries are in the path, percent-encoded.
What the computer sends by itself has `t` and no `id`.

- **Status**: 200 done; 400 the request is wrong; 404 no such thing, *or* no such call; 409 not now, or not here, with why; 413 too big; 500, 502, 503 something broke. An error's body is `{"error":"<a sentence in English>","code":…}` (Errors).
- Most changes answer `{"ok":true}`, and what they changed comes through the subscriptions. Those that say otherwise are marked in the tables.
- Give up after 20 s; 40 s where the agent is waited for, 300 s with files.

**Errors.** `error` is for the person, translated by the app (Languages); it may be put better any day, so never go by it. `code` is for the app, and keeps its meaning:

| `code` | Status | |
|---|---|---|
| `unknown_call` | 404 | the server is older than this call: say "Update the computer" |
| `no_model` | 409 | the computer has no speech model: offer to download it there (Dictation on the computer) |
| `not_found` | 404 | no such thing, or not any more |
| `busy` | 409 | the agent is at work on it: stop it first, or try again |
| `refused` | 409 | not now, or not here; `error` says why |
| `bad_request` | 400 | |
| `forbidden` | 403 | a file that may hold keys, or that may not be read; to everything but `/api/unpair`, a device whose access is limited (`docs/hosts.md`) |
| `already_read` | 409 | the agent has the message, so it can't be taken back (`takeback`): say so |
| `no_consent` | 409 | the words would go to an agent the user hasn't agreed to (`POST /api/inbox/answer` with `agents`): nothing was passed on, keep them and ask |
| `over` | 409 | the question was answered or taken back before this answer from a notification came: say so, don't repeat |
| `too_big` | 413 | |
| `failed` | 5xx | something broke, or what it takes doesn't answer |

More may come: go by the status then. A server from before Dec 31 gives none; there "no such call: " at the beginning of `error` is the first one, and it stays so.

**Sending again.** When the connection breaks before the answer, the app can't know whether it was done. So every request but a GET carries a `key`, new for each action and the same when it's repeated. The server keeps an answer 10 minutes, by device and key, and gives it again instead of doing it twice.
It keeps them in memory: repeat only if the new welcome's `run` is the same as before, else show that it isn't known. Always safe to repeat: GET, SUB, UNSUB, `/read`, `/api/push`, `/api/screen`, `/api/device`, and whatever has a `client_id`, which is kept with the chat on disk.

`client_id` is a UUID the app gives to a message, an answer or a task. The message's item is then `u-<client_id>`: that's how an app that shows the message at once finds its own among what comes.
A message under the ID of one that's there and `failed` is sent anew, in its place and at the chat's end (`del`, then `put`). `text` and `client_id` are enough then: pictures, files and secrets are taken from the failed one; 409, if they aren't there any more or it's too old. Under the ID of any other: 200, nothing is done.

## The computer, devices, account

| Request | Body → answer |
|---|---|
| `GET /api/version` | → `{api, name, system, waiting, unread, working, version?, newer?, newer_why?, ready?, app_api, can, app_version?, relay?, direct?, host?, member?}` (Versions; Directly). `host`: this computer's ID, `member`: whose the asking device is (People and computers). Also the check that all is well |
| `GET /api/log` | → `{log}`: the server's log for a report of a problem, without names, paths and words, up to 50 KB (`can`: `log`) |
| `GET /api/devices` | → `{computer, kind, account: {mail?, computers?, erase?, waiting?: {mail, check, until}}, devices: [{id, name, kind?, added, last_seen, online?, me?, app?, old?, member?}]}`: `me` is the one that asks, `old` its app is to be updated |
| `PATCH /api/devices/:id` | `{name}` |
| `DELETE /api/devices/:id` | takes it off; its connection ends at once |
| `POST /api/device` | `{kind, can: [names]}`, after each connection: what it runs on, and what this app can (Versions) |
| `POST /api/pairing` | → `{id, link, digits?, until}`: to add another device from this one; `DELETE /api/pairing/:id` takes the code back |
| `POST /api/account` | `{mail, lang}`: sends the letter; `DELETE /api/account` signs this computer out; the email goes with its last one. The state is `account` in `GET /api/devices`; `check` is the number that the letter's page shows too |
| `GET /api/account` | the state, asked of the relay now; 502 if it can't be: `{mail?, computers?, erase?, waiting?}`. `computers`: how many are signed in with the email; `erase`: it can be deleted whole |
| `POST /api/account/erase` | `{mail}`, the one the person confirmed: deletes it from the relay for all its computers. Chats and tied devices stay. Offer it only with `erase`, and say `computers` first, from `GET /api/account` |
| `POST /api/push` | `{kind, token, env, lang}`: where this device's notifications go, on each connection |
| `POST /api/screen` | `{chat}`, `{task}`, `{entry}` or `{}`: the page on top, about which no notification is sent (Notifications). With `screen` in the server's `can` |
| `POST /api/unpair` | this device leaves; the connection ends after the answer |
| `PATCH /api/settings` | `{model?, effort?, push_done?, stay_awake?, pace?}` → the settings. `pace` `{<agent>: {even?, cap?}}`: how much of its week and month tasks may use (`docs/pace.md`). An agent named is set whole, the others stay; absent before Dec 31: show nothing of it |

## Agents and models

| Request | Body → answer |
|---|---|
| `GET /api/models` | → `[{value, resolvedModel, displayName, description?, overflow?, engine?, levels?: [{id, model?}], level?}]`. Ask again when the list's `models` changes |
| `POST /api/agents` | asks all agents anew → the list's `agents` |
| `GET /api/agents/setup` | → `{setups, signin, agents}`: installing and signing in as they go: `{agent, kind: install\|signin, state: working\|open\|done\|failed, url?, code?, until?, browser?, error?, detail?, began}` |
| `POST /api/agents/:id/install`, `POST /api/agents/:id/signin` | begins it; `signin` takes `{here}`, whether the person sits at the computer. `DELETE /api/agents/:id/setup` calls it off |
| `GET /api/commands?project=` | → `[{name, description, argumentHint}]`: slash commands |

## Projects and their files

| Request | Body → answer |
|---|---|
| `GET /api/projects` | → `[{name, project_id?, description?, modified, last_chat, chats, git, archived?, pinned?, chat?, path?, connected?, folder?}]`. `project_id`: People and computers. Ask again when the list's `projects` changes |
| `POST /api/projects/:id/pin`, `POST /api/projects/:id/archive`, `POST /api/projects/:id/rename` | `{pinned}`, `{archived}`, `{name}`. Here and below `:id` is the project's name, percent-encoded |
| `POST /api/projects/:id/describe` | → `{description}`, written by an agent |
| `GET /api/projects/:id/folder` | → what deleting would take: `{path, trash?, exists, deletable, bytes, git, changed, unpushed, no_remote?, connected?, closed?, repos?}` |
| `DELETE /api/projects/:id` | to the Trash |
| `GET /api/projects/:id/repos` | the repositories it lies around (`docs/workshop.md`) |
| `GET /api/projects/:id/files?path=&path=&rev=` | folders' contents, several at once: `{path, gone?, entries: [{name, dir?, size?, ignored?, quiet?, secret?, link?, out?}], more?}` |
| `GET /api/projects/:id/changes?rev=` | git: branches and what isn't committed; the same `rev` back means nothing new |
| `GET /api/projects/:id/file?path=&since=&from=&rev=&open=&was=` | a file, 256 KB of text at a time: `{name, kind: text\|picture\|pdf\|binary\|secret, type?, size, rev, same?, changed?, text?, next?, data?, marks?}`. `open=1` for one that may hold keys, after asking |
| `GET /api/projects/:id/find?q=` | files by name |
| `GET /api/projects/:id/raw?path=` | the file itself, through the relay's store → as `GET /api/chats/:id/file` |
| `GET /api/places`, `POST /api/places`, `GET /api/folders`, `POST /api/projects/:id/place` | connecting folders from elsewhere. No app uses them: `lunokod add` does it (`docs/places.md`) |

## Chats and topics

| Request | Body → answer |
|---|---|
| `POST /api/chats` | `{project, create?, model?, effort?, idea?, repos?}` and a message's fields → the chat's row, with `id`. `idea:true` with no project: a new one, named after the message. `create`: this name, if there's no such project. If the project has a chat already (another device was first), the message goes to it and its row comes back; `model` and `effort` are then nothing to it |
| `POST /api/topics` | a message's fields and `{model?, effort?, about?: {chat, item, part?}}` → the row |
| `GET /api/topics?q=` | those found, the older ones too |
| `POST /api/chats/:id/messages` | `{text, client_id, images?: [{data, media_type, thumb}], files?: [{blob, key, name, size}], secrets?: [text], shared_secrets?: [0], answers?, shown?, task?}` → `{ok, id}`. `task:true`: written as a new task somewhere else than in the chat (the screen of all tasks): the agent is told to add it as one, no question of the chat's is taken for answered, and the chat stays unread. In `POST /api/chats` it goes to a project whether it has a chat or not |
| `POST /api/chats/:id/takeback` | `{item}`: a message with `takeable` leaves the chat (`del`) before the agent has read it → `{ok}`; also when it's gone already, so asking again is safe. 409 `already_read`: too late, nothing has changed; 502, 504: the agent didn't answer, the message stays. The words and what was attached are the app's to put back into the box: fetch what it lacks first, pictures by `image`, files by `file` with the file's name as `src`; secrets can't be fetched, so don't offer it without them |
| `POST /api/chats/:id/interrupt` | stops the answer. `POST /api/chats/:id/stoptask` `{task}`: one thing in the background; `GET /api/chats/:id/bgoutput?task=` → `{output}` |
| `POST /api/chats/:id/answer` | `{request_id, allow, answers?, message?}`: to an `ask` item |
| `POST /api/chats/:id/question` | `{id}`: put a question away unanswered |
| `POST /api/chats/:id/comment` | a message's fields and `{question}`: a word under a question; `GET /api/chats/:id/comments?item=` or `?todo=` → `{comments}` |
| `PATCH /api/chats/:id` | `{model?, effort?, go_on?, title?}` → the row. `go_on`: the new agent takes up what broke off |
| `POST /api/chats/:id/read` | seen, on whatever device |
| `POST /api/chats/:id/reset` | "Start fresh" |
| `POST /api/chats/:id/goon` | go on with what the last answer broke off: after signing the agent in, or where its turn has `cut` |
| `POST /api/chats/:id/dontgoon` | not by itself once the limit is back: the turn's `goes_on` goes |
| `POST /api/chats/:id/archive`, `POST /api/chats/:id/pin`, `POST /api/chats/:id/rename` | `{archived}`, `{pinned}`, `{name}`: of its project, as above |
| `DELETE /api/chats/:id?trash=1` | the chat, with `trash` its project's folder too; `GET /api/chats/:id/folder` first, as a project's |
| `GET /api/chats/:id/search?q=&before=` | with `chat_search`. The messages of the whole chat that have every word (ё as е), 40 at a time, the latest first → `{found: [{id, ts, mine?, by?, found}], next}`: `mine`, the user's own; `by`, an Author, if neither the user nor the chat's agent wrote it; `found`, the words around; `next`, not empty: the `before` of the next 40. The steps, talk between agents in its cards and news of the tasks aren't searched |
| `GET /api/chats/:id/around?item=` | with `chat_search`. The conversation around an item, however old → `{items, earlier, later}`, how many messages are left on each side; `?before=<item>` and `?after=<item>` instead of `item`: what goes on from there |
| `GET /api/deleted` | the deleted ones, the latest first: `[{id, name, topic?, at, tasks?, folder}]`; `folder`: `trash`, `there`, or `gone`, then it begins with an empty one. With `deleted` in the server's `can` |
| `POST /api/deleted/:id/restore` | the chat back with its folder and tasks → its row, perhaps under another name, or as a topic (`docs/storage.md`) |
| `GET /api/chats/:id/earlier?before=<item>` | → `{items, earlier}`: what was before, `earlier` counts what's still left |
| `GET /api/chats/:id/image?item=&n=&small=1` | a picture of a message or a tool's result, whole: `{data, media_type}`; `small`: at most 800 px on its longer side, for the chat (a server from before sends the whole one). The same item and number are always the same picture, so it can be kept |
| `GET /api/chats/:id/picture?item=&src=` | a picture an answer shows by `![](src)`, the same shape |
| `GET /api/chats/:id/file?item=&src=` | a file an answer links to → `{url, key, token, del_token, name, size}` (Files) |
| `GET /api/chats` | all rows; no app uses it, the subscription has them |

## Tasks

They belong to a project's chat; `:id` is that chat's.

| Request | Body → answer |
|---|---|
| `POST /api/chats/:id/todos` | a message's fields and `{auto?, readonly?}`: a new task. Only our tests do so: in the app one writes to the chat |
| `PATCH /api/chats/:id/todos` | `{id}` and one of `text`, `follows`, `auto`, `readonly`, `alone`, `model` with `effort`; 409 while it's being done |
| `DELETE /api/chats/:id/todos?todo=` | |
| `POST /api/chats/:id/ordertodos` | `{ids}`: those not begun, in their order |
| `POST /api/chats/:id/starttodo` | `{id}`: now, or next |
| `POST /api/chats/:id/canceltodo`, `POST /api/chats/:id/restoretodo` | `{id, reason?}`; `{id}` |
| `GET /api/chats/:id/undo?todo=` | API 16. What would happen if a finished task's changes were taken out of the project, or, once they're out, put back: `{back?, why?, files?, add?, del?, kept?, clash?, pushed?, after?, next?, left?}` (Undoing, below the table) |
| `POST /api/chats/:id/undotodo` | `{id, back?}`: do it. `{id, back?, agent: true, text, client_id}`: its agent does it, `text` is the person's word to it. `{id, drop: true}`: not after all, while it waits. → `{state: done | waits | agent | dropped}`; 409: it can't be done as it was shown, nothing was touched |
| `GET /api/chats/:id/request?todo=` | with `requests`. What of a finished task would be sent to its repositories' servers for review, and what the reviewers wrote: `{repos, remarks?}` (Review, below the table). It asks those servers, so it takes seconds |
| `POST /api/chats/:id/requesttodo` | `{id, heads: {<repo>: <head>}}`: they go, exactly as they were shown → `{requests}`; up to some minutes. `{id, over: true}`: the review is over. `{id, pass: true, text, client_id}`: the remarks go to the task, which goes on. `{id, fix: true, text, client_id}`: the task puts right what's in the way (`agent`). 409: not sent, and why |
| `POST /api/chats/:id/answertodo` | a message's fields and `{id}`: the answer it waits for. `POST /api/chats/:id/answerwith` is the same |
| `POST /api/chats/:id/saytodo` | the same fields: a word about it that decides nothing by itself |
| `POST /api/chats/:id/auto` | `{on, at_once?}`: the queue goes or stands, how many at once, 1 to 12 (to 3, then 6 until Dec 31: `most` of `/parallel` says it; `two`: before there was a number) |
| `GET /api/chats/:id/parallel` | → `{most, why}`: how many can go at once with this server, and why only one goes at a time |
| `GET /api/chats/:id/session?todo=&before=` | → `{items, earlier, sessions, active, seq, state}`: the talk of a task that has no `room` |
| `GET /api/chats/:id/taskchanges?todo=` | files it changed; `GET /api/chats/:id/taskfile?todo=&repo=&branch=&path=&from=&rev=&open=&side=` → one of them as a diff |
| `GET /api/tasks?project=&status=&key=` | `key=t-k7f3xq` → a list of one, with `chat` and `project`: how a task's number becomes a page. Also `status` and `updated` (unix ms), as it's stored: how it stands says `stage` |
| `GET /api/tasks/names?since=` | `task_names` (Jan 2, 2027): `{names: {key: title}, at}`, all tasks, finished ones too; `since`, the `at` of the answer before: only those changed from then on. What an app shows in place of a number |
| `GET /api/tasks/history?q=&project=&before=&after=&open=` | finished ones by pages; searched, also those still open with `open`, and `found`: the words around what was looked for |
| `GET /api/tasks/days?tz=&q=`, `GET /api/tasks/stats?tz=&days=&week=` | how many a day; how long they take. `tz` is a name, `Europe/Berlin` |
| `GET /api/tasks/usage?days=&tz=&by=&offset=` | API 14. Token usage grouped by `pool`, `model`, `project`, `task`, `chat` or `purpose`. Each is also an exact filter (`@none` for absent, last on every page and not counted in `offset`). Days start at 05:00 like stats. 0 takes all. |
| `GET /api/tasks/feed?after=` | → `{rows, next}`: what happened, the latest first |
| `GET /api/tasks/:id/file?src=`, `GET /api/tasks/:id/picture?src=` | as a chat's, for a link in a task's result |

**Review** (`GET …/request`): `repos`: `[{repo, to?, base?, branch?, title?, text?, commits?: [{hash, subject}], secret?, private?, update?, trouble?, agent?, head?, request?}]`. It can go if there's `head` and no `trouble`: show where to, the words and the commits, and send `head` back with the person's yes; nothing else may send it.
`update`: the request is there, only `commits` are new. `secret`: files that may have keys in them; `private`: commits that name Lunokod or the task. `trouble` is a text of the server's; with `agent` the task can put it right. `request` as in the task. `remarks`: `[{repo, at, by, text, where?}]`, strangers' words: plain text, never Markdown with pictures.

**Undoing** (`GET …/undo`): `back`: the changes are out, so it's about putting them back. `files`, `add`, `del`: how many files change, and lines; `kept`: files where others' later work stays; `pushed`: it was sent to another repository, where nothing changes by itself;
`after` `{key, name}`: it's done once this one is merged; `next` `[{key, name}]`: tasks that go on from it; `left`: repositories where its work stays on a branch. With `why` it can't be done by the computer: `nothing` (none of it is there), `busy` (a merge or rebase in the folder), and those its agent can sort out:
`changed` and `open` (the same places changed since; not committed), `shared` (one commit with other tasks), `mixed`, `gone`, `many`; `clash`: the files in the way, or the tasks' numbers. Say before the button that what was installed, deployed, sent or made outside the project stays.

Usage returns `{since,gap,total,service?,rows,more,limits}`. Collection began at `since` (ms), `gap` marks a storage failure. Total, its service subtotal and each of up to 100 rows are `{name,n,values,known}`. Of n observations, known[k] reported values[k] (their sum). Token counts are total, input including read and write (write5m and write1h are subsets), output including reason. search counts web searches. estimate is Claude at API rates, usd what OpenRouter took, until Dec 31. Missing means unknown. Limits are the account's windows now, whatever the period and the filters, each `{pool,plan?,group?,minutes?,used,resets?,at,state,ends?,lately?,slower?,old?}`, used a fraction and times seconds, `at` when it was measured. `state` is the forecast (since Dec 30, absent before): `lasts`, `tight` or `short` at the window's average pace (short has `ends`, when it runs out), `full`, `unused`, `early` (too little of the window has passed), `stale` (measured too long ago), `over` (has reset, not measured since), `unknown`. `lately`: when it runs out at the pace of the last day, though the average says it lasts; `slower`: the average says short, the last day's pace would do.

**A task's talk** is a chat of its own, the task's `room`. Of the calls above it takes `messages`, `interrupt`, `stoptask`, `bgoutput`, `read`, `earlier`, `image`, `file`, `picture`; the rest is 409. **A topic** takes those and `takeback`, `answer`, `question`, `search`, `around`, `reset`, `folder`, `goon`, PATCH and DELETE.

## Schedules

Tasks by the clock (`backend/schedules.go`). All come with the list, whole, under `schedules`; made only by words in a chat.

| Request | Body → answer |
|---|---|
| `PATCH /api/schedules/:id` | any of `title`, `text`, `paused`; the time as a whole: `at` with `days` or `dates`, or `once`. 409 with why: `once` is past, no such day |
| `DELETE /api/schedules/:id` | its tasks stay |
| `POST /api/schedules/:id/run` | now, out of turn → `{ok, task?}`; 409 while its last run isn't over |

A schedule: `{id, chat, project, title, text, at?, days?, dates?, once?, next?, paused?, readonly?, runs}`. `project` is empty for the chat over all projects. `at`: `["09:00"]`, by the computer's clock; `days`: 1 is Monday, 7 Sunday; `dates`: of the month, 31 is the last day of a shorter one; neither: every day. `once` (unix ms) instead of these three: it's gone after its time. `next`: unix ms, none while `paused`.
`runs`, the latest first: `{due, at, task?, key?, stage?, over?}`: when it was to be and when it was (later, if the computer slept), its task and how that stands now; `over`: passed over, since the task with this key wasn't finished. In the chat over all projects a run is a message `from` "On schedule" and has no `task`.

## Sites

API 15. What a project shows in a browser: a server on the computer's localhost, or a page that lies in its folder (`docs/site.md`).

| Request | Body → answer |
|---|---|
| `GET /api/site?chat=&port=` | → `{state, port, command?, dir?, agreed?, output?}`. `state`: `running`; `stopped`; `starting`; `failed`, with the program's last words in `output`; `busy`, another program has the port. `command`: how it can be started, absent if nobody has told. `agreed`: the user has started this command before, so start it without asking. Ask again every minute while the page is open: a site nobody asks about or is connected to is ended after 15 |
| `GET /api/site?chat=&src=&task=` | a page linked in a chat or, with `task`, in a task's report; `?project=&src=` one by its path in the project → `{state: "page", page, copy?, path}`; 409 if it isn't in the project |
| `POST /api/site` | `{chat, port, command}`: start it, with the `command` that the user was shown → the state. 409 if it's another one by now |

**The bytes** go in messages of their own, on the same connection as all else (ours opens a second one for them, so that a big file doesn't hold up the chats). A message has `tun`, the stream's number, new for each stream on the connection, from 1, and one of:

| | |
|---|---|
| `{"tun":1,"open":{"chat":"…","port":5173}}` | device: connect to the project's port. Or a page: `{"chat":"…"` or `"project":"…","page":"dist/index.html","copy":2}` with what `GET /api/site` gave; there HTTP is answered from the project's files, the address's path being the path in the project |
| `{"t":"tun","tun":1,"ok":true}` | computer: it's connected. Bytes may be sent before that |
| `"d":"<base64>"` | bytes, both ways, 32 KB at most at once; `"z"` instead: the same as raw DEFLATE, only from the computer |
| `"got":32768` | both ways: so many bytes were passed on. **Neither side sends more than 256 KB of a stream that aren't acknowledged so**, or the stream is ended |
| `"end":true` | the stream is over, both ways; what came before it is still passed on. If it never opened, `"why"`: `stopped`, nobody listens there; `refused`, it isn't the project's or there are 64 already |

Ours has a SOCKS5 proxy on the phone's own loopback, with a password, for the web view alone; it takes only `localhost`. So the page has its real address, and WebSockets work.

## Inbox, dictation, uploads

| Request | Body → answer |
|---|---|
| `GET /api/inbox?before=<id>` | → `{rows, more}`: what's over, the latest first; no rows if that entry isn't kept any more (the last 500 are); what's open is in the list |
| `GET /api/inbox/entry?id=` | → `{entry, item?, comments?}`: a notification leads there |
| `GET /api/inbox/picture?id=&p=&small=1` | a question's picture: `id` the entry's, `p` the picture's (Inbox entry) → `{data, media_type}`; `small`: at most 800 px wide, for a card. The same number is always the same picture, so it can be kept. Name `question_pictures` |
| `POST /api/inbox/read` | `{id}`: a notice was read |
| `POST /api/inbox/answer` | `{to, client_id, text?, pick?, allow?, agents?}`: an answer from a notification, by what the note said (Notifications). Name `note_answers`. The same `client_id` counts once, for good. 409 `over`: the question is over, the button wasn't pressed. `agents`: those the user has agreed to; 409 `no_consent`: another works there by now, and the words didn't go to it |
| `GET /api/glance?lang=` | → the glance: how the work goes, for a widget and the lock screen (Notifications). Name `glance` |
| `POST /api/live` | `{start}`: the address by which Apple puts an activity on this phone's lock screen; `{id, to}`: one is there, and its own address; `{id, over: true}`: it's gone |
| `POST /api/uploads` | `{size}` → `{id, url, token}` (Files) |
| `GET /api/speech` | → `{url, token}` for the speech model's files, a day, for a device that recognizes by itself |
| `GET /api/hearing` and the others of it | speech recognized on the computer (Dictation on the computer) |
| `POST /api/dictation`, `POST /api/dictation/:id`, `DELETE /api/dictation/:id` | the old way, sound to the computer: `{chat}` → `{id}`; `{offset, audio, final}` → `{text, final}`. No app of today asks for it |

## Dictation on the computer

The name `hearing` in `can` (Dec 31). For a device that can't run a model itself, or whose user wants another model or it so. Say before the first time that the sound goes to the person's own computer; it's sealed like everything else, and the computer keeps nothing of it.
Which models there are says the computer (`hearing_models` in `can`): show the list as it comes, a new one needs no new app. Which one is used, and in what language, each device remembers by itself and says with every dictation.

| Request | Body → answer |
|---|---|
| `GET /api/hearing` | → `{models: [Model], computer}`, and beside them `state`, `size`, `done?`, `why?` of the first model, as before there was a choice |
| `POST /api/hearing` | `{model}`: the computer downloads it. Only after the person's yes; then ask `GET` every second or so. Several wait for each other |
| `DELETE /api/hearing` | `{model}`: stops that, or removes the model |
| `POST /api/hearing/:id` | `{model, language?, offset, audio, final?}` → `{text, have, final}`: a piece of a dictation |
| `DELETE /api/hearing/:id` | dropped by the person |

A model: `{id, name, about, about_ru, languages, several?, state, size, done?, why?}`. `about`: what it's good for, a sentence or two, in two languages. `languages`: codes, the main ones first; name them by the system. `several`: it takes a few languages at once.
`state`: `absent`, `size` bytes are to be downloaded; `loading`, `done` of them are there; `preparing`; `ready`; `failed`, `why`, it can be tried again; `cannot`, `why`: this computer never will.
`model`: an `id` from the list; none means `gigaam-v4`. 404: the computer doesn't know it. `language`: a code, or some joined by `-` (`ru-en`) where `several`; none: the model finds out itself. It counts from the first piece of a dictation to its end.

- `id` is the app's own, a new UUID for each dictation. The sound is 16 kHz, mono, 16-bit little-endian without a header, in base64; `offset` counts its bytes. 10 s of it at once at most is a good measure, an hour in all is the limit.
- **Keep all of the sound until the answer with `final`.** One request at a time, with all that was said since the last, every 0.15 s at most. `have` is how much is there: the next piece begins at that byte, whatever was sent. A piece sent twice does no harm.
- `text` is all of it so far, never reworded, only longer; after a computer that began anew it may be shorter for a moment: show it when it has caught up. An empty piece at `offset` 0 as the microphone opens warms the model up.
- `final: true` with the last bytes ends it; the answer can be asked for once more for a minute.
- 404 `not_found`: the server was started anew, send everything from 0 with the same `id`. 409 `no_model`: offer to download it. 503: it couldn't, with why; once more, then tell the person. Ours goes on with the device's own model if there is one.

# Subscriptions

`SUB` and `UNSUB` are requests like the others, with the path of what is wanted. The answer `{"ok":true}` comes first, then the whole, then changes. A second `SUB` of the same path takes the place of the first.
Always say `"changes":true`: without it the whole is sent at every change (`docs/traffic.md`).

**Rule for all of it**: a `t`, an `op` or a field the app doesn't know is passed over (an op with its `seq` counted). When something known doesn't fit, ask for the whole again.

**Read rows one by one.** One row with a field missing or of another type must not take the list with it: leave it out, show the others, and write to the log which field it was. It keeps its place in what changes are put on, since `at` and `n` count it. An item of a chat isn't left out but shown as one of an unknown kind (Item).

## The list: `SUB /chats` `{"changes":true}`

First `{"t":"list","rev":41,…}` with everything, then `{"t":"list+","from":41,"rev":42,…}` with what changed, at most every 0.5 s.

| Key | |
|---|---|
| `chats`, `topics` | rows (Chat's row). A project has one chat; the one with `project:""` is over all projects |
| `tasks` | rows: a task (below, its long texts cut) with `chat` and `project`; its ID here is `<chat>/<id>` |
| `inbox` | `{open: [entry], history}`: what waits for the person; `history` changes when the past ones do |
| `feed` | the latest row of what happened |
| `agents` | `[{id, state, plan?, metered?, program?, signin_ends?}]`: which programs are there and signed in; `signin_ends`: when it has to be signed in to anew, unix ms, where the program says (Claude; it may end up to 3 days earlier); `program` is what to type for it in a terminal there, `~/.local/bin/claude`, where its name alone may not be found |
| `models`, `projects` | marks: another value means `GET /api/models`, `GET /api/projects` anew |
| `settings`, `start`, `moves` | the settings; what a new chat starts on, `{model, engine, effort?, why?}`; what one can go over to at a limit, `[{engine, model, name, low?}]` |
| `sleep` | `{laptop, off}`: the computer can be kept from falling asleep while plugged in (`stay_awake` in the settings). `laptop`: it has a lid, and a closed one puts it to sleep all the same; `off`: sleep is off there anyway, by something else. null, or absent before Dec 31: show no switch |
| `switched` | what the person has gone over to before, on any device: `{before, google}` (a chat to another agent, Antigravity). The app explains a switch, and warns of Google, only the first time; absent before Dec 31 |
| `limits`, `codex`, `go`, `antigravity` | used-up limits, by agent (Limits) |
| `forecast` | the same windows of all subscriptions in one shape, with what will come of them (Limits); absent before Dec 31 |
| `older_topics` | how many topics only a search finds |
| `schedules` | what goes by the clock, in all projects (Schedules); absent before Dec 31 |
| `system` | "mac" or "linux" |
| `dictation` | whether the computer can recognize speech: only for the old dictation |

**Changes.** `chats`, `tasks`, `topics` are `{"gone":[ids],"set":[{"at":3,"row":{…}}],"n":17}`: take out the rows in `gone` and those that `set` has, then put each of `set` at its place, from first to last; `n` is how many there are then. Any other key has its new value whole.
No word means "as it was"; `"go":null` means it's gone. `from` is the `rev` it follows: lower than what the app has, drop it (it's of a subscription since replaced); anything else that isn't equal, or a count that's off, `SUB` again.
Put changes on what the computer last sent, not on a list with the app's own unconfirmed changes in it.

## A chat: `SUB /chats/<id>` `{"after":0,"changes":true}`

A chat's events are numbered. `after` is the last number the app has, 0 for none. Then comes either what was missed, or, if that's no longer in memory (the last 5,000 are), the whole:

`{"t":"snap","chat":"<id>","seq":120,"items":[…],"state":{…},"meta":{…},"todos":[…],"done_todos":[…],"earlier":37}`

It begins at the last "Start fresh" or compaction, not at the chat's beginning; `earlier` is how many messages there were before, for `GET …/earlier`. Then, every 40 ms while anything happens, `{"t":"evs","chat":"<id>","events":[…]}`.

| `op` | |
|---|---|
| `put` | `item`: a new one, at the end; or, if its `id` is there, in place of that |
| `append` | `id`, `field` (`text` or `input_raw`), `s`: more of an item that is being written |
| `del` | `id` |
| `state`, `meta` | whole, in place of the last |
| `todos+` | `todos_new`, `done_new`: changes, as in the list, of the project's tasks to do and done |
| `todos` | `todos`, `done_todos` whole: the first time after a catch-up, and to apps that don't take changes |

Skip events with a `seq` not above the last one. The numbers are large (they begin at the time the server started, in ms: 64 bits) and anew with each start, so one from before a restart brings the whole. Servers until Dec 29 counted from 0 and could take an old number for their own:
with those send `after:0` when the welcome's `run` isn't the one the number came under.

# Types

`?`: may be absent, which is "no", 0 or empty: the server leaves such fields out. What has no `?` is always there. Expect more fields than are here, and new values wherever values are listed.

**Three kinds of time**: items, chats and projects have RFC 3339 texts, with or without fractions (`0001-01-01…` is none); tasks, the inbox and the feed unix milliseconds; `until` and `goes_on` of a turn, `session_since` and the limits unix seconds.

## Item

One thing in a conversation. `id`, `kind`, `ts` always.

| `kind` | What, with its fields |
|---|---|
| `user` | a message: `text?`, `images?` (small JPEGs, base64), `files?` `[{name, size}]`, `secrets?` (IDs, never values), `takeable?` (while `queued`: it can be taken back, `takeback`; not every agent can); `state`: `queued`, `sent`, or `failed` with `error`. `role`, `from?`, `by?`, `news?`, `re?`, `answers?`: Whose words; `member?`: which person wrote it (People and computers) |
| `text` | the agent's words, Markdown. `state`: `streaming`, `done`. `settled?`: the task in which the question it ends with was answered. Once it's done and ends with ready answers: `question?`, `replies`, `tail`, How a question is shown |
| `thinking` | `text?` may be empty; `state` as above, `duration_ms?` |
| `tool` | `tool` its name, `tool_id`, `input?` (the tool's own JSON), `input_raw?` (that JSON's beginning, while it streams), `title?` and `title_ru?` (a command's), `result?` (24 KB at most), `pictures?` (how many in the result, by `image?n=`), `bg?` (in the background), `state`: `streaming`, `running`, `done`, `error`, `denied`, `interrupted` |
| `ask` | the agent waits for a yes or an answer: `request_id`, `tool`, `input`; `state`: `pending`, `held` (it no longer waits, the answer goes to it all the same), then `answered` with `answer`, `allowed`, `denied`, `cancelled` |
| `notice` | the app's word, `text`; `state:"important"` stands out; `chat?`: it leads there, and with `summary?` that's what a topic is about |
| `turn` | an answer ended: `duration_ms?`, `cost_usd?`; `error?` why it broke off, with `limit?` a used-up one, `until?` when it resets and `goes_on?` when the chat goes on by itself, both unix seconds (without `until` the computer only looks again then; one tap ends it, `/dontgoon`; since Dec 31), or `signin?`: which agent has to be signed in to first (`claude`, `codex`, `opencode`, `antigravity`; since Dec 31); `cut?` with `error`: the server's end broke it off, `/goon` takes it up, never by itself (since Dec 31); `pay?` with `error`: the address where more is paid for, never in the words (since Dec 31; an app from the App Store or Google Play doesn't show it); `state:"quiet"`: show nothing; `about?`: it answered only that item, another task's question |
| `compact` | the conversation was compacted: `summary?`; `auto?`: by the app itself, nothing folds |
| `fresh` | a new session begins: `turns?`, `cost_usd?` of the last one, `session?` |
| `task` | a task made here, as it is now: `todo`; `state`: `chat`, `deleted` when it's no longer on the list |

**A kind the app doesn't know**, or an item it can't read: never nothing. Show its `text`, if it has one, as Markdown, and a quiet line, "This message isn't supported by this version of the app", with the way to update it; one line for several in a row.
What's known and has nothing to show gets no such line: a `turn` with `state:"quiet"`, `thinking` without words.

**Adding a kind**, on the server: it has to have a `text` that makes sense by itself, as Markdown in the chat's language, since that's all an app from before shows of it. What isn't worth such a line there isn't an item of a new kind, but a field of an old one, or an event.

`parent?` is the `tool_id` of the subagent's tool whose step this is: shown inside that one's card, not in the feed.

`fold?` is the `id` of the item whose card this one is in: what the chat did and said for another task's question, or on news of the tasks. Not in the feed either, only behind a tap on that card. What's for the person never has it. It can change later: then the item comes again by `put`.

**How a question is shown.** An answer that ends with ready answers has them in `replies`, and `tail`, the end of `text` that isn't shown as text: `text` = what comes before + `tail`. `question?` is the last paragraph before the ready answers, in `tail` too, to be set apart, larger; none, if the text ends with something else than plain prose: then only the buttons stand apart.
Buttons can be pressed only while the question is in the chat's `questions` (Chat). Else show `text` without the ready answers. While `state` is `streaming` there are none of these fields: the app may look for the list itself, which is lines `- → Answer` at the very end, so that arrows don't flash by, or simply show the text until it's done.

**Tools** ours draws in a way of their own: `Bash` (`command`), `Read`, `Edit`, `MultiEdit`, `Write`, `Delete`, `ChangeFiles`, `NotebookEdit`, `Grep`, `Glob`, `WebSearch`, `WebFetch`, `Task` and `Agent` (subagents), `TodoWrite`, `AskUserQuestion`, `ExitPlanMode`, `Network`, `MoreAccess`, `Confirm`.
The server gives the other agents' tools these names too. The inputs are Claude Code's. Any other name: a card with the name, the JSON and the result.

**`AskUserQuestion`**: `input.questions: [{question, header?, multiSelect?, options: [{label, description?}]}]`. Answer with `allow:true` and `answers`, from each question's text to the chosen label; several joined by ", "; or the person's own words. Any other `ask` is a permission: yes, no, and `message` with a no.

## Whose words

A `user` item isn't always the user's: `role` says whose it is.

| `role` | Whose, and how it's shown |
|---|---|
| `user` | the person's own words: their bubble |
| `question` | another task's question to this chat. One card with all that has its `fold`, the answer too; folded, never opened by itself. `from` is "Question from task hgm-… of <project>". The last item in it is the answer; a `turn` with `about` = this item ends it |
| `letter` | another agent's words, or a program's (`lunokod send`): a card with `from`, not a bubble |
| `news` | the app's news of the tasks, for the agent: a quiet card from `news`: `[{what, key?, title?, project?, how?, text?}]`, with the steps that have its `fold` |
| `nudge` | the app told the agent to go on: a small line, `from` · `text` |

A role the app doesn't know: as `letter`.

`by?` (Author) says who, for the name and the icon: `{kind, name?, engine?, key?, member?}`, `kind` one of `user`, `agent`, `chat`, `topic`, `hq`, `task`, `project`, `program`, `app`, `unknown`. `member`: of an answer, which person gave it.

## Chat's state

`status`: `idle`, `starting`, `thinking`, `writing`, `working`, `waiting` (for the person). Anything but `idle` is busy. `activity?`, `activity_ru?`: "Running npm test". `since`, `turn_start?` for the clock, `thinking_tokens?`, `output_tokens?`, `running` (the agent's program is up),
`queued?` messages, `compacting?` (what's sent waits for its end), `own?` (it works by itself, not for a message: don't scroll), `background?`: `[{task, type: bash|agent, description?, start?, item?, last?, wrote?}]`, by `task` it can be stopped.

## Chat

`meta` of a chat. For an app: `id`, `project` ("" over all projects; `topic/…` a topic; else the project's name), `project_id?`, `title`, `created`, `updated`, `model?` ("" the default), `model_id?` (what really answers), `effort?`, `engine` (which agent, always: `claude`, `codex`, `opencode`, `antigravity`), `context_tokens?` of `context_window?`,
`session_cost?`, `session_turns?`, `session_since?`, `cost_usd?`, `archived?`, `pinned?`, `auto?` (Queue), `task_rules?`, `topic_of?`, `questions?`, `holds?`, `answered_at?`, `read_at?` (unix ms), `of?` and `task?` (a task's talk: whose), `read_only?`.

`questions?`: `[{id, text, replies, brief?, pictures?}]`, those the person hasn't answered; `id` is the item that ends with it. `holds:true` says that the server keeps them, so buttons go by this list alone.

**Chat's row** in the list is all that and `status`, `activity?`, `activity_ru?`, `preview?` (the last words), `waiting?` (for an answer), `running`, `unread?`, `background?` (a number here), `todos?`, `need_you?` (of them, those that wait for the person).

**Which agent** it is, a chat, a task and `start` say in `engine`. Where there's a model alone, one of the list to choose from: `cx:…` Codex, `go:…` and `or:…` OpenCode (by subscription, by money), `ag:…` Antigravity, else Claude.

## People and computers

For several computers and people, later (`docs/hosts.md`); an app for one person shows none of it.

- `project_id` (`p-…`) stands beside a project's name. It's the same after a rename and for good, and unlike a name never another project's. Requests go by the name, as before.
  None: the chat over all projects, a topic, or it can't be told now.
- `host` in `GET /api/version`: the computer's ID, the one of pairing.
- `member` (`m-…`): a person with access to this computer. Of `GET /api/version`, of a device, of a message, an answer and a task. For now it's always the owner.
- **None means not known**: what's from before Jan 2, 2027, or what nobody in particular wrote. Don't take it for the owner.
- The server tells who it is by the device that asks. An app never sends it.

## Task

`id`, `text` (Markdown), `created`, `auto`, `readonly`, `alone`, `model`, `engine` (whose model that is, by name), `stage` always.

- **What it is**: `key?` (`hgm-k7f3xq`), `title?`, `pictures?`, `thumb?`, `files?`, `secrets?`, `by?` (who added it: `claude`, `codex`, `opencode`, `antigravity`, `chat`, `script`; none, the user), `member?` (which person set it), `effort?`, `chosen?` (the model was named for it), `cost?` in dollars.
- **How it stands**: `stage`, one of `new` (nobody has begun it), `running`, `waiting` (begun, and waits: for a long command, for others' work, for its merge), `needs_you`, `done`, `review` (done, and its branch is with the reviewers; counted as done), `cancelled`. Lists and counts go by it alone. One the app doesn't know: as `running`, or `done` if there's `done?`.
  With `needs_you`: `skipped` is all the agent said, or with `failed?` what broke; `question?` the end of it that is the question itself, `replies?` possible answers, `signin?` the agent that has to be signed in to first, `pay?` with `failed`, as in a `turn`. `result?` with `done` and `cancelled`, there the reason. When it ended: `done?`.
  What a waiting one waits for: `parked?`, `finished?` (only the merge is left), `long?`, `merge?`. `running?`: an agent is at it, also in some that wait. `sent?`: an agent had it once.
- **While it's done**: `until?` and `limit?`, `spare?` (waits for a limit, so much is left), `cap?` (with `spare`: it isn't the limit's end but the person's ceiling for tasks, in percent), `began?`, `usual?` `[from, to]` minutes, `merge?` (`waits`, `now`), `background?`, `long?` (as the state's `background`, and `then?`), `keeps?` (`folder`, `copies`, `disk`), `things?` (shared things it holds or waits for; with `room?` it's room on the computer for something heavy, and `lacks?` `{what: memory | disk | cpu, need?, free}` what there isn't enough of, in bytes, for `cpu` the load in percent), `steps?` `[{at, text}]`, `room?` (its talk: a chat's ID for SUB).
- **Not begun, held by the even pace**: `pace?` `{until?, used?, due?, days?, turn?}`: about when new ones go on (unix ms), the percent used and what it would be at an even pace, the window's length in days; `turn`: only a little ahead, they begin one at a time, the projects by turns. `/starttodo` starts it at once.
- **Order and ties**: `go?` (Start was pressed), `follows?`, `ready?`, `continues?` `{id, key, name, gone?}`, `waits?`, `with?` (keys of those done in one session), `place?` `{by?, to?, why?}`, `stands?` (why it doesn't start: `place`, `alone`, `one`, `hold`, `folder`, `merging`, `busy`: the computer is overloaded, ten minutes at most), `behind?` `{key, name}`, `lost?`,
  `awaits?`, `next?` `[{kind, project, key?, title?, now?, asks?}]` (other projects' tasks), `answering?`, `relay?`, `left?` (`folder`: a cancelled one's changes stayed).
- **Its changes undone** (API 16), of a finished one: `undone?` since when they're out of the project; `undoing?` `{at, back?, agent?, why?}`: asked for and not done yet, it waits for its turn; with `agent` the agent is at it; with `why` it didn't go.
- **In review**: `requests?` `[{repo, state, branch, url?, number?, remarks?, unsent?}]`, a project's repositories whose branch was sent. `state`: `sent` (the branch is there; whether a request is open isn't known, `url` is where to open one), `open`, `merged`, `closed`, `over` (the person said so). `remarks`: new ones, `unsent`: the task has done more since.
- **What was said**: `answer?`, `enclosed?` `{pictures?, files?, secrets?}` (the person's answer, not passed on yet), `talking?`, `thread?` `[{at, kind, text?, with?, who?}]`, `events?` (Task's event), `work?` `{parts?: [{repo?, branch?, commits: [{hash, subject}], more?}], spent?, session?}`.
- **What it made outside the project**, on its page only: `made?` `[{kind, id, name?, state?, why?, trouble?, at, ended?, stopped?}]`. `kind`: `container`, `image`, `volume`, `network`, `simulator`, `vm`, `process`, `elsewhere` (in a cloud, `name` says what and where; the server never removes it).
  `state`: none, it's there; `gone`; `removed` by the server; `kept` on purpose, with `why`; `used` by somebody since, `unsure` (a virtual machine that can't tell whether anybody has), or `other` (something else has its name now): all stay. `stopped`: when the server turned it off, unix ms; it goes a week later if nobody starts it. `trouble`: why removing it didn't work.
- `talk?`: from before Dec 24, a conversation kept for its question.
- **Outside its chat** (the list, `/api/tasks…`) also `chat`, `project` and `project_id?`, whose it is; in the history `found?`, the words around what was searched for; by its key `status` and `updated` (unix ms), as it's stored.

**Task's event**: `at`, `kind`, `text?`, `with?`, `who?`, `place?`, `by?`, `was?` (an edited text before). `kind`: `added`, `edited`, `started`, `step`, `asked`, `failed`, `answered`, `said`, `replied`, `silent`, `merged`, `joined`, `done`, `reopened`, `cancelled`, `restored`,
`needs`, `inquired`, `heard`, `waits`, `stopped`, `moved`, `freed`, `line`, `runs`, `ran`, `ready`, `sorted` (the project's chat has read its report; `who` is what came of it: `nothing`, `added` with the new tasks' keys in `text`, `later` with what was put off, `told`, `said` with its words), `passed`, `agreed`, `chat`, `undone` and `returned` (its changes taken out of the project and put back; `text` is the commit, `who` is `agent` or nobody: the person), `review` (its branch: `who` is `sent`, `open`, `update`, `remarks`, `merged`, `closed` or `over`, `text` the repository and the address). An unknown one: its text, if there's any.

## Queue

`auto` of a chat: `on`, `why?` (it stopped by itself), `jobs` `[{task}]` (being done), `at_once`, `serial?` (why only one goes at a time), `few?` `{why: alone|next, task}`, `until?`, `spare?`, `cap?`, `pace?` (as a task's), `behind?`, `hold?` `{until}` (the server is about to restart).

## Inbox entry

`id`, `kind` (`question`, `ask`, `task`, `stopped`, `notice`, `signin`), `need` (`decide`, `allow`, `do`, `know`), `at`, `chat`, `project`, `project_ru?`, `topic?`, `item?`, `task?`, `key?`, `title?`, `failed?`, `question`, `question_ru?`, `replies?`, `command?`, `signin?` (with `signin`: the agent, `command` is what to type in a terminal there), `by`, `comments?`, `busy?`,
`brief?` `{happened?, kind?, need?, then?, advice?}`: what somebody who read nothing else has to know. `pictures?` `[{id, alt?, reply?, w?, h?, in_text?}]`: with `reply` it stands for that ready answer, and is shown at it; the others belong to the whole question. `w` and `h` in pixels, to keep its place while it comes; `in_text`: the message in the chat shows it too. When it's over: `closed`, `how` (`answered`, `allowed`, `denied`, `dropped`, `taken`, `gone`, `read`), `answer?`, `who?` (if not the user), `why?`, `why_ru?`.

Answered by its `kind`: `question` as a message with `answers`: `item`; `ask` by `/answer` with the item's `request_id` (get the item from `GET /api/inbox/entry`); `task` by `/answertodo`; `stopped` by `/auto` `{on:true}`; `notice` by `/api/inbox/read`; `signin` goes by itself once the agent is signed in to anew (`POST /api/agents/:id/signin`, or in a terminal).
A thing that waits is one with `need` not `know` and no `closed`: that's the number on the badge.

**Comment**: `id`, `at`, `by`, `kind` (`say`, `ask`, `report`, `failed`, `edit`, `event`, `step`), `text?`, `text_ru?`, `was?`, `with?`, `state?` (`queued`, `failed`), `passed?`, `decided?`, `event?`.

## Limits

Three shapes, by where they come from. `limits` is Claude's own: `{unifiedWindows: {five_hour: {utilization: 0…1, resetsAt}, seven_day: …, seven_day_<model>: …}}`. `codex`, `go`, `antigravity`: `{windows: [{used: 0…1, minutes?, resets?, group?}], plan?, at}`.
A window whose reset has passed is out of date: don't show its number.
`forecast` is `[{pool, plan?, group?, minutes?, used, resets?, at, state, ends?, lately?, slower?, old?, cap?}]`, exactly the `limits` of `/api/tasks/usage` (told there), and what an app should show where it's there. `pool` is `Claude`, `Codex`, `OpenCode Go`, `Antigravity · gemini` or `Antigravity · others`. `at`, `ends`, `lately` and `old` are rounded to ten minutes.
`cap` is the person's ceiling for tasks in this window, in percent: a mark on its bar. With that or an even pace set, `state` may also be `held` (new tasks wait, till about `ends`), `paced` (it would end too early, but tasks are held back in time), `stops` (tasks reach the ceiling at `ends`) or `capped` (they have). One the app doesn't know: only when it resets.
A window that has reset is left out once its subscription was measured without it (since Jan 1): a plan may have no 5 hours, as Claude's Ultra.
It's sent only when it changes, so the app goes on by itself: past `resets` the state is `over`, past `old` it's `stale`.

# Files, pictures, secrets

- **A picture in a message** goes inside the request: `data` (ours: at most 1568 px, JPEG 0.82), `thumb` a small one of 240 px, which the chat has in it. Four at most, so that it fits 4 MB. Whole ones come back by `image`; by `small=1` the one a chat shows over `thumb`.
- **A file to the computer**: `POST /api/uploads` `{size}` → `{id, url, token}`. Make a 32-byte key, encrypt: nonce (12 random bytes) ‖ ciphertext ‖ tag, ChaCha20-Poly1305. `PUT` it to `url` with `Authorization: Bearer <token>`, then name it in the message: `{blob: id, key, name, size}`, `key` in base64. Up to 200 MB.
- **A file from the computer**: `GET /api/chats/:id/file` → `{url, key, token, del_token, name, size}`: `GET` with `token`, decrypt, `DELETE` with `del_token`. Only what the answer itself links to is given.
- The relay keeps a file an hour and gives it once. 507: no room; 503: the computer isn't connected; 403: the token ran out.
- **A secret** goes as text in `secrets` of a message. The computer keeps it; the conversation gets only an ID, and the agent only the name. The app keeps no copy. It's the project's; `shared_secrets`, places in `secrets` from 0, says which are for all projects.

With `secrets` in the server's `can`, the kept ones can be looked at. Not from a browser.

| Request | Body → answer |
|---|---|
| `GET /api/secrets` | `{secrets: [{id, name?, shared?, project?, title?, created}]}`, the oldest first, never with values. `shared`: for all projects; else `project`, as a chat's, and `title`, what to call it; no `project`: its folder is no project any more. No `name`: no agent has named it yet |
| `POST /api/secrets` | `{value, name?, project?}` → its row. No `project`: for all. `name`: Latin letters, digits and `_`, no digit first, 64 at most; 409 if another in the same place has it |
| `GET /api/secrets/:id` | `{value}`. Ask for it only when the person wants to see or copy it, and after the device's own lock; keep it nowhere |
| `PATCH /api/secrets/:id` | `{name?, project?}` → its row: renamed, moved (`""`: for all projects); 409 as above |
| `DELETE /api/secrets/:id` | `{ok}`, also when it's gone already |
| `GET /api/chats/:id/secret?item=` | what a card `give` holds: `{value}`, or for a file `{name, data}`, base64. As `GET /api/secrets/:id`: only when asked to, after the device's lock. 404: the card, the secret or the file is gone |
| `POST /api/secrets/given` | `{entry, value, shared?, client_id}`: the key a card `ask` waits for → `{ok}`. Kept under the card's name, the question is closed and the agent goes on. `entry`: the inbox's ID, `q/<chat>/<item>` for a question in a chat. 409 `over`: nobody waits for it any more |

**Cards with a secret** (`secret_cards` in `can`): a `notice` item with `input.secret`, and the same in `brief.secret` of a question and an entry of the inbox: `{kind, name, id?, path?, size?, shared?, replace?, state?}`. Never the value.
- `kind` `give`: a secret for the person, or with `path` and `size` a file on the computer. Show dots, and get the value by the first call above.
- `kind` `ask`: a field for the key `name` in place of an answer. `shared`: the agent proposes it for all projects, the person chooses. `state` `given`: it has come. In the feed it waits while its ID is among the chat's `questions`.
- An app without cards shows the item's `text`, which says what to do; a key attached to a message or to the answer does as well.

# Notifications

The device gives its address on each connection: `POST /api/push {"kind":"apple","token":…,"env":"production"|"sandbox","lang":"ru"}`. The computer seals the note and hands it to the relay, which hands it to Apple with a general text, "New message". A part of the app decrypts it and puts in the real one; if it can't, the general text stays.

- Key = HKDF-SHA256(DH(device permanent, computer permanent), empty salt, info "hegemon-push-v1"), 32 bytes: the same at both ends, so what decrypts it needs no connection.
- What comes with Apple's message is `mac` (the computer's ID) and `box`: base64 of nonce ‖ ciphertext ‖ tag, ChaCha20-Poly1305 with the ID's text as additional data. Inside: `{title, body, chat, task, entry?, done?}`, all strings, in the device's language, and what's below. `done`, "1": an answer is ready and waits for nothing; without it something asks for the person or has stopped (the channels on Android).
- **Answering without the app**: a note that can be answered has `do` and `to`. `do`: `pick` (buttons with the texts in `picks`, and words of one's own), `allow` (Allow, Deny, and words), `go` (the stopped tasks go on), `say` (only words). `agent`: whom the answer goes to, `claude`, `codex`, `opencode` or `antigravity`; the app sends words only to one the user has agreed to (`docs/first-launch.md`, Consent). The answer: `POST /api/inbox/answer` with that `to`; `pick` is the button's number from 0 with its text in `text`,
  `allow` true or false (true for `go` too), or only `text`. Keep it on the disk until the computer has answered, and send it again with the same `client_id`, however late. `over`: the question was answered or taken back meanwhile; tell the person, and don't repeat.
- **The glance**, for an app that says `glance` among what it can, comes sealed: in a note as `glance`, and by itself, being the whole content of the box, in a push that shows nothing (`content-available`) and in the state of a Live Activity (`{"box": …}`, attributes `{"mac": …}`). In it: `at`, `since` (when this stretch of work began; none: no work),
  `working` (tasks being done), `talking` (chats that answer), `waiting` (questions), `tasks` `[{chat, task?, project, title?, step?, since?}]` and `asks` `[{entry, chat, project, text}]`, the first three of each or fewer. Times in unix seconds.
- **Its picture**, for an app that says `note_picture`: `pic` `{url, key, token}` in the box, a file in the relay's store as in Files, sealed with that key: get it, open it, put it by the note. Given once, and an hour at most: without it the note is shown as it is.
- A tap: with `entry`, that page of the inbox; with `task`, the task; else the chat. First over to the computer `mac`.
- A later note about the same task or chat replaces the last (`collapse`, which tells the relay nothing). Notes about the chat on the screen aren't shown, and those already seen are taken away by the app.
- **Google's** (`docs/android.md`, Notifications): `{"kind":"google","token":<Firebase's registration token>,"lang":…}`, no `env`. What comes is a data message, all of it strings: `mac` and `box` as above, `collapse`, and `quiet`: "1", no sound. There's no general text in it: the app is woken and shows the note itself, or "New message" if it can't open the box.
  `collapse` is the tag to show it under, so that a later one replaces it.
- **What's on the screen**: Google holds back the notifications of an app that gets some and shows none. So an app there doesn't hide them, it says what it shows, and the server sends nothing about that: `POST /api/screen` on each connection, as the page changes, and `{}` as the app leaves the screen.
  The connection's end takes it back. A note held back so is sent after all if the connection ends before the app asked for anything more: ask for something every 15 s or so, as `GET /api/version`, while the app is in front.
- **Over the connection**, for an app that stays connected, as ours for Linux does (name `notes`): no address and no relay's part in it. `SUB /notes` `{"after":0,"lang":"ru"}` → `{"t":"notes","at":1798720000000,"notes":[…],"waits":["q/…"],"asks":1}`: at once, and then whenever something in it is new.
  A note has the fields of the box above, `at`, and `quiet` "1". `waits`: all open entries of the inbox, so what was answered elsewhere is taken away; `asks`: how many of them want something. After a break `after` is the last message's `at`: what was missed comes, of each task or chat the last, ten at most, without the questions that are over; 0: nothing from before.
  It says also what is about the page on the screen: the app leaves that out itself.

# Markup

What agents write is Markdown: paragraphs (a line break stays a break), headings, lists with checkboxes, quotes, fenced code, tables, rules, bold, italic, code, links, pictures. It has to draw well unfinished: an open code fence is code up to the end. On top of it:

- **Quick replies.** A list at the end of an answer whose every item starts with an arrow (`- → Yes, at night`) is buttons, not text. The rules, the same as the server's `splitReplies` (`backend/replies.go`): only at the very end; each item `-`, `*` or `•`, then `→`; not inside a code block.
  The paragraph before it, if it's plain prose, is the question and stands out. While it streams, hide a bare `-` at the end. Until Dec 22 it was a block ```` ```replies ````, which old chats still have.
  Buttons can be pressed while the item is in the chat's `questions`; a tap sends a message with the reply as `text` and the item's `id` as `answers`. `shown` is the question that was before the person when they wrote words of their own.
- **Task numbers**, `t-` and six of `a-z0-9` with a digit among them, or `hgm-` and six (those from before Jan 2, 2027), anywhere but inside a path, a longer code or a link: a link to the task, by `GET /api/tasks?key=`. As the server's `keyRe`: `(?:^|[^\w/+=-])(hgm-[a-z0-9]{6}|t-(?=[a-z]*[0-9])[a-z0-9]{6})\b`, any case.
  Show ◆ and the task's title in its place (`GET /api/tasks/names`), the number if it has none there; what's copied has the number.
- **Project links**, `#name` (or an exact inline-code span `` `name` `` of 2+ characters for older messages) matching a known project of the computer on screen, anywhere but inside a path, a longer code or another link: opens that project's chat (or its draft if it has none yet).
- **Files.** `[name](path)` leads to a file on the computer, unless it has a scheme: open it by `GET …/file?item=&src=`, `src` exactly as written; `:12` or `#L12` at the end is a line, so `main.go:12` is a file and not the scheme `main.go`. `![alt](path)` alone on a line is a picture, by `…/picture`; one with `https:` the device loads itself.
- **A silent answer.** An agent with nothing to say answers `<lunokod-silent/>` (until Dec 30 `SILENT`). The server takes it out, while it streams too, so an app never gets it and has nothing to do (`backend/silence.go`).
- Nothing else is markup: cards come from an item's `kind`, `from`, `news` and `todo`, never from its text.

# Languages

- The server's own texts (errors, notices, reasons) are English on the wire. `backend/russian.json` has them in Russian, with `*` for what varies, and the app carries that file with it and translates as it shows (`ServerText` in `Language.swift`; `russian.go` is the same for notifications); `backend/words/server-<lang>.json` has the other languages, with `{1}` in the values, `languages.go`. An agent's words are never translated.
- Where the text is made up on the spot, there's a second field: `activity_ru`, `title_ru`, `question_ru`, `why_ru`, `project_ru`, `text_ru`. "Empty project" as a description, and "New topic" as a title, are the server's words too.
- `lang` (`en`, `ru`, `de`, `fr`, `es`, `pt-BR`, `ja`, `ko`; an unknown one is English) is told only with the notifications' address and the glance.

# Versions

The rules, in force since Dec 31, and how long what's old is kept: `docs/versions.md`. For another app:

**Two things**: a number for "too old", names for "has it".

- **Names**: `can` in `GET /api/version` is what the server can, `can` in `POST /api/device` what the app can: lists of names, `a-z0-9_`. Told inside the encrypted connection, so nobody on the way changes them. A name nobody knows is passed over. Hide what the server doesn't name, or say "Update the computer" where one looks for it.
- The server's: `repeat` (3), `places` (4), `agent_setup` (5), `task_talk` (6), `cancel` (7), `topics` (8), `speech` (9), `repos` (10), `files` (11), `naming` (12), `task_changes` (13), `usage` (14), `sites` (15), `undo` (16), and without a number: `worked_out` (`role`, `fold`, `question`, `replies` and `tail` of an item, `stage` and `question` of a task, `engine` everywhere), `hearing`, `hearing_models` (Dictation on the computer), `log` (`GET /api/log`), `requests` (Review), `deleted` (`GET /api/deleted`), `screen` (`POST /api/screen`, Notifications), `note_answers`, `glance` (Notifications), `chat_search` (`GET /api/chats/:id/search`, `around`), `task_names` (`GET /api/tasks/names`), `question_pictures` (`GET /api/inbox/picture`), `notes` (`SUB /notes`, Notifications), `secrets` (`GET /api/secrets`, `shared_secrets` in a message), `secret_cards` (Cards with a secret), `project_ids` and `members` (People and computers). An app that relies on these, as one for Android does, says "Update the computer" to a server without `worked_out`.
  In brackets the `api` it came with: a server from before Dec 31 gives no `can`, and it can all up to its number. New things have only a name.
- An app's, for what it shows and does: the same names where they are the same things, `inbox`, and `unknown_items` (it shows what it doesn't know, by the rule of Item). The server keeps them with the device, for what it does by itself. It may hear them after a `SUB`:
  so what an answer hangs on is said in the request itself, as `changes`. Say only what's really there; nothing is lost by a short list.
- **Numbers**: `api` in the hello is this app's, from 1, a ladder of its own for each `client`. `app_api` is what the server wants of *this* app: greater than its own, say "Update the app", with a link to its own store. `app_version`, the version last released of this app, absent if it isn't known: "0.3.1 is out".
  Under the least that a server takes (none so far) the app isn't let in: `app_too_old` in the handshake.
- `api` in the welcome and in `GET /api/version` is the server's. Each app has the least one it's made for. Under it say so over the list, with how to update the computer, and go on with what works: chats, tasks, answers.
  Believe the number in `GET /api/version`: the welcome isn't sealed.
- `relay`: `{api, can, frame}`, what the relay said of itself (The relay); `api` 0, it's from before it said anything; absent, it hasn't answered yet. Nothing for the person to do about: it's ours.
- `newer`, `newer_why`: a new server couldn't install itself; `ready`: it's there and starts within ten minutes.

**What's unknown**, whatever it is, never breaks anything:

- a field is passed over, and not sent back; a `t` or an `op` is passed over, its number counted; an item gets its `text` and a quiet line (Item); a row that can't be read is left out alone, and logged (Subscriptions);
- a value falls to the ordinary one: an inbox entry's `need` to `decide`, its `kind` to a plain page with its question; a chat's `status` to busy; a task's event to its text. **What asks for a yes or a no is always shown**, however unknown: better a plain question than a computer that waits in silence.

# What the app does by itself

Not on the wire, and to be made again in each app:

- **A message is shown at once**, as sending, under the ID it will have; a failure stays, also after the screen is left and after a new start, with "Send again" and the same `client_id` (secrets are never written on the device: such a one has to be made anew). So with tasks, answers and the inbox: what the person did is seen before the computer says so, and goes back if it refuses.
- The text appears evenly, not in the jerks it comes in; the feed follows it unless the person reads above (`docs/chat-ui.md`).
- `POST …/read` when a chat is on the screen and in front.
- Thinking in a row is one line; without words it's shown only from 10 s. A turn's steps, a task's question and the news fold (Whose words).
- How a task stands, and in which group; what's counted as waiting; which agent a model is; when a limit's number is old.
- What isn't sent (a draft with pictures) and the last known list are kept on the device, for a start without a connection.
- Attaching: pictures made smaller, files by the store, secrets apart.

# The computer's side of the relay

For completeness; an app doesn't need it.

- The ID is the first 16 bytes, in hex, of SHA-256 of the computer's Ed25519 public key. On `/v1/mac` the relay sends `{"challenge":<32 bytes>}`, the computer answers `{id, key, sig}`, `sig` over "tower-relay-v1" ‖ the bytes; then `{"ok":true}` or `{"ok":false,"error":…}`.
- One socket for all devices: channel (u32 big-endian) ‖ kind (1 opened, with the device's first message right after it, 2 a message, 3 closed) ‖ the message, 4 MB and 5 bytes at most. A longer one ends the whole connection, with all devices on it.
- The relay reads the handshake's answers: `"t":"welcome"` makes the device one of the computer's own. Without it the channel ends after 25 s.
- Tokens for the HTTP paths: `Authorization: Bearer <base64url JSON>.<base64url signature>`, signed over a word of its own ‖ the JSON: "tower-blob-v1" `{mac, key, blob, op: put|get|del, size, exp}`, "hegemon-model-v1", "hegemon-push-v1" and "hegemon-computer-v1" (with `sum`, SHA-256 of the body).
- `POST /v1/computer/erase` `{"mail"}` deletes the email with all its computers, their devices' names and the letters on their way. Signed like the rest, by a computer that's signed in with this very email, or 409. The same again within 10 minutes: 200.
  500: couldn't be saved, nothing is deleted. All but `code` answer `{mail?, computers?, waiting?}`, `computers` how many are signed in with the email; the others see the email gone when they ask `account` next (once an hour, or when an app looks).
- Room for files: 2 GB in all, 600 MB a computer. Only computers that are connected, or were lately, may use the store, the model and the notifications (`docs/devices.md`, Strangers).
