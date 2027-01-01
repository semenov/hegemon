import assert from "node:assert/strict"
import { readFileSync } from "node:fs"
import { afterEach, beforeEach, test } from "node:test"
import { deflateRawSync } from "node:zlib"
import { computers, forget, pairLink, relayOf, rename } from "../src/net/computers.ts"
import { Digits, lift } from "../src/net/digits.ts"
import { browserName, linkOf, Refusal, through, tie } from "../src/net/relay.ts"
import { type Bytes, bytesOf, channelKeys, fromBase64, hkdf, hmac, join, newKey, newLocked, openBox, Opener, pairProof, rawKey, Sealer, sha256, toBase64, unlock, unpack } from "../src/net/seal.ts"

const v = JSON.parse(readFileSync(new URL("../../protocol/crypto.json", import.meta.url), "utf8"))
const hex = (s: string): Bytes => Uint8Array.from(s.match(/../g) ?? [], x => parseInt(x, 16)), un = (b: Uint8Array) => Buffer.from(b).toString("hex")
/** A private key from its bytes: the page itself never has one. */
async function pair(secret: string, pub: string): Promise<CryptoKeyPair> {
  const X = { name: "X25519" }, privateKey = await crypto.subtle.importKey("pkcs8", hex("302e020100300506032b656e04220420" + secret), X, false, ["deriveBits"])
  return { privateKey, publicKey: await crypto.subtle.importKey("raw", hex(pub), X, true, []) }
}
const h = v.handshake

test("the handshake gives the keys every app gets", async () => {
  const keys = await channelKeys(await pair(h.device_private, h.device_key), await pair(h.device_eph_private, h.device_eph), hex(h.computer_key), hex(h.computer_eph))
  assert.equal(un(await pairProof(hex(h.pair_secret), hex(h.device_key), hex(h.device_eph))), h.pair_proof)
  const send = new Sealer(keys.send), receive = new Opener(keys.receive)
  assert.equal(v.messages.length, 3)
  for (const m of v.messages) {
    if (m.from === "device") { assert.equal(un(send.seal(hex(m.plain))), m.sealed); continue }
    const plain = receive.open(hex(m.sealed))
    assert.equal(un(plain), m.plain)
    assert.equal(await unpack(plain), m.text)
  }
})

test("a message that was changed, repeated, sent back or left without its number doesn't open", async () => {
  const key = hex("11".repeat(32)), s = new Sealer(key), a = s.seal(bytesOf("a")), b = s.seal(bytesOf("b")), o = new Opener(key)
  assert.equal(un(o.open(a)), un(bytesOf("a")))
  assert.throws(() => o.open(a))
  for (let i = 0; i < b.length; i++) { const x = b.slice(); x[i] ^= 1; assert.throws(() => o.open(x), `byte ${i}`) }
  assert.throws(() => o.open(b.subarray(0, 20)))
  assert.throws(() => new Opener(hex("12".repeat(32))).open(b))
  assert.equal(un(o.open(b)), un(bytesOf("b"))) // the bad ones haven't moved the count
  assert.throws(() => o.open(a))
})

test("a key of small order makes no channel", async () => {
  await assert.rejects(channelKeys(await newKey(), await newKey(), new Uint8Array(32), hex(h.computer_eph)))
  await assert.rejects(channelKeys(await newKey(), await newKey(), hex(h.computer_key), new Uint8Array(32)))
})

test("a private key can't be taken out", async () => {
  const k = await newKey()
  assert.equal(k.privateKey.extractable, false)
  for (const f of ["pkcs8", "jwk", "raw"] as const) await assert.rejects(crypto.subtle.exportKey(f as "jwk", k.privateKey))
})

test("a locked key is the same key, and can't be taken out once it's unlocked", async () => {
  const l = await newLocked(), a = await unlock(l), b = await unlock(l), other = await newKey()
  assert.deepEqual([l.by.extractable, a.privateKey.extractable, l.open.length], [false, false, 32])
  for (const f of ["pkcs8", "jwk"] as const) await assert.rejects(crypto.subtle.exportKey(f as "jwk", a.privateKey))
  await assert.rejects(crypto.subtle.exportKey("raw", l.by))
  const x = async (mine: CryptoKeyPair, theirs: CryptoKeyPair) => un(new Uint8Array(await crypto.subtle.deriveBits({ name: "X25519", public: theirs.publicKey }, mine.privateKey, 256)))
  assert.equal(await x(a, other), await x(other, b))
  await assert.rejects(unlock({ ...l, box: l.box.map((v, i) => i ? v : v ^ 1) }))
})

test("a packed message has a limit, and an unknown packing is refused", async () => {
  assert.equal(await unpack(join(Uint8Array.of(1), deflateRawSync(Buffer.from("Привет 👋🏽".repeat(9000))))), "Привет 👋🏽".repeat(9000))
  await assert.rejects(unpack(join(Uint8Array.of(1), deflateRawSync(Buffer.alloc((64 << 20) + 1)))))
  await assert.rejects(unpack(Uint8Array.of(7, 1)))
})

const P256 = { name: "ECDH", namedCurve: "P-256" }
async function p256(secret: string): Promise<CryptoKey> {
  return crypto.subtle.importKey("pkcs8", hex("3041020100301306072a8648ce3d020106082a8648ce3d030107042730250201010420" + secret), P256, false, ["deriveBits"])
}
test("the digits give what every app gets", async () => {
  const d = v.digits, x = await Digits.of(d.typed)!.begin(d.computer_id, await p256(d.device_private)), k = await x.keys(hex(d.computer_share))
  assert.equal(un(x.share), d.device_share); assert.equal(un(k.proof), d.device_proof); assert.equal(un(k.box), d.link_key)
  assert.equal(Digits.of(d.typed)!.room, "481")
  for (const s of ["48105293", "4810529371234", "48105293a", ""]) assert.equal(Digits.of(s), null, s)
  assert.equal(lift(new Uint8Array(32).fill(255)), null)
  await assert.rejects(x.keys(new Uint8Array(32).fill(255)))
})

const ID = "0123456789abcdef0123456789abcdef", RELAY = "wss://lunokod.semenov.ai"
const linkWith = (key: Uint8Array, secret: Uint8Array, more = "") => `lunokod://pair?relay=${encodeURIComponent(RELAY)}&mac=${ID}&key=${Buffer.from(key).toString("base64url")}&secret=${Buffer.from(secret).toString("base64url")}&name=Vlad%27s+Mac${more}`

test("a link is taken in each of its forms, and nothing else is", () => {
  const link = linkWith(hex(h.computer_key), hex(h.pair_secret), "&at=192.168.1.5%3A4000"), q = link.split("?")[1]
  for (const s of [link, `  ${link}\n`, `https://lunokod.semenov.ai/pair#${q}`, `https://web.lunokod.app/#${q}`, "#" + q]) {
    const l = pairLink(s)
    assert.ok(l, s)
    assert.deepEqual([l.relay, l.id, l.name, un(l.key), un(l.secret)], [RELAY, ID, "Vlad's Mac", h.computer_key, h.pair_secret])
  }
  for (const s of ["", "https://example.com/", link.replace(ID, "abc"), link.replace("&secret", "&x"), link.replace("&key=", "&key=AA"), link.replace(encodeURIComponent(RELAY), "https%3A%2F%2Fx.y"), "say " + link]) assert.equal(pairLink(s), null, s)
  assert.equal(relayOf("wss://hegemon.semenov.ai"), RELAY)
  assert.equal(relayOf("wss://evil.example/"), "wss://evil.example")
  assert.equal(relayOf("ws://127.0.0.1:18471"), "ws://127.0.0.1:18471")
  for (const s of ["ws://evil.example", "wss://a.b/path", "wss://u:p@a.b", "wss://a.b?x=1", "https://a.b"]) assert.equal(relayOf(s), null, s)
})

test("the browser says which it is", () => {
  const mac = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko)"
  assert.equal(browserName(mac + " Version/26.0 Safari/605.1.15"), "Safari, Mac")
  assert.equal(browserName(mac + " Version/26.0 Safari/605.1.15", 5), "Safari, iPad")
  assert.equal(browserName("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/144.0.0.0 Safari/537.36 Edg/144.0"), "Edge, Windows")
  assert.equal(browserName("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) lunokod-electron/0.1.0 Chrome/150.0.0.0 Electron/45.8.3 Safari/537.36"), "Lunokod Electron, Mac")
  assert.equal(browserName("curl"), "Browser")
})

// ---- a computer behind a relay, both made up here ----

let me: CryptoKeyPair, secret: Bytes, known: Set<string>, tied: string[], answers: (m: any, say: (m: any, how?: "parts") => void, socket: Fake) => void, atHello: (m: any, socket: Fake) => any
let heard: any[], got: number

class Fake {
  static OPEN = 1
  static last: Fake
  binaryType = ""; readyState = 0
  onopen: (() => void) | null = null; onmessage: ((e: any) => void) | null = null; onclose: ((e: any) => void) | null = null
  private send1?: Sealer; private receive?: Opener; private long: Bytes[] = []; private busy = Promise.resolve()
  readonly url: string
  constructor(url: string) { this.url = url; Fake.last = this; setTimeout(() => { if (this.readyState === 0) { this.readyState = 1; this.onopen?.() } }) }
  give(data: unknown) { setTimeout(() => { if (this.readyState === 1) this.onmessage?.({ data }) }) }
  close(code = 1000) { if (this.readyState < 3) { this.readyState = 3; setTimeout(() => this.onclose?.({ code })) } }
  send(b: Bytes) { this.busy = this.busy.then(() => this.hear(b)).catch(() => this.close()) } // as the computer does with a bad frame
  seal(plain: Uint8Array) { this.give(this.send1!.seal(plain).buffer) }
  say = (m: any, how?: "parts") => {
    const words = bytesOf(JSON.stringify(m)), packed = join(Uint8Array.of(1), deflateRawSync(words)), whole = packed.length < words.length ? packed : join(Uint8Array.of(0), words)
    if (!how) return this.seal(whole)
    for (let at = 0; at < whole.length; at += 1000) this.seal(join(Uint8Array.of(at + 1000 < whole.length ? 2 : 3), whole.subarray(at, at + 1000)))
  }
  private async hear(b: Bytes) {
    if (this.receive) {
      let plain = this.receive.open(b)
      if (plain[0] === 2 || plain[0] === 3) {
        assert.ok(plain.length <= (16 << 10) + 1)
        got++
        this.long.push(plain.slice(1) as Bytes); this.seal(join(Uint8Array.of(0), bytesOf('{"t":"got"}')))
        if (plain[0] === 2) return
        plain = join(...this.long); this.long = []
      }
      const m = JSON.parse(await unpack(plain))
      heard.push(m)
      return answers(m, this.say, this)
    }
    const m = JSON.parse(new TextDecoder().decode(b)), key = fromBase64(m.key)!, eph = fromBase64(m.eph)!, plain = atHello(m, this)
    if (plain) return this.give(JSON.stringify(plain))
    if (m.t === "pair") {
      if (un(fromBase64(m.proof)!) !== un(await pairProof(secret, key, eph))) return this.give('{"t":"error","code":"pairing_over","error":"no"}')
      known.add(un(key)); tied.push(m.name + "/" + m.kind)
    } else if (!known.has(un(key))) { this.give('{"t":"error","code":"not_paired","error":"not paired"}'); return }
    const now = await newKey(), mine = await rawKey(now.publicKey)
    const x = async (a: CryptoKeyPair, p: Bytes) => new Uint8Array(await crypto.subtle.deriveBits({ name: "X25519", public: await crypto.subtle.importKey("raw", p, "X25519", false, []) }, a.privateKey, 256))
    const ikm = join(await x(me, key), await x(now, eph), await x(me, eph)), salt = await sha256(bytesOf("hangar-v1"), key, eph, mine)
    this.receive = new Opener(await hkdf(ikm, salt, "phone→mac")); this.send1 = new Sealer(await hkdf(ikm, salt, "mac→phone"))
    this.give(JSON.stringify({ t: "welcome", eph: toBase64(mine), name: "Mac", api: 16, run: "r1", compress: "deflate", parts: true }))
  }
}

const holdsX = (v: any): boolean => v instanceof CryptoKey ? v.algorithm.name === "X25519" : !!v && typeof v === "object" && !ArrayBuffer.isView(v) && Object.values(v).some(holdsX)
/** As much of IndexedDB as computers.ts needs. `safari`: all that was stored with an X25519 key comes back as null. */
function memory(safari = false) {
  const all = new Map<string, any>(), asked = (f: () => any) => { const r: any = {}; setTimeout(() => { r.result = f(); if (safari && Array.isArray(r.result)) r.result = r.result.map((c: any) => holdsX(c) ? null : c); r.onsuccess?.() }); return r }
  const db = { close() {}, createObjectStore() {}, transaction: () => {
    const t: any = { objectStore: () => ({ getAll: () => asked(() => [...all.values()]), put: (c: any) => asked(() => { all.set(c.id, c) }), delete: (id: string) => asked(() => { all.delete(id) }) }) }
    setTimeout(() => t.oncomplete?.(), 5)
    return t
  } }
  return { open: () => asked(() => db) }
}

const version: typeof answers = (m, say) => { if (m.path === "/api/version") say({ id: m.id, status: 200, body: { api: 16, name: "Studio", system: "mac" } }) }
const was = { structuredClone: globalThis.structuredClone, WebSocket: globalThis.WebSocket, fetch: globalThis.fetch }
beforeEach(async () => {
  Object.assign(globalThis, { WebSocket: Fake, indexedDB: memory() })
  me = await newKey(); secret = hex("05".repeat(32)); known = new Set(); tied = []; heard = []; got = 0
  answers = version
  atHello = () => null
})
afterEach(() => { Object.assign(globalThis, was) })
const theLink = async () => pairLink(linkWith(await rawKey(me.publicKey), secret))!
const refused = (code: string) => (e: unknown) => { assert.ok(e instanceof Refusal, String(e)); assert.equal(e.code, code); return true }

/** Talks to it: what comes, how it ends. */
async function talk() {
  const [c] = await computers(), said: any = { came: [] }
  await new Promise<void>(ok => { said.wire = through(RELAY, c)({ welcome: w => { said.welcome = w; ok() }, message: m => said.came.push(m), closed: why => { said.why = why; said.over?.(); ok() } }) })
  said.end = () => said.why ?? new Promise(ok => { said.over = () => ok(said.why) })
  return said
}
const until = async (f: () => unknown) => { for (let i = 0; i < 400 && !f(); i++) await new Promise(ok => setTimeout(ok, 5)); assert.ok(f()) }

test("a browser ties itself by a link, is known afterwards, and talks", async () => {
  const c = await tie(await theLink(), "Chrome, Mac")
  assert.deepEqual([c.name, tied, (await computers()).length], ["Studio", ["Chrome, Mac/browser"], 1])
  const t = await talk()
  assert.deepEqual([t.welcome.name, t.welcome.system, t.welcome.run], ["Studio", "mac", "r1"])
  answers = (m, say) => { if (m.path === "/long") say({ id: m.id, status: 200, body: { back: m.body.text } }, "parts"); say({ t: "list", n: m.id }) }
  const text = Array.from({ length: 30_000 }, (_, i) => (i * 7919).toString(36)).join(" ")
  t.wire.send({ id: 5, method: "POST", path: "/long", body: { text } }); t.wire.send({ id: 6, method: "GET", path: "/short" })
  await until(() => t.came.length === 3)
  assert.equal(t.came.find((m: any) => m.id === 5).body.back, text)
  assert.ok(got > 5)
  assert.ok(heard.findIndex(m => m.id === 6) < heard.findIndex(m => m.id === 5), "a short one gets through between the parts")
  t.wire.close()
  answers = version
  // Tied again it's the same device
  await tie(await theLink(), "Chrome, Mac")
  assert.equal(known.size, 1); assert.equal((await computers()).length, 1)
})

/** Safari 27, as it was measured in the simulator. */
const asSafari = () => Object.assign(globalThis, { indexedDB: memory(true), structuredClone: (v: any) => { if (holdsX(v)) throw new TypeError("Unable to deserialize data."); return was.structuredClone(v) } })

test("Safari, which can't store the key: it's kept locked, the browser stays the same device", async () => {
  asSafari()
  await tie(await theLink(), "Safari, iPhone")
  assert.equal((await talk()).welcome.name, "Studio")
  const [c] = await computers()
  assert.ok(c.locked); assert.equal(c.me.privateKey.extractable, false)
  await rename(c.id, "Other")
  assert.equal((await computers())[0].name, "Other")
  assert.equal((await talk()).welcome.name, "Studio")
  await tie(await theLink(), "Safari, iPhone")
  assert.equal(known.size, 1); assert.equal((await computers()).length, 1)
  await forget(c.id)
  assert.deepEqual(await computers(), [])
})

test("where the key can be stored it's stored itself; a row that can't be read is passed over", async () => {
  await tie(await theLink(), "x")
  assert.equal((await computers())[0].locked, undefined)
  const [c] = await computers(), db = globalThis.indexedDB as any
  asSafari()
  // What a try with the page before this one has left in Safari
  const r = indexedDB.open("x")
  await new Promise(ok => { r.onsuccess = ok })
  r.result.transaction("computers", "readwrite").objectStore("computers").put(c)
  await until(() => true); await new Promise(ok => setTimeout(ok, 10))
  assert.deepEqual(await computers(), [])
  await tie(await theLink(), "x")
  assert.equal((await computers()).length, 1)
  Object.assign(globalThis, { indexedDB: db, structuredClone: was.structuredClone })
  assert.equal((await computers()).length, 1)
})

test("a wrong code, another relay, a computer that's off: nothing is kept", async () => {
  const link = await theLink()
  await assert.rejects(tie({ ...link, secret: hex("06".repeat(32)) }, "x"), refused("pairing_over"))
  await assert.rejects(tie({ ...link, relay: "wss://evil.example" }, "x"), refused("elsewhere"))
  atHello = (_, s) => { s.close(4404); return { t: "" } }
  await assert.rejects(tie(link, "x"), refused("asleep"))
  assert.deepEqual(await computers(), [])
})

test("the answer to a tying was lost: the browser asks whether it's tied already", async () => {
  let first = true
  atHello = (m, s) => { if (!first) return null; first = false; known.add(un(fromBase64(m.key)!)); s.close(1006); return { t: "" } }
  await tie(await theLink(), "x")
  assert.equal((await computers()).length, 1)
})

test("somebody in between can't pass for the computer", async () => {
  const link = await theLink()
  me = await newKey() // whoever answers hasn't the key of the link
  await assert.rejects(tie(link, "x"), refused("lost"))
  assert.deepEqual(await computers(), [])
})

test("what isn't sealed isn't believed once the keys are there; the computer's own word is", async () => {
  await tie(await theLink(), "x")
  let t = await talk()
  Fake.last.give(new Uint8Array(bytesOf('{"t":"error","code":"not_paired","error":"not paired"}')).buffer)
  assert.equal(await t.end(), "lost")
  t = await talk()
  Fake.last.say({ t: "error", code: "not_paired", error: "not paired" })
  assert.equal(await t.end(), "out")
  known.clear()
  assert.equal(await (await talk()).end(), "out")
  assert.equal((await computers()).length, 1) // the relay could have said that: the key stays till the person takes it off
})

test("a computer that's off is told from a lost connection", async () => {
  await tie(await theLink(), "x")
  atHello = (_, s) => { s.close(4404); return { t: "" } }
  assert.equal((await talk()).why, "asleep")
  atHello = (_, s) => { s.close(1006); return { t: "" } }
  assert.equal((await talk()).why, "lost")
})

/** The computer's side of the digits, with its own secret `digits`. */
async function showing(digits: string, link: string, id = ID) {
  const [room, code] = [digits.slice(0, -6), digits.slice(-6)], seed = join(...["hegemon-code-v1", code, room, ID].map(s => { const b = bytesOf(s); return join(Uint8Array.of(b.length >> 8, b.length & 255), b) }))
  const own = await crypto.subtle.generateKey(P256, false, ["deriveBits"]) as CryptoKeyPair
  const times = async (p: Bytes) => new Uint8Array(await crypto.subtle.deriveBits({ name: "ECDH", public: await crypto.subtle.importKey("raw", p, P256, false, []) }, own.privateKey, 256))
  let point: Bytes | null = null
  for (let i = 0; !point; i++) point = lift(await sha256(seed, Uint8Array.of(i)))
  const share = await times(point)
  globalThis.fetch = (async (u: string) => { assert.equal(u, `https://lunokod.semenov.ai/v1/code/${room}`); return new Response(JSON.stringify({ mac: id })) }) as typeof fetch
  let theirs: Bytes
  class Shows extends Fake {
    override send(b: Bytes) { this.step(JSON.parse(new TextDecoder().decode(b))) }
    private async step(m: any) {
      if (m.t === "code") { theirs = fromBase64(m.share)!; return this.give(JSON.stringify({ t: "code", share: toBase64(share) })) }
      const z = await times(lift(theirs)!), salt = await sha256(bytesOf("hegemon-code-v1"), theirs, share)
      if (un(fromBase64(m.proof)!) !== un(await hmac(await hkdf(z, salt, "proof"), bytesOf("device")))) return this.give('{"t":"error","code":"wrong_digits","error":"no"}')
      this.give(JSON.stringify({ t: "link", box: toBase64(new Sealer(await hkdf(z, salt, "link")).seal(bytesOf(link))) }))
    }
  }
  Object.assign(globalThis, { WebSocket: Shows })
}
test("by digits comes the link, and only by the right ones", async () => {
  const link = linkWith(await rawKey(me.publicKey), secret)
  await showing("481052937", link)
  assert.deepEqual(await linkOf(Digits.of("481 052 937")!, RELAY), pairLink(link))
  await assert.rejects(linkOf(Digits.of("481 052 938")!, RELAY), refused("wrong_digits"))
  // The relay leads to another computer: the digits don't fit there, whatever they are
  await showing("481052937", link, "f".repeat(32))
  await assert.rejects(linkOf(Digits.of("481 052 937")!, RELAY), refused("wrong_digits"))
  globalThis.fetch = (async () => new Response("", { status: 404 })) as typeof fetch
  await assert.rejects(linkOf(Digits.of("481 052 937")!, RELAY), refused("wrong_digits"))
  assert.throws(() => openBox(hex("00".repeat(32)), new Uint8Array(40)))
})
