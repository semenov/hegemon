import { chacha20poly1305 } from "@noble/ciphers/chacha.js"

// The encryption between a device and the computer, the same as every app's (docs/protocol.md, The handshake; backend/e2e.go). The browser's own
// WebCrypto does all of it but the cipher: ChaCha20-Poly1305 isn't in it, so that one is @noble/ciphers. Held by protocol/crypto.json (test/relay.test.ts).

export type Bytes = Uint8Array<ArrayBuffer>
const utf8 = new TextEncoder()
export const bytesOf = (s: string): Bytes => utf8.encode(s)

export function join(...all: Uint8Array[]): Bytes {
  const out = new Uint8Array(all.reduce((n, b) => n + b.length, 0))
  let at = 0
  for (const b of all) { out.set(b, at); at += b.length }
  return out
}
export function toBase64(b: Uint8Array): string {
  let s = ""
  for (const x of b) s += String.fromCharCode(x)
  return btoa(s)
}
/** Null for what isn't base64, of either alphabet. */
export function fromBase64(s: unknown): Bytes | null {
  if (typeof s !== "string") return null
  try { return Uint8Array.from(atob(s.replace(/-/g, "+").replace(/_/g, "/")), c => c.charCodeAt(0)) } catch { return null }
}

export const sha256 = async (...all: Uint8Array[]): Promise<Bytes> => new Uint8Array(await crypto.subtle.digest("SHA-256", join(...all)))
export async function hkdf(secret: Bytes, salt: Bytes, info: string): Promise<Bytes> {
  const key = await crypto.subtle.importKey("raw", secret, "HKDF", false, ["deriveBits"])
  return new Uint8Array(await crypto.subtle.deriveBits({ name: "HKDF", hash: "SHA-256", salt, info: bytesOf(info) }, key, 256))
}
export async function hmac(secret: Bytes, ...what: Uint8Array[]): Promise<Bytes> {
  const key = await crypto.subtle.importKey("raw", secret, { name: "HMAC", hash: "SHA-256" }, false, ["sign"])
  return new Uint8Array(await crypto.subtle.sign("HMAC", key, join(...what)))
}

/** A key pair whose private half can't be taken out, not even by this page. */
export const newKey = () => crypto.subtle.generateKey({ name: "X25519" }, false, ["deriveBits"]) as Promise<CryptoKeyPair>
/** A private key locked by another one, for a browser that can't store an X25519 key; the other can't be taken out and can be stored. */
export type Locked = { by: CryptoKey; iv: Bytes; box: Bytes; open: Bytes }

/** Safari 27 can't copy an X25519 key: structuredClone throws, and IndexedDB gives null for all that was stored with it (docs/web-app.md, The key). */
export function canStore(k: CryptoKey): boolean { try { return structuredClone(k)?.type === k.type } catch { return false } }

/** A new key pair, locked. The pair to use is `unlock` of it: the one that can be taken out, which locking needs, stays in here. */
export async function newLocked(): Promise<Locked> {
  const pair = await crypto.subtle.generateKey({ name: "X25519" }, true, ["deriveBits"]) as CryptoKeyPair
  const by = await crypto.subtle.generateKey({ name: "AES-GCM", length: 256 }, false, ["wrapKey", "unwrapKey"]), iv = crypto.getRandomValues(new Uint8Array(12))
  return { by, iv, box: new Uint8Array(await crypto.subtle.wrapKey("pkcs8", pair.privateKey, by, { name: "AES-GCM", iv })), open: await rawKey(pair.publicKey) }
}
/** The private half can't be taken out here either. */
export async function unlock(l: Locked): Promise<CryptoKeyPair> {
  const X = { name: "X25519" }
  const [privateKey, publicKey] = await Promise.all([crypto.subtle.unwrapKey("pkcs8", l.box, l.by, { name: "AES-GCM", iv: l.iv }, X, false, ["deriveBits"]), crypto.subtle.importKey("raw", l.open, X, true, [])])
  return { privateKey, publicKey }
}
export const rawKey = async (k: CryptoKey): Promise<Bytes> => new Uint8Array(await crypto.subtle.exportKey("raw", k))
/** WebCrypto itself refuses a key that makes a secret of zeros. */
async function agree(mine: CryptoKey, theirs: Bytes): Promise<Bytes> {
  const key = await crypto.subtle.importKey("raw", theirs, { name: "X25519" }, false, [])
  return new Uint8Array(await crypto.subtle.deriveBits({ name: "X25519", public: key }, mine, 256))
}

/** Of a connection: `me` is the browser's permanent key, `now` the one for this connection; `computer` and `eph` the computer's. */
export async function channelKeys(me: CryptoKeyPair, now: CryptoKeyPair, computer: Bytes, eph: Bytes): Promise<{ send: Bytes; receive: Bytes }> {
  const secret = join(await agree(me.privateKey, computer), await agree(now.privateKey, eph), await agree(now.privateKey, computer))
  const salt = await sha256(bytesOf("hangar-v1"), await rawKey(me.publicKey), await rawKey(now.publicKey), eph)
  return { send: await hkdf(secret, salt, "phone→mac"), receive: await hkdf(secret, salt, "mac→phone") }
}

/** What shows that whoever ties itself has seen the code. */
export const pairProof = (secret: Bytes, key: Bytes, eph: Bytes) => hmac(secret, bytesOf("hangar-pair-v1"), key, eph)

/** One way of a connection: the messages are numbered, so none can be left out of order or come twice. */
export class Sealer {
  private n = 0
  private readonly key: Bytes
  constructor(key: Bytes) { this.key = key }
  seal(plain: Uint8Array): Bytes {
    const nonce = new Uint8Array(12), v = new DataView(nonce.buffer), n = this.n++
    v.setUint32(4, Math.floor(n / 2 ** 32)); v.setUint32(8, n >>> 0)
    return join(nonce, chacha20poly1305(this.key, nonce).encrypt(plain))
  }
}
export class Opener {
  private next = 0
  private readonly key: Bytes
  constructor(key: Bytes) { this.key = key }
  /** Throws if it isn't the computer's, was changed on the way, or was here before. */
  open(frame: Uint8Array): Uint8Array {
    if (frame.length < 28) throw new Error("bad frame")
    const v = new DataView(frame.buffer, frame.byteOffset), n = v.getUint32(4) * 2 ** 32 + v.getUint32(8)
    if (v.getUint32(0) !== 0 || n < this.next || !Number.isSafeInteger(n)) throw new Error("replayed frame")
    const plain = openBox(this.key, frame)
    this.next = n + 1
    return plain
  }
}
/** nonce ‖ ciphertext ‖ tag. */
export const openBox = (key: Bytes, box: Uint8Array): Uint8Array => chacha20poly1305(key, box.subarray(0, 12)).decrypt(box.subarray(12))

const MOST = 64 << 20
/** A message's text. Its first byte says how it's packed: 0 as it is, 1 raw DEFLATE. */
export async function unpack(m: Uint8Array): Promise<string> {
  if (m[0] === 0) return new TextDecoder().decode(m.subarray(1))
  if (m[0] !== 1) throw new Error("unknown message encoding")
  const from = new Blob([m.slice(1)]).stream().pipeThrough(new DecompressionStream("deflate-raw")).getReader(), text = new TextDecoder()
  let s = "", n = 0
  for (;;) {
    const { done, value } = await from.read()
    if (done) return s + text.decode()
    if ((n += value.length) > MOST) { from.cancel().catch(() => {}); throw new Error("too long") }
    s += text.decode(value, { stream: true })
  }
}
