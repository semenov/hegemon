// The texts in the languages that aren't in the code (docs/language.md): backend/words/app-<language>.json by the English text, the same files as the
// iPhone's and Android's. A text comes here with everything already put in, so one with something in it is found by its shape. As Wordbook.kt.

export type Tongue = "en" | "ru" | "de" | "fr" | "es" | "pt-BR" | "ja" | "ko"
export const tongues: Tongue[] = ["en", "ru", "de", "fr", "es", "pt-BR", "ja", "ko"]

/** The name of the app as the translations say it, "{app}" there. */
export const APP = "Lunokod"

export type Table = Record<string, string>

const isOne = (t: Tongue, n: number) => t === "fr" || t === "pt-BR" ? n < 2 : n === 1

/** What stands between the parts of a text, if it's made of them. */
export function cut(s: string, parts: string[]): string[] | null {
  if (!s.startsWith(parts[0])) return null
  let at = parts[0].length
  const out: string[] = []
  for (let i = 1; i < parts.length; i++) {
    const part = parts[i]
    const end = i < parts.length - 1 ? s.indexOf(part, at) : s.endsWith(part) ? s.length - part.length : -1
    if (end <= at) return null
    out.push(s.slice(at, end))
    at = end + part.length
  }
  return out
}

/** "{2} von {1}": what's put in by its number; "{1|Datei|Dateien}": a word in its number, by what stands in {1}. */
export function fill(said: string, parts: string[], t: Tongue): string {
  return said.replace(/\{(\d+)(?:\|([^|}]*)\|([^|}]*))?\}/g, (all, n, one, more) => {
    const part = parts[+n - 1]
    if (part === undefined) return all
    if (one === undefined) return part
    return isOne(t, parseFloat(part.replace(",", "."))) ? one : more
  })
}

type Shape = { parts: string[]; said: string }
const weight = (p: Shape) => p.parts.reduce((n, s) => n + s.length, 0)
/** The most said first: "{1} files in {2}" before "{1} files". */
const byWeight = (a: Shape, b: Shape) => weight(b) - weight(a) || b.parts[0].length - a.parts[0].length

/** Lines of a long text as the files have them in their keys: without the empty ones and the indents. */
const flat = (s: string) => s.split("\n").map(l => l.trim()).filter(Boolean).join("\n")

class Kept extends Map<string, string> {
  put(k: string, v: string) { if (this.size > 1000) this.clear(); this.set(k, v); return v }
}

export class Wordbook {
  private said = new Map<string, string>()
  /** The same English for two different things: by the Russian. "Closed ‹Закрытые›" in the file. */
  private apart = new Map<string, Map<string, string>>()
  private shapes: Shape[] = []
  private known = new Kept()
  private tongue: Tongue
  constructor(tongue: Tongue, all: Table) {
    this.tongue = tongue
    for (const [k, v] of Object.entries(all)) {
      const key = k.replaceAll("{app}", APP), value = v.replaceAll("{app}", APP), at = key.lastIndexOf(" ‹")
      if (key.endsWith("›") && at > 0) {
        const base = key.slice(0, at)
        if (!this.apart.has(base)) this.apart.set(base, new Map())
        this.apart.get(base)!.set(key.slice(at + 2, -1), value)
      } else if (/\{\d+\}/.test(key)) this.shapes.push({ parts: key.split(/\{\d+\}/), said: value })
      else this.said.set(key, value)
    }
    this.shapes.sort(byWeight)
  }

  say(english: string, russian: string): string {
    const key = english.includes("\n") ? flat(english) : english
    const own = this.apart.get(key)?.get(russian) ?? this.said.get(key) ?? this.known.get(key)
    if (own !== undefined) return own
    for (const s of this.shapes) { const c = cut(key, s.parts); if (c) return this.known.put(key, fill(s.said, c, this.tongue)) }
    return this.known.put(key, english)
  }
}

/** In the files of the other languages a command's name begins with this. */
const PIECE = "▸ "

/** The computer's own words, which come in English (docs/language.md): backend/russian.json, backend/words/server-*.json. As ServerText.kt. */
export class ServerBook {
  private exact = new Map<string, string>()
  private patterns: Shape[] = []
  private pieces = new Map<string, string>()
  private shapes: Shape[] = []
  private known = new Kept()
  private tongue: Tongue
  constructor(tongue: Tongue, all: Table) {
    this.tongue = tongue
    for (const [k, v] of Object.entries(all)) {
      let n = 0
      let key = k.replaceAll("{app}", APP)
      const said = tongue === "ru" && key.includes("*") ? v.replace(/\*/g, () => `{${++n}}`) : v.replaceAll("{app}", APP)
      const piece = key.startsWith(PIECE)
      if (piece) key = key.slice(PIECE.length)
      if (key.includes("*")) (piece ? this.shapes : this.patterns).push({ parts: key.split("*"), said })
      else (piece ? this.pieces : this.exact).set(key, said)
    }
    this.patterns.sort(byWeight); this.shapes.sort(byWeight)
  }

  /** Only a text known whole: the user's and the agent's words come the same way. */
  message(s: string) { return this.exact.get(s) ?? s }

  say(s: string): string {
    const own = this.exact.get(s) ?? this.known.get(s)
    if (own !== undefined) return own
    if (s.length >= 2000) return s
    return this.known.put(s, this.matched(s, this.patterns, x => this.say(x)) ?? this.before(s) ?? s)
  }

  /** The app was called Hegemon until Dec 31, in what was saved then too. */
  private before(s: string): string | null {
    const now = s.replaceAll("Hegemon", APP)
    if (now === s) return null
    const said = this.say(now)
    return said === now ? null : said
  }

  /** Each "*" is what stands there, translated too if it's known. */
  private matched(s: string, all: Shape[], inside: (s: string) => string): string | null {
    for (const p of all) { const c = cut(s, p.parts); if (c) return fill(p.said, c.map(inside), this.tongue) }
    return null
  }

  /** The name of a command, "Edit chat.go with a script, run tests" (command_title.go), put together again from its pieces. */
  title(s: string): string {
    const one = (s: string): string => {
      const big = s.slice(0, 1).toUpperCase() + s.slice(1)
      const whole = this.pieces.get(big) ?? this.matched(big, this.shapes, one)
      if (whole) return whole
      let verb = big
      while (verb.includes(" ")) {
        verb = verb.slice(0, verb.lastIndexOf(" "))
        const p = this.pieces.get(verb)
        if (p) return p + (this.tongue === "fr" ? "\u00A0: " : ": ") + big.slice(verb.length + 1)
      }
      return s
    }
    const m = /, (?=[a-z]+( |$))/.exec(s)
    if (!m) return one(s)
    const second = s.slice(m.index + 2), said = one(second)
    if (said === second) return one(s)
    const small = this.tongue === "fr" || this.tongue === "es" || this.tongue === "pt-BR"
    return one(s.slice(0, m.index)) + (this.tongue === "ja" ? "、" : ", ") + (small ? said.slice(0, 1).toLowerCase() + said.slice(1) : said)
  }
}
