import assert from "node:assert/strict"
import { test } from "node:test"
import { Chat } from "../src/model/chat.ts"
import { freeName, slugOf } from "../src/model/lists.ts"
import { isWhole, late, movable, movedTo, runWords, type Schedule, scheduleChange, whenOf } from "../src/model/queue.ts"
import type { Todo } from "../src/model/tasks.ts"

const todo = (id: string, stage: string, more: Partial<Todo> = {}): Todo => ({ id, stage, ...more })

test("one of the queue goes to another place among its own kind", () => {
  const all = [todo("r", "running", { running: true }), todo("a", "new"), todo("w", "waiting"), todo("b", "new"), todo("v", "waiting", { running: true }), todo("c", "new"), todo("q", "needs_you")]
  assert.deepEqual(movable(all, "new").map(t => t.id), ["a", "b", "c"])
  assert.deepEqual(movable(all, "waiting").map(t => t.id), ["w"]) // one that keeps its place in work isn't moved
  assert.deepEqual(movedTo(all, "new", "c", 0), ["r", "v", "c", "w", "a", "b", "q"])
  assert.deepEqual(movedTo(all, "new", "a", 2), ["r", "v", "b", "w", "c", "a", "q"])
})

test("the order put here stays until the computer has it", () => {
  const c = new Chat("c"), snap = (...ids: string[]) => ({ t: "snap", seq: 1, items: [], todos: ids.map(id => todo(id, "new")) }), now = () => c.queue.map(t => t.id).join("")
  c.apply(snap("a", "b", "c")); c.line(["c", "a", "b"])
  assert.equal(now(), "cab")
  c.apply(snap("a", "b", "c", "d")); assert.equal(now(), "cabd") // something else has changed meanwhile
  c.apply(snap("c", "a", "b", "d")); assert.equal(c.lining, undefined)
  c.apply(snap("b", "a")); assert.equal(now(), "ba")
  c.line(["a", "b"]); c.line(); assert.equal(now(), "ba") // not taken
})

test("a schedule: only what was changed goes", () => {
  const s: Schedule = { id: "s", chat: "c", project: "p", title: "News", text: "Read", at: ["09:00"], days: [5, 1] }, was = whenOf(s, 1000)
  assert.equal(was.kind, "weekly")
  assert.deepEqual(scheduleChange(s, "News", "Read", was, { ...was, days: [1, 5] }), {})
  assert.deepEqual(scheduleChange(s, "New", "Read", was, was), { title: "New" })
  assert.deepEqual(scheduleChange(s, "News", "Read", was, { ...was, kind: "daily", times: ["09:00", "18:00"] }), { at: ["09:00", "18:00"], days: [], dates: [] })
  assert.deepEqual(scheduleChange(s, "News", "Read", was, { ...was, kind: "once", once: 5000 }), { once: 5000 })
  assert.deepEqual([isWhole(was, 0), isWhole({ ...was, days: [] }, 0), isWhole({ ...was, times: [""] }, 0), isWhole({ ...was, kind: "monthly" }, 0), isWhole({ ...was, kind: "once", once: 5 }, 9)], [true, false, false, false, false])
  assert.deepEqual([runWords({ due: 0, at: 0, over: "A-1" }), runWords({ due: 0, at: 0 }), runWords({ due: 0, at: 0, task: "t" }), runWords({ due: 0, at: 0, task: "t", stage: "done" })], ["Skipped: the last one wasn’t finished", "In the chat", "Deleted", "Done"])
  assert.deepEqual([late({ due: 0, at: 300_001 }), late({ due: 0, at: 300_000 })], [true, false])
})

test("another name: a folder's, or any words", () => {
  assert.deepEqual([slugOf(" My Shop "), slugOf("Магазин"), slugOf(".x")], ["my-shop", undefined, undefined])
  assert.deepEqual([freeName(" Магазин "), freeName("a/b"), freeName("~a"), freeName(" "), freeName("a".repeat(65))], ["Магазин", undefined, undefined, undefined, undefined])
})
