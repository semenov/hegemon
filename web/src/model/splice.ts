/**
 * Where dictated words go in the text that's already there (Splice.swift, Splice.kt): at the cursor, or in place of what's selected. The model doesn't know the
 * text around, so in the middle of a sentence its capital and its full stop are tidied away. As on Android there's no dictionary to say whether a word is a
 * name, so every Russian one gets its small letter there. Nothing else of what the model wrote is changed.
 */
export class Splice {
  readonly before: string
  readonly after: string
  private readonly tidy: boolean
  /** `from`, `to`: the selection, or the cursor; none: the end. */
  constructor(text: string, from?: number, to = from) {
    const inside = from !== undefined && to !== undefined && from >= 0 && from <= to && to <= text.length
    this.before = inside ? text.slice(0, from) : text
    this.after = inside ? text.slice(to) : ""
    this.tidy = inside && (from !== to || to! < text.length)
  }

  /** What was heard, as it reads in this place. */
  fit(said: string): string {
    if (!this.tidy || !said) return said
    let s = said
    const first = /^\p{L}*/u.exec(s)![0], next = /^[ \t]*([^ \t])/u.exec(this.after)?.[1]
    // Not "США", and English ones stay: Claude, Xcode
    if (this.midSentence && /^\p{Lu}/u.test(first) && cyrillic(first) && (first.length === 1 || first !== first.toUpperCase())) s = first.toLowerCase() + s.slice(first.length)
    if (next && next !== "\n" && (!/\p{Lu}/u.test(next) || this.midSentence && !cyrillic(next)) && /(^|[^.])\.$/.test(s)) s = s.slice(0, -1)
    return s
  }
  /** The words go on a sentence begun before them. */
  private get midSentence() { return /[^\n.!?… \t][ \t]*$/u.test(this.before) }
  get gapBefore() { return !this.before || /\s$/.test(this.before) || this.tidy && /[([{«“"]$/.test(this.before) ? "" : " " }
  get gapAfter() { return !this.after || /^[\s.,!?;:…)\]}»”]/.test(this.after) ? "" : " " }

  /** All of it with the words, and where they end. */
  text(said: string): [string, number] {
    if (!said) return [this.before + this.after, this.before.length]
    const s = this.before + this.gapBefore + this.fit(said)
    return [s + this.gapAfter + this.after, s.length]
  }
}
const cyrillic = (s: string) => /^[\u0400-\u04ff]/.test(s)
