import assert from "node:assert/strict"
import { test } from "node:test"
import { hrefOf, overOf, type Route, routeOf } from "../src/app.ts"
import { happened, lastOfEach } from "../src/model/happened.ts"
import { byDay, DoneDays, Pages, type TaskDay, tasksQuery } from "../src/model/history.ts"
import { askedNow, autoNote, fewWords, ruleWords } from "../src/model/queue.ts"
import { everywhere, ofProject, sharedOf, stateName, type Todo } from "../src/model/tasks.ts"

const at = (y: number, m: number, d: number, h = 12) => new Date(y, m - 1, d, h).getTime(), now = at(2026, 12, 31)
const todo = (id: string, stage: string, more: Partial<Todo> = {}): Todo => ({ id, stage, chat: "c", project: "shop", ...more })

test("all projects: the order, the queues by name, today's finished", () => {
  const e = everywhere([todo("1", "new", { chat: "z", project: "zoo" }), todo("2", "waiting"), todo("3", "needs_you"), todo("4", "running", { running: true, room: "r" }), todo("5", "running", { running: true, room: "r" }), todo("6", "new", { project: "Apps", chat: "a" }),
    todo("7", "done", { done: now - 1000 }), todo("8", "done", { done: now - 48 * 3600_000 }), todo("9", "cancelled", { done: now - 1000 }), todo("10", "review", { done: now - 1000 })], now)
  assert.deepEqual(e.first.map(s => [s.stage, s.count]), [["needs_you", 1], ["running", 1], ["waiting", 1]])
  assert.equal(e.first[1].works[0].length, 2)
  assert.deepEqual(e.queued.map(q => q.project), ["Apps", "zoo"])
  assert.deepEqual([e.done.map(t => t.id), e.cancelled.map(t => t.id), e.review[0].count], [["7", "10"], ["9"], 1])
  assert.deepEqual(ofProject([todo("1", "new"), todo("2", "needs_you")], [todo("3", "done"), todo("4", "review")]).map(s => s.stage), ["needs_you", "new", "review", "done"])
  assert.equal(stateName(todo("1", "review")), "In review")
  assert.deepEqual([sharedOf([todo("1", "running", { began: 5, key: "A-1" }), todo("2", "running", { began: 3 })]).began, sharedOf([todo("1", "running", { key: "A-1" })]).key], [3, undefined])
})

test("days, weeks and months of the history", () => {
  const all: TaskDay[] = [{ day: "2026-12-31", n: 3, projects: { shop: 2, zoo: 1 } }, { day: "2026-12-28", n: 4, projects: { shop: 4 } }, { day: "2026-11-02", n: 1, projects: { zoo: 1 } }], d = new DoneDays(all, now, undefined, 1)
  assert.deepEqual([d.total, d.lastWeek, d.bars("days").at(-1)!.n, d.bars("weeks").at(-1)!.n, d.bars("months").at(-1)!.n, d.bars("months").length], [8, 7, 3, 7, 7, 40])
  assert.equal(d.real("months"), 2)
  assert.deepEqual(d.projects(undefined, "weeks"), { shop: 6, zoo: 1 })
  assert.equal(new DoneDays(all, now, "zoo", 1).total, 2)
  assert.equal(d.day(at(2026, 12, 31, 3)), at(2026, 12, 30, 0), "a day turns at 5:00")
  assert.equal(d.end(at(2026, 12, 28, 0), "weeks"), at(2027, 1, 4, 5))
  assert.deepEqual([d.title(at(2026, 12, 31, 0)), d.title(at(2026, 12, 30, 0))], ["Today", "Yesterday"])
  assert.equal(d.lately(9).length, 14)
  assert.deepEqual(byDay([1, 1, 2, 1], x => x).map(g => g.rows.length), [2, 1, 1])
})

test("pages: the older go on, the first anew keeps them, an old answer is dropped", async () => {
  const p = new Pages<{ id: string }>(String), pages: Record<string, { rows: { id: string }[]; next?: string }> = { "": { rows: [{ id: "a" }, { id: "b" }], next: "b" }, b: { rows: [{ id: "b" }, { id: "c" }] } }
  await p.ask(async after => pages[after]); await p.more()
  assert.deepEqual([p.rows.map(r => r.id).join(""), p.next], ["abc", ""])
  pages[""] = { rows: [{ id: "n" }, { id: "a" }, { id: "b" }], next: "b" }; await p.load(true)
  assert.deepEqual([p.rows.map(r => r.id).join(""), p.next], ["nabc", ""])
  let slow!: (x: any) => void
  const old = p.ask(() => new Promise(r => { slow = r })); await p.ask(async () => ({ rows: [{ id: "z" }], next: "z" })); slow({ rows: [{ id: "old" }] }); await old
  assert.deepEqual(p.rows.map(r => r.id), ["z"])
  await p.ask(async after => { if (after) throw new Error("gone"); return { rows: [{ id: "z" }], next: "z" } }); await p.more()
  assert.deepEqual([p.failed, p.rows.length, p.problem], [true, 1, ""])
  assert.equal(tasksQuery("history", { q: "a b&", project: undefined, after: "" }), "/api/tasks/history?q=a%20b%26")
})

test("how a project's tasks start", () => {
  assert.equal(autoNote({ on: false } as any, [], now), "On hold. You start each one yourself.")
  assert.equal(autoNote({ on: true } as any, [], now), "They start by themselves, one after another.")
  assert.equal(autoNote({ on: true, at_once: 3 } as any, [], now), "They start by themselves.")
  assert.match(autoNote({ on: true, until: now + 3600_000, cap: 60 } as any, [], now), /^Tasks have used the 60% of the limit you left them\./)
  assert.match(fewWords({ on: true, at_once: 3, few: { why: "alone", task: "1" } } as any, [todo("1", "running", { key: "A-1" })])!, /^A-1 goes alone/)
  assert.equal(ruleWords({ id: "s", chat: "c", project: "", title: "", text: "", days: [5, 1, 2, 3, 4], at: ["09:00"] }, now), "On weekdays at 09:00")
})

test("a task just given: till it's among them", () => {
  const a = { id: "x", project: "shop", chat: "c", text: "t", after: 10, state: "sent" as const }, row = (status: string) => ({ id: "c", project: "shop", title: "", status }) as any
  assert.equal(askedNow(a, undefined, []), undefined)
  assert.equal(askedNow(a, row("running"), [])!.state, "writing")
  assert.equal(askedNow({ ...a, state: "writing" }, row("idle"), [])!.state, "answered")
  assert.equal(askedNow(a, row("running"), [todo("1", "new", { created: 11 })]), undefined)
})

test("the feed and the ways", () => {
  const r = (id: string, kind: string, task: string) => ({ id, kind, task, at: 1, project: "shop" })
  assert.equal(lastOfEach([r("2", "done", "t"), r("1", "asked", "t")]).get("t"), "2")
  assert.deepEqual([happened(r("1", "asked", "t"), true), happened(r("1", "asked", "t"), false)], ["Needs you", "Asked you"])
  for (const x of [{ at: "tasks" }, { at: "newTask" }, { at: "feed" }, { at: "history", tab: "tasks" }, { at: "history", tab: "stats" }] as Route[]) assert.deepEqual(routeOf(hrefOf(x)), x)
  const task: Route = { at: "task", chat: "c", task: "t" }, feed: Route = { at: "feed" }
  assert.deepEqual([overOf(feed, task, undefined), overOf(task, task, feed), overOf({ at: "chat", chat: "c" }, task, feed), overOf(task, { at: "home" }, feed)], [feed, feed, undefined, undefined])
})
