import { type CSSProperties, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react"
import { goInstead, type HistoryTab } from "../app.ts"
import { byDay, DoneDays, Pages, projectsOf, type Scale, scaleName, scales, type TaskDay, tasksQuery } from "../model/history.ts"
import { tr } from "../model/language.ts"
import { statusOf, type Todo } from "../model/tasks.ts"
import type { Ms } from "../model/times.ts"
import { among, daysOf, kept, loadDays, Older, Scrolls, useFresh, useKept, useTaskDays, why } from "./lists.tsx"
import { Choices, Empty } from "./parts.tsx"
import { SearchField } from "./search.tsx"
import { Stats } from "./stats.tsx"
import { Card } from "./tasks.tsx"
import { UsagePage } from "./usage.tsx"
import { useApp, useNow, useWatched } from "./use.ts"

/** Every finished task, how they went, and what the agents used (DoneHistory.swift). */
export function HistoryPage({ tab }: { tab: HistoryTab }) {
  return <><div className="over-page"><div><Choices all={["tasks", "stats", "usage"] as HistoryTab[]} picked={tab} quiet pick={t => goInstead({ at: "history", tab: t })} name={t => t === "tasks" ? tr("Tasks", "Задачи") : t === "stats" ? tr("Statistics", "Статистика") : tr("Usage", "Расход")} /></div></div>
    {tab === "tasks" ? <DoneTasks /> : tab === "stats" ? <Stats /> : <div className="page"><div className="page-in"><UsagePage /></div></div>}</>
}

type Found = Todo & { found?: string }
export type Finding = { pages: Pages<Found, Found[]>; /** How many a day of what's searched for. */ days: TaskDay[] | undefined }

/** Finished tasks by pages. `page`: whose list it is; that of all the tasks asks only for a search, those not finished too. */
export function useFound(page: "tasks" | "history", query: string, project: string | undefined, before: Ms | undefined, top: boolean): Finding {
  const app = useWatched(useApp()), q = query.trim(), all = page === "history", online = app.link.state === "online"
  const f = kept(app, page + " found", () => ({ pages: new Pages<Found, Found[]>(why), days: undefined as TaskDay[] | undefined, asked: "", q: "" })), pages = useWatched(f.pages)
  const ask = (keep = false) => {
    if (!q && !all) return
    loadDays(app, q).then(d => { if (q) { if (f.q === q) { f.days = d; f.pages.changed() } } else daysOf(app).put(d) }, () => {})
    if (keep) pages.load(true)
    else pages.ask(after => app.link.call("GET", tasksQuery("history", { q, project, before: q ? undefined : before, after, open: !all && !after ? 1 : undefined }))
      .then(b => ({ rows: b?.tasks ?? [], next: b?.next, extra: b?.open ?? [] })))
  }
  const want = JSON.stringify([q, project, q ? undefined : before])
  useEffect(() => {
    if (f.asked === want || !online) return
    const go = () => { f.asked = want; f.q = q; f.days = undefined; ask() }
    if (!q) { if (all) go(); else { f.asked = want; f.q = ""; pages.forget() } return }
    const t = setTimeout(go, 200) // typed on: only the last word counts
    return () => clearTimeout(t)
  }, [want, online])
  useFresh((app.list?.tasks.rows ?? []).filter(t => t.done || q && !all).map(t => t.id + (t.stage ?? "")).join(), top && online, () => ask(true))
  return { pages, days: f.days }
}

function DoneTasks() {
  const app = useWatched(useApp()), now = useNow(60_000), [query, type] = useKept("history query", ""), [project, pick] = useKept<string | undefined>("history project", undefined), [scale, by] = useKept<Scale>("history scale", "days"), [bar, pickBar] = useKept<Ms | undefined>("history bar", undefined)
  const [top, atTop] = useState(true), all = useTaskDays().all, q = query.trim()
  const shown = useMemo(() => new DoneDays(all ?? [], now, project), [all, project, now]), found = useFound("history", query, project, bar === undefined ? undefined : shown.end(bar, scale), top), { pages } = found
  const days = q ? new DoneDays(found.days ?? [], now, project) : shown, totals = projectsOf(all ?? []), names = Object.keys(totals).sort((a, b) => totals[b] - totals[a] || a.toLowerCase().localeCompare(b.toLowerCase()))
  const counts = q ? projectsOf(found.days ?? []) : shown.projects(bar, scale), sum = Object.values(counts).reduce((a, b) => a + b, 0)
  const chip = (name: string | undefined, n: number) => <button key={name ?? " "} className="chip" aria-pressed={project === name} onClick={() => pick(project === name ? undefined : name)}><span className={name && "violet"}>{name ?? tr("All", "Все")}</span><span className={n ? "muted" : "faint"}>{n}</span></button>
  return <Scrolls page="history" top={atTop} end={() => { pages.more() }} over={<SearchField id="find-done" value={query} set={type} hint={tr("Words or a task's number", "Слова или номер задачи")} step={() => {}} enter={() => {}} away={() => type("")} />}>
    {!!all?.length && <>{!q && <Chart days={shown} scale={scale} by={s => { by(s); pickBar(undefined) }} bar={bar} pick={pickBar} />}
      {names.length > 1 && <div className="chips">{chip(undefined, sum)}{names.map(n => chip(n, counts[n] ?? 0))}</div>}</>}
    {pages.problem ? <Empty title={pages.problem} /> : !pages.loaded ? <div className="wait"><span className="spinner big" /></div>
      : !pages.rows.length ? q ? <Empty title={tr("Nothing found", "Ничего не нашлось")} words={tr("It looks in the names, texts, reports and numbers of done tasks.", "Поиск идёт по названиям, текстам, отчётам и номерам сделанных задач.")} />
        : !all?.length && <Empty title={tr("Nothing done yet", "Сделанных задач пока нет")} words={tr("Once a task is done, it's here.", "Когда задача будет сделана, она появится здесь.")} />
      : <div className="by-day">{byDay(pages.rows, t => days.day(t.done ?? 0)).map(g => {
        const n = Math.max(days.count(g.day), g.rows.filter(t => statusOf(t) === "done").length) // those cancelled that day are here too, and not counted
        return <section key={g.day}><h2 className="accent">{days.title(g.day)}{n > 0 && ` · ${n}`}</h2>{g.rows.map(t => <Card key={t.id} t={t} project={project === undefined ? among(app, t.project) : undefined} found />)}</section>
      })}<Older of={pages} /></div>}
  </Scrolls>
}

/** How many were done, by day, week or month; a press on a bar leads to its time. */
function Chart({ days, scale, by, bar, pick }: { days: DoneDays; scale: Scale; by(s: Scale): void; bar: Ms | undefined; pick(at: Ms | undefined): void }) {
  const bars = useMemo(() => days.bars(scale), [days, scale]), last = bars.at(-1)!, on = bars.find(b => b.start === bar) ?? last, most = Math.max(1, ...bars.map(b => b.n)), box = useRef<HTMLDivElement>(null), [slot, fit] = useState(46)
  useLayoutEffect(() => {
    const e = box.current!, look = () => { const w = e.clientWidth; if (w) { fit(w / Math.max(1, Math.floor(w / 46))) } }, seen = new ResizeObserver(look)
    look(); seen.observe(e)
    return () => seen.disconnect()
  }, [])
  useLayoutEffect(() => { box.current!.scrollLeft = box.current!.scrollWidth }, [scale, slot])
  return <div className="chart"><Choices all={scales} picked={scale} name={scaleName} pick={by} quiet label={tr("How the days are grouped", "Как сгруппированы дни")} />
    <div className="chart-head"><div className="grow"><b>{on.n}</b><span className="muted">{days.name(on.start, scale)}</span></div>
      {on !== last ? <button className="chip" onClick={() => { pick(undefined); box.current?.scrollTo({ left: box.current.scrollWidth, behavior: "smooth" }) }}>{tr("To today", "К сегодня")}</button>
        : <div className="sums-of muted"><span>{tr(`${days.lastWeek} in 7 days`, `${days.lastWeek} за 7 дней`)}</span><span>{tr(`${days.total} in all`, `${days.total} всего`)}</span></div>}</div>
    <div className="day-bars" ref={box} style={{ "--slot": slot + "px" } as CSSProperties}>{bars.map(b => { const [a, c] = days.label(b.start, scale); return <button key={b.start} aria-pressed={b === on} aria-label={`${days.name(b.start, scale)}: ${b.n}`} onClick={() => pick(b === last ? undefined : b.start)}>
      <span className="n">{b.n > 0 && b.n}</span><i className={b.n ? "" : "none"} style={{ height: b.n ? Math.max(4, 96 * b.n / most) : 2 }} /><span>{a}</span><span className="under-it">{c}</span></button> })}</div>
  </div>
}

/** The last days as small bars, today the last. */
export function LatelyBars({ all }: { all: number[] }) {
  const most = Math.max(1, ...all)
  return <span className="lately" aria-hidden>{all.map((n, i) => <i key={i} className={n ? i === all.length - 1 ? "now" : "" : "none"} style={{ height: n ? `${Math.max(7.5, 100 * n / most)}%` : 2 }} />)}</span>
}
