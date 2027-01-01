import { Activity, type ReactNode, useEffect, useLayoutEffect, useRef } from "react"
import { way } from "../app.ts"
import type { Screen } from "../model/way.ts"
import { useApp } from "./use.ts"

/** How many are kept under the one in sight, besides the very first: each is a whole screen. */
const KEPT = 4

/**
 * A phone's screens, one over another: the next comes from the right over the last, which moves aside and darkens; back, and it goes off it. Those under it stay as they
 * were, the scroll too, but live no more (`Activity`: nothing of theirs runs, `inert`: nothing finds them). docs/web-app.md, On a phone
 */
export function Stack({ draw }: { draw(href: string): ReactNode }) {
  const app = useApp(), { all, top, motion } = way, from = motion?.from, room = useRef<HTMLDivElement>(null)
  const over = () => { if (way.motion && way.motion === motion) { way.motion = undefined; app.changed() } }
  // A window of the screen that's left would stay over the next one, and then hold the whole page unseen; it's there again when one is back
  useLayoutEffect(() => { room.current?.querySelectorAll("dialog").forEach(d => { if (d.closest("[inert]")) d.close(); else if (!d.open) d.showModal() }) }, [top?.key])
  useEffect(() => { if (!motion) return; const t = setTimeout(over, 900); return () => clearTimeout(t) }, [motion]) // if its end isn't told
  const screens = all.filter((s, i) => s.key !== all[i + 1]?.key), shown = (s: Screen) => s.key === top?.key || s.key === from?.key
  const here = screens.filter((_, i) => i === 0 || i >= screens.length - 1 - KEPT)
  if (from && !here.some(s => s.key === from.key)) here.push(from)
  // By their keys, so that none is ever taken out of its place on the page: that would lose its scroll
  return <div className="stack" ref={room}>{here.sort((a, b) => a.key - b.key).map(s => <Activity key={s.key} mode={shown(s) ? "visible" : "hidden"}>
    <div className={"screen" + (!motion || !shown(s) ? "" : motion.back ? s.key === top?.key ? " returns" : " goes" : s.key === top?.key ? " comes" : " yields")} inert={s.key !== top?.key}
      onAnimationEnd={e => { if (e.target === e.currentTarget && s.key === top?.key) over() }}>{draw(s.href)}</div>
  </Activity>)}</div>
}
