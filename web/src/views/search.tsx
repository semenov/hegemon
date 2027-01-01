import "../search.css"
import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react"
import { flushSync } from "react-dom"
import { type App, go, goBack, goInstead, hrefOf, OpenChat, type Route, why } from "../app.ts"
import { timeOf } from "../model/items.ts"
import { tr } from "../model/language.ts"
import { plain } from "../model/markdown.ts"
import { type Found, placesOf, whoSaid, wordsOf } from "../model/search.ts"
import { dated, moment } from "../model/times.ts"
import { LineView } from "./feed.tsx"
import { Icon } from "./icons.tsx"
import { IconPress, Press } from "./parts.tsx"
import { ChatContext, useApp, useWatched } from "./use.ts"

/** One line to look for something in, the same over the list and in a chat. Arrows and Enter go to what's found under it, Escape is `away`. */
export function SearchField({ id, value, set, hint, step, enter, away, taken }: { id: string; value: string; set(s: string): void; hint: string; step(by: number): void; enter(): void; away(): void; taken?(e: HTMLInputElement): void }) {
  const ref = useRef<HTMLInputElement>(null)
  useEffect(() => { if (ref.current) taken?.(ref.current) })
  return <div className="search-field"><Icon of="search" size={16} color="var(--muted)" />
    <input ref={ref} id={id} value={value} placeholder={hint} aria-label={hint} autoComplete="off" autoCapitalize="none" spellCheck={false} enterKeyHint="search" onChange={e => set(e.target.value)} onKeyDown={e => {
      if (e.nativeEvent.isComposing || e.keyCode === 229) return
      if (e.key === "ArrowDown" || e.key === "ArrowUp") { if (e.altKey) return; e.preventDefault(); step(e.key === "ArrowDown" ? 1 : -1) }
      else if (e.key === "Enter") { e.preventDefault(); enter() }
      else if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); e.currentTarget.blur(); away() }
    }} />
    {value && <button aria-label={tr("Clear", "Очистить")} title={tr("Clear", "Очистить")} onClick={() => { set(""); ref.current?.focus() }}><Icon of="cross" size={13} color="var(--muted)" /></button>}
  </div>
}

/** A text with the words that are looked for. */
export function Marked({ text, words }: { text: string; words: string[] }) {
  const out: ReactNode[] = []
  let at = 0
  for (const [a, b] of placesOf(words, text)) { if (a < at) continue; out.push(text.slice(at, a), <mark key={a}>{text.slice(a, b)}</mark>); at = b }
  return <>{out}{text.slice(at)}</>
}

/** What's found in a chat, beside it or in its place. */
export function SearchPane({ open, route, narrow }: { open: OpenChat; route: Route & { at: "search" | "found" }; narrow: boolean }) {
  const s = useWatched(open.searching), chat = open.model, [q, type] = useState(route.q), here = route.at === "found" ? route.item : "", [at, move] = useState(0), list = useRef<HTMLDivElement>(null), found = s.found ?? []
  useEffect(() => { s.find(q) }, [q, s])
  const sought = useRef(s.words)
  useEffect(() => { if (sought.current !== s.words) { sought.current = s.words; move(0) } }, [s.words]) // not as one comes back to it
  useEffect(() => { const i = found.findIndex(f => f.id === here); if (i >= 0) move(i) }, [here, s.found])
  useEffect(() => { list.current?.querySelector(".found.at")?.scrollIntoView({ block: "nearest" }) }, [at])
  const back = () => goBack({ at: "chat", chat: chat.id })
  const to = (f: Found): Route => ({ at: "found", chat: chat.id, q: q.trim(), item: f.id })
  const see = (i: number) => { const f = found[i]; if (f) { move(i); (here ? goInstead : go)(to(f)) } }
  const more = () => { const e = list.current; if (e && !s.problem && e.scrollHeight - e.clientHeight - e.scrollTop < 500) s.more() }
  return <section className={"pane side search" + (narrow ? " main" : "")} aria-label={tr("Search in the chat", "Поиск по чату")}>
    <header>{narrow && <IconPress of="left" label={tr("Back", "Назад")} onClick={back} />}
      <SearchField id="find-here" value={q} set={v => { type(v); goInstead({ at: "search", chat: chat.id, q: v.trim() }) }} hint={tr("Words from any message", "Слова из любого сообщения")} away={back}
        step={by => { const n = Math.max(0, Math.min(found.length - 1, at + by)); move(n); if (here && !narrow) see(n) }} enter={() => see(at)}
        taken={e => { if (!e.dataset.met) { e.dataset.met = "1"; if (route.at === "search") e.focus({ preventScroll: true }) } }} />
      {!narrow && <IconPress of="cross" label={tr("Close search", "Закрыть поиск")} onClick={back} />}</header>
    <div className="results" ref={list} onScroll={more}>
      {found.map((f, i) => { const m = moment(f.ts); return <a key={f.id} className={"found" + (i === at ? " at" : "") + (f.id === here ? " on" : "")} aria-current={f.id === here || undefined} href={hrefOf(to(f))} onClick={e => { if (!e.metaKey && !e.ctrlKey && !e.shiftKey) { e.preventDefault(); see(i) } }}>
        <span className="line small"><b className={"cut" + (f.mine ? "" : " violet")}>{whoSaid(f, chat.meta)}</b>{m !== undefined && <span className="time at-end">{dated(m)}</span>}</span>
        <span className="words"><Marked text={plain(f.found ?? "")} words={s.words} /></span></a> })}
      {s.problem ? <div className="wait again"><p className="muted">{s.problem}</p><Press small onClick={() => found.length ? s.more() : s.find(q, true)}>{tr("Try again", "Попробовать снова")}</Press></div>
        : s.busy ? <div className="wait short"><span className="spinner" /></div>
          : s.next ? <button className="more" onClick={() => s.more()}>{tr("Show earlier", "Показать раньше")}</button>
            : s.found && !found.length && <div className="wait short muted">{tr("Nothing found", "Ничего не нашлось")}</div>}
    </div>
  </section>
}

/** The conversation around what was found, as it was: to read, with more of it on both sides. The chat itself keeps its place. */
class Piece {
  readonly open: OpenChat
  fetching: "before" | "after" | "" = ""
  problem = ""
  private app: App
  constructor(app: App, chat: string) { this.app = app; this.open = new OpenChat(app, chat); this.open.model.piece = this.open.model.unfolded = true }
  private ask(what: string, item: string) { return this.app.link.call("GET", `/api/chats/${encodeURIComponent(this.open.model.id)}/around?${what}=${encodeURIComponent(item)}`, undefined, { timeout: 40_000 }) }
  async load(item: string, from: OpenChat) {
    const m = this.open.model
    this.problem = ""; m.changed()
    try {
      const b = await this.ask("item", item)
      m.apply({ t: "snap", items: b.items, meta: { ...from.model.meta, questions: undefined }, todos: from.model.todos.rows, done_todos: from.model.done.rows, earlier: b.earlier })
      m.later = b.later ?? 0
    } catch (e) { this.problem = why(e) }
    m.changed()
  }
  async more(side: "before" | "after", placing: (change: () => void) => void) {
    const m = this.open.model, edge = side === "before" ? m.first : m.last
    if (this.fetching || !edge || !(side === "before" ? m.earlier : m.later)) return
    this.fetching = side; m.changed()
    try {
      const b = await this.ask(side, edge)
      this.fetching = ""
      if (side === "before") placing(() => m.before(b.items ?? [], b.earlier ?? 0)); else m.after(b.items ?? [], b.later ?? 0)
    } catch (e) { this.fetching = ""; m.changed(); this.app.tell(why(e)) }
  }
}

export function FoundPane({ open, route, back }: { open: OpenChat; route: Route & { at: "found" }; back: boolean }) {
  const app = useApp(), [p] = useState(() => new Piece(app, open.model.id)), chat = useWatched(p.open.model), box = useRef<HTMLDivElement>(null), known = useWatched(open.model).loaded, landed = useRef(false)
  const it = chat.item(route.item), at = it && timeOf(it), row = () => document.getElementById("p-" + route.item.replace(/^u-/, "local-"))
  useEffect(() => { if (known) p.load(route.item, open) }, [p, known])
  useLayoutEffect(() => {
    const e = box.current, r = row()
    if (!chat.loaded || !e) return
    const words = r ? light(r, wordsOf(route.q)) : []
    if (landed.current || !r) return
    landed.current = true
    const top = e.getBoundingClientRect().top, first = words[0]?.getBoundingClientRect()
    e.scrollTop += r.getBoundingClientRect().top - top - 40
    // Far down in a long one: to the words
    if (first && first.top - r.getBoundingClientRect().top > e.clientHeight * 0.6) e.scrollTop += words[0].getBoundingClientRect().top - top - e.clientHeight * 0.35
  })
  useEffect(() => () => { CSS.highlights?.delete("found") }, [])
  /** What one reads stays where it is as more comes in above. */
  const placing = (change: () => void) => {
    const e = box.current!, top = e.getBoundingClientRect().top, mark = [...e.querySelectorAll('[id^="p-"]')].find(c => c.getBoundingClientRect().bottom > top), was = mark?.getBoundingClientRect().top
    flushSync(change)
    if (mark?.isConnected) e.scrollTop += mark.getBoundingClientRect().top - was!
  }
  const onScroll = () => {
    const e = box.current!
    if (e.scrollTop < 200) p.more("before", placing); else if (e.scrollHeight - e.clientHeight - e.scrollTop < 400) p.more("after", placing)
  }
  const More = ({ side, words }: { side: "before" | "after"; words: string }) => <div className="middle more-room"><button className="earlier" disabled={!!p.fetching} onClick={() => p.more(side, placing)}>{p.fetching === side && <span className="spinner" />}{words}</button></div>
  return <ChatContext value={p.open}><div className="pane found-pane">
    <header>{back && <IconPress of="left" label={tr("Back", "Назад")} onClick={() => goBack({ at: "search", chat: chat.id, q: route.q })} />}
      <div className="head-name"><h1 className="cut">{at === undefined ? tr("Search in the chat", "Поиск по чату") : dated(at)}</h1></div>
      <a className="pill" aria-label={tr("To the end of the chat", "В конец чата")} href={hrefOf({ at: "chat", chat: chat.id })}><Icon of="arrowDown" size={15} color="var(--violet)" /><span className="wide-only">{tr("To the end of the chat", "В конец чата")}</span></a></header>
    <div className="feed-room"><div className="feed" ref={box} tabIndex={-1} onScroll={onScroll} data-reply={chat.id}><div className="feed-in">
      {!chat.loaded ? <div className="wait again">{p.problem || open.refused ? <><p className="muted">{p.problem || open.refused}</p><Press small onClick={() => p.load(route.item, open)}>{tr("Try again", "Попробовать снова")}</Press></> : <span className="spinner big" />}</div> : <>
        {chat.earlier > 0 && <More side="before" words={tr("Show earlier", "Показать раньше")} />}
        {chat.lines.map(l => l.is !== "earlier" && <LineView key={l.key} l={l} pre="p-" lit={l.is === "row" && l.row.some(b => b.id === route.item)} />)}
        {chat.later > 0 && <More side="after" words={tr("Show later", "Показать дальше")} />}</>}
    </div></div></div>
  </div></ChatContext>
}

/** Marks the words in what's drawn, without touching it. A browser that can't has the message lit up all the same. */
function light(e: HTMLElement, words: string[]): Range[] {
  if (!CSS.highlights) return []
  const walk = document.createTreeWalker(e, NodeFilter.SHOW_TEXT), nodes: { n: Text; from: number }[] = []
  let text = ""
  while (walk.nextNode()) { const n = walk.currentNode as Text; nodes.push({ n, from: text.length }); text += n.data }
  const node = (at: number) => nodes.findLast(x => x.from <= at)!
  const all = placesOf(words, text).map(([a, b]) => { const r = document.createRange(), x = node(a), y = node(b - 1); r.setStart(x.n, a - x.from); r.setEnd(y.n, b - y.from); return r })
  CSS.highlights.set("found", new Highlight(...all))
  return all
}
