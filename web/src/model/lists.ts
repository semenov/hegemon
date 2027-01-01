import type { InboxEntry, Queue } from "./inbox.ts"
import { chatName, isBusy } from "./items.ts"
import { own, tr } from "./language.ts"
import { Rows } from "./rows.ts"
import { wordStarts } from "./search.ts"
import type { Todo } from "./tasks.ts"
import { moment, type Ms } from "./times.ts"

/** A chat's row in the list (docs/protocol.md, Chat). */
export type ChatRow = {
  id: string; project: string; title: string; updated?: string; status: string; engine?: string; model?: string; model_id?: string; activity?: string; activity_ru?: string; preview?: string
  waiting?: boolean; unread?: boolean; archived?: boolean; pinned?: boolean; need_you?: number; todos?: number; background?: number; topic_of?: string; auto?: Queue
}
export type Project = { name: string; description?: string; modified?: string; last_chat?: string; chat?: string; archived?: boolean; pinned?: boolean; connected?: string; folder?: string; path?: string }

const ownKeys = ["t", "from", "rev", "chats", "topics", "tasks"]

/** The list as the computer last sent it. It never changes itself: a change makes the next one. */
export class List {
  readonly rev: number
  readonly chats: Rows<ChatRow>
  readonly topics: Rows<ChatRow>
  readonly tasks: Rows<Todo>
  /** Everything else in it, by its key. */
  readonly rest: Record<string, any>
  private constructor(rev: number, chats: Rows<ChatRow>, topics: Rows<ChatRow>, tasks: Rows<Todo>, rest: Record<string, any>) {
    this.rev = rev; this.chats = chats; this.topics = topics; this.tasks = tasks
    this.rest = Object.fromEntries(Object.entries(rest).filter(([k, v]) => v !== null && !ownKeys.includes(k)))
  }
  static of(m: any) { return new List(m.rev ?? -1, Rows.of(m.chats), Rows.of(m.topics), Rows.of(m.tasks, true), m) }

  /** After a `list+`; null if it doesn't follow this one or doesn't fit. */
  changed(m: any): List | null {
    if (m.from !== this.rev) return null
    const chats = this.chats.changed(m.chats), topics = this.topics.changed(m.topics), tasks = this.tasks.changed(m.tasks)
    return chats && topics && tasks && new List(m.rev, chats, topics, tasks, { ...this.rest, ...m }) // a null in it says that it's gone
  }

  /** With something known before the computer sends it. */
  with(rest: Record<string, any>) { return new List(this.rev, this.chats, this.topics, this.tasks, { ...this.rest, ...rest }) }

  get inbox(): InboxEntry[] { return (this.rest.inbox?.open ?? []).filter((e: any) => typeof e?.id === "string") }
  get general() { return this.chats.rows.find(c => !c.project) }
  row(id: string) { return this.chats.rows.find(c => c.id === id) ?? this.topics.rows.find(c => c.id === id) }
  of(project: string) { return this.chats.rows.find(c => c.project === project) }
}

/** The chat's own turn, not a task's: the computer calls a chat with a running task "working" on its title. */
export const atWork = (c: ChatRow, tasks: Todo[]) => isBusy(c) && !(c.status === "working" && c.activity !== undefined
  && tasks.some(t => c.activity === t.title || !t.title && (!t.text || c.activity!.startsWith(t.text.slice(0, 20)))))
export const doing = (c: ChatRow) => c.activity ? own(c.activity, c.activity_ru) : undefined

/** A row of the main list: a project with its chat, or one that has none yet. */
export type Entry = { id: string; name: string; folder: string; chat?: ChatRow; project?: Project; pinned: boolean; archived: boolean; active: Ms; spoken: Ms }

function entry(chat?: ChatRow, project?: Project): Entry {
  const at = (...s: (string | undefined)[]) => Math.max(0, ...s.map(x => moment(x) ?? 0))
  return {
    id: chat?.id ?? "p:" + project!.name, name: chat ? chatName(chat) : project!.name, folder: project?.name ?? chat!.project, chat, project,
    pinned: !!(chat ?? project)!.pinned, archived: !!(chat ?? project)!.archived,
    active: chat ? at(chat.updated) : at(project!.modified, project!.last_chat, project!.connected),
    // Whether anything was said there lately; a folder connected just now is wanted at hand too
    spoken: chat ? at(chat.updated) : at(project!.connected),
  }
}

/** The projects, put in their places. `recent`: the pinned, and those with something new in the last 14 days. */
export function homeOf(chats: ChatRow[], projects: Project[], now: Ms): { recent: Entry[]; rest: Entry[]; archived: Entry[] } {
  const named = new Map(projects.map(p => [p.name, p])), talked = new Set(chats.map(c => c.project))
  const all = [...chats.filter(c => c.project).map(c => entry(c, named.get(c.project))), ...projects.filter(p => !talked.has(p.name)).map(p => entry(undefined, p))]
  const late = (a: Entry, b: Entry) => b.active - a.active, near = (e: Entry) => e.pinned || e.spoken > now - 14 * 86400_000
  const live = all.filter(e => !e.archived)
  return {
    recent: live.filter(near).sort((a, b) => +b.pinned - +a.pinned || late(a, b)),
    rest: live.filter(e => !near(e)).sort(late), archived: all.filter(e => e.archived).sort(late),
  }
}

/**
 * How well it matches a search, best first: the name starts with it, a word of the name does, the name has it, a word of the description starts with it, a
 * word of the last message does. Undefined: not at all.
 */
export function rank(q: string, name: string, about = "", last = ""): number | undefined {
  const n = name.toLowerCase()
  return n.startsWith(q) ? 0 : wordStarts(n, q) ? 1 : n.includes(q) ? 2 : wordStarts(about.toLowerCase(), q) ? 3 : wordStarts(last.toLowerCase(), q) ? 4 : undefined
}
/** Names first, then descriptions and last messages; archived ones after the rest at each level; then the latest. */
export function findIn(all: Entry[], query: string): Entry[] {
  const q = query.trim().toLowerCase()
  return all.flatMap(e => { const r = rank(q, e.name, e.project?.description, e.chat?.preview); return r === undefined ? [] : [{ e, r }] })
    .sort((a, b) => a.r - b.r || +a.e.archived - +b.e.archived || b.e.active - a.e.active).map(x => x.e)
}

/** What a search would name a new project, as the app does; undefined: it can't be a folder's name. */
export function slugOf(q: string): string | undefined {
  const s = q.trim().toLowerCase().replace(/\s+/g, "-").replace(/[^a-z0-9._-]/g, "")
  return /^[a-z0-9][a-z0-9._-]{0,63}$/.test(s) ? s : undefined
}
/** Another name for a connected folder's project or for a topic: any words, as ProjectName.validFree in the app. */
export function freeName(s: string): string | undefined { s = s.trim(); return s && s.length <= 64 && !s.includes("/") && !".-*~+".includes(s[0]) ? s : undefined }

/** "Empty project" is the computer's word, not an agent's. */
export const projectAbout = (p?: Project) => p?.description === "Empty project" ? tr("Empty project", "Пустой проект") : p?.description
