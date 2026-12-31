import { tongue, tr } from "./language.ts"

// A project's files, to look at (docs/files.md, ProjectFiles.kt): the folders that are open, and what git says of what's in them.

/** `ignored`: git leaves it out; `quiet`: by its name somebody else's code or a build; `secret`: keys; `out`: a link that leads out of the project. */
export type FileEntry = { name: string; dir?: boolean; size?: number; ignored?: boolean; quiet?: boolean; secret?: boolean; out?: boolean }
export type FileState = "changed" | "added" | "deleted" | "conflict"
export type ChangedFile = { path: string; state: FileState; secret?: boolean }
/** `commit`: when it's on no branch. */
export type RepoState = { path: string; branch?: string; commit?: string; files: ChangedFile[]; more?: number }

/** M, A, D: not by the color alone. The colors are git's own, `.git-…` in files.css, here and nowhere else in the page. */
export const stateLetter: Record<FileState, string> = { changed: "M", added: "A", deleted: "D", conflict: "!" }
export const stateWords = (s: FileState) => s === "changed" ? tr("changed", "изменён") : s === "added" ? tr("new", "новый") : s === "deleted" ? tr("deleted", "удалён") : tr("conflict", "конфликт")
/** One a later server may name otherwise is a changed one. */
export const stateOf = (s: unknown): FileState => typeof s === "string" && Object.hasOwn(stateLetter, s) ? s as FileState : "changed"

/** A line of the tree. `says`: it's where "left out of git" begins; `inside`: changed files in the folder; `repo`: a repository of its own, its branch; `more`: "And 300 more", not a file. */
export type FileRow = {
  path: string; name: string; depth: number; dir: boolean; open: boolean; loading: boolean; size?: number; ignored: boolean; says: boolean; dim: boolean
  secret: boolean; out: boolean; state?: FileState; inside: number; repo?: string; more?: number
}

/** The path as its folder and its name. */
export const splitPath = (p: string): [string, string] => { const i = p.lastIndexOf("/"); return i < 0 ? ["", p] : [p.slice(0, i), p.slice(i + 1)] }

/** What git says, turned to what a tree asks. */
export class GitStates {
  readonly repos: RepoState[]
  readonly states = new Map<string, FileState>()
  /** How many changed files are in a folder, however deep. */
  readonly inside = new Map<string, number>()
  /** Gone files (and folders that were only of such) by the folder they were in; true: a folder. */
  readonly ghosts = new Map<string, Map<string, boolean>>()
  readonly changed: number
  constructor(repos: RepoState[] = []) {
    this.repos = repos
    this.changed = repos.reduce((n, r) => n + countOf(r), 0)
    for (const r of repos) for (const f of r.files) {
      this.states.set(f.path, f.state)
      let [up, name] = splitPath(f.path), dir = false
      for (;;) {
        if (f.state === "deleted") { let g = this.ghosts.get(up); if (!g) this.ghosts.set(up, g = new Map()); if (!g.get(name)) g.set(name, dir) }
        if (!up) break
        this.inside.set(up, (this.inside.get(up) ?? 0) + 1);
        [up, name] = splitPath(up)
        dir = true
      }
    }
  }
  repoAt(path: string) { const r = path ? this.repos.find(r => r.path === path) : undefined; return r && (r.branch ?? r.commit ?? "") }
}
export const countOf = (r: RepoState) => r.files.length + (r.more ?? 0)

const byName = (a: FileEntry, b: FileEntry) => {
  const x = a.name.toLowerCase(), y = b.name.toLowerCase()
  return Number(!!b.dir) - Number(!!a.dir) || (x < y ? -1 : x > y ? 1 : a.name < b.name ? -1 : 1)
}

export function treeRows(folders: Map<string, FileEntry[]>, more: Map<string, number>, open: Set<string>, git: GitStates): FileRow[] {
  const out: FileRow[] = []
  const add = (folder: string, depth: number, ignored: boolean, dim: boolean) => {
    const here = folders.get(folder), ghosts = git.ghosts.get(folder), gone = new Set<string>()
    let all = here ?? []
    // What's gone from the disk stands where it was
    if (ghosts && (here || depth > 0)) {
      const there = new Set(all.map(e => e.name))
      for (const n of ghosts.keys()) if (!there.has(n)) gone.add(n)
      if (gone.size) all = [...all, ...[...gone].map(name => ({ name, dir: ghosts.get(name) }))].sort(byName)
    }
    for (const e of all) {
      const path = folder ? folder + "/" + e.name : e.name, dir = !!e.dir, lost = gone.has(e.name), opened = dir && open.has(path), left = ignored || !!e.ignored
      const r: FileRow = {
        path, name: e.name, depth, dir, open: opened, loading: opened && !folders.has(path) && !lost, size: e.size, ignored: left, says: !ignored && !!e.ignored, dim: dim || left || !!e.quiet,
        secret: !!e.secret, out: !!e.out, state: lost ? "deleted" : git.states.get(path), inside: dir ? git.inside.get(path) ?? 0 : 0, repo: dir ? git.repoAt(path) : undefined,
      }
      out.push(r)
      if (opened) add(path, depth + 1, left && r.repo === undefined, r.dim)
    }
    const n = more.get(folder)
    if (n) out.push({ path: folder + "/*", name: "", depth, dir: false, open: false, loading: false, ignored: false, says: false, dim: true, secret: false, out: false, inside: 0, more: n })
  }
  add("", 0, false, false)
  return out
}

/** The folders above it, the top one first. */
export const above = (path: string): string[] => path.split("/").slice(0, -1).map((_, i, all) => all.slice(0, i + 1).join("/"))
/** Those open whose folders above are open too, the top one first. */
export const seenOf = (open: Set<string>) => ["", ...[...open].filter(p => above(p).every(a => open.has(a))).sort()]

/** A path written in the file at `path`, as one in the project; "" if it leads nowhere else. */
export function near(path: string, src: string): string {
  let s = src.replace(/[?#].*$/s, "")
  try { s = decodeURIComponent(s) } catch { /* as it's written then */ }
  s = s.replace(/:\d+(?:-\d+)?(?::\d+)?$/, "") // a line, main.go:12
  if (!s || /^(?:file:|~)/.test(s)) return ""
  const parts = s.startsWith("/") ? [] : splitPath(path)[0].split("/").filter(Boolean)
  for (const p of s.split("/")) if (p === "..") parts.pop(); else if (p && p !== ".") parts.push(p)
  return parts.join("/")
}

const units: [string, number][] = [["byte", 1], ["kilobyte", 1e3], ["megabyte", 1e6], ["gigabyte", 1e9]]
export function sizeWords(n: number): string {
  const [unit, by] = units.findLast(([, by]) => n >= by) ?? units[0], x = n / by
  return new Intl.NumberFormat(tongue, { style: "unit", unit, unitDisplay: "short", maximumFractionDigits: x < 10 && by > 1e3 ? 1 : 0 }).format(x)
}
export const isDocument = (path: string) => /\.(?:md|markdown|mdown|mkd)$/i.test(path)
