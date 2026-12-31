// Where a Markdown link or picture leads: the file or address, and the place after the closing bracket. The server and all the apps have the same rule
// (link_target.go, LinkTarget.kt); all read protocol/links.json in their tests.

const BLANK = " \t\r\n"
const MARKS = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
const title = /[ \t]+(?:"[^"]*"|'[^']*')$/
const file = /\.[A-Za-z0-9]{1,10}(?:#L\d+(?:-L?\d+)?|:\d+(?:-\d+)?(?::\d+)?)?$/
const place = /^(?:\/|~\/|\.\.?\/|file:\/)/

export type Target = { src: string; end: number }

/** Reads what follows "](", from there on. First as CommonMark has it; else a path written as it is, with spaces: agents write them so. */
export function readTarget(s: string, from: number): Target | null {
  const a = skip(s, from)
  if (s[a] === "<") {
    for (let j = a + 1; j < s.length && s[j] !== "\n"; j++) {
      if (s[j] === ">") {
        const src = unescaped(s.slice(a + 1, j), false), end = closed(s, j + 1)
        return src && end !== null ? { src, end } : null
      }
      if (s[j] === "\\") j++
    }
    return null
  }
  let depth = 0, j = a
  while (j < s.length && !BLANK.includes(s[j])) {
    if (s[j] === "\\" && j + 1 < s.length && MARKS.includes(s[j + 1])) j++
    else if (s[j] === "(") depth++
    else if (s[j] === ")" && --depth < 0) break
    j++
  }
  if (j > a && depth <= 0) { const end = closed(s, j); if (end !== null) return { src: unescaped(s.slice(a, j), false), end } }
  return asIs(s, from)
}

/** Up to the bracket that closes the link, or, if those in the name have no pair, the first one after a file's extension. */
function asIs(s: string, from: number): Target | null {
  let end = s.indexOf("\n", from)
  if (end < 0) end = s.length
  const next = s.indexOf("](", from)
  if (next >= 0 && next < end) end = next
  let depth = 0, loose: Target | null = null
  for (let i = from; i < end; i++) {
    if (s[i] === "\\") i++
    else if (s[i] === "(") depth++
    else if (s[i] === ")") {
      depth--
      const src = unescaped(blankTrim(blankTrim(s.slice(from, i)).replace(title, "")), true)
      const named = file.test(src) && (!src.includes("://") || src.startsWith("file:/"))
      if (depth < 0) return named || place.test(src) ? { src, end: i + 1 } : loose
      if (named && !loose) loose = { src, end: i + 1 }
    }
  }
  return loose
}

const blankTrim = (s: string) => s.replace(/^[ \t\r\n]+|[ \t\r\n]+$/g, "")
function skip(s: string, i: number) { while (i < s.length && BLANK.includes(s[i])) i++; return i }

/** After what may stand behind a target: a title and the closing bracket. */
function closed(s: string, at: number): number | null {
  let i = skip(s, at)
  if (i > at && (s[i] === '"' || s[i] === "'")) { const e = s.indexOf(s[i], i + 1); if (e < 0) return null; i = skip(s, e + 1) }
  return s[i] === ")" ? i + 1 : null
}

/** Without the backslashes; `spaces`: before a space too, as a shell has it. */
function unescaped(s: string, spaces: boolean): string {
  let out = ""
  for (let i = 0; i < s.length; i++) {
    if (s[i] === "\\" && i + 1 < s.length && (MARKS.includes(s[i + 1]) || spaces && s[i + 1] === " ")) i++
    out += s[i]
  }
  return out
}
