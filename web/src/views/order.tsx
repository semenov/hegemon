import { type KeyboardEvent, type PointerEvent, type ReactNode, useRef } from "react"
import { flushSync } from "react-dom"
import { tr } from "../model/language.ts"
import { Icon } from "./icons.tsx"

// Rows that are put in another order by their grip, as a list's own move in the app (TaskList.swift): the pulled one goes with the finger, the others make room.

type Pull = { y: number; scrolled: number; from: number; to: number; tops: number[]; step: number; frame: number; at: number; end: number }

/** One row among those of `box`; `go`: to this place of them. The grip is beside what's pressed, not in it. */
export function Movable({ id, at, of, go, children }: { id: string; at: number; of: number; go(to: number): void; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null), pull = useRef<Pull | undefined>(undefined)
  const rows = () => [...ref.current!.parentElement!.querySelectorAll<HTMLElement>(":scope > .movable")], page = () => ref.current!.closest<HTMLElement>(".page")
  const clear = () => { for (const r of rows()) { r.style.transform = ""; r.classList.remove("moves", "pulled") } }
  /** How far the finger has gone in the list, with what was scrolled; the row itself stays within its section. */
  const way = (p: Pull) => p.at - p.y + (page()?.scrollTop ?? 0) - p.scrolled
  const draw = () => {
    const p = pull.current!, all = rows(), far = way(p), by = Math.max(p.tops[0] - p.tops[p.from] - 12, Math.min(p.end + 12, far)), mine = p.tops[p.from] + by
    // Its place: past each whose middle it has crossed
    p.to = all.reduce((n, r, i) => i < p.from ? mine < p.tops[i] + r.offsetHeight / 2 ? Math.min(n, i) : n : i > p.from && mine + p.step > p.tops[i] + r.offsetHeight / 2 ? Math.max(n, i) : n, p.from)
    all.forEach((r, i) => { r.style.transform = i === p.from ? `translateY(${by}px)` : i > p.from && i <= p.to ? `translateY(${-p.step}px)` : i < p.from && i >= p.to ? `translateY(${p.step}px)` : "" })
  }
  /** At the page's edge it goes on by itself, till the section's end. */
  const roll = () => {
    const p = pull.current, s = page()
    if (!p) return
    if (s) { const r = s.getBoundingClientRect(), up = r.top + 60 - p.at, down = p.at - r.bottom + 60, far = way(p), by = up > 0 && far > p.tops[0] - p.tops[p.from] ? -up : down > 0 && far < p.end ? down : 0; if (by) { s.scrollTop += Math.max(-14, Math.min(14, by / 4)); draw() } }
    p.frame = requestAnimationFrame(roll)
  }
  const down = (e: PointerEvent<HTMLButtonElement>) => {
    if (e.button || !e.isPrimary || pull.current) return
    e.preventDefault(); e.currentTarget.setPointerCapture(e.pointerId)
    const all = rows(), from = all.indexOf(ref.current!), tops = all.map(r => r.getBoundingClientRect().top), next = from + 1 < all.length ? tops[from + 1] - tops[from] : tops[from] - tops[from - 1]
    const gap = from + 1 < all.length ? next - ref.current!.offsetHeight : next - all[from - 1].offsetHeight
    pull.current = { y: e.clientY, at: e.clientY, scrolled: page()?.scrollTop ?? 0, from, to: from, tops, step: ref.current!.offsetHeight + gap, frame: 0, end: tops[all.length - 1] + all[all.length - 1].offsetHeight - ref.current!.offsetHeight - tops[from] }
    for (const r of all) r.classList.add("moves")
    ref.current!.classList.add("pulled"); roll()
  }
  const over = (put: boolean) => {
    const p = pull.current
    if (!p) return
    cancelAnimationFrame(p.frame)
    const was = ref.current!.getBoundingClientRect().top
    pull.current = undefined; clear()
    if (put && p.to !== p.from) flushSync(() => go(p.to))
    const by = was - ref.current!.getBoundingClientRect().top
    if (by && !matchMedia("(prefers-reduced-motion: reduce)").matches) ref.current!.animate([{ transform: `translateY(${by}px)` }, { transform: "none" }], { duration: 180, easing: "ease-out" })
  }
  const key = (e: KeyboardEvent<HTMLButtonElement>) => {
    const to = e.key === "ArrowUp" ? at - 1 : e.key === "ArrowDown" ? at + 1 : -1, grip = e.currentTarget
    if (to < 0 || to >= of) return
    e.preventDefault(); flushSync(() => go(to)); grip.focus(); ref.current!.scrollIntoView({ block: "nearest" })
  }
  return <div ref={ref} className="movable" data-move={id}>{children}
    <button className="grip" aria-label={tr("Move", "Переместить")} title={tr("Move", "Переместить")} aria-keyshortcuts="ArrowUp ArrowDown" onPointerDown={down} onPointerMove={e => { if (pull.current) { pull.current.at = e.clientY; draw() } }} onPointerUp={() => over(true)} onPointerCancel={() => over(false)} onLostPointerCapture={() => over(false)} onContextMenu={e => e.preventDefault()} onKeyDown={key}><Icon of="grip" size={15} /></button></div>
}
