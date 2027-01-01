import assert from "node:assert/strict"
import { readFileSync } from "node:fs"
import { test } from "node:test"
import { Chat, LOCAL } from "../src/model/chat.ts"
import { closingIn, closingOf } from "../src/model/closing.ts"
import { asksChat, isLetter, isNews, isNudge } from "../src/model/items.ts"
import { speak, tr } from "../src/model/language.ts"
import { homeOf, List, slugOf } from "../src/model/lists.ts"
import { partOf } from "../src/model/quote.ts"
import { linkAt, linkOf, parse, plain, safeHref } from "../src/model/markdown.ts"
import { wasNow } from "../src/model/comments.ts"
import { canChange, choosesAuto, statusOf, standing } from "../src/model/tasks.ts"

const example = (name: string) => JSON.parse(readFileSync(new URL(`../../protocol/${name}.json`, import.meta.url), "utf8"))
const open = () => { const c = new Chat("c"), m = example("chat"); assert.ok(c.apply(m.message)); return { c, shows: m.shows } }

test("a chat's rows, cards, questions and tasks are the ones every app shows", () => {
  const { c, shows } = open()
  const as = (it: any) => asksChat(it) ? "question" : isNews(it) ? "news" : isNudge(it) ? "nudge" : isLetter(it) ? "letter" : it.kind
  assert.deepEqual(c.visible.map(r => ({ id: r[0].id, as: as(r[0].item) })), shows.rows.map((r: any) => ({ id: r.id, as: r.as })))
  for (const [id, inside] of Object.entries(shows.cards)) {
    const b = c.boxes.find(b => b.id === id)!
    assert.deepEqual((isNews(b.item) ? c.newsTurn(b) : c.exchange(b)).inside.map(b => b.id), inside)
  }
  for (const [id, asks] of Object.entries<any>(shows.asks)) assert.deepEqual({ ...c.boxes.find(b => b.id === id)!.closing }, asks)
  for (const [id, t] of Object.entries<any>(shows.tasks)) {
    const there = c.task(id)!
    assert.equal(standing(there), t.stage, id)
    assert.equal(there.engine ?? "claude", t.engine)
    assert.notEqual(statusOf(there), "waiting")
  }
})

test("what comes later changes it", () => {
  const { c } = open(), e = example("events"), s = e.shows
  assert.ok(c.apply(e.message))
  assert.equal(c.seq, s.last_seq); assert.equal(c.state.status, s.status); assert.equal(c.meta.title, s.title)
  for (const id of s.gone) assert.equal(c.item(id), undefined)
  for (const [id, text] of Object.entries(s.texts)) assert.equal(c.boxes.find(b => b.id === id)?.text, text)
  for (const [id, state] of Object.entries(s.changed)) assert.equal(c.item(id)?.state, state)
})

test("the list and its change", () => {
  const a = example("list"), b = example("list_change"), one = List.of(a.message)
  assert.deepEqual(one.chats.rows.map(c => c.id), a.shows.chats)
  assert.deepEqual(one.tasks.rows.map(t => t.id), a.shows.tasks)
  assert.deepEqual(one.inbox.map(t => t.id), a.shows.inbox)
  const two = one.changed(b.message)!
  assert.deepEqual(two.chats.rows.map(c => c.id), b.shows.chats)
  assert.deepEqual(two.tasks.rows.map(t => t.id), b.shows.tasks)
  assert.equal(two.rest.older_topics, b.shows.older_topics)
  assert.equal(two.changed(b.message), null)
})

test("ready answers, while they're written and after", () => {
  for (const c of example("replies").cases) {
    const got = closingIn(c.text), body = got ? [got.rest, got.question].filter(Boolean).join("\n\n") : c.text
    assert.deepEqual(got?.replies ?? [], c.replies ?? [], c.text)
    if (got) assert.equal(body.trim(), (c.body ?? c.text).trim(), c.text)
  }
  assert.equal(closingOf({ id: "a", kind: "text" }, "- → Yes"), null)
})

test("a sent message is there once, whichever way it comes back", () => {
  const { c } = open(), n = c.boxes.length
  c.add({ id: LOCAL + "x", kind: "user", role: "user", state: "sending", text: "hi", ts: new Date().toISOString() })
  const key = c.lines.at(-1)!.key
  c.apply({ t: "evs", events: [{ seq: c.seq + 1, op: "put", item: { id: "u-x", kind: "user", role: "user", text: "hi", ts: new Date().toISOString() } }] })
  assert.equal(c.boxes.length, n + 1)
  assert.equal(c.lines.at(-1)!.key, key) // the same row on the screen
  c.add({ id: LOCAL + "y", kind: "user", role: "user", state: "failed", text: "stays" })
  c.apply(example("chat").message)
  assert.ok(c.item(LOCAL + "y"))
})

test("words come out while they're looked at, and are all there when they aren't", () => {
  const { c } = open()
  c.seen = true
  const put = (op: any) => c.apply({ t: "evs", events: [{ seq: c.seq + 1, ...op }] })
  put({ op: "put", item: { id: "t-new", kind: "text", state: "streaming", text: "" } })
  put({ op: "append", id: "t-new", field: "text", s: "One two three four five six" })
  assert.ok(c.writing)
  c.reveal(0.05)
  const b = c.boxes.find(b => b.id === "t-new")!
  assert.ok(b.revealing && b.blocks.length === 1)
  c.seen = false
  assert.ok(!c.writing)
})

test("Markdown brings no HTML, and only real addresses are links to the web", () => {
  assert.deepEqual(parse("<b>x</b>\n\n- a\n- b").map(b => b.is), ["p", "li", "li"])
  assert.equal(plain("**a** `b`"), "a b")
  assert.equal(linkOf("https://example.org/").to, "web")
  for (const f of ["main.go:12", "main.go:12:3", "main.go:12-20", "src/main.go:12", "a.md"]) assert.equal(linkOf(f).to, "file", f)
  for (const w of ["mailto:a@b.co", "tel:123", "x.y:z"]) assert.equal(linkOf(w).to, "web", w)
})

test("where links lead, by protocol/links.json, and none runs anything", () => {
  const bare = (s: string | null) => s === null ? null : s.replaceAll("%20", " ")
  for (const c of example("links").cases as { written: string; src: string | null }[]) assert.equal(bare(linkAt(`[x](${c.written})`, 0)?.src ?? null), bare(c.src), c.written)
  for (const bad of ["javascript:alert(1)", "JaVaScRiPt:alert(1)", " javascript:alert(1)", "java\nscript:alert(1)", "data:text/html,x", "vbscript:x", "blob:http://a/b", "file:///etc/passwd", "//evil.example", ""]) assert.equal(safeHref(bad), undefined, bad)
  assert.equal(safeHref("https://example.org/?a=1"), "https://example.org/?a=1")
})

test("projects in their places", () => {
  const now = Date.parse("2026-12-31T12:00:00Z"), p = (name: string, more = {}) => ({ name, ...more })
  const h = homeOf([{ id: "1", project: "a", title: "", status: "idle", updated: "2026-12-30T00:00:00Z" }], [p("a"), p("b"), p("c", { archived: true }), p("d", { pinned: true })], now)
  assert.deepEqual([h.recent, h.rest, h.archived].map(l => l.map(e => e.name)), [["d", "a"], ["b"], ["c"]])
})

test("a new project's name out of a search", () => {
  assert.equal(slugOf("  Garden Lights "), "garden-lights")
  assert.equal(slugOf("сад"), undefined)
  assert.equal(slugOf(".git"), undefined)
})

test("languages: a hole keeps its place, the unknown stays English", () => {
  speak("de", { app: { "Cancelled along with %s, which had asked for it": "Zusammen mit %s abgebrochen" } })
  assert.equal(tr("Nothing such", "Ничего такого"), "Nothing such")
  speak("ru", {}); assert.equal(tr("Yes", "Да"), "Да")
  speak("en", {})
})

test("what a topic is begun from, and ready answers without a question kept", () => {
  assert.equal(partOf("the whole of it ", " the whole of it"), undefined)
  assert.equal(partOf("whole", "the whole of it"), undefined)
  assert.equal(partOf(" whole of ", "the whole of it"), "whole of")
  const c = new Chat("c"), put = (items: any[]) => c.apply({ t: "snap", seq: 1, meta: { id: "c", project: "p", title: "p" }, state: { status: "idle" }, items })
  put([{ id: "u-1", kind: "user", text: "a" }, { id: "t-1", kind: "text", text: "First" }, { id: "s", kind: "text", text: "an agent's", parent: "x" }, { id: "e-1", kind: "turn" }, { id: "e-2", kind: "turn" }])
  const at = (id: string) => c.boxes.find(b => b.id === id)!
  assert.ok(c.discussable)
  assert.equal(c.lastWords(at("e-1"))?.id, "t-1")
  assert.equal(c.lastWords(at("e-2")), undefined)
  put([{ id: "t-1", kind: "text", text: "Done.\n\n- → Yes\n- → No" }, { id: "e-1", kind: "turn" }])
  assert.ok(c.repliesLive(at("t-1")))
  put([{ id: "t-1", kind: "text", text: "Done.\n\n- → Yes\n- → No" }, { id: "e-1", kind: "turn" }, { id: "u-2", kind: "user", text: "Yes" }])
  assert.ok(!c.repliesLive(at("t-1")))
})
test("of a task's changed text only the lines that changed", () => {
  assert.deepEqual(wasNow("One\n\n  two \nthree", "One\ntwo and a half\nthree\nfour"), [[-1, "two"], [1, "two and a half"], [1, "four"]])
  assert.deepEqual(wasNow("", "One"), [[1, "One"]])
})
test("a task not begun can be changed and started by itself; one that goes on can't", () => {
  const t = { id: "t", key: "hgm-aaaaaa", stage: "new", auto: false }
  assert.ok(canChange(t) && choosesAuto(t))
  assert.ok(!canChange({ ...t, stage: "running", running: true }) && !choosesAuto({ ...t, go: true }) && !choosesAuto({ ...t, finished: 1 }))
})
