import { type ReactNode, useEffect, useState } from "react"
import { why } from "../app.ts"
import { dateOf, ENOUGH, firstWeekday, type StatsRow, type TaskStats, tasksQuery, zone } from "../model/history.ts"
import { decimal, many, tr } from "../model/language.ts"
import { modelName } from "../model/models.ts"
import { statusOf } from "../model/tasks.ts"
import { dayMonth, format, range, span } from "../model/times.ts"
import { kept } from "./lists.tsx"
import { useApp, useWatched } from "./use.ts"

type Period = 7 | 30 | 0
const periods: Period[] = [7, 30, 0]
const periodName = (p: Period) => p === 7 ? tr("7 days", "7 дней") : p === 30 ? tr("30 days", "30 дней") : tr("All time", "Всё время")
const day = (s: string, long = true) => { const at = dateOf(s); return at === undefined ? s : dayMonth(at, long) }
const minutes = (ms: number) => Math.max(1, Math.round(ms / 60000))

/** How the tasks go (DoneStats.swift): how long they take, where the time goes, how many needed the person. Counted on the computer. */
export function Stats() {
  const app = useWatched(useApp()), got = kept(app, "history stats", () => ({ of: 7 as Period, all: {} as Record<number, TaskStats> })), [period, pick] = useState(got.of), [, drawn] = useState(0), [problem, tell] = useState(""), s = got.all[period], online = app.link.state === "online"
  const done = (app.list?.tasks.rows ?? []).filter(t => statusOf(t) === "done").map(t => t.id).join()
  useEffect(() => {
    if (!online) return
    let over = false
    app.link.call("GET", tasksQuery("stats", { tz: zone(), days: period, week: firstWeekday() })).then(b => { if (!over) { got.all[period] = b; tell(""); drawn(n => n + 1) } }, e => { if (!over) tell(why(e)) })
    return () => { over = true }
  }, [period, done, online])
  return <div className="page"><div className="page-in stats">
    <div className="chips" role="radiogroup">{periods.map(p => <button key={p} className="chip" role="radio" aria-checked={p === period} onClick={() => { got.of = p; pick(p) }}>{periodName(p)}</button>)}</div>
    {!s?.since ? s || problem ? <p className="stats-none muted">{s ? tr("Once tasks are done, it's here how they went.", "Когда будут сделанные задачи, здесь будет видно, как они шли.") : problem}</p> : <div className="wait"><span className="spinner big" /></div> : <Cards of={s} />}
  </div></div>
}

function Cards({ of: s }: { of: TaskStats }) {
  const app = useApp(), own = (s.done - s.asked) / Math.max(1, s.done)
  return <>
    <p className="side-note">{tr(s.done === 1 ? "1 task done" : `${s.done} tasks done`, many(s.done, "задача сделана", "задачи сделано", "задач сделано"))} · {tr(`counted since ${day(s.since)}`, `считается с ${day(s.since)}`)}</p>
    <Time of={s} />
    {s.parts && <Goes of={s.parts} since={s.merge_since} />}
    {s.agents > 0 && <Plate title={tr("Agents at work", "Работа агентов")}>
      <div className="figures"><Figure of={span(s.agents)} name={tr("of work", "работы")} /><Figure of={span(s.clock)} name={tr("on the clock", "по часам")} /><Figure of={`${s.most}`} name={tr("at once at most", "максимум сразу")} /></div><hr />
      <div className="records">{s.best_done && <Row name={tr("Most done in a day", "Больше всего за день")} value={`${s.best_done.n}`} when={s.best_done.day} />}
        {s.best_hours && <Row name={tr("Most hours in a day", "Больше всего часов за день")} value={span(s.best_hours.n)} when={s.best_hours.day} />}
        {s.longest && <Row name={tr("The longest task", "Самая долгая задача")} value={span(s.longest.n)} when={s.longest.day} />}</div></Plate>}
    {s.done > 0 && <>
      <Plate title={tr("On their own", "Самостоятельность")}>
        {s.done >= ENOUGH && <><div className="own"><b>{Math.round(100 * own)}%</b><span className="muted">{tr("done without a question to you", "сделаны без вопросов к вам")}</span></div><div className="own-bar" aria-hidden><i style={{ width: `${100 * own}%` }} /></div></>}
        <div className="records"><Row name={tr("Asked you", "Спрашивали вас")} value={`${s.asked}`} none={!s.asked} /><Row name={tr("Didn't go through", "Не получились")} value={`${s.broke}`} none={!s.broke} /><Row name={tr("Came back for more", "Возвращались на доработку")} value={`${s.reopened}`} none={!s.reopened} /></div></Plate>
      <Compared title={tr("By project", "По проектам")} all={s.projects ?? []} violet name={n => n} />
      <Compared title={tr("By model", "По моделям")} all={s.models ?? []} name={n => modelName(app.models, n)} more={tr("Harder tasks go to stronger models, so this isn't a race.", "Сильным моделям достаются задачи труднее, так что это не соревнование.")} /></>}
  </>
}

const Plate = ({ title, right, children }: { title: string; right?: string; children: ReactNode }) => <section className="stat"><div className="stat-head"><h2>{title}</h2>{right && <span className="muted">{right}</span>}</div>{children}</section>
const Figure = ({ of, name }: { of: string; name: string }) => <div><b>{of}</b><span className="muted">{name}</span></div>
const Row = ({ name, value, when, none }: { name: string; value: string; when?: string; none?: boolean }) => <div><span className="grow cut">{name}</span><b className={none ? "muted" : undefined}>{value}</b>{when && <span className="when muted">{day(when, false)}</span>}</div>

function Time({ of: s }: { of: TaskStats }) {
  const weeks = (s.weeks ?? []).slice(-8), known = (s.weeks ?? []).filter(w => w.total > 0).length, most = Math.max(1, ...weeks.map(w => w.total)), hours = most >= 99.5 * 60000
  return <Plate title={tr("How long a task takes", "Сколько занимает задача")}>{!s.parts && !s.work ? <p className="muted">{tr(`Too few tasks to say: it takes ${ENOUGH}.`, `Задач пока мало, чтобы судить: нужно ${ENOUGH}.`)}</p> : <>
    <div className="figures"><Figure of={s.parts ? span(s.total) : "—"} name={tr("request to done", "от просьбы до готового")} /><Figure of={s.parts ? span(s.queue) : "—"} name={tr("in the queue", "в очереди")} /><Figure of={s.work ? span(s.work) : "—"} name={tr("work", "работа")} /></div>
    {known > 1 && <div className="weeks"><span className="muted">{hours ? tr("Request to done, by week, hours", "От просьбы до готового по неделям, ч") : tr("Request to done, by week, minutes", "От просьбы до готового по неделям, мин")}</span>
      <div>{weeks.map((w, i) => { const at = dateOf(w.week) ?? 0; return <div key={w.week} role="img" className={i === weeks.length - 1 ? "on" : undefined} aria-label={tr(`Week of ${day(w.week)}`, `Неделя с ${day(w.week)}`) + ": " + (w.total > 0 ? span(w.total) : tr("too few tasks", "мало задач"))}>
        <span className="n">{w.total > 0 ? decimal(hours ? (w.total / 3600_000).toFixed(1) : `${minutes(w.total)}`) : "—"}</span><i className={w.total > 0 ? "" : "none"} style={{ height: w.total > 0 ? Math.max(4, 64 * w.total / most) : 2 }} /><span>{new Date(at).getDate()}</span><span className="under-it">{format({ month: "short" }, at)}</span></div> })}</div></div>}
    <p className="muted">{tr("Half the tasks take less.", "Половина задач занимает меньше.")}{s.work > 0 && " " + tr(`Half of them are worked on for ${range(minutes(s.low), Math.max(minutes(s.low) + 1, minutes(s.high)))}.`, `Работа над половиной из них идёт ${range(minutes(s.low), Math.max(minutes(s.low) + 1, minutes(s.high)))}.`)}</p></>}</Plate>
}

function Goes({ of: p, since }: { of: NonNullable<TaskStats["parts"]>; since?: string }) {
  const parts = ([[tr("In the queue", "В очереди"), p.queue, "link"], [tr("Work", "Работа"), p.work, "accent"], [tr("Waiting to merge", "Ждёт слияния"), p.merge, "violet"], [tr("Waiting for you", "Ждёт вас"), p.you, "attention"], [tr("Limits and other waits", "Лимиты и другие ожидания"), p.other, "muted"]] as [string, number, string][]).filter(x => x[1] > 0), all = Math.max(1, parts.reduce((n, x) => n + x[1], 0))
  return <Plate title={tr("Where the time goes", "Куда уходит время")}>
    <div className="time-parts" aria-hidden>{parts.map(([name, ms, color]) => <i key={name} style={{ flexGrow: ms / all, background: `var(--${color})` }} />)}</div>
    <div className="records">{parts.map(([name, ms, color]) => { const share = Math.round(100 * ms / all); return <div key={name}><i className="square" style={{ background: `var(--${color})` }} /><span className="grow cut">{name}</span><b>{share < 1 ? "<1%" : `${share}%`}</b></div> })}</div>
    {since && <p className="muted">{tr(`Waiting to merge is counted since ${day(since)}; before that it's in the work.`, `Ожидание слияния считается с ${day(since)}, раньше оно входило в работу.`)}</p>}</Plate>
}

function Compared({ title, all, name, violet, more }: { title: string; all: StatsRow[]; name(n: string): string; violet?: boolean; more?: string }) {
  const [whole, show] = useState(false), rows = whole || all.length <= 7 ? all : all.slice(0, 6), most = all[0]?.n ?? 1, words = [all.some(r => r.n < ENOUGH) && tr(`No time where fewer than ${ENOUGH} are done.`, `Где сделано меньше ${ENOUGH}, времени нет.`), more].filter(Boolean).join(" ")
  return <Plate title={title} right={tr("done · usual work", "сделано · обычно работы")}>
    <div className="records compared">{rows.map(r => <div key={r.name}><span className={"cut" + (violet ? " violet" : "")} title={name(r.name)}>{name(r.name)}</span><span className="grow" aria-hidden><i style={{ width: `${100 * r.n / most}%` }} /></span><b>{r.n}</b><span className={"when " + (r.work > 0 ? "muted" : "faint")}>{r.work > 0 ? span(r.work) : "—"}</span></div>)}</div>
    {rows.length < all.length && <button className="link show-all" onClick={() => show(true)}>{tr(`Show all ${all.length}`, `Показать все ${all.length}`)}</button>}
    {words && <p className="muted">{words}</p>}</Plate>
}
