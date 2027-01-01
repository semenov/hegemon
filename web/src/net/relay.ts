import { type Computer, computers, forget, isComputerId, keep, keyToKeep, pairLink, type PairLink } from "./computers.ts"
import type { Digits } from "./digits.ts"
import { bytesOf, type Bytes, channelKeys, fromBase64, join, newKey, openBox, Opener, pairProof, rawKey, Sealer, toBase64, unpack } from "./seal.ts"
import type { Dial, Obj, Welcome } from "./wire.ts"

// The way to a computer from any other device: through the relay, sealed end to end (docs/protocol.md, Connection). The browser is a device like the
// others there, with a key of its own for each computer; the relay sees who talks to whom and how much, not a word of it.

/** Of the build (tools/web-remote.sh): the page's own policy lets it talk to this one alone. */
export const RELAY: string = import.meta.env?.VITE_RELAY || "wss://lunokod.semenov.ai"
const VERSION: string = import.meta.env?.VITE_VERSION || "1.0"

/** Why it didn't work: the computer's code (docs/protocol.md, The handshake), or "asleep" it isn't connected, "lost" no connection, "elsewhere" it goes
 * through another server, "old_browser", "not_kept". `words`: the computer's own, for a code that isn't known here. */
export class Refusal extends Error {
  readonly code: string
  constructor(code: string, words = "") { super(words || code); this.code = code }
}

const OPENS = 15_000, PART = 16 << 10, AHEAD = 4, MOST = 64 << 20
/** How long the computer may be silent: after it was asked something, and when it wasn't; then how long it has for a word. */
const DOUBT = 8_000, QUIET = 25_000, WORD = 6_000

type Opened = { ws: WebSocket; send: Sealer; receive: Opener; flagged: boolean; parts: boolean; said: Obj; early: unknown[] }

/** Socket and handshake. `pair`: tied by it, else it's one of the computer's devices already. */
async function shake(relay: string, to: { id: string; key: Bytes; me: CryptoKeyPair }, pair?: { secret: Bytes; name: string }, onSocket?: (ws: WebSocket) => void): Promise<Opened> {
  const now = await newKey(), key = await rawKey(to.me.publicKey), eph = await rawKey(now.publicKey)
  const hello: Obj = { t: "hello", key: toBase64(key), eph: toBase64(eph), compress: ["deflate"], parts: true, client: "web", app: VERSION, api: 1 }
  if (pair) Object.assign(hello, { t: "pair", name: pair.name, kind: "browser", proof: toBase64(await pairProof(pair.secret, key, eph)) })
  const ws = new WebSocket(`${relay}/v1/phone?id=${to.id}`)
  ws.binaryType = "arraybuffer"
  onSocket?.(ws)
  const said = await first(ws, bytesOf(JSON.stringify(hello)))
  // What comes while the keys are being made isn't lost
  const early: unknown[] = []
  ws.onmessage = e => early.push(e.data)
  const theirs = fromBase64(said.eph)
  const keys = said.t === "welcome" && theirs?.length === 32 ? await channelKeys(to.me, now, to.key, theirs).catch(() => null) : null
  if (!keys) { ws.close(); throw new Refusal("lost") }
  return { early, ws, send: new Sealer(keys.send), receive: new Opener(keys.receive), flagged: said.compress === "deflate", parts: said.parts === true, said }
}

/** Opens, says it and gives the answer, which is still in the open. */
function first(ws: WebSocket, words: Bytes): Promise<Obj> {
  return new Promise((ok, no) => {
    const late = setTimeout(() => ws.close(), OPENS), over = () => { clearTimeout(late); ws.onopen = ws.onmessage = ws.onclose = null }
    ws.onopen = () => ws.send(words)
    ws.onclose = e => { over(); no(new Refusal(e.code === 4404 ? "asleep" : "lost")) }
    ws.onmessage = e => {
      over()
      let m: Obj | null = null
      try { m = JSON.parse(typeof e.data === "string" ? e.data : new TextDecoder().decode(e.data)) } catch { /* not the computer's */ }
      if (m && typeof m === "object" && m.t !== "error") return ok(m)
      ws.close()
      no(new Refusal(typeof m?.code === "string" ? m.code : m?.error === "not paired" ? "not_paired" : "lost", String(m?.error ?? "")))
    }
  })
}

/** Whole messages over an open connection: sealed, in parts where they're long, and watched, since a dead one says nothing of itself. */
class Sealed {
  private readonly o: Opened
  private readonly hear: (m: Obj) => void
  private readonly over: () => void
  private work: Promise<unknown> = Promise.resolve()
  private coming: Uint8Array[] = []
  private comes = 0
  private long: Bytes[] = []
  private untold = 0
  /** When it last said a word, and when it was first asked something after that. */
  private word = Date.now()
  private askedAt = 0
  private probed = 0
  private readonly clock: ReturnType<typeof setInterval>
  private readonly look = () => { if (!document.hidden) this.probe() }

  constructor(o: Opened, hear: (m: Obj) => void, over: () => void) {
    this.o = o; this.hear = hear; this.over = over
    // One after another: a packed one takes a moment to open, and the next mustn't overtake it
    const comes = (data: unknown) => { this.work = this.work.then(() => this.take(data)).catch(() => this.end()) }
    o.early.forEach(comes)
    o.ws.onmessage = e => comes(e.data)
    o.ws.onclose = () => this.work.then(() => this.end())
    if (o.ws.readyState > WebSocket.OPEN) this.work.then(() => this.end())
    this.clock = setInterval(() => this.watch(), 2000)
    if (typeof document !== "undefined") { document.addEventListener("visibilitychange", this.look); addEventListener("online", this.look) }
  }

  private async take(data: unknown) {
    if (this.ended || !(data instanceof ArrayBuffer)) return
    const frame = new Uint8Array(data)
    let plain: Uint8Array
    try { plain = this.o.receive.open(frame) } catch {
      // The computer says why it closes in the open too, for old apps. Anybody could have written that: it's a lost connection, and the next handshake tells
      return this.end()
    }
    this.word = Date.now(); this.askedAt = this.probed = 0
    if (this.o.parts && (plain[0] === 2 || plain[0] === 3)) {
      if ((this.comes += plain.length) > MOST) return this.end()
      this.coming.push(plain.slice(1))
      if (plain[0] === 2) return
      plain = join(...this.coming); this.coming = []; this.comes = 0
    }
    const m: Obj = JSON.parse(this.o.flagged ? await unpack(plain) : new TextDecoder().decode(plain))
    if (m.t === "got" && m.id === undefined) { this.untold = Math.max(0, this.untold - 1); return this.parts() }
    if (!this.ended) this.hear(m)
  }

  send(m: Obj) {
    if (this.ended) return
    const words = bytesOf(JSON.stringify(m)), plain = this.o.flagged ? join(Uint8Array.of(0), words) : words
    this.askedAt ||= Date.now()
    if (!this.o.parts || plain.length <= PART) return this.o.ws.send(this.o.send.seal(plain))
    for (let at = 0; at < plain.length; at += PART) this.long.push(join(Uint8Array.of(at + PART < plain.length ? 2 : 3), plain.subarray(at, at + PART)))
    this.parts()
  }
  /** A few at once, the next as the computer tells of these: so short messages get through between them. */
  private parts() { while (!this.ended && this.untold < AHEAD && this.long.length) { this.untold++; this.askedAt ||= Date.now(); this.o.ws.send(this.o.send.seal(this.long.shift()!)) } }

  private watch() {
    const now = Date.now()
    if (this.probed) { if (now - this.probed > (this.untold ? 3 : 1) * WORD) this.end() } // a slow way takes long for a part
    else if (this.askedAt && now - this.askedAt > DOUBT || now - this.word > QUIET && !(typeof document !== "undefined" && document.hidden)) this.probe()
  }
  /** Is it there at all? The shortest thing it answers. After a sleep and in another network the socket still says it's open. */
  private probe() {
    if (this.ended || this.probed) return
    this.probed = Date.now()
    this.o.ws.send(this.o.send.seal(join(this.o.flagged ? Uint8Array.of(0) : new Uint8Array(0), bytesOf('{"id":0,"method":"UNSUB","path":"/chats/0"}'))))
  }

  private ended = false
  private end() { if (!this.ended) { this.close(); this.over() } }
  close() {
    this.ended = true
    clearInterval(this.clock)
    if (typeof document !== "undefined") { document.removeEventListener("visibilitychange", this.look); removeEventListener("online", this.look) }
    this.o.ws.close()
  }
}

/** The computer shows that it's itself: the welcome came in the open, but nobody else can seal an answer. */
function proven(o: Opened, hear: (m: Obj) => void, over: (e: Refusal) => void): Promise<{ wire: Sealed; about: Obj }> {
  return new Promise((ok, no) => {
    let there = false
    const fail = (e: Refusal) => { clearTimeout(late); if (there) over(e); else { there = true; wire.close(); no(e) } }
    const wire = new Sealed(o, m => {
      if (m.t === "error" && m.id === undefined) { wire.close(); return fail(new Refusal(String(m.code ?? "lost"), String(m.error ?? ""))) } // sealed: its own word
      if (there) { if (m.id !== 0) hear(m); return }
      if (m.id !== 0) return
      there = true
      clearTimeout(late)
      ok({ wire, about: m.body ?? {} })
    }, () => fail(new Refusal("lost")))
    const late = setTimeout(() => fail(new Refusal("lost")), OPENS)
    wire.send({ id: 0, method: "GET", path: "/api/version" })
  })
}

/** The way to one of the browser's computers. */
export const through = (relay: string, c: Computer): Dial => ears => {
  let over = false, ws: WebSocket | undefined, wire: Sealed | undefined
  const end = (e: unknown) => {
    if (over) return
    over = true
    const code = e instanceof Refusal ? e.code : "lost"
    ears.closed(code === "not_paired" ? "out" : code === "asleep" ? "asleep" : "lost")
  }
  shake(relay, c, undefined, s => { ws = s; if (over) s.close() }).then(async o => {
    if (over) return o.ws.close()
    const p = await proven(o, m => { if (!over) ears.message(m) }, end)
    if (over) return p.wire.close()
    wire = p.wire
    ears.welcome({ name: p.about.name || o.said.name || c.name, api: p.about.api ?? o.said.api ?? 1, run: o.said.run ?? "", system: p.about.system, version: p.about.version } satisfies Welcome)
  }).catch(end)
  return { send: m => wire?.send(m), close: () => { over = true; wire?.close(); ws?.close() } }
}

/** What stands behind the digits: the link, from the computer that shows them. */
export async function linkOf(d: Digits, relay = RELAY): Promise<PairLink> {
  let r: Response
  try { r = await fetch(`${relay.replace(/^ws/, "http")}/v1/code/${d.room}`, { credentials: "omit", referrerPolicy: "no-referrer" }) } catch { throw new Refusal("lost") }
  if (r.status === 429) throw new Refusal("too_many")
  const id = r.ok ? (await r.json().catch(() => null))?.mac : null
  if (!isComputerId(id)) throw new Refusal(r.ok || r.status === 404 ? "wrong_digits" : "lost")
  const x = await d.begin(id), ws = new WebSocket(`${relay}/v1/phone?id=${id}`)
  ws.binaryType = "arraybuffer"
  try {
    const a = await first(ws, bytesOf(JSON.stringify({ t: "code", room: d.room, share: toBase64(x.share) }))), share = fromBase64(a.share)
    if (!share) throw new Refusal("lost")
    const keys = await x.keys(share), b = await next(ws, bytesOf(JSON.stringify({ t: "proof", proof: toBase64(keys.proof) }))), box = fromBase64(b.box)
    if (!box || box.length < 28) throw new Refusal("lost")
    // Only who knows the digits can have sealed it: this is what tells the computer from somebody in between
    const link = pairLink(new TextDecoder().decode(openBox(keys.box, box)))
    if (link?.id !== id) throw new Refusal("lost")
    return link
  } finally { ws.close() }
}
/** Another question on a socket that's open. */
function next(ws: WebSocket, words: Bytes): Promise<Obj> {
  if (ws.readyState !== WebSocket.OPEN) return Promise.reject(new Refusal("lost"))
  const answer = first(ws, words)
  ws.send(words)
  return answer
}

/** Ties this browser to the computer of the link. Tied to it before, it goes with the same key, so it's the same device there. */
export async function tie(link: PairLink, name: string, relay = RELAY): Promise<Computer> {
  if (link.relay !== relay) throw new Refusal("elsewhere")
  const had = (await computers().catch(() => { throw new Refusal("not_kept") })).find(c => c.id === link.id)
  const mine = had ? { me: had.me, ...(had.locked && { locked: had.locked }) } : await keyToKeep().catch(() => { throw new Refusal("old_browser") })
  const c: Computer = { id: link.id, name: link.name, key: link.key, ...mine, added: had?.added ?? Date.now() }
  // Before the code is used up: it's good for once
  if (!had) await keep(c).catch(async () => { await forget(c.id).catch(() => {}); throw new Refusal("not_kept") })
  const open = async (pair?: { secret: Bytes; name: string }) => { const p = await proven(await shake(relay, c, pair), () => {}, () => {}); p.wire.close(); return p.about }
  try {
    // The answer got lost: perhaps this browser is on the computer's list by now
    const about = await open({ secret: link.secret, name }).catch(e => { if (e instanceof Refusal && e.code === "lost") return open().catch(() => { throw e }); throw e })
    if (typeof about.name === "string" && about.name) c.name = about.name
  } catch (e) {
    if (!had) await forget(c.id).catch(() => {})
    throw e
  }
  await keep(c).catch(() => { throw new Refusal("not_kept") })
  return c
}

/** "Chrome, Mac": for the computer's list of devices, where the user tells them apart. */
export function browserName(agent: string, touch = 0): string {
  const of = (all: [string, string][]) => all.find(([mark]) => agent.includes(mark))?.[1]
  const which = of([["Electron/", "Lunokod Electron"], ["Edg", "Edge"], ["OPR/", "Opera"], ["YaBrowser/", "Yandex Browser"], ["Vivaldi/", "Vivaldi"], ["Firefox/", "Firefox"], ["FxiOS/", "Firefox"], ["Chrome/", "Chrome"], ["CriOS/", "Chrome"], ["Safari/", "Safari"]]) ?? "Browser"
  const on = of([["iPhone", "iPhone"], ["iPad", "iPad"], ["Android", "Android"], ["CrOS", "ChromeOS"], ["Windows", "Windows"], ["Macintosh", touch > 1 ? "iPad" : "Mac"], ["Linux", "Linux"]])
  return on ? `${which}, ${on}` : which
}
