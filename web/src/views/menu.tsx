import { type PointerEvent, type ReactNode, type SyntheticEvent, useEffect, useLayoutEffect, useRef, useState } from "react"
import { tr } from "../model/language.ts"
import { Icon, type Sign } from "./icons.tsx"

// The app's menus (docs/web-parity.md): one that a button opens, and one that a long press on a row does.

export type Act = { name: string; of: Sign; go(): void; /** What's hard to take back. */ danger?: boolean; /** Another kind of things begins with it. */ apart?: boolean }

/** Glass: over the button that opened it, under a row, or over that where there's no room. `held`: what was pressed long, it stays bright while the page behind goes dark. */
function Menu({ acts, by, held, close }: { acts: Act[]; by: HTMLElement; held?: boolean; close(): void }) {
  const ref = useRef<HTMLDialogElement>(null), box = useRef<HTMLDivElement>(null)
  useLayoutEffect(() => {
    ref.current!.showModal()
    if (matchMedia("(pointer: coarse)").matches) ref.current!.focus()
    const r = by.getBoundingClientRect(), b = box.current!, w = b.offsetWidth, h = b.offsetHeight, under = r.bottom + 8 + h < innerHeight - 8
    b.style.left = `${Math.max(12, Math.min(held ? r.left + 16 : r.right - w, innerWidth - w - 12))}px`
    b.style.top = `${!held ? r.top : under ? r.bottom + 8 : Math.max(8, r.top - h - 8)}px`
    b.style.transformOrigin = `${held ? "left" : "right"} ${under || !held ? "top" : "bottom"}`
    if (!held) return
    // The row itself is under the window: a likeness of it lies over the dark
    const copy = by.cloneNode(true) as HTMLElement
    for (const a of ["href", "id", "aria-current"]) copy.removeAttribute(a)
    copy.classList.add("menu-row"); copy.inert = true
    Object.assign(copy.style, { left: r.left + "px", top: r.top + "px", width: r.width + "px", height: r.height + "px" })
    ref.current!.prepend(copy)
    return () => copy.remove()
  }, [by, held])
  return <dialog ref={ref} tabIndex={-1} className={"alert menu-over" + (held ? " held" : "")} aria-label={tr("More", "Ещё")} onCancel={e => { e.preventDefault(); close() }} onClick={e => { if (e.target === ref.current) close() }}>
    <div ref={box} className="menu" role="menu">{acts.map(a => <button key={a.name} role="menuitem" className={[a.danger && "danger", a.apart && "apart"].filter(Boolean).join(" ") || undefined} onClick={() => { close(); a.go() }}><Icon of={a.of} size={19} />{a.name}</button>)}</div>
  </dialog>
}

/** "⋯" of a head. */
export function MenuPress({ acts }: { /** Asked as it opens. */ acts(): Act[] }) {
  const [by, open] = useState<HTMLElement>()
  return <><button className="icon-press" aria-haspopup="menu" aria-expanded={!!by} aria-label={tr("More", "Ещё")} title={tr("More", "Ещё")} onClick={e => open(e.currentTarget)}><Icon of="dots" size={22} /></button>{by && <Menu acts={acts()} by={by} close={() => open(undefined)} />}</>
}

/** A long press by a finger on one of the rows inside (`data-hold`: what it's of) opens its menu, in place of Safari's own for a link; so does the other button of a mouse. */
export function Held({ acts, className, children, ...rest }: { acts(of: string): Act[]; className?: string; children: ReactNode; onKeyDown?: React.KeyboardEventHandler<HTMLElement> }) {
  const ref = useRef<HTMLDivElement>(null), [on, set] = useState<HTMLElement>(), wait = useRef(0), from = useRef({ x: 0, y: 0 }), opened = useRef(false)
  const stop = () => clearTimeout(wait.current)
  useEffect(() => {
    // The finger that opened it goes up: that's no tap, neither on the row nor beside the menu
    const up = (e: TouchEvent) => { stop(); if (opened.current) { e.preventDefault(); opened.current = false } }, box = ref.current!
    box.addEventListener("touchend", up, { passive: false }); box.addEventListener("touchcancel", up)
    return () => { stop(); box.removeEventListener("touchend", up); box.removeEventListener("touchcancel", up) }
  }, [])
  const down = (e: PointerEvent) => {
    const row = (e.target as Element).closest<HTMLElement>("[data-hold]")
    stop(); opened.current = false
    if (e.pointerType !== "touch" || !e.isPrimary || !row) return
    from.current = { x: e.clientX, y: e.clientY }
    wait.current = window.setTimeout(() => { opened.current = true; set(row) }, 450)
  }
  // The mouse's other button opens it as well; over a row without one the browser has its own
  const own = (e: SyntheticEvent) => {
    if (matchMedia("(pointer: coarse)").matches) return e.preventDefault()
    const row = (e.target as Element).closest<HTMLElement>("[data-hold]")
    if (row) { e.preventDefault(); set(row) }
  }
  return <><div ref={ref} className={className} {...rest} onPointerDown={down} onPointerCancel={stop} onContextMenu={own} onScroll={stop}
    onPointerMove={e => { if (Math.hypot(e.clientX - from.current.x, e.clientY - from.current.y) > 10) stop() }}>{children}</div>
    {on && <Menu acts={acts(on.dataset.hold!)} by={on} held close={() => set(undefined)} />}</>
}
