import { type App, why } from "./app.ts"
import { Dictation } from "./model/dictation.ts"
import { Speech } from "./model/speech.ts"
import { Splice } from "./model/splice.ts"
import { Watched } from "./model/watched.ts"
import { forgetsLeave, openMic, willAsk } from "./net/mic.ts"

/** The dictations of the page, by the field they go to. They belong to the field, not to what's drawn of it: one that's left is heard to its end, into its draft. */
export class Voice extends Watched {
  readonly speech: Speech
  /** The browser is asking the person whether we may have the microphone. */
  asking = false
  /** What went wrong, to be said at its field. */
  trouble: { keep: string; text: string } | undefined
  /** The field at which it's said, once for good, how Safari stops asking for the microphone. */
  tip: string | undefined
  private all = new Map<string, Dictation>()
  private fields = new Map<string, (cursor: number) => void>()
  private readonly app: App
  constructor(app: App) {
    super()
    this.app = app
    this.speech = new Speech({ call: (m, p, b) => app.link.call(m, p, b), online: () => app.link.state === "online", why, tell: s => app.tell(s) },
      { read: () => localStorage.getItem("speech"), write: s => { try { localStorage.setItem("speech", s) } catch { /* asked again next time */ } } }, navigator.languages, !app.remote)
  }
  get any() { return this.all.size > 0 }
  of(keep: string) { return this.all.get(keep) }
  /** The field is on the screen: it's told where the cursor goes after a dictation. */
  field(keep: string, took: (cursor: number) => void): () => void {
    this.fields.set(keep, took)
    return () => { if (this.fields.get(keep) === took) this.fields.delete(keep) }
  }
  say(trouble?: Voice["trouble"]) { this.trouble = trouble; this.changed() }
  tipRead() { this.tip = undefined; this.changed() }
  private tell(keep: string) {
    if (!forgetsLeave(navigator.userAgent, matchMedia("(display-mode: standalone)").matches) || localStorage.getItem("mic-tip")) return
    try { localStorage.setItem("mic-tip", "1") } catch { return } // else it would be said every time
    this.tip = keep
  }

  /** `from`, `to`: what's selected there, or the cursor; none: the end. */
  begin(keep: string, text: string, from?: number, to?: number) {
    if (this.all.has(keep)) return
    for (const d of this.all.values()) d.finish() // there's one microphone
    const { app, speech } = this, model = speech.model
    this.trouble = undefined
    let asked = false
    // A message taken back out of the queue meanwhile was put before what the draft had: it stays there
    let ours = text
    const put = (t: string) => {
      const { quotes, words } = app.drafts.of(keep), before = words.endsWith(ours) ? words.slice(0, words.length - ours.length) : ""
      ours = t; app.drafts.put(keep, { quotes, words: before + t })
      return before.length
    }
    const d: Dictation = new Dictation({
      call: (m, p, b) => app.link.call(m, p, b, { timeout: 40_000, repeat: false }), online: () => app.link.state === "online",
      mic: async () => { asked = this.asking = await willAsk(); this.changed(); try { return await openMic() } finally { this.asking = false; this.changed() } },
      model, language: speech.languages(model).join("-"), lacks: () => speech.gone(model),
      keep: put,
      over: (t, cursor, trouble) => {
        this.all.delete(keep)
        const before = put(t), field = this.fields.get(keep)
        field?.(before + cursor)
        if (trouble) if (field) this.trouble = { keep, text: trouble }; else app.tell(trouble)
        if (!trouble && asked && field) this.tell(keep)
        this.changed()
        app.renew()
      },
      hidden: () => document.hidden, clock: () => performance.now(), sleep: ms => new Promise(r => setTimeout(r, ms)),
    }, new Splice(text, from, to))
    this.all.set(keep, d)
    this.changed()
  }
}
