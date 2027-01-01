import "../looking.css"
import { useEffect, useLayoutEffect, useRef, useState } from "react"
import type { Look } from "../app.ts"
import { pictureName } from "../model/kinds.ts"
import { tr } from "../model/language.ts"
import type { Shot } from "../model/pictures.ts"
import { closes, cutBy, dragged, fit, FITTED, over, pinched, pulled, rest, rubber, shade, type Size, turned, twice, type View } from "../model/zoom.ts"
import { Icon } from "./icons.tsx"
import { Words } from "./prose.tsx"
import { useApp } from "./use.ts"

// Pictures where one touches, as the app's ImageViewer: grown out of the small one and back into it, pinched, pulled away, turned (docs/web-parity.md, Pictures by touch).

const EASE = "cubic-bezier(.2, .8, .2, 1)", calm = () => matchMedia("(prefers-reduced-motion: reduce)").matches
const put = (e: HTMLElement, v: View, ms = 0) => { e.style.transition = ms ? `transform ${ms}ms ${EASE}` : "none"; e.style.transform = `translate(${v.x}px, ${v.y}px) scale(${v.s})` }
/** Where it is this moment, on its way too. */
const seenAt = (e: HTMLElement): View => { const m = new DOMMatrix(getComputedStyle(e).transform); return { s: m.a, x: m.e, y: m.f } }
const imageOf = (e?: HTMLElement) => e instanceof HTMLImageElement ? e : [...e?.querySelectorAll("img") ?? []].pop()

/** The small one on the page that picture `i` belongs to. */
function smallOf(of: Look, i: number): HTMLElement | undefined {
  const has = (e: HTMLElement) => e.dataset.look === of.pictures[i].path, all = (e: ParentNode) => [...e.querySelectorAll<HTMLElement>("[data-look]")].find(has)
  if (of.from?.isConnected && i === of.at) return of.from
  const group = of.from?.isConnected && of.from.closest(".strip, .thumbs, .replies")
  return group ? all(group) : of.from?.isConnected ? undefined : all(document)
}

/** `leave` is filled with what closes it as the cross does. */
export function Looking({ of, close, leave }: { of: Look; close(): void; leave: { current?: () => void } }) {
  const app = useApp(), n = of.pictures.length, [at, go] = useState(of.at), [room, size] = useState<Size>({ w: innerWidth, h: innerHeight }), [bare, strip] = useState(false), [away, pull] = useState(false)
  const all = useRef<HTMLDivElement>(null), black = useRef<HTMLDivElement>(null), stage = useRef<HTMLDivElement>(null), track = useRef<HTMLDivElement>(null), boxes = useRef(new Map<number, { e: HTMLElement; p: Size }>())
  const now = useRef({ at, room, gone: false, busy: true }), hidden = useRef<HTMLElement>(undefined), [saving, save] = useState<"now" | number>(), [trouble, fail] = useState("")
  now.current.at = at; now.current.room = room

  const line = (i: number, by = 0, ms = 0) => { const t = track.current!; t.style.transition = ms ? `transform ${ms}ms ${EASE}` : "none"; t.style.transform = `translateX(${by - i * now.current.room.w}px)` }
  const hide = (e?: HTMLElement) => { if (hidden.current === e) return; if (hidden.current) hidden.current.style.visibility = ""; hidden.current = e; if (e) e.style.visibility = "hidden" }
  /** As the small one on the page has it, if that can be seen. */
  const small = (i: number, p: Size) => {
    const e = smallOf(of, i), img = imageOf(e), r = e?.getBoundingClientRect(), w = now.current.room
    if (!e || !img || !r?.width || r.bottom < 0 || r.top > w.h || r.right < 0 || r.left > w.w) return
    const css = getComputedStyle(img), round = Math.max(parseFloat(css.borderTopLeftRadius) || 0, parseFloat(getComputedStyle(e).borderTopLeftRadius) || 0)
    const { view, cut } = over(p, w, r, round, { whole: css.objectFit !== "cover", top: css.objectPosition.endsWith(" 0%") })
    return { e, frame: { transform: `translate(${view.x}px, ${view.y}px) scale(${view.s})`, clipPath: cut } }
  }
  const turn = (to: number, ms = 340) => { line(to, 0, ms); go(to) }

  const out = async (then?: () => void) => {
    const s = now.current
    if (s.gone) return
    s.gone = true; pull(true)
    const ms = calm() ? 0 : 300, box = boxes.current.get(s.at), to = box && small(s.at, box.p), last: KeyframeAnimationOptions = { duration: ms, easing: EASE, fill: "forwards" }
    line(s.at)
    const shade = black.current!.animate({ opacity: [getComputedStyle(black.current!).opacity, 0] }, last)
    if (box) {
      const v = seenAt(box.e), is = `translate(${v.x}px, ${v.y}px) scale(${v.s})`
      put(box.e, v)
      hide(to?.e)
      if (to) box.e.animate([{ transform: is, clipPath: cutBy(0, 0, 0, 0, 0) }, to.frame], last)
      else box.e.animate([{ transform: is, opacity: 1 }, { transform: `translate(${v.x * 1.5}px, ${v.y * 1.5}px) scale(${v.s * .85})`, opacity: 0 }], last)
    } else stage.current!.animate({ opacity: [1, 0] }, last)
    await shade.finished.catch(() => {})
    hide(); close(); then?.()
  }
  leave.current = () => void out()

  useLayoutEffect(() => {
    const e = all.current!, look = () => { const w = { w: e.clientWidth, h: e.clientHeight }; if (w.w && (w.w !== now.current.room.w || w.h !== now.current.room.h)) size(w) }, eye = new ResizeObserver(look)
    look(); eye.observe(e)
    return () => eye.disconnect()
  }, [])
  // Turned on its side, or Safari's bars are gone: all anew, fitted
  useLayoutEffect(() => { line(now.current.at); for (const b of boxes.current.values()) put(b.e, FITTED) }, [room])
  // What's left behind lies fitted again, once it's out of sight
  useEffect(() => {
    if (!now.current.busy) hide(smallOf(of, at))
    fail("")
    const t = setTimeout(() => { for (const [i, b] of boxes.current) if (i !== at) put(b.e, FITTED) }, 360)
    return () => clearTimeout(t)
  }, [at])
  // It grows out of the small one
  useEffect(() => {
    let over = false
    const begin = async () => {
      const box = boxes.current.get(of.at), img = imageOf(box?.e)
      await Promise.race([img?.decode().catch(() => {}), new Promise(r => setTimeout(r, 150))])
      if (over) return
      const from = box && small(of.at, box.p), how: KeyframeAnimationOptions = { duration: calm() ? 0 : 320, easing: EASE }
      all.current!.style.visibility = ""
      black.current!.animate({ opacity: [0, 1] }, how)
      hide(smallOf(of, of.at))
      const grown = from ? box.e.animate([from.frame, { transform: "none", clipPath: cutBy(0, 0, 0, 0, 0) }], how) : stage.current!.animate({ opacity: [0, 1] }, how)
      await grown.finished.catch(() => {})
      now.current.busy = false
    }
    void begin()
    return () => { over = true; hide() }
  }, [])

  useEffect(() => {
    const key = (e: KeyboardEvent) => { const by = e.key === "ArrowLeft" ? -1 : e.key === "ArrowRight" ? 1 : 0, to = now.current.at + by; if (by && to >= 0 && to < n && !now.current.gone) turn(to) }
    addEventListener("keydown", key)
    return () => removeEventListener("keydown", key)
  }, [n])

  useEffect(() => {
    const e = stage.current!, fingers = new Map<number, { x: number; y: number }>()
    let mode: "" | "wait" | "pan" | "turn" | "pull" | "pinch" | "still" = "", view = FITTED, start = { x: 0, y: 0 }, apart = 1, off = 0, since = 0, before: { x: number; y: number; t: number } | undefined, tap: ReturnType<typeof setTimeout> | undefined
    let way: { x: number; y: number; t: number }[] = []
    const box = () => boxes.current.get(now.current.at), space = () => now.current.room
    const middle = (p: { x: number; y: number }) => ({ x: p.x - space().w / 2, y: p.y - space().h / 2 })
    const two = () => { const [a, b] = [...fingers.values()]; return { at: middle({ x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 }), apart: Math.max(10, Math.hypot(a.x - b.x, a.y - b.y)) } }
    const shift = () => new DOMMatrix(getComputedStyle(track.current!).transform).e + now.current.at * space().w
    const dark = (o: number, ms = 0) => { const s = black.current!.style; s.transition = ms ? `opacity ${ms}ms` : "none"; s.opacity = `${o}` }
    /** What moves stops under the finger. */
    const hold = () => { const b = box(); if (b) { view = seenAt(b.e); put(b.e, view) } off = shift(); if (Math.abs(off) < 1) off = 0; line(now.current.at, off) }
    const settle = (to?: View) => { const b = box(); if (b) put(b.e, rest(to ?? seenAt(b.e), b.p, space()), 300); line(now.current.at, 0, 300); dark(1, 200); pull(false) }
    /** Points a second over the last tenth of it. */
    const speed = (t: number) => { const a = way.find(w => t - w.t < 100), z = way[way.length - 1]; return a && z && z.t > a.t ? { x: (z.x - a.x) / (z.t - a.t) * 1000, y: (z.y - a.y) / (z.t - a.t) * 1000 } : { x: 0, y: 0 } }

    const down = (ev: PointerEvent) => {
      if (now.current.gone || now.current.busy || ev.button || mode === "turn" || mode === "pull" || fingers.size > 1) return
      fingers.set(ev.pointerId, { x: ev.clientX, y: ev.clientY })
      try { e.setPointerCapture(ev.pointerId) } catch { /* it's up already */ }
      if (fingers.size === 1) { hold(); mode = "wait"; start = { x: ev.clientX, y: ev.clientY }; since = ev.timeStamp; way = [{ ...start, t: ev.timeStamp }] }
      else if (box()) { hold(); line(now.current.at); mode = "pinch"; const t = two(); start = t.at; apart = t.apart }
    }
    const move = (ev: PointerEvent) => {
      if (!fingers.has(ev.pointerId) || now.current.gone) return
      fingers.set(ev.pointerId, { x: ev.clientX, y: ev.clientY })
      const b = box(), i = now.current.at
      if (mode === "pinch") { const t = two(); return b && put(b.e, pinched(view, t.apart / apart, start, t.at)) }
      way.push({ x: ev.clientX, y: ev.clientY, t: ev.timeStamp }); if (way.length > 40) way.shift()
      let dx = ev.clientX - start.x, dy = ev.clientY - start.y
      if (mode === "wait") {
        if (Math.hypot(dx, dy) < 8) return
        const aside = Math.abs(dx) > Math.abs(dy), large = view.s > 1.01, most = b && large ? rest({ s: view.s, x: Math.sign(dx) * 1e6, y: 0 }, b.p, space()).x : 0
        mode = off ? "turn" : large ? aside && n > 1 && (view.x - most) * Math.sign(dx) > -1 ? "turn" : "pan" : aside ? n > 1 ? "turn" : "still" : b ? "pull" : "still"
        if (mode === "pull") pull(true)
        start = { x: ev.clientX, y: ev.clientY }; dx = dy = 0
      }
      if (mode === "pan" && b) put(b.e, dragged(view, dx, dy, b.p, space()))
      else if (mode === "turn") { const by = off + dx; line(i, i === 0 && by > 0 || i === n - 1 && by < 0 ? rubber(by, space().w) : by) }
      else if (mode === "pull" && b) { put(b.e, pulled(middle(start), dx, dy, space())); dark(shade(dy, space())) }
    }
    const up = (ev: PointerEvent) => {
      if (!fingers.delete(ev.pointerId) || now.current.gone) return
      const was = mode, b = box(), v = speed(ev.timeStamp), lost = ev.type === "pointercancel"
      if (fingers.size) { // one of two is left: it goes on moving what's large
        const [left] = fingers.values()
        hold(); start = { ...left }; way = []; mode = view.s > 1.01 ? "pan" : "still"
        if (mode === "still") settle()
        return
      }
      mode = ""
      if (was === "pull") { const dy = ev.clientY - start.y; if (!lost && closes(dy, v.y)) void out(); else { settle(FITTED) } }
      else if (was === "turn") { const to = lost ? now.current.at : turned(now.current.at, n, off + ev.clientX - start.x, v.x, space()); if (to === now.current.at) settle(); else turn(to) }
      else if (was === "pan" && b) { const s = seenAt(b.e); put(b.e, rest({ s: s.s, x: s.x + v.x * .1, y: s.y + v.y * .1 }, b.p, space()), 420) }
      else if (was === "wait" && !lost && !off && ev.timeStamp - since < 400) {
        const here = { x: ev.clientX, y: ev.clientY, t: ev.timeStamp }
        if (before && here.t - before.t < 320 && Math.hypot(here.x - before.x, here.y - before.y) < 40) { clearTimeout(tap); before = undefined; if (b) put(b.e, twice(view, middle(here), b.p, space()), 320) }
        else { before = here; settle(); clearTimeout(tap); tap = setTimeout(() => strip(x => !x), 300) }
      } else settle()
    }
    // Neither Safari's way back from the edge, nor its zoom, nor a menu over the picture
    const no = (ev: Event) => { if (ev.cancelable) ev.preventDefault() }
    for (const t of ["touchstart", "touchmove", "gesturestart"]) e.addEventListener(t, no, { passive: false })
    e.addEventListener("pointerdown", down); e.addEventListener("pointermove", move); e.addEventListener("pointerup", up); e.addEventListener("pointercancel", up)
    return () => { clearTimeout(tap); for (const t of ["touchstart", "touchmove", "gesturestart"]) e.removeEventListener(t, no); e.removeEventListener("pointerdown", down); e.removeEventListener("pointermove", move); e.removeEventListener("pointerup", up); e.removeEventListener("pointercancel", up) }
  }, [n])

  /** The phone's own "Share", where "Save Image" is; a browser without it downloads. */
  const keep = async () => {
    const { path, name, shot: given } = of.pictures[at]
    if (saving === "now") return
    save("now"); fail("")
    try {
      const shot = given ?? app.pictures.now(path) ?? await app.pictures.get(path), file = new File([shot.blob], pictureName(new URLSearchParams(path.split("?")[1]).get("src") ?? name, shot.type), { type: shot.type })
      if (navigator.canShare?.({ files: [file] })) {
        try { await navigator.share({ files: [file] }) } catch (e) { if ((e as Error).name === "AbortError") return save(undefined); app.save(shot, file.name) }
      } else app.save(shot, file.name)
      save(at)
    } catch { save(undefined); fail(tr("The picture hasn't come whole. Try again when there's a connection.", "Картинка не загрузилась целиком. Попробуйте ещё раз, когда будет связь.")) }
  }
  const reply = of.send && of.pictures[at].reply, calmly = bare || away
  return <div ref={all} className="looking" style={{ visibility: "hidden" }}>
    <div ref={black} className="look-black" />
    <div ref={stage} className="look-stage"><div ref={track} className="look-track">{of.pictures.map((p, i) => Math.abs(i - at) < 2 && <Slide key={i} of={p} room={room} left={i * room.w} small={() => imageOf(smallOf(of, i))}
      put={b => { if (b) boxes.current.set(i, b); else boxes.current.delete(i) }} />)}</div></div>
    <div className={"look-over" + (calmly ? " out" : "")} inert={calmly}>
      <div className="look-top">
        <button aria-label={tr("Download", "Скачать")} onClick={keep}>{saving === "now" ? <span className="spinner" /> : <Icon of={saving === at ? "check" : "saveIn"} size={18} color={saving === at ? "var(--accent)" : undefined} />}</button>
        <button aria-label={tr("Close", "Закрыть")} onClick={() => out()}><Icon of="cross" size={17} /></button>
      </div>
      <div className="look-foot">
        {trouble && <p role="status">{trouble}</p>}
        {reply && <button className="press main" onClick={() => out(() => of.send!(reply))}><Words of={reply} /></button>}
        {n > 1 && <div className="look-dots" role="img" aria-label={`${at + 1} / ${n}`}>{n > 15 ? `${at + 1} / ${n}` : of.pictures.map((_, i) => <i key={i} className={i === at ? "on" : ""} />)}</div>}
      </div>
    </div>
  </div>
}

/** One of them, fitted: the small one that's on the page already, and the sharp one over it once it's here. */
function Slide({ of, room, left, small, put }: { of: Look["pictures"][number]; room: Size; left: number; small(): HTMLImageElement | undefined; put: (b?: { e: HTMLElement; p: Size }) => void }) {
  const app = useApp(), [shot, set] = useState<Shot | undefined>(() => of.shot ?? app.pictures.now(of.path)), [trouble, fail] = useState(false), ref = useRef<HTMLDivElement>(null)
  const [first] = useState(() => { const i = small(); return i?.naturalWidth ? { url: i.src, w: i.naturalWidth, h: i.naturalHeight } : undefined })
  useEffect(() => {
    if (shot) return
    let over = false
    app.pictures.get(of.path).then(s => { if (!over) set(s) }, () => { if (!over) fail(true) })
    return () => { over = true }
  }, [of.path])
  const is = shot ?? first, p = is && fit(is, room)
  useLayoutEffect(() => { put(p && ref.current ? { e: ref.current, p } : undefined) })
  useLayoutEffect(() => () => put(undefined), [])
  return <div className="look-slide" style={{ width: room.w, left }}>
    {p && <div ref={ref} className={"look-box" + (shot?.type === "image/svg+xml" ? " drawn" : "")} style={{ width: p.w, height: p.h }}>{first && first.url !== shot?.url && <img src={first.url} alt="" draggable={false} />}{shot && <img src={shot.url} alt={of.name || tr("Picture", "Картинка")} draggable={false} />}</div>}
    {!shot && (trouble ? !first && <p>{tr("Such a picture can't be shown here", "Такую картинку здесь не показать")}</p> : <span className={"spinner" + (first ? " low" : " big")} />)}
  </div>
}
