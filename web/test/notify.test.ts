import assert from "node:assert/strict"
import { test } from "node:test"
import { hrefOf, routeOf } from "../src/app.ts"
import { aboutOf, inSight, type Note, placeOf } from "../src/notify.ts"

const note = (n: Partial<Note>): Note => ({ title: "t", ...n })

test("a click leads to what the notification is about", () => {
  const to = (n: Partial<Note>) => hrefOf(placeOf(note(n)))
  assert.equal(to({ chat: "c", task: "" }), "#/chat/c")
  assert.equal(to({ chat: "c", entry: "q/c/i7" }), "#/entry/q%2Fc%2Fi7")
  assert.equal(to({ chat: "c", task: "t", entry: "t/c/t/2026" }), "#/chat/c/task/t")
  assert.equal(to({ chat: "c", entry: "s/c/why/5" }), "#/chat/c/tasks")
  assert.equal(to({ chat: "c", entry: "l/codex/out" }), "#/usage")
  assert.equal(to({}), "#/")
  assert.equal(aboutOf(note({ chat: "c", task: "t" })), "t")
})

test("nothing is told of what's before one's eyes", () => {
  const sees = (hash: string, wide: boolean, n: Partial<Note>) => inSight(routeOf(hash), wide, note(n))
  assert.ok(sees("#/chat/c", false, { chat: "c" }))
  assert.ok(!sees("#/chat/c", true, { chat: "d" }))
  assert.ok(!sees("#/chat/c/task/t", false, { chat: "c" })) // the chat isn't on a narrow screen then
  assert.ok(sees("#/chat/c/task/t", true, { chat: "c" }))
  assert.ok(sees("#/chat/c/task/t/changes/2", true, { chat: "c", task: "t" }))
  assert.ok(!sees("#/chat/c/task/t/changes/2", true, { chat: "c" }))
  assert.ok(sees("#/chat/c/tasks", false, { chat: "c", task: "t" }))
  assert.ok(sees("#/chat/c/search/w", true, { chat: "c" }) && !sees("#/chat/c/search/w", false, { chat: "c" }) && !sees("#/chat/c/search/w/i7", true, { chat: "c" })) // what was found lies over the chat
  assert.ok(sees("#/entry/q%2Fc%2Fi7", false, { chat: "c", entry: "q/c/i7" }) && !sees("#/entry/q%2Fc%2Fi7", false, { chat: "c", entry: "q/c/i8" }))
  assert.ok(!sees("#/", true, { chat: "c" }) && !sees("#/files/c", true, { chat: "c" }))
})
