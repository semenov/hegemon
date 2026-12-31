import { type App, why } from "./app.ts"
import { type FileEntry, type FileState, GitStates, near, type RepoState, seenOf, splitPath, stateOf, treeRows, type FileRow } from "./model/files.ts"
import type { LineMark } from "./model/sheet.ts"
import { Watched } from "./model/watched.ts"

// What's asked of the computer about files (docs/web-app.md, Files and changes): a project's tree, one file of it, what a task changed. As ProjectFiles.kt
// and TaskChanges.kt. Only to look at: nothing here writes.

const e = encodeURIComponent
const list = (v: unknown): any[] => Array.isArray(v) ? v : []

/** One project's tree. It stays while the page is open; which folders are is remembered in this browser. */
export class ProjectFiles extends Watched {
  readonly project: string
  git = new GitStates()
  rows: FileRow[] = []
  problem = ""
  loaded = false
  /** What's in the list: all, or only what has changed. A file opened from it leaves it so. */
  only: "all" | "changed" = "all"
  private app: App
  private folders = new Map<string, FileEntry[]>()
  private more = new Map<string, number>()
  private open: Set<string>
  private treeRev = ""
  private gitRev = ""
  /** One question at a time; one that came meanwhile is asked after it. */
  private asking = false
  private again = false
  private at: string

  constructor(app: App, project: string) {
    super()
    this.app = app; this.project = project; this.at = "/api/projects/" + e(project)
    let kept: unknown
    try { kept = JSON.parse(localStorage.getItem(this.key) ?? "[]") } catch { /* begins folded */ }
    this.open = new Set(list(kept).filter(x => typeof x === "string"))
  }
  private get key() { return "files.open." + this.project }

  toggle(path: string) {
    const opens = !this.open.has(path)
    if (opens) this.open.add(path); else this.open.delete(path)
    try { localStorage.setItem(this.key, JSON.stringify([...this.open])) } catch { /* only for now, then */ }
    this.build()
    if (opens) this.loadTree()
  }
  private async loadTree() {
    if (this.asking) { this.again = true; return }
    this.asking = true
    do {
      this.again = false
      try {
        const a = await this.app.link.call("GET", `${this.at}/files?${seenOf(this.open).slice(0, 300).map(p => "path=" + e(p)).join("&")}&rev=${e(this.treeRev)}`), was = this.loaded && !this.problem
        this.problem = ""; this.loaded = true; this.treeRev = a.rev ?? ""
        if (!a.same) {
          const there = list(a.folders).filter(f => !f.gone)
          this.folders = new Map(there.map(f => [f.path ?? "", list(f.entries)])); this.more = new Map(there.filter(f => f.more > 0).map(f => [f.path ?? "", f.more]))
          this.build()
        } else if (!was) this.changed()
      } catch (x) { this.problem = why(x); this.changed() }
    } while (this.again)
    this.asking = false
  }
  async loadChanges() {
    try {
      const a = await this.app.link.call("GET", `${this.at}/changes?rev=${e(this.gitRev)}`)
      this.gitRev = a.rev ?? ""
      if (a.same || a.wait && !a.repos) return
      this.git = new GitStates(list(a.repos).map((r): RepoState => ({ ...r, path: r.path ?? "", files: list(r.files).map(f => ({ ...f, state: stateOf(f.state) })) })))
      this.build()
    } catch { /* at the next look */ }
  }
  /** While the files are on the screen: agents change them meanwhile. */
  look() { this.loadTree(); this.loadChanges() }
  private build() { this.rows = treeRows(this.folders, this.more, this.open, this.git); this.changed() }

  async find(q: string): Promise<{ files: { path: string; secret?: boolean }[]; more: boolean }> {
    const a = await this.app.link.call("GET", `${this.at}/find?q=${e(q)}`)
    return { files: list(a.files), more: !!a.more }
  }
}

type Part = { kind?: string; type?: string; size: number; rev: string; marks: LineMark[] }

/** A file as it's opened: the text in parts as it's scrolled, a picture whole. `was`: gone from the disk, as in the last commit. */
export class OpenedFile extends Watched {
  readonly project: string
  readonly path: string
  readonly was: boolean
  part: Part | undefined
  text = ""
  next: number | undefined
  picture = ""
  problem = ""
  /** Counts how often it changed under the reader's eyes. */
  updates = 0
  private app: App
  private busy = false
  constructor(app: App, project: string, path: string, was = false) { super(); this.app = app; this.project = project; this.path = path; this.was = was }
  get name() { return splitPath(this.path)[1] }
  near(src: string) { return near(this.path, src) }
  private ask(more: string) { return this.app.link.call("GET", `/api/projects/${e(this.project)}/file?path=${e(this.path)}${this.was ? "&was=1" : ""}${more}`, undefined, { timeout: 60_000 }) }

  /** The first time, and then whether it's as it was; `whole`: also when it is (the commit under it is another, and so the lines' marks). */
  async load(whole = false) {
    if (this.busy) return
    this.busy = true
    try {
      const p = await this.ask(!this.part || whole ? "" : "&since=" + e(this.part.rev))
      if (p.same) { if (this.problem) { this.problem = ""; this.changed() } return }
      // As much as was here, so the place that's read stays
      let t: string = p.text ?? "", n: number | undefined = p.next
      while (p.kind === "text" && t.length < this.text.length && n) {
        const more = await this.ask(`&from=${n}&rev=${e(p.rev)}`)
        if (more.changed) return // again, at the next look
        t += more.text ?? ""; n = more.next
      }
      if (this.part && this.part.rev !== p.rev) this.updates++
      this.problem = ""; this.text = t; this.next = n
      this.picture = p.kind === "picture" && /^image\/[a-z.+-]+$/.test(p.type) ? `data:${p.type};base64,${p.data}` : ""
      this.part = { kind: p.kind, type: p.type, size: p.size ?? 0, rev: p.rev, marks: list(p.marks).map(m => ({ ...m, state: stateOf(m.state) })) }
      this.changed()
    } catch (x) { this.problem = why(x); this.changed() } finally { this.busy = false }
  }
  async loadNext() {
    if (this.busy || !this.next || !this.part) return
    this.busy = true
    let p: any
    try { p = await this.ask(`&from=${this.next}&rev=${e(this.part.rev)}`) } catch { return } finally { this.busy = false }
    if (p.changed) return this.load()
    this.text += p.text ?? ""; this.next = p.next; this.changed()
  }
  /** All of it, for copying. */
  async whole() { while (this.next) { const n = this.next; await this.loadNext(); if (this.next === n) break } return this.next ? undefined : this.text }
}

/** `add`, `del`: lines. */
export type TouchedFile = { path: string; state: FileState; secret?: boolean; add: number; del: number }
/** In one repository; with `branch`, on that branch, not in the main line. `gone`: commits git no longer has; `cut`: of very many commits only the last ones are known. */
export type TouchedPart = { repo?: string; branch?: string; files: TouchedFile[]; more: number; gone: number; cut: boolean }

export class TaskChanges extends Watched {
  readonly chat: string
  readonly task: string
  parts: TouchedPart[] | undefined
  problem = ""
  readonly app: App
  constructor(app: App, chat: string, task: string) { super(); this.app = app; this.chat = chat; this.task = task }
  /** All its files in a row, for going from one to the next. */
  get all(): { part: TouchedPart; file: TouchedFile }[] { return (this.parts ?? []).flatMap(part => part.files.map(file => ({ part, file }))) }
  private sum(of: (p: TouchedPart) => number) { return (this.parts ?? []).reduce((n, p) => n + of(p), 0) }
  get count() { return this.sum(p => p.files.length + p.more) }
  get add() { return this.sum(p => p.files.reduce((n, f) => n + f.add, 0)) }
  get del() { return this.sum(p => p.files.reduce((n, f) => n + f.del, 0)) }
  async load() {
    try {
      const a = await this.app.link.call("GET", `/api/chats/${this.chat}/taskchanges?todo=${e(this.task)}`)
      this.parts = list(a.parts).map(p => ({ repo: p.repo, branch: p.branch, more: p.more ?? 0, gone: p.gone ?? 0, cut: !!p.cut, files: list(p.files).map(f => ({ ...f, state: stateOf(f.state), add: f.add ?? 0, del: f.del ?? 0 })) }))
      this.problem = ""
    } catch (x) { this.problem = why(x) }
    this.changed()
  }
}

/** `kind`: text, picture, binary, big, secret. `was`, `size`: bytes before and after; `runs`: the right to run was given or taken. */
type Change = { kind: string; rev: string; was?: number; size?: number; runs?: boolean }

/** How the kinds of picture the computer sends begin, in base64. */
const pictures = [["iVBOR", "png"], ["/9j/", "jpeg"], ["R0lG", "gif"], ["UklG", "webp"]]

/** One file's change as it's opened, a long one in parts as it's scrolled. */
export class OpenedChange extends Watched {
  readonly part: TouchedPart
  readonly file: TouchedFile
  change: Change | undefined
  /** As the server sends it: `diffOf` reads it. */
  text = ""
  next: number | undefined
  problem = ""
  /** A picture before and after; "" if there's none, undefined while it's on its way. */
  old: string | undefined
  now: string | undefined
  private of: TaskChanges
  private busy = false
  constructor(of: TaskChanges, part: TouchedPart, file: TouchedFile) { super(); this.of = of; this.part = part; this.file = file }
  private ask(more: string) {
    const { repo, branch } = this.part
    return this.of.app.link.call("GET", `/api/chats/${this.of.chat}/taskfile?todo=${e(this.of.task)}&path=${e(this.file.path)}${repo ? "&repo=" + e(repo) : ""}${branch ? "&branch=" + e(branch) : ""}${more}`, undefined, { timeout: 60_000 })
  }
  async load() {
    if (this.busy || this.change) return
    this.busy = true
    try {
      const c = await this.ask("")
      this.text = c.text ?? ""; this.next = c.next; this.problem = ""; this.change = c
      if (c.kind === "picture") this.sides()
    } catch (x) { this.problem = why(x) } finally { this.busy = false }
    this.changed()
  }
  async loadNext() {
    if (this.busy || !this.next || !this.change) return
    this.busy = true
    let p: any
    try { p = await this.ask(`&from=${this.next}&rev=${e(this.change.rev)}`) } catch { return } finally { this.busy = false }
    if (p.changed) { this.change = undefined; return this.load() } // the task went on meanwhile
    this.text += p.text ?? ""; this.next = p.next; this.changed()
  }
  private async sides() {
    const one = async (side: "old" | "new", none: boolean) => {
      if (none) return ""
      try { const d: string = (await this.ask("&side=" + side)).data ?? "", kind = pictures.find(([begins]) => d.startsWith(begins))?.[1]; return kind ? `data:image/${kind};base64,${d}` : "" } catch { return "" }
    }
    [this.old, this.now] = await Promise.all([one("old", this.file.state === "added"), one("new", this.file.state === "deleted")])
    this.changed()
  }
}

const trees = new Map<string, ProjectFiles>(), tasks = new Map<string, TaskChanges>()
function kept<T>(all: Map<string, T>, key: string, make: () => T): T {
  let x = all.get(key)
  if (x) all.delete(key); else { x = make(); if (all.size >= 12) all.delete(all.keys().next().value!) }
  all.set(key, x)
  return x
}
export const filesOf = (app: App, project: string) => kept(trees, project, () => new ProjectFiles(app, project))
export const changesOf = (app: App, chat: string, task: string) => kept(tasks, chat + "/" + task, () => new TaskChanges(app, chat, task))
