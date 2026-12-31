import { type Bytes, fromBase64 } from "./seal.ts"

// The computers this browser is tied to, each with the browser's key for it. The private key is kept as WebCrypto's own object that can't be taken
// out: a script in the page could use it while the page is open, and never carry it away. IndexedDB can hold such a one; localStorage can't.

export type Computer = { id: string; name: string; key: Bytes; me: CryptoKeyPair; added: number }

const NAME = "lunokod-computers", STORE = "computers", CURRENT = "computer"

function asked<T>(r: IDBRequest<T>): Promise<T> { return new Promise((ok, no) => { r.onsuccess = () => ok(r.result); r.onerror = () => no(r.error) }) }
async function within<T>(mode: IDBTransactionMode, what: (s: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  const r = indexedDB.open(NAME, 1)
  r.onupgradeneeded = () => r.result.createObjectStore(STORE, { keyPath: "id" })
  const db = await asked(r)
  try {
    const t = db.transaction(STORE, mode), over = new Promise<void>((ok, no) => { t.oncomplete = () => ok(); t.onabort = t.onerror = () => no(t.error) })
    const [got] = await Promise.all([asked(what(t.objectStore(STORE))), over])
    return got
  } finally { db.close() }
}

export async function computers(): Promise<Computer[]> {
  return (await within("readonly", s => s.getAll()) as Computer[]).sort((a, b) => a.added - b.added)
}
/** The one that's on the screen, of these. */
export function currentOf(all: Computer[]): Computer | undefined {
  let id: string | null = null
  try { id = localStorage.getItem(CURRENT) } catch { /* the first then */ }
  return all.find(c => c.id === id) ?? all[0]
}
export function choose(id: string) { try { localStorage.setItem(CURRENT, id) } catch { /* the first is shown */ } }

/** Kept, and there when it's looked for: a private window may take it and keep nothing, or not know how to hold a key. */
export async function keep(c: Computer) {
  await within("readwrite", s => s.put(c))
  const there = (await computers()).find(x => x.id === c.id)
  if (there?.me?.privateKey?.type !== "private") throw new Error("not kept")
}
export async function rename(id: string, name: string) {
  const c = (await computers()).find(c => c.id === id)
  if (c && name && c.name !== name) await within("readwrite", s => s.put({ ...c, name }))
}
export async function forget(id: string) {
  await within("readwrite", s => s.delete(id))
  // What was being written there, too (Composer)
  try { sessionStorage.clear(); if (localStorage.getItem(CURRENT) === id) localStorage.removeItem(CURRENT) } catch { /* there was nothing */ }
}

/** What ties a device: the link of the QR code, in either form, or the part after # that the page is opened with. */
export type PairLink = { relay: string; id: string; key: Bytes; secret: Bytes; name: string }

export const isComputerId = (s: unknown): s is string => typeof s === "string" && /^[0-9a-f]{32}$/.test(s)

export function pairLink(s: string): PairLink | null {
  const query = /^\s*(?:https?:\/\/[^/?#\s]+\/(?:pair)?#|hegemon:\/\/pair\?|#)([^#\s]+)\s*$/.exec(s)?.[1]
  if (!query) return null
  const q = new URLSearchParams(query), relay = relayOf(q.get("relay") ?? ""), id = q.get("mac"), key = fromBase64(q.get("key")), secret = fromBase64(q.get("secret"))
  if (!relay || !isComputerId(id) || key?.length !== 32 || !secret?.length) return null
  const name = [...(q.get("name") ?? "").replace(/\s+/g, " ").trim()].slice(0, 60).join("")
  return { relay, id, key, secret, name: name || "Mac" }
}

/** Older addresses of ours are the same server (docs/protocol.md, The relay). */
const OURS = "wss://lunokod.semenov.ai", OLDER = ["wss://hegemon.semenov.ai", "wss://tower.semenov.ai", "wss://hangar.semenov.ai"]
/** The relay's address in one form: a server and nothing more, encrypted, but for one on this very computer (tests). */
export function relayOf(s: string): string | null {
  let u: URL
  try { u = new URL(s) } catch { return null }
  if (u.pathname !== "/" || u.search || u.hash || u.username || u.password || !u.host) return null
  if (u.protocol !== "wss:" && !(u.protocol === "ws:" && ["127.0.0.1", "localhost"].includes(u.hostname))) return null
  const at = `${u.protocol}//${u.host}`
  return OLDER.includes(at) ? OURS : at
}
