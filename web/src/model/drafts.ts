import { joinQuotes, splitQuotes } from "./quote.ts"
import { Watched } from "./watched.ts"

/** What's written and not sent, by the place one writes in: the quotes, and the words under them. */
export type Draft = { quotes: string[]; words: string }
const empty: Draft = { quotes: [], words: "" }

/** Kept in the tab as the very text that would be sent, so also when the page loads anew. */
export class Drafts extends Watched {
  private all = new Map<string, Draft>()
  /** The box that's to have the keyboard: something was put into it from elsewhere. */
  wanted = ""

  of(at: string): Draft {
    let d = this.all.get(at)
    if (!d) { const kept = read("draft " + at); this.all.set(at, d = kept ? splitQuotes(kept) : empty) }
    return d
  }
  put(at: string, d: Draft) {
    this.all.set(at, d)
    const text = joinQuotes(d.quotes, d.words)
    try { if (text) sessionStorage.setItem("draft " + at, text); else sessionStorage.removeItem("draft " + at) } catch { /* it's only not kept */ }
    this.changed()
  }
  quote(at: string, q: string) { const d = this.of(at); this.wanted = at; this.put(at, { ...d, quotes: [...d.quotes, q] }) }
  /** A message comes back: before what's written there now. */
  putBack(at: string, text: string) {
    const d = this.of(at), t = splitQuotes(text)
    this.wanted = at
    this.put(at, { quotes: [...t.quotes, ...d.quotes], words: [t.words, d.words].filter(Boolean).join("\n\n") })
  }
}
const read = (k: string) => { try { return sessionStorage.getItem(k) } catch { return null } }
