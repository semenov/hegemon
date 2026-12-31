import { chacha20poly1305 } from "@noble/ciphers/chacha.js"
import { base64 } from "./key.ts"
import { CallError, type Link } from "./link.ts"

// Files to the computer and from it (docs/protocol.md, Files): beside the messages, each sealed with a key of its own that goes in them. On this very
// computer the seal hides nothing that the messages don't show anyway; it's there because the way is the same as every app's, through the relay too.
// The cipher is a library's, small and audited: browsers have none of this kind.

const NONCE = 12

export function seal(plain: Uint8Array): { key: string; sealed: Uint8Array } {
  const key = crypto.getRandomValues(new Uint8Array(32)), nonce = crypto.getRandomValues(new Uint8Array(NONCE))
  const inside = chacha20poly1305(key, nonce).encrypt(plain), sealed = new Uint8Array(NONCE + inside.length)
  sealed.set(nonce); sealed.set(inside, NONCE)
  return { key: base64(key), sealed }
}
/** Throws if it isn't whole. */
export function unseal(sealed: Uint8Array, key: string): Uint8Array {
  return chacha20poly1305(bytesOf(key), sealed.subarray(0, NONCE)).decrypt(sealed.subarray(NONCE))
}
export const bytesOf = (b64: string) => Uint8Array.from(atob(b64), c => c.charCodeAt(0))

/** As a message names it. */
export type Uploaded = { blob: string; key: string; name: string; size: number }

/** Throws a CallError; `lost`: it may go another time. */
export async function upload(link: Link, file: File): Promise<Uploaded> {
  const plain = new Uint8Array(await file.arrayBuffer())
  const to = await link.call("POST", "/api/uploads", { size: plain.length })
  const { key, sealed } = seal(plain)
  const r = await fetch(to.url, { method: "PUT", headers: { Authorization: "Bearer " + to.token }, body: sealed as BodyInit }).catch(() => undefined)
  if (!r?.ok) throw new CallError(0, "the file didn't get there")
  return { blob: to.id, key, name: file.name, size: plain.length }
}

export async function download(link: Link, path: string): Promise<{ name: string; bytes: Uint8Array }> {
  const from = await link.call("GET", path, undefined, { timeout: 5 * 60_000 })
  const r = await fetch(from.url, { headers: { Authorization: "Bearer " + from.token }, cache: "no-store" }).catch(() => undefined)
  if (!r?.ok) throw new CallError(0, "the file didn't come")
  const sealed = new Uint8Array(await r.arrayBuffer())
  fetch(from.url, { method: "DELETE", headers: { Authorization: "Bearer " + from.del_token } }).catch(() => {}) // else it goes by itself in half an hour
  return { name: from.name, bytes: unseal(sealed, from.key) }
}
