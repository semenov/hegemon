import assert from "node:assert/strict"
import { readdirSync, readFileSync } from "node:fs"
import { test } from "node:test"
import { sizeWords } from "../src/model/kinds.ts"
import { speak } from "../src/model/language.ts"
import { clock } from "../src/model/times.ts"

// The app on the iPhone is the sample (docs/web-parity.md): its colors and words are in Swift, the page's are to be the same.

const read = (path: string) => readFileSync(new URL(path, import.meta.url), "utf8")
const under = (dir: string, end: RegExp): string[] => readdirSync(new URL(dir, import.meta.url), { recursive: true }).map(String).filter(f => end.test(f)).map(f => read(`${dir}/${f}`))

test("the page's colors are the app's", () => {
  const theme = read("../../ios/Lunokod/Views/Theme.swift"), css = read("../src/style.css")
  const names = { ground: "ground", surface: "surface", raised: "raised", accent: "accent", violet: "violet", attention: "attention", link: "link", code: "codeText", codebg: "codeBg", text: "text", muted: "muted", faint: "faint", green: "green", red: "red", yellow: "yellow", mine: "userBubble" }
  for (const [ours, theirs] of Object.entries(names)) {
    const app = new RegExp(`static let ${theirs} = Color\\(hex: 0x(\\w+)\\)`).exec(theme)?.[1], page = new RegExp(`--${ours}: #(\\w+)`).exec(css)?.[1]
    assert.ok(app && page, ours)
    assert.equal(page, app, `--${ours} in style.css isn't Theme.${theirs}`)
  }
})

test("what the app says too, the page says in the same words", () => {
  const words = (files: string[]) => {
    const all = new Map<string, Set<string>>(), one = String.raw`"((?:[^"\\]|\\.)*)"`
    for (const f of files) for (const [, en, ru] of f.matchAll(new RegExp(String.raw`\btr\(\s*${one}\s*,\s*${one}`, "g"))) {
      if (/\\u|\$\{|\\\(/.test(en + ru)) continue
      if (!all.has(en)) all.set(en, new Set())
      all.get(en)!.add(ru)
    }
    return all
  }
  const app = words(under("../../ios/Lunokod", /\.swift$/)), page = words(under("../src", /\.tsx?$/)), english = new Map<string, string>()
  for (const [en, all] of app) for (const ru of all) english.set(ru, en)
  const wrong: string[] = []
  for (const [en, all] of page) for (const ru of all) {
    if (app.has(en) ? !app.get(en)!.has(ru) : english.has(ru)) wrong.push(`${en} | ${ru}: in the app ${app.has(en) ? [...app.get(en)!].join(" / ") : english.get(ru)}`)
  }
  assert.deepEqual(wrong, [])
})

test("times and sizes are written as the app writes them", () => {
  const at = new Date(2026, 11, 3, 5, 15).getTime()
  speak("ru", { app: {}, server: {} } as any)
  assert.equal(clock(at), "05:15")
  assert.equal(sizeWords(48_000).replace(/\s/g, " "), "48 кБ")
  speak("en", { app: {}, server: {} } as any)
  assert.match(clock(at), /^5:15\sAM$/)
})
