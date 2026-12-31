import { useEffect, useRef, useState } from "react"
import type { Box, Chat } from "../model/chat.ts"
import type { QuestionPicture } from "../model/inbox.ts"
import { asksNow, engineTitle, given, type Item, str, works } from "../model/items.ts"
import { tr } from "../model/language.ts"
import { toolInfo } from "../model/tools.ts"
import { FromItem, QuestionPictures, ReplyPicture } from "./enclosed.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { AuthorName, Press } from "./parts.tsx"
import { Prose, Words } from "./prose.tsx"
import { Inside } from "./tool.tsx"
import { useChat, useWatched } from "./use.ts"

/** What an answer ends with, and what's to be done with it. As Asks.kt. */
type Stand = "open" | "coming" | "settled" | null
function standOf(b: Box, chat: Chat): Stand {
  const last = chat.isLastWord(b)
  return b.item.settled ? last ? "settled" : null : chat.open(b) ? "open" : chat.answeredHere.has(b.id) ? null : last && (b.streaming || works(chat.state)) ? "coming" : null
}

/** Ready answers. A click meant for what was here a moment ago doesn't count. */
export function Replies({ all, on, send, entry, pictures }: { all: string[]; on: boolean; send(s: string): void; /** The inbox's number of the question, and its pictures: one that stands for an answer is over it. */ entry?: string; pictures?: QuestionPicture[] }) {
  const since = useRef(0), key = on + all.join("\n")
  useEffect(() => { since.current = performance.now() }, [key])
  const shown = entry ? all.flatMap(r => pictures?.find(p => p.reply === r) ?? []) : []
  return <div className={"replies" + (shown.length ? " shown" : "")}>{all.map((r, i) => {
    const button = <button key={i} disabled={!on} onClick={() => { if (performance.now() - since.current > 600) send(r) }}><Words of={r} /></button>, at = shown.findIndex(p => p.reply === r)
    return at < 0 ? button : <div key={i}><ReplyPicture entry={entry!} of={shown} at={at} />{button}</div>
  })}</div>
}

export function Answer({ box }: { box: Box }) {
  useWatched(box)
  const open = useChat()!, end = box.closing
  // Whether it's still open is known to the chat, not to the answer
  return <FromItem chat={open.model.id} item={box.id}>{(!end || box.blocks.length > 0) && <Prose blocks={box.blocks} />}{end && <Question box={box} key={open.model.id} />}</FromItem>
}

function Question({ box }: { box: Box }) {
  const open = useChat()!, chat = useWatched(open.model), end = box.closing!, stand = standOf(box, chat), entry = `q/${chat.id}/${box.id}`, pictures = chat.open(box)?.pictures
  if (!stand) return end.question ? <div className={box.blocks.length ? "after" : ""}><Words of={end.question} /></div> : null
  return <div className={"question " + stand}>
    <div className="question-head"><div className="asked"><Words of={end.question ?? tr("Your answer?", "Что ответить?")} /></div>
      {stand === "open" && <button className="icon-press small" aria-label={tr("Leave the question unanswered", "Оставить вопрос без ответа")} title={tr("Leave the question unanswered", "Оставить вопрос без ответа")} onClick={() => open.drop(box.id)}><Icon of="cross" size={14} /></button>}
    </div>
    <QuestionPictures entry={entry} of={pictures} />
    {end.replies.length > 0 && <Replies all={end.replies} on={stand === "open"} send={r => open.send(r, [], { answers: box.id })} entry={entry} pictures={pictures} />}
    {stand === "settled" && <div className="muted small line"><Icon of="check" size={14} />{tr("Answered in the task", "Отвечено в задаче")}</div>}
  </div>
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
        : !asks && <Outcome it={it} />}
  </div>
}
function Outcome({ it }: { it: Item }) {
  const [sign, words, color]: [Sign, string, string] = it.state === "answered" ? ["check", it.answer ?? tr("Answered", "Есть ответ"), "var(--green)"]
    : it.state === "allowed" ? ["check", tr("Allowed", "Разрешено"), "var(--green)"] : it.state === "denied" ? ["hand", tr("Not allowed", "Не разрешено"), "var(--red)"]
      : ["minus", tr("No longer needed", "Уже не нужно"), "var(--muted)"]
  return <div className="line small" style={{ color }}><Icon of={sign} size={14} /><span>{words}</span></div>
}
function Permission({ it, asks, on, answer }: { it: Item; asks: boolean; on: boolean; answer(allow: boolean): void }) {
  const info = toolInfo(it), agent = engineTitle(useChat()!.model.meta.engine)
  return <>
    <div className="asked plain">{agent + tr(" wants to: ", " просит разрешения: ") + info.title.slice(0, 1).toLowerCase() + info.title.slice(1)}</div>
    <Inside it={it} detail={info.detail} />
    {asks && <div className="presses"><Press off={!on} onClick={() => answer(false)}>{tr("Don't allow", "Не разрешать")}</Press><Press main off={!on} onClick={() => answer(true)}>{tr("Allow", "Разрешить")}</Press></div>}
  </>
}

function Questions({ it, on, send }: { it: Item; on: boolean; send(a: Record<string, string>): void }) {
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
          {q.multiSelect && <Icon of={chosen ? "check" : "circle"} size={16} />}<span><b>{label}</b>{str(o, "description") && <span className="muted">{str(o, "description")}</span>}</span>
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
