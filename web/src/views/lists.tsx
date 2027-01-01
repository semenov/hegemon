import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react"
import { type App, why } from "../app.ts"
import { type Pages, type TaskDay, tasksQuery, zone } from "../model/history.ts"
import { tr } from "../model/language.ts"
import { dayStart, type Ms } from "../model/times.ts"
import { Watched } from "../model/watched.ts"
import { useApp, useEvery, useWatched } from "./use.ts"

// What the long lists of tasks share: they keep their place, go on by themselves near the end, and are asked for anew only while one is at their top.

const all = new WeakMap<App, Map<string, any>>()
/** Of a list that one comes back to, out of a task: what was searched for, what has come, how far down one was. */
export function kept<T>(app: App, key: string, make: () => T): T {
  let m = all.get(app)
  if (!m) all.set(app, m = new Map())
  if (!m.has(key)) m.set(key, make())
  return m.get(key)
}
export function useKept<T>(key: string, first: T): [T, (v: T) => void] {
  const app = useApp(), [v, set] = useState(() => kept(app, key, () => first))
  return [v, x => { all.get(app)?.set(key, x); set(x) }]
}
/** Once one goes elsewhere than into what's in the list, it begins anew. */
function forget(app: App, page: string) { for (const k of [...all.get(app)?.keys() ?? []]) if (k.startsWith(page + " ")) all.get(app)!.delete(k) }
const inside = ["tasks", "history", "feed", "newTask", "task", "changes", "todos"]

/** A page that scrolls under what stays above it. `end`: near its end. */
export function Scrolls({ page, over, under, end, top, children, className }: { page: string; over?: ReactNode; under?: ReactNode; end?(): void; top?(at: boolean): void; children: ReactNode; className?: string }) {
  const app = useApp(), box = useRef<HTMLDivElement>(null), place = page + " place"
  const look = () => { const e = box.current; if (e && e.scrollHeight - e.clientHeight - e.scrollTop < 900) end?.() }
  useLayoutEffect(() => { if (box.current) box.current.scrollTop = kept(app, place, () => 0) }, [])
  useEffect(look)
  useEffect(() => () => { if (!inside.includes(app.route.at)) forget(app, page) }, [])
  return <>{over && <div className="over-page"><div>{over}</div></div>}
    <div className={"page" + (className ? " " + className : "")} ref={box} onScroll={e => { const y = e.currentTarget.scrollTop; all.get(app)?.set(place, y); top?.(y < 60); look() }}><div className="page-in">{children}</div></div>{under}</>
}
/** Asked anew once `of` has changed, but not under one who reads further down: the rows would move. */
export function useFresh(of: string, top: boolean, load: () => void) {
  const had = useRef(of)
  useEffect(() => { if (had.current !== of && top) { had.current = of; load() } }, [of, top])
}

/** At the end of those here: the older are on their way, or didn't come. */
export function Older({ of }: { of: Pages<any, any> }) {
  if (!of.next) return null
  return <div className="older">{of.failed ? <button className="muted" onClick={() => of.more()}>{tr("Couldn't get the older ones. Try again", "Не удалось получить более старые. Попробовать снова")}</button> : <span className="spinner" />}</div>
}

/** How many were done on each day, as last counted by the computer. */
export class TaskDays extends Watched {
  all: TaskDay[] | undefined
  private of: Ms | undefined
  put(all: TaskDay[]) { this.all = all; this.changed() }
  /** Once a day: in between only today changes, and that the list tells. */
  async refresh(app: App) {
    const day = dayStart(Date.now())
    if (this.all && this.of === day) return
    try { const d = await loadDays(app); this.of = day; this.put(d) } catch { /* the next time */ }
  }
}
export const daysOf = (app: App) => kept(app, "days", () => new TaskDays())
export const loadDays = async (app: App, q = ""): Promise<TaskDay[]> => (await app.link.call("GET", tasksQuery("days", { tz: zone(), q })))?.days ?? []
export function useTaskDays() { const app = useApp(), days = daysOf(app); useEvery(60_000, days, () => days.refresh(app)); return useWatched(days) }

/** Its name on a card: with one project in all there's nothing to tell apart. */
export function among(app: App, project?: string): string | undefined {
  const names = new Set([...app.list?.chats.rows.flatMap(c => c.project || []) ?? [], ...app.projects?.map(p => p.name) ?? []])
  return project && names.size === 1 && names.has(project) ? undefined : project || tr("General chat", "Общий чат")
}
export { why }
