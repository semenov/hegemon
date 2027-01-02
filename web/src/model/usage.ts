import { taskNames } from "./names.ts"
import { type Agent, type Engine, isCommon, isReady, isShort, isUnused, known, lasts, type LimitWindow, mainWindow, percent, resetsAt, trouble, windowName } from "./agents.ts"
import { decimal, many, saidMessage, tr } from "./language.ts"
import type { List } from "./lists.ts"
import { modelName, type ModelInfo } from "./models.ts"
import { clock, dayTime, far, inTime, type Ms } from "./times.ts"

// What the agents use, and whether their limits last (Usage.kt, UsageView.swift; docs/token-usage.md, docs/pace.md).

/** `known`: how many of the `n` calls told that number. */
export type UsageRow = { name: string; n: number; values: Record<string, number>; known: Record<string, number> }
export type UsageReport = { since: Ms; /** Some records were lost. */ gap?: boolean; more?: boolean; total: UsageRow; service?: UsageRow; rows: UsageRow[] }
const rowOf = (r: any): UsageRow => ({ name: String(r?.name ?? ""), n: r?.n ?? 0, values: r?.values ?? {}, known: r?.known ?? {} })
export const reportOf = (b: any): UsageReport => ({ since: b?.since ?? 0, gap: !!b?.gap, more: !!b?.more, total: rowOf(b?.total), service: b?.service ? rowOf(b.service) : undefined, rows: (b?.rows ?? []).map(rowOf) })

/** 850, 1.2K, 317K, 1.2M, 125M, 1.2B: nobody reads ten digits. */
export function amount(x: number): string {
  const n = Math.max(0, x), one = (x: number) => decimal(x.toFixed(1).replace(/\.0$/, "")), whole = (x: number) => `${Math.round(x)}`
  const thousand = tr("K", "\u00A0тыс."), million = tr("M", "\u00A0млн"), billion = tr("B", "\u00A0млрд")
  return n < 1_000 ? whole(n) : n < 9_950 ? one(n / 1e3) + thousand : n < 999_500 ? whole(n / 1e3) + thousand : n < 99_950_000 ? one(n / 1e6) + million : n < 999_500_000 ? whole(n / 1e6) + million : one(n / 1e9) + billion
}
export const usd = (x: number) => x === 0 ? "$0.00" : x < 0.0001 ? "< $0.0001" : "$" + x.toFixed(x < 0.01 ? 4 : 2)
export function compact(r: UsageRow, key: string): string {
  const x = r.values[key], money = key === "usd" || key === "estimate"
  return x === undefined ? "—" : money ? usd(x) : (r.known[key] !== r.n ? "≥ " : "") + amount(x)
}
export const share = (part: number, total: number) => total <= 0 || part <= 0 ? "0%" : percent(part / total)

/** What the usage is told by; "" is all there is. */
export type Axis = "" | "pool" | "model" | "project" | "task" | "chat" | "purpose"
export const axes: Axis[] = ["", "pool", "model", "project", "task"]
export const periods = [1, 7, 30, 0]
export function usagePath(by: Axis, days: number, axis: Axis = "", name = "", offset = 0) {
  return `/api/tasks/usage?${new URLSearchParams({ by, days: `${days}`, offset: `${offset}`, tz: Intl.DateTimeFormat().resolvedOptions().timeZone, ...(axis ? { [axis]: name } : {}) })}`
}
/** What a page of one shows. */
export function partsOf(axis: Axis): Axis[] {
  switch (axis) { case "pool": return ["model", "project"]; case "project": return ["task", "model", "purpose"]; case "task": return ["model", "purpose"]; case "model": return ["project", "task"]; default: return ["pool", "purpose", "chat"] }
}
export function axisName(axis: Axis): string {
  switch (axis) {
    case "model": return tr("Models", "Модели")
    case "project": return tr("Projects", "Проекты")
    case "task": return tr("Tasks", "Задачи")
    case "chat": return tr("Chats", "Чаты")
    case "purpose": return tr("Purpose", "Назначение")
    default: return tr("Subscriptions", "Подписки")
  }
}
export const periodName = (days: number) => days === 1 ? tr("Today", "Сегодня") : days === 7 ? tr("7 days", "7 дней") : days === 30 ? tr("30 days", "30 дней") : tr("All time", "Всё время")
/** A subscription where its agent is named already. */
export const groupName = (pool: string) => pool === "Antigravity · others" ? "Claude / GPT" : pool === "Antigravity · gemini" ? "Gemini" : pool

export function usageLabel(axis: Axis, value: string, list: List | undefined, models: ModelInfo[] | undefined): string {
  if (value === "@none") return axis === "task" ? tr("Chats, not tasks", "Чаты, не задачи") : axis === "chat" ? tr("Not from a chat", "Не из чатов") : tr("Unspecified", "Не указано")
  switch (axis) {
    case "project": return value === "@hq" ? tr("General chat", "Общий чат") : value === "@topics" ? tr("Topics", "Темы") : value
    case "chat": {
      const row = list?.row(value), task = list?.tasks.rows.find(t => t.room === value)?.key
      return row ? saidMessage(row.title) || row.project || tr("General chat", "Общий чат") : task ? `◆ ${taskNames.of(task) ?? task}` : value.slice(0, 8)
    }
    case "task": return list?.tasks.rows.find(t => t.key === value)?.title || (taskNames.of(value) ?? value)
    case "model": return modelName(models, value)
    case "pool": return value.startsWith("Antigravity · ") ? `Antigravity · ${groupName(value)}` : value
    case "purpose": switch (value) {
      case "check": return tr("Service · pending questions", "Служебные · проверка вопросов")
      case "resume": return tr("Service · resuming", "Служебные · возобновление")
      case "events": case "tasks": return tr("Service · task events", "Служебные · события задач")
      case "script": return tr("Service · scripts", "Служебные · скрипты")
      case "name": return tr("Service · project names", "Служебные · названия проектов")
      case "title": return tr("Service · topic titles", "Служебные · заголовки тем")
      case "description": return tr("Service · descriptions", "Служебные · описания")
      case "compact": return tr("Service · compaction", "Служебные · сжатие")
      case "gate": return tr("Service · permissions", "Служебные · разрешения")
      case "ask": return tr("Service · requests from chats", "Служебные · запросы из чатов")
      case "news": return tr("Service · replies from chats", "Служебные · ответы из чатов")
      case "task": return tr("Task work", "Работа над задачами")
      case "topic": return tr("Topics", "Темы")
      default: return tr("Chat", "Переписка")
    }
    default: return value
  }
}

// The computer's forecast in words

const hour = (s: number, now: Ms) => dayTime(Math.round(s / 3600) * 3600_000, now)
function span(s: number): string {
  const m = Math.round(s / 60), h = Math.round(s / 3600), d = Math.round(s / 86400)
  return m < 60 ? tr(`${m} min`, `${m} мин`) : h < 48 ? tr(`${h} h`, `${h} ч`) : tr(`${d} days`, many(d, "день", "дня", "дней"))
}

/** Its name where there's room, over a bar. */
export function windowTitle(w: LimitWindow): string {
  const d = Math.floor((w.minutes ?? 0) / 1440), h = Math.max(1, Math.round((w.minutes ?? 300) / 60))
  // OpenCode Go's longest is the billing month, Codex's a plain number of days
  const s = isShort(w) ? tr(`${h}-hour limit`, "Лимит на " + many(h, "час", "часа", "часов")) : d === 7 ? tr("This week", "Эта неделя") : d > 7 && w.pool === "OpenCode Go" ? tr("This month", "Этот месяц") : tr(`${d} days`, many(d, "день", "дня", "дней"))
  return isCommon(w) ? s : `${s}, ${w.group!.slice(0, 1).toUpperCase()}${w.group!.slice(1)}`
}

export function windowWords(w: LimitWindow, now: Ms): string {
  const resets = w.resets ?? 0, at = resets > 0 ? dayTime(resets * 1000, now) : "", end = w.ends ?? resets, till = dayTime(end * 1000, now), cap = w.cap ?? 100, about = hour(end, now), measured = dayTime((w.at ?? 0) * 1000, now)
  const last = w.lately === undefined ? undefined : hour(w.lately, now), pace = last && tr(`At the pace of the last day it runs out around ${last}`, `В темпе последних суток закончится около ${last}`)
  switch (w.state) {
    case "full": return at ? tr(`Used up, resets ${at}`, `Закончился, сброс ${at}`) : tr("Used up", "Закончился")
    case "short": {
      // To the hour, or ten minutes when it's soon: it isn't known better
      const left = end - now / 1000, step = left < 5 * 3600 ? 600 : 3600, about = dayTime(Math.round(end / step) * step * 1000, now), before = span(resets - end)
      return (left < 60 ? tr("Runs out any minute", "Вот-вот закончится") : tr(`Runs out around ${about}, ${before} before it resets`, `Закончится около ${about}, за ${before} до сброса`))
        + (w.slower ? tr(". At the pace of the last day it lasts", ". В темпе последних суток хватит") : "")
    }
    case "tight": return pace ?? tr(`Just about lasts until it resets ${at}`, `Хватит впритык до сброса ${at}`)
    case "lasts": return pace ?? tr(`Lasts until it resets ${at}`, `Хватит до сброса ${at}`)
    case "held": return tr(`New tasks wait till about ${till}: it's used faster than evenly`, `Новые задачи ждут примерно до ${till}: лимит тратится быстрее ровного темпа`)
    case "paced": return tr(`Tasks are held back so that it lasts until it resets ${at}`, `Задачи придерживаются, чтобы хватило до сброса ${at}`)
    case "stops": return tr(`At this pace tasks pause at ${cap}% around ${about}, the rest is for chats`, `В этом темпе задачи встанут на ${cap}% около ${about}, остальное для чатов`)
    case "capped": return tr(`Tasks have reached ${cap}% and wait for the reset ${at}. Chats go on`, `Задачи дошли до ${cap}% и ждут сброса ${at}. Чаты работают`)
    case "unused": return tr("Not being used", "Не тратится")
    case "early": return tr(`Too early to say, resets ${at}`, `Рано судить, сброс ${at}`)
    case "stale": return tr(`Measured ${measured}, too old for a forecast`, `Замер ${measured}, для прогноза устарел`)
    case "over": return tr("Has reset, not measured since", "Сбросился, нового замера нет")
    default: return at ? tr(`Resets ${at}`, `Сброс ${at}`) : ""
  }
}
/** When it resets, in a line of its own, where `windowWords` leave it out. */
export function windowReset(w: LimitWindow, now: Ms): string | undefined {
  const at = resetsAt(w)
  if (!at || w.state === "over" || w.state === "unused" && isShort(w)) return // the 5 hours haven't begun
  if (w.state === undefined || ["full", "early", "unknown", "paced", "capped"].includes(w.state) || ["lasts", "tight"].includes(w.state) && w.lately === undefined) return
  return isShort(w) ? tr("Resets at ", "Сброс в ") + clock(at) + inTime(at, now) : tr("Resets ", "Сброс: ") + far(at, now)
}
/** How long till then, after the words that name the reset themselves. */
export function windowSoon(w: LimitWindow, now: Ms): string {
  const at = resetsAt(w)
  return at && isShort(w) && w.state !== "over" && w.state !== "unused" && windowReset(w, now) === undefined ? inTime(at, now) : ""
}
/** "5 hours 7%, resets 03:50": in a line with others. */
export function windowBrief(w: LimitWindow, now: Ms): string {
  const used = known(w), name = windowName(w)
  if (used === undefined) return `${name} —`
  const at = used > 0 && resetsAt(w) ? dayTime(resetsAt(w)!, now) : ""
  return `${name} ${percent(used)}${at && tr(`, resets ${at}`, `, сброс ${at}`)}`
}

/** The agents on the page: in which order, and in a line whether their limits last. `all`: as they are now. */
export function agentsNow(all: Agent[]) {
  // First who has to be signed in, then by the limits' trouble, then who only lacks a subscription: that may be on purpose
  const order = (a: Agent) => a.state === "signed_out" || a.state === "closed" ? 0 : isReady(a) ? 10 - Math.max(0, ...a.pools.flat().map(trouble)) : 20
  const here = all.filter(a => a.state !== "absent").sort((a, b) => order(a) - order(b)), ready = here.filter(isReady)
  return { here, absent: all.filter(a => a.state === "absent"), /** They've been looked for. */ known: ready.length > 0 || all.every(a => a.state !== "unknown"), verdict: verdict(ready) }
}
function verdict(ready: Agent[]): { text: string; color: string } {
  if (!ready.length) return { text: tr("No agent can work yet", "Пока ни один агент не может работать"), color: "var(--attention)" }
  const main = ready.flatMap(a => a.pools).map(p => mainWindow(p)!), names = (low: number, high: number) => main.filter(w => trouble(w) >= low && trouble(w) <= high).map(w => usageLabel("pool", w.pool, undefined, undefined)).join(", ")
  const full = names(4, 4), short = names(3, 3), may = names(1, 2)
  return full ? { text: tr(`Used up: ${full}`, `Лимит закончился: ${full}`), color: "var(--attention)" } : short ? { text: tr(`Won't last until the reset: ${short}`, `Не хватит до сброса: ${short}`), color: "var(--attention)" }
    : may ? { text: tr(`May not last until the reset: ${may}`, `Может не хватить до сброса: ${may}`), color: "var(--yellow)" }
    : { text: main.some(lasts) ? tr("The limits will last", "Лимитов хватит") : tr("Agents", "Агенты"), color: "var(--text)" }
}
/** Nothing of it is being spent. */
export const isIdle = (p: LimitWindow[]) => p.every(isUnused)

// How much of it the tasks may use

/** `even`: new ones wait while more is used than the time passed allows. `cap`: the percent of the week or month at which they stand. */
export type TaskPace = { even?: boolean; cap?: number }
export const ceilingOf = (p: TaskPace) => p.cap && p.cap > 0 && p.cap < 100 ? p.cap : undefined
export const capSteps = (now?: number) => [...new Set([100, 90, 80, 70, 60, 50, 40, 30, 20, 10, ...(now ? [now] : [])])].sort((a, b) => b - a)
export const capName = (n: number) => n === 100 ? tr("None", "Нет") : `${n}%`
/** What the percent is of; undefined where there's no week or month to go by. */
export function paceSpan(windows: LimitWindow[]): string | undefined {
  const days = windows.map(w => Math.floor((w.minutes ?? 0) / 1440)), week = days.some(d => d >= 2 && d < 28), month = days.some(d => d >= 28)
  return week && month ? tr("the week and the month", "недели и месяца") : week ? tr("the week", "недели") : month ? tr("the month", "месяца") : undefined
}

// What to do in a terminal there with an agent that can't work yet

/** A new Mac's PATH doesn't have the folder the agents' installers put them into. */
export function signIn(a: Agent, linux: boolean): string {
  const line = { claude: "claude auth login", codex: linux ? "codex login --device-auth" : "codex login", opencode: linux ? "opencode auth login opencode" : "opencode auth login", antigravity: linux ? "agy login --no-browser" : "agy" }[a.engine]
  return a.program ? [a.program, ...line.split(" ").slice(1)].join(" ") : line
}
export function engineAbout(e: Engine): string {
  switch (e) {
    case "claude": return tr("Anthropic's agent, on a Claude subscription.", "Агент Anthropic, по подписке Claude.")
    case "codex": return tr("OpenAI's agent, on a ChatGPT plan.", "Агент OpenAI, по подписке ChatGPT.")
    case "opencode": return tr("An open agent with many models, on the OpenCode Go subscription.", "Открытый агент со многими моделями, по подписке OpenCode Go.")
    case "antigravity": return tr("Google's agent, with a Google account.", "Агент Google, с аккаунтом Google.")
  }
}
/** The command, and the page that tells how. */
export const installing: Record<Engine, [string, string]> = {
  claude: ["curl -fsSL https://claude.ai/install.sh | bash", "https://code.claude.com/docs/en/setup"], codex: ["curl -fsSL https://chatgpt.com/codex/install.sh | sh", "https://learn.chatgpt.com/docs/codex/cli"],
  opencode: ["curl -fsSL https://opencode.ai/v2/install | bash", "https://opencode.ai/docs/"], antigravity: ["curl -fsSL https://antigravity.google/cli/install.sh | bash", "https://antigravity.google/download"],
}
