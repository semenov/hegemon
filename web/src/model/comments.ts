import { type Author, authorWords, engineOf } from "./items.ts"
import { own, said, tr } from "./language.ts"
import { reviewed } from "./happened.ts"
import { plain } from "./markdown.ts"
import { type Attached, doer, type TaskEvent, type Todo } from "./tasks.ts"
import { type Ms, sameDay } from "./times.ts"
import { diff } from "./tools.ts"

// What was said and what happened under a task (docs/protocol.md, Comment). As Comments.kt.

/** `kind`: say, ask, report, failed, edit, event, step. */
export type Comment = {
  id: string; at?: Ms; by?: Author; kind?: string; text?: string; text_ru?: string; was?: string; with?: Attached; state?: string
  /** Handed on by a chat. */ passed?: boolean; /** It decided the matter. */ decided?: boolean; event?: TaskEvent
}
export const commentWords = (c: Comment) => own(c.text ?? "", c.text_ru)
/** The agent's report, question or trouble, one of which stands whole on top of a task's page. */
export const reports = (c: Comment) => c.kind === "ask" || c.kind === "report" || c.kind === "failed"

/** Words, not what happened. */
export const isTalk = (c: Comment) => c.kind !== "event" && c.kind !== "step"
/** Of a changed text only the lines that went (-1) and came (1), where they stood. */
export function wasNow(was: string, now: string): [number, string][] {
  const lines = (s: string) => s.split("\n").map(l => l.trim()).filter(Boolean).join("\n")
  return diff(lines(was), lines(now)).filter(([k, l]) => k !== 0 && l)
}

/** A row of the comments. What the agent logged on the way is one row till it's asked for. */
export type Remark = { is: "one"; key: string; at: Ms; c: Comment } | { is: "steps"; key: string; at: Ms; all: Comment[] } | { is: "day"; key: string; at: Ms }

export function remarks(all: Comment[], now = Date.now()): Remark[] {
  const out: Remark[] = [], seen = new Set<string>()
  let day: Ms | undefined
  for (const c of all) {
    if (seen.has(c.id)) continue
    seen.add(c.id)
    const last = out.at(-1), at = c.at ?? 0
    if (c.kind === "step" && last?.is === "steps") { last.all.push(c); continue }
    // The days between them; today's only after earlier ones
    if (day === undefined ? !sameDay(at, now) : !sameDay(day, at)) out.push({ is: "day", key: `day ${at} ${c.id}`, at })
    day = at
    out.push(c.kind === "step" ? { is: "steps", key: "steps " + c.id, at, all: [c] } : { is: "one", key: c.id, at, c })
  }
  return out
}

/** Who cancelled it: nobody named is the person; the project's chat, the one over all, or the task it was being done for. */
export function cancelledWords(by?: string): string {
  return !by ? tr("You cancelled it", "Вы отменили") : by === "chat" ? tr("Cancelled from the project chat", "Отменена из чата проекта")
    : by === "hq" ? tr("Cancelled from the general chat", "Отменена из общего чата") : tr(`Cancelled along with ${by}, which had asked for it`, `Отменена вместе с ${by}, которая о ней просила`)
}
export function undoneWords(back: boolean, who: string, person: boolean): string {
  if (person) return back ? tr("You brought its changes back", "Вы вернули её изменения в проект") : tr("You undid its changes", "Вы убрали её изменения из проекта")
  return back ? tr(`${who} brought its changes back`, `${who} вернул её изменения в проект`) : tr(`${who} undid its changes`, `${who} убрал её изменения из проекта`)
}

/** Put elsewhere in the list by an agent. */
function movedWords(by?: string, place = ""): string {
  const hq = by === "hq", [to, key] = place.split(" ")
  if (to === "first") return hq ? tr("Put first from the general chat", "Поставлена первой из общего чата") : tr("The project chat put it first", "Чат проекта поставил первой")
  if (to === "last") return hq ? tr("Put last from the general chat", "Поставлена в конец из общего чата") : tr("The project chat put it last", "Чат проекта поставил в конец")
  if (to === "before" && key) return hq ? tr(`Put before ${key} from the general chat`, `Поставлена перед ${key} из общего чата`) : tr(`The project chat put it before ${key}`, `Чат проекта поставил перед ${key}`)
  if (to === "after" && key) return hq ? tr(`Put after ${key} from the general chat`, `Поставлена после ${key} из общего чата`) : tr(`The project chat put it after ${key}`, `Чат проекта поставил после ${key}`)
  return hq ? tr("Moved from the general chat", "Передвинута из общего чата") : tr("The project chat moved it", "Чат проекта передвинул")
}

/** What happened to the task, in a line of its comments. */
export function eventWords(t: Todo, e: TaskEvent, by: Author, here: string): string {
  const who = engineOf(by.engine) ?? doer(t), project = tr(`“${e.who ?? ""}”`, `«${e.who ?? ""}»`)
  const words = plain(["merged", "failed", "joined", "heard", "silent"].includes(e.kind) ? said(e.text ?? "") : e.text ?? "")
  const and = (s: string) => words ? `${s}: ${words}` : s
  switch (e.kind) {
    case "added": {
      if (e.text === "script") return tr(`Sent by the program ${project}`, `Прислала программа ${project}`)
      if (e.who) return tr(`Asked for by a task of ${project}`, `Попросила задача из ${project}`)
      const agent = engineOf(e.text), author = authorWords(by, here)
      return agent ? tr(`Added by ${agent}`, `Добавил ${agent}`) : by.kind === "user" ? tr("You added it", "Вы добавили") : tr(`Added by: ${author}`, `Добавил: ${author}`)
    }
    case "started": return tr(`${who} started`, `${who} начал`)
    case "silent": return tr(`${who} didn't answer: ${words}`, `${who} не ответил: ${words}`)
    case "needs": return tr(`${who} asked ${project} for a task: ${words}`, `${who} попросил ${project} о задаче: ${words}`)
    case "inquired": return tr(`${who} to ${project}: ${words}`, `${who} для ${project}: ${words}`)
    case "heard": return tr(`From ${project}: ${words}`, `Из ${project}: ${words}`)
    case "waits": return words ? tr(`Waits for ${project}: ${words}`, `Ждёт ${project}: ${words}`) : tr(`Waits for an answer from ${project}`, `Ждёт ответа: ${project}`)
    case "line": return e.who === "hq" ? tr(`Moved in line from the general chat: ${words}`, `Место в очереди изменил общий чат: ${words}`) : tr(`The project chat moved it in line: ${words}`, `Чат проекта изменил место в очереди: ${words}`)
    case "runs": return tr(`Runs by itself: ${words}`, `Запущено отдельно: ${words}`)
    case "ran": switch (e.who) {
      case "done": return tr(`Ended: ${words}`, `Закончилось: ${words}`)
      case "failed": return tr(`Failed: ${words}`, `Не получилось: ${words}`)
      case "stopped": return tr(`Stopped: ${words}`, `Остановлено: ${words}`)
      case "lost": return tr(`Cut off: ${words}`, `Прервалось: ${words}`)
      default: return tr(`Still runs, ${who} looks at it: ${words}`, `Ещё идёт, ${who} смотрит: ${words}`)
    }
    case "ready": return tr(`Finished, to be merged after ${words}`, `Работа готова, вольётся после ${words}`)
    case "agreed": return tr(`You agreed to: ${words}`, `Вы согласились: ${words}`)
    case "done": return tr("Done", "Готово")
    case "reopened": return tr("Taken up again", "Снова в работе")
    case "cancelled": return and(cancelledWords(e.who))
    case "restored": return !e.who ? tr("You returned it to work", "Вы вернули в работу") : e.who === "hq" ? tr("Returned to work from the general chat", "Возвращена в работу из общего чата") : tr("Returned to work from the project chat", "Возвращена в работу из чата проекта")
    case "undone": case "returned": return undoneWords(e.kind === "returned", who, !e.who) + (words ? ` · ${words}` : "")
    case "review": return reviewed(e.who) + (words ? ` · ${words}` : "")
    case "chat": return tr("Started in the chat", "Начата в чате")
    case "stopped": return !e.who ? tr("You stopped it", "Вы остановили") : e.who === "hq" ? tr(`Stopped from the general chat: ${words}`, `Остановлена из общего чата: ${words}`) : tr(`Stopped by the project chat: ${words}`, `Остановил чат проекта: ${words}`)
    case "moved": return and(movedWords(e.who, e.place))
    case "freed": return tr(`The project chat ended a hung process: ${words}`, `Чат проекта завершил зависший процесс: ${words}`)
    case "sorted": switch (e.who) { // what the project's chat made of its report
      case "added": return tr(`The project chat read the report and added ${words}`, `Чат проекта разобрал отчёт, завёл ${words}`)
      case "later": return tr(`The project chat read the report and put off: ${words}`, `Чат проекта разобрал отчёт, отложил: ${words}`)
      case "said": return tr(`The project chat read the report: ${words}`, `Чат проекта разобрал отчёт: ${words}`)
      default: return tr("The project chat read the report", "Чат проекта разобрал отчёт")
    }
    default: return words // merged, joined, and what's from after this page
  }
}
