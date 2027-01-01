import type { Comment } from "./comments.ts"
import { type Author, authorWords, generalName, type Item } from "./items.ts"
import { own, tr } from "./language.ts"
import type { PaceWait } from "./tasks.ts"

/** `secret`: a key is asked for, or given to the person. */
export type Brief = { happened?: string; need?: string; then?: string; advice?: string; secret?: { asks?: boolean } }
/** A picture of a question; `reply`: the ready answer it stands for. */
export type QuestionPicture = { id: string; alt?: string; reply?: string; w?: number; h?: number; in_text?: boolean }

/** What waits for the person, or is told to them, from any of the projects (docs/protocol.md, Inbox entry). `kind`: question, ask, task, stopped, notice, signin. */
export type InboxEntry = {
  id: string; kind?: string; need?: string; at?: number; chat?: string; project?: string; project_ru?: string; item?: string; task?: string; key?: string; title?: string; failed?: boolean
  question?: string; question_ru?: string; replies?: string[]; brief?: Brief; pictures?: QuestionPicture[]; command?: string; by?: Author
  /** The agent that's signed out. */ signin?: string; comments?: number; /** A comment is being answered. */ busy?: boolean
  closed?: number; /** answered, allowed, denied, dropped, taken, gone, read */ how?: string; answer?: string; who?: Author; why?: string; why_ru?: string
}
/** One of them with what its page needs; `item`: the message or the request it's about. */
export type EntryWhole = { entry: InboxEntry; item?: Item; comments?: Comment[] }

export const entryAsks = (e: InboxEntry) => own(e.question ?? "", e.question_ru)
export const entryPlace = (e: InboxEntry) => e.project ? own(e.project, e.project_ru) : generalName()
/** It wants something; a notice is only to be read. */
export const entryWaits = (e: InboxEntry) => e.need !== "know" && !e.closed
/** What's needed, in two words. */
export function entryNeeds(e: InboxEntry): string {
  switch (e.need) {
    case "allow": return tr("Allow or not", "Нужно разрешение")
    case "do": return tr("To do by hand", "Нужно сделать вам")
    case "know": return tr("To know", "Просто знать")
    default: return e.failed ? tr("Didn't go through", "Не получилось") : tr("To decide", "Нужно решение")
  }
}
/** What became of it; undefined while it's open. */
export function entryEnded(e: InboxEntry): string | undefined {
  if (!e.closed) return
  const said = (e.answer ?? "").trim(), why = own(e.why ?? "", e.why_ru)
  switch (e.how) {
    case "allowed": return tr("You allowed it", "Вы разрешили")
    case "denied": return tr("You didn't allow it", "Вы не разрешили")
    case "answered": {
      if (!e.who) return said ? tr(`You: ${said}`, `Вы: ${said}`) : tr("You answered", "Вы ответили")
      const who = authorWords(e.who), by = tr(`Answered by ${who}`, `Ответ дал ${who}`)
      return said ? `${by}: ${said}` : by
    }
    case "dropped": return tr("You put it away", "Вы сняли вопрос")
    case "read": return tr("Read", "Прочитано")
    case "taken": { const by = tr("Taken back by the agent", "Агент снял вопрос"); return why ? `${by}: ${why}` : by }
    default: return why || tr("Not needed any more", "Больше не нужно")
  }
}
/** There's an agent to ask about it. */
export const entryTalks = (e: InboxEntry) => e.kind !== "stopped" && e.kind !== "signin" && !!e.item
/** The last word is the person's, and no answer has come: it's looked for. */
export function awaitsWord(e: InboxEntry, all: Comment[], now = Date.now()): boolean {
  if (e.closed && !all.length) return false
  const last = all.at(-1)
  return !!e.busy || last?.by?.kind === "user" && last.state !== "failed" && !last.decided && now - (last.at ?? 0) < 600_000
}
export const entryBy = (e: InboxEntry) => e.by ? authorWords(e.by, e.project) : ""

/** A project's queue of tasks, done with nobody asked (docs/protocol.md, Queue). */
/** Auto-start, as the computer has it (AutoMode in Models.swift): `until`: nothing starts by itself till then; `serial`: why only one at a time goes here. */
export type Queue = {
  on?: boolean; why?: string; at_once?: number; until?: number; jobs?: { task: string }[]; serial?: string; few?: { why: string; task: string }; spare?: number; cap?: number
  pace?: PaceWait; behind?: string; hold?: { for?: string[]; until: number }
}
