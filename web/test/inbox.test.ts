import assert from "node:assert/strict"
import { test } from "node:test"
import { entryRoute, hrefOf, routeOf } from "../src/app.ts"
import { Chat } from "../src/model/chat.ts"
import { awaitsWord, entryEnded, type InboxEntry } from "../src/model/inbox.ts"

const entry = (e: Partial<InboxEntry>): InboxEntry => ({ id: "q/c/i7", chat: "c", ...e })

test("a line of the inbox has a page, a task's is the task's own", () => {
  const at = hrefOf(entryRoute(entry({})))
  assert.deepEqual(routeOf(at), { at: "entry", entry: "q/c/i7" })
  assert.equal(hrefOf(entryRoute(entry({ id: "t/c/t/1", task: "t" }))), "#/chat/c/task/t")
  assert.deepEqual(routeOf("#/inbox"), { at: "inbox", chat: undefined })
  assert.deepEqual(routeOf(hrefOf({ at: "inbox", chat: "c" })), { at: "inbox", chat: "c" })
})

test("what became of it, in the app's words", () => {
  const of = (e: Partial<InboxEntry>) => entryEnded(entry({ closed: 1, ...e }))
  assert.equal(entryEnded(entry({})), undefined)
  assert.equal(of({ how: "allowed" }), "You allowed it")
  assert.equal(of({ how: "answered", answer: "Yes" }), "You: Yes")
  assert.equal(of({ how: "answered" }), "You answered")
  assert.equal(of({ how: "taken", why: "found it" }), "Taken back by the agent: found it")
  assert.equal(of({ how: "gone" }), "Not needed any more")
})

test("an answer is awaited after one's own word, not for ever", () => {
  const mine = { id: "1", at: 1000, by: { kind: "user" }, kind: "say" }, now = 2000
  assert.ok(awaitsWord(entry({}), [mine], now))
  assert.ok(!awaitsWord(entry({}), [mine, { ...mine, id: "2", by: { kind: "agent" } }], now))
  assert.ok(!awaitsWord(entry({}), [{ ...mine, decided: true }], now) && !awaitsWord(entry({}), [{ ...mine, state: "failed" }], now) && !awaitsWord(entry({}), [mine], now + 700_000))
  assert.ok(awaitsWord(entry({ busy: true }), [], now) && !awaitsWord(entry({ closed: 1, busy: true }), [], now))
})

test("a question that goes by itself while it's on the screen keeps its card", () => {
  const questions = [{ id: "i7", text: "Blue?" }], meta = { id: "c", project: "p", title: "" }
  const chat = (seen: boolean) => { const c = new Chat("c"); c.apply({ t: "snap", seq: 1, meta: { ...meta, questions }, state: { status: "idle" }, items: [{ id: "i7", kind: "text", text: "Blue?", question: "Blue?", replies: ["Yes"] }] }); c.seen = seen; return c }
  const without = { op: "meta", seq: 2, meta }
  const gone = (c: Chat, ...events: object[]) => { c.apply({ t: "evs", events }); return c.gone.has("i7") }
  assert.ok(gone(chat(true), without))
  assert.ok(!gone(chat(false), without))
  const answered = chat(true)
  answered.answered("i7")
  assert.ok(!gone(answered, without))
  // Answered from another device: a message came, and work began
  assert.ok(!gone(chat(true), without, { op: "put", seq: 3, item: { id: "u-1", kind: "user", text: "Yes" } }))
  assert.ok(!gone(chat(true), without, { op: "state", seq: 3, state: { status: "thinking" } }))
})
