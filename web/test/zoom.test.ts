import assert from "node:assert/strict"
import { test } from "node:test"
import { about, closes, dragged, fit, FITTED, over, pinched, pulled, rest, shade, turned, twice } from "../src/model/zoom.ts"

const room = { w: 400, h: 800 }, p = fit({ w: 1000, h: 1000 }, room), near = (a: number, b: number) => assert.ok(Math.abs(a - b) < .01, `${a} is not ${b}`)

test("a picture is fitted to the screen, a small one too", () => {
  assert.deepEqual(p, { w: 400, h: 400 })
  assert.deepEqual(fit({ w: 10, h: 40 }, room), { w: 200, h: 800 })
})
test("what's under the fingers stays there", () => {
  const v = about({ s: 2, x: 30, y: -10 }, { x: 100, y: 50 }, 4)
  near((100 - v.x) / 4, (100 - 30) / 2); near((50 - v.y) / 4, (50 + 10) / 2)
  const w = pinched(FITTED, 2, { x: 50, y: 0 }, { x: 60, y: 5 })
  near(w.x, -40); near(w.y, 5)
  assert.ok(pinched(FITTED, 20, { x: 0, y: 0 }, { x: 0, y: 0 }).s < 9 && pinched(FITTED, .25, { x: 0, y: 0 }, { x: 0, y: 0 }).s === .5)
})
test("let go, it lies within its edges", () => {
  assert.deepEqual(rest({ s: 9, x: 5000, y: -5000 }, p, room), { s: 5, x: 800, y: -600 })
  assert.deepEqual(rest({ s: .6, x: 50, y: 50 }, p, room), FITTED)
  const far = dragged({ s: 2, x: 200, y: 0 }, 100, 0, p, room)
  assert.ok(far.x > 200 && far.x < 300)
})
test("two taps enlarge the place tapped, and two more fit it again", () => {
  assert.deepEqual(twice(FITTED, { x: 50, y: 100 }, p, room), { s: 3, x: -150, y: -200 })
  assert.deepEqual(twice(FITTED, { x: 190, y: 0 }, p, room), { s: 3, x: -400, y: 0 })
  assert.deepEqual(twice({ s: 3, x: -150, y: 0 }, { x: 0, y: 0 }, p, room), FITTED)
})
test("a pull closes when it's far or fast, up or down, and not on its way back", () => {
  assert.ok(closes(130, 0) && closes(-130, 0) && closes(40, 900) && closes(-40, -900))
  assert.ok(!closes(60, 100) && !closes(10, 2000) && !closes(200, -500) && !closes(-200, 500))
  assert.ok(shade(100, room) < 1 && shade(-100, room) === shade(100, room))
  const v = pulled({ x: 100, y: 0 }, 0, 200, room)
  near(100 * v.s + v.x, 100) // the finger holds the same place
})
test("they turn by half a screen or a quick finger, and no further than the last", () => {
  assert.equal(turned(0, 3, -50, -500, room), 1)
  assert.equal(turned(1, 3, 210, 0, room), 0)
  assert.equal(turned(1, 3, 210, -500, room), 1)
  assert.equal(turned(1, 3, 100, 0, room), 1)
  assert.equal(turned(2, 3, -300, -900, room), 2)
})
test("the large one lies over the small one, cut as that is", () => {
  const wide = fit({ w: 800, h: 400 }, room), tile = { left: 20, top: 100, width: 100, height: 100 } // 400 × 200
  const a = over(wide, room, tile, 14, { whole: false, top: false })
  assert.deepEqual(a.view, { s: .5, x: -130, y: -250 }); assert.equal(a.cut, "inset(0px 100px 0px 100px round 28px)")
  // A long sheet shows its top
  const long = fit({ w: 100, h: 800 }, room), b = over(long, room, tile, 0, { whole: false, top: true }) // 100 × 800
  assert.equal(b.cut, "inset(0px 0px 700px 0px round 0px)"); near(b.view.y - 400, 100 - 400)
  assert.deepEqual(over(wide, room, { left: 0, top: 300, width: 400, height: 200 }, 0, { whole: true, top: false }).view, FITTED)
})
