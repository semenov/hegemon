import { base64 } from "../net/key.ts"
import { CallError } from "../net/link.ts"
import { said, tr } from "./language.ts"
import { BYTES, loud, Parts, Sound } from "./sound.ts"
import { Splice } from "./splice.ts"
import { Watched } from "./watched.ts"

/** Where the sound comes from (net/mic.ts); the tests give another. */
export interface Mic {
  /** What was heard since the last call. */
  take(): Uint8Array
  /** Somebody else has it, or it's switched off: ours is open and mute. */
  readonly held: boolean
  /** It gives nothing any more. */
  readonly broken: boolean
  close(): void
}
/** `text`: for the person. */
export class MicTrouble extends Error { }

/** What a dictation has around it. */
export type Around = {
  /** An answer, or a CallError. */
  call(method: string, path: string, body?: object): Promise<any>
  online(): boolean
  mic(): Promise<Mic>
  model: string
  language: string
  /** The computer hasn't got the model after all. */
  lacks(): void
  /** All of the field's text, whenever more is heard. */
  keep(text: string): void
  /** It's over: the field's text, where the cursor goes, and what went wrong. */
  over(text: string, cursor: number, trouble?: string): void
  hidden(): boolean
  clock(): number
  sleep(ms: number): Promise<void>
}

const TICK = 50
/** What goes at least, 0.15 s of it, and at most. */
const STEP = 4_800, BITE = 10 * BYTES
/** A piece that gets there sooner may be followed by a larger one. */
const BRISK = 8_000
/** How long somebody else may have the microphone, and how long it's tried when nobody has it. */
const PATIENCE = 120_000, EFFORT = 10_000
/** In a tab nobody looks at, with nothing said for so long, it's been forgotten. */
const FORGOTTEN = 120_000
/** How much sound that isn't text yet is held. */
const MOST = 2 * 3600 * BYTES
const GONE = Symbol()

/**
 * One dictation (Dictation.kt, Dictation.swift): the microphone's sound goes piece by piece to the person's own computer, and each answer has the text so far. The sound
 * stays here until its final text, so a lost connection or a server started anew loses nothing; it's in memory only.
 */
export class Dictation extends Watched {
  phase: "starting" | "recording" | "finishing" | "over" = "starting"
  /** How loud it is now, 0 to 1; changes without a word. */
  level = 0
  heard = ""
  /** What's in the way of the sound; it goes on by itself. */
  cut = false
  /** The computer doesn't answer just now; what's said is kept here and goes there later. */
  waiting = false
  /** The model is being taken into memory there. */
  preparing = false
  /** It couldn't be recognized; all of the sound is still here (`again`, `leave`). */
  stuck: { why: string } | undefined
  readonly splice: Splice
  startedAt: number
  private readonly around: Around
  private readonly tappedAt: number
  private mic: Mic | undefined
  private sound = new Sound()
  private readonly parts: Parts
  private session = crypto.randomUUID()
  private allIn = false
  private answered = false
  private broken: string | undefined
  private word: ((again: boolean) => void) | undefined
  private then: (() => void) | undefined
  private newAt: number

  constructor(around: Around, splice: Splice, parts = new Parts()) {
    super()
    this.around = around; this.splice = splice; this.parts = parts
    this.startedAt = this.tappedAt = this.newAt = around.clock()
    const run = (p: Promise<void>) => p.catch(e => { if (e !== GONE) this.fail(e instanceof MicTrouble ? e.message : String(e)) })
    run(this.talk()) // at once, with nothing yet: the model is taken into memory meanwhile
    run(this.record())
    run(this.live(around.sleep(400)).then(() => { this.preparing = !this.answered; this.changed() }))
  }
  /** It has just begun: a second quick press is meant for no button that has come under it. */
  get fresh() { return this.around.clock() - this.tappedAt < 700 }
  get seconds() { return Math.max(0, Math.floor((this.around.clock() - this.startedAt) / 1000)) }

  /** Stops the microphone and waits for the final text; `then` comes after it, if all went well. */
  finish(then?: () => void) {
    if (then) this.then = then
    if (this.phase === "starting") return this.cancel()
    if (this.phase !== "recording") return
    this.phase = "finishing"; this.cut = false; this.level = 0
    this.closeMic(); this.allIn = true
    this.changed()
  }
  /** Drops what was said. */
  cancel() { if (this.phase !== "over") { this.drop(); this.end("") } }
  again() { this.word?.(true) }
  leave() { this.then = undefined; this.word?.(false) }

  private drop() { this.around.call("DELETE", "/api/hearing/" + this.session).catch(() => {}) }
  private closeMic() { const m = this.mic; this.mic = undefined; if (m) { this.sound.add(m.take()); m.close() } }
  private end(heard: string, trouble?: string) {
    const then = trouble ? undefined : this.then
    this.closeMic()
    this.phase = "over"; this.sound = new Sound(); this.stuck = undefined; this.level = 0
    const [text, cursor] = this.splice.text(heard)
    this.around.over(text, cursor, trouble && heard ? trouble + " " + tr("What you said before that is in the text field.", "Сказанное до этого осталось в поле ввода.") : trouble)
    this.changed()
    then?.()
  }
  private fail(why: string) { if (this.phase !== "over") { this.drop(); this.end(this.heard, why) } }
  /** What was waited for is of no use once it's over. */
  private async live<T>(p: Promise<T>): Promise<T> {
    try { return await p } finally { if (this.phase === "over") throw GONE }
  }
  private nap(ms: number) { return this.live(this.around.sleep(ms)) }

  private async record() {
    const m = await this.around.mic()
    if (this.phase !== "starting") return m.close() // it was cancelled while the browser asked
    this.mic = m; this.phase = "recording"; this.startedAt = this.newAt = this.around.clock()
    this.changed()
    let since: number | undefined, tried = 0
    const now = () => this.phase === "recording"
    while (now()) {
      await this.nap(TICK)
      if (!now()) return
      const m = this.mic!, t = this.around.clock(), came = m.take()
      if (!m.held && !m.broken && (since === undefined || came.length)) {
        if (since !== undefined) { this.sound.add(new Uint8Array(BYTES / 2)); since = undefined; if (this.cut) { this.cut = false; this.changed() } } // half a second: a word broken off and the next one don't become one
        this.sound.add(came); this.level = this.level * 0.6 + loud(came) * 0.4
        if (this.sound.size >= MOST) return this.broke(tr("Recording stopped: the page can't hold more sound until what you said has become text.", "Запись остановлена: пока сказанное не стало текстом, больше звука страница не удержит."))
        if (!this.around.hidden() || this.waiting) this.newAt = t; else if (t - this.newAt > FORGOTTEN) return this.finish()
        continue
      }
      this.sound.add(came)
      if (since === undefined) { since = t; tried = 0 }
      this.level = 0
      const told = m.held || tried > 0 // one that's back at once is told to nobody
      if (told !== this.cut) { this.cut = told; this.changed() }
      if (t - since > (m.held ? PATIENCE : EFFORT)) return this.broke(tr("The recording was cut off by a call or another app and couldn't go on.", "Запись прервал звонок или другое приложение, и продолжить её не удалось."))
      if (m.broken && (!tried || t - tried >= 1_000)) {
        tried = t; m.close()
        const next = await this.around.mic().catch(() => undefined)
        if (now()) { if (next) this.mic = next } else next?.close()
      }
    }
  }
  /** It's gone for good: what it heard until then is still recognized to the end, and the reason is said with the text. */
  private broke(why: string) { this.then = undefined; this.broken = why; this.finish() }

  /** What's understood so far. Heard again from the start, it's shorter than what's shown until it has caught up. */
  private shows(part: string) {
    const text = this.parts.with(part)
    this.answered = true
    const was = this.preparing; this.preparing = false
    if (text.length >= this.heard.length && text !== this.heard) { this.heard = text; this.newAt = this.around.clock(); this.around.keep(this.splice.text(text)[0]) } else if (!was) return
    this.changed()
  }
  private get done() { return this.phase === "finishing" && this.allIn }
  private waits(is: boolean) { if (is !== this.waiting) { this.waiting = is; this.changed() } }

  /** One request at a time, each with all that was said since the last: on a slow connection they're fewer and longer. What's there is what the answer says. */
  private async talk() {
    const { around } = this
    let handed = 0, failures = 0, bite = BITE, lost: number | undefined, warm = true
    for (;;) {
      while (!warm && !this.done && this.sound.size - handed < STEP) await this.nap(TICK)
      warm = false
      this.parts.look(this.sound, handed)
      const cut = this.parts.cut, all = cut ?? this.sound.size, to = Math.min(all, handed + bite), final = (cut !== undefined || this.done) && to === all
      let why: string
      const asked = around.clock()
      try {
        if (!around.online()) throw new CallError(0, "offline")
        const r = await this.live(around.call("POST", "/api/hearing/" + this.session, { model: around.model, language: around.language, offset: handed, audio: base64(this.sound.part(handed, to)), final }))
        lost = undefined; if (around.clock() - asked < BRISK) bite = Math.min(BITE, bite * 2); this.waits(false)
        const text = String(r?.text ?? ""), have = Number(r?.have ?? 0)
        if (r?.final) {
          if (cut === undefined) return this.end(this.parts.with(text), this.broken)
          this.shows(text); this.parts.next(text, this.sound); this.session = crypto.randomUUID(); handed = 0; failures = 0
          continue
        }
        failures = have > handed || to === handed ? 0 : failures + 1
        handed = Math.min(have, this.sound.size)
        this.shows(text)
        if (failures <= 3) continue
        why = ""
      } catch (e) {
        if (!(e instanceof CallError)) throw e
        if (e.lost) {
          lost ??= around.clock(); this.waits(true)
          bite = Math.max(STEP, bite >> 2 << 1) // on a slow way so much may never get there in time; whole samples
          if (!(this.phase === "finishing" && around.clock() - lost > 12_000)) { await this.nap(1_000); continue }
          why = tr("No connection", "Нет связи")
        } else {
          failures++; lost = undefined; this.waits(false)
          if (e.code === "no_model") around.lacks()
          else {
            if (e.status === 404) handed = 0 // the server was started anew
            if (failures < (e.status === 404 ? 3 : 2)) { await this.nap(200); continue }
          }
          why = said(e.message)
        }
      }
      lost = undefined; failures = 0; this.waiting = false
      if (this.phase === "recording") this.finish()
      this.stuck = { why }; this.changed()
      const again = await this.live(new Promise<boolean>(r => { this.word = r }))
      this.word = undefined; this.stuck = undefined; this.changed()
      if (!again) return this.end(this.heard, this.broken)
    }
  }
}
