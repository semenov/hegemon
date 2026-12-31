import assert from "node:assert/strict"
import { test } from "node:test"
import { hrefOf, routeOf } from "../src/app.ts"
import { type FileEntry, GitStates, near, seenOf, treeRows } from "../src/model/files.ts"
import { diffOf, movedTo, pairsOf, sheetOf } from "../src/model/sheet.ts"
import { lang, langOf, spans } from "../src/model/syntax.ts"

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
  assert.equal(near("notes/a.md", "#x"), "")
})
