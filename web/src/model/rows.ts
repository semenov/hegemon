/**
 * Rows of one kind as the computer keeps them, and how they change (docs/protocol.md, The list): `{gone: [ids], set: [{at, row}], n}`. One that can't be
 * read isn't shown but keeps its place, since the changes count them.
 */
export class Rows<T extends { id: string }> {
  readonly rows: T[]
  private readonly all: any[]
  private readonly withChat: boolean
  private constructor(all: any[], withChat: boolean) {
    this.all = all; this.withChat = withChat
    this.rows = all.filter(r => typeof r?.id === "string")
  }
  /** `withChat`: tasks of all the projects, whose own IDs are only their chat's. */
  static of<T extends { id: string }>(all: any, withChat = false) { return new Rows<T>(Array.isArray(all) ? all : [], withChat) }

  private id(r: any): string | undefined { return typeof r?.id === "string" ? this.withChat ? `${r.chat ?? ""}/${r.id}` : r.id : undefined }

  /** Null if the change doesn't fit: then the whole has to come again. */
  changed(change: any): Rows<T> | null {
    if (!change) return this
    const set: { at: number; row: any }[] = change.set ?? [], out = new Set<string | undefined>([...(change.gone ?? []), ...set.map(s => this.id(s.row))])
    out.delete(undefined)
    const now = this.all.filter(r => !out.has(this.id(r)))
    for (const { at, row } of set) { if (!Number.isInteger(at) || at < 0 || at > now.length) return null; now.splice(at, 0, row) }
    return now.length === change.n ? new Rows<T>(now, this.withChat) : null
  }
}
