/** What's dictated: 16 kHz, mono, 16-bit little-endian. Bytes a second. */
export const RATE = 16_000, BYTES = 2 * RATE

/** What was said and isn't text yet, in the pieces it came in. */
export class Sound {
  private pieces: Uint8Array[] = []
  size = 0
  add(b: Uint8Array) { if (b.length) { this.pieces.push(b); this.size += b.length } }
  part(from: number, to: number): Uint8Array {
    const out = new Uint8Array(to - from)
    let at = 0
    for (const p of this.pieces) {
      const a = Math.max(from, at), b = Math.min(to, at + p.length)
      if (a < b) out.set(p.subarray(a - at, b - at), a - from)
      if ((at += p.length) >= to) break
    }
    return out
  }
  /** Its beginning isn't needed any more. */
  drop(n: number) { const rest = this.part(n, this.size); this.pieces = []; this.size = 0; this.add(rest) }
}

const MINUTE = 60 * BYTES, PIECE = BYTES * 3 / 10
/**
 * A long dictation is heard in parts (DictationParts.swift): the computer takes an hour of sound at most (backend/hearing.go, hearMost). After `most` bytes a part
 * ends at the first pause, or `slack` later in any case; its text stays, its sound goes, and the next one begins.
 */
export class Parts {
  private text = ""
  /** Where the part now going ends; undefined: not yet. */
  cut: number | undefined
  private looked = 0
  private readonly most: number
  private readonly slack: number
  constructor(most = 50 * MINUTE, slack = 5 * MINUTE) { this.most = most; this.slack = slack }

  /** `all` is the sound of this part and what has been said since; `handed`: so much of it is heard already, so it can't end before that. */
  look(all: Sound, handed: number) {
    if (this.cut !== undefined || all.size < this.most + PIECE) return
    this.looked = Math.max(this.looked, this.most)
    for (; this.looked + PIECE <= Math.min(all.size, this.most + this.slack); this.looked += PIECE)
      if (quiet(all.part(this.looked, this.looked + PIECE))) { this.cut = Math.max(this.looked + PIECE / 2, handed); return }
    if (all.size >= this.most + this.slack) this.cut = Math.max(this.most + this.slack, handed)
  }
  next(heard: string, all: Sound) { this.text = this.with(heard); all.drop(this.cut ?? 0); this.cut = undefined; this.looked = 0 }
  with(heard: string) { return [this.text, heard].filter(Boolean).join(" ") }
}
const samples = (b: Uint8Array) => new Int16Array(b.buffer, b.byteOffset, b.length >> 1)
function quiet(b: Uint8Array) { let sum = 0; const s = samples(b); for (const x of s) sum += Math.abs(x); return sum / s.length < 200 }

/** How loud it is, 0 to 1. */
export function loud(b: Uint8Array) { let peak = 0; for (const x of samples(b)) peak = Math.max(peak, Math.abs(x)); return Math.min(1, peak / 12_000) }

/** The microphone's rate made 16 kHz. Our own, the same in every browser: not all let sound of one rate into a context of another. Above 8 kHz it's cut off, or it would come back as noise. */
export class Resampler {
  private readonly step: number
  private readonly half: number
  private readonly table: Float32Array | undefined
  private left: Float32Array
  /** Where the next one is to be taken, in `left`. */
  private at: number
  constructor(rate: number) {
    this.step = rate / RATE
    const wide = Math.max(1, this.step), cutoff = 0.94 / wide
    this.half = Math.ceil(24 * wide)
    this.left = new Float32Array(this.half) // silence before the beginning
    this.at = this.half
    if (this.step === 1) return
    this.table = new Float32Array(this.half * FINE + 2)
    for (let i = 0; i < this.half * FINE; i++) {
      const x = i / FINE, y = Math.PI * x * cutoff, w = x / this.half
      this.table[i] = cutoff * (i ? Math.sin(y) / y : 1) * (0.42 + 0.5 * Math.cos(Math.PI * w) + 0.08 * Math.cos(2 * Math.PI * w))
    }
  }
  take(sound: Float32Array): Uint8Array {
    if (!this.table) return pcm(sound, sound.length)
    const all = new Float32Array(this.left.length + sound.length)
    all.set(this.left); all.set(sound, this.left.length)
    const out = new Float32Array(Math.ceil(all.length / this.step) + 1)
    let n = 0, at = this.at
    for (; at + this.half < all.length; at += this.step) {
      let sum = 0
      for (let i = Math.ceil(at - this.half + 1e-9); i < at + this.half; i++) sum += all[i] * this.table[Math.round(Math.abs(i - at) * FINE)]
      out[n++] = sum
    }
    const from = Math.max(0, Math.floor(at) - this.half)
    this.left = all.slice(from); this.at = at - from
    return pcm(out, n)
  }
}
const FINE = 256
function pcm(s: Float32Array, n: number): Uint8Array {
  const out = new Int16Array(n)
  for (let i = 0; i < n; i++) out[i] = Math.max(-1, Math.min(1, s[i])) * 32767
  return new Uint8Array(out.buffer)
}
