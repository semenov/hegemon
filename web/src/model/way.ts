/** One entry of the history: the address, and the screen it's shown on. Two have the same `key` if the later is only a window over the earlier. */
export type Screen = { readonly key: number; href: string }

/**
 * The screens one came through, the last one in sight: what the browser's history has, as far as this page has seen it. Each entry there has its number in its
 * state (app.ts). On a phone the earlier ones stay on the page as they were (views/stack.tsx).
 */
export class Way {
  all: Screen[] = []
  /** What's being left, while it moves: over it comes the next, or it goes off the one under it. */
  motion: { back: boolean; from: Screen } | undefined
  private first = 0
  private keys = 0
  private one: (a: string, b: string) => boolean
  /** `one`: whether these are one screen. */
  constructor(one: (a: string, b: string) => boolean = () => false) { this.one = one }

  begin(at: number, href: string) { this.all = [this.made(href)]; this.first = at; this.motion = undefined }
  private made(href: string, under?: Screen): Screen { return { key: under && this.one(under.href, href) ? under.key : ++this.keys, href } }
  get top(): Screen | undefined { return this.all.at(-1) }
  /** The number of the entry one is at. */
  get at() { return this.first + this.all.length - 1 }

  /** The browser is at this entry now. `moves`: by a press in the page; what the browser does by itself it shows itself. */
  come(at: number, href: string, moves: boolean) {
    const from = this.top, i = at - this.first, n = this.all.length
    if (!from || at === this.at && from.href === href) return
    if (i < 0 || i > n) this.begin(at, href) // from before the page was loaded, or a jump
    else {
      const there = this.all[i]
      this.all = [...this.all.slice(0, i), there?.href === href ? there : this.made(href, this.all[i - 1])]
    }
    this.motion = moves && this.top!.key !== from.key ? { back: i < n, from } : undefined
  }
  /** Another address of the same screen. */
  instead(href: string) { if (this.top) this.top.href = href }
  /** How many steps back this is; 0: it isn't there. As in the app, a place one came through is gone back to, not opened once more over itself. */
  under(href: string): number { const i = this.all.findLastIndex(s => s.href === href); return i < 0 ? 0 : this.all.length - 1 - i }
}
