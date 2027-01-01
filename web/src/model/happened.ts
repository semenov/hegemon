import { cancelledWords, undoneWords } from "./comments.ts"
import { engineOf } from "./items.ts"
import { said, tr } from "./language.ts"
import { plain } from "./markdown.ts"
import type { Ms } from "./times.ts"

/** One thing that happened (backend/feed.go), as FeedRow in Feed.swift. */
export type Happening = { id: string; at: Ms; kind: string; text?: string; who?: string; began?: boolean; again?: boolean; chat?: string; project: string; task?: string; key?: string; title?: string }

export const happeningName = (r: Happening) => r.kind === "project" ? r.project : plain(r.title ?? "")
/** Everyday things, beside those that ended or need the person. */
export const isQuietly = (r: Happening) => ["added", "started", "answered", "reopened", "cancelled", "restored", "undone", "returned", "review"].includes(r.kind)
/** Each task's latest row. */
export function lastOfEach(rows: Happening[]): Map<string, string> { const out = new Map<string, string>(); for (const r of rows) if (r.task && !out.has(r.task)) out.set(r.task, r.id); return out }

function added(r: Happening): string {
  const agent = engineOf(r.text)
  return agent ? tr(`New task from ${agent}`, `Новая задача от ${agent}`) : r.who ? tr(`New task from “${r.who}”`, `Новая задача от «${r.who}»`)
    : r.text === "hq" ? tr("New task from the general chat", "Новая задача из общего чата") : r.text === "schedule" ? tr("New task on schedule", "Новая задача по расписанию") : tr("New task", "Новая задача")
}
export function reviewed(how?: string): string {
  switch (how) {
    case "sent": case "open": return tr("Sent for review", "Отправлена на проверку")
    case "update": return tr("New commits sent for review", "Новые коммиты отправлены на проверку")
    case "remarks": return tr("Remarks from the reviewers", "Замечания проверяющих")
    case "merged": return tr("The request is merged", "Запрос принят и влит")
    case "closed": return tr("The request is closed, not merged", "Запрос закрыт без слияния")
    default: return tr("Review is over", "Проверка закончена")
  }
}
/** `waits`: it still does, for the person. */
export function happened(r: Happening, waits: boolean): string {
  switch (r.kind) {
    case "added": return r.began ? added(r) + tr(", begun at once", ", сразу в работе") : added(r)
    case "started": return r.again ? tr("At work again", "Снова в работе") : tr("Begun", "Началась")
    case "asked": return waits ? tr("Needs you", "Ждёт вас") : tr("Asked you", "Спросила вас")
    case "failed": return tr("Didn't go through", "Не получилось")
    case "answered": return tr("You answered", "Вы ответили")
    case "done": return tr("Done", "Готово")
    case "reopened": return tr("Taken up again", "Снова в работе")
    case "cancelled": return cancelledWords(r.who)
    case "restored": return tr("Returned to work", "Возвращена в работу")
    case "undone": case "returned": return undoneWords(r.kind === "returned", tr("The agent", "Агент"), !r.who)
    case "review": return reviewed(r.who)
    case "project": return tr("New project in Lunokod", "Новый проект в Lunokod")
    default: return ""
  }
}
/** What was asked, answered or done. */
export function happeningWords(r: Happening): string | undefined {
  if (!r.text) return
  return r.kind === "asked" || r.kind === "done" || r.kind === "cancelled" ? plain(r.text) : r.kind === "failed" ? plain(said(r.text)) : r.kind === "answered" ? r.text : undefined
}
