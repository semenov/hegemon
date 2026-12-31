/** Something the page shows and that changes by itself: whoever draws it is told (`useWatched`, views/use.ts). */
export class Watched {
  private n = 0
  private ears = new Set<() => void>()
  changed() { this.n++; for (const e of [...this.ears]) e() }
  readonly watch = (ear: () => void) => { this.ears.add(ear); return () => { this.ears.delete(ear) } }
  readonly version = () => this.n
}
