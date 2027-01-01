import assert from "node:assert/strict"
import { test } from "node:test"
import { Way } from "../src/model/way.ts"

const at = (w: Way) => w.all.map(s => s.href).join(" ")

test("screens one came through stay as they were, and are left by going back", () => {
  const w = new Way()
  w.begin(0, "#/")
  const home = w.top
  w.come(1, "#/chat/a", true); w.come(2, "#/chat/a/tasks", true)
  const tasks = w.top!
  assert.equal(at(w), "#/ #/chat/a #/chat/a/tasks")
  assert.deepEqual([w.under("#/"), w.under("#/chat/a"), w.under("#/chat/a/tasks"), w.under("#/chat/b")], [2, 1, 0, 0])
  w.come(2, "#/chat/a/tasks", false) // told twice: what moves goes on
  assert.equal(w.motion?.back, false)
  w.come(0, "#/", true)
  assert.equal(w.top, home)
  assert.deepEqual(w.motion, { back: true, from: tasks })
  w.come(1, "#/chat/a", false) // the browser's own Forward: a new screen, and no motion of ours
  assert.equal(w.motion, undefined)
  assert.equal(at(w), "#/ #/chat/a")
})

test("another address of a screen, and places from before the page was loaded", () => {
  const w = new Way()
  w.begin(5, "#/chat/a/search/")
  const s = w.top
  w.instead("#/chat/a/search/x")
  w.come(5, "#/chat/a/search/x", false)
  assert.equal(w.top, s)
  w.come(4, "#/chat/a", true) // not on the page: made anew
  assert.deepEqual([at(w), w.at], ["#/chat/a", 4])
  w.come(4, "#/", true) // the arrow with nothing to go back to
  assert.deepEqual([at(w), w.at, w.motion?.back], ["#/", 4, true])
})

test("a window over a screen is that screen, with another address", () => {
  const sheets = ["#/", "#/settings"], w = new Way((a, b) => sheets.includes(a) && sheets.includes(b))
  w.begin(0, "#/"); w.come(1, "#/settings", true)
  assert.equal(w.motion, undefined)
  assert.equal(w.all[0].key, w.all[1].key)
  w.come(2, "#/usage", true); w.come(1, "#/settings", true)
  assert.equal((w.motion as Way["motion"])?.back, true)
  w.come(0, "#/", true)
  assert.equal(w.motion, undefined)
})
