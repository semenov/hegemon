import type { FileState } from "./files.ts"
import { type Kind, type Lang, spans } from "./syntax.ts"

// A file's text, or a change of one, ready to be drawn (CodeSheet.kt, `Diff` in TaskChanges.kt).

/** What stands at a line of a change; `gap`: what's between two pieces, `note`: a word of ours. */
export type DiffKind = "same" | "added" | "removed" | "gap" | "note"
export type Bit = [text: string, kind: Kind | ""]
export type Line = {
  text: string; bits: Bit[]; number?: number
  /** In a change, of a line that stayed: its number before. */
  was?: number
  /** Where the rest of a line that doesn't fit begins, in letters. */
  hang: number
  state?: FileState
  /** Lines were taken out before it, after it. */
  cutAbove?: boolean; cutBelow?: boolean
  diff?: DiffKind
}
export type LineMark = { from: number; lines?: number; state: FileState }

/** Longer than that it's of one color: some megabytes of a log, or minified code in a line of thousands of letters. */
const COLORED = 2_000_000, LONG = 10_000

/** The text's lines, each in its colors. */
function colored(text: string, l: Lang | undefined): Bit[][] {
  const rows = text.split("\n"), all = l && text.length <= COLORED ? spans(text, l) : []
  let from = 0, i = 0
  return rows.map(r => {
    const to = from + r.length, bits: Bit[] = []
    while (i < all.length && all[i].to <= from) i++
    if (r.length > LONG) bits.push([r, ""])
    else {
      let at = from
      for (let j = i; j < all.length && all[j].from < to; j++) {
        const a = Math.max(all[j].from, from), b = Math.min(all[j].to, to)
        if (a > at) bits.push([text.slice(at, a), ""])
        if (b > a) bits.push([text.slice(a, b), all[j].kind])
        at = Math.max(at, b)
      }
      if (at < to) bits.push([text.slice(at, to), ""])
    }
    from = to + 1
    return bits
  })
}
/** Two letters further than the line's own beginning; after tabs a whole one, so that they stay where they'd be. */
function hangOf(s: string): number {
  let n = 0, tabs = false
  for (const c of s) { if (c === " ") n++; else if (c === "\t") { n += 4 - n % 4; tabs = true } else break; if (n >= 16) break }
  return Math.min(n, 16) + (tabs ? 4 - n % 4 : 2)
}

export function sheetOf(text: string, l: Lang | undefined, marks: LineMark[] = []): Line[] {
  const at = new Map<number, FileState>(), cuts = new Set<number>(), whole = text.replace(/\r/g, "").replace(/\n$/, ""), rows = whole.split("\n")
  for (const m of marks) if (m.state === "deleted") cuts.add(m.from); else for (let n = m.from; n < m.from + Math.max(1, m.lines ?? 1) && n <= rows.length; n++) at.set(n, m.state)
  return colored(whole, l).map((bits, i) => ({ text: rows[i], bits, number: i + 1, hang: hangOf(rows[i]), state: at.get(i + 1), cutAbove: i === 0 && cuts.has(0), cutBelow: cuts.has(i + 1) }))
}

/** Of git's lines: "@@", " ", "+", "-", and "=" between two pieces with others' work between, where `later` is said. */
export function diffOf(raw: string, l: Lang | undefined, later: string): Line[] {
  const out: Line[] = [], lang = raw.length <= COLORED ? l : undefined
  // One hunk's two sides are each colored as a text of its own: a string or a comment taken out doesn't color what's there now
  let old: Line[] = [], now: Line[] = [], a = 0, b = 0
  const color = (side: Line[], only?: DiffKind) => { if (lang && side.length) colored(side.map(x => x.text).join("\n"), lang).forEach((bits, i) => { if (!only || side[i].diff === only) side[i].bits = bits }) }
  const close = () => { color(old, "removed"); color(now); old = []; now = [] }
  const put = (text: string, diff: DiffKind, number?: number, was?: number) => {
    const x: Line = { text, bits: text ? [[text, ""]] : [], diff, number, was, hang: hangOf(text) }
    out.push(x)
    if (diff === "same" || diff === "removed") old.push(x)
    if (diff === "same" || diff === "added") now.push(x)
  }
  for (const r of raw.replace(/\r/g, "").replace(/\n$/, "").split("\n")) switch (r[0]) {
    case "@": {
      close()
      const h = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@(.*)$/.exec(r)
      if (h) { a = +h[1]; b = +h[2]; if (Math.max(a, b) > 1) put(h[3].trim(), "gap") } // above the first line nothing was left out
      break
    }
    case "=": close(); put(later, "note"); break
    case "+": put(r.slice(1), "added", b++); break
    case "-": put(r.slice(1), "removed", a++); break
    case "\\": break // no line end at the file's end
    default: put(r.slice(1), "same", b++, a++)
  }
  close()
  return out
}

/** Two columns: what was taken out stands beside what came in its place. A line alone (`gap`, `note`) goes over both. */
export type Pair = { all: Line } | { old?: Line; now?: Line }
export function pairsOf(lines: Line[]): Pair[] {
  const out: Pair[] = []
  let gone: Line[] = [], came: Line[] = []
  const flush = () => { for (let i = 0; i < Math.max(gone.length, came.length); i++) out.push({ old: gone[i], now: came[i] }); gone = []; came = [] }
  for (const l of lines) {
    if (l.diff === "removed") { if (came.length) flush(); gone.push(l) }
    else if (l.diff === "added") came.push(l)
    else { flush(); out.push(l.diff === "same" ? { old: { ...l, number: l.was }, now: l } : { all: l }) }
  }
  flush()
  return out
}

/** The lines between two rows, of one column where one is picked. One that stayed is the line it is now, whichever side it's picked on. */
export function linesOf(rows: (Line | Pair)[], from: number, to: number, side?: "old" | "now"): Line[] {
  return rows.slice(from, to + 1).flatMap(x => {
    if ("text" in x) return [x]
    if ("all" in x) return [x.all]
    if (x.old?.diff === "same") return x.now ? [x.now] : []
    return [side !== "now" && x.old, side !== "old" && x.now].filter(l => !!l)
  })
}

/** Where a line of the old text is in the new one: what's before and after the change stays itself. */
export function movedTo(line: number, a: string[], b: string[]): number {
  const most = Math.min(a.length, b.length)
  let head = 0, tail = 0
  while (head < most && a[head] === b[head]) head++
  if (line < head) return line
  while (tail < most - head && a[a.length - 1 - tail] === b[b.length - 1 - tail]) tail++
  return Math.max(0, Math.min(line >= a.length - tail ? line + b.length - a.length : line, b.length - 1))
}
