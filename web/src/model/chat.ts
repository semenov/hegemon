import { type Closing, closingIn, closingOf, withoutBareBullet } from "./closing.ts"
import { asksChat, asksNow, type ChatMeta, type ChatState, hasId, isBusy, isNews, isNudge, isQuiet, isUnknown, type Item, type NewsLine, onItsWay, type OpenQuestion, readItem, timeOf, works } from "./items.ts"
import { readTarget } from "./linkTarget.ts"
import { type Block, Written } from "./markdown.ts"
import { Rows } from "./rows.ts"
import type { Todo } from "./tasks.ts"
import { type Ms, sameDay } from "./times.ts"
import { Watched } from "./watched.ts"

export const LOCAL = "local-"
/** The number the computer gives, or will give, a message written here. */
export const idThere = (id: string) => id.startsWith(LOCAL) ? "u-" + id.slice(LOCAL.length) : id

/**
 * An item as the chat shows it. A text that's being written comes out evenly: `reveal` lets as much of it be seen as is due, and only this box tells
 * who draws it. As ItemBox in Chat.kt.
 */
export class Box extends Watched {
  readonly id: string
  /** Without the words added since it came: those are in `text`. */
  item: Item
  text: string
  /** Of `text`, and of what this page doesn't know: its blocks. One that hasn't changed is the same object. */
  blocks: Block[] = []
  /** The question it ends with. */
  closing: Closing | null = null
  /** Of `thinking`: as much as is seen. */
  words = ""
  private shown: number
  private carry = 0
  private written = new Written()

  constructor(item: Item, revealed: boolean) {
    super()
    this.id = item.id; this.item = item; this.text = item.text ?? ""
    this.shown = revealed ? this.text.length : 0
    this.show()
  }

  get revealing() { return this.shown < this.text.length }
  get streaming() { return this.item.state === "streaming" || this.revealing }

  put(item: Item, seen: boolean) {
    const was = this.text
    this.item = item; this.text = item.text ?? ""
    // The same words further on go on from where they were; others are there at once
    if (!seen || !this.text.startsWith(was.slice(0, this.shown))) this.shown = this.text.length
    this.show()
    this.changed()
  }

  /** True: the chat's rows may go by it too. */
  append(field: string, s: string, seen: boolean): boolean {
    if (field === "input_raw") { this.item = { ...this.item, input_raw: (this.item.input_raw ?? "") + s }; this.changed(); return false }
    if (field !== "text") return false
    const first = !this.text
    this.text += s
    if (first) this.item = { ...this.item, text: s } // a thought without words has no row
    if (!seen) { this.shown = this.text.length; this.show(); this.changed() }
    return first
  }

  /** `dt` seconds later: at reading pace, faster when it falls behind. */
  reveal(dt: number) {
    const left = this.text.length - this.shown
    if (left <= 0) return
    this.carry += dt * (90 + left * 5)
    const step = Math.min(Math.floor(this.carry), left)
    if (step <= 0) return
    this.carry -= step
    this.shown = wholeLetter(this.text, this.shown + step)
    this.show()
    this.changed()
  }

  /** All of it at once: nobody looks. */
  finish() { if (this.revealing) { this.shown = this.text.length; this.show(); this.changed() } }

  private show() {
    const seen = this.revealing ? wholeLink(this.text, this.shown) : this.text
    if (this.item.kind === "thinking") { this.words = seen; return }
    if (this.item.kind !== "text" && !isUnknown(this.item)) return
    const end = this.item.parent ? null : this.streaming ? closingIn(seen) : closingOf(this.item, seen)
    this.closing = end
    this.blocks = this.written.parse(end ? end.rest : this.streaming ? withoutBareBullet(seen) : seen)
  }
}

const joined = /[\udc00-\udfff\u200d\ufe0f]|\p{Mn}/u
/** Never the half of a letter: a pair of surrogates, and what's joined to the one before. */
export function wholeLetter(t: string, to: number): number {
  let n = to
  while (n < t.length && (joined.test(t[n]) || t[n - 1] === "\u200d")) n++
  return n
}

/** The first letters, a link among the last of them drawn as one from its first letter: its brackets and path would flash by. */
export function wholeLink(t: string, to: number): string {
  const head = t.slice(0, to), line = head.lastIndexOf("\n") + 1, open = head.lastIndexOf("[")
  if (open < line) return head
  const m = /^\[([^[\]\n]+)\]\(/.exec(t.slice(open, open + 1000)), from = m ? open + m[0].length : 0, whole = m && readTarget(t, from)
  if (!m || !whole || whole.end <= to || head.slice(line, open).split("`").length % 2 === 0
    || head.slice(0, line).split("\n").filter(l => l.trimStart().startsWith("```")).length % 2 !== 0) return head
  if (open > 0 && t[open - 1] === "!") return head.slice(0, open - 1) // a picture: when it's whole
  return head.slice(0, open) + "[" + m[1].slice(0, to - open) + "](" + t.slice(from, whole.end)
}

/** A task's question to the chat, and what came of it: one card. */
export type Exchange = { question: Box; inside: Box[]; stand: "answering" | "answered" | "silent" | "joined"; over?: Ms }
/** The app's news of the tasks, and what the chat did about them: one card. `lines` are without those whose own card stands right above. */
export type NewsTurn = { news: Box; lines: NewsLine[]; inside: Box[]; working: boolean }
export const newsSteps = (n: NewsTurn) => n.inside.filter(b => b.item.kind === "tool" && !b.item.parent)

/** One thing in the feed: an item, or several after each other that make one row (thinking, what the page doesn't know). */
export type Row = Box[]
export type Line =
  | { is: "earlier"; key: string; room: number; count: number }
  | { is: "day" | "time"; key: string; room: number; at: Ms }
  | { is: "row"; key: string; room: number; row: Row }

/** An answer to an agent's request: on its way, taken by the computer, or why it isn't known to have got there. */
export type Answering = "sending" | "taken" | { failed: string }

const emptyState: ChatState = { status: "idle" }

/** A chat as it's shown. As ChatModel in Chat.kt. */
export class Chat extends Watched {
  readonly id: string
  loaded = false
  meta: ChatMeta
  state: ChatState = emptyState
  boxes: Box[] = []
  todos = Rows.of<Todo>(undefined)
  done = Rows.of<Todo>(undefined)
  /** Messages before the first one here, still on the computer. */
  earlier = 0
  fetching = false
  /** What was said before the agent last began anew is one row until it's asked for. */
  unfolded = false
  /** A part of the conversation around a found message (views/search.tsx): to be read. Nothing comes to it, and nothing in it is answered or taken back. */
  piece = false
  /** A task's own conversation (views/talk.tsx), not the project's. */
  talk = false
  /** Of a piece: messages after the last one here. */
  later = 0
  seq = 0
  /** How many things have come that the person doesn't wait for: nothing on the screen moves for them. */
  unasked = 0
  /** Questions answered or put away here, before the computer says so. */
  answeredHere = new Set<string>()
  /** Questions that went by themselves while the chat is on the screen: their cards stay as high as they were. */
  gone = new Map<string, OpenQuestion>()
  /** Answers to requests, by the request's item: shown as done only once the computer has said so. */
  answering = new Map<string, Answering>()
  private seenNow = false
  /** Messages from here the computer hasn't said it has: on their way, or not sent. */
  private unsent = new Set<string>()

  constructor(id: string) { super(); this.id = id; this.meta = { id, project: "", title: "" } }

  /** It's on the screen. What comes while it isn't is there at once. */
  get seen() { return this.seenNow }
  set seen(on: boolean) { this.seenNow = on; if (!on) this.gone.clear(); if (!on) for (const b of this.boxes) b.finish() }
  /** Words still come out: `reveal` has something to do. */
  get writing() { return this.seenNow && this.boxes.some(b => b.revealing) }
  reveal(dt: number) { for (const b of this.boxes) if (b.revealing) b.reveal(dt) }

  item(id: string) { return this.boxes[this.at(id)]?.item }
  private at(id: string) { for (let i = this.boxes.length - 1; i >= 0; i--) if (this.boxes[i].id === id) return i; return -1 }
  task(id: string) { return this.todos.rows.find(t => t.id === id) ?? this.done.rows.find(t => t.id === id) }

  /** A message the person sends: shown at once. Its ID is LOCAL and the number it's sent under. */
  add(local: Item) { this.unsent.add(local.id); this.boxes = [...this.boxes, new Box(local, true)]; this.changed() }
  change(item: Item) { const i = this.at(item.id); if (i >= 0) { this.boxes[i].put(item, this.seenNow); this.changed() } }
  remove(id: string) { this.unsent.delete(id); this.boxes = this.boxes.filter(b => b.id !== id); this.changed() }
  answered(id: string, really = true) { if (really) this.answeredHere.add(id); else this.answeredHere.delete(id); this.changed() }
  request(id: string, how: Answering | undefined) { if (how && this.item(id) && asksNow(this.item(id)!)) this.answering.set(id, how); else this.answering.delete(id); this.changed() }

  /** What the computer sends of a chat. False: it doesn't follow what's here, so the chat has to be asked for whole again. */
  apply(m: any): boolean {
    let fits = true
    const asked = this.meta.questions ?? [], worked = works(this.state), last = this.boxes.at(-1)
    if (m.t === "snap") this.whole(m)
    else if (m.t === "evs") {
      this.boxes = [...this.boxes]
      for (const e of m.events ?? []) {
        if (!(e?.seq > this.seq)) continue
        if (!this.take(e)) { fits = false; break }
        this.seq = e.seq
      }
    } else return true
    this.parted(asked, worked, last)
    this.changed()
    return fits
  }

  /** The queue as it was put here: shown so until the computer has it so. */
  private put: string[] | undefined
  line(ids?: string[]) { this.put = ids; this.changed() }
  get lining() { return this.put }
  get queue(): Todo[] {
    const at = this.put && new Map(this.put.map((id, i) => [id, i]))
    return at ? [...this.todos.rows].sort((a, b) => (at.get(a.id) ?? at.size) - (at.get(b.id) ?? at.size)) : this.todos.rows
  }
  private lined() { const all = this.todos.rows.map(t => t.id); if (this.put && this.put.filter(id => all.includes(id)).join() === all.filter(id => this.put!.includes(id)).join()) this.put = undefined }

  private whole(m: any) {
    const old = new Map(this.boxes.map(b => [b.id, b])), there = new Set<string>(), now: Box[] = []
    for (const e of m.items ?? []) {
      const item = readItem(e)
      if (there.has(item.id)) continue
      there.add(item.id)
      const b = old.get(item.id)
      if (b && b.item.kind === item.kind) { b.put(item, this.seenNow); now.push(b) } else now.push(new Box(item, true))
    }
    this.boxes = [...now, ...this.boxes.filter(b => this.unsent.has(b.id) && !there.has("u-" + b.id.slice(LOCAL.length)))]
    this.meta = m.meta ?? this.meta; this.state = m.state ?? emptyState
    this.todos = Rows.of(m.todos); this.done = Rows.of(m.done_todos); this.lined()
    this.earlier = m.earlier ?? 0; this.seq = m.seq ?? 0; this.loaded = true
    // What it says of a request it has answered counts; an answer on its way or not sent stays
    for (const [k, v] of this.answering) { const it = this.item(k); if (v === "taken" || it && !asksNow(it)) this.answering.delete(k) }
  }

  /** A question that isn't open any more, and nobody in this chat answered it: no turn of it is under way and no message came. As `holding` in ChatHold.swift. */
  private parted(asked: OpenQuestion[], worked: boolean, last?: Box) {
    const now = this.meta.questions ?? [], end = this.boxes.at(-1)
    for (const q of now) this.gone.delete(q.id)
    if (!this.seenNow || worked || works(this.state) || end && end.id !== last?.id && end.item.kind === "user") return
    for (const q of asked) if (!this.answeredHere.has(q.id) && !now.some(n => n.id === q.id)) this.gone.set(q.id, q)
  }

  private take(e: any): boolean {
    switch (e.op) {
      case "put": {
        const item = readItem(e.item)
        let i = this.at(item.id)
        if (i < 0 && item.id.startsWith("u-")) {
          // The computer has a message sent from here: it takes its place
          i = this.at(LOCAL + item.id.slice(2))
          if (i >= 0) { this.unsent.delete(this.boxes[i].id); this.boxes[i] = new Box(item, true); break }
        }
        if (i < 0) {
          if (!works(this.state) && !item.fold && !item.parent && item.kind !== "turn" && item.kind !== "thinking") this.unasked++
          this.boxes.push(new Box(item, !this.seenNow || item.kind !== "text" && item.kind !== "thinking"))
        } else if (this.boxes[i].item.kind === item.kind) this.boxes[i].put(item, this.seenNow)
        else this.boxes[i] = new Box(item, true)
        if (item.kind === "ask" && !asksNow(item)) this.answering.delete(item.id)
        break
      }
      case "append": this.boxes[this.at(e.id)]?.append(e.field, e.s ?? "", this.seenNow); break
      case "del": { const i = this.at(e.id); if (i >= 0) this.boxes.splice(i, 1); break }
      case "meta": if (e.meta) this.meta = e.meta; break
      case "state": if (e.state) this.state = e.state; break
      case "todos": this.todos = Rows.of(e.todos); this.done = Rows.of(e.done_todos); this.lined(); break
      case "todos+": {
        const t = this.todos.changed(e.todos_new), d = this.done.changed(e.done_new)
        if (!t || !d) return false
        this.todos = t; this.done = d; this.lined()
      }
      // One from after this page: only its number counts
    }
    return true
  }

  /** The part before what's here. */
  before(items: any[], left: number) {
    const from = Math.max(0, this.boxes.findIndex(b => hasId(b.item))) // without an ID to ask by: they come again at the end of this part
    const rest = this.boxes.slice(from), here = new Set(rest.map(b => b.id)), add: Box[] = []
    for (const e of items) { const it = readItem(e); if (!here.has(it.id)) { here.add(it.id); add.push(new Box(it, true)) } }
    this.boxes = [...add, ...rest]; this.earlier = left
    this.changed()
  }
  /** Of a piece: the part after what's here. */
  after(items: any[], left: number) {
    const here = new Set(this.boxes.map(b => b.id))
    this.boxes = [...this.boxes, ...items.map(readItem).filter(it => !here.has(it.id)).map(it => new Box(it, true))]; this.later = left
    this.changed()
  }
  /** What to ask for what was before by. */
  get first() { return this.boxes.find(b => hasId(b.item))?.id }
  get last() { return this.boxes.findLast(b => hasId(b.item))?.id }

  // What's shown

  children(tool?: string) { return tool ? this.boxes.filter(b => b.item.parent === tool) : [] }

  /** Of a task's question. */
  exchange(q: Box): Exchange {
    const at = this.boxes.indexOf(q)
    let end = at + 1
    for (; end < this.boxes.length; end++) { const it = this.boxes[end].item; if (it.kind === "fresh" || asksChat(it) || it.kind === "turn" && !isQuiet(it)) break }
    const last = this.boxes[end], turn = last?.item.kind === "turn" ? last : undefined
    // The turn says that it was about this alone: what the person sent meanwhile was taken after it
    const alone = turn?.item.about === q.id, inside: Box[] = []
    let said = false, went = false
    for (const b of this.boxes.slice(at + 1, end)) {
      const it = b.item
      if (it.fold === q.id) inside.push(b)
      if (it.kind === "user" && !onItsWay(it) && !isNudge(it) && !alone) { went = true; break }
      if (it.kind === "text" && !it.parent) said = true
    }
    if (turn?.item.fold === q.id) inside.push(turn)
    return { question: q, inside, over: turn && timeOf(turn.item), stand: went ? "joined" : turn ? turn.item.error || !said ? "silent" : "answered" : last || !isBusy(this.state) ? "silent" : "answering" }
  }

  newsTurn(news: Box): NewsTurn {
    const at = this.boxes.indexOf(news), near = new Set<string>(), inside: Box[] = []
    for (let k = at - 1; k >= 0; k--) {
      const it = this.boxes[k].item
      if (it.kind === "task") { if (it.todo?.key) near.add(it.todo.key) } else if (it.kind !== "notice" && it.kind !== "thinking" && !isQuiet(it)) break
    }
    let ended = false
    for (const b of this.boxes.slice(at + 1)) {
      if (b.item.kind === "fresh" || b.item.kind === "user" && !onItsWay(b.item)) { ended = true; break }
      if (b.item.fold === news.id) inside.push(b)
      if (b.item.kind === "turn") { ended = true; break }
    }
    return { news, lines: (news.item.news ?? []).filter(n => !n.key || !near.has(n.key)), inside, working: !ended && isBusy(this.state) }
  }

  /** The rows of the chat: without subagents' steps, what's folded into cards and what has nothing to show. */
  get visible(): Row[] {
    return rowsOf(this.boxes.filter(b => {
      if (b.item.fold) return false
      if (!isNews(b.item) || !b.item.news) return true
      const n = this.newsTurn(b)
      return n.lines.length > 0 || newsSteps(n).length > 0
    }))
  }

  get lines(): Line[] {
    const all = this.visible, out: Line[] = []
    let cut = 0
    if (!this.unfolded) all.forEach((r, i) => { if (cuts(r[0].item)) cut = i })
    const before = all.slice(0, cut).filter(r => r[0].item.kind === "user" || r[0].item.kind === "text").length + this.earlier
    if (before > 0) out.push({ is: "earlier", key: " earlier", room: 0, count: before })
    let last: Ms | undefined, shown: Ms | undefined, prev: Item | undefined
    for (let i = cut; i < all.length; i++) {
      const row = all[i], it = row[0].item, at = timeOf(it)
      let room = !prev && before > 0 ? 20 : roomAbove(it, prev)
      if (at !== undefined) {
        if (last === undefined || !sameDay(last, at)) { out.push({ is: "day", key: ` day ${it.id}`, room: room + (prev ? 12 : 0), at }); room = 14 }
        last = at
      }
      out.push({ is: "row", key: it.id.startsWith("u-") ? it.id.replace("u-", LOCAL) : it.id, room, row })
      if (it.kind === "user" || it.kind === "turn") shown = at ?? shown
      else if (at !== undefined && it.state !== "running" && it.state !== "streaming") {
        const next = all[i + 1]?.[0].item.kind, end = at + (it.duration_ms ?? 0)
        if (next && next !== "turn" && next !== "user" && shown !== undefined && end - shown >= 60_000) { out.push({ is: "time", key: ` time ${it.id}`, room: 6, at: end }); shown = end }
      }
      prev = it
    }
    return out
  }

  /** Its question is still to be answered; the computer keeps them. */
  open(b: Box) { return this.answeredHere.has(b.id) ? undefined : this.meta.questions?.find(q => q.id === b.id) }

  /** The turn the chat ended with, if nothing has been said since. */
  private get ended(): Item | undefined {
    if (this.piece || works(this.state)) return
    for (let i = this.boxes.length - 1; i >= 0; i--) { const it = this.boxes[i].item; if (it.kind !== "notice" && it.kind !== "task" && !isUnknown(it)) return it.kind === "turn" ? it : undefined }
  }
  /** The server's end broke it off: it goes on when the person says so. */
  wasCut(it: Item) { return !!it.cut && this.ended?.id === it.id }

  /** No message of the person's, other answer or new session after it. */
  isLastWord(b: Box): boolean {
    for (let i = this.boxes.length - 1; i >= 0; i--) {
      if (this.boxes[i] === b) return true
      const it = this.boxes[i].item
      if (!it.parent && !it.fold && !asksChat(it) && (it.kind === "user" || it.kind === "text" || it.kind === "fresh")) return false
    }
    return false
  }

  /** The last words of the answer a turn's end closes. */
  lastWords(end: Box): Box | undefined {
    for (let i = this.boxes.indexOf(end) - 1; i >= 0; i--) {
      const b = this.boxes[i]
      if (b.item.kind === "user" || b.item.kind === "turn") return
      if (b.item.kind === "text" && !b.item.parent && b.text) return b
    }
  }
  /** A message here can be talked over in a topic. */
  get discussable() { return !this.piece && this.loaded && !this.meta.project.startsWith("topic/") }
  /** Ready answers can be sent, where the computer keeps no questions: the chat's last word, its turn over, nothing else asked. */
  repliesLive(b: Box): boolean {
    if (this.piece || works(this.state) || !this.isLastWord(b)) return false
    const after = this.boxes.slice(this.boxes.indexOf(b) + 1), end = after.findIndex(x => x.item.kind === "turn")
    return end >= 0 && !after.slice(0, end).some(x => x.item.kind === "ask") && !after.slice(end).some(x => x.item.kind === "ask" && asksNow(x.item))
  }

  /** The whole answer a turn's end closes, as Markdown, without tools and thinking. */
  answer(end: Box): string {
    const out: string[] = []
    for (let i = this.boxes.indexOf(end) - 1; i >= 0; i--) {
      const b = this.boxes[i]
      if (b.item.kind === "user" || b.item.kind === "turn") break
      if (b.item.kind === "text" && !b.item.parent) { const t = saidIn(b); if (t) out.unshift(t) }
    }
    return out.join("\n\n")
  }
}

/** All its words but the ready answers. */
export function saidIn(b: Box): string {
  const c = closingOf(b.item, b.text)
  return (c ? [c.rest, c.question].filter(Boolean).join("\n\n") : b.text).trim()
}

export function rowsOf(boxes: Box[]): Row[] {
  const out: Row[] = []
  const alike = (a: Row | undefined, b: Item) => !!a && (b.kind === "thinking" && a[0].item.kind === "thinking" || isUnknown(b) && isUnknown(a[0].item))
  for (const b of boxes) {
    if (b.item.parent || isQuiet(b.item)) continue
    if (out.length && !alike(out.at(-1), b.item) && !worth(out.at(-1)!)) out.pop()
    if (alike(out.at(-1), b.item)) out[out.length - 1] = [...out.at(-1)!, b]
    else out.push([b])
  }
  if (out.length && !worth(out.at(-1)!)) out.pop()
  return out
}

/** Thinking without words is worth a row only from 10 s; while it goes on the chat's end says so. */
function worth(r: Row) {
  return r[0].item.kind !== "thinking" || r.some(b => b.item.text) || r.at(-1)!.item.state !== "streaming" && r.reduce((n, b) => n + (b.item.duration_ms ?? 0), 0) >= 10_000
}

/** The conversation begins anew for the agent there. */
const cuts = (it: Item) => it.kind === "compact" && !it.auto || it.kind === "fresh"
function roomAbove(it: Item, prev?: Item) {
  return !prev ? 0 : it.kind === "user" ? 26 : it.kind === "turn" ? 8 : it.kind === "tool" && prev.kind === "tool" ? 6 : prev.kind === "user" ? 18 : 14
}
