import { type Bytes, bytesOf, hkdf, hmac, join, sha256 } from "./seal.ts"

// The nine digits a computer shows, "481 052 937": which computer (the relay knows that part), and a secret of six that the relay must not be able
// to try through. CPace on P-256 by the x of points alone, as in backend/code.go and the apps; what comes of it is the link the QR code holds.
// WebCrypto multiplies points; only finding a point by its x is done here.

const P = 2n ** 256n - 2n ** 224n + 2n ** 192n + 2n ** 96n - 1n
const B = 0x5ac635d8aa3a93e7b3ebbd55769886bc651d06b0cc53b0f63bce3c3e27d2604bn
const CONTEXT = "hegemon-code-v1", CURVE = { name: "ECDH", namedCurve: "P-256" }

const numberOf = (b: Uint8Array) => b.reduce((n, x) => n << 8n | BigInt(x), 0n)
function bytes32(n: bigint): Bytes { const b = new Uint8Array(32); for (let i = 31; i >= 0; i--, n >>= 8n) b[i] = Number(n & 255n); return b }
function power(a: bigint, e: bigint): bigint { let r = 1n; for (; e > 0n; e >>= 1n, a = a * a % P) if (e & 1n) r = r * a % P; return r }

/** The point with this x and an even y; null if there's none. */
export function lift(x: Uint8Array): Bytes | null {
  const n = numberOf(x)
  if (x.length !== 32 || n >= P) return null
  const right = (n * n % P * n + (P - 3n) * n + B) % P
  let y = power(right, (P + 1n) / 4n)
  if (y * y % P !== right) return null
  if (y & 1n) y = P - y
  return join(Uint8Array.of(4), x, bytes32(y))
}
async function times(point: Bytes, own: CryptoKey): Promise<Bytes> {
  return new Uint8Array(await crypto.subtle.deriveBits({ name: "ECDH", public: await crypto.subtle.importKey("raw", point, CURVE, false, []) }, own, 256))
}

export class Digits {
  readonly room: string
  private readonly secret: string
  private constructor(room: string, secret: string) { this.room = room; this.secret = secret }

  /** Null unless it can be a code: the last six are the secret, at least three before them the room. */
  static of(typed: string): Digits | null {
    const all = typed.replace(/[\s-]/g, "")
    return /^[0-9]{9,12}$/.test(all) ? new Digits(all.slice(0, -6), all.slice(-6)) : null
  }

  /** The point both sides multiply: hashes with a counter until one is the x of a point. */
  private async point(computer: string): Promise<Bytes> {
    const seed = join(...[CONTEXT, this.secret, this.room, computer].map(s => { const b = bytesOf(s); return join(Uint8Array.of(b.length >> 8, b.length & 255), b) }))
    for (let i = 0; i < 256; i++) { const p = lift(await sha256(seed, Uint8Array.of(i))); if (p) return p }
    throw new Error("no point")
  }

  /** One exchange, the device's side. `own`: tests give theirs. */
  async begin(computer: string, own?: CryptoKey): Promise<{ share: Bytes; keys(theirs: Uint8Array): Promise<{ proof: Bytes; box: Bytes }> }> {
    const mine = own ?? (await crypto.subtle.generateKey(CURVE, false, ["deriveBits"]) as CryptoKeyPair).privateKey
    const share = await times(await this.point(computer), mine)
    return {
      share,
      keys: async theirs => {
        const point = lift(theirs)
        if (!point) throw new Error("not on the curve")
        const z = await times(point, mine), salt = await sha256(bytesOf(CONTEXT), share, theirs)
        return { proof: await hmac(await hkdf(z, salt, "proof"), bytesOf("device")), box: await hkdf(z, salt, "link") }
      },
    }
  }
}
