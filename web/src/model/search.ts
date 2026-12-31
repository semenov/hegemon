import { type Author, authorWords, type ChatMeta, engineTitle } from "./items.ts"
import { tr } from "./language.ts"
import { Watched } from "./watched.ts"

/** A message with the words that are looked for. The computer looks through all of the chat, its old part too (backend/chat_search.go). */
export type Found = { id: string; ts?: string; /** The person's own; else `by`, or the chat's agent. */ mine?: boolean; by?: Author; found?: string }
export const whoSaid = (f: Found, chat: ChatMeta) => f.mine ? tr("You", "Вы") : f.by ? authorWords(f.by, chat.project) : engineTitle(chat.engine)

/** Of the same length as before, for the places in it to be those in the text. */
const plain = (s: string) => Array.from({ length: s.length }, (_, i) => { const c = s[i].toLowerCase(); return c === "ё" ? "е" : c.length === 1 ? c : s[i] }).join("")
export const wordsOf = (q: string) => plain(q).split(/\s+/).filter(Boolean)

/** Where they stand in a text, as [from, to): the words together, or, if they stand nowhere so, each of them. */
export function placesOf(words: string[], text: string): [number, number][] {
  if (!words.length) return []
  const s = plain(text)
  const all = (w: string) => { const out: [number, number][] = []; for (let i = s.indexOf(w); i >= 0; i = s.indexOf(w, i + w.length)) out.push([i, i + w.length]); return out }
  const whole = all(words.join(" "))
  return whole.length ? whole : words.flatMap(all).sort((a, b) => a[0] - b[0])
}

/** Whether a word in the text starts with q; a word is what stands after anything that's no letter or digit. */
export function wordStarts(text: string, q: string): boolean {
  for (let i = text.indexOf(q); i >= 0; i = text.indexOf(q, i + 1)) if (!i || !/[\p{L}\p{N}]/u.test(text[i - 1])) return true
  return false
}

type Answer = { found: Found[]; next: string }
/** The search in one chat: what's asked, and what the computer has found for it. */
export class Searching extends Watched {
  /** Undefined until something has been found out. */
  found: Found[] | undefined
  /** What `found` is for. */
  words: string[] = []
  next = ""
  busy = false
  problem = ""
  private asked = ""
  private turn = 0
  private ask: (q: string, before: string) => Promise<Answer>
  private why: (e: unknown) => string
  constructor(ask: (q: string, before: string) => Promise<Answer>, why: (e: unknown) => string) { super(); this.ask = ask; this.why = why }

  /** Not while it's being typed: a moment later. `again`: also what was asked already. */
  async find(query: string, again = false) {
    const q = query.trim()
    if (q === this.asked && !again) return
    const n = ++this.turn
    this.asked = q; this.problem = ""; this.busy = !!q
    if (!q) { this.found = undefined; this.next = ""; this.words = [] }
    this.changed()
    if (!q) return
    if (!again) await new Promise(r => setTimeout(r, 250))
    if (n !== this.turn) return
    try {
      const a = await this.ask(q, "")
      if (n !== this.turn) return
      this.found = a.found; this.next = a.next; this.words = wordsOf(q)
    } catch (e) { if (n !== this.turn) return; this.found = undefined; this.next = ""; this.problem = this.why(e) }
    this.busy = false; this.changed()
  }
  async more() {
    const from = this.next, n = this.turn
    if (!from || this.busy) return
    this.busy = true; this.problem = ""; this.changed()
    try {
      const a = await this.ask(this.asked, from)
      if (n !== this.turn) return
      const had = new Set(this.found?.map(f => f.id))
      this.found = [...this.found ?? [], ...a.found.filter(f => !had.has(f.id))]; this.next = a.next
    } catch (e) { if (n !== this.turn) return; this.problem = this.why(e) }
    this.busy = false; this.changed()
  }
}
