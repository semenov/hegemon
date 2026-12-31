import assert from "node:assert/strict"
import { test } from "node:test"
import { hrefOf, type Route, routeOf } from "../src/app.ts"
import { Drafts } from "../src/model/drafts.ts"
import { type Entry, findIn } from "../src/model/lists.ts"
import { codeIn, codeQuote, joinQuotes, quoteOf, splitQuotes } from "../src/model/quote.ts"
import { placesOf, Searching, wordsOf } from "../src/model/search.ts"

test("quotes go before the words as Markdown and come back the same", () => {
  const code = codeQuote("a ``` b\n\nc", "swift")
  for (const [quotes, words] of [[["one"], "yes"], [["one\n\ntwo", "three"], "no\n\nreally"], [[code], "why?"], [["one"], ""]] as [string[], string][])
    assert.deepEqual(splitQuotes(joinQuotes(quotes, words)), { quotes, words })
  // What wasn't made so stays as typed
  for (const s of ["plain", ">tight\n\nwords", "> one\nwords", "words\n\n> one", ""]) assert.deepEqual(splitQuotes(s), { quotes: [], words: s })
  assert.deepEqual(codeIn(code), { place: undefined, text: "a ``` b\n\nc" })
  assert.deepEqual(codeIn("`a.go:3`\n```go\nx\n```"), { place: "a.go:3", text: "x" })
  assert.equal(codeIn("just words"), undefined)
  assert.equal(quoteOf(" \n "), undefined)
})

test("a draft takes quotes, and a message that comes back stands before what's written", () => {
  const d = new Drafts()
  d.put("c", { quotes: [], words: "now" }); d.quote("c", "q2"); d.putBack("c", joinQuotes(["q1"], "before"))
  assert.deepEqual(d.of("c"), { quotes: ["q1", "q2"], words: "before\n\nnow" })
  assert.equal(d.wanted, "c")
  assert.deepEqual(d.of("other"), { quotes: [], words: "" })
})

test("the words found are marked where they stand", () => {
  const cut = (q: string, s: string) => placesOf(wordsOf(q), s).map(([a, b]) => s.slice(a, b))
  assert.deepEqual(cut("зеленый", "Зелёный буй, зелёного нет"), ["Зелёный"])
  assert.deepEqual(cut("red  buoy", "A red buoy, a red one"), ["red buoy"])
  assert.deepEqual(cut("buoy red", "A red buoy"), ["red", "buoy"])
  assert.deepEqual(cut("x", "İx"), ["x"])
  assert.deepEqual(cut("", "a"), [])
})

test("only the last thing asked is shown, and more of it once", async () => {
  const asked: string[] = [], s = new Searching(async (q, before) => { asked.push(q + "|" + before); return before ? { found: [{ id: "a" }, { id: "b" }], next: "" } : { found: [{ id: "a" }], next: "n" } }, String)
  await Promise.all([s.find("o"), s.find("on"), s.find("one ")])
  assert.deepEqual(asked, ["one|"])
  await Promise.all([s.more(), s.more()])
  assert.deepEqual([asked, s.found!.map(f => f.id), s.next, s.busy], [["one|", "one|n"], ["a", "b"], "", false])
  await s.find("")
  assert.equal(s.found, undefined)
})

test("projects: by the name first, then what's told of them", () => {
  const e = (name: string, description = "", archived = false, active = 0) => ({ id: name, name, project: { description }, archived, active }) as unknown as Entry
  const all = [e("notes", "the shop's papers"), e("my-shop"), e("shop", "", true), e("workshop"), e("shopping"), e("garden")]
  assert.deepEqual(findIn(all, " Shop ").map(e => e.name), ["shopping", "shop", "my-shop", "workshop", "notes"])
})

test("a search has an address", () => {
  for (const r of [{ at: "search", chat: "c", q: "a/b ?" }, { at: "search", chat: "c", q: "" }, { at: "found", chat: "c", q: "50% #x", item: "u-1/2" }] as Route[]) assert.deepEqual(routeOf(hrefOf(r)), r)
})
