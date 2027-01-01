import "../inbox.css"
import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react"
import { cameFrom, entryRoute, go, goInstead, hrefOf, leave as leaveTo, newId, type Past, why } from "../app.ts"
import { closingOf } from "../model/closing.ts"
import type { Comment } from "../model/comments.ts"
import type { Enclosed } from "../model/enclosed.ts"
import { awaitsWord, entryAsks, entryBy, entryEnded, entryNeeds, entryPlace, entryTalks, entryWaits, type EntryWhole, type InboxEntry } from "../model/inbox.ts"
import { said, tr } from "../model/language.ts"
import { plain } from "../model/markdown.ts"
import { dayTime } from "../model/times.ts"
import { CallError } from "../net/link.ts"
import { toItem } from "../notify.ts"
import { Questions, Replies } from "./asks.tsx"
import { Composer } from "./composer.tsx"
import { FromItem, QuestionPictures, Thumbs } from "./enclosed.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { hideKeyboard } from "./keyboard.ts"
import { AuthorName, Beacon, CopyLine, IconPress, Output, Press } from "./parts.tsx"
import { Text, Words } from "./prose.tsx"
import { Comments } from "./task.tsx"
import { useApp, useEvery, useWatched, useWide } from "./use.ts"

// What waits for the person from all the projects, and the page of one of them. As InboxView.swift and EntryPage.swift.

export const entrySign = (e: InboxEntry): Sign => e.need === "allow" ? "lock" : e.need === "do" ? "hand" : e.need === "know" ? "info" : e.failed ? "warning" : "question"
const endedSign = (e: InboxEntry): Sign => e.how === "allowed" || e.how === "answered" ? "check" : e.how === "denied" ? "hand" : e.how === "read" ? "eye" : "minus"

/** `chat`: only that one's questions. */
export function InboxPage({ chat }: { chat?: string }) {
  const app = useWatched(useApp()), key = chat ?? "", room = useRef<HTMLDivElement>(null), end = useRef<HTMLDivElement>(null)
  const [past, set] = useState<Past | undefined>(() => app.past.get(key)), [trouble, fail] = useState(""), getting = useRef(false)
  const now = useRef(past), keep = (p: Past) => { now.current = p; app.past.set(key, p); set(p) }
  const mine = (all: InboxEntry[]) => all.filter(e => !chat || e.chat === chat), history = app.list?.rest.inbox?.history ?? 0, online = app.link.state === "online"
  const open = mine(app.inbox), waits = open.filter(entryWaits), read = open.filter(e => !entryWaits(e))

  /** One project's may be far apart among all the others'. */
  const older = async () => {
    if (getting.current) return
    getting.current = true
    try {
      for (let i = 0; i < 6 && now.current?.more; i++) {
        const p = await app.pastOf(now.current.last), was = now.current, rows = mine(p.rows).filter(e => !was.rows.some(x => x.id === e.id))
        keep({ ...was, rows: [...was.rows, ...rows], more: p.more && p.rows.length > 0, last: p.rows.at(-1)?.id ?? was.last })
        if (rows.length) break
      }
    } catch { /* the next time it's scrolled to */ } finally { getting.current = false }
  }
  // The first ones anew whenever something has been closed; what was scrolled to further down stays
  useEffect(() => {
    if (!online) return
    let over = false
    app.pastOf().then(p => {
      if (over) return
      const rest = (now.current?.rows ?? []).filter(e => !p.rows.some(x => x.id === e.id)), rows = [...mine(p.rows), ...rest]
      fail(""); keep(rest.length ? { ...now.current!, rows } : { rows, more: p.more, last: p.rows.at(-1)?.id ?? "", top: now.current?.top ?? 0 })
      if (rows.length < 8 && p.more) older()
    }, e => { if (!over && !now.current) fail(why(e)) })
    return () => { over = true }
  }, [history, online, chat])
  useEffect(() => {
    if (!end.current) return
    const eye = new IntersectionObserver(all => { if (all.some(e => e.isIntersecting)) older() }, { root: room.current, rootMargin: "500px" })
    eye.observe(end.current)
    return () => eye.disconnect()
  }, [past?.rows.length, past?.more])
  useLayoutEffect(() => { if (past?.top) room.current!.scrollTop = past.top }, [])

  const cards = (all: InboxEntry[]) => all.map(e => <Card key={e.id} e={e} project={!chat} />)
  return <div ref={room} className="page inbox" onScroll={e => { if (now.current) now.current.top = e.currentTarget.scrollTop }}><div className="page-in">
    {waits.length ? <><h2 className="attention">{tr("Waiting for you", "Ждут вас")} · {waits.length}</h2>{cards(waits)}</>
      : <div className="empty"><Icon of="tray" size={30} color="var(--faint)" /><h3>{tr("Nothing waits for you", "Вас ничего не ждёт")}</h3><p>{tr("Questions, requests for a permission and important news from all the projects come here.", "Сюда приходят вопросы, просьбы о разрешении и важные новости из всех проектов.")}</p></div>}
    {read.length > 0 && <><h2 className="accent">{tr("Important", "Важное")} · {read.length}</h2>{cards(read)}</>}
    {!!past?.rows.length && <><h2 className="muted">{tr("Closed", "Закрытые")}</h2>{cards(past.rows)}</>}
    {trouble ? <p className="muted">{trouble}</p> : (!past || past.more) && <div ref={end} className="inbox-more"><span className="spinner" /></div>}
  </div></div>
}

function Card({ e, project }: { e: InboxEntry; project: boolean }) {
  const over = !!e.closed, asks = plain(entryAsks(e)), at = e.closed ?? e.at
  return <a className={"inbox-card" + (over ? " over" : "")} href={hrefOf(entryRoute(e))}>
    <div className={"inbox-head " + (entryWaits(e) ? "attention" : over ? "muted" : "accent")}><Icon of={over ? endedSign(e) : entrySign(e)} size={14} /><span className="clamp2">{over ? entryEnded(e) : entryNeeds(e)}</span>{!!at && <span className="time">{dayTime(at)}</span>}</div>
    {asks && <div className="inbox-asks">{asks}</div>}
    {!over && <Thumbs entry={e.id} of={e.pictures} />}
    {!over && e.command && <div className="inbox-command">{e.command}</div>}
    <div className="inbox-foot">{project && <span className="violet cut">{entryPlace(e)}</span>}<span className="muted cut">{project && "· "}{e.title ? plain(e.title) : entryBy(e)}</span><span className="grow" />
      {e.busy && <Beacon is="busy" />}{!!e.comments && <span className="muted line"><Icon of="bubble" size={14} />{e.comments}</span>}</div>
  </a>
}

function Need({ e }: { e: InboxEntry }) {
  const notice = e.kind === "notice", over = !!e.closed && !notice
  return <span className={"need" + (entryWaits(e) ? " waits" : "")}><Icon of={over ? endedSign(e) : entrySign(e)} size={13} />{notice ? tr("Important", "Важное") : over ? tr("Closed", "Закрыт") : entryNeeds(e)}</span>
}

const Part = ({ name, children }: { name: string; children: ReactNode }) => <section className="entry-part"><h2>{name}</h2>{children}</section>
const withoutPictures = (s: string) => s.replace(/^[ \t]*!\[[^\]\n]*\]\([^)\n]*\)[ \t]*$/gm, "").trim()

/** A question, a request for a permission or an important notice, whole, for somebody who has read nothing else, with its comments below. */
export function EntryPage({ id, narrow }: { id: string; narrow: boolean }) {
  const app = useWatched(useApp()), row = app.list?.inbox.find(e => e.id === id), online = app.link.state === "online", three = useWide(800)
  const [whole, set] = useState<EntryWhole>(), [trouble, fail] = useState(""), [refused, refuse] = useState(false), [mine, say] = useState<Comment[]>([])
  const e = whole?.entry.closed ? whole.entry : row ?? whole?.entry, feed = useRef<HTMLDivElement>(null), again = useRef<{ said: string; id: string }>(undefined)
  const theirs = whole?.comments ?? [], all = [...theirs, ...mine.filter(c => !theirs.some(x => x.id === c.id))], last = all.at(-1)
  const load = async () => {
    try {
      const w = await app.entry(id)
      set(w); fail(""); refuse(false); say(m => m.filter(c => !w.comments?.some(x => x.id === c.id)))
    } catch (x) { if (x instanceof CallError && !x.lost) { refuse(true); fail(why(x)) } else if (!row) fail(why(x)) }
  }
  useEffect(() => { if (online) load() }, [id, JSON.stringify(row), online])
  // While an answer is awaited: its words come only whole
  const awaits = !!e && !refused && awaitsWord(e, all)
  // Seen: it needs nothing else
  useEffect(() => { if (e && e.kind === "notice" && !e.closed) app.readNotice(e) }, [e?.id])
  // A task's is the task's own page
  useEffect(() => { if (e?.task) goInstead(entryRoute(e)) }, [e?.task])
  const spoke = useRef(false)
  useEffect(() => { if (spoke.current && last) feed.current?.lastElementChild?.scrollIntoView({ block: last.by?.kind === "user" ? "center" : "start", behavior: "smooth" }) }, [last?.id])

  const from = cameFrom(), leave = () => leaveTo({ at: narrow ? "inbox" : "home" })
  useEffect(() => {
    const press = (k: KeyboardEvent) => { if (k.key === "Escape" && !k.defaultPrevented && !document.querySelector("dialog[open], [popover]:popover-open") && !(document.activeElement as HTMLElement | null)?.matches("textarea, input")) leave() }
    addEventListener("keydown", press)
    return () => removeEventListener("keydown", press)
  })
  /** A decision: the page goes, back to where it was opened. */
  const act = (f: () => Promise<unknown>) => { hideKeyboard(); f(); leave() }
  const speak = async (text: string, enclosed: Enclosed[]) => {
    // Once more after it didn't get there: under the same number, so that it isn't taken twice
    const key = text + "\n" + enclosed.length, cid = again.current?.said === key ? again.current.id : newId()
    again.current = { said: key, id: cid }
    const c: Comment = { id: "u-" + cid, at: Date.now(), by: { kind: "user" }, kind: "say", text, state: "sending" }
    if (enclosed.length) c.with = { pictures: enclosed.filter(x => x.is === "picture").length, files: enclosed.flatMap(x => x.is === "file" ? [{ name: x.name, size: x.file.size }] : []) }
    spoke.current = true; say(m => [...m.filter(x => x.id !== c.id), c])
    try { await app.comment(e!, text, enclosed, cid); again.current = undefined; say(m => m.map(x => x.id === c.id ? { ...x, state: undefined } : x)); load(); return true }
    catch (x) { say(m => m.filter(x => x.id !== c.id)); app.tell(why(x)); return false }
  }

  const talks = !!e && entryTalks(e) && !refused, keep = "entry " + id, page = e && !e.task
  const body = page && <div className="page-in">
    <div className="entry-top"><div className="line"><b className="violet cut grow">{entryPlace(e)}</b><Need e={e} /></div>
      {e.by && <div className="entry-by"><AuthorName of={e.by} here={e.project} round />{!!e.at && <span className="time">{dayTime(e.at)}</span>}</div>}</div>
    <Inside e={e} whole={whole} act={act} />
    {e.item && <button className="to-chat" onClick={() => { const at = { at: "chat", chat: e.chat! } as const; go(at); toItem(e.item!, hrefOf(at), () => goInstead({ at: "found", chat: e.chat!, q: "", item: e.item! })) }}><Icon of="bubble" size={15} />{tr("Show it in the chat", "Показать в чате")}<Icon of="right" size={11} color="var(--faint)" /></button>}
    {(talks || all.length > 0) && <section className="entry-comments"><h2>{tr("Comments", "Комментарии")}{all.length > 0 && <span className="said-n">{all.filter(c => c.kind !== "event" && c.kind !== "step").length || ""}</span>}</h2>
      {all.length ? <div ref={feed}><Comments all={all} here={e.project ?? ""} /></div> : !awaits && <p className="muted">{!e.closed && entryWaits(e) ? tr("Ask anything about it here. The question stays open till you decide.", "Здесь можно спросить о чём угодно. Вопрос останется открытым, пока вы не решите.") : tr("No comments", "Комментариев нет")}</p>}
      {awaits && <><Again look={load} />{e.by && <div className="line"><AuthorName of={e.by} here={e.project} round /><span className="muted shimmer">{tr("is writing an answer", "пишет ответ")}</span></div>}</>}</section>}
  </div>
  return <section className="pane side main entry-pane">
    <header><IconPress of={three && (!from || from.at === "home") ? "cross" : "left"} label={three && (!from || from.at === "home") ? tr("Close", "Закрыть") : tr("Back", "Назад")} onClick={leave} /><div className="head-name" />
      {page && !e.closed && e.kind === "question" && <More><button onClick={() => act(() => app.drop(e))}><Icon of="cross" size={15} />{tr("Leave it unanswered", "Оставить без ответа")}</button></More>}</header>
    {page ? <div className="page" onClick={hideKeyboard} onTouchMove={hideKeyboard} data-reply={talks ? keep : undefined}>{e.chat && e.item ? <FromItem chat={e.chat} item={e.item}>{body}</FromItem> : body}</div>
      : <div className="wait">{trouble ? <p className="muted">{trouble}</p> : <span className="spinner big" />}</div>}
    {page && talks && <Composer key={keep} keep={keep} hint={tr("Write a comment", "Написать комментарий")} send={speak} />}
  </section>
}
/** Looks again while it's there. */
function Again({ look }: { look(): void }) { useEvery(2500, "", look); return null }

/** What can be done with it besides. */
function More({ children }: { children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null)
  return <><IconPress of="dots" label={tr("More", "Ещё")} onClick={() => ref.current?.togglePopover()} /><div ref={ref} popover="auto" className="entry-menu" onClick={() => ref.current?.hidePopover()}>{children}</div></>
}

/** What it says, by its parts, and the buttons. */
function Inside({ e, whole, act }: { e: InboxEntry; whole?: EntryWhole; act(f: () => Promise<unknown>): void }) {
  const app = useApp(), it = whole?.item, notice = e.kind === "notice", b = e.brief, key = b?.secret, asks = entryAsks(e), ended = entryEnded(e)
  const before = e.kind === "question" && it?.question ? withoutPictures(closingOf({ ...it, replies: it.replies ?? [] }, it.text ?? "")!.rest) : "", happened = b?.happened ? said(b.happened) : before
  const then = key?.asks ? tr("Once the key is here, the work goes on by itself. Until then it waits.", "Как только ключ будет здесь, работа пойдёт дальше сама. До этого она ждёт.")
    : b?.then ?? (e.need === "allow" && !e.closed && e.command ? tr("If you allow it, the step runs once and the work goes on. If not, it doesn't run. Until you answer, it waits.", "Если разрешить, шаг выполнится один раз, и работа пойдёт дальше. Если нет, он не выполнится. Пока ответа нет, шаг ждёт.") : undefined)
  const question = <><div className="asked"><Words of={asks} /></div><QuestionPictures entry={e.id} of={e.pictures?.map(p => ({ ...p, in_text: false, ...(e.closed || notice ? { reply: undefined } : {}) }))} /></>
  const apart = key && <p className="muted">{key.asks ? tr("The key is given in the app: this page takes none.", "Ключ передают в приложении: эта страница ключей не принимает.") : tr("It's shown in the app: this page shows no secrets.", "Показано в приложении: эта страница секретов не показывает.")}</p>
  const ready = e.kind === "ask" && !!it?.request_id
  return <>
    {notice && <div className="entry-asks">{question}{apart}</div>}
    {happened && <Part name={tr("What happened", "Что произошло")}><Text of={happened} /></Part>}
    {b?.need && !key && <Part name={tr("What is needed from you", "Что нужно от вас")}><Text of={b.need} /></Part>}
    {!notice && (e.closed ? <div className="entry-asks">{question}{e.command && <Output of={e.command} max={14} className="command" />}</div>
      : e.kind === "ask" && it?.tool === "AskUserQuestion" ? <div className="question open"><Questions it={it} on={ready} send={a => act(() => app.allow(e, it, true, a))} /></div>
        : <div className="entry-asks">{question}
          {e.command && (e.kind === "signin" ? <CopyLine line={e.command} /> : <Output of={e.command} max={14} className="command" />)}
          {key?.asks ? apart : e.kind === "ask" ? <div className="presses"><Press off={!ready} onClick={() => act(() => app.allow(e, it!, false))}>{tr("Don't allow", "Не разрешать")}</Press><Press main off={!ready} onClick={() => act(() => app.allow(e, it!, true))}>{tr("Allow", "Разрешить")}</Press></div>
            : e.kind === "signin" ? <div className="presses"><Press main onClick={() => go({ at: "usage" })}>{tr("Agents and usage", "Агенты и расход")}</Press></div>
              : e.kind === "stopped" ? <div className="presses"><Press main onClick={() => act(() => app.goOn(e))}>{tr("Let the tasks go on", "Продолжить задачи")}</Press></div>
                : !!e.replies?.length && <Replies all={e.replies} on send={r => act(() => app.reply(e, r))} entry={e.id} pictures={e.pictures} />}</div>)}
    {then && <Part name={tr("What follows", "Что будет дальше")}><Text of={then} /></Part>}
    {b?.advice && <Part name={tr("The agent's advice", "Совет агента")}><Text of={b.advice} /></Part>}
    {ended && !notice && <div className={"entry-ended " + (e.how === "allowed" || e.how === "answered" ? "accent" : "muted")}><Icon of={endedSign(e)} size={16} /><span>{ended}</span></div>}
  </>
}
