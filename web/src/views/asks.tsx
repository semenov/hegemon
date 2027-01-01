import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react"
import type { Box, Chat } from "../model/chat.ts"
import { entryRoute, hrefOf } from "../app.ts"
import type { InboxEntry, QuestionPicture } from "../model/inbox.ts"
import { asksNow, engineTitle, given, type Item, str, works } from "../model/items.ts"
import { many, tr } from "../model/language.ts"
import { toolInfo } from "../model/tools.ts"
import { FromItem, QuestionPictures, ReplyPicture } from "./enclosed.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { AuthorName, Press } from "./parts.tsx"
import { Prose, Words } from "./prose.tsx"
import { Inside } from "./tool.tsx"
import { useApp, useChat, useWatched } from "./use.ts"

/** What an answer ends with, and what's to be done with it. As Asks.kt. */
type Stand = "open" | "coming" | "settled" /** It went by itself while one looked. */ | "gone" | null
function standOf(b: Box, chat: Chat): Stand {
  const last = chat.isLastWord(b)
  return b.item.settled ? last ? "settled" : null : chat.open(b) ? "open" : chat.answeredHere.has(b.id) ? null : chat.gone.has(b.id) ? "gone" : last && (b.streaming || works(chat.state)) ? "coming" : null
}

/** In as little height as they can be read in, as the app's ReplyGrid: one row if each fits in a line; two or three that don't, side by side in two
    lines; four, two by two; longer ones one under another. No word is broken for it. */
function columns(box: HTMLElement) {
  const all = [...box.children] as HTMLElement[], n = all.length, width = box.clientWidth, gap = 8
  if (!n || !width) return
  const part = (k: number) => (width - gap * (k - 1)) / k, lay = (s: string) => { box.style.gridTemplateColumns = s }
  for (const e of all) e.style.gridColumn = ""
  box.style.alignItems = "start"; lay(`repeat(${n}, max-content)`)
  const own = all.map(e => e.getBoundingClientRect().width), one = Math.max(...all.map(e => e.offsetHeight)), sum = own.reduce((a, b) => a + b, 0), more = (width - gap * (n - 1) - sum) / n
  if (more >= 0) lay(own.every(w => w <= part(n)) ? `repeat(${n}, minmax(0, 1fr))` : own.map(w => `minmax(0, ${w + more}fr)`).join(" "))
  else {
    const k = n > 3 ? 2 : n
    lay(`repeat(${k}, minmax(0, 1fr))`)
    if (k > 1 && !all.every(e => e.scrollWidth <= e.clientWidth && e.offsetHeight < one * 1.8)) lay("minmax(0, 1fr)")
    else if (n % k) all[n - 1].style.gridColumn = "1 / -1"
  }
  box.style.alignItems = ""
}

/** Ready answers. A click meant for what was here a moment ago doesn't count. */
export function Replies({ all, on, send, entry, pictures }: { all: string[]; on: boolean; send(s: string): void; /** The inbox's number of the question, and its pictures: one that stands for an answer is over it. */ entry?: string; pictures?: QuestionPicture[] }) {
  const since = useRef(0), key = on + all.join("\n")
  useEffect(() => { since.current = performance.now() }, [key])
  const box = useRef<HTMLDivElement>(null)
  useLayoutEffect(() => {
    const e = box.current!, look = () => columns(e), w = new ResizeObserver(look)
    look(); w.observe(e); document.fonts?.ready.then(look)
    return () => w.disconnect()
  }, [key])
  const press = (r: string) => <button key={r} disabled={!on} onClick={() => { if (performance.now() - since.current > 600) send(r) }}><Words of={r} /></button>
  const shown = entry ? all.flatMap(r => pictures?.find(p => p.reply === r) ?? []) : [], plain = all.filter(r => !shown.some(p => p.reply === r))
  return <>{!!shown.length && <Pictured entry={entry!} of={shown} press={press} send={on ? send : undefined} />}<div ref={box} className="replies">{plain.map(press)}</div></>
}

/** The answers with a picture over each, as the app's PictureReplies: all as high for their width as the highest, within reason; wide ones one under another,
    three in a row, else two; three with long names beside their pictures. */
function Pictured({ entry, of, press, send }: { entry: string; of: QuestionPicture[]; press(r: string): ReactNode; send?: (r: string) => void }) {
  const n = of.length, shape = 1 / Math.min(n > 3 ? 1.5 : 2.2, Math.max(.45, ...of.map(p => Math.max(p.h ?? 1, 1) / Math.max(p.w ?? 1, 1)))), beside = n === 3 && shape < 1.7 && of.some(p => p.reply!.length > 14)
  const across = beside || shape > 1.7 || n === 1 ? 1 : n === 3 ? 3 : 2
  return <div className={"replies shown" + (beside ? " beside" : "")} style={{ gridTemplateColumns: `repeat(${across}, minmax(0, 1fr))` }}>{of.map((p, i) => <div key={p.id}><ReplyPicture entry={entry} of={of} at={i} shape={shape} send={send} />{press(p.reply!)}</div>)}</div>
}

export function Answer({ box }: { box: Box }) {
  useWatched(box)
  const open = useChat()!, end = box.closing
  // Whether it's still open is known to the chat, not to the answer
  return <FromItem chat={open.model.id} item={box.id}>{(!end || box.blocks.length > 0) && <Prose blocks={box.blocks} />}{end && <Question box={box} key={open.model.id} />}</FromItem>
}

function Question({ box }: { box: Box }) {
  const open = useChat()!, chat = useWatched(open.model), end = box.closing!, stand = standOf(box, chat), entry = `q/${chat.id}/${box.id}`, pictures = (chat.open(box) ?? chat.gone.get(box.id))?.pictures
  // A computer that keeps no questions, and an answer that doesn't end with its question: the buttons alone, as the app's QuickReplies
  if (!stand && !chat.meta.holds && end.replies.length > 0 && chat.repliesLive(box)) return <>{end.question && <div className={box.blocks.length ? "after" : ""}><Words of={end.question} /></div>}<div className="quick">{end.replies.map(r => <button key={r} onClick={() => open.send(r, [], { answers: box.id })}><Words of={r} /></button>)}</div></>
  if (!stand) return end.question ? <div className={box.blocks.length ? "after" : ""}><Words of={end.question} /></div> : null
  return <div className={"question " + stand}>
    <div className="question-head"><div className="asked"><Words of={end.question ?? tr("Your answer?", "Что ответить?")} /></div>
      {stand === "open" && <button className="icon-press small" aria-label={tr("Leave the question unanswered", "Оставить вопрос без ответа")} title={tr("Leave the question unanswered", "Оставить вопрос без ответа")} onClick={() => open.drop(box.id)}><Icon of="cross" size={14} /></button>}
    </div>
    <QuestionPictures entry={entry} of={pictures} />
    {end.replies.length > 0 && <Replies all={end.replies} on={stand === "open"} send={r => open.send(r, [], { answers: box.id })} entry={entry} pictures={pictures} />}
    <div className="question-foot">{stand === "open" ? <Discuss entry={entry} /> : stand === "settled" ? <><Icon of="check" size={14} />{tr("Answered in the task", "Отвечено в задаче")}</>
      : stand === "gone" && <><Icon of="minus" size={14} />{tr("Not waiting for an answer any more", "Ответ больше не нужен")}</>}</div>
  </div>
}

/** Under a question or a request: the way to its page, where one can ask about it first. */
function Discuss({ entry }: { entry: string }) {
  const app = useWatched(useApp()), e: InboxEntry = app.list?.inbox.find(e => e.id === entry) ?? { id: entry }, n = e.comments ?? 0
  return <a className="discuss" href={hrefOf(entryRoute(e))}><Icon of="bubble" size={14} />{e.busy ? <span className="shimmer">{tr("Being answered", "Вам отвечают")}</span>
    : n ? tr(n === 1 ? "1 comment" : `${n} comments`, many(n, "комментарий", "комментария", "комментариев")) : tr("Ask about it", "Спросить подробнее")}<Icon of="right" size={11} color="var(--faint)" /></a>
}

/** The agent waits for a yes, or for answers of its own questions. */
export function AskCard({ box }: { box: Box }) {
  const open = useChat()!, chat = useWatched(open.model), it = useWatched(box).item, way = chat.answering.get(it.id)
  const asks = asksNow(it), waits = way === "sending" || way === "taken", on = asks && !waits && !chat.piece && !!it.request_id
  const answer = (allow: boolean, answers?: Record<string, string>) => open.answer(it.id, it.request_id!, allow, answers)
  return <div className={"question" + (asks ? " open" : "")}>
    {it.by && <AuthorName of={it.by} here={chat.meta.project} />}
    {it.tool === "AskUserQuestion" ? <Questions it={it} on={on} send={a => answer(true, a)} /> : <Permission it={it} asks={asks} on={on} answer={answer} />}
    {waits ? <div className="muted small">{tr("Sending the answer…", "Отправляю ответ…")}</div>
      : way ? <div className="bad small">{tr("The answer wasn't sent: ", "Ответ не отправлен: ") + way.failed}</div>
        : asks ? !chat.piece && <div className="question-foot"><Discuss entry={`a/${chat.id}/${it.id}`} /></div> : <Outcome it={it} />}
  </div>
}
function Outcome({ it }: { it: Item }) {
  const [sign, words, color]: [Sign, string, string] = it.state === "answered" ? ["checkFull", it.answer ?? tr("Answered", "Есть ответ"), "var(--green)"]
    : it.state === "allowed" ? ["checkFull", tr("Allowed", "Разрешено"), "var(--green)"] : it.state === "denied" ? ["handFull", tr("Not allowed", "Не разрешено"), "var(--red)"]
      : ["minusCircle", tr("No longer needed", "Уже не нужно"), "var(--muted)"]
  return <div className="line small" style={{ color }}><Icon of={sign} size={14} /><span>{words}</span></div>
}
function Permission({ it, asks, on, answer }: { it: Item; asks: boolean; on: boolean; answer(allow: boolean): void }) {
  const info = toolInfo(it), agent = engineTitle(useChat()!.model.meta.engine)
  return <>
    <div className="asked plain">{agent + tr(" wants to: ", " просит разрешения: ") + info.title.slice(0, 1).toLowerCase() + info.title.slice(1)}</div>
    <Inside it={it} detail={info.detail} asks />
    {asks && <div className="presses"><Press off={!on} onClick={() => answer(false)}>{tr("Don't allow", "Не разрешать")}</Press><Press main off={!on} onClick={() => answer(true)}>{tr("Allow", "Разрешить")}</Press></div>}
  </>
}

export function Questions({ it, on, send }: { it: Item; on: boolean; send(a: Record<string, string>): void }) {
  const all: any[] = (Array.isArray(given(it)?.questions) ? given(it).questions : []).filter((q: any) => str(q, "question")), asks = asksNow(it)
  const [picked, pick] = useState<Record<string, string[]>>({}), [other, type] = useState<Record<string, string>>({})
  const several = all.length > 1 || all.some(q => q.multiSelect), key = (q: any) => str(q, "question")
  const said = (q: any, p = picked) => [...p[key(q)] ?? [], (other[key(q)] ?? "").trim()].filter(Boolean).join(", ")
  const done = (p = picked) => send(Object.fromEntries(all.map(q => [key(q), said(q, p)])))
  const choose = (q: any, label: string) => {
    const k = key(q), was = picked[k] ?? [], now = { ...picked, [k]: was.includes(label) ? was.filter(l => l !== label) : q.multiSelect ? [...was, label] : [label] }
    if (several) pick(now); else done({ [k]: [label] })
  }
  return <>{all.map((q, i) => <div key={i} className="asking">
    {str(q, "header") && <div className="small muted">{str(q, "header")}</div>}
    <div className="asked"><Words of={key(q)} /></div>
    {asks && <>
      <div className="options">{(Array.isArray(q.options) ? q.options : []).map((o: any, j: number) => {
        const label = str(o, "label"), chosen = (picked[key(q)] ?? []).includes(label)
        return <button key={j} disabled={!on} aria-pressed={several ? chosen : undefined} className={chosen ? "chosen" : ""} onClick={() => choose(q, label)}>
          {q.multiSelect && <Icon of={chosen ? "boxFull" : "box"} size={16} />}<span><b>{label}</b>{str(o, "description") && <span className="muted">{str(o, "description")}</span>}</span>
        </button>
      })}</div>
      <form className="other" onSubmit={e => { e.preventDefault(); if (!several && on && said(q)) done() }}>
        <input value={other[key(q)] ?? ""} disabled={!on} placeholder={tr("Something else…", "Другое…")} aria-label={tr("Something else…", "Другое…")} onChange={e => type({ ...other, [key(q)]: e.target.value })} />
        {!several && (other[key(q)] ?? "").trim() && <button className="send" disabled={!on} aria-label={tr("Send", "Отправить")}><Icon of="arrowUp" size={18} /></button>}
      </form>
    </>}
  </div>)}
    {asks && several && <Press main off={!on || all.some(q => !said(q))} onClick={() => done()}>{tr("Send answers", "Отправить ответы")}</Press>}
  </>
}
