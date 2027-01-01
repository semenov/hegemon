import assert from "node:assert/strict"
import { test } from "node:test"
import { agentsOf, chatPart, partTag } from "../src/model/agents.ts"
import { commandsFor, litOf, moved } from "../src/model/commands.ts"
import { speak } from "../src/model/language.ts"
import { shortModel } from "../src/model/models.ts"
import { contextWords, costNote, costOf, headColor, headSize, tokenWords } from "../src/model/session.ts"

const meta = (m: object) => ({ id: "c", project: "p", title: "p", ...m })

test("how big a conversation is and what it has cost", () => {
  speak("en", { app: {}, server: {} } as any)
  assert.equal(headSize(meta({})), undefined)
  assert.equal(headSize(meta({ context_tokens: 63_600 })), "64k")
  assert.deepEqual([850, 64_000, 1_000_000, 1_500_000].map(tokenWords), ["850", "64k", "1M", "1.5M"])
  const c = contextWords(meta({ context_tokens: 64_000, context_window: 200_000 }))
  assert.equal(c.value, "64k of 200k"); assert.equal(c.part, 0.32); assert.deepEqual(c.marks, [0.5]); assert.equal(c.color, "var(--green)")
  assert.equal(headColor(64_000), "var(--accent)"); assert.equal(headColor(250_000), "var(--yellow)"); assert.equal(headColor(500_000), "var(--red)")
  assert.equal(contextWords(meta({ engine: "codex" })).note, "Known after Codex's next answer")
  assert.equal(costOf(meta({ session_cost: 0.33 })), "≈ $0.33"); assert.equal(costOf(meta({ session_cost: 0.33, engine: "codex" })), "")
  const now = new Date(2027, 0, 1, 12).getTime(), at = (d: Date) => d.getTime() / 1000
  assert.equal(costNote(meta({ session_cost: 1, session_turns: 1, session_since: at(new Date(2027, 0, 1, 4, 48)) }), now).replace(/\u202f/g, " "), "1 answer · since 4:48 AM · at API prices, your plan covers it")
  assert.match(costNote(meta({ session_turns: 3, session_since: at(new Date(2026, 11, 31, 4, 48)) }), now), /^3 answers · since yesterday, 4:48\sAM · your plan covers it$/)
})

test("the commands after a slash", () => {
  const all = ["review", "compact", "code-review", "cost"].map(name => ({ name })), names = (t: string) => commandsFor(all, t).map(c => c.name)
  assert.deepEqual(names("/"), ["code-review", "compact", "cost", "review"])
  assert.deepEqual(names("/rev"), ["review", "code-review"])
  assert.deepEqual(names("/compact now"), []); assert.deepEqual(names("say /co"), []); assert.deepEqual(names(""), [])
  const some = commandsFor(all, "/co")
  assert.equal(litOf(some, "gone"), 0); assert.equal(moved(some, undefined, -1), "cost"); assert.equal(moved(some, "cost", 1), "code-review")
})

test("a model in one word", () => {
  assert.deepEqual(["DeepSeek V4.1 Flash", "GPT-6.2 Astra", "Opus 5.6", "Gemini Neon (High)", "По умолчанию", "Kimi"].map(shortModel), ["Flash", "Astra", "Opus", "Neon", "По умолчанию", "Kimi"])
})

test("the ring in a chat's head goes by its model's limit", () => {
  const w = (pool: string, used: number, more = {}) => ({ pool, used, minutes: 300, ...more })
  const agents = agentsOf({ forecast: [w("Claude", 0.12), w("Claude", 0.9, { minutes: 10080 }), w("Codex", 1), w("Antigravity · gemini", 0.3), w("Antigravity · others", 0.4)] }, Date.now())
  assert.equal(chatPart(agents, "claude", "").of?.used, 0.12)
  assert.equal(chatPart(agents, "antigravity", "ag:gemini-3").of?.used, 0.3); assert.equal(chatPart(agents, "antigravity", "ag:claude").of?.used, 0.4)
  assert.equal(chatPart(agents, "opencode", "go:x").of, undefined)
  // A longer one that's used up stops the agent as well
  const full = agentsOf({ forecast: [w("Claude", 0.12), w("Claude", 1, { minutes: 10080 })] }, Date.now())
  assert.equal(chatPart(full, "claude", "").of?.minutes, 10080)
  // Claude's Ultra has no 5 hours: the week alone, and the ring names it
  const week = chatPart(agentsOf({ forecast: [w("Claude", 0.305, { minutes: 10080 })] }, Date.now()), "claude", "")
  assert.equal(week.of?.used, 0.305); assert.equal(partTag(week), "wk"); assert.equal(partTag(chatPart(agents, "claude", "")), "")
})
