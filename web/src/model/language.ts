import { ServerBook, type Table, type Tongue, tongues, Wordbook } from "./words.ts"

// The interface's language is the browser's, or the one picked in the settings. Every text is tr("Tasks", "Задачи"), both languages side by side; the others by the English one, from
// the files all the apps share (docs/language.md). A text with something in it is one template, never glued with +, or tools/words.py can't find it.

export let tongue: Tongue = "en"
let book: Wordbook | undefined
let server: ServerBook | undefined
let linux = false

/** Of the languages one has picked ("de", "pt-BR"), in their order, the first that we speak. */
export function firstOf(all: readonly string[]): Tongue {
  for (const l of all) { const t = tongues.find(t => t.split("-")[0] === l.toLowerCase().split("-")[0]); if (t) return t }
  return "en"
}

export function speak(t: Tongue, words: { app?: Table; server?: Table }) {
  tongue = t
  book = words.app && new Wordbook(t, words.app)
  server = words.server && new ServerBook(t, words.server)
}

/** Each language's own word for itself. */
export const tongueName: Record<Tongue, string> = { en: "English", ru: "Русский", de: "Deutsch", fr: "Français", es: "Español", "pt-BR": "Português (Brasil)", ja: "日本語", ko: "한국어" }
/** The one picked for this browser; none: the browser's own. */
export function chosenTongue(): Tongue | undefined {
  try { return tongues.find(t => t === localStorage.getItem("language")) } catch { return }
}
/** The words come with the page, so it's opened anew. */
export function chooseTongue(t?: Tongue) {
  try { t ? localStorage.setItem("language", t) : localStorage.removeItem("language") } catch { return }
  location.reload()
}
export const isLinux = () => linux

export async function startLanguage() {
  const t = chosenTongue() ?? firstOf(navigator.languages)
  if (t !== "en") try {
    const r = await fetch(`/words/${t}.json`)
    if (r.ok) speak(t, await r.json())
  } catch { /* English then: better than nothing at all */ }
  document.documentElement.lang = tongue
}

export function onLinux(is: boolean) { linux = is }

/** A text of the interface, in its language now. */
export function tr(english: string, russian: string): string {
  return tongue === "en" ? english : tongue === "ru" ? russian : book?.say(english, russian) ?? english
}

/** What stands for "Mac" on a Linux machine, with what goes before or after it and changes with it. As in Language.kt. */
const machine: Record<Tongue, [string, string][]> = {
  en: [["Mac", "computer"]],
  ru: [["Маке", "компьютере"], ["Мака", "компьютера"], ["Маку", "компьютеру"], ["Мак", "компьютер"]],
  de: [["Macs", "Computers"], ["Mac", "Computer"]],
  fr: [["le Mac", "l’ordinateur"], ["Le Mac", "L’ordinateur"], ["du Mac", "de l’ordinateur"], ["au Mac", "à l’ordinateur"], ["ce Mac", "cet ordinateur"], ["Ce Mac", "Cet ordinateur"], ["Mac", "ordinateur"]],
  es: [["Mac", "ordenador"]],
  "pt-BR": [["Mac", "computador"]],
  ja: [["Mac", "コンピュータ"]],
  ko: [["Mac은", "컴퓨터는"], ["Mac이", "컴퓨터가"], ["Mac을", "컴퓨터를"], ["Mac과", "컴퓨터와"], ["Mac으로", "컴퓨터로"], ["Mac", "컴퓨터"]],
}

/** The same with "Mac" in it, which is "computer" where it is no Mac. */
export function trc(english: string, russian: string): string {
  let s = tr(english, russian)
  if (linux) for (const [mac, any] of machine[tongue])
    s = s.replace(tongue === "ja" || tongue === "ko" ? new RegExp(mac, "g") : new RegExp(`(?<![\\p{L}\\p{N}_])${mac}(?![\\p{L}\\p{N}_])`, "gu"), any)
  return s
}

/** "3 задачи": the number with the noun in its form. */
export function many(n: number, one: string, few: string, more: string): string {
  const d = Math.abs(n) % 10, h = Math.abs(n) % 100
  return `${n} ` + (h > 10 && h < 20 ? more : d === 1 ? one : d > 1 && d < 5 ? few : more)
}

/** The mark after a sentence that is put together of parts. */
export const fullStop = () => tongue === "ja" ? "。" : "."
/** "1.5" as it's written in this language. */
export const decimal = (s: string) => tongue === "en" || tongue === "ja" || tongue === "ko" ? s : s.replace(".", ",")
export const capital = (s: string) => s.slice(0, 1).toUpperCase() + s.slice(1)

// The computer's words

export const said = (s: string) => server?.say(s) ?? s
/** A message in the chat from the app itself ("Go on."). */
export const saidMessage = (s: string) => server?.message(s) ?? s
/** What the server has put into Russian by itself (`title_ru`); without a Russian they're the agent's words, or the same in every language. */
export function own(s: string, russian?: string | null): string {
  if (!russian || tongue === "en" || !server) return s
  if (tongue === "ru") return russian
  const t = server.say(s)
  return t === s ? server.title(s) : t
}
