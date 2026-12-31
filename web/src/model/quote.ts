// A place that's answered: words of a message. In what's sent, and in the draft kept, it's plain Markdown before the person's words (lines with "> "), so
// only the box and the bubble know of it. A quote is its text without the "> ". As Quote.kt and Quotes.swift (docs/chat-ui.md, Replying to a place).

/** The words selected; undefined for nothing but space. */
export const quoteOf = (s: string): string | undefined => s.replace(/\r\n?|\u2028/g, "\n").replaceAll("\uFFFC", "").trim() || undefined

export function codeQuote(code: string, lang = ""): string {
  const fence = "`".repeat(Math.max(3, ...[...code.matchAll(/`+/g)].map(m => m[0].length + 1)))
  return fence + lang + "\n" + code + "\n" + fence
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
