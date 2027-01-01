import { tr } from "./language.ts"
import type { Todo } from "./tasks.ts"

// A finished task's branch and the request for its review, as TaskReview.swift (docs/workshop.md, A request for the branch).

/** `state`: sent (the branch is there, a request may not be), open, merged, closed, over. `remarks`: since the last ones passed on. `unsent`: the task has done more since. */
export type ReviewRequest = { repo: string; state: string; branch?: string; url?: string; number?: number; remarks?: number; unsent?: boolean }
/** What would go from one repository. `trouble`: why it can't; `agent`: the task can put that right; `head`: the commit that's agreed to. */
export type ReviewRepo = {
  repo: string; to?: string; base?: string; branch?: string; title?: string; text?: string; commits?: { hash: string; subject: string }[]; secret?: string[]; private?: string[]
  update?: boolean; trouble?: string; agent?: boolean; head?: string
}
export type Remark = { repo: string; at?: number; by: string; text: string; where?: string }
export type ReviewView = { repos: ReviewRepo[]; remarks: Remark[] }
export const reviewOf = (b: any): ReviewView => ({ repos: b?.repos ?? [], remarks: b?.remarks ?? [] })

export const isLive = (r: ReviewRequest) => r.state === "sent" || r.state === "open"
/** Only a page of the web: the server there may say anything. */
export function reviewLink(r: ReviewRequest): string | undefined {
  try { return r.url && ["https:", "http:"].includes(new URL(r.url).protocol) ? r.url : undefined } catch { return undefined }
}
export function reviewWords(r: ReviewRequest): string {
  const n = r.number ? ` #${r.number}` : ""
  switch (r.state) {
    case "open": return tr(`Request${n} is open`, `Запрос${n} открыт`)
    case "merged": return tr(`Request${n} is merged`, `Запрос${n} принят и влит`)
    case "closed": return tr(`Request${n} is closed, not merged`, `Запрос${n} закрыт без слияния`)
    case "over": return tr("Review is over", "Проверка закончена")
    default: return reviewLink(r) ? tr("The branch is on the server. Open a request", "Ветка на сервере. Открыть запрос") : tr("The branch is on the server", "Ветка на сервере")
  }
}
export const reviewColor = (r: ReviewRequest) => r.state === "merged" ? "var(--accent)" : r.state === "closed" ? "var(--attention)" : r.state === "over" ? "var(--muted)" : "var(--violet)"

/** The repositories where its work stays on a branch. */
export const branchesOf = (t: Todo) => (t.work?.parts ?? []).flatMap(p => p.branch && p.repo?.startsWith("repos/") ? [p.repo.slice(6)] : [])
/** What the card's button leads to; nothing: there's no button. */
export function reviewButton(t: Todo): string | undefined {
  const sent = t.requests ?? [], n = sent.reduce((n, r) => n + (r.remarks ?? 0), 0)
  if (n) return tr(`New remarks: ${n}`, `Новые замечания: ${n}`)
  if (!t.done || t.stage === "cancelled") return
  if (!sent.length) return tr("See what will be sent", "Посмотреть, что уйдёт")
  if (sent.some(r => r.unsent)) return tr("Send the new commits", "Отправить новые коммиты")
  return sent.some(isLive) ? tr("More", "Подробнее") : undefined
}
/** git@gitlab.com:team/shop.git → gitlab.com/team/shop */
export function shortAddress(url: string): string {
  const at = url.indexOf("://"), s = (at >= 0 ? url.slice(at + 3) : url.replaceAll(":", "/")).replace(/^[^/@]*@/, "")
  return s.replace(/\.git$/, "")
}
