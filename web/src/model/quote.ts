import { tr } from "./language.ts"
import type { Line } from "./sheet.ts"

// A place that's answered: words of a message. In what's sent, and in the draft kept, it's plain Markdown before the person's words (lines with "> "), so
// only the box and the bubble know of it. A quote is its text without the "> ". As Quote.kt and Quotes.swift (docs/chat-ui.md, Replying to a place).

/** The words selected; undefined for nothing but space. */
export const quoteOf = (s: string): string | undefined => s.replace(/\r\n?|\u2028/g, "\n").replaceAll("\uFFFC", "").trim() || undefined

/** What of a message a topic is to be about: undefined for all of it, and for one word, which is selected only to get at the button. */
export const partOf = (selected: string, whole: string): string | undefined => { const s = selected.trim(); return s === whole.trim() || !/\s/.test(s) ? undefined : s }

export function codeQuote(code: string, lang = "", place = "", note = ""): string {
  const fence = "`".repeat(Math.max(3, ...[...code.matchAll(/`+/g)].map(m => m[0].length + 1)))
  return (place && "`" + place + "`" + (note && ` (${note})`) + "\n") + fence + lang + "\n" + code + "\n" + fence
}
/** The code in it, and where it stands ("ios/App.swift:12-14"), if that's what it is. */
export function codeIn(q: string): { place?: string; text: string } | undefined {
  let lines = q.split("\n"), place: string | undefined
  if (lines.length > 2 && /^`(?!``)/.test(lines[0])) { place = lines[0].replaceAll("`", ""); lines = lines.slice(1) }
  const fence = /^(`{3,})[^`]*$/.exec(lines[0])?.[1]
  return fence && lines.length > 1 && lines.at(-1) === fence ? { place, text: lines.slice(1, -1).join("\n") } : undefined
}

const marked = (q: string) => q.split("\n").map(l => l ? "> " + l : ">").join("\n")
export const joinQuotes = (quotes: string[], words: string) => quotes.length ? quotes.map(marked).join("\n\n") + (words ? "\n\n" + words : "") : words

/** The quotes a text begins with, and the rest. Only when `joinQuotes` gives the very same text: nothing typed changes by being read. */
export function splitQuotes(text: string): { quotes: string[]; words: string } {
  const none = { quotes: [], words: text }, lines = text.split("\n"), quotes: string[] = []
  let i = 0
  while (i < lines.length && lines[i].startsWith(">")) {
    const body: string[] = []
    for (; i < lines.length && lines[i].startsWith(">"); i++) body.push(lines[i].slice(lines[i].startsWith("> ") ? 2 : 1))
    quotes.push(body.join("\n"))
    if (i === lines.length) break
    if (lines[i]) return none
    i++
  }
  const words = lines.slice(i).join("\n")
  return quotes.length && joinQuotes(quotes, words) === text ? { quotes, words } : none
}

/** As much as shows the place: the agent has the file itself. */
const LINES = 200, LETTERS = 8000
/** Lines of a file to be written about, with their numbers; of a change, with + and −. Undefined where there's nothing to tell of (CodeSheet.quote in Quote.kt). */
export function linesQuote(path: string, all: Line[]): string | undefined {
  const isCode = (l: Line) => l.diff !== "gap" && l.diff !== "note", from = all.findIndex(isCode)
  if (from < 0) return
  const picked = all.slice(from, all.findLastIndex(isCode) + 1), changed = picked.some(l => l.diff === "added" || l.diff === "removed"), out: string[] = []
  let room = LETTERS, cut = false
  for (const l of picked) {
    if (out.length >= LINES || room <= 0) { cut = true; break }
    let s = l.text
    if (s.length > room) { s = s.slice(0, room); cut = true }
    room -= s.length + 1
    out.push(!changed ? isCode(l) ? s : "…" : l.diff === "added" ? "+" + s : l.diff === "removed" ? "-" + s : isCode(l) ? " " + s : "@@")
  }
  if (cut) out.push("…")
  if (out.every(s => !s.trim())) return
  const numbers = (some: Line[]) => some.flatMap(l => isCode(l) && l.number !== undefined ? [l.number] : [])
  const there = numbers(picked.filter(l => l.diff !== "removed")), n = there.length ? there : numbers(picked)
  if (!n.length) return
  const name = path.slice(path.lastIndexOf("/") + 1), lang = changed ? "diff" : name.includes(".") ? name.slice(name.lastIndexOf(".") + 1).toLowerCase() : ""
  return codeQuote(out.join("\n"), lang, `${path}:${n[0]}` + (n.at(-1)! > n[0] ? "-" + n.at(-1) : ""), there.length ? "" : tr("taken out, by the old numbers", "убрано, номера прежние"))
}
