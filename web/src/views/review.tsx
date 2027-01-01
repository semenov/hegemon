import { useEffect, useRef, useState } from "react"
import { newId, why } from "../app.ts"
import { fullStop, said, tr, trc } from "../model/language.ts"
import { branchesOf, isLive, reviewButton, reviewColor, reviewLink, reviewOf, type ReviewRepo, type ReviewRequest, type ReviewView, reviewWords, shortAddress } from "../model/review.ts"
import { doer, statusOf, type Todo } from "../model/tasks.ts"
import { Icon } from "./icons.tsx"
import { IconPress, Panel, Press } from "./parts.tsx"
import { useApp, useChat } from "./use.ts"

/** On the page of a task whose work waits on a branch in a repository, or was sent from there for review. As TaskReview.swift. */
export function ReviewCard({ t, project, open }: { t: Todo; project: string; open(): void }) {
  const app = useApp(), sent = t.requests ?? [], waits = !sent.length && statusOf(t) === "done" ? branchesOf(t) : [], asks = waits.length > 0 && !!project, [home, know] = useState(false)
  // Without an address there's nowhere to send it
  useEffect(() => {
    if (!asks) return
    let over = false
    app.link.call("GET", `/api/projects/${encodeURIComponent(project)}/repos`).then(b => { if (!over) know((b?.repos ?? []).some((r: any) => r.url && waits.includes(r.name))) }, () => {})
    return () => { over = true }
  }, [asks, project, waits.join()])
  if (!sent.length && !(asks && home)) return null
  const button = reviewButton(t), names = waits.join(", ")
  return <div className="card undone review"><Icon of="branch" size={18} color="var(--violet)" /><div>
    <b>{!sent.length ? trc("The work is only on this Mac", "Работа пока только на этом Маке") : sent.some(isLive) ? tr("In review", "На проверке") : tr("Review", "Проверка")}</b>
    {!sent.length && <div className="small muted">{tr(`On a branch in ${names}. It can be sent to the server for review.`, `На ветке в ${names}. Её можно отправить на сервер, на проверку.`)}</div>}
    {sent.map(r => <Sent key={r.repo} r={r} name={sent.length > 1} />)}
    {button && <Press small onClick={open}>{button}</Press>}</div></div>
}
function Sent({ r, name }: { r: ReviewRequest; name: boolean }) {
  const to = reviewLink(r), words = (name ? r.repo + ": " : "") + reviewWords(r)
  return to ? <a className="sent" href={to} target="_blank" rel="noreferrer noopener">{words}<Icon of="out" size={13} /></a> : <div className="sent" style={{ color: reviewColor(r) }}>{words}</div>
}

/** Before it's sent: where to, under what words, which commits. And what came back. Nothing goes before the button. */
export function ReviewPanel({ t, close, done }: { t: Todo; close(): void; done(): void }) {
  const app = useApp(), chat = useChat()!, id = chat.model.id, [v, set] = useState<ReviewView>(), [problem, say] = useState(""), [error, fail] = useState(""), [busy, begin] = useState(false), [again, ask] = useState(0)
  const asked = useRef(newId()) // the same words twice are one request
  useEffect(() => {
    let over = false
    app.link.call("GET", `/api/chats/${id}/request?todo=${encodeURIComponent(t.id)}`, undefined, { timeout: 120_000 }).then(b => { if (!over) { set(reviewOf(b)); say("") } }, e => { if (!over) say(why(e)) })
    return () => { over = true }
  }, [id, t.id, again])
  // The branch may be large and the server slow
  const act = async (body: object) => {
    begin(true); fail("")
    try { await chat.post("requesttodo", { id: t.id, ...body }, { timeout: 240_000 }); done(); close() } catch (e) { fail(why(e)); begin(false); ask(n => n + 1) /* as it is now */ }
  }
  const going = v?.repos.filter(r => r.head && !r.trouble) ?? [], stuck = v?.repos.filter(r => r.trouble) ?? [], remarks = v?.remarks ?? [], agent = doer(t), live = (t.requests ?? []).some(isLive)
  const main = (words: string, body: () => object) => <div className="presses"><Press main off={busy} onClick={() => act(body())}>{busy ? <span className="spinner" /> : words}</Press></div>
  return <Panel close={close} label={tr("Review", "Проверка")}><div className="sure undo review-panel">
    <div className="sheet-head"><h2>{tr("Review", "Проверка")}</h2><IconPress of="cross" size={14} label={tr("Close", "Закрыть")} onClick={close} /></div>
    {error && <p className="bad" role="alert">{tr("Couldn't do that", "Не получилось")}: {error}</p>}
    {!v ? problem ? <p className="muted">{problem}</p> : <div className="wait"><span className="spinner big" /><p className="small muted">{tr("Asking the repository's server", "Спрашиваю сервер репозитория")}</p></div> : <>
      {remarks.length > 0 && <>{remarks.map((m, i) => <div key={i} className="review-part"><b className="violet">{m.by}</b>{m.where && <div className="mono small muted folder" title={m.where}><bdi>{m.where}</bdi></div>}<div className="typed">{m.text}</div></div>)}
        {main(tr(`Pass to ${agent}`, `Передать ${agent}`), () => ({ pass: true, client_id: asked.current, text: tr("Look at the reviewers' remarks and put right what's needed.", "Разбери замечания проверяющих и исправь, что нужно.") }))}</>}
      {going.length > 0 && <>{going.map(r => <Goes key={r.repo} r={r} />)}
        <p className="small muted">{tr("Everyone who sees the repository will see this. It can't be fully taken back.", "Это увидят все, кому виден репозиторий. Полностью отменить отправку нельзя.")}</p>
        {main(going.every(r => r.update) ? tr("Send the new commits", "Отправить новые коммиты") : tr("Send for review", "Отправить на проверку"), () => ({ heads: Object.fromEntries(going.map(r => [r.repo, r.head])) }))}</>}
      {stuck.map(r => <div key={r.repo}><b>{r.repo}</b><Mind words={said(r.trouble!) + fullStop()} /></div>)}
      {stuck.some(r => r.agent) && <><p className="small muted">{tr(`${agent} can put that right in this task. Nothing is sent until you say so here.`, `${agent} может исправить это в этой же задаче. Без вашего нажатия здесь ничего не уйдёт.`)}</p>
        {main(tr(`Have ${agent} do it`, `Поручить ${agent}`), () => ({ fix: true, client_id: asked.current, text: tr("Get the branch ready to be sent for review.", "Приведи ветку в порядок, чтобы её можно было отправить на проверку.") }))}</>}
      {!going.length && !stuck.length && !remarks.length && <p>{live ? tr("Everything is sent, and there are no new remarks.", "Всё отправлено, новых замечаний нет.") : tr("There's nothing to send.", "Отправлять нечего.")}</p>}
      {live && <button className="link review-over" disabled={busy} onClick={() => act({ over: true })}>{tr("The review is over", "Проверка закончена")}</button>}
    </>}
  </div></Panel>
}
const Mind = ({ words }: { words: string }) => <div className="undo-row mind"><Icon of="warning" size={15} color="var(--attention)" /><span>{words}</span></div>

function Goes({ r }: { r: ReviewRepo }) {
  const all = r.commits ?? [], more = all.length - 12, secret = r.secret?.join(", "), names = r.private?.join("; ")
  return <div className="review-part"><div><b>{r.repo}</b><div className="mono small muted">{[r.to && shortAddress(r.to), `${r.branch ?? ""} → ${r.base ?? ""}`].filter(Boolean).join(" · ")}</div></div>
    {!r.update && r.title && <div><div className="review-title">{r.title}</div>{r.text && <div className="small muted typed">{r.text}</div>}</div>}
    <div className="commits">{all.slice(0, 12).map((c, i) => <div key={i} className="commit"><code>{c.hash.slice(0, 7)}</code><span>{c.subject}</span></div>)}{more > 0 && <div className="small faint">{tr(`and ${more} more`, `и ещё ${more}`)}</div>}</div>
    {secret && <Mind words={tr(`There may be keys in these files: ${secret}`, `В этих файлах могут быть ключи: ${secret}`)} />}
    {names && <Mind words={tr(`These commits name Lunokod or the task's number: ${names}`, `В этих коммитах упомянут Lunokod или номер задачи: ${names}`)} />}
  </div>
}
