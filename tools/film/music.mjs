// The film's music, reckoned here and nobody's: node music.mjs <out.wav> '<[{at, level}]>' <seconds> (docs/film.md).
// level: 0 quiet, 1 calm (pad and plucks), 2 full (bass and drums too). After a quiet the beat begins anew at that very moment, with a boom.
import { writeFileSync } from 'node:fs'
const [out, list, seconds] = process.argv.slice(2), parts = JSON.parse(list), S = 48000, N = Math.ceil(+seconds * S)
const L = new Float32Array(N), R = new Float32Array(N), beat = 60 / 104, bar = beat * 4, hz = n => 440 * 2 ** ((n - 69) / 12)
const chords = [[57, 60, 64, 71], [53, 57, 60, 67], [48, 55, 60, 64], [55, 59, 62, 69]] // Am9 F9 C G9
let seed = 7; const noise = () => (seed = (seed * 16807) % 2147483647) / 1073741823.5 - 1
const levelAt = t => { let l = 0; for (const p of parts) if (p.at <= t + 1e-3) l = p.level; return l }
/** How loud a layer is there: over in 0.5 s when a part changes. */
const smooth = from => { const g = new Float32Array(N); let x = 0; for (let i = 0; i < N; i++) { const to = i % 480 ? g.to : (g.to = levelAt(i / S) >= from ? 1 : 0); x += (to - x) / (S * (to ? .05 : .3)); g[i] = x } return g }
const calm = smooth(1), full = smooth(2)
const put = (i, l, r) => { if (i >= 0 && i < N) { L[i] += l; R[i] += r } }

function pad(t, notes) {
  const a = Math.round(t * S), n = Math.round((bar + .6) * S)
  notes.forEach((note, k) => {
    let low = 0, low2 = 0; const f = hz(note), ph = [.1 * k, .37, .71]
    for (let i = 0; i < n; i++) {
      const env = Math.min(1, i / (S * .5)) * Math.min(1, (n - i) / (S * .6))
      let s = 0; [-.004, 0, .0045].forEach((d, j) => { ph[j] += f * (1 + d) / S; s += (ph[j] % 1) * 2 - 1 })
      low += (s - low) * .035; low2 += (low - low2) * .035
      const v = low2 * env * .05 * (calm[a + i] || 0), w = .3 + .13 * k; put(a + i, v * (1 - w) * 1.4, v * w * 1.4)
    }
  })
}
function pluck(t, note, side) {
  const a = Math.round(t * S), f = hz(note)
  for (const [late, loud, w] of [[0, 1, side], [beat * .75, .42, 1 - side], [beat * 1.5, .2, side]]) for (let i = 0; i < S * .4; i++) {
    const x = i / S, j = a + i + Math.round(late * S), v = (Math.sin(6.2832 * f * x) + .35 * Math.sin(12.566 * f * x) * Math.exp(-x * 18)) * Math.exp(-x * 9) * Math.min(1, x * 400) * .05 * loud * (calm[j] || 0)
    put(j, v * (1 - w), v * w)
  }
}
function bass(t, note) {
  const a = Math.round(t * S), f = hz(note); let low = 0
  for (let i = 0; i < S * beat * .48; i++) {
    const x = i / S, s = ((f * x) % 1) * 2 - 1; low += (s - low) * (.03 + .09 * Math.exp(-x * 16))
    const v = low * Math.min(1, x * 300) * Math.min(1, (beat * .48 - x) * 60) * .17 * (full[a + i] || 0); put(a + i, v, v)
  }
}
function kick(t, loud = .34, gate = full) {
  const a = Math.round(t * S), long = gate ? .28 : 1.8; let ph = 0
  for (let i = 0; i < S * long; i++) { const x = i / S; ph += (44 + 110 * Math.exp(-x * 34)) / S; const v = Math.sin(6.2832 * ph) * Math.exp(-x * (gate ? 11 : 2.6)) * loud * (gate ? gate[a + i] || 0 : 1); put(a + i, v, v) }
}
function hiss(t, long, fall, loud, high) {
  const a = Math.round(t * S); let low = 0
  for (let i = 0; i < S * long; i++) { const n = noise(); low += (n - low) * high; const v = (n - low) * Math.exp(-i / S * fall) * loud * (full[a + i] || 0); put(a + i, v * .9, v) }
}
const begins = parts.filter((p, i) => p.level && !(i && parts[i - 1].level)).map(p => p.at)
begins.forEach((from, k) => {
  const to = Math.min(+seconds, begins[k + 1] ?? Infinity)
  if (k) kick(from, .5, null)
  for (let b = 0, t = from; t < to; b++, t += bar) {
    if (!levelAt(t) && !levelAt(t + bar)) continue
    const c = chords[b % 4]; pad(t, c)
    const run = [0, 2, 1, 3, 2, 1, 3, 2]
    for (let i = 0; i < 8; i++) { pluck(t + i * beat / 2, c[run[(i + b) % 8]] + 12 + (i % 5 == 4 ? 12 : 0), i % 2 ? .75 : .25); bass(t + i * beat / 2, c[0] - 24 + (i == 7 ? 12 : 0)) }
    for (let i = 0; i < 4; i++) { kick(t + i * beat); hiss(t + (i + .5) * beat, .06, 60, .07, .75); if (i % 2) hiss(t + i * beat, .2, 22, .11, .3) }
  }
})
const end = +seconds, wav = Buffer.alloc(44 + N * 4)
wav.write('RIFF', 0); wav.writeUInt32LE(36 + N * 4, 4); wav.write('WAVEfmt ', 8); wav.writeUInt32LE(16, 16); wav.writeUInt16LE(1, 20); wav.writeUInt16LE(2, 22)
wav.writeUInt32LE(S, 24); wav.writeUInt32LE(S * 4, 28); wav.writeUInt16LE(4, 32); wav.writeUInt16LE(16, 34); wav.write('data', 36); wav.writeUInt32LE(N * 4, 40)
for (let i = 0; i < N; i++) { const g = Math.min(1, (end - i / S) / 2) * 32767; wav.writeInt16LE(Math.round(Math.tanh(L[i]) * g), 44 + i * 4); wav.writeInt16LE(Math.round(Math.tanh(R[i]) * g), 46 + i * 4) }
writeFileSync(out, wav)
