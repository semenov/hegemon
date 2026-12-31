import assert from "node:assert/strict"
import { test } from "node:test"
import { kindOf, meansFiles, pictureName, placeOf } from "../src/model/kinds.ts"
import { seal, unseal } from "../src/net/files.ts"

const bytes = (s: string) => Uint8Array.from(s, c => c.charCodeAt(0)), utf = (s: string) => new TextEncoder().encode(s)

test("what's sealed opens with its key only, and only whole", () => {
  const plain = utf("Привет"), { key, sealed } = seal(plain)
  assert.equal(sealed.length, 12 + plain.length + 16)
  assert.deepEqual(unseal(sealed, key), plain)
  assert.throws(() => unseal(sealed, seal(plain).key))
  const bad = sealed.slice(); bad[14] ^= 1
  assert.throws(() => unseal(bad, key))
  assert.throws(() => unseal(sealed.subarray(0, sealed.length - 1), key))
  const none = seal(new Uint8Array())
  assert.equal(unseal(none.sealed, none.key).length, 0)
})

test("a file is what's in it, whatever its name says", () => {
  assert.deepEqual(kindOf("a.txt", bytes("\x89PNG\r\n")), { is: "picture", type: "image/png" })
  assert.deepEqual(kindOf("a.png", utf("<script>")), { is: "text", text: "<script>", cut: false })
  assert.deepEqual(kindOf("a.html", bytes("%PDF-1.7")), { is: "pdf" })
  assert.deepEqual(kindOf("a.svg", utf("<svg xmlns='x'/>")), { is: "picture", type: "image/svg+xml" })
  assert.deepEqual(kindOf("a.html", utf("<svg xmlns='x'/>")).is, "text")
  assert.equal(kindOf("a", bytes("PK\x03\x04\xff\xfe")).is, "other")
  assert.equal(kindOf("a", bytes("a\0b")).is, "other")
  assert.deepEqual(kindOf("a", new Uint8Array()), { is: "text", text: "", cut: false })
  // The place it's cut at falls inside a letter
  const long = kindOf("a", utf("a" + "я".repeat(1 << 20)))
  assert.ok(long.is === "text" && long.cut && !long.text.includes("\ufffd"))
})

test("a link's name and line", () => {
  assert.deepEqual(placeOf("notes/a.md:12"), { name: "a.md", line: 12 })
  assert.deepEqual(placeOf("/x/%D1%8F%20b.ts#L3-L9"), { name: "я b.ts", line: 3 })
  assert.deepEqual(placeOf("a.pdf"), { name: "a.pdf", line: undefined })
  assert.equal(placeOf("100%.txt").name, "100%.txt")
})

test("a picture is saved with the ending of what it is", () => {
  assert.equal(pictureName("shots/one.png", "image/png"), "one.png")
  assert.equal(pictureName("shots/one.png", "image/jpeg"), "one.jpg")
  assert.equal(pictureName("one.jpeg", "image/jpeg"), "one.jpeg")
  assert.equal(pictureName("", "image/jpeg"), "picture.jpg")
})

test("a table comes with its picture, and is pasted as words", () => {
  assert.ok(meansFiles(["image.png"], ""))
  assert.ok(meansFiles(["a.pdf", "b.pdf"], "a.pdf\nb.pdf"))
  assert.ok(meansFiles(["a.pdf"], "/Users/x/a.pdf"))
  assert.ok(!meansFiles(["image.png"], "1\t2\n3\t4"))
  assert.ok(!meansFiles([], "words"))
})
