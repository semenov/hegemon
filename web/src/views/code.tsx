import { type ClipboardEvent, memo, type MouseEvent, useEffect, useLayoutEffect, useMemo, useRef } from "react"
import { type Bit, type Line, linesOf, movedTo, type Pair, pairsOf, sheetOf } from "../model/sheet.ts"
import { linesQuote } from "../model/quote.ts"
import type { Lang } from "../model/syntax.ts"

/** Code in its colors, with nothing beside it: in an answer. */
export const Colored = memo(function Colored({ text, lang }: { text: string; lang?: Lang }) {
  const rows = useMemo(() => lang && sheetOf(text, lang), [text, lang])
  return rows ? rows.map((r, i) => <Bits key={i} of={i < rows.length - 1 ? [...r.bits, ["\n", ""]] : r.bits} />) : text
})
const Bits = ({ of }: { of: Bit[] }) => of.map(([s, k], i) => k ? <span key={i} className={"s-" + k}>{s}</span> : s)

/** One line. Its number and sign are drawn beside the text (`::before`, `::after`), so that what's selected and copied is code. `n`: which it is in the sheet. */
const Row = memo(function Row({ l, n, side }: { l?: Line; n: number; side?: "old" | "now" }) {
  if (!l) return <div className={"l none " + side} />
  const is = "l" + (side ? " " + side : "") + (l.diff ? " " + l.diff : "") + (l.state ? " git-" + l.state : "") + (l.cutAbove ? " cut-above" : "") + (l.cutBelow ? " cut-below" : "")
  return <div className={is} data-i={n} data-n={l.number} style={{ "--hang": l.hang + "ch" } as object}>{l.text ? <Bits of={l.bits} /> : <br />}</div>
})
const Rows = memo(function Rows({ all, from }: { all: (Line | Pair)[]; from: number }) {
  return <div className="lines" style={{ containIntrinsicSize: `auto ${all.length * 20}px` }}>{all.map((x, i) => "text" in x ? <Row key={i} l={x} n={from + i} />
    : "all" in x ? <Row key={i} l={x.all} n={from + i} /> : <div key={i} className="pair"><Row l={x.old} n={from + i} side="old" /><Row l={x.now} n={from + i} side="now" /></div>)}</div>
})
const PIECE = 60
const textOf = (x: Line | Pair) => "text" in x ? x.text : "all" in x ? x.all.text : (x.now ?? x.old)?.text ?? ""

const pickOf = (sheet: HTMLElement) => sheet.dataset.pick as "old" | "now" | undefined
/** The lines of a sheet that a selection goes over, in the picked column. */
const touched = (sheet: HTMLElement, r: Range) => [...sheet.querySelectorAll<HTMLElement>(sheet.dataset.pick ? `.l.${sheet.dataset.pick}[data-i]` : ".l[data-i]:not(.gap, .note)")].filter(l => r.intersectsNode(l))
/** What of a line is selected. */
function partOf(l: HTMLElement, r: Range): string {
  const part = document.createRange()
  part.selectNodeContents(l)
  if (l.contains(r.startContainer)) part.setStart(r.startContainer, r.startOffset)
  if (l.contains(r.endContainer)) part.setEnd(r.endContainer, r.endOffset)
  return part.toString()
}

const shownBy = new WeakMap<Element, { rows: (Line | Pair)[]; quote(all: Line[]): string | undefined }>()
/** For "Write about it": whole lines, though only a part of one is selected; and where they are on the screen. Undefined: it isn't such a sheet. */
export function pickedLines(sheet: HTMLElement, r: Range): { quote?: string; at: HTMLElement[] } | undefined {
  const by = shownBy.get(sheet)
  if (!by) return
  const at = touched(sheet, r)
  // A selection that only comes up to a line hasn't got it
  if (at.length > 1 && !partOf(at.at(-1)!, r)) at.pop()
  if (at.length > 1 && at[0].textContent && !partOf(at[0], r)) at.shift()
  return { at, quote: at.length ? by.quote(linesOf(by.rows, +at[0].dataset.i!, +at.at(-1)!.dataset.i!, pickOf(sheet))) : undefined }
}

/**
 * A file's text, or a change of one; `two`: before and after beside each other. All the lines are in the page, so that the browser's own search and
 * selection go over all of them, but only those near the screen are laid out (`content-visibility`). `more`: the next part, as the end comes near.
 * `write`: the box that lines picked here go to, and the file they're of.
 */
export function CodeView({ lines, two, more, write }: { lines: Line[]; two?: boolean; more?: () => void; write?: { box: string; path: string } }) {
  const ref = useRef<HTMLDivElement>(null), end = useRef<HTMLDivElement>(null), rows = useMemo<(Line | Pair)[]>(() => two ? pairsOf(lines) : lines, [lines, two])
  const digits = useMemo(() => String(lines.reduce((n, l) => Math.max(n, l.number ?? 0), lines[0]?.diff ? 99 : 999)).length, [lines]), top = useRef(0), shown = useRef(rows)

  // The place that's read stays when the file has changed under it
  useLayoutEffect(() => {
    const was = shown.current, box = ref.current!
    shown.current = rows
    if (was === rows || !top.current) return
    const to = movedTo(top.current, was.map(textOf), rows.map(textOf))
    if (to !== top.current) box.querySelector(`[data-i="${to}"]`)?.scrollIntoView({ block: "start" })
  }, [rows])
  useEffect(() => {
    const box = ref.current!
    let asked = 0
    const see = () => { asked ||= requestAnimationFrame(() => {
      asked = 0
      const r = box.getBoundingClientRect(), at = document.elementFromPoint(r.left + r.width / 4, r.top + 3)?.closest<HTMLElement>("[data-i]")
      if (box.scrollTop < 5) top.current = 0; else if (at) top.current = +at.dataset.i!
    }) }
    box.addEventListener("scroll", see, { passive: true })
    return () => { box.removeEventListener("scroll", see); cancelAnimationFrame(asked) }
  }, [])
  const ask = useRef(more)
  ask.current = more
  useEffect(() => {
    if (!more) return
    const o = new IntersectionObserver(all => { if (all.some(x => x.isIntersecting)) ask.current?.() }, { root: ref.current, rootMargin: "2500px" })
    o.observe(end.current!)
    return () => o.disconnect()
  }, [rows, !more]) // eslint-disable-line

  useLayoutEffect(() => {
    const box = ref.current!
    if (write) shownBy.set(box, { rows, quote: all => linesQuote(write.path, all) }); else shownBy.delete(box)
  }, [rows, write?.path, !write])

  // Of two columns one is selected: the one it began in
  const begin = (e: MouseEvent) => {
    const side = (e.target as Element).closest?.(".pair > .l")
    if (side) ref.current!.dataset.pick = side.classList.contains("old") ? "old" : "now"; else delete ref.current!.dataset.pick
  }
  const copy = (e: ClipboardEvent) => {
    const s = getSelection(), r = s?.rangeCount ? s.getRangeAt(0) : undefined
    if (!r || r.collapsed) return
    const all = touched(ref.current!, r)
    if (!all.length) return
    e.preventDefault()
    e.clipboardData.setData("text/plain", all.map((l, i) => i > 0 && i < all.length - 1 ? l.textContent : partOf(l, r)).join("\n"))
  }
  const pieces: (Line | Pair)[][] = useMemo(() => Array.from({ length: Math.ceil(rows.length / PIECE) }, (_, i) => rows.slice(i * PIECE, (i + 1) * PIECE)), [rows])
  return <div ref={ref} className={"sheet" + (lines[0]?.diff ? " change" : "") + (two ? " two" : "")} tabIndex={0} data-reply={write?.box} style={{ "--digits": digits } as object} onMouseDown={begin} onCopy={copy}>
    {pieces.map((p, i) => <Rows key={i} all={p} from={i * PIECE} />)}<div ref={end} />
  </div>
}
