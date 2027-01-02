import { useEffect, useMemo, useState } from "react"
import { type App, go } from "../app.ts"
import { type Chat, idThere, saidIn } from "../model/chat.ts"
import { tr } from "../model/language.ts"
import { codeIn, codeQuote, partOf, quoteOf, splitQuotes } from "../model/quote.ts"
import { pickedLines } from "./code.tsx"
import { Icon } from "./icons.tsx"
import { hideKeyboard } from "./keyboard.ts"
import { Typed } from "./prose.tsx"
import { useApp } from "./use.ts"
import { written } from "./number.tsx"

/** A quote as it looks in the box and in the message sent. */
function Quote({ of, whole }: { of: string; whole?: boolean }) {
  const c = codeIn(of), cut = whole ? "" : " clamp3"
  return <div className="said-quote">{c?.place && <div className="mono violet cut">{c.place}</div>}<div className={(c ? "mono " : "") + "typed" + cut}>{c ? c.text : of}</div></div>
}

/** Over the words, in the box. */
export function QuotesOver({ all, remove }: { all: string[]; remove?(i: number): void }) {
  return <div className="quotes">{all.map((q, i) => <div key={i} className="line"><Quote of={q} />{remove && <button className="icon-press small" aria-label={tr("Remove the quote", "Убрать цитату")} title={tr("Remove the quote", "Убрать цитату")} onClick={() => remove(i)}><Icon of="cross" size={12} /></button>}</div>)}</div>
}

/** The person's words, with what they answer over them; a long quote opens by a click. */
export function SaidWords({ of }: { of: string }) {
  const { quotes, words } = useMemo(() => splitQuotes(of), [of]), [whole, set] = useState(false)
  if (!quotes.length) return <div className="typed"><Typed of={of} /></div>
  return <div className="said">{quotes.map((q, i) => <button key={i} aria-expanded={whole} onClick={() => { if (getSelection()?.isCollapsed !== false) set(!whole) }}><Quote of={q} whole={whole} /></button>)}{words && <div className="typed"><Typed of={words} /></div>}</div>
}

/** Begins a topic from a message, or from the part of it that's selected. */
export function discuss(app: App, chat: Chat, item: string, text: string, part?: string) {
  app.discuss({ chat: chat.id, item, from: chat.meta.project || tr("General chat", "Общий чат"), text: text.trim(), part: part && partOf(part, text) })
}
/** The message that all of what's selected is in, if it can be talked over apart: an answer, or one of the person's own. Rows are `r-<item>` (feed.tsx). */
function messageAt(app: App, e: Element) {
  const row = e.closest('[id^="r-"]'), room = e.closest<HTMLElement>(".feed[data-reply]")
  if (!row || !room) return
  const chat = app.chat(room.dataset.reply!).model, id = idThere(row.id.slice(2)), b = chat.boxes.find(b => idThere(b.id) === id), it = b?.item
  if (!b || !it || !chat.discussable || b.streaming || it.parent || !it.text || !(it.kind === "text" || it.kind === "user" && !it.state?.match(/^(sending|failed)$/))) return
  return { chat, item: id, text: saidIn(b) }
}

type Picked = { box: string; quote: string; text: string; at: Element; lines?: boolean; x: number; y: number; under: boolean }
/** What's selected, if there's a box it can be answered in: whatever holds such texts says which by `data-reply`. */
function picked(): Picked | undefined {
  const s = getSelection()
  if (!s?.rangeCount || s.isCollapsed) return
  const said = written(s), r = s.getRangeAt(0), of = (n: Node) => n instanceof Element ? n : n.parentElement, common = of(r.commonAncestorContainer), room = common?.closest<HTMLElement>("[data-reply]")
  if (!room || common!.closest("textarea, input")) return
  // Of a file, lines: a long one isn't gone through letter by letter
  const lines = pickedLines(room, r), code = common!.closest<HTMLElement>(".code"), text = lines ? undefined : quoteOf(said)
  const quote = lines ? lines.quote : text && code ? codeQuote(said.replace(/^\n+|\n+$/g, ""), code.dataset.lang) : text
  if (!quote) return
  const see = (room.closest(".feed, .page") ?? room).getBoundingClientRect(), shown = (lines ? lines.at.map(l => l.getBoundingClientRect()) : [...r.getClientRects()].filter(b => b.width > 0)).filter(b => b.bottom > see.top && b.top < see.bottom)
  if (!shown.length) return
  // A phone has a menu of its own at what's selected, above it or right under it: there the button stands at the foot of what's read, away from both
  const pills = room.closest(".chat-in")?.querySelector<HTMLElement>(".over-field")?.offsetHeight ?? 0, touch = matchMedia("(pointer: coarse)").matches, under = touch || shown[0].top - see.top < 46, at = under ? shown.at(-1)! : shown[0], x = lines ? Math.min(at.left + 190, at.left + at.width / 2) : at.left + at.width / 2
  return { box: room.dataset.reply!, quote, text: said, at: common!, lines: !!lines, under, x, y: Math.min(touch ? Math.max(at.bottom + 8, see.bottom - 52 - pills) : under ? at.bottom + 8 : at.top - 8, innerHeight - 50) }
}

/** "Reply" at what's selected. */
export function ReplyOver() {
  const app = useApp(), [at, set] = useState<Picked>()
  useEffect(() => {
    let down = false, t: ReturnType<typeof setTimeout> | undefined
    const look = () => { clearTimeout(t); t = setTimeout(() => set(down ? undefined : picked()), 120) }
    const press = (e: PointerEvent) => { if ((e.target as Element).closest?.(".reply-over")) return; down = e.pointerType === "mouse"; set(undefined) }, up = () => { down = false; look() }, away = () => { set(undefined); look() }
    document.addEventListener("selectionchange", look); addEventListener("pointerdown", press, true); addEventListener("pointerup", up, true); addEventListener("scroll", away, true); addEventListener("resize", away)
    return () => { clearTimeout(t); document.removeEventListener("selectionchange", look); removeEventListener("pointerdown", press, true); removeEventListener("pointerup", up, true); removeEventListener("scroll", away, true); removeEventListener("resize", away) }
  }, [])
  if (!at) return null
  const reply = () => {
    getSelection()?.removeAllRanges(); set(undefined)
    app.drafts.quote(at.box, at.quote)
    // Out of a place that was found: the box is the chat's
    if (app.route.at === "found") go({ at: "chat", chat: at.box })
  }
  const said = at.lines ? undefined : messageAt(app, at.at), side = said ? Math.min(innerWidth / 2, 175) : 110
  const apart = () => { getSelection()?.removeAllRanges(); set(undefined); hideKeyboard(); discuss(app, said!.chat, said!.item, said!.text, at.text) }
  return <div className={"reply-over" + (at.under ? " below" : "")} style={{ left: Math.max(side, Math.min(innerWidth - side, at.x)), top: at.y }} onMouseDown={e => e.preventDefault()}>
    <button onClick={reply}><Icon of="into" size={15} color="var(--violet)" />{at.lines ? tr("Write about it", "Написать об этом") : tr("Reply", "Ответить")}</button>
    {said && <button onClick={apart}><Icon of="talk" size={15} color="var(--violet)" />{tr("Discuss separately", "Обсудить отдельно")}</button>}</div>
}
