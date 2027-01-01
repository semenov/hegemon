import assert from "node:assert/strict"
import { test } from "node:test"
import { madeStands, madeTitle } from "../src/model/made.ts"
import { limitTitle, limitWords, movesFor, startNote, waysOf } from "../src/model/queue.ts"
import { branchesOf, reviewButton, reviewLink, shortAddress } from "../src/model/review.ts"
import type { Todo } from "../src/model/tasks.ts"

const now = new Date(2026, 11, 31, 12).getTime(), todo = (id: string, more: Partial<Todo> = {}): Todo => ({ id, stage: "new", key: "S-" + id, readonly: false, alone: false, auto: true, ...more })

test("how it's to be done: what may be chosen", () => {
  const a = todo("1"), b = todo("2"), q = { on: true, at_once: 3 } as any
  assert.deepEqual([waysOf(a, [a, b], q), waysOf(b, [a, b], q), waysOf(b, [a, b])], [["readonly", "alone"], ["follows", "readonly", "alone"], ["follows", "readonly"]])
  assert.deepEqual(waysOf(todo("2", { readonly: true }), [a, b], q), ["follows", "readonly"])
  assert.deepEqual([waysOf(todo("2", { stage: "running" }), [a, b], q), waysOf(todo("9"), [a, b], q)], [[], []])
  assert.deepEqual(waysOf(b, [todo("1", { stage: "needs_you" }), b], q), ["readonly", "alone"], "one that needs the person isn't gone on from")
})

test("why it hasn't begun", () => {
  const a = todo("1", { alone: true }), b = todo("2"), q = { on: true, at_once: 3, few: { why: "alone", task: "1" } } as any
  assert.match(startNote(b, q, [a, b], now, true), /^Starts by itself, in its turn\. S\u20111 goes alone/)
  assert.equal(startNote(a, q, [a, b], now, true), "Starts by itself, in its turn.")
  assert.equal(startNote(todo("2", { readonly: true }), q, [a, b], now, true), "Starts by itself, in its turn.")
  assert.equal(startNote(todo("2", { auto: false }), q, [a, b], now, true), "You start it yourself.")
  const held = { ...q, hold: { for: ["Shop"], until: now + 1000 } }
  assert.match(startNote(b, held, [a, b], now, true), /menu\.$/)
  assert.doesNotMatch(startNote(b, held, [a, b], now, false), /menu/)
  assert.match(startNote(b, { on: false } as any, [a, b], now, true), /once auto-start is on/)
})

test("the limit, and who can go on", () => {
  const moves = [{ engine: "claude", model: "", name: "Claude" }, { engine: "codex", model: "cx:gpt-6", name: "GPT-6" }, { engine: "opencode", model: "go:x", name: "X", low: true }]
  assert.deepEqual(movesFor(todo("1"), moves).map(m => m.engine), ["codex"])
  assert.deepEqual(movesFor(todo("1", { engine: "codex" }), moves).map(m => m.engine), ["claude"])
  assert.deepEqual(movesFor(todo("1"), undefined), [])
  assert.deepEqual([limitTitle(todo("1", { limit: true })), limitTitle(todo("1", { spare: 8 })), limitTitle(todo("1", { spare: 40, cap: 60 }))], ["The Claude limit is used up", "8% of the Claude limit is left", "Tasks have reached 60% of the Claude limit"])
  assert.match(limitWords(todo("1", { running: true, spare: 8, until: now }), true), /limit is back \(.+\)\. Or another agent does it now\.$/)
})

test("what it made, and what becomes of it", () => {
  const m = { kind: "container", id: "ab12", name: "shop-db" }
  assert.deepEqual([madeTitle(m), madeTitle({ kind: "new", id: "x" }), madeStands(m, false), madeStands(m, true)], ["container shop-db", "x", "There while the task goes on", "Will be removed by itself once nobody needs it"])
  assert.deepEqual([madeStands({ ...m, state: "kept", why: "for **tests**" }, true), madeStands({ ...m, state: "later" }, true)], ["Stays: for tests", "Stays"])
})

test("the review: the button, the branches, the links", () => {
  const done = todo("1", { stage: "done", done: now }), open = { repo: "shop", state: "open" }
  assert.deepEqual(branchesOf({ ...done, work: { parts: [{ repo: "repos/shop", branch: "b" }, { repo: "repos/app" }, { repo: "x", branch: "b" }] } }), ["shop"])
  assert.deepEqual([{}, { requests: [open] }, { requests: [{ ...open, unsent: true }] }, { requests: [{ ...open, remarks: 2 }] }, { requests: [{ ...open, state: "merged" }] }].map(x => reviewButton({ ...done, ...x })),
    ["See what will be sent", "More", "Send the new commits", "New remarks: 2", undefined])
  assert.deepEqual([reviewLink({ ...open, url: "https://x.test/1" }), reviewLink({ ...open, url: "javascript:alert(1)" }), reviewLink(open)], ["https://x.test/1", undefined, undefined])
  assert.deepEqual([shortAddress("git@gitlab.com:team/shop.git"), shortAddress("https://u:p@h.test/a/b.git")], ["gitlab.com/team/shop", "h.test/a/b"])
})
