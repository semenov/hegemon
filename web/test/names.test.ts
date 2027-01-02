import assert from "node:assert/strict"
import test from "node:test"
import { marks } from "../src/model/markdown.ts"
import { asWritten, shortName, TaskNames } from "../src/model/names.ts"

const keys = (s: string) => marks(s).flatMap(r => r.link?.to === "task" ? [r.link.key] : [])

test("tasks' numbers, both kinds", () => {
  assert.deepEqual(keys("See t-k7f3xq, HGM-abcdef and hgm-k7f3xq."), ["t-k7f3xq", "hgm-abcdef", "hgm-k7f3xq"])
  // Words, paths, longer and shorter ones aren't
  assert.deepEqual(keys("t-shirts, t-mobile, a/t-k7f3xq, x-t-k7f3xq, t-k7f3xq9, t-k7f3x, sch-k7f3xq, w-k7f3xq"), [])
})

test("what they're called", () => {
  const n = new TaskNames(); let told = 0
  n.watch(() => told++)
  n.take({ names: { "hgm-aaaaaa": "Old", "t-k7f3xq": "Dark icon" }, at: 5 })
  assert.equal(n.of("hgm-aaaaaa"), "Old"); assert.equal(n.at, 5); assert.equal(n.of("t-none11"), undefined)
  n.list([{ id: "1", key: "t-k7f3xq", title: "Darker\n icon" } as any], t => t.title!)
  assert.equal(n.of("t-k7f3xq"), "Darker icon"); assert.equal(told, 2)
  n.list([{ id: "1", key: "t-k7f3xq", title: "Darker icon" } as any], t => t.title!)
  assert.equal(told, 2)
  n.forget("hgm-aaaaaa"); assert.equal(n.of("hgm-aaaaaa"), undefined)
  n.take({ error: "no such path" }); assert.equal(n.at, 5)
  assert.equal(shortName("я".repeat(200)).length, 80)
})

test("copied with the numbers", () => {
  const m = [{ key: "t-k7f3xq", shown: "◆\u00a0Dark icon" }, { key: "hgm-aaaaaa", shown: "◆\u00a0Old" }]
  assert.equal(asWritten("After ◆ Dark icon goes ◆\u00a0Old.", m), "After t-k7f3xq goes hgm-aaaaaa.")
  // Half of a title, selected so: as it is
  assert.equal(asWritten("icon goes ◆ Old", [{ key: "t-k7f3xq", shown: "◆ no" }, m[1]]), "icon goes hgm-aaaaaa")
})
