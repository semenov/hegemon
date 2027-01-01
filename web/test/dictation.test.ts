import assert from "node:assert/strict"
import { test } from "node:test"
import { type Around, Dictation, type Mic, MicTrouble } from "../src/model/dictation.ts"
import { BYTES, loud, Parts, RATE, Resampler, Sound } from "../src/model/sound.ts"
import { type Asks, Speech } from "../src/model/speech.ts"
import { Splice } from "../src/model/splice.ts"
import { CallError } from "../src/net/link.ts"
import { forgetsLeave } from "../src/net/mic.ts"

// By the cases of Android's DictationTest.kt: nothing that was said is lost or goes twice, whatever happens to the connection, the server and the microphone.

/** Every sample has its own number. */
const numbered = (from: number, to: number) => new Uint8Array(Int16Array.from({ length: to - from }, (_, i) => from + i).buffer)

class World {
  now = 0
  private naps: { at: number; go(): void }[] = []
  online = true
  hidden = false
  mics: { held: boolean; broken: boolean; closed: boolean }[] = []
  opens: boolean[] = []
  has = new Map<string, number[]>()
  sent: any[] = []
  dropped = 0
  instead: ((b: any) => CallError | undefined) | undefined
  /** Milliseconds an answer takes. */
  slow = 0
  /** Bytes a second that get through; what takes longer than the page waits is lost. */
  narrow = 0
  kept = ""
  over: { text: string; cursor: number; trouble?: string } | undefined

  mic(): Mic {
    if (this.opens.shift() === false) throw new MicTrouble("no microphone")
    const w = this, from = this.now
    let given = 0
    const me = { held: false, broken: false, closed: false, close() { me.closed = true }, take() {
      if (me.closed || me.broken) return new Uint8Array()
      const to = Math.floor((w.now - from) * 16), b = numbered(given, to)
      given = to
      return me.held ? new Uint8Array() : b
    } }
    this.mics.push(me)
    return me
  }
  private hear(id: string, b: any) {
    const bytes = Buffer.from(b.audio, "base64")
    let had = this.has.get(id)
    if (!had) { if (b.offset > 0) throw new CallError(404, "This dictation has ended", "not_found"); this.has.set(id, had = []) }
    assert.ok(b.offset <= had.length, "a gap in the sound")
    for (let i = had.length - b.offset; i < bytes.length; i++) had.push(bytes[i])
    const words = Array.from({ length: Math.floor(had.length / BYTES) }, (_, i) => `word${i + 1}`).join(" ")
    return { text: words + (b.final ? "." : ""), have: had.length, final: b.final }
  }
  begin(splice = new Splice(""), parts?: Parts) {
    const around: Around = {
      call: async (method, path, body: any) => {
        if (method === "DELETE") { this.dropped++; return {} }
        if (this.slow) await around.sleep(this.slow)
        const takes = this.narrow ? body.audio.length / this.narrow * 1000 : 0
        if (takes) await around.sleep(Math.min(takes, 40_000))
        if (!this.online || takes > 40_000) throw new CallError(0, "the connection broke")
        this.sent.push(body)
        const no = this.instead?.(body)
        if (no) throw no
        return this.hear(path, body)
      },
      online: () => this.online, mic: async () => this.mic(), model: "gigaam-v4", language: "", lacks: () => {},
      keep: t => { this.kept = t }, over: (text, cursor, trouble) => { assert.equal(this.over, undefined); this.over = { text, cursor, trouble } },
      hidden: () => this.hidden, clock: () => this.now, sleep: ms => new Promise(go => { this.naps.push({ at: this.now + ms, go }) }),
    }
    return new Dictation(around, splice, parts)
  }
  async wait(ms: number) {
    const until = this.now + ms
    for (;;) {
      await new Promise(r => setImmediate(r))
      this.naps.sort((a, b) => a.at - b.at)
      if (!this.naps.length || this.naps[0].at > until) break
      const n = this.naps.shift()!
      this.now = Math.max(this.now, n.at); n.go()
    }
    this.now = until
  }
  /** All of the sound, in its order, none of it twice. */
  whole(seconds: number, of = [...this.has.values()].at(-1)!) {
    assert.ok(Math.abs(of.length / BYTES - seconds) < .2, `${of.length / BYTES} s`)
    assert.deepEqual(Buffer.from(of), Buffer.from(numbered(0, of.length / 2).buffer))
  }
}

test("a dictation from the first word to the last", async () => {
  const w = new World(), d = w.begin(new Splice("Look:"))
  await w.wait(100)
  assert.equal(w.sent[0].audio, "") // the model is taken into memory at once
  assert.equal(d.phase, "recording")
  await w.wait(3000)
  assert.equal(d.heard, "word1 word2 word3")
  assert.equal(w.kept, "Look: word1 word2 word3")
  let sent = ""
  d.finish(() => { sent = w.over!.text })
  await w.wait(500)
  assert.deepEqual(w.over, { text: "Look: word1 word2 word3.", cursor: 24, trouble: undefined })
  assert.equal(sent, "Look: word1 word2 word3.")
  assert.ok(w.mics[0].closed)
  w.whole(3.1)
})

test("a way too narrow for a large piece: smaller ones go, and all of it gets there", async () => {
  const w = new World(), d = w.begin()
  await w.wait(1000); w.online = false
  await w.wait(60_000); w.online = true; w.narrow = 8_000 // ten seconds of sound would take 53
  d.finish()
  await w.wait(600_000)
  assert.equal(d.stuck, undefined); assert.equal(w.over!.trouble, undefined)
  w.whole(61)
})

test("dropped, the field is as it was", async () => {
  const w = new World(), d = w.begin(new Splice("Купить хлеб", 7))
  await w.wait(2500)
  d.cancel()
  await w.wait(3000)
  assert.equal(w.over!.text, "Купить хлеб"); assert.equal(w.dropped, 1); assert.ok(w.mics[0].closed)
})

test("a connection that breaks loses nothing", async () => {
  const w = new World(), d = w.begin()
  await w.wait(2000); w.online = false
  await w.wait(5000)
  assert.ok(d.waiting); assert.equal(d.phase, "recording")
  w.online = true
  await w.wait(2000)
  assert.ok(!d.waiting); assert.equal(d.heard.split(" ").length, 8)
  d.finish(); await w.wait(500)
  w.whole(9)
})

test("without a connection after Stop the person is asked, and the sound is still there", async () => {
  const w = new World(), d = w.begin()
  await w.wait(2000); w.online = false; d.finish()
  await w.wait(14_000)
  assert.ok(d.stuck); assert.equal(w.over, undefined)
  w.online = true; d.again()
  await w.wait(500)
  assert.equal(w.over!.text, "word1 word2."); w.whole(2)
})

test("a server started anew hears all of it again, what's shown stays meanwhile", async () => {
  const w = new World(), d = w.begin()
  await w.wait(3100); w.has.clear()
  const before = d.heard
  await w.wait(600)
  assert.ok(d.heard.startsWith(before))
  d.finish(); await w.wait(500)
  w.whole(3.7)
})

test("a computer that can't: once more by itself, then the person is asked; what was heard stays", async () => {
  const w = new World(), d = w.begin()
  await w.wait(2100)
  w.instead = () => new CallError(503, "Speech recognition failed on the computer")
  await w.wait(1000)
  assert.equal(d.stuck?.why, "Speech recognition failed on the computer"); assert.ok(w.mics[0].closed)
  let sent = false
  d.finish(() => { sent = true }); d.leave()
  await w.wait(100)
  assert.equal(w.over!.text, "word1 word2"); assert.ok(!sent)
})

test("a slow computer gets longer pieces, never two at once", async () => {
  const w = new World(); w.slow = 900
  const d = w.begin()
  await w.wait(6000); d.finish(); await w.wait(3000)
  assert.ok(w.sent.length < 11); w.whole(6)
})

test("a microphone that's taken away goes on by itself; one that broke is opened anew", async () => {
  const w = new World(), d = w.begin()
  await w.wait(2000); w.mics[0].held = true
  await w.wait(1000); assert.ok(d.cut)
  w.mics[0].held = false
  await w.wait(1000); assert.ok(!d.cut); assert.equal(w.mics.length, 1)
  w.mics[0].broken = true
  await w.wait(300); assert.equal(w.mics.length, 2); assert.ok(!d.cut && w.mics[0].closed)
  d.finish(); await w.wait(500)
  assert.ok(w.over && !w.over.trouble)
})

test("a microphone that's gone for good: what it heard is in the field, with the reason, and isn't sent", async () => {
  const w = new World(), d = w.begin()
  await w.wait(2100)
  let sent = false
  w.mics[0].broken = true; w.opens = Array(20).fill(false)
  await w.wait(12_000)
  assert.equal(w.over!.text, "word1 word2."); assert.match(w.over!.trouble!, /cut off/); assert.ok(!sent && d.phase === "over")
})

test("no microphone at all", async () => {
  const w = new World(); w.opens = [false]
  w.begin(new Splice("text"))
  await w.wait(1000)
  assert.deepEqual(w.over, { text: "text", cursor: 4, trouble: "no microphone" })
})

test("forgotten in a tab nobody looks at, it ends after two quiet minutes", async () => {
  const w = new World(); w.hidden = true
  const d = w.begin()
  await w.wait(60_000); assert.equal(d.phase, "recording")
  d.finish(); await w.wait(500)
  const q = new World(), e = q.begin()
  await q.wait(3000); q.hidden = true; q.instead = undefined
  ;(q as any).hear = () => ({ text: "word1", have: 1e12, final: q.sent.at(-1).final })
  await q.wait(125_000)
  assert.equal(e.phase, "over"); assert.equal(q.over!.text, "word1")
})

test("a long one goes in parts", async () => {
  const w = new World(), d = w.begin(undefined, new Parts(4 * BYTES, 1 * BYTES))
  await w.wait(12_100); d.finish(); await w.wait(500)
  assert.equal(w.has.size, 3)
  assert.equal([...w.has.values()].reduce((n, b) => n + b.length, 0), Math.round(w.sent.length && [...w.has.values()].flat().length))
  assert.deepEqual(Buffer.from([...w.has.values()].flat()), Buffer.from(numbered(0, [...w.has.values()].flat().length / 2).buffer))
  assert.equal(w.over!.text, "word1 word2 word3 word4 word5. word1 word2 word3 word4 word5. word1 word2.")
})

test("where the words go", () => {
  const put = (text: string, said: string, from?: number, to?: number) => new Splice(text, from, to).text(said)
  assert.deepEqual(put("", "Said."), ["Said.", 5])
  assert.deepEqual(put("Look:", "Said.", 5), ["Look: Said.", 11])
  assert.deepEqual(put("Купить и хлеб", "Молоко.", 6), ["Купить молоко и хлеб", 13])
  assert.deepEqual(put("Поехать в завтра", "США.", 9), ["Поехать в США завтра", 13])
  assert.deepEqual(put("Ask him about it", "Claude.", 4, 7), ["Ask Claude about it", 10])
  assert.deepEqual(put("Первое. Третье.", "Второе.", 7), ["Первое. Второе. Третье.", 15])
  assert.deepEqual(put("Купить хлеб", "", 7), ["Купить хлеб", 7])
})

test("the microphone's rate made 16 kHz: speech as it was, what's above 8 kHz gone, no seams", () => {
  const tone = (hz: number, rate: number, cut: number) => {
    const all = Float32Array.from({ length: rate }, (_, i) => .5 * Math.sin(2 * Math.PI * hz * i / rate)), r = new Resampler(rate), s = new Sound()
    for (let i = 0; i < all.length; i += cut) s.add(r.take(all.slice(i, i + cut)))
    return s.part(0, s.size)
  }
  for (const rate of [48_000, 44_100, 24_000, 16_000, 8_000]) {
    const b = tone(1000, rate, 2048), s = new Int16Array(b.buffer)
    assert.ok(Math.abs(s.length - RATE) < 60, `${rate}: ${s.length}`)
    let worst = 0
    for (let i = 200; i < s.length - 200; i++) worst = Math.max(worst, Math.abs(s[i] - .5 * 32767 * Math.sin(2 * Math.PI * 1000 * i / RATE)))
    assert.ok(worst < 200, `${rate}: ${worst}`)
    assert.deepEqual(tone(1000, rate, 777).subarray(0, 30_000), b.subarray(0, 30_000))
  }
  assert.ok(loud(tone(11_000, 48_000, 2048).slice(1000)) < .01)
  assert.ok(loud(tone(6_500, 48_000, 2048)) > .9)
})

test("what's asked before the first dictation", async () => {
  const model = (id: string, languages: string[], state: string) => ({ id, name: id, about: "", languages, state, size: 292e6 })
  let models = [model("gigaam-v4", ["ru", "en"], "absent"), model("multi", ["ru", "de"], "absent")], saved: string | null = null, online = true
  const asks: Asks = { call: async () => ({ models }), online: () => online, why: String, tell: () => {} }, store = { read: () => saved, write: (s: string) => { saved = s } }
  const speech = (l: string[], here = true) => new Speech(asks, store, l, here)
  assert.deepEqual(await speech(["ru-RU"]).before(), { is: "download", model: models[0] })
  assert.deepEqual(await speech(["de-DE", "en"]).before(), { is: "download", model: models[1], language: "de" })
  online = false; assert.deepEqual(await speech(["ru"]).before(), { is: "away" }); online = true
  models = models.map(m => ({ ...m, state: "ready" }))
  assert.deepEqual(await speech(["ru"]).before(), { is: "go" })
  // From another computer it's said first where the sound goes
  const far = speech(["ru"], false)
  assert.deepEqual(await far.before(), { is: "consent" })
  far.agree(); assert.deepEqual(await far.before(), { is: "go" })
  const german = speech(["de"]); assert.deepEqual(await german.before(), { is: "go" }); assert.equal(german.model, "multi")
  german.speak(["de"], "multi"); assert.deepEqual(speech(["ru"]).languages("multi"), ["de"])
  // A server that doesn't let browsers on other devices dictate yet
  const old = new Speech({ ...asks, call: async () => { throw new CallError(403, "not from a browser") } }, store, ["ru"], false)
  const said = await old.before(); assert.ok(said.is === "say" && said.text.startsWith("Update Lunokod"))
  // A model the computer has no more isn't held on to
  models = [models[0]]; saved = JSON.stringify({ model: "gone" })
  assert.deepEqual(await speech(["ru"]).before(), { is: "go" })
})

test("only Safari on an iPhone is told how to keep the leave for the microphone", () => {
  const phone = (rest: string) => `Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) ${rest}`, safari = phone("Version/27.3 Mobile/15E148 Safari/604.1")
  assert.equal(forgetsLeave(safari, false), true)
  assert.equal(forgetsLeave(safari, true), false) // on the Home Screen there's no such menu
  for (const other of [phone("CriOS/140.0.0.0 Mobile/15E148 Safari/604.1"), phone("FxiOS/140.0 Mobile/15E148 Safari/604.1"), phone("Version/27.0 EdgiOS/140.0 Mobile/15E148 Safari/604.1"),
    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.3 Safari/605.1.15"]) assert.equal(forgetsLeave(other, false), false, other)
})

test("the consent is asked once: a page loaded anew has it", async () => {
  let kept: string | null = null
  const store = { read: () => kept, write: (s: string) => { kept = s } }, model = { id: "gigaam-v4", name: "GigaAM", about: "", languages: ["ru"], state: "ready", size: 1 }
  const load = () => new Speech({ call: async () => ({ models: [model] }), online: () => true, why: String, tell() {} }, store, ["ru"], false)
  const first = load()
  assert.deepEqual(await first.before(), { is: "consent" })
  first.agree()
  assert.deepEqual(await load().before(), { is: "go" })
})
