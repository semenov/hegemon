import assert from "node:assert/strict"
import test from "node:test"
import { kept, Typing } from "../src/model/typing.ts"

// As TypingTest.kt has it
test("what is seen stays seen", () => {
  const said = ["", "Купить", "Купить новые шины", "Купить новые шины для гор", "Купить новые шины для городского велосипеда."]
  for (const every of [0.05, 0.2, 0.64]) { // sooner than the last bunch is typed, too
    const t = new Typing(""), most: number[] = []
    let now = 100, had = 0
    for (const s of said) {
      t.take(s, now)
      for (let i = had; i < s.length; i++) assert.equal(t.seen(i, now), 0)
      had = s.length
      for (const until = now + every; now < until; now += 1 / 90) for (let i = 0; i < s.length; i++) { const x = t.seen(i, now); assert.ok(x >= (most[i] ?? 0) - 0.001, `${every}: letter ${i} of «${s}»: ${most[i]} → ${x}`); most[i] = x }
    }
    now += 2
    assert.ok(!t.runs(now)); assert.equal(t.solid(now), said.at(-1)!.length)
  }
})
test("a bunch takes its time and a correction none", () => {
  const t = new Typing("Раз два"); assert.equal(t.solid(0), 7); assert.ok(!t.runs(0))
  t.take("Раз два три", 10); assert.equal(t.solid(10), 7); assert.equal(t.seen(7, 10), 0); assert.ok(t.runs(10.1)); assert.ok(!t.runs(10.8))
  t.take("Раз, да три", 11); assert.equal(t.solid(11), 11)
  t.take("Раз", 12); assert.equal(t.solid(12), 3)
  t.take("Раз два три", 13, true); assert.equal(t.solid(13), 11)
})
test("a word heard otherwise doesn't make those after it new", () => {
  const end = (a: string, b: string) => b.slice(0, kept(a, b).end)
  assert.equal(end("шины для гар", "шины для гор и велосипеда"), "шины для гор")
  assert.equal(end("шины для гор", "шины для городского велосипеда"), "шины для гор")
  assert.equal(end("купить шины для велосипеда", "купить новые шины для велосипеда и масло"), "купить новые шины для велосипеда")
  assert.equal(end("раз два три", "раз три четыре"), "раз три")
  assert.equal(end("раз", "два"), "два"); assert.equal(end("раз", ""), ""); assert.equal(end("", "раз"), "")
  const t = new Typing(""); t.take("раз дв три", 1); t.take("раз двадцать три четыре", 5)
  assert.equal(t.solid(5), "раз двадцать три".length); assert.equal(t.seen("раз двадцать три".length, 5), 0)
})
