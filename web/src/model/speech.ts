import { own, said, tongue, tr } from "./language.ts"
import { Watched } from "./watched.ts"

/** A speech model of the computer's (docs/protocol.md, Dictation on the computer). The list is its own: a new model needs nothing new here. */
export type SpeechModel = { id: string; name: string; about: string; about_ru?: string; languages: string[]; several?: boolean; state: "absent" | "loading" | "preparing" | "ready" | "failed" | "cannot"; size: number; done?: number; why?: string }

export const goodFor = (m: SpeechModel) => own(m.about, m.about_ru)
export const going = (m?: SpeechModel) => m?.state === "loading" || m?.state === "preparing"
export const progress = (m?: SpeechModel) => !m ? 0 : m.state === "preparing" || m.state === "ready" ? 1 : m.size > 0 ? Math.min(1, (m.done ?? 0) / m.size) : 0
export const megabytes = (n: number) => Math.floor(n / 1e6)
/** By its name in the interface's language. `alone`: with a capital, in a list of its own. */
export function languageName(code: string, alone = true): string {
  let name = code
  try { name = new Intl.DisplayNames([tongue], { type: "language" }).of(code) ?? code } catch { /* the code then */ }
  // Safari writes every name with a capital, in Russian and the Romance languages too
  const first = name.charAt(0), small = /^(ru|es|fr|pt)/.test(tongue)
  return (alone ? first.toLocaleUpperCase(tongue) : small ? first.toLocaleLowerCase(tongue) : first) + name.slice(1)
}

/** What stands between a press of the microphone and the dictation. */
export type SpeechAsk = { is: "go" | "loading" | "away" } | { is: "consent" } | { is: "download"; model: SpeechModel; /** The browser's language, which the usual model doesn't know and this one does. */ language?: string } | { is: "say"; text: string }

/** A server from before dictation, or from before it was open to browsers on other devices (403). */
const tooOld = () => tr("Update Lunokod on the computer to dictate from here.", "Чтобы диктовать отсюда, обновите Lunokod на компьютере.")
/** Taken while nobody has chosen. */
const USUAL = "gigaam-v4"
type Kept = { model?: string; languages: Record<string, string[]>; agreed?: boolean }
export type Store = { read(): string | null; write(s: string): void }
export type Asks = { call(method: string, path: string, body?: object): Promise<any>; online(): boolean; why(e: unknown): string; tell(s: string): void }

/** Which of the computer's models hears this browser, and in what language: this browser's own choice (Speech.kt, SpeechPlace.swift). */
export class Speech extends Watched {
  /** Undefined until they have come. */
  models: SpeechModel[] | undefined
  /** Bytes a second over the last seconds, and when the last one came. */
  speed = 0
  lastByte = 0
  private kept: Kept
  private marks: [at: number, done: number][] = []
  private following = 0
  private readonly asks: Asks
  private readonly store: Store
  private readonly spoken: string[]
  /** The page is given by this very computer: the sound doesn't leave it, and a model can be removed. From another device neither is so (backend/web.go, webHere). */
  readonly here: boolean
  constructor(asks: Asks, store: Store, spoken: readonly string[], here: boolean) {
    super()
    this.asks = asks; this.store = store; this.here = here
    this.spoken = [...new Set(spoken.map(l => l.toLowerCase().split("-")[0]))]
    let k: any
    try { k = JSON.parse(store.read() ?? "{}") } catch { /* nothing chosen then */ }
    const l = k?.languages
    this.kept = { model: typeof k?.model === "string" ? k.model : undefined, agreed: k?.agreed === true, languages: l && typeof l === "object" ? Object.fromEntries(Object.entries(l).filter(([, v]) => Array.isArray(v) && v.every(x => typeof x === "string"))) as Kept["languages"] : {} }
  }
  private keep(k: Partial<Kept>) { this.kept = { ...this.kept, ...k }; this.store.write(JSON.stringify(this.kept)); this.changed() }

  get model() { return this.kept.model ?? USUAL }
  get agreed() { return this.here || !!this.kept.agreed }
  languages(id = this.model) { return this.kept.languages[id] ?? [] }
  state(id = this.model) { return this.models?.find(m => m.id === id) }
  /** Those this browser's owner speaks, first. */
  sorted(m: SpeechModel) { const own = this.spoken.filter(l => m.languages.includes(l)); return [...own, ...m.languages.filter(l => !own.includes(l)).sort((a, b) => languageName(a).localeCompare(languageName(b), tongue))] }
  pick(model: string) { this.keep({ model }) }
  speak(l: string[], id: string) { this.keep({ languages: { ...this.kept.languages, [id]: l } }) }
  agree() { if (!this.agreed) this.keep({ agreed: true }) }

  /** The first that knows what's spoken here, where the usual one doesn't and nobody has chosen. */
  private suited(): [SpeechModel, string] | undefined {
    const l = this.spoken[0], usual = this.state(USUAL)
    if (!l || this.kept.model || !usual || usual.languages.includes(l)) return
    const m = this.models!.find(m => m.id !== USUAL && m.state !== "cannot" && m.languages.includes(l))
    return m && [m, l]
  }
  async refresh() {
    const rows = (await this.asks.call("GET", "/api/hearing"))?.models
    this.models = (Array.isArray(rows) ? rows : []).filter((m: any) => typeof m?.id === "string" && typeof m.name === "string" && Array.isArray(m.languages))
    const m = this.models.find(m => m.state === "loading")
    if (m) this.mark(m.done ?? 0)
    this.changed()
  }
  /** What the microphone looks like depends on it. A loading begun from another device is followed too. */
  look() { this.refresh().then(() => { if (this.models!.some(going)) this.follow() }, () => {}) }

  /** May one begin? If the model is known to be there it isn't asked again: the first words wait for nobody. */
  async before(): Promise<SpeechAsk> {
    if (!this.asks.online()) return { is: "away" }
    if (!(this.agreed && this.state()?.state === "ready" && !this.suited())) try { await this.refresh() } catch (e) { return { is: "say", text: (e as { status?: number })?.status === 403 ? tooOld() : this.asks.why(e) } }
    const suited = this.suited()
    if (suited) { if (suited[0].state === "absent" || suited[0].state === "failed") return { is: "download", model: suited[0], language: suited[1] }; this.pick(suited[0].id) }
    const m = this.state()
    if (!m) { if (this.kept.model && this.models?.length) { this.keep({ model: undefined }); return this.before() } return { is: "say", text: tooOld() } }
    if (m.state === "ready") return { is: this.agreed ? "go" : "consent" }
    if (going(m)) { this.follow(); return { is: "loading" } }
    return m.state === "cannot" ? { is: "say", text: said(m.why ?? "") } : { is: "download", model: m }
  }

  private change(id: string, to: Partial<SpeechModel>) { this.models = this.models?.map(m => m.id === id ? { ...m, ...to } : m); this.changed() }
  /** Has the computer load it, and follows that until it's over. */
  async load(id = this.model) {
    this.marks = []; this.speed = 0; this.lastByte = Date.now()
    this.change(id, { state: "loading", done: 0, why: undefined })
    try { await this.asks.call("POST", "/api/hearing", { model: id }) } catch (e) { return this.change(id, { state: "failed", why: this.asks.why(e) }) }
    this.follow()
  }
  /** Stops the loading, or removes it. */
  async remove(id: string) {
    try { await this.asks.call("DELETE", "/api/hearing", { model: id }) } catch (e) { this.asks.tell(this.asks.why(e)) }
    this.follow()
  }
  /** The computer hasn't got it, though we thought so. */
  gone(id: string) { this.change(id, { state: "absent", done: 0 }) }
  private async follow() {
    const mine = ++this.following
    while (mine === this.following) {
      // No connection: it goes on there
      try { await this.refresh(); if (!this.models!.some(going)) return } catch { /* asked again */ }
      await new Promise(r => setTimeout(r, 700))
    }
  }
  private mark(done: number) {
    const t = Date.now(), m = this.marks
    if (m.length && done < m[m.length - 1][1]) m.length = 0
    if (!m.length || done > m[m.length - 1][1]) this.lastByte = t
    m.push([t, done])
    while (t - m[0][0] > 8_000) m.shift()
    if (t - m[0][0] > 1_000) this.speed = (done - m[0][1]) * 1000 / (t - m[0][0])
  }
}
