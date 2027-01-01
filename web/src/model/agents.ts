import { many, tr } from "./language.ts"
import { clock, dayMonth, type Ms, sameDay } from "./times.ts"

// The agents, their limits' windows, and the card over the list (Agents.kt, Agents.swift; docs/token-usage.md, docs/settings.md).

export type Engine = "claude" | "codex" | "opencode" | "antigravity"
export const engines: Engine[] = ["claude", "codex", "opencode", "antigravity"]
export const engineName: Record<Engine, string> = { claude: "Claude", codex: "Codex", opencode: "OpenCode", antigravity: "Antigravity" }
/** The program, as one looks for it on the computer. */
export const programName = (e: Engine) => e === "claude" ? "Claude Code" : engineName[e]
/** The subscriptions its work is counted under. */
export const poolsOf: Record<Engine, string[]> = { claude: ["Claude"], codex: ["Codex"], opencode: ["OpenCode Go"], antigravity: ["Antigravity · gemini", "Antigravity · others"] }
/** Whose a subscription is; OpenRouter was paid until Dec 31. */
export const paying = (pool: string): Engine | undefined => pool === "OpenRouter" ? "opencode" : engines.find(e => poolsOf[e].includes(pool))
/** Whose a model is, by its value. */
export function running(model: string): Engine {
  switch (model.includes(":") ? model.slice(0, model.indexOf(":")) : "") { case "or": case "go": return "opencode"; case "cx": return "codex"; case "ag": return "antigravity"; default: return "claude" }
}
/** Said wherever Antigravity can be picked (docs/engines.md). */
export const googleKeeps = () => tr("Google keeps these conversations, its people may read them, and they're used to improve its products. Better not for private code.",
  "Google хранит эти разговоры, их могут читать его сотрудники, и по ним улучшают его продукты. Для закрытого кода лучше не брать.")

/** A window of a subscription's limit with the computer's forecast (docs/protocol.md, Limits). Times in unix seconds. */
export type LimitWindow = {
  pool: string; group?: string; used: number; resets?: number; minutes?: number; state?: string; ends?: number; lately?: number; slower?: boolean; old?: number
  /** The ceiling for tasks, in percent. */ cap?: number; /** When it was measured. */ at?: number
}

/** As it is now, if nothing was heard since: the computer sends it only when it changes. */
export function windowAt(w: LimitWindow, now: Ms): LimitWindow {
  const t = now / 1000
  const s = w.resets && w.resets <= t ? "over" : w.used >= 1 ? "full" : w.state !== undefined && w.old !== undefined && t > w.old ? "stale" : w.state === "held" && w.ends !== undefined && w.ends <= t ? "paced" : w.state
  return s === w.state ? w : { ...w, state: s, ends: undefined, lately: undefined, slower: false }
}
/** Undefined once it has reset: the number was the old window's. */
export const known = (w: LimitWindow) => w.state === "over" ? undefined : w.used
export const isShort = (w: LimitWindow) => (w.minutes ?? 300) < 24 * 60
/** Everybody's, not one model's own. */
export const isCommon = (w: LimitWindow) => !w.group
export const resetsAt = (w: LimitWindow): Ms | undefined => w.resets && w.resets > 0 ? w.resets * 1000 : undefined
export const isUnused = (w: LimitWindow) => w.state === "unused" || w.state === "over" || w.state === undefined && w.used <= 0
/** How much it asks to be looked at: 4 used up, 3 ends too early, 2 may end, 1 is close. */
export function trouble(w: LimitWindow): number {
  switch (w.state) { case "full": return 4; case "short": return w.slower ? 2 : 3; case "tight": return w.lately === undefined ? 1 : 2; default: return w.lately === undefined ? 0 : 2 }
}
/** There's enough till the reset, also where only because the tasks are held back. */
export const lasts = (w: LimitWindow) => ["lasts", "held", "paced", "stops", "capped"].includes(w.state ?? "")
const MINT = "var(--accent)", YELLOW = "var(--yellow)", PINK = "var(--attention)", MUTED = "var(--muted)"
export const windowColor = (w: LimitWindow) => trouble(w) >= 3 ? PINK : trouble(w) > 0 || w.state === "capped" ? YELLOW : MINT
/** Without a forecast a ring alone has to warn. */
const ringColor = (w: LimitWindow) => trouble(w) > 0 || lasts(w) ? windowColor(w) : w.used >= 0.8 ? PINK : isShort(w) && w.used >= 0.5 ? YELLOW : MINT
export const windowTint = (w: LimitWindow) => trouble(w) > 0 ? windowColor(w) : MUTED

export function windowName(w: LimitWindow): string {
  const long = w.minutes === 300 ? tr("5 hours", "5 часов") : w.minutes === 1440 ? tr("Day", "День") : w.minutes === 10080 ? tr("Week", "Неделя") : w.minutes === 43200 ? tr("Month", "Месяц") : ""
  return [long, w.group].filter(Boolean).join(" · ") || tr("Limit", "Лимит")
}
/** For a small place. */
function windowTag(w: LimitWindow): string {
  const d = Math.floor((w.minutes ?? 0) / 1440)
  return d === 7 ? tr("wk", "нед.") : d >= 28 ? tr("mo", "мес.") : tr(`${d} d`, `${d} дн`)
}
export const percent = (x: number) => { const p = Math.max(0, x) * 100; return p > 0 && p < 1 ? "<1%" : `${Math.round(p)}%` }

/** The window of a subscription to show: with the most trouble, else the longest that's being spent. */
export const mainWindow = (all: LimitWindow[]): LimitWindow | undefined => most(all, w => [trouble(w), isUnused(w) ? 0 : 1, w.minutes ?? 0])
function most<T>(all: T[], by: (x: T) => number[]): T | undefined {
  let best: T | undefined, high: number[] = []
  for (const x of all) { const b = by(x), i = b.findIndex((n, i) => n !== high[i]); if (best === undefined || i >= 0 && b[i] > high[i]) { best = x; high = b } }
  return best
}

/** An agent as the computer found it, with what's used of its limits: a pool for each limit of its own (Antigravity has two). */
export type Agent = { engine: Engine; state: string; metered: boolean; pools: LimitWindow[][]; plan?: string; signInEnds?: Ms; program?: string }
export const isReady = (a: Agent) => a.state === "ready"
/** All four, in one order, as they are now; one the computer hasn't told of is "unknown". `rest`: of the list. */
export function agentsOf(rest: Record<string, any>, now: Ms): Agent[] {
  const windows = (Array.isArray(rest.forecast) ? rest.forecast : []).filter((w: any) => typeof w?.pool === "string" && typeof w.used === "number").map((w: LimitWindow) => windowAt(w, now))
  return engines.map(engine => {
    const a = (Array.isArray(rest.agents) ? rest.agents : []).find((a: any) => a?.id === engine), metered = a?.metered === true
    return {
      engine, state: a?.state ?? "unknown", metered, pools: metered ? [] : poolsOf[engine].map(p => windows.filter((w: LimitWindow) => w.pool === p)).filter(p => p.length),
      plan: a?.plan ? a.plan.slice(0, 1).toUpperCase() + a.plan.slice(1) : undefined, signInEnds: a?.signin_ends, program: a?.program,
    }
  })
}
/** Its sign-in ends in days: by which day. */
export const endsSoon = (a: Agent, now: Ms) => a.signInEnds && isReady(a) && a.signInEnds - now < 6 * 86400_000 ? a.signInEnds : undefined

// The card over the list

/** A ring: how much is used of an agent's session, or of a longer window that would stop it sooner. */
export type Part = { of?: LimitWindow; color: string }
export type Gauge = { engine: Engine; parts: Part[]; metered: boolean }
const used = (p?: Part) => p?.of && known(p.of)
const part = (of?: LimitWindow): Part => ({ of, color: of ? ringColor(of) : MINT })
function partOf(windows: LimitWindow[]): Part {
  const all = windows.filter(isCommon), session = all.find(isShort), long = most(all.filter(w => !isShort(w) && known(w) !== undefined), w => [w.used])
  return part(long && (!session || long.used >= 0.8 && long.used > (known(session) ?? 0)) ? long : session && known(session) !== undefined ? session : undefined)
}
/** In a chat's head (LimitRing.swift): the limit its model goes by. */
export function chatPart(agents: Agent[], engine: Engine, model: string): Part {
  const pool = engine === "antigravity" && !model.startsWith("ag:gemini") ? poolsOf[engine][1] : poolsOf[engine][0]
  const all = (agents.find(a => a.engine === engine)?.pools.find(p => p[0].pool === pool) ?? []).filter(isCommon)
  return part(all.find(w => w.state === "full") ?? all[0])
}
const gaugeOf = (a: Agent): Gauge => ({ engine: a.engine, parts: a.pools.length ? a.pools.map(partOf) : [part()], metered: a.metered })
const worst = (g: Gauge) => most(g.parts, p => [used(p) ?? -1])
export const gaugeColor = (g: Gauge) => { const p = worst(g); return used(p) === undefined ? MUTED : p!.color === MINT ? "var(--text)" : p!.color }
export const gaugeInside = (g: Gauge) => { const n = used(worst(g)); return g.metered ? "API" : n === undefined ? "—" : `${Math.round(n * 100)}%` }
/** Which window it is, when it isn't the session. */
export const partTag = (p?: Part) => p?.of && !isShort(p.of) ? windowTag(p.of) : ""
export const gaugeTag = (g: Gauge) => partTag(worst(g))

export type Line = { text: string; color: string }
export type Cell = { gauge: Gauge; title: string; lines: Line[] }
export type UsageCard = { /** Connected to the computer, but can't work yet. */ out: string[]; gauges: Gauge[]; /** Empty with four: they have the rings and their names alone. */ cells: Cell[]; verdict: Line }

/** A ring for each agent that's ready; with fewer than four, words beside them. `agents`: as they are now. */
export function usageCard(agents: Agent[], now: Ms): UsageCard {
  const ready = agents.filter(isReady), gauges = ready.map(gaugeOf), quiet = (text: string): Line => ({ text, color: MUTED })
  const brief = (w: LimitWindow): Line => ({ text: `${windowName(w)} ${percent(w.used)}`, color: windowTint(w) })
  const at = (t: Ms, w: LimitWindow) => isShort(w) || sameDay(t, now) ? clock(t) : dayMonth(t)
  const reset = (w: LimitWindow): Line | undefined => {
    if (w.state === "over") return quiet(tr("has reset", "сбросился"))
    if (isUnused(w) && isShort(w)) return quiet(tr("not being used", "не тратится"))
    const t = resetsAt(w)
    return t ? quiet(tr("resets ", "сброс ") + at(t, w)) : undefined
  }
  /** When it runs out, if that's before the reset. */
  const ends = (w: LimitWindow): Line | undefined => {
    if (w.state === "full") return
    const t = w.state === "short" ? w.ends : w.lately, color = windowTint(w)
    if (t) return { text: tr("runs out ", "кончится ") + (t * 1000 - now < 60_000 ? tr("any minute", "вот-вот") : "~" + at(t * 1000, w)), color }
    return w.state === "tight" ? { text: tr("barely lasts", "впритык"), color } : undefined
  }
  const left = (w: LimitWindow): Line | undefined => {
    const t = resetsAt(w), m = t ? Math.floor((t - now) / 60_000) : 0, h = Math.floor(m / 60), r = m % 60, d = Math.round(m / 1440)
    if (w.state === "over" || isUnused(w) && isShort(w) || m <= 0) return
    return quiet(m < 60 ? tr(`in ${m} min`, `через ${m} мин`) : m < 1440 ? tr(`in ${h} h ${r} min`, `через ${h} ч ${r} мин`) : m < 2880 ? tr(`in ${h} h`, `через ${h} ч`) : tr(`in ${d} days`, "через " + many(d, "день", "дня", "дней")))
  }
  /** When the ring's window resets, and how much of the one that isn't in the ring is used. */
  const about = (p: Part, windows: LimitWindow[]): Line[] => {
    const other = most(windows.filter(w => w !== p.of && known(w) !== undefined && (isCommon(w) || trouble(w) > 0)), w => [trouble(w), w.used]), w = p.of
    if (!w) return [other ? brief(other) : quiet(tr("not known yet", "пока неизвестно"))]
    const t = resetsAt(w)
    return some(isShort(w) ? reset(w) : quiet(windowName(w) + (t ? tr(", till ", ", до ") + dayMonth(t) : "")), other && brief(other))
  }
  const only = (a: Agent, g: Gauge): Cell[] => {
    if (g.metered) return [{ gauge: g, title: tr("Paid by use", "Оплата по расходу"), lines: [quiet(tr("An API key, without a plan's limits", "Ключ API, без лимитов подписки"))] }]
    if (a.pools.length > 1) return a.pools.map(p => { const x = partOf(p); return { gauge: { engine: a.engine, parts: [x], metered: false }, title: p[0].pool.endsWith("others") ? "Claude / GPT" : "Gemini", lines: about(x, p) } })
    // A model's own week only when it's what won't last: the head speaks of it then
    const windows = (a.pools[0] ?? []).filter(w => isCommon(w) || trouble(w) > 0).sort((a, b) => (a.minutes ?? 0) - (b.minutes ?? 0)).slice(0, 3)
    if (!windows.length) return [{ gauge: g, title: tr("Limits not known yet", "Лимиты пока неизвестны"), lines: a.engine === "opencode" ? [] : [quiet(tr("They come with its first answers", "Появятся с первыми ответами"))] }]
    return windows.map(w => ({ gauge: { engine: a.engine, parts: [part(w)], metered: false }, title: windowName(w), lines: windows.length > 2 ? some(ends(w) ?? reset(w) ?? left(w)) : some(reset(w), ends(w) ?? left(w)) }))
  }
  const cell = (g: Gauge, a: Agent): Cell => {
    const w = worst(g)!
    return { gauge: g, title: engineName[g.engine], lines: g.metered ? [quiet(tr("paid by use", "по расходу"))]
      : g.parts.length > 1 && ready.length < 3 ? ["Gemini", "Claude"].map((name, i) => { const p = g.parts[i], n = used(p); return { text: `${name} ${n === undefined ? "—" : percent(n)}`, color: p.color === MINT ? MUTED : p.color } })
      : about(w, a.pools.find(p => p.includes(w.of!)) ?? a.pools[0] ?? []) }
  }
  return {
    out: agents.filter(a => ["signed_out", "no_plan", "closed"].includes(a.state)).map(a => programName(a.engine)), gauges, verdict: inShort(ready),
    cells: ready.length >= 4 ? [] : ready.length === 1 ? only(ready[0], gauges[0]) : ready.map((a, i) => cell(gauges[i], a)),
  }
}
const some = <T,>(...all: (T | undefined)[]) => all.filter(x => x !== undefined) as T[]

/** Whether the limits last, in two or three words. */
function inShort(ready: Agent[]): Line {
  const at = (...levels: number[]) => ready.filter(a => a.pools.length && levels.includes(Math.max(...a.pools.flat().map(trouble)))).map(a => engineName[a.engine])
  const who = (n: string[]) => n.length === 1 ? n[0] : `${n.length}`, full = at(4), short = at(3), may = at(1, 2)
  const v: Line = full.length ? { text: tr("Used up: ", "Закончился: ") + who(full), color: PINK } : short.length ? { text: tr("Won't last: ", "Не хватит: ") + who(short), color: PINK }
    : may.length ? { text: tr("Barely lasts: ", "Впритык: ") + who(may), color: YELLOW } : { text: ready.some(a => a.pools.flat().some(lasts)) ? tr("Limits will last", "Лимитов хватит") : "", color: MUTED }
  // An only agent's name has no place at the rings, they are its windows
  const name = ready.length === 1 ? engineName[ready[0].engine] : ""
  return !name || v.text.includes(name) ? v : { ...v, text: v.text ? `${name}: ${v.text.slice(0, 1).toLowerCase()}${v.text.slice(1)}` : name }
}
