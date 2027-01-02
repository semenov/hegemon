import { readTarget } from "./linkTarget.ts"

// Markdown as agents write it: the same rules as MD in Markdown.swift and Markdown.kt. Tolerant of what's half written, since it's drawn while it comes:
// an open code fence is code up to the end, a mark without its pair is a letter. No HTML comes out of it anywhere, only what the views draw.

export type Block =
  | { is: "p"; words: string }
  | { is: "h"; level: number; words: string }
  /** One entry of a list; a block of its own, so that a list too grows only at its end. */
  | { is: "li"; marker: string; words: string; indent: number }
  | { is: "quote"; inner: Block[] }
  | { is: "code"; lang: string; code: string; open: boolean }
  | { is: "table"; rows: string[][] }
  | { is: "rule" }
  | { is: "picture"; alt: string; src: string }

const trim = (s: string) => s.replace(/^[ \t\r]+|[ \t\r]+$/g, "")

type Fence = { marks: string; lang: string }
/** The line a code block begins with. "```ls```" alone on a line is no block. */
function fenceOf(t: string): Fence | null {
  const m = /^(`{3,}|~{3,})(.*)$/s.exec(t)
  if (!m || m[1][0] === "`" && m[2].includes("`")) return null
  return { marks: m[1], lang: trim(m[2]) }
}
/** Which one ends it: the same marks, no fewer, and nothing after them. */
const ends = (f: Fence, t: string) => t.startsWith(f.marks) && [...t].every(c => c === f.marks[0])

/** The code of a block that stands inside a list, without the list's own indent. */
const left = (code: string, indent: number) => indent <= 0 ? code : code.split("\n").map(l => l.slice(Math.min(indent, /^ */.exec(l)![0].length))).join("\n")

export function parse(text: string): Block[] {
  const out: Block[] = [], lines = text.split("\n")
  let para: string[] = []
  const flush = () => { if (para.length) { out.push({ is: "p", words: para.join("\n") }); para = [] } }
  let i = 0
  while (i < lines.length) {
    const line = lines[i], t = trim(line)
    const fence = fenceOf(t)
    if (fence) {
      flush()
      const code: string[] = [], indent = line.indexOf(fence.marks)
      let closed = false
      for (i++; i < lines.length; i++) { if (ends(fence, trim(lines[i]))) { closed = true; break } code.push(lines[i]) }
      out.push({ is: "code", lang: fence.lang, code: left(code.join("\n"), indent), open: !closed })
      i++
      continue
    }
    if (!t) { flush(); i++; continue }
    const alone = heading(t) ?? picture(t) ?? (t === "---" || t === "***" || t === "___" ? { is: "rule" } as Block : null)
    if (alone) { flush(); out.push(alone); i++; continue }
    if (t[0] === ">") {
      flush()
      const q: string[] = []
      for (; i < lines.length && trim(lines[i])[0] === ">"; i++) q.push(trim(trim(lines[i]).slice(1)))
      out.push({ is: "quote", inner: parse(q.join("\n")) })
      continue
    }
    if (t[0] === "|" && i + 1 < lines.length && /^\|[|\-: ]*$/.test(trim(lines[i + 1])) && lines[i + 1].includes("-")) {
      flush()
      const rows = [cells(t)]
      for (i += 2; i < lines.length && trim(lines[i])[0] === "|"; i++) rows.push(cells(trim(lines[i])))
      out.push({ is: "table", rows })
      continue
    }
    let e = entry(line)
    if (e) {
      flush()
      for (i++; i < lines.length; i++) {
        const next = entry(lines[i]), more = trim(lines[i])
        if (next) { out.push(e); e = next }
        else if (more && lines[i].startsWith("  ") && !fenceOf(more)) e = { ...e, words: e.words + " " + more }
        else break
      }
      out.push(e)
      continue
    }
    para.push(line)
    i++
  }
  flush()
  return out
}

function heading(t: string): Block | null {
  const m = /^(#{1,6}) (.*)$/s.exec(t)
  return m && { is: "h", level: m[1].length, words: m[2] }
}

function picture(t: string): Block | null {
  if (!t.startsWith("![") || !t.endsWith(")")) return null
  const mid = t.indexOf("](")
  if (mid <= 0) return null
  const alt = t.slice(2, mid), to = readTarget(t, mid + 2)
  return alt.includes("]") || to?.end !== t.length ? null : { is: "picture", alt, src: to.src }
}

type Entry = Extract<Block, { is: "li" }>
function entry(line: string): Entry | null {
  const indent = Math.floor(/^ */.exec(line)![0].length / 2), t = trim(line)
  const m = /^(?:[-*+]|(\d{1,3})[.)]) (.*)$/s.exec(t)
  if (!m) return null
  if (m[1]) return { is: "li", marker: m[1] + ".", words: m[2], indent }
  const box = /^\[([ xX])\] (.*)$/s.exec(m[2])
  return box ? { is: "li", marker: box[1] === " " ? "☐" : "☑", words: box[2], indent } : { is: "li", marker: "•", words: m[2], indent }
}

/** "\|" is a stroke in a cell, not the end of it. */
const cells = (row: string) => row.replace(/^\|/, "").replace(/(?<!\\)\|$/, "").split(/(?<!\\)\|/).map(c => trim(c.replaceAll("\\|", "|")))

/** In one line, without the marks: for a card or a row. Only the start of a long one. */
export function plain(s: string): string {
  const long = s.length > 700
  const out = plainBlocks(parse(long ? s.slice(0, 700) + "…" : s))
  // Cut off in the middle, here or on the computer: a mark may have lost its pair
  return long || s.endsWith("…") || s.startsWith("…") ? out.replaceAll("**", "").replaceAll("`", "") : out
}
const line = (w: string) => inline(w.trim().replace(/\s+/g, " ")).map(r => r.text).join("")
function plainBlocks(all: Block[]): string {
  return all.map((b, i) => {
    switch (b.is) {
      case "p": return line(b.words)
      // On a line with what follows, a heading needs an end
      case "h": { const t = line(b.words); return i < all.length - 1 && /[\p{L}\p{N}]$/u.test(t) ? t + ":" : t }
      case "li": return b.marker + " " + line(b.words)
      case "quote": return plainBlocks(b.inner)
      case "code": return b.code.trim().replace(/\s+/g, " ")
      case "table": return b.rows.map(r => r.map(line).filter(Boolean).join(" · ")).join("; ")
      case "picture": return b.alt || b.src.slice(b.src.lastIndexOf("/") + 1)
      case "rule": return ""
    }
  }).filter(Boolean).join(" ")
}

/** A few lines of it as words: no numbers of lists, no marks. */
export const preview = (s: string) => s.split("\n").map(l => l.trim().replaceAll("**", "").replaceAll("`", "").replace(/^(\d+\.|-)\s*/, "")).filter(Boolean).join(" ")

/**
 * An answer as it grows. An empty line outside a code block ends whatever was before it, so what's above the last one is parsed once and stays the very
 * same objects: a block that hasn't changed isn't drawn again. Always the same as `parse` of the whole (test/markdown.test.ts).
 */
export class Written {
  private text = ""
  private done: Block[] = []
  private head = 0
  private line = 0
  private fence: Fence | null = null
  private code = 0
  private indent = 0
  private blocks: Block[] = []

  parse(now: string): Block[] {
    if (now === this.text) return this.blocks
    if (!now.startsWith(this.text)) { this.done = []; this.head = 0; this.line = 0; this.fence = null }
    this.text = now
    for (;;) {
      const nl = now.indexOf("\n", this.line)
      if (nl < 0) break
      const t = trim(now.slice(this.line, nl)), f = this.fence
      if (f) {
        if (ends(f, t)) {
          this.done.push({ is: "code", lang: f.lang, code: left(now.slice(this.code, Math.max(this.code, this.line - 1)), this.indent), open: false })
          this.fence = null; this.head = nl + 1
        }
      } else if ((this.fence = fenceOf(t))) {
        this.done.push(...parse(now.slice(this.head, this.line)))
        this.code = nl + 1; this.indent = now.indexOf(t[0], this.line) - this.line; this.head = this.line
      } else if (!t) { this.done.push(...parse(now.slice(this.head, this.line))); this.head = nl + 1 }
      this.line = nl + 1
    }
    const f = this.fence
    let rest: Block[]
    if (!f) rest = parse(now.slice(this.head))
    else {
      // The last line may be the fence's end already, without its line break
      const closed = ends(f, trim(now.slice(this.line)))
      rest = [{ is: "code", lang: f.lang, code: left(closed ? now.slice(this.code, Math.max(this.code, this.line - 1)) : now.slice(this.code), this.indent), open: !closed }]
    }
    return this.blocks = [...this.done, ...rest]
  }
}

// Within a line

export type Link =
  | { to: "web"; url: string }
  /** Something a project shows on this computer: http://localhost:5173/ */
  | { to: "site"; url: string }
  | { to: "file"; src: string }
  | { to: "task"; key: string }
  | { to: "project"; name: string }

export type Run = { text: string; bold?: boolean; italic?: boolean; code?: boolean; strike?: boolean; link?: Link }

const local = /^(https?):\/\/(?:[^/@]*@)?(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1\])(?=[:/?#]|$)/i
export function linkOf(src: string): Link {
  const scheme = /^([a-zA-Z][a-zA-Z0-9+.-]*):/.exec(src)?.[1].toLowerCase()
  // "main.go:12" is a line of a file, not an address
  if (!scheme || scheme === "file" || /^[^/:]+\.[^/:]+(?::\d+(?:-\d+)?){1,2}$/.test(src)) return { to: "file", src }
  const m = local.exec(src)
  return m ? { to: "site", url: m[1].toLowerCase() + "://localhost" + src.slice(m[0].length) } : { to: "web", url: src }
}

/** The projects of the computer, for `#name`: by their small letters. */
let known = new Map<string, string>()
export function knowProjects(names: string[]) { known = new Map(names.map(n => [n.toLowerCase(), n])) }

/** Bold, italic, struck out, `code`, links, as CommonMark has them; then what's ours: tasks' numbers, #projects, local addresses. */
export const inline = (s: string): Run[] => marked(join(nodes(s, undefined, {})))

/** What's ours in a text that isn't Markdown. */
export function marks(s: string): Run[] {
  const out: Run[] = []
  let at = 0
  for (const m of s.matchAll(/\bhttps?:\/\/[^\s<>«»]+/gi)) {
    let url = m[0].replace(/[.,:;!?…"']+$/, "")
    if (url.endsWith(")") && !url.includes("(")) url = url.slice(0, -1)
    if (m.index > at) out.push({ text: s.slice(at, m.index) })
    out.push({ text: url, link: linkOf(url) })
    at = m.index + url.length
  }
  if (at < s.length) out.push({ text: s.slice(at) })
  return marked(out)
}

type Look = Pick<Run, "bold" | "italic" | "code" | "strike">
type Node = { text: string; link?: Link; look: Look; mark: string; count: number; size: number; left: number; opens: boolean; closes: boolean }

const PUNCTUATION = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
const isPunct = (c: string) => PUNCTUATION.includes(c) || !/[\p{L}\p{N}\s\ud800-\udfff]/u.test(c)
const isSpace = (c: string) => /\s/.test(c)
const entities: [string, string][] = [["&amp;", "&"], ["&lt;", "<"], ["&gt;", ">"], ["&quot;", '"'], ["&#39;", "'"], ["&nbsp;", "\u00A0"]]

const run = (s: string, from: number) => { let j = from; while (j < s.length && s[j] === s[from]) j++; return j - from }

function nodes(s: string, link: Link | undefined, base: Look): Node[] {
  const out: Node[] = []
  let text = ""
  const word = (text: string, look: Look, l = link): Node => ({ text, link: l, look: { ...look }, mark: "", count: 0, size: 0, left: 0, opens: false, closes: false })
  const flush = () => { if (text) { out.push(word(text, base)); text = "" } }
  let i = 0
  while (i < s.length) {
    const c = s[i]
    if (c === "\\" && i + 1 < s.length && PUNCTUATION.includes(s[i + 1])) { text += s[i + 1]; i += 2 }
    else if (c === "`") {
      const n = run(s, i), end = codeEnd(s, i, n)
      if (end < 0) { text += s.slice(i, i + n); i += n } else {
        flush()
        let code = s.slice(i + n, end).replaceAll("\n", " ")
        if (code.length > 2 && code[0] === " " && code.at(-1) === " " && code.trim()) code = code.slice(1, -1)
        out.push(word(code, { ...base, code: true }))
        i = end + n
      }
    } else if (c === "[" || c === "!" && s[i + 1] === "[") {
      const pic = c === "!", l = link ? null : linkAt(s, pic ? i + 1 : i)
      if (!l) { text += c; i++ } else {
        flush()
        if (pic) out.push(word(l.label, base)); else out.push(...nodes(l.label, linkOf(l.src), base))
        i = l.end
      }
    } else if (c === "<") {
      const end = s.indexOf(">", i), inner = end > 0 ? s.slice(i + 1, end) : ""
      if (!link && /^(?:https?|mailto|ftp):[^\s<>]+$/i.test(inner)) { flush(); out.push(word(inner, base, linkOf(inner))); i = end + 1 } else { text += c; i++ }
    } else if (c === "&") {
      const e = entities.find(([k]) => s.startsWith(k, i))
      text += e ? e[1] : c; i += e ? e[0].length : 1
    } else if (c === "*" || c === "_" || c === "~") {
      const n = run(s, i), before = s[i - 1] ?? " ", after = s[i + n] ?? " "
      const l = !isSpace(after) && (!isPunct(after) || isSpace(before) || isPunct(before))
      const r = !isSpace(before) && (!isPunct(before) || isSpace(after) || isPunct(after))
      if (c === "~" && n > 2 || !l && !r) text += s.slice(i, i + n)
      else {
        flush()
        out.push({ text: "", link, look: { ...base }, mark: c, count: n, size: n, left: 0, opens: c === "_" ? l && (!r || isPunct(before)) : l, closes: c === "_" ? r && (!l || isPunct(after)) : r })
      }
      i += n
    } else { text += c; i++ }
  }
  flush()
  pair(out)
  return out
}

/** Where the same number of ticks comes again; -1 if it doesn't. */
function codeEnd(s: string, from: number, n: number): number {
  let j = from + n
  while (j < s.length) { if (s[j] === "`") { const k = run(s, j); if (k === n) return j; j += k } else j++ }
  return -1
}

/** `[label](src "title")` at a bracket. */
export function linkAt(s: string, from: number): { label: string; src: string; end: number } | null {
  let deep = 0, i = from
  for (; ; i++) {
    if (i >= s.length) return null
    if (s[i] === "\\") i++
    else if (s[i] === "`") { const n = run(s, i), e = codeEnd(s, i, n); i = e < 0 ? i + n - 1 : e + n - 1 }
    else if (s[i] === "[") deep++
    else if (s[i] === "]" && --deep === 0) break
  }
  if (s[i + 1] !== "(") return null
  const label = s.slice(from + 1, i), to = readTarget(s, i + 2)
  return to && label ? { label, src: to.src, end: to.end } : null
}

/** CommonMark's rule for * and _: each end looks back for the nearest beginning of its kind. */
function pair(all: Node[]) {
  let c = 0
  while (c < all.length) {
    const end = all[c]
    if (!end.size || !end.closes || !end.count) { c++; continue }
    let o = c - 1
    for (; o >= 0; o--) {
      const n = all[o]
      if (n.mark === end.mark && n.size && n.opens && n.count && (end.mark === "~" ? n.count === end.count
        : !((n.closes || end.opens) && (n.size + end.size) % 3 === 0 && (n.size % 3 !== 0 || end.size % 3 !== 0)))) break
    }
    if (o < 0) { c++; continue }
    const begin = all[o], n = end.mark === "~" ? end.count : begin.count >= 2 && end.count >= 2 ? 2 : 1
    for (const k of all.slice(o + 1, c)) {
      k.look[end.mark === "~" ? "strike" : n === 2 ? "bold" : "italic"] = true
      k.left += k.count; k.count = 0 // what's between a pair can't pair with something outside it any more
    }
    begin.count -= n; end.count -= n
  }
}

const same = (a: Run, b: Run) => !a.bold === !b.bold && !a.italic === !b.italic && !a.code === !b.code && !a.strike === !b.strike && a.link === b.link

function join(all: Node[]): Run[] {
  const out: Run[] = []
  for (const n of all) {
    const text = n.size ? n.mark.repeat(n.count + n.left) : n.text
    if (!text) continue
    const r: Run = { text, ...n.look }
    if (n.link) r.link = n.link
    const last = out.at(-1)
    if (last && same(last, r) && !last.code) last.text += text; else out.push(r)
  }
  return out
}

/** As the server's keyRe: not inside a path or base64. */
const key = /(?<![\w/+=-])(?:hgm-[a-z0-9]{6}|t-(?=[a-z]*[0-9])[a-z0-9]{6})\b/gi
const hash = /(?<![\p{L}\p{N}_/+=#-])#([\p{L}\p{N}][\p{L}\p{N}._-]{0,63})/gu
const site = /(?<![\w/.@:-])(?:https?:\/\/)?(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1\]):\d{2,5}(?:\/[^\s<>"'`|)\]}«»]*)?/gi

function marked(runs: Run[]): Run[] {
  const text = runs.map(r => r.text).join("")
  const places: { from: number; to: number; link: Link }[] = []
  for (const m of text.matchAll(site)) {
    const t = m[0].replace(/[.,:;!?…]+$/, ""), link = linkOf(/^http/i.test(t) ? t : "http://" + t)
    if (link.to === "site") places.push({ from: m.index, to: m.index + t.length, link })
  }
  for (const m of text.matchAll(key)) places.push({ from: m.index, to: m.index + m[0].length, link: { to: "task", key: m[0].toLowerCase() } })
  if (known.size) for (const m of text.matchAll(hash)) {
    let name = m[1]
    while (name && !known.has(name.toLowerCase()) && /[._-]$/.test(name)) name = name.slice(0, -1)
    const to = m.index + 1 + name.length, found = known.get(name.toLowerCase())
    if (found && !/[\p{L}\p{N}_/-]/u.test(text[to] ?? "")) places.push({ from: m.index, to, link: { to: "project", name: found } })
  }
  if (!places.length && !(known.size && runs.some(r => r.code))) return runs
  places.sort((a, b) => a.from - b.from)
  const out: Run[] = []
  let at = 0
  for (const r of runs) {
    const end = at + r.text.length
    const project = r.code && !r.link && r.text.length > 1 ? known.get(r.text.toLowerCase()) : undefined
    const mine = r.link ? [] : places.filter(p => p.from >= at && p.to <= end && (!r.code || p.from === at && p.to === end))
    if (project && !mine.length) out.push({ ...r, code: false, link: { to: "project", name: project } })
    else {
      let from = at
      for (const p of mine) {
        if (p.from < from) continue
        if (p.from > from) out.push({ ...r, text: text.slice(from, p.from) })
        out.push({ ...r, text: text.slice(p.from, p.to), code: p.link.to === "site" && r.code, link: p.link })
        from = p.to
      }
      if (from < end) out.push({ ...r, text: text.slice(from, end) })
    }
    at = end
  }
  return out
}

/** The only place an address out of a text gets into the page: nothing but these, so never `javascript:` or `data:`. */
export function safeHref(url: string): string | undefined {
  try { return ["http:", "https:", "mailto:"].includes(new URL(url).protocol) ? url : undefined } catch { return undefined }
}
