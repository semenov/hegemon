import assert from "node:assert/strict"
import { test } from "node:test"
import { agentsOf, type Agent, type LimitWindow, known, mainWindow, usageCard, windowAt } from "../src/model/agents.ts"
import { speak } from "../src/model/language.ts"
import { effortOf, type ModelInfo, modelLabel, modelName, offered, pickOf, switchAsks } from "../src/model/models.ts"
import { agentsNow, amount, capSteps, ceilingOf, compact, paceSpan, usageLabel, usagePath, usd, windowReset, windowTitle, windowWords } from "../src/model/usage.ts"
import { routeOf, hrefOf } from "../src/app.ts"

// The same as UsageTest.kt has
const now = Date.now(), s = now / 1000
const week = (state?: string, more: Partial<LimitWindow> = {}): LimitWindow => ({ pool: "Claude", used: 0.4, resets: s + 3 * 86400, minutes: 10080, state, at: s, ...more })
const agent = (engine: Agent["engine"], state: string, ...w: LimitWindow[]): Agent => ({ engine, state, metered: false, pools: w.length ? [w] : [] })

test("amounts", () => {
  assert.equal([850, 1240, 317_000, 999_600, 1_240_000, 125e6, 1.2e9].map(amount).join(" "), "850 1.2K 317K 1M 1.2M 125M 1.2B")
  assert.equal([0, 0.00001, 0.005, 12.349].map(usd).join(", "), "$0.00, < $0.0001, $0.0050, $12.35")
  const r = { name: "x", n: 5, values: { total: 1500, usd: 2 }, known: { total: 4 } }
  assert.deepEqual([compact(r, "total"), compact(r, "usd"), compact(r, "input")], ["≥ 1.5K", "$2.00", "—"])
  speak("ru", {}); assert.equal(amount(1_240_000), "1,2\u00A0млн"); speak("en", {})
})

test("the forecast in words", () => {
  const says = (state: string, start: string, more?: Partial<LimitWindow>) => assert.ok(windowWords(week(state, more), now).startsWith(start), windowWords(week(state, more), now))
  says("lasts", "Lasts until it resets "); says("lasts", "At the pace of the last day", { lately: s + 86400 }); says("short", "Runs out any minute", { ends: s + 20 }); says("capped", "Tasks have reached 80%", { cap: 80 })
  assert.match(windowWords(week("short", { ends: s + 86400 }), now), /, (48 h|2 days) before it resets$/); assert.match(windowWords(week("short", { ends: s + 86400, slower: true }), now), /At the pace of the last day it lasts$/)
  assert.match(windowWords(week("stops", { ends: s + 86400, cap: 60 }), now), /pause at 60%/)
  // Words that name the reset leave no line for it
  assert.equal(windowReset(week("lasts"), now), undefined); assert.match(windowReset(week("short", { ends: s + 86400 }), now)!, /^Resets /)
  const five: LimitWindow = { pool: "Claude", used: 0.2, resets: s + 90 * 60 + 5, minutes: 300, state: "short", ends: s + 3600 }
  assert.match(windowReset(five, now)!, / · in 1 h 30 min$/); assert.equal(windowTitle(five), "5-hour limit"); assert.equal(windowTitle(week()), "This week")
  assert.equal(windowAt(five, now + 2 * 3600_000).state, "over"); assert.equal(known(windowAt(five, now + 2 * 3600_000)), undefined)
  assert.equal(windowAt(week("held", { ends: s + 60 }), now + 61_000).state, "paced", "a hold that has passed")
})

test("who comes first, and whether the limits last", () => {
  const all = agentsNow([agent("claude", "ready", week("lasts")), agent("codex", "ready", week("short", { ends: s + 60, pool: "Codex" })), agent("opencode", "signed_out"), agent("antigravity", "absent")])
  assert.deepEqual(all.here.map(a => a.engine), ["opencode", "codex", "claude"]); assert.equal(all.absent.length, 1); assert.equal(all.verdict.text, "Won't last until the reset: Codex")
  assert.equal(agentsNow([agent("claude", "ready", week("held", { ends: s + 60 }))]).verdict.text, "The limits will last")
  assert.equal(agentsNow([agent("claude", "unknown")]).known, false)
  assert.equal(mainWindow([week("lasts"), { pool: "Claude", used: 0, minutes: 300, state: "full" }])?.minutes, 300, "the one with trouble, not the longest")
})

test("the card over the list", () => {
  const rest = { agents: [{ id: "claude", state: "ready", plan: "max" }, { id: "codex", state: "signed_out" }], forecast: [week("lasts", { at: undefined }), week("short", { minutes: 300, used: 0.7, resets: s + 3600, ends: s + 1800 }), { odd: 1 }] }
  const all = agentsOf(rest, now), c = usageCard(all, now)
  assert.equal(all[0].plan, "Max"); assert.deepEqual(c.out, ["Codex"]); assert.equal(c.gauges.length, 1)
  assert.deepEqual(c.cells.map(x => x.title), ["5 hours", "Week"]); assert.equal(c.verdict.text, "Won't last: Claude")
  assert.deepEqual(usageCard(agentsOf({}, now), now).gauges, [])
})

test("the pace, the paths, the names", () => {
  assert.deepEqual([100, 0, 75].map(cap => ceilingOf({ cap })), [undefined, undefined, 75]); assert.deepEqual(capSteps(75).slice(0, 5), [100, 90, 80, 75, 70])
  assert.equal(paceSpan([week()]), "the week"); assert.equal(paceSpan([{ pool: "Claude", used: 0, minutes: 300 }]), undefined)
  assert.match(usagePath("model", 7, "pool", "Antigravity · gemini"), /by=model&days=7&offset=0&tz=.+&pool=Antigravity\+%C2%B7\+gemini$/)
  assert.equal(usageLabel("task", "@none", undefined, undefined), "Chats, not tasks"); assert.equal(usageLabel("pool", "Antigravity · others", undefined, undefined), "Antigravity · Claude / GPT")
  for (const r of [{ at: "usageOf", axis: "pool", name: "Antigravity · gemini", days: 30 }, { at: "usageOf", axis: "", name: "", days: 0 }, { at: "devices" }, { at: "settings" }, { at: "usage" }] as const) assert.deepEqual(routeOf(hrefOf(r)), r)
  assert.deepEqual(routeOf("#/usage/odd/x"), { at: "usage" })
})

test("models: labels, levels, and what's asked before another agent", () => {
  const all: ModelInfo[] = [{ value: "default", resolvedModel: "claude-opus-5-5", displayName: "Default", description: "Opus 5.5 · best" }, { value: "opus", resolvedModel: "claude-opus-5-5", displayName: "Opus 5.5", levels: [{ id: "low" }, { id: "high" }], level: "high" },
    { value: "cx:gpt-6", displayName: "GPT-6" }, { value: "ag:gemini-high", displayName: "Gemini", levels: [{ id: "low", model: "ag:gemini-low" }, { id: "high", model: "ag:gemini-high" }] }, { value: "old", displayName: "Old", overflow: true }]
  assert.deepEqual([modelLabel(all, ""), modelLabel(all, "opus"), modelLabel(all, "claude-sonnet-5-5"), modelLabel(all, "cx:gpt-9"), modelName(all, "gpt-6")], ["Opus 5.5", "Opus 5.5", "Sonnet 5.5", "gpt-9", "GPT-6"])
  assert.deepEqual(pickOf(all[3], "low"), { model: "ag:gemini-low", effort: "" }); assert.equal(effortOf(all[3], { model: "ag:gemini-low", effort: "" }), "low"); assert.deepEqual(pickOf(all[1], "max"), { model: "opus", effort: "" })
  assert.equal(offered(all, [], "claude")[0].models.length, 2); assert.deepEqual(offered(all, [agent("codex", "absent")], "codex"), [])
  const chat: any = { meta: { engine: "claude" }, state: { status: "idle" }, todos: { rows: [{ id: "a", running: true }, { id: "b", chosen: true }, { id: "c", done: 1 }] } }
  assert.deepEqual(switchAsks(chat, { model: "opus", effort: "low" }, {}), [])
  assert.equal(switchAsks(chat, { model: "cx:gpt-6", effort: "" }, { before: true }).length, 0); assert.equal(switchAsks(chat, { model: "ag:gemini-low", effort: "" }, { before: true }).length, 1)
  assert.equal(switchAsks(chat, { model: "cx:gpt-6", effort: "" }, {}).length, 3)
})
