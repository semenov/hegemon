import assert from "node:assert/strict"
import { test } from "node:test"
import { hrefOf, routeOf } from "../src/app.ts"
import { type FileEntry, GitStates, near, seenOf, treeRows } from "../src/model/files.ts"
import { linesQuote } from "../src/model/quote.ts"
import { diffOf, linesOf, movedTo, pairsOf, sheetOf } from "../src/model/sheet.ts"
import { lang, langOf, spans } from "../src/model/syntax.ts"
import { canUndo, undoFollow, undoOf, undoReason, undoWaits } from "../src/model/undo.ts"

const f = (name: string): FileEntry => ({ name, size: 1 }), d = (name: string): FileEntry => ({ name, dir: true })

test("the tree has what git says, and gone files where they were", () => {
  const git = new GitStates([{ path: "", branch: "main", files: [{ path: "src/a.kt", state: "changed" }, { path: "src/old/b.kt", state: "deleted" }, { path: "c.md", state: "added" }] }])
  const rows = treeRows(new Map([["", [d("src"), f("c.md")]], ["src", [d("lib"), f("a.kt")]]]), new Map([["", 3]]), new Set(["src", "src/old", "src/lib"]), git)
  assert.equal(rows.map(r => r.path).join(), "src,src/lib,src/old,src/old/b.kt,src/a.kt,c.md,/*")
  assert.equal(rows[0].inside, 2); assert.ok(rows[1].loading)
  assert.equal(rows[2].state, "deleted"); assert.ok(!rows[2].loading); assert.equal(rows[3].state, "deleted")
  assert.equal(rows[5].state, "added"); assert.equal(rows[6].more, 3)
  assert.deepEqual(seenOf(new Set(["a/b", "a", "x/y"])), ["", "a", "a/b"])
})

test("a file's lines, their marks, and the place that's read", () => {
  const s = sheetOf("a\n\tb\n\nx\r\n", undefined, [{ from: 2, lines: 1, state: "changed" }, { from: 0, state: "deleted" }])
  assert.deepEqual(s.map(l => l.text), ["a", "\tb", "", "x"])
  assert.equal(s[1].state, "changed"); assert.ok(s[0].cutAbove); assert.equal(s[1].hang, 8)
  const a = ["1", "2", "3", "4", "5"], b = ["1", "new", "2", "3", "4", "5"]
  assert.equal(movedTo(0, a, b), 0); assert.equal(movedTo(3, a, b), 4)
})

test("a change: numbers, two columns, each side in its own colors", () => {
  const raw = "@@ -1,2 +1,2 @@\n one\n-/* two\n+two = 2\n@@ -20,1 +20,2 @@ func b()\n val x = 1\n+val y = \"s\"\n\\ No newline at end of file\n=\n@@ -40 +41 @@\n-z\n"
  const s = diffOf(raw, langOf("a.kt"), "Later"), kinds = (i: number) => s[i].bits.map(b => b[1])
  assert.deepEqual(s.map(l => l.text), ["one", "/* two", "two = 2", "func b()", "val x = 1", "val y = \"s\"", "Later", "", "z"])
  assert.deepEqual(s.map(l => l.number), [1, 2, 2, undefined, 20, 21, undefined, undefined, 40])
  assert.deepEqual(s.map(l => l.diff), ["same", "removed", "added", "gap", "same", "added", "note", "gap", "removed"])
  assert.deepEqual(kinds(1), ["comment"]); assert.ok(!kinds(2).includes("comment")); assert.ok(kinds(4).includes("keyword")); assert.ok(kinds(5).includes("text"))
  const p = pairsOf(s).map(x => "all" in x ? x.all.text : [x.old?.text, x.now?.text])
  assert.deepEqual(p, [["one", "one"], ["/* two", "two = 2"], "func b()", ["val x = 1", "val x = 1"], [undefined, "val y = \"s\""], "Later", "", ["z", undefined]])
})

test("colors: a text stays as it is in every language, and a stray quote doesn't color the rest", () => {
  const texts = ["let s = \"a \\(b(\"c\")) d\" // x\nfunc f() {}", "cat <<EOF\n$HOME 'x\nEOF\necho \"$A b\"", "# T\n- `a` [b](c) **d**\n```\nx\n```", "<p class=\"a\">it's</p><script>let a = 'b'</script>", "[a]\nk = \"v\" # c\n", "{\"a\": [1, true]}", "'", "@", "\\", "$", "<<"]
  for (const l of ["swift", "go", "py", "ts", "c", "sh", "json", "yaml", "html", "css", "sql", "md", "diff", "lua", "make"]) for (const t of texts) {
    let at = 0
    for (const s of spans(t, lang(l)!)) { assert.ok(s.from >= at && s.to > s.from && s.to <= t.length, l + ": " + t); at = s.to }
    assert.equal(sheetOf(t, lang(l)).map(r => r.bits.map(b => b[0]).join("")).join("\n"), t.replace(/\n$/, ""))
  }
  const kind = (t: string, l: string, w: string) => spans(t, lang(l)!).find(s => t.slice(s.from, s.to) === w)?.kind
  assert.equal(kind(texts[0], "swift", "func"), "keyword"); assert.equal(kind(texts[0], "swift", "// x"), "comment"); assert.equal(kind(texts[1], "sh", "echo"), "function")
  assert.equal(kind(texts[3], "html", "let"), "keyword"); assert.equal(kind(texts[5], "json", "\"a\""), "property")
  assert.equal(lang("nothing"), undefined); assert.equal(langOf("a/constructor"), undefined); assert.ok(langOf("Makefile"))
})

test("addresses and paths", () => {
  for (const r of [{ at: "files", project: "a b", path: "x/ы?#.ts", was: true }, { at: "files", project: "p", path: "changed", was: false }, { at: "files", project: "p", only: true }, { at: "changes", chat: "c", task: "t", n: 3 }] as const)
    assert.deepEqual({ ...routeOf(hrefOf(r)) }, { ...r })
  assert.equal(near("notes/a.md", "./img/a%20b.png#x"), "notes/img/a b.png"); assert.equal(near("notes/a.md", "../x.md"), "x.md"); assert.equal(near("notes/a.md", "/top.md"), "top.md")
  assert.equal(near("notes/a.md", "b.go:12"), "notes/b.go"); assert.equal(near("a.md", "src/b.go:12-20"), "src/b.go")
  assert.equal(near("notes/a.md", "#x"), "")
})

test("lines of a file to write about", () => {
  const s = sheetOf("a\n\n`b`\nc", undefined)
  assert.equal(linesQuote("src/A.KT", s.slice(0, 3)), "`src/A.KT:1-3`\n```kt\na\n\n`b`\n```")
  assert.equal(linesQuote("Makefile", s.slice(3)), "`Makefile:4`\n```\nc\n```")
  assert.equal(linesQuote("a.kt", s.slice(1, 2)), undefined); assert.equal(linesQuote("a.kt", []), undefined)
  const long = linesQuote("a.txt", sheetOf(Array(300).fill("x").join("\n"), undefined))!.split("\n")
  assert.equal(long[0], "`a.txt:1-300`"); assert.equal(long.length, 200 + 4); assert.equal(long.at(-2), "…")
  assert.equal(linesQuote("a.txt", sheetOf("x".repeat(9000), undefined))!.split("\n")[2].length, 8000)
})

test("lines of a change to write about, in one column and in two", () => {
  const s = diffOf("@@ -5,2 +5,2 @@ f\n one\n-old\n+new\n@@ -20 +20 @@ g\n two\n@@ -40 +39,0 @@\n-z\n", undefined, "Later"), p = pairsOf(s)
  assert.equal(linesQuote("a.kt", s), "`a.kt:5-20`\n```diff\n one\n-old\n+new\n@@\n two\n@@\n-z\n```")
  // What only stayed is code as it is
  assert.equal(linesQuote("a.kt", s.slice(0, 2)), "`a.kt:5`\n```kt\none\n```")
  assert.equal(linesQuote("a.kt", s.slice(2, 3)), "`a.kt:6` (taken out, by the old numbers)\n```diff\n-old\n```")
  assert.equal(linesQuote("a.kt", s.slice(0, 1)), undefined)
  assert.deepEqual(linesOf(p, 1, 4, "old").map(l => l.text), ["one", "old", "g", "two"]); assert.deepEqual(linesOf(p, 1, 2, "now").map(l => l.text), ["one", "new"])
  assert.deepEqual(linesOf(p, 1, 2).map(l => l.text), ["one", "old", "new"]); assert.equal(linesOf(p, 4, 4, "old")[0].number, 20)
  assert.deepEqual(linesOf(s, 1, 2).map(l => l.text), ["one", "old"])
})

test("undoing: which tasks, and why not", () => {
  const t = { id: "1", stage: "done", work: { parts: [{ commits: [] }] } }
  assert.ok(canUndo(t)); assert.ok(!canUndo({ ...t, stage: "running" })); assert.ok(!canUndo({ ...t, work: { parts: [{ repo: "a" }, { branch: "b" }] } })); assert.ok(!canUndo({ id: "1", stage: "done" }))
  assert.ok(!canUndo({ ...t, undoing: { at: 1 } })); assert.ok(undoWaits({ ...t, undoing: { at: 1 } }))
  for (const undoing of [{ why: "changed" }, { agent: true }]) { assert.ok(canUndo({ ...t, undoing })); assert.ok(!undoWaits({ ...t, undoing })) }
  const v = undoOf({ why: "", files: 2, next: [1, 2, 3, 4].map(i => ({ key: "a-" + i, name: "N" + i })), clash: null })
  assert.equal(v.why, undefined); assert.deepEqual(v.clash, []); assert.equal(v.back, false)
  assert.equal(undoFollow(v), "Other tasks go on from this one and may need its changes: a-1, “N1”, a-2, “N2”, a-3, “N3” and 1 more.")
  assert.match(undoReason("nothing", true), /bring back/); assert.match(undoReason("gone", false), /Not all of its commits/); assert.match(undoReason("many", false), /Nothing was touched/)
})
