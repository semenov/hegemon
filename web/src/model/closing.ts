import type { Item } from "./items.ts"
import { readTarget } from "./linkTarget.ts"
import { parse } from "./markdown.ts"

/**
 * The end of an answer that asks something with ready answers: what comes before, its question, the answers. Of one that's done the computer says it
 * (`question`, `replies`, `tail`); only while the words still come it's looked for here, so that the arrows don't flash by. As Replies.kt.
 */
export type Closing = { rest: string; question: string | null; replies: string[] }

/** Of an answer that's done; null if it asks nothing. */
export function closingOf(item: Item, text: string): Closing | null {
  if (!item.replies) return null
  const tail = item.tail
  return { rest: tail && text.endsWith(tail) ? text.slice(0, -tail.length).trim() : text, question: item.question ?? null, replies: item.replies }
}

/** Of one that's being written: a closing list whose every item starts with an arrow, as the server's splitReplies. */
export function closingIn(text: string): Closing | null {
  let rest = text.trimEnd(), found = false, out: string[] = []
  while (rest) {
    const start = rest.lastIndexOf("\n") + 1, line = rest.slice(start).trim()
    if (!line || !"-*•".includes(line[0])) break
    const item = line.replace(/^[-*•]+/, "").trim()
    if (item.startsWith("→")) { found = true; const r = replyOf(item.slice(1).trim()); if (r) out.unshift(r) }
    else if (item || found) break // a bare "-" at the end is one being written
    rest = rest.slice(0, start).trimEnd()
  }
  if (!found || ("\n" + rest).split("\n```").length % 2 === 0) { // inside a code block it's an example
    const old = block(text)
    if (!old) return null
    rest = old.rest; out = old.replies
  }
  const cut = rest.lastIndexOf("\n\n"), q = rest.slice(cut < 0 ? 0 : cut + 2).trim(), only = q ? parse(q) : []
  return only.length === 1 && only[0].is === "p" ? { rest: cut < 0 ? "" : rest.slice(0, cut), question: q, replies: out } : { rest, question: null, replies: out }
}

/** A closing ```replies block, the format until Dec 22: in old chats. */
function block(text: string): { rest: string; replies: string[] } | null {
  const at = text.lastIndexOf("```replies")
  if (at < 0 || at > 0 && text[at - 1] !== "\n") return null
  const inside = text.slice(at + 10), end = inside.indexOf("```")
  if (end >= 0 && inside.slice(end + 3).trim()) return null
  return { rest: text.slice(0, at).trim(), replies: (end < 0 ? inside : inside.slice(0, end)).split("\n").map(l => replyOf(l.replace(/^[ \-*•]+|[ \-*•]+$/g, ""))).filter(Boolean) }
}

/** A bullet with nothing after it yet isn't shown: it may be the first reply's. */
export const withoutBareBullet = (text: string) => text.replace(/\n- ?$/, "")

/** A ready answer without its picture; one that's only a picture is called as that is (the server's replyOf). */
export function replyOf(raw: string): string {
  let out = "", at = 0, alt: string | null = null
  const start = /!\[([^\]]*)\]\(/g
  for (let m; (start.lastIndex = Math.max(at, start.lastIndex), m = start.exec(raw));) {
    const from = m.index + m[0].length, to = readTarget(raw, from)
    if (!to) continue
    alt ??= m[1].trim()
    out += raw.slice(at, m.index); at = to.end; start.lastIndex = at
  }
  if (alt === null) return raw
  return (out + raw.slice(at)).split(/[ \t\n]+/).filter(Boolean).join(" ") || alt
}
