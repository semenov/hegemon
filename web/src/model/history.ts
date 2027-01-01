import { capital, tongue, tr } from "./language.ts"
import { dayMonth, dayStart, format, type Ms } from "./times.ts"
import { Watched } from "./watched.ts"

// The finished tasks by day, week and month, as DoneChart.swift has them, and lists that come page by page.

/** Counted on the computer over all of them: "2026-12-24", a day from 5:00 to 5:00. */
export type TaskDay = { day: string; n: number; projects?: Record<string, number> }
export type Scale = "days" | "weeks" | "months"
export const scales: Scale[] = ["days", "weeks", "months"]
export const scaleName = (s: Scale) => s === "days" ? tr("Days", "Дни") : s === "weeks" ? tr("Weeks", "Недели") : tr("Months", "Месяцы")
/** `start`: its first day, at midnight. */
export type Bar = { start: Ms; n: number }

/** The week's first day where the person is, 0 for Sunday. */
export function firstWeekday(): number {
  try {
    const l = new Intl.Locale(navigator.language) as any
    return ((l.getWeekInfo?.() ?? l.weekInfo)?.firstDay ?? 1) % 7
  } catch { return 1 }
}
/** The computer's "2026-12-24", at midnight here. */
export function dateOf(day: string): Ms | undefined {
  const p = day.split("-").map(Number)
  return p.length === 3 && p.every(n => n > 0) ? new Date(p[0], p[1] - 1, p[2]).getTime() : undefined
}
const midnight = (at: Ms) => new Date(at).setHours(0, 0, 0, 0)
/** By the calendar: a day may have 23 hours or 25. */
const later = (at: Ms, s: Scale, n: number) => { const d = new Date(at); return s === "months" ? new Date(d.getFullYear(), d.getMonth() + n, 1).getTime() : new Date(d.getFullYear(), d.getMonth(), d.getDate() + n * (s === "weeks" ? 7 : 1)).getTime() }
const sum = (into: Record<string, number>, more: Record<string, number> = {}) => { for (const [k, n] of Object.entries(more)) into[k] = (into[k] ?? 0) + n; return into }
export const projectsOf = (all: TaskDay[]) => all.reduce((o, d) => sum(o, d.projects), {} as Record<string, number>)

/** More bars than any screen fits: the empty ones before the first task fill the width. */
const LEAST = 40

export class DoneDays {
  private readonly all: { at: Ms; n: number; projects: Record<string, number> }[]
  private readonly today: Ms
  private readonly first: Ms
  private readonly week: number
  /** `project`: only its tasks. */
  constructor(all: TaskDay[], now: Ms, project?: string, week = firstWeekday()) {
    this.week = week; this.today = midnight(dayStart(now))
    this.all = all.flatMap(d => { const at = dateOf(d.day); return at === undefined ? [] : [{ at, n: project === undefined ? d.n : d.projects?.[project] ?? 0, projects: d.projects ?? {} }] })
    this.first = Math.min(this.today, ...this.all.flatMap(d => d.n > 0 ? [d.at] : []))
  }
  private start(at: Ms, s: Scale): Ms {
    const d = new Date(at)
    return s === "months" ? new Date(d.getFullYear(), d.getMonth(), 1).getTime() : s === "weeks" ? later(at, "days", -((d.getDay() - this.week + 7) % 7)) : at
  }

  /** From the first task, or further back to fill the screen, up to now. */
  bars(s: Scale): Bar[] {
    const sums = new Map<Ms, number>(), now = this.start(this.today, s), from = this.start(this.first, s), out: Bar[] = []
    for (const d of this.all) { const at = this.start(d.at, s); sums.set(at, (sums.get(at) ?? 0) + d.n) }
    for (let i = 0; ; i++) {
      const at = later(now, s, -i)
      if (at < from && out.length >= LEAST) break
      out.push({ start: at, n: sums.get(at) ?? 0 })
    }
    return out.reverse()
  }
  /** How many of them there really are: what's before is only there to fill the width. */
  real(s: Scale) { const from = this.start(this.first, s); return this.bars(s).filter(b => b.start >= from).length }

  day(done: Ms) { return midnight(dayStart(done)) }
  count(day: Ms) { return this.all.find(d => d.at === day)?.n ?? 0 }
  /** When a bar's time ends: at 5:00 after its last day. */
  end(at: Ms, s: Scale) { return new Date(later(at, s, 1)).setHours(5, 0, 0, 0) }
  get lastWeek() { const from = later(this.today, "days", -6); return this.all.reduce((n, d) => n + (d.at >= from ? d.n : 0), 0) }
  get total() { return this.all.reduce((n, d) => n + d.n, 0) }
  /** A bar's projects; undefined: the one going on now. Of all projects, also when only one is shown. */
  projects(at: Ms | undefined, s: Scale) { const bar = at ?? this.start(this.today, s); return this.all.reduce((o, d) => this.start(d.at, s) === bar ? sum(o, d.projects) : o, {} as Record<string, number>) }

  /** Below a bar: "Thu" and "24"; a week's first day, "21" and "Dec"; "Dec" and the year. */
  label(at: Ms, s: Scale): [string, string] {
    const d = new Date(at), month = format({ month: "short" }, at)
    return s === "days" ? [format({ weekday: "short" }, at), `${d.getDate()}`] : s === "weeks" ? [`${d.getDate()}`, month] : [month, `${d.getFullYear()}`]
  }
  /** A day in the list: "Today", "Yesterday", "Tuesday, 22 December", with the year if it's another. */
  title(day: Ms): string {
    if (day === this.today) return tr("Today", "Сегодня")
    if (day === later(this.today, "days", -1)) return tr("Yesterday", "Вчера")
    return capital(format(new Date(day).getFullYear() === new Date(this.today).getFullYear() ? { weekday: "long", day: "numeric", month: "long" } : { day: "numeric", month: "long", year: "numeric" }, day))
  }
  name(at: Ms, s: Scale): string {
    const now = at === this.start(this.today, s)
    if (s === "days") {
      const day = dayMonth(at, true)
      return now ? tr(`Today, ${day}`, `Сегодня, ${day}`) : at === later(this.today, "days", -1) ? tr(`Yesterday, ${day}`, `Вчера, ${day}`) : capital(format({ weekday: "long", day: "numeric", month: "long" }, at))
    }
    if (s === "weeks") {
      const days = new Intl.DateTimeFormat(tongue, { day: "numeric", month: "long" }).formatRange(at, later(at, "days", 6))
      return now ? tr(`This week, ${days}`, `Эта неделя, ${days}`) : days
    }
    const month = format({ month: "long", year: "numeric" }, at)
    return now ? tr(`This month, ${month}`, `Этот месяц, ${month}`) : capital(month)
  }
  /** The last 14 days; today's is what the list says, the computer's days are asked for once a day. */
  lately(today: number) { return [...this.bars("days").slice(-14, -1).map(b => b.n), today] }
}

export type Page<T> = { rows: T[]; next?: string }
/** A list that comes page by page, the latest first. `E`: what comes with its first page besides. */
export class Pages<T extends { id: string }, E = undefined> extends Watched {
  rows: T[] = []
  extra: E | undefined
  /** Where the next page begins; "" at the end. */
  next = ""
  loaded = false
  problem = ""
  /** The next page didn't come. */
  failed = false
  private readonly why: (e: unknown) => string
  private get: (after: string) => Promise<Page<T> & { extra?: E }> = async () => ({ rows: [] })
  private turn = 0
  private getting = ""
  constructor(why: (e: unknown) => string) { super(); this.why = why }

  /** Another question: what's here stays till its answer comes. */
  ask(get: (after: string) => Promise<Page<T> & { extra?: E }>) { this.get = get; return this.load() }
  /** Back to nothing asked. */
  forget() { this.turn++; this.rows = []; this.extra = undefined; this.next = this.problem = this.getting = ""; this.loaded = this.failed = false; this.changed() }
  /** The first page anew. With `keep`, the older ones here stay if they go on from it. */
  async load(keep = false) {
    const mine = ++this.turn
    try {
      const p = await this.get("")
      if (mine !== this.turn) return
      const last = p.rows.at(-1), i = keep && last ? this.rows.findIndex(r => r.id === last.id) : -1
      if (i < 0 || i === this.rows.length - 1) this.next = p.next ?? ""
      this.rows = i < 0 ? p.rows : [...p.rows, ...this.rows.slice(i + 1)]
      this.extra = p.extra; this.loaded = true; this.problem = ""; this.failed = false; this.getting = ""
    } catch (e) {
      if (mine !== this.turn) return
      if (!this.rows.length) this.problem = this.why(e) // with rows here they stay, and it's asked again once the computer is back
    }
    this.changed()
  }
  async more() {
    const from = this.next, mine = this.turn
    if (!from || this.getting === from) return
    this.getting = from
    if (this.failed) { this.failed = false; this.changed() }
    try {
      const p = await this.get(from)
      if (mine !== this.turn) return
      const have = new Set(this.rows.map(r => r.id))
      this.rows = [...this.rows, ...p.rows.filter(r => !have.has(r.id))]; this.next = p.next ?? ""
    } catch { if (mine !== this.turn) return; this.failed = true }
    this.getting = ""; this.changed()
  }
}
/** Rows that follow each other, by day. */
export function byDay<T>(rows: T[], dayOf: (r: T) => Ms): { day: Ms; rows: T[] }[] {
  const out: { day: Ms; rows: T[] }[] = []
  for (const r of rows) { const day = dayOf(r), last = out.at(-1); if (last?.day === day) last.rows.push(r); else out.push({ day, rows: [r] }) }
  return out
}

// How they went (backend/task_stats.go). Times in ms; what would say what's usual is 0 or missing while too few are done.

export type Best = { n: number; day: string }
export type StatsRow = { name: string; n: number; work: number }
export type TaskStats = {
  since: string; done: number; total: number; queue: number; work: number; low: number; high: number; weeks?: { week: string; n: number; total: number }[]
  parts?: { queue: number; work: number; merge: number; you: number; other: number }; merge_since?: string; agents: number; clock: number; most: number
  best_done?: Best; best_hours?: Best; longest?: Best; asked: number; broke: number; reopened: number; projects?: StatsRow[]; models?: StatsRow[]
}
/** With fewer nothing is said of what's usual: as on the computer. */
export const ENOUGH = 10
export const tasksQuery = (what: string, o: Record<string, string | number | undefined>) => {
  const q = Object.entries(o).filter(([, v]) => v !== undefined && v !== "").map(([k, v]) => `${k}=${encodeURIComponent(v!)}`).join("&")
  return `/api/tasks/${what}${q && "?" + q}`
}
export const zone = () => Intl.DateTimeFormat().resolvedOptions().timeZone
