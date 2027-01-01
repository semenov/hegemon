/** The newest letters come up softly, over this many. */
const EDGE = 4

/**
 * Types a text out evenly while newer versions of it keep coming (Typing.kt, Typing in DictationPanel.swift): a bunch takes about the time until the next one, so the letters never stop and never burst.
 * What has been seen is never dimmed again: the last letters of the version before go on coming up where they were, while the new ones start from nothing. Times in seconds.
 */
export class Typing {
  private text: string
  private from: number
  /** Of the version before: where it ends in this one, and how far it had come by `start`. */
  private oldCount: number
  private oldFrom: number
  private start = 0
  private rate = 1
  private bunch = 0.35
  constructor(text: string) { this.text = text; this.oldCount = text.length; this.from = this.oldFrom = text.length + EDGE }

  private typed(now: number) { return Math.min(this.text.length + EDGE, this.from + Math.max(0, now - this.start) * this.rate) }
  runs(now: number) { return this.typed(now) < this.text.length + EDGE }

  /** A new version: what was typed stays typed (corrected in place), the rest follows. */
  take(text: string, now: number, instantly = false) {
    const gap = now - this.start
    if (gap < 1.5) this.bunch = Math.min(0.7, Math.max(0.3, this.bunch * 0.7 + gap * 0.3)) // longer: a pause
    const was = this.typed(now), { same, end } = kept(this.text, text), done = was <= same ? was : Math.max(same, was + end - this.text.length), all = text.length + EDGE
    this.oldFrom = done; this.oldCount = end; this.text = text
    this.from = instantly ? all : Math.min(done, end)
    this.start = now; this.rate = Math.max(24, (all - this.from) / this.bunch)
  }

  /** How much of a letter is seen, 0 to 1. */
  seen(i: number, now: number): number {
    if (i >= this.text.length) return 0
    const n = this.typed(now)
    return Math.min(1, Math.max(0, ((i < this.oldCount ? Math.max(n, this.oldFrom + n - this.from) : n) - i) / EDGE))
  }
  /** All the letters before this one are there. */
  solid(now: number): number { let i = Math.min(this.text.length, Math.ceil(Math.max(this.typed(now), this.oldFrom))); while (i > 0 && this.seen(i - 1, now) < 1) i--; return i }
}

/** How much of the old text is there unchanged, and where in the new one it ends: a word heard otherwise doesn't make those after it new ones. */
export function kept(old: string, text: string): { same: number; end: number } {
  let same = 0
  while (same < old.length && old[same] === text[same]) same++
  if (same === old.length) return { same, end: same }
  const begin = old.slice(0, same).search(/\S*$/), words = (s: string) => [...s.slice(begin).matchAll(/\S+/g)].map(m => ({ word: m[0], at: begin + m.index })).slice(0, 200)
  const a = words(old), b = words(text)
  // So many of the new words stand for the old ones that the fewest have to be changed, added or dropped
  let row = b.map((_, j) => j + 1); row.unshift(0)
  a.forEach((w, i) => { const next = [i + 1]; b.forEach((v, j) => next.push(Math.min(row[j] + (w.word === v.word ? 0 : 1), row[j + 1] + 1, next[j] + 1))); row = next })
  let n = 0
  row.forEach((x, j) => { if (x < row[n] || x === row[n] && Math.abs(j - a.length) < Math.abs(n - a.length)) n = j })
  const last = b[n - 1], was = a.at(-1)
  if (!last || !was) return { same, end: Math.min(text.length, Math.max(same, begin)) }
  return { same, end: last.at + (last.word.startsWith(was.word) ? was.word : last.word).length }
}
