import type { Todo } from "./tasks.ts"
import { Watched } from "./watched.ts"

/** As the server's (backend/task_names.go): a title is a few words, whatever somebody has written there. */
export const shortName = (s: string) => { const all = [...s.trim().split(/\s+/).join(" ")]; return all.length > 80 ? all.slice(0, 79).join("") + "…" : all.join("") }

/**
 * What the computer's tasks are called, by key: in a text the title stands in place of the number, "◆ Dark icon". What's copied has the number.
 * One that isn't here, another computer's say, stays a number.
 */
export class TaskNames extends Watched {
  private told = new Map<string, string>()
  private listed = new Map<string, string>()
  /** Up to when it's been told, by the computer's clock. */
  at = 0
  readonly of = (key: string): string | undefined => this.listed.get(key) ?? this.told.get(key)
  /** The answer of GET /api/tasks/names: all of them, or those changed since. */
  take(b: any) {
    for (const [k, v] of Object.entries(b?.names ?? {})) if (typeof v === "string") this.told.set(k, v)
    if (typeof b?.at === "number") this.at = b.at
    this.changed()
  }
  /** The list has each change first. */
  list(all: Todo[], name: (t: Todo) => string) {
    let news = false
    for (const t of all) {
      const now = t.key && shortName(name(t))
      if (now && this.listed.get(t.key!) !== now) { this.listed.set(t.key!, now); news = true }
    }
    if (news) this.changed()
  }
  forget(key: string) { if (this.told.delete(key) || this.listed.delete(key)) this.changed() }
}
export const taskNames = new TaskNames()

/** A selected text as it was written: the numbers again where the titles stand. `marks`: those in it, in order, each as it's shown. */
export function asWritten(text: string, marks: { key: string; shown: string }[]): string {
  const even = (s: string) => s.replace(/\u00a0/g, " "), flat = even(text)
  let out = "", from = 0
  for (const m of marks) {
    const at = flat.indexOf(even(m.shown), from)
    if (at < 0) continue
    out += text.slice(from, at) + m.key; from = at + m.shown.length
  }
  return out + text.slice(from)
}
