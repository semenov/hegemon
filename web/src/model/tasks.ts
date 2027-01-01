import type { Author, BgTask, FileRef } from "./items.ts"
import { engineOf, engineTitle } from "./items.ts"
import { decimal, many, said, tr } from "./language.ts"
import type { MadeThing } from "./made.ts"
import { plain } from "./markdown.ts"
import type { ReviewRequest } from "./review.ts"
import { ago, clock, dated, dayStart, dayTime, dollars, type Ms, range, span } from "./times.ts"

// A task, the same in a chat and in the list of all projects (docs/protocol.md, Task), and what's said of it. As Tasks.kt and TaskWords.kt.

/** `review`: done, and its branch is with the reviewers. */
export type Stage = "new" | "running" | "waiting" | "needs_you" | "review" | "done" | "cancelled"
const stages: Stage[] = ["new", "running", "waiting", "needs_you", "review", "done", "cancelled"]
export type Attached = { pictures?: number; files?: FileRef[]; secrets?: number }
export type TaskEvent = { kind: string; at?: Ms; text?: string; with?: Attached; who?: string; place?: string; by?: Author; was?: string }
export type Linked = { kind?: string; project?: string; key?: string; title?: string; now?: string; asks?: string }
type Named = { key?: string; name?: string; gone?: boolean }
type ThingRow = { id?: string; me?: boolean; holds?: boolean; title?: string; cmd?: string; /** Who moved it in the line, and why. */ by?: string; why?: string }
export type Thing = { name?: string; rows?: ThingRow[]; room?: boolean; lacks?: { what?: string; need?: number; free?: number } }

/** New ones wait for a limit to be used evenly (backend/pace.go). `turn`: they only begin one at a time. */
export type PaceWait = { until?: Ms; used?: number; due?: number; days?: number; turn?: boolean }

export type Todo = {
  id: string; key?: string; title?: string; text?: string; created?: Ms; stage?: string; auto?: boolean; go?: boolean; running?: boolean; sent?: boolean; readonly?: boolean
  model?: string; effort?: string; /** The model was named for it. */ chosen?: boolean; engine?: string; cost?: number; by?: string; events?: TaskEvent[]; pictures?: number; files?: FileRef[]; secrets?: number
  until?: Ms; spare?: number; cap?: number; pace?: PaceWait; merge?: string; long?: BgTask[]; background?: BgTask[]; keeps?: string
  skipped?: string; failed?: boolean; signin?: string; question?: string; answer?: string; enclosed?: Attached
  steps?: { text?: string; at?: Ms }[]; result?: string; done?: Ms; undone?: Ms; undoing?: { at?: Ms; back?: boolean; agent?: boolean; why?: string }; began?: Ms; usual?: number[]; place?: { by?: string; to?: string }
  parked?: boolean; relay?: string; awaits?: Linked[]; next?: Linked[]; answering?: object; talking?: object; waits?: string; continues?: Named; behind?: Named; /** What it was to continue, which was cancelled. */ lost?: Named; finished?: Ms; stands?: string
  chat?: string; project?: string; room?: string; replies?: string[]; alone?: boolean; left?: string; things?: Thing[]; /** Its agent's limit is used up. */ limit?: boolean; follows?: boolean; made?: MadeThing[]; /** For the review of its branches. */ requests?: ReviewRequest[]; thread?: TaskEvent[]
  /** The keys of those done in one session with it. */ with?: string[]; ready?: boolean
  work?: { /** Its conversation can be read. */ session?: boolean; parts?: { repo?: string; branch?: string; commits?: { hash?: string; subject?: string }[]; more?: number }[] }
}

/** One from after this page: as done if it has ended, else as being done. */
export const standing = (t: Todo): Stage => stages.find(s => s === t.stage) ?? (t.done ? "done" : "running")
/** The same without "waiting" and "in review": whether an agent is at it, or it can still be begun. */
export function statusOf(t: Todo): Exclude<Stage, "waiting" | "review"> { const s = standing(t); return s === "waiting" ? t.running ? "running" : "new" : s === "review" ? "done" : s }

export const doer = (t: Todo) => engineTitle(t.engine)
export const agentAndMoney = (t: Todo) => t.cost ? `${doer(t)} · ${dollars(t.cost)}` : doer(t)
/** An agent wrote its text, so it's Markdown; the person's own is shown as typed. */
export const isMarkdown = (t: Todo) => !!t.by || !!t.events?.some(e => e.kind === "edited")
/** What a row calls it. */
export const taskName = (t: Todo) => t.title || (isMarkdown(t) ? plain(t.text ?? "") : t.text ?? "").split("\n").map(l => l.trim()).find(Boolean) || ""
export const isGoing = (t: Todo) => t.stage === "running" || t.stage === "waiting" && !!t.running

/** "2 pictures · notes.txt" */
export function attachedWords(a: Attached): string {
  const p = a.pictures ?? 0, s = a.secrets ?? 0
  return [p > 0 && tr(p === 1 ? "1 picture" : `${p} pictures`, many(p, "картинка", "картинки", "картинок")), ...(a.files ?? []).map(f => f.name),
    s > 0 && tr(s === 1 ? "a secret" : `${s} secrets`, many(s, "секрет", "секрета", "секретов"))].filter(Boolean).join(" · ")
}
export const taskAttached = (t: Todo): Attached => ({ pictures: t.pictures, files: t.files, secrets: t.secrets })

export const isAnswered = (t: Todo) => t.answer !== undefined || t.enclosed !== undefined
export const isUndone = (t: Todo) => statusOf(t) === "done" && !!t.undone
export const isParked = (t: Todo) => !!t.parked && statusOf(t) === "new" && !t.go && !isAnswered(t)
/** Only the merge is left of it. */
export const toMerge = (t: Todo) => !!t.finished && statusOf(t) === "new" && !isAnswered(t)
export const goesOnLater = (t: Todo) => statusOf(t) === "new" && !isParked(t) && !!t.sent && (!!t.go || isAnswered(t) || !!t.auto) && !t.waits
export const waitsForRun = (t: Todo) => !!t.long?.length && (isParked(t) || !!t.running && !!t.keeps)
/** A limit is waited out in the middle of it. */
const isLater = (t: Todo) => !!t.running && (t.until ?? 0) > Date.now()
export const asker = (t: Todo) => t.awaits?.find(a => a.asks)

export const skippedWords = (t: Todo) => t.skipped && (t.failed || t.skipped === "It needs you") ? said(t.skipped) : t.skipped
export const questionWords = (t: Todo) => t.question && t.question === t.skipped ? skippedWords(t) : t.question

export function signedOut(signin?: string, text?: string): string | undefined {
  const own = engineOf(signin)
  if (own || !text) return own
  return ["Claude", "Codex", "OpenCode", "Antigravity"].find(t => text.startsWith(`${t} is signed out: `) || t === "OpenCode" && text.startsWith("OpenCode Go isn't connected on "))
}
export const signedOutWords = (agent: string) => tr(`${agent} is signed out`, `${agent} вышел из аккаунта`)

export const pausedTill = (t: Todo) => t.running && t.spare !== undefined && t.until ? dated(t.until) : undefined

/** Its state in words. */
export function stateName(t: Todo): string {
  const s = statusOf(t)
  if (waitsForRun(t) && (s === "new" || s === "running")) return tr("Long process running", "Идёт долгий процесс")
  switch (s) {
    case "needs_you": return t.failed ? tr("Didn't go through", "Не получилось") : tr("Needs you", "Ждёт вас")
    case "running": {
      const till = pausedTill(t)
      return isLater(t) ? till ? tr(`Paused till ${till}`, `Пауза до ${till}`) : tr("Goes on later", "Продолжится позже")
        : t.merge === "waits" ? tr("Waits to merge", "Ждёт слияния") : t.merge === "now" ? tr("Merging", "Сливается") : tr("In progress", "В работе")
    }
    case "done": return isUndone(t) ? tr("Undone", "Изменения убраны") : standing(t) === "review" ? section("review") : tr("Done", "Готово")
    case "cancelled": return tr("Cancelled", "Отменена")
  }
  return toMerge(t) ? tr("Waits to merge", "Ждёт слияния") : isParked(t) ? tr("Waits", "Ждёт") : goesOnLater(t) ? tr("In line", "В очереди")
    : !t.sent ? tr("Not started", "Не начата") : t.waits ? tr("Waits", "Ждёт") : tr("Stopped", "Остановлена")
}

/** When the other one answers this one's question. */
export function answersWhen(l: Linked): string | undefined {
  switch (l.now) {
    case "answering": case "waits": return tr("answers now", "отвечает сейчас")
    case "running": return tr("it's being done and answers as it goes", "она в работе, ответит по ходу дела")
    case "you": return tr("answers once you've answered it", "ответит, как только вы ответите ей")
    case "place": return tr("answers as soon as a place is free there", "ответит, как только там освободится место")
    case "alone": return tr("answers as soon as the other tasks there end", "ответит, как только там закончатся другие задачи")
    case "one": return tr("answers after the task that goes alone there", "ответит после задачи, которая идёт там одна")
    case "hold": case "held": return tr("answers once you let the tasks there go", "ответит, когда вы отпустите задачи там")
    case "queued": case "folder": case "merging": return tr("answers in its turn", "ответит в свою очередь")
  }
}

/** "Waits for homebase: Split the domain" */
export function waitsFor(t: Todo): string | undefined {
  const n = t.relay ? t.next?.[0] : undefined
  if (n) { const when = answersWhen(n); return tr(`Waits for an answer from ${n.project}`, `Ждёт ответа от ${n.project}`) + (when ? `: ${when}` : "") }
  if (!t.awaits?.length) return
  return tr("Waits for ", "Ждёт ") + t.awaits.map(a => [a.project, a.title].filter(Boolean).join(": ")).join("; ")
}

/** One that's finished and put aside: when it's merged. */
export function mergeWords(t: Todo): string {
  if (t.behind) return tr(`It's merged by itself after ${t.behind.key}, “${t.behind.name}”.`, `Вольётся сама после ${t.behind.key} «${t.behind.name}».`)
  return t.stands === "hold" ? tr("It's merged once you let the project's tasks go.", "Вольётся, когда вы отпустите задачи проекта.")
    : !t.auto && !t.go ? tr("It's merged once you start it.", "Вольётся, когда вы её запустите.")
      : tr("It's merged by itself as soon as a place is free.", "Вольётся сама, как только освободится место.")
}

/** The same on its card, in a line. */
export const mergeBrief = (t: Todo) => t.behind ? tr(`Finished, merged after ${t.behind.key}`, `Готова, вольётся после ${t.behind.key}`) : tr("Finished. ", "Готова. ") + mergeWords(t)

/** Beside a task's badge. */
export const paceBrief = (p: PaceWait) => p.until ? tr(`waits till about ${dayTime(p.until)}`, `ждёт примерно до ${dayTime(p.until)}`) : tr("one at a time", "начинаются по одной")

/** What an open one waits for, if not just its turn. */
export function waiting(t: Todo): string | undefined {
  if (statusOf(t) !== "new") return
  if (t.answering) return tr("answers now", "отвечает сейчас")
  if (isParked(t) || toMerge(t)) return
  switch (t.stands) {
    case "place": return tr("once a place is free", "когда освободится место")
    case "alone": return tr("goes alone, once the others are done", "идёт одна, когда закончатся другие")
    case "one": return tr("after the one that goes alone", "после той, что идёт одна")
    case "hold": return tr("the tasks are on hold", "задачи на паузе")
    case "busy": return tr("the computer is overloaded", "компьютер перегружен")
  }
  if (!t.go && t.pace) return paceBrief(t.pace)
  if (!t.go && t.cap !== undefined) return tr("the ceiling is reached", "потолок достигнут")
  if (isAnswered(t)) return tr("answered, goes next", "с ответом, следующая")
  if (t.waits) return t.continues ? undefined : tr("after the one it continues", "после той, что продолжает")
  return t.go ? tr("starts next", "следующая") : t.auto ? undefined : tr("you start it", "вручную")
}

/** How long it's worked on for one being done; else since when it's there, and whose it is. */
export function taskTime(t: Todo, now: Ms): string {
  const s = statusOf(t)
  if (s === "running") {
    if (!t.began) return ""
    const worked = now - t.began
    if (t.usual?.length !== 2) return span(worked)
    const usual = range(t.usual[0], t.usual[1]), words = tr(`usually ${usual}`, `обычно ${usual}`)
    return worked < 60_000 ? words : `${span(worked)} · ${words}`
  }
  const at = t.done ?? t.created, by = s === "new" ? engineOf(t.by) : undefined
  return [at && ago(at, now), by && tr(`by ${by}`, `от ${by}`), s === "new" && t.by === "script" && tr("script", "скрипт"), s === "new" && t.by === "schedule" && tr("on schedule", "по расписанию")].filter(Boolean).join(" · ")
}

// The page of one

export const canStart = (t: Todo) => statusOf(t) === "new" && !t.waits && !t.behind && !t.go && !isAnswered(t)
export const canCancel = (t: Todo) => !t.done && !!t.key
/** What it's at: the last step of this go. */
export function lastStep(t: Todo) {
  const s = t.steps?.at(-1), started = t.events?.findLast(e => e.kind === "started")?.at ?? 0
  return s && statusOf(t) === "running" && (s.at ?? 0) >= started ? s : undefined
}

/** The agent has written something: then what was asked for steps back to a few lines. */
export const hasWords = (t: Todo) => ["needs_you", "done", "cancelled"].includes(statusOf(t)) || !!t.thread || !!lastStep(t)
/** Its text can still be changed, by the project's chat. */
export const canChange = (t: Todo) => statusOf(t) === "new" && !t.long?.length && !t.running && !!t.key
/** Whether it starts by itself is to choose. */
export const choosesAuto = (t: Todo) => statusOf(t) === "new" && !isParked(t) && !toMerge(t) && !isAnswered(t) && !t.go && !goesOnLater(t) && !asker(t) && t.stands !== "busy" && t.auto !== undefined
/** Another agent or model can still take it, one being done from where it is. */
export const choosesDoer = (t: Todo) => t.model !== undefined && (statusOf(t) === "new" || !!t.failed || !!t.running)

/** How one in another project stands, for the one that waits for it. */
export function linkedStands(l: Linked): string | undefined {
  switch (l.now) {
    case "running": case "answering": return tr("Being done now", "Сейчас в работе")
    case "waits": return tr("Waits for others itself", "Сама ждёт других")
    case "you": return tr("Waits for your answer", "Ждёт вашего ответа")
    case "failed": return tr("Didn't go through", "Не получилось")
    case "place": return tr("Goes on as soon as a place is free there", "Продолжится, как только там освободится место")
    case "alone": return tr("Goes on as soon as the other tasks there end", "Продолжится, как только там закончатся другие задачи")
    case "one": return tr("Goes on after the task that goes alone there", "Продолжится после задачи, которая идёт там одна")
    case "hold": case "held": return tr("On hold there, until you let it go", "Стоит там, пока вы её не отпустите")
    case "folder": case "merging": return tr("Finished, waits to be merged", "Готова, ждёт слияния")
    case "queued": return tr("In line there", "Там в очереди")
  }
}
export const linkedNeedsYou = (l: Linked) => ["you", "failed", "hold", "held"].includes(l.now ?? "")
/** When this one answers the question it's asked. */
export function answersSoon(t: Todo): string {
  if (t.answering) return tr(`${doer(t)} is answering it now`, `${doer(t)} отвечает сейчас`)
  const s = statusOf(t)
  if (s === "running") return tr("Being done now, and answers as it goes", "Сейчас в работе, ответит по ходу дела")
  if (s === "needs_you") return tr("Answers once you've answered above", "Ответит, как только вы ответите выше")
  switch (t.stands) {
    case "place": return tr("Answers as soon as a place is free", "Ответит, как только освободится место")
    case "alone": return tr("Answers as soon as the other tasks end", "Ответит, как только закончатся другие задачи")
    case "one": return tr("Answers after the task that goes alone", "Ответит после задачи, которая идёт одна")
    default: return tr("Answers in a moment", "Сейчас ответит")
  }
}

/** What the agent's place holds. */
export function placeName(t: Todo): string {
  if (waitsForRun(t)) return tr("Long process running", "Идёт долгий процесс")
  switch (statusOf(t)) {
    case "running": return tr("How it's going", "Как идёт")
    case "needs_you": return t.failed ? tr("What went wrong", "Что пошло не так") : tr("Question", "Вопрос")
    case "done": return tr("Result", "Результат")
    case "cancelled": return tr("Cancelled", "Отменена")
  }
  return toMerge(t) ? tr("Finished", "Работа готова") : asker(t) ? tr("It's asked", "Её спрашивают") : t.relay && isParked(t) ? tr("Waits for an answer", "Ждёт ответа")
    : isParked(t) ? tr("Waits for others", "Ждёт других") : isAnswered(t) || goesOnLater(t) ? tr("Goes on", "Продолжится")
      : t.sent && !t.waits ? tr("Stopped", "Остановлена") : tr("Not started yet", "Ещё не начата")
}

/** The agent's words that stand on top now: the report, the question, what broke. */
export function report(t: Todo): string {
  const last = t.thread?.findLast(e => e.kind === "asked" || e.kind === "failed" || e.kind === "done")
  if (last?.text) return last.kind === "failed" ? said(last.text) : last.text
  const out = signedOut(t.signin, t.skipped)
  if (out) return tr(`${signedOutWords(out)}. Once you sign in, the task goes on by itself.`, `${signedOutWords(out)}. После входа задача продолжится сама.`)
  return skippedWords(t) ?? t.result ?? ""
}

/** Where there's no report yet: how it stands, whole. */
export function standsLine(t: Todo): string {
  const agent = doer(t)
  if (waitsForRun(t)) switch (t.keeps) {
    case "folder": return tr("It uses the project's own folder, so other tasks that change files wait too.", "Она работает прямо в папке проекта, поэтому другие задачи, которые меняют файлы, тоже ждут.")
    case "copies": return tr("Too many copies of the project are kept by waiting tasks, so the next one waits too.", "Копий проекта у ждущих задач уже много, поэтому следующая тоже ждёт.")
    case "disk": return tr("The disk is nearly full, so there's no copy of the project for the next task, and it waits too.", "На диске почти нет места на ещё одну копию проекта, поэтому следующая задача тоже ждёт.")
    default: return tr(`${agent} has started a long process and waits for its end, then goes on with the task by itself. Other tasks go on meanwhile.`, `${agent} ждёт, когда закончится долгий процесс, и потом сам продолжит задачу. Другие задачи тем временем идут.`)
  }
  if (statusOf(t) !== "new") return ""
  if (toMerge(t)) return mergeWords(t)
  const a = asker(t)
  if (a) return a.asks ?? ""
  if (isParked(t)) return waitsFor(t) ?? ""
  if (!isAnswered(t) && !goesOnLater(t)) return ""
  switch (t.stands) {
    case "place": return tr("It goes on by itself as soon as a place is free: before those not begun yet.", "Продолжится сама, как только освободится место: раньше ещё не начатых.")
    case "alone": return tr("It goes alone: it goes on by itself as soon as the tasks being done now end.", "Она идёт одна: продолжится сама, как только закончатся те, что сейчас в работе.")
    case "one": return tr("It goes on by itself after the task that is being done now and goes alone.", "Продолжится сама после задачи, которая сейчас в работе и идёт одна.")
    case "hold": return tr("The project's tasks are on hold. It goes on once you let them go.", "Задачи проекта на паузе. Продолжится, когда вы их отпустите.")
    case "busy": return tr("The computer is overloaded. The task starts by itself once that's over, in ten minutes at most.", "Компьютер перегружен. Задача начнётся сама, когда станет свободнее, но не позже чем через десять минут.")
    default: return tr("It goes on by itself, next in turn.", "Продолжится сама, следующей в очереди.")
  }
}

/** What has become of a cancelled one's work: a sentence for each place it's in. */
export function leftWords(t: Todo): string {
  const parts = t.work?.parts ?? [], out: string[] = []
  if (parts.some(p => p.branch)) out.push(tr("What it hadn't merged stays on its branch, outside the project.", "Что она не успела влить, осталось в её ветке, в проект это не попало."))
  if (t.left === "folder") out.push(tr("It worked in the project's folder itself, so what it changed there stays.", "Она работала в самой папке проекта, поэтому всё, что она успела там изменить, осталось."))
  else if (parts.some(p => !p.branch)) out.push(tr("What it had merged stays in the project.", "Что она уже влила, осталось в проекте."))
  return out.join(" ")
}

/** Something there's only one of, or room on the computer, that the task's command waits for. */
export function thingWords(t: Thing): string {
  const size = (n?: number) => { const gb = (n ?? 0) / 1_073_741_824, s = decimal(gb >= 10 || Number.isInteger(gb) ? String(Math.round(gb)) : gb.toFixed(1)); return tr(`${s} GB`, `${s} ГБ`) }
  if (t.room) {
    const need = size(t.lacks?.need), free = size(t.lacks?.free)
    switch (t.lacks?.what) {
      case "memory": return tr(`Waits for memory: needs ${need}, ${free} free`, `Ждёт памяти: нужно ${need}, свободно ${free}`)
      case "disk": return tr(`Waits for disk space: needs ${need}, ${free} free`, `Ждёт места на диске: нужно ${need}, свободно ${free}`)
      case "cpu": return tr("Waits: the processors are overloaded", "Ждёт: процессор перегружен")
      default: return tr("Waits for room on the computer", "Ждёт, пока на компьютере освободится место")
    }
  }
  const rows = t.rows ?? [], wait = rows.filter(r => !r.holds), holder = rows.find(r => r.holds), p = wait.findIndex(r => r.me) + 1, n = wait.length
  if (holder?.me || p === 0) return tr(`Uses ${t.name}, ${n} waiting`, `Занимает ${t.name}, в очереди: ${n}`)
  const who = holder && (holder.title || holder.cmd || tr("A command", "Команда"))
  return tr(`In line for ${t.name}: ${p} of ${n}`, `Очередь на ${t.name}: ${p}-е место из ${n}`) + (who ? tr(`, now “${who}”`, `, сейчас «${who}»`) : "")
}

/** Somebody has changed its place in the line for a thing. */
export function thingMoved(t: Thing): string | undefined {
  const r = t.rows?.find(r => r.me && r.by)
  if (!r) return
  if (r.by === "merge") return tr("Goes first: the other tasks can't merge until it's done", "Идёт первой: пока она не закончит, другие задачи не могут слиться")
  if (r.by === "deploy") return tr("Goes first: the others can't install theirs until it's done", "Идёт первой: пока она не закончит, другие не могут установить своё")
  const who = r.by === "hq" ? tr("Moved from the general chat", "Место изменил общий чат") : tr("Moved by the project chat", "Место изменил чат проекта")
  return r.why ? `${who}: ${plain(r.why)}` : who
}

// Lists

export const section = (s: Stage): string => {
  switch (s) {
    case "needs_you": return tr("Needs you", "Ждёт вас")
    case "running": return tr("In progress", "В работе")
    case "waiting": return tr("Waiting", "В ожидании")
    case "new": return tr("Not started", "Не начаты")
    case "review": return tr("In review", "На проверке")
    case "done": return tr("Done", "Готово")
    case "cancelled": return tr("Cancelled", "Отменены")
  }
}

/** Those done in one session are one piece of work. */
export function worksOf(all: Todo[]): Todo[][] {
  const out = new Map<string, Todo[]>()
  for (const t of all) { const k = t.running && t.room ? "room " + t.room : `${t.chat ?? ""}/${t.id}`; out.set(k, [...out.get(k) ?? [], t]) }
  return [...out.values()]
}
export const doneToday = (all: Todo[], now: Ms) => all.filter(t => statusOf(t) === "done" && !!t.done && (t.done ?? 0) >= dayStart(now)).length

export type Section = { stage: Stage; title: string; count: number; /** Those one agent does together are one. */ works: Todo[][] }
/** Those not begun, of one project. */
export type Queued = { chat: string; project: string; tasks: Todo[] }

const sectionOf = (stage: Stage, tasks: Todo[], title = section(stage)): Section[] => {
  const works = stage === "running" ? worksOf(tasks) : tasks.map(t => [t])
  return works.length ? [{ stage, title, count: works.length, works }] : []
}
const ended = (all: Todo[], now: Ms) => all.filter(t => (t.done ?? 0) >= dayStart(now))

/** Of all the projects, as they stand now. Of what's finished only today's. */
export function everywhere(all: Todo[], now: Ms) {
  const of = (s: Stage) => all.filter(t => standing(t) === s), fresh = new Map<string, Todo[]>()
  for (const t of of("new")) fresh.set(t.chat ?? "", [...fresh.get(t.chat ?? "") ?? [], t])
  const queued: Queued[] = [...fresh].map(([chat, tasks]) => ({ chat, project: tasks[0].project ?? "", tasks }))
  return {
    first: (["needs_you", "running", "waiting"] as const).flatMap(s => sectionOf(s, of(s))),
    queued: queued.sort((a, b) => a.project.toLowerCase().localeCompare(b.project.toLowerCase())), review: sectionOf("review", of("review")),
    done: ended(all, now).filter(t => statusOf(t) === "done"), cancelled: ended(of("cancelled"), now),
  }
}

/** Of one project: the open ones, and its last finished ones. */
export function ofProject(open: Todo[], done: Todo[]): Section[] {
  const of = (s: Stage) => open.filter(t => standing(t) === s)
  return [
    ...sectionOf("needs_you", of("needs_you")), ...sectionOf("running", of("running")),
    // One that keeps its place in work isn't in the queue
    ...sectionOf("waiting", of("waiting").sort((a, b) => +(statusOf(a) === "new") - +(statusOf(b) === "new"))), ...sectionOf("new", of("new")),
    ...(["review", "done", "cancelled"] as const).flatMap(s => sectionOf(s, done.filter(t => standing(t) === s))),
  ]
}

/** What several done in one session share: the state, the agent, what runs. The time is of the one worked on the longest. */
export function sharedOf(all: Todo[]): Todo {
  const began = all.flatMap(t => t.began ?? []), cost = all.flatMap(t => t.cost ?? [])
  return { ...all[0], key: undefined, usual: undefined, readonly: undefined, pictures: undefined, files: undefined, secrets: undefined, began: began.length ? Math.min(...began) : undefined, cost: cost.length ? Math.max(...cost) : undefined }
}
export const togetherWords = (n: number) => tr(`${n} tasks together, one agent`, many(n, "задача", "задачи", "задач") + " вместе, один агент")

/** The time, with the day unless it's today, and nothing for none. */
export const when = (at?: Ms) => at ? dated(at) : ""
export { clock }
