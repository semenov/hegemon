import type { Queue } from "./inbox.ts"
import { running as runs } from "./agents.ts"
import { isBusy } from "./items.ts"
import { said, tr } from "./language.ts"
import type { ChatRow } from "./lists.ts"
import { doer, pausedTill, type PaceWait, type Stage, standing, statusOf, type Todo, toMerge } from "./tasks.ts"
import { clock, dayTime, format, type Ms, sameDay } from "./times.ts"

// How a project's tasks start, in words: TaskList.swift, AtOnce.swift, Schedules.swift.

export const together = (q?: Queue) => q?.at_once ?? 1

/** The next ones wait for the server to restart onto a new version: what for, and till when at most. */
export const heldBy = (q: Queue | undefined, now: Ms) => q?.on && q.hold && q.hold.until > now ? q.hold : undefined
export function holdWords(h: { for?: string[]; until: number }): string {
  const first = h.for?.[0], more = (h.for?.length ?? 0) - 1, by = clock(h.until)
  if (!first) return tr("Lunokod is restarting onto a new version. The next ones start right after, in a minute at most.", "Lunokod переходит на новую версию. Следующие начнутся сразу после этого, самое большее через минуту.")
  const what = more === 0 ? tr(`“${first}”`, `«${first}»`) : tr(`“${first}” and ${more} more`, `«${first}» и ещё ${more}`)
  return tr(`To restart onto its new version, Lunokod waits for ${what}. The next ones start after that, at ${by} at the latest.`, `Чтобы перейти на новую версию, Lunokod ждёт ${what}. Следующие начнутся после этого, самое позднее в ${by}.`)
}

function paceWords(p: PaceWait): string {
  if (!p.until) return tr("The limit is being used a little faster than evenly, so new tasks start one at a time, the projects in turn.", "Лимит тратится чуть быстрее, чем нужно для ровного темпа. Новые задачи начинаются по одной, проекты по очереди.")
  const till = dayTime(p.until)
  return (p.used !== undefined && p.due !== undefined ? tr(`${p.used}% is used, at an even pace it would be ${p.due}%. `, `Потрачено ${p.used}%, при ровном темпе было бы ${p.due}%. `) : "")
    + tr(`New tasks go on by themselves at about ${till}.`, `Новые задачи пойдут сами примерно в это время: ${till}.`)
}
const atCeiling = (cap: number, agent: string | undefined, at: string) => {
  const en = agent ? agent + " " : "", ru = agent ? " " + agent : ""
  return tr(`Tasks have used the ${cap}% of the ${en}limit you left them. They go on by themselves at ${at}.`, `Задачи дошли до вашего потолка: ${cap}% лимита${ru}. Пойдут дальше сами: ${at}.`)
}

/** Under the switch: what happens now. */
export function autoNote(q: Queue | undefined, open: Todo[], now: Ms): string {
  if (q?.on) {
    if (q.pace && (!q.pace.until || q.pace.until > now)) return paceWords(q.pace)
    if (q.until && q.until > now) {
      const at = dayTime(q.until)
      if (q.cap !== undefined) return atCeiling(q.cap, undefined, at)
      if (q.spare !== undefined) return tr(`${q.spare}% of the agent's limit is left, kept for your chats. They go on by themselves at ${at}.`, `Осталось ${q.spare}% лимита агента, они для ваших чатов. Пойдут дальше сами: ${at}.`)
      if (q.jobs) return tr(`The agent's limit is used up. They go on by themselves at ${at}.`, `Лимит агента исчерпан. Пойдут дальше сами: ${at}.`)
      return tr(`Waiting until ${at}, then they go on.`, `Ждут до ${at}, потом пойдут дальше.`)
    }
    const t = open.find(t => t.running && (t.until ?? 0) > now) // it keeps its place, so no other is next
    if (t) {
      const till = dayTime(t.until!), agent = doer(t)
      if (t.spare === undefined) return tr(`The agent's limit is used up. They go on by themselves at ${till}.`, `Лимит агента исчерпан. Пойдут дальше сами: ${till}.`)
      if (t.cap !== undefined) return atCeiling(t.cap, agent, till)
      return tr(`${t.spare}% of the ${agent} limit is left, kept for your chats. Its tasks go on by themselves at ${till}.`, `Осталось ${t.spare}% лимита ${agent}, они для ваших чатов. Его задачи пойдут дальше сами: ${till}.`)
    }
  }
  if (q?.behind) return tr(`The next one waits for what runs in the chat: ${said(q.behind)}`, `Следующая ждёт того, что работает в чате: ${said(q.behind)}`)
  const held = heldBy(q, now)
  if (held) return holdWords(held)
  if (q?.on) {
    if (together(q) > 1) return tr("They start by themselves.", "Запускаются сами.")
    return tr("They start by themselves, one after another.", "Запускаются сами, по одной.") + (q.jobs ? tr(" Those that change no files go beside them.", " Те, что не меняют файлы, идут рядом.") : "")
  }
  if (q?.why) return tr(`Stopped: ${said(q.why)}`, `Остановлены: ${said(q.why)}`)
  return tr("On hold. You start each one yourself.", "На паузе. Каждую запускаете вы.")
}

/** Why fewer go than may, though others wait. */
export function fewWords(q: Queue | undefined, open: Todo[]): string | undefined {
  const t = together(q) > 1 && q?.few && open.find(t => t.id === q.few!.task)
  if (!t) return
  const it = t.key ?? tr(`“${t.title}”`, `«${t.title}»`)
  return q!.few!.why === "alone" ? tr(`${it} goes alone. The others start after it.`, `${it} идёт одна. Остальные начнутся после неё.`)
    : q!.few!.why === "next" ? tr(`Next is ${it}, and it goes alone: it starts when nothing else is being done.`, `Следующая ${it}, она идёт одна: начнётся, когда закончатся те, что в работе.`) : undefined
}

/** Under a task's own switch: what happens to it, and why it waits. `startable`: it can be begun now from the page's menu. */
export function startNote(t: Todo, q: Queue | undefined, open: Todo[], now: Ms, startable: boolean): string {
  if (!t.auto) return tr("You start it yourself.", "Запускаете её вы.")
  const held = heldBy(q, now)
  if (held) return holdWords(held) + (held.for?.length && startable ? tr(" You can start this one now from the ••• menu.", " Эту можно начать сейчас из меню •••.") : "")
  if (!q?.on) return tr("Starts by itself once auto-start is on for the project.", "Начнётся сама, когда в проекте включат автозапуск.")
  // Not for one that goes beside them, nor for the one it's about; the key in one piece
  const few = q.few?.task === t.id || t.readonly ? undefined : fewWords(q, open)?.replaceAll("-", "\u2011")
  return [tr("Starts by itself, in its turn.", "Начнётся сама, в свою очередь."), few].filter(Boolean).join(" ")
}

/** What may be chosen of how one is done that hasn't begun: whether it goes on from the one before, changes files, goes by itself. */
export type Way = "follows" | "readonly" | "alone"
export const goesAlone = (t: Todo, q?: Queue) => statusOf(t) === "new" && !toMerge(t) && t.alone !== undefined && !t.readonly && together(q) > 1
export function waysOf(t: Todo, open: Todo[], q?: Queue): Way[] {
  if (statusOf(t) !== "new" || !open.some(x => x.id === t.id)) return []
  const first = open.find(x => statusOf(x) !== "needs_you")
  return [...(first?.id !== t.id || t.follows ? ["follows" as const] : []), ...(!toMerge(t) && t.readonly !== undefined ? ["readonly" as const] : []), ...(goesAlone(t, q) ? ["alone" as const] : [])]
}

/** An agent that could take it over now: signed in, with something left of its limit. `low`: too little for a task, that's kept for the chats. */
export type Move = { engine: string; model: string; name: string; low?: boolean }
export const movesFor = (t: Todo, all: unknown): Move[] => (Array.isArray(all) ? all as Move[] : []).filter(m => typeof m?.model === "string" && !m.low && runs(m.model) !== (t.engine || "claude"))

/** Of one that waits for its agent's limit. */
export function limitTitle(t: Todo): string {
  const a = doer(t)
  return t.pace ? tr(`The ${a} limit is spread evenly`, `Лимит ${a} тратится равномерно`) : t.cap !== undefined ? tr(`Tasks have reached ${t.cap}% of the ${a} limit`, `Задачи дошли до ${t.cap}% лимита ${a}`)
    : t.spare !== undefined ? tr(`${t.spare}% of the ${a} limit is left`, `Осталось ${t.spare}% лимита ${a}`) : tr(`The ${a} limit is used up`, `Лимит ${a} исчерпан`)
}
/** Why, and till when. `others`: another agent can take it. */
export function limitWords(t: Todo, others: boolean): string {
  const at = pausedTill(t), till = at ? ` (${at})` : "", other = others ? tr(" Or another agent does it now.", " Или сейчас её сделает другой агент.") : ""
  if (t.pace) return paceWords(t.pace) + other
  if (t.cap !== undefined) return (t.running
    ? tr(`That's the ceiling you set, the rest is for your chats. The task is paused where it was, and goes on by itself once the limit is back${till} or you raise the ceiling.`, `Это ваш потолок, остальное для чатов. Задача на паузе и продолжится сама с того же места, когда лимит обновится${till} или вы поднимете потолок.`)
    : tr("That's the ceiling you set, the rest is for your chats. The task starts by itself once the limit is back or you raise the ceiling.", "Это ваш потолок, остальное для чатов. Задача начнётся сама, когда лимит обновится или вы поднимете потолок.")) + other
  if (t.spare !== undefined) return (t.running
    ? tr(`It's kept for your chats, so the task is paused where it was. It goes on by itself once the limit is back${till}.`, `Они для ваших чатов, поэтому задача стоит на паузе. Продолжится сама с того же места, когда лимит обновится${till}.`)
    : tr("It's kept for your chats. The task starts by itself once the limit is back.", "Они для ваших чатов. Задача начнётся сама, когда лимит обновится.")) + other
  return t.running ? tr("It goes on by itself once the limit is back. Or another agent goes on now: the steps, the files and the conversation stay.", "Продолжится сама, когда лимит обновится. Или сейчас продолжит другой агент: шаги, файлы и разговор сохранятся.")
    : tr("It starts by itself once the limit is back. Or another agent does it now.", "Начнётся сама, когда лимит обновится. Или сейчас её сделает другой агент.")
}

/** Those of a part of the queue that may change places: the ones not begun. */
export const movable = (open: Todo[], stage: Stage) => open.filter(t => statusOf(t) === "new" && standing(t) === stage)
/** The whole list once one of a part has gone to another place in it: the other parts stay where they are (moveTodos in Store.swift). */
export function movedTo(open: Todo[], stage: Stage, id: string, to: number): string[] {
  const part = movable(open, stage).map(t => t.id).filter(x => x !== id), of = (s: string) => open.filter(t => statusOf(t) === s)
  part.splice(to, 0, id)
  return [...of("running").map(t => t.id), ...of("new").map(t => standing(t) === stage ? part.shift()! : t.id), ...of("needs_you").map(t => t.id)]
}

// By the clock (docs/task-queue.md)

/** `at`: "09:00" by the computer's clock; `days`: 1 is Monday; neither these nor `dates`: every day; `once`, unix ms, instead of the three. */
export type Schedule = { id: string; chat: string; project: string; title: string; text: string; at?: string[]; days?: number[]; dates?: number[]; once?: Ms; next?: Ms; paused?: boolean; readonly?: boolean; /** The latest first. */ runs?: Run[] }
/** `task`, `key`: what came of it; `stage`: of that task now, none if it's deleted; `over`: passed over, the key of the one before, not finished. */
export type Run = { due: Ms; at: Ms; task?: string; key?: string; stage?: string; over?: string }
export const schedulesOf = (rest: Record<string, any> | undefined): Schedule[] => (Array.isArray(rest?.schedules) ? rest.schedules : []).filter((s: any) => typeof s?.id === "string")

function momentWords(at: Ms, now: Ms): string {
  const t = clock(at)
  return sameDay(at, now) ? tr(`today at ${t}`, `сегодня в ${t}`) : sameDay(at, now + 86400_000) ? tr(`tomorrow at ${t}`, `завтра в ${t}`) : `${format({ weekday: "short", day: "numeric", month: "short" }, at)}, ${t}`
}
/** As TimeStamp.moment of the app. */
export const runMoment = dayTime
/** When it was to be, if it came later: the computer slept. */
export const late = (r: Run) => !r.over && r.at - r.due > 300_000
export function runWords(r: Run): string {
  if (r.over) return tr("Skipped: the last one wasn’t finished", "Пропущен: прошлый не закончен")
  if (!r.task) return tr("In the chat", "В чате")
  switch (r.stage) {
    case "done": return tr("Done", "Готово")
    case "cancelled": return tr("Cancelled", "Отменена")
    case "needs_you": return tr("Needs you", "Ждёт вас")
    case "running": return tr("In progress", "В работе")
    case "waiting": case "new": return tr("Waiting", "В ожидании")
    default: return tr("Deleted", "Удалена")
  }
}
/** When it goes, as it's being changed. */
export type When = { kind: "daily" | "weekly" | "monthly" | "once"; times: string[]; days: number[]; dates: number[]; once: Ms }
export const whenOf = (s: Schedule, now: Ms): When => ({ kind: s.once ? "once" : s.days?.length ? "weekly" : s.dates?.length ? "monthly" : "daily", times: s.at ?? ["09:00"], days: s.days ?? [], dates: s.dates ?? [], once: s.once ?? now + 86400_000 })
/** Nothing is missing. */
export const isWhole = (w: When, now: Ms) => w.kind === "once" ? w.once > now : w.times.length > 0 && w.times.every(t => /^\d\d:\d\d$/.test(t)) && (w.kind !== "weekly" || w.days.length > 0) && (w.kind !== "monthly" || w.dates.length > 0)
const inOrder = (n: number[]) => [...n].sort((a, b) => a - b)
const whenBody = (w: When) => w.kind === "once" ? { once: w.once } : { at: w.times, days: w.kind === "weekly" ? inOrder(w.days) : [], dates: w.kind === "monthly" ? inOrder(w.dates) : [] }
/** Only what was changed of it: that alone goes to the computer. */
export function scheduleChange(s: Schedule, title: string, text: string, was: When, w: When): Record<string, unknown> {
  return { ...(title !== s.title ? { title } : {}), ...(text !== s.text ? { text } : {}), ...(JSON.stringify(whenBody(was)) !== JSON.stringify(whenBody(w)) ? whenBody(w) : {}) }
}

export const nextWords = (s: Schedule, now: Ms) => s.paused ? tr("Paused", "На паузе") : s.next ? momentWords(s.next, now) : ""
/** The next of all of them. */
export const soonest = (all: Schedule[]) => all.filter(s => s.next).sort((a, b) => a.next! - b.next!).at(0)
/** "On weekdays at 09:00". */
export function ruleWords(s: Schedule, now: Ms): string {
  if (s.once) return tr("Once, ", "Один раз, ") + momentWords(s.once, now)
  const days = [...s.days ?? []].sort((a, b) => a - b), dates = [...s.dates ?? []].sort((a, b) => a - b).join(", ")
  const on = days.join() === "1,2,3,4,5" ? tr("On weekdays", "По будням") : days.join() === "6,7" ? tr("On weekends", "По выходным") : days.length ? days.map(d => format({ weekday: "short" }, new Date(2024, 0, d).getTime())).join(", ") // the 1st was a Monday
    : dates ? tr(`Every month on ${dates}`, `Каждый месяц, числа: ${dates}`) : tr("Every day", "Каждый день")
  return on + tr(" at ", " в ") + (s.at ?? ["09:00"]).join(", ")
}

// Given from the screen of all tasks, and not among them yet

/** `after`: when the latest task of that chat was made, as it was sent, by the computer's clock: a later one is this one's. */
export type Asked = { id: string; project: string; chat: string; text: string; after: Ms; state: "sent" | "writing" | "answered" }
export const latestOf = (chat: string | undefined, tasks: Todo[]): Ms => tasks.reduce((n, t) => t.chat === chat ? Math.max(n, t.created ?? 0) : n, 0)
/** What the list says now; undefined: its task is there, or the chat is gone. */
export function askedNow(a: Asked, row: ChatRow | undefined, tasks: Todo[]): Asked | undefined {
  if (!row || latestOf(a.chat, tasks) > a.after) return
  return isBusy(row) ? { ...a, state: "writing" } : a.state === "writing" ? { ...a, state: "answered" } : a
}
export const askedWords = (a: Asked) => a.state === "sent" ? tr("given to the agent", "передано агенту") : a.state === "writing" ? tr("the agent is writing the task up", "агент оформляет задачу") : tr("the agent answered in the chat", "агент ответил в чате")
