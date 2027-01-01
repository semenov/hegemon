// A picture over the page, moved by fingers: where it is and where it goes, without a screen. As ImageViewer.swift, and what the system does there by itself.

export type Size = { w: number; h: number }
/** How much larger than fitted, and how far its middle is from the room's. */
export type View = { s: number; x: number; y: number }
type At = { x: number; y: number }

export const FITTED: View = { s: 1, x: 0, y: 0 }, LARGEST = 5
const TWICE = 3

/** As large as the room holds, a small one too. */
export const fit = (p: Size, room: Size): Size => { const k = Math.min(room.w / p.w, room.h / p.h); return { w: p.w * k, h: p.h * k } }
/** How far it can be moved aside till its edge is at the room's. */
export const reach = (s: number, p: Size, room: Size): At => ({ x: Math.max(0, (p.w * s - room.w) / 2), y: Math.max(0, (p.h * s - room.h) / 2) })
const within = (v: number, most: number) => Math.min(most, Math.max(-most, v)) + 0
/** Pulled past its edge it follows less and less, as lists do. */
export const rubber = (by: number, room: number) => Math.sign(by) * (1 - 1 / (Math.abs(by) * .55 / room + 1)) * room
const soft = (v: number, most: number, room: number) => { const in_ = within(v, most); return in_ + rubber(v - in_, room) }

/** Scaled so that what's at `p` (from the room's middle) stays there. */
export const about = (v: View, p: At, s: number): View => ({ s, x: p.x - (p.x - v.x) * s / v.s, y: p.y - (p.y - v.y) * s / v.s })
/** Where it comes to rest. */
export function rest(v: View, p: Size, room: Size): View {
  const s = Math.min(LARGEST, Math.max(1, v.s)), m = reach(s, p, room)
  return { s, x: within(v.x, m.x), y: within(v.y, m.y) }
}
export const dragged = (v: View, dx: number, dy: number, p: Size, room: Size): View => { const m = reach(v.s, p, room); return { s: v.s, x: soft(v.x + dx, m.x, room.w), y: soft(v.y + dy, m.y, room.h) } }
/** Two fingers, `k` times as far apart as they were: past the largest and the smallest it gives way less. */
export const pinched = (v: View, k: number, from: At, to: At): View => {
  const s = v.s * k, in_ = s > LARGEST ? LARGEST * (s / LARGEST) ** .3 : s < 1 ? s ** .5 : s, w = about(v, from, in_)
  return { s: in_, x: w.x + to.x - from.x, y: w.y + to.y - from.y }
}
/** Two taps: three times larger with that place in the middle, or fitted again. */
export const twice = (v: View, p: At, size: Size, room: Size): View => v.s > 1.01 ? FITTED : rest({ s: TWICE, x: -(p.x - v.x) / v.s * TWICE, y: -(p.y - v.y) / v.s * TWICE }, size, room)
/** Pulled down it grows smaller under the finger, up only a little. `p`: where the finger took it. */
export function pulled(p: At, dx: number, dy: number, room: Size): View {
  if (dy < 0) return { s: 1 + Math.max(dy, -400) / 2000, x: 0, y: dy }
  const v = about(FITTED, p, Math.max(.5, 1 - dy / room.h * .7))
  return { s: v.s, x: v.x + dx, y: v.y + dy }
}
/** How much of the black is left. */
export const shade = (dy: number, room: Size) => 1 - Math.min(1, Math.abs(dy) / (room.h * .6)) * .85
/** Let go `y` from its place at `v` points a second: far or fast enough to close, and not on its way back. */
export const closes = (y: number, v: number) => { const far = Math.abs(y), fast = v * Math.sign(y); return fast > -200 && (far > 120 || far > 20 && fast > 700) }
/** Which one it is after that: `x` is how far they were drawn, `v` how fast. */
export const turned = (at: number, n: number, x: number, v: number, room: Size) => Math.min(n - 1, Math.max(0, at + (Math.abs(v) > 300 && v * x > 0 || Math.abs(x) > room.w / 2 && v * x > -300 * Math.abs(x) ? -Math.sign(x) : 0)))

/** The small one on the page that it grows out of: how the large one, `p`, lies over it, cut to what's seen there. */
export function over(p: Size, room: Size, to: { left: number; top: number; width: number; height: number }, round: number, look: { whole: boolean; top: boolean }): { view: View; cut: string } {
  const k = look.whole ? Math.min(to.width / p.w, to.height / p.h) : Math.max(to.width / p.w, to.height / p.h)
  const x = Math.max(0, (p.w - to.width / k) / 2), y = Math.max(0, p.h - to.height / k), top = look.top ? 0 : y / 2
  return { view: { s: k, x: to.left + to.width / 2 - room.w / 2, y: to.top + to.height / 2 - room.h / 2 + ((y - top) - top) / 2 * k }, cut: cutBy(top, x, y - top, x, round / k) }
}
const n = (v: number) => +v.toFixed(2)
export const cutBy = (t: number, r: number, b: number, l: number, round: number) => `inset(${n(t)}px ${n(r)}px ${n(b)}px ${n(l)}px round ${n(round)}px)`
