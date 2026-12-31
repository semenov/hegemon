import { type Author, authorWords, generalName } from "./items.ts"
import { own, tr } from "./language.ts"

export type Brief = { happened?: string; need?: string; then?: string; advice?: string }
/** A picture of a question; `reply`: the ready answer it stands for. */
export type QuestionPicture = { id: string; alt?: string; reply?: string; w?: number; h?: number; in_text?: boolean }

/** What waits for the person, or is told to them, from any of the projects (docs/protocol.md, Inbox entry). `kind`: question, ask, task, stopped, notice, signin. */
export type InboxEntry = {
  id: string; kind?: string; need?: string; at?: number; chat?: string; project?: string; project_ru?: string; item?: string; task?: string; key?: string; title?: string; failed?: boolean
  question?: string; question_ru?: string; replies?: string[]; brief?: Brief; pictures?: QuestionPicture[]; command?: string; by?: Author; closed?: number
}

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
export const entryBy = (e: InboxEntry) => e.by ? authorWords(e.by, e.project) : ""

/** A project's queue of tasks, done with nobody asked (docs/protocol.md, Queue). */
export type Queue = { on?: boolean; why?: string; at_once?: number; until?: number }
