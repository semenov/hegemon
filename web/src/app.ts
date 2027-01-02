import { Chat, idThere, LOCAL } from "./model/chat.ts"
import { Drafts } from "./model/drafts.ts"
import { type Enclosed, Enclosures } from "./model/enclosed.ts"
import type { SlashCommand } from "./model/commands.ts"
import { type EntryWhole, entryWaits, type InboxEntry } from "./model/inbox.ts"
import { hasId, type Item, readItem } from "./model/items.ts"
import { onLinux, said, tr } from "./model/language.ts"
import { List, type Project } from "./model/lists.ts"
import { knowProjects } from "./model/markdown.ts"
import { taskNames } from "./model/names.ts"
import { Pictures, type Shot } from "./model/pictures.ts"
import { Searching } from "./model/search.ts"
import { type Asked, askedNow, latestOf } from "./model/queue.ts"
import { taskName, type Todo } from "./model/tasks.ts"
import type { Comment } from "./model/comments.ts"
import type { ModelInfo, ModelPick } from "./model/models.ts"
import { type Axis, axes, type UsageReport, reportOf } from "./model/usage.ts"
import { Watched } from "./model/watched.ts"
import { Way } from "./model/way.ts"
import { bytesOf, upload, type Uploaded } from "./net/files.ts"
import { smallImagePath } from "./model/paths.ts"
import { CallError, Link } from "./net/link.ts"
import type { Dial } from "./net/wire.ts"
import { Voice } from "./voice.ts"
import { Notes } from "./notify.ts"

/** Where one is; kept in the address, so that the browser's own Back works. */
export type Route = { at: "home" } | { at: "computer" } | { at: "tasks" } /** `project` "": one that isn't there yet, the computer names it after the first message. */ | { at: "new"; project: string } | /** A topic and the chat about all the projects before their first message. */ { at: "topic" | "general" } /** All that waits, or one chat's. */ | { at: "inbox"; chat?: string } | { at: "chat" | "todos"; chat: string } /** A topic to begin from a message of a chat. */ | { at: "aside"; chat: string; item: string } | { at: "task"; chat: string; task: string }
  /** The search in a chat, and the conversation around one of those found. */
  | { at: "search"; chat: string; q: string } | { at: "found"; chat: string; q: string; item: string }
  /** All that the agent wrote and did for a task. */
  | { at: "talk"; chat: string; task: string }
  /** `n`: which of the files the task changed. */
  | { at: "changes"; chat: string; task: string; n?: number }
  /** `path`: a file of the project's; `was`: gone from the disk, as in the last commit. Without a path the tree, or with `only` what has changed. */
  | { at: "files"; project: string; path?: string; was?: boolean; only?: boolean }
  /** All that waits, or one chat's. */
  | { at: "inbox"; chat?: string } | { at: "entry"; entry: string }
  | { at: "usage" | "settings" | "devices" | "dictation" } | UsageOf
  /** The finished tasks of all projects, how they went, and what the agents used; what happened; a task for a project that's still to be picked. */
  | { at: "history"; tab: HistoryTab } | { at: "feed" | "newTask" }
export type HistoryTab = "tasks" | "stats" | "usage"
/** What one subscription, project, task or model has used; with the axis "" all there is. */
export type UsageOf = { at: "usageOf"; axis: Axis; name: string; days: number }

export function routeOf(hash: string): Route {
  let p: string[]
  try { p = hash.replace(/^#\/?/, "").split("/").map(decodeURIComponent) } catch { return { at: "home" } }
  if (p[0] === "computer") return { at: "computer" }
  if (p[0] === "topic" || p[0] === "general") return { at: p[0] }
  if (p[0] === "inbox") return { at: "inbox", chat: p[1] || undefined }
  if (p[0] === "entry" && p[1]) return { at: "entry", entry: p.slice(1).join("/") }
  if (p[0] === "tasks") return { at: p[1] === "new" ? "newTask" : "tasks" }
  if (p[0] === "history") return { at: "history", tab: p[1] === "stats" || p[1] === "usage" ? p[1] : "tasks" }
  if (p[0] === "feed") return { at: "feed" }
  if (p[0] === "new") return { at: "new", project: p[1] ?? "" }
  if (p[0] === "aside" && p[1] && p[2]) return { at: "aside", chat: p[1], item: p[2] }
  if (p[0] === "files" && p[1]) return p[3] && (p[2] === "at" || p[2] === "was") ? { at: "files", project: p[1], path: p.slice(3).join("/"), was: p[2] === "was" } : { at: "files", project: p[1], only: p[2] === "changed" }
  if (p[0] === "chat" && p[1] && p[2] === "task" && p[3] && p[4] === "changes") return { at: "changes", chat: p[1], task: p[3], n: /^\d{1,5}$/.test(p[5] ?? "") ? +p[5] : undefined }
  if (p[0] === "chat" && p[1] && p[2] === "task" && p[3] && p[4] === "talk") return { at: "talk", chat: p[1], task: p[3] }
  if (p[0] === "chat" && p[1] && p[2] === "search") return p[4] ? { at: "found", chat: p[1], q: p[3], item: p[4] } : { at: "search", chat: p[1], q: p[3] ?? "" }
  if (p[0] === "chat" && p[1]) return p[2] === "tasks" ? { at: "todos", chat: p[1] } : p[2] === "task" && p[3] ? { at: "task", chat: p[1], task: p[3] } : { at: "chat", chat: p[1] }
  if (p[0] === "settings") return { at: p[1] === "devices" || p[1] === "dictation" ? p[1] : "settings" }
  if (p[0] === "usage") { const axis = axes.find(a => a === (p[1] === "all" ? "" : p[1])); return axis === undefined || axis && !p[2] ? { at: "usage" } : { at: "usageOf", axis, name: axis ? p[2] : "", days: Number(p[3]) || 0 } }
  return { at: "home" }
}
export function hrefOf(r: Route): string {
  const e = encodeURIComponent
  switch (r.at) {
    case "home": return "#/"
    case "computer": return "#/computer"
    case "tasks": return "#/tasks"
    case "topic": case "general": return "#/" + r.at
    case "inbox": return r.chat ? `#/inbox/${e(r.chat)}` : "#/inbox"
    case "entry": return `#/entry/${e(r.entry)}`
    case "newTask": return "#/tasks/new"
    case "history": return "#/history" + (r.tab === "tasks" ? "" : "/" + r.tab)
    case "feed": return "#/feed"
    case "settings": return "#/settings"
    case "devices": return "#/settings/devices"
    case "dictation": return "#/settings/dictation"
    case "usage": return "#/usage"
    case "usageOf": return `#/usage/${r.axis || "all"}/${e(r.name || "all")}/${r.days}`
    case "new": return r.project ? `#/new/${e(r.project)}` : "#/new"
    case "chat": return `#/chat/${e(r.chat)}`
    case "aside": return `#/aside/${e(r.chat)}/${e(r.item)}`
    case "todos": return `#/chat/${e(r.chat)}/tasks`
    case "task": return `#/chat/${e(r.chat)}/task/${e(r.task)}`
    case "talk": return `#/chat/${e(r.chat)}/task/${e(r.task)}/talk`
    case "search": return `#/chat/${e(r.chat)}/search/${e(r.q)}`
    case "found": return `#/chat/${e(r.chat)}/search/${e(r.q)}/${e(r.item)}`
    case "changes": return `#/chat/${e(r.chat)}/task/${e(r.task)}/changes${r.n === undefined ? "" : "/" + r.n}`
    case "files": return `#/files/${e(r.project)}${r.path ? (r.was ? "/was/" : "/at/") + e(r.path) : r.only ? "/changed" : ""}`
  }
}
/** The screens one came through; the history's entries have their numbers in it as their state. */
export const way = new Way((a, b) => overHome(a) && overHome(b))
/** The settings are windows over the list (SettingsSheets), which is one screen with them. */
const overHome = (href: string) => { const r = routeOf(href); return r.at === "home" || r.at === "settings" || r.at === "devices" || r.at === "dictation" }
/** A phone's layout, one screen at a time (views/stack.tsx). */
const narrow = () => !matchMedia("(min-width: 800px)").matches
/** Going back by a press, which the page shows; a swipe or the browser's own button it doesn't: Safari has shown it by then. */
let pressed: ReturnType<typeof setTimeout> | undefined
const back = (steps: number) => { if (pressed) return; pressed = setTimeout(() => { pressed = undefined }, 1000); history.go(-steps) }
/** True: it isn't a place to come to by a step on, and that's seen to here. */
function otherwise(r: Route): boolean {
  if (!narrow()) return false
  const steps = way.under(hrefOf(r))
  if (steps) back(steps)
  return !!steps
}
export const go = (r: Route) => { if (!otherwise(r)) location.hash = hrefOf(r) }
/** In place of the page one is on: Back doesn't come here again. */
export const goInstead = (r: Route) => { const href = hrefOf(r); history.replaceState({ at: way.at }, "", href); way.instead(href); dispatchEvent(new HashChangeEvent("hashchange")) }
/** The arrow in a head. On a phone to where one came from, as in the app; `r` where there's no such place, and on a wide screen. */
export function goBack(r: Route) {
  if (!narrow()) return go(r)
  if (way.at > 0) return back(1)
  const href = hrefOf(r)
  history.replaceState({ at: way.at }, "", href); way.come(way.at, href, true); dispatchEvent(new HashChangeEvent("hashchange"))
}
/** The place this one was opened from, as far as this page has seen it. */
export const cameFrom = (): Route | undefined => { const s = way.all.at(-2); return s && routeOf(s.href) }
/** To where it was opened from, as it was left, on a wide screen too. */
export const leave = (otherwise: Route) => { if (narrow()) goBack(otherwise); else if (cameFrom()) back(1); else goInstead(otherwise) }
/** The page of a line of the inbox: a task's is the task's own. */
export const entryRoute = (e: InboxEntry): Route => e.task && e.chat ? { at: "task", chat: e.chat, task: e.task } : { at: "entry", entry: e.id }

const lists = ["tasks", "history", "feed"], atTask = ["task", "talk", "changes"]
/** Stays while one is at the task, its chat and what it changed. */
export const overOf = (was: Route, now: Route, over: Route | undefined) => !atTask.includes(now.at) ? undefined : lists.includes(was.at) ? was : atTask.includes(was.at) ? over : undefined

const newId = () => typeof crypto.randomUUID === "function" ? crypto.randomUUID() : Array.from(crypto.getRandomValues(new Uint8Array(16)), b => b.toString(16).padStart(2, "0")).join("")
/** The computer's Lunokod is from before this call. Those up to 0.1.1 have only the words for it. */
const unknownCall = (e: unknown) => e instanceof CallError && e.status === 404 && (e.code === "unknown_call" || e.message.startsWith("no such call: "))
/** What went wrong, for the person. */
export const why = (e: unknown) => e instanceof CallError && !e.lost ? said(e.message) : tr("No connection", "Нет связи")
/** How long a message waits for the connection before it's said not to be sent. */
export const PATIENCE = 10 * 60_000

/** What a first message begins. `create`: a project of this name, if there's none. */
export type Begun = { at: "topic" | "general" } | { at: "new"; project: string; create?: boolean }
type Said = { answers?: string; shown?: string }
/** What a topic is begun from: where it was said, its words to show, and the part that was selected. */
export type Aside = { chat: string; item: string; from: string; text: string; part?: string }
/** Opened over the page: pictures, one of them first, or a file. `path`: the request that brings it. */
/** Pictures to look through, from the one at `at`. `from`: the small one that was pressed. `reply`: the ready answer one stands for, `send` gives it. */
export type Look = { pictures: { path: string; name: string; reply?: string; /** It's here already, under no request. */ shot?: Shot }[]; at: number; from?: HTMLElement; send?: (reply: string) => void }
export type Shown = Look | { file: string; name: string; line?: number }

/** What can have another name: a project (`project`, `chat` if it has one), or a topic, which has only its chat. */
export type Named = { name: string; chat?: string; project?: string }
/** What has been closed, as far as it was scrolled to. `last`: what to ask for earlier ones by. */
export type Past = { rows: InboxEntry[]; more: boolean; last: string; top: number }

/** A chat with its connection to the computer. The last few stay as they were, so going back to one shows it at once. */
export class OpenChat {
  readonly model: Chat
  readonly searching: Searching
  refused = ""
  private app: App
  private part: string
  private users = 0
  private sub: { anew(): void; stop(): void } | undefined
  /** `part`: only what was said for that task, one from before tasks had chats of their own. It's read once, nothing of it comes by itself. */
  constructor(app: App, id: string, part = "") {
    this.app = app; this.part = part; this.model = new Chat(id)
    this.searching = new Searching(async (q, before) => {
      const b = await app.link.call("GET", `/api/chats/${id}/search?q=${encodeURIComponent(q)}&before=${encodeURIComponent(before)}`, undefined, { timeout: 40_000 })
      return { found: (b?.found ?? []).filter((f: any) => typeof f?.id === "string"), next: b?.next ?? "" }
    }, why)
  }

  /** While something shows it; returns how to say that nothing does any more. */
  open(): () => void {
    if (this.users++ === 0) {
      const m = this.model
      if (this.part) { this.read(); return () => { this.users-- } }
      let whole = false
      this.sub = this.app.link.sub(`/chats/${m.id}`, () => whole || !m.loaded ? { changes: true } : { after: m.seq, changes: true }, msg => {
        whole = false; this.refused = ""
        if (!m.apply(msg)) { whole = true; this.sub?.anew() }
      }, e => { this.refused = e.status === 404 ? tr("This chat is gone", "Этого чата больше нет") : why(e); m.changed() })
    }
    let mine = true
    return () => { if (mine) { mine = false; if (--this.users === 0) { this.sub?.stop(); this.sub = undefined } } }
  }
  private async read() {
    const m = this.model
    if (m.fetching || m.loaded) return
    m.piece = m.fetching = true
    try { const b = await this.app.link.call("GET", this.session); m.fetching = false; this.refused = ""; m.apply({ t: "snap", ...b, meta: this.app.chat(m.id).model.meta }) }
    catch (e) { m.fetching = false; this.refused = why(e); m.changed() }
  }
  private get session() { return `/api/chats/${this.model.id}/session?todo=${encodeURIComponent(this.part)}` }
  get used() { return this.users > 0 }

  post(what: string, body: object = {}, o?: { timeout?: number }) { return this.app.link.call("POST", `/api/chats/${this.model.id}/${what}`, body, o) }

  /** `answers`: the question's item a ready answer was pressed under; `shown`: the one in sight when own words were written. */
  send(text: string, enclosed: Enclosed[] = [], o: Said = {}) {
    const id = newId(), it: Item = { id: LOCAL + id, kind: "user", role: "user", state: "sending", text, ts: new Date().toISOString() }
    const pictures = enclosed.flatMap(e => e.is === "picture" ? [e.thumb] : []), files = enclosed.flatMap(e => e.is === "file" ? [{ name: e.name, size: e.file.size }] : [])
    if (pictures.length) it.images = pictures
    // Sharp from the start: the very picture is here, nobody has to bring it
    enclosed.filter(e => e.is === "picture").forEach((e, n) => this.app.pictures.put(smallImagePath(this.model.id, idThere(it.id), n), bytesOf(e.data), "image/jpeg"))
    if (files.length) it.files = files
    this.model.add(it)
    if (o.answers) this.model.answered(o.answers)
    this.deliver(id, text, enclosed, o)
  }
  /** Those the computer hasn't said it has. */
  private waiting = new Map<string, { enclosed: Enclosed[]; o: Said }>()
  get unsent() { return this.waiting.size > 0 }
  get failed() { return [...this.waiting.keys()].some(k => this.model.item(k)?.state === "failed") }
  /** Files among them: they go with the page. */
  get sending() { return [...this.waiting].some(([k, w]) => w.enclosed.length > 0 && this.model.item(k)?.state === "sending") }
  /** What was written before goes before: a message waits for the files of those above it. */
  private line: Promise<unknown> = Promise.resolve()
  private async deliver(id: string, text: string, enclosed: Enclosed[], o: Said) {
    const local = LOCAL + id, m = this.model, until = Date.now() + PATIENCE
    this.waiting.set(local, { enclosed, o })
    const packed = this.line.then(() => this.app.pack(enclosed, until))
    this.line = packed.catch(() => {})
    try {
      await this.post("messages", { text, client_id: id, ...await packed, ...(text.startsWith("/") ? {} : o) }, { timeout: PATIENCE })
      this.waiting.delete(local)
      this.app.renew()
    } catch (e) {
      const it = m.item(local)
      if (it) m.change({ ...it, state: "failed", error: why(e) })
      if (o.answers) m.answered(o.answers, false)
    }
  }
  /** Under the same number: the computer doesn't take it twice. */
  again(local: string) {
    const was = this.model.item(local)
    // The computer has it, only its agent didn't get it: it puts the message at the chat's end itself (backend/send_again.go)
    if (was && !local.startsWith(LOCAL)) {
      this.model.change({ ...was, state: "sending", error: undefined })
      this.post("messages", { text: was.text ?? "", client_id: local.slice(2) }, { timeout: 40_000 }).catch(e => { const now = this.model.item(local); if (now?.state === "sending") this.model.change({ ...now, state: "failed", error: why(e) }) })
      return
    }
    const it = this.model.item(local), { enclosed, o } = this.waiting.get(local) ?? { enclosed: [], o: {} as Said }
    if (!it) return
    this.model.change({ ...it, state: "sending", error: undefined })
    if (o.answers) this.model.answered(o.answers)
    this.deliver(local.slice(LOCAL.length), it.text ?? "", enclosed, o)
  }
  /** One that wasn't sent, and won't be. */
  forget(local: string) { this.waiting.delete(local); this.model.remove(local); this.app.renew() }

  /** To a permission or to the agent's questions. */
  async answer(item: string, request: string, allow: boolean, answers?: Record<string, string>) {
    this.model.request(item, "sending")
    try {
      await this.post("answer", { request_id: request, allow, ...(answers ? { answers } : {}) })
      this.model.request(item, "taken")
    } catch (e) { this.model.request(item, { failed: why(e) }) }
  }
  async drop(item: string) {
    this.model.answered(item)
    try { await this.post("question", { id: item }) } catch (e) { this.model.answered(item, false); this.app.tell(why(e)) }
  }

  /** `hold` is called right before it comes in, for the place one reads to be kept. */
  async earlier(hold: () => void) {
    const m = this.model, first = m.first
    if (m.fetching || !m.earlier || !first) return
    m.fetching = true; m.changed()
    try {
      const b = await this.app.link.call("GET", this.part ? `${this.session}&before=${encodeURIComponent(first)}` : `/api/chats/${m.id}/earlier?before=${encodeURIComponent(first)}`)
      hold(); m.fetching = false
      m.before(b.items ?? [], b.earlier ?? 0)
    } catch (e) { m.fetching = false; m.changed(); this.app.tell(why(e)) }
  }

  /** Something simple done to it or its tasks. True: the computer has done it. */
  async act(what: string, body: object = {}): Promise<boolean> {
    try { await this.post(what, body); return true } catch (e) { this.app.tell(why(e)); return false }
  }
  /** The queue in another order: shown at once, and back if the computer didn't take it. */
  async arrange(ids: string[]) {
    const m = this.model, mine = () => m.lining === ids
    m.line(ids)
    const did = await this.act("ordertodos", { ids })
    if (!did) { if (mine()) m.line() } else setTimeout(() => { if (mine()) m.line() }, 3000) // it has come by then, or it's otherwise there
  }
  /** Who does a task, whether it starts by itself, or how it's done. `model`: "default", or "chat" for the chat's own. */
  async change(task: string, patch: { auto: boolean } | { follows: boolean } | { readonly: boolean } | { alone: boolean } | { model: string; effort: string }) {
    try { await this.app.link.call("PATCH", `/api/chats/${this.model.id}/todos`, { id: task, ...patch }) } catch (e) { this.app.tell(why(e)) }
  }
  comments(task: string): Promise<Comment[]> {
    return this.app.link.call("GET", `/api/chats/${this.model.id}/comments?todo=${encodeURIComponent(task)}`).then(b => (b.comments ?? []).filter((c: any) => typeof c?.id === "string"))
  }
  /** To a task: its answer, or something said under it. */
  async say(task: string, text: string, answer: boolean, enclosed: Enclosed[] = [], id = newId()) {
    return this.post(answer ? "answertodo" : "saytodo", { id: task, text, client_id: id, ...await this.app.pack(enclosed) }, { timeout: PATIENCE })
  }
}

export class App extends Watched {
  readonly link: Link
  /** From another device: the computer has a page of its own, with a way to leave it (views/tie.tsx). */
  readonly remote: boolean
  route: Route = { at: "home" }
  /** The list a task was opened from, if it's one of all projects: its page leads back there. */
  over: Route | undefined
  /** The chat, or the settings, from where the usage was opened: its way back leads there. */
  before: Route | undefined
  list: List | undefined
  /** Undefined until they have come. */
  projects: Project[] | undefined
  /** Something to say for a moment: what didn't go. */
  notice = ""
  /** What's attached where one writes, and not sent yet. */
  readonly enclosed = new Enclosures()
  readonly drafts = new Drafts()
  readonly pictures: Pictures
  readonly voice: Voice
  readonly notes = new Notes(this)
  shown: Shown | undefined
  /** A window about a project or a topic, over whatever is open (views/project.tsx). */
  asks: { rename: Named } | { about: string } | undefined
  ask(what: App["asks"]) { this.asks = what; this.changed() }
  /** The list of the keys is open. */
  keys = false
  /** The search in the list is to have the keyboard as soon as it's there. */
  seeking = false
  private old = false
  private noticeOver: ReturnType<typeof setTimeout> | undefined
  /** Those to choose from; undefined until they have come. */
  models: ModelInfo[] | undefined
  /** By their paths, as they last came: a page opened again has its numbers at once. */
  readonly reports = new Map<string, UsageReport>()
  /** The agents are being looked for on the computer. */
  looking = false
  private chats = new Map<string, OpenChat>()
  private asked = new Map<string, unknown>()

  constructor(dial: Dial, remote = false) {
    super()
    this.remote = remote
    this.link = new Link(dial)
    this.voice = new Voice(this)
    this.pictures = new Pictures(path => this.link.call("GET", path))
    let page: string | undefined
    this.link.onState = () => {
      const w = this.link.welcome
      if (w && this.link.state === "online") {
        onLinux(w.system === "linux")
        // The server went over to a new version, and has a page that goes with it
        if (page !== undefined && w.page !== page) this.old = true
        page = w.page
        this.renew()
      }
      this.changed()
    }
  }

  /** Loads the new page, if there's one. Words being written are kept (Composer); files and what's being said aren't, so it waits till they and what's on its way are gone. */
  renew() { if (this.old && !this.enclosed.any && !this.voice.any && ![...this.chats.values()].some(c => c.unsent)) location.reload() }

  showKeys(on: boolean) { this.keys = on; this.changed() }
  /** To the search over the chats, wherever one is. */
  seek() { this.seeking = true; if (!document.querySelector(".pane.home:not([inert] *)")) go({ at: "home" }); this.changed() }
  show(what: Shown | undefined) { this.shown = what; this.changed() }
  /** The file itself, out of what has come. */
  save(of: Shot | Blob, name: string) {
    const url = URL.createObjectURL("blob" in of ? of.blob : of), a = document.createElement("a")
    a.href = url; a.download = name; a.click()
    setTimeout(() => URL.revokeObjectURL(url), 60_000)
  }

  /** What a message carries, as the computer takes it. Files go first, by a way of their own, and wait for the connection as the message does. */
  async pack(all: Enclosed[], until = Date.now() + PATIENCE): Promise<{ images?: object[]; files?: Uploaded[] }> {
    const files: Uploaded[] = []
    for (const e of all) while (e.is === "file") try { files.push(await upload(this.link, e.file)); break } catch (x) {
      if (!(x instanceof CallError)) throw new CallError(400, tr("The file wasn't kept: attach it again.", "Файл не сохранился: приложите его снова.")) // it was moved or changed meanwhile
      if (!x.lost || Date.now() > until) throw x
      await new Promise(r => setTimeout(r, 2000))
    }
    const images = all.flatMap(e => e.is === "picture" ? [{ data: e.data, media_type: "image/jpeg", thumb: e.thumb }] : [])
    return { ...(images.length ? { images } : {}), ...(files.length ? { files } : {}) }
  }

  start() {
    this.enclosed.watch(() => this.renew())
    // A file dropped beside the place for it would open in the page's stead
    for (const what of ["dragover", "drop"] as const) addEventListener(what, e => { if (!e.defaultPrevented && e.dataTransfer?.types.includes("Files")) { e.preventDefault(); e.dataTransfer.dropEffect = "none" } })
    addEventListener("beforeunload", e => { if (this.voice.any || [...this.chats.values()].some(c => c.sending)) e.preventDefault() })
    const sub = this.link.sub("/chats", () => ({ changes: true }), m => {
      if (m.t === "list") { this.list = List.of(m); this.lookForNames() }
      else if (!this.list || m.from < this.list.rev) return
      else {
        const next = this.list.changed(m)
        if (!next) return sub.anew()
        this.list = next
      }
      for (const id of this.closedHere) if (!this.list!.inbox.some(e => e.id === id)) this.closedHere.delete(id)
      this.followAsked()
      if (this.list) taskNames.list(this.list.tasks.rows, taskName)
      this.look("projects", b => { this.projects = Array.isArray(b) ? b : b?.projects ?? []; knowProjects(this.projects!.map(p => p.name)) })
      this.look("models", b => { this.models = (Array.isArray(b) ? b : b?.models ?? []).filter((m: any) => typeof m?.value === "string") })
      this.changed()
    })
    this.link.start()
    this.route = routeOf(location.hash)
    const href = () => hrefOf(routeOf(location.hash)), number = () => typeof history.state?.at === "number" ? history.state.at as number : undefined
    way.begin(number() ?? 0, href())
    history.replaceState({ at: way.at }, "")
    this.notes.start()
    const moved = () => {
      // Without a number it's new: a link was pressed. But one to where one is has only lost it
      const at = number() ?? (href() === way.top?.href ? way.at : way.at + 1), fresh = number() === undefined
      if (fresh) history.replaceState({ at }, "")
      if (at !== way.at || href() !== way.top?.href) {
        const e = document.activeElement
        if (narrow() && e instanceof HTMLElement) e.blur() // the keyboard goes with its screen
        way.come(at, href(), narrow() && (fresh || !!pressed) && !matchMedia("(prefers-reduced-motion: reduce)").matches)
      }
      clearTimeout(pressed); pressed = undefined
      const was = this.route, from = was.at
      this.route = routeOf(location.hash)
      this.over = overOf(was, this.route, this.over)
      if (from !== "usageOf" && from !== "usage") this.before = from === "chat" || from === "settings" ? was : undefined
      this.shown = this.asks = undefined; this.turn(); this.changed()
    }
    addEventListener("popstate", moved); addEventListener("hashchange", moved)
    document.addEventListener("click", e => {
      const a = e.defaultPrevented || e.button || e.metaKey || e.ctrlKey || e.shiftKey ? null : (e.target as Element).closest?.<HTMLAnchorElement>('a[href^="#/"]')
      if (a && otherwise(routeOf(a.hash))) e.preventDefault()
    })
    addEventListener("online", () => this.link.hurry())
    document.addEventListener("visibilitychange", () => { if (!document.hidden) this.link.hurry() })
  }

  /** The projects and the models are apart from the list, which only says that they have changed. */
  private async look(what: "projects" | "models", took: (b: any) => void) {
    const now = this.list?.rest[what] ?? ""
    if (this.asked.has(what) && this.asked.get(what) === now) return
    this.asked.set(what, now)
    try {
      took(await this.link.call("GET", `/api/${what}`))
      this.changed()
    } catch { this.asked.delete(what); setTimeout(() => this.look(what, took), 5000) }
  }

  /** What the tasks are called, those finished long ago too: what's new, each time the whole list comes, for the connection is new then. */
  private async lookForNames() {
    try { taskNames.take(await this.link.call("GET", `/api/tasks/names?since=${taskNames.at}`)) } catch { /* an older computer, or with the next list; till then they're numbers */ }
  }

  /** What can be written after "/", by the project; asked for at the first one. Nothing where the computer's Lunokod doesn't tell a page. */
  readonly commands = new Map<string, SlashCommand[]>()
  private asking = new Set<string>()
  async lookForCommands(project: string) {
    if (this.commands.has(project) || this.asking.has(project)) return
    this.asking.add(project)
    try {
      const b = await this.link.call("GET", `/api/commands?project=${encodeURIComponent(project)}`), all = (Array.isArray(b) ? b : []).filter((c: any) => typeof c?.name === "string")
      if (all.length) { this.commands.set(project, all); this.changed() }
    } catch { /* at the next "/" */ }
    this.asking.delete(project)
  }

  /** Some limits are measured only every few hours by themselves, and one may be back from signing in. What's found comes with the list. */
  async lookForAgents() {
    if (this.looking) return
    this.looking = true; this.changed()
    try { await this.link.call("POST", "/api/agents", {}, { timeout: 60_000 }) } catch (e) { this.tell(why(e)) }
    this.looking = false; this.changed()
  }
  private peeking = false
  /** The same by itself, while one is being installed or signed in: nothing on the screen says so. */
  async peekForAgents() {
    if (this.looking || this.peeking) return
    this.peeking = true
    try { await this.link.call("POST", "/api/agents", {}, { timeout: 60_000 }) } catch { /* the next time */ }
    this.peeking = false
  }
  /** The computer can't say what was used: its Lunokod is older than that. */
  noReports = false
  /** Undefined: it didn't come, which is said. */
  async report(path: string): Promise<UsageReport | undefined> {
    try {
      const r = reportOf(await this.link.call("GET", path))
      if (this.reports.size > 60) this.reports.clear()
      this.reports.set(path, r); this.noReports = false; this.changed()
      return r
    } catch (e) { if (unknownCall(e)) { this.noReports = true; this.changed() } else this.tell(why(e)) }
  }

  /** The computer's settings, with what was changed here just now on top. */
  get settings(): Record<string, any> | undefined {
    const s = this.list?.rest.settings
    return s && this.changing.reduce((s, c) => ({ ...s, ...c, ...(c.pace ? { pace: { ...s.pace, ...c.pace } } : {}) }), s)
  }
  private changing: Record<string, any>[] = []
  async set(patch: Record<string, any>) {
    this.changing = [...this.changing, patch]; this.changed()
    try {
      const s = await this.link.call("PATCH", "/api/settings", patch)
      if (s?.pace && this.list) this.list = this.list.with({ settings: s })
    } catch (e) { this.tell(why(e)) }
    this.changing = this.changing.filter(c => c !== patch); this.changed()
  }
  /** Not this browser's any more: the door is shut then, as before its first link. */
  async leave() { try { await this.link.call("POST", "/api/unpair", {}, { repeat: false }) } catch (e) { return this.tell(why(e)) } this.link.retry() }

  /** A task's conversation: its room, or its part of the project's chat. */
  talkOf(chat: string, task: string, room?: string): OpenChat {
    const c = room ? this.chat(room) : this.chat(chat, task)
    c.model.talk = c.model.unfolded = true
    return c
  }
  chat(id: string, part = ""): OpenChat {
    const key = part ? `${id} ${part}` : id
    let c = this.chats.get(key)
    if (c) this.chats.delete(key)
    else for (const [k, old] of this.chats) { if (this.chats.size < 8) break; if (!old.used) this.chats.delete(k) }
    this.chats.set(key, c ??= new OpenChat(this, id, part))
    return c
  }

  tell(s: string) {
    this.notice = s; this.changed()
    clearTimeout(this.noticeOver)
    this.noticeOver = setTimeout(() => { this.notice = ""; this.changed() }, 5000)
  }

  /** Open in the inbox, without those closed here before the computer says so. */
  get inbox() { return this.list?.inbox.filter(e => !this.closedHere.has(e.id)) ?? [] }
  get waiting() { return this.inbox.filter(entryWaits) }
  readonly closedHere = new Set<string>()
  /** Of the inbox's page, by the chat it's for: a page one comes back to is as it was. */
  readonly past = new Map<string, Past>()
  async pastOf(before = ""): Promise<{ rows: InboxEntry[]; more: boolean }> {
    const b = await this.link.call("GET", `/api/inbox?before=${encodeURIComponent(before)}`)
    return { rows: (b?.rows ?? []).filter((e: any) => typeof e?.id === "string"), more: !!b?.more }
  }
  async entry(id: string): Promise<EntryWhole> {
    const b = await this.link.call("GET", `/api/inbox/entry?id=${encodeURIComponent(id)}`)
    return { entry: b.entry, item: b.item && readItem(b.item), comments: (b.comments ?? []).filter((c: any) => typeof c?.id === "string") }
  }

  /** Gone from the lists at once, back if the computer didn't take it, which is said. */
  private async closing(e: InboxEntry, what: string, body: object, o?: { timeout?: number }) {
    const m = e.item && e.kind === "question" ? this.chats.get(e.chat ?? "")?.model : undefined
    this.closedHere.add(e.id); m?.answered(e.item!); this.changed()
    try { await this.link.call("POST", what, body, o); return true } catch (x) { this.closedHere.delete(e.id); m?.answered(e.item!, false); this.tell(why(x)); return false }
  }
  /** Numbers of answers that aren't known to have got there: the same one again goes under the same number, and isn't taken twice. */
  private tried = new Map<string, string>()
  /** A ready answer. */
  async reply(e: InboxEntry, text: string) {
    const key = e.id + "\n" + text, id = this.tried.get(key) ?? newId()
    this.tried.set(key, id)
    if (await this.closing(e, `/api/chats/${e.chat}/messages`, { text, client_id: id, answers: e.item ?? "" }, { timeout: PATIENCE })) this.tried.delete(key)
  }
  /** To a request for a permission, or to the agent's questions. */
  allow(e: InboxEntry, it: Item, allow: boolean, answers?: Record<string, string>) { return this.closing(e, `/api/chats/${e.chat}/answer`, { request_id: it.request_id ?? "", allow, ...(answers ? { answers } : {}) }) }
  /** Away with it, unanswered. */
  drop(e: InboxEntry) { return this.closing(e, `/api/chats/${e.chat}/question`, { id: e.item ?? "" }) }
  /** The tasks that stopped go on. */
  goOn(e: InboxEntry) { return this.closing(e, `/api/chats/${e.chat}/auto`, { on: true }) }
  /** A notice that was seen. It stays in the list till the computer has it: the page that shows it is the one that says so. */
  async readNotice(e: InboxEntry) { try { await this.link.call("POST", "/api/inbox/read", { id: e.id }) } catch { /* the next time it's opened */ } }
  async comment(e: InboxEntry, text: string, enclosed: Enclosed[], id: string) {
    await this.link.call("POST", `/api/chats/${e.chat}/comment`, { question: e.item ?? "", text, client_id: id, ...await this.pack(enclosed) }, { timeout: PATIENCE })
  }

  /** Which of the two lists a phone shows: that of what was opened last, so that Back comes to where it is (docs/topics.md). */
  topics = false
  private turn() {
    const r = this.route
    if (r.at === "topic") this.topics = true
    else if (r.at === "new" || r.at === "general") this.topics = false
    else if (r.at === "chat" && this.list?.row(r.chat)) this.topics = this.list.topics.rows.some(c => c.id === r.chat)
  }
  turnTo(topics: boolean) { this.topics = topics; this.changed() }
  /** A message in that chat didn't go, and is there to be sent again. */
  notSent(chat: string) { return !!this.chats.get(chat)?.failed }
  /** A project is pinned or put into the archive, or back; `chat`: of one that has one. What came of it comes with the list. */
  async place(e: { chat?: { id: string }; folder: string }, to: { pinned: boolean } | { archived: boolean }) {
    try { await this.link.call("POST", `/api/${e.chat ? "chats/" + encodeURIComponent(e.chat.id) : "projects/" + encodeURIComponent(e.folder)}/${"pinned" in to ? "pin" : "archive"}`, to) } catch (x) { this.tell(why(x)) }
  }
  /** What went wrong, or nothing. Of a project its folder goes along, unless that's a connected one. */
  async rename(of: Named, name: string): Promise<string | undefined> {
    const chat = of.chat && encodeURIComponent(of.chat)
    try {
      if (!of.project) await this.link.call("PATCH", `/api/chats/${chat}`, { title: name })
      else await this.link.call("POST", chat ? `/api/chats/${chat}/rename` : `/api/projects/${encodeURIComponent(of.project)}/rename`, { name }, { timeout: 60_000 })
      const r = this.route
      if (of.project && "project" in r && r.project === of.project) goInstead({ ...r, project: name })
    } catch (e) { return why(e) }
  }
  /** The same of a schedule. */
  async schedule(method: "PATCH" | "DELETE" | "POST", id: string, body: object = {}): Promise<string | undefined> {
    try { await this.link.call(method, `/api/schedules/${encodeURIComponent(id)}${method === "POST" ? "/run" : ""}`, body) } catch (e) { return why(e) }
  }
  async read(chat: string) { try { await this.link.call("POST", `/api/chats/${encodeURIComponent(chat)}/read`, {}) } catch (x) { this.tell(why(x)) } }

  /** Undefined until it's known. With none, the first message can be written at once. */
  get noProjects(): boolean | undefined {
    return this.list && this.projects && !this.projects.some(p => !p.archived) && !this.list.chats.rows.some(c => c.project && !c.archived)
  }

  /** The first message of a project that has no chat yet; with `project` "" the computer makes one, with a folder and a name after the message. */
  async begin(what: Begun, text: string, enclosed: Enclosed[], id: string, on?: ModelPick): Promise<void> {
    const row = await this.link.call("POST", what.at === "topic" ? "/api/topics" : "/api/chats", { ...(what.at !== "new" ? what.at === "topic" ? {} : { project: "" } : what.project ? { project: what.project, create: what.create } : { idea: true }), text, client_id: id, ...(on ? { model: on.model || "default", effort: on.effort } : {}), ...await this.pack(enclosed) }, { timeout: PATIENCE })
    goInstead({ at: "chat", chat: row.id })
  }

  /** What the topic being begun is from; kept in the tab, for the page loaded anew. */
  asideOf(chat: string, item: string): Aside | undefined {
    try { const a = JSON.parse(sessionStorage.getItem("aside") ?? "null"); return a?.chat === chat && a.item === item ? a : undefined } catch { return undefined }
  }
  discuss(a: Aside) {
    try { sessionStorage.setItem("aside", JSON.stringify(a)) } catch { /* it's only not shown there */ }
    go({ at: "aside", chat: a.chat, item: a.item })
  }
  /** Its first message. The chat it's from hears nothing of it. */
  async beginTopic(chat: string, item: string, part: string | undefined, text: string, enclosed: Enclosed[], id: string): Promise<void> {
    const row = await this.link.call("POST", "/api/topics", { about: { chat, item, ...(part ? { part } : {}) }, text, client_id: id, ...await this.pack(enclosed) }, { timeout: PATIENCE })
    goInstead({ at: "chat", chat: row.id })
  }

  /** Given from the screen of all tasks, and not among them yet. */
  given: Asked[] = []
  private followAsked() { this.given = this.given.flatMap(a => askedNow(a, this.list?.row(a.chat), this.list?.tasks.rows ?? []) ?? []) }
  dropAsked(id: string) { this.given = this.given.filter(a => a.id !== id); this.changed() }
  /** Gives the words to the project's chat, made for it if there's none yet: its agent writes the task up. */
  async newTask(project: string, text: string, enclosed: Enclosed[], id: string): Promise<void> {
    const after = latestOf(this.list?.of(project)?.id, this.list?.tasks.rows ?? [])
    const row = await this.link.call("POST", "/api/chats", { project, text, client_id: id, task: true, ...await this.pack(enclosed) }, { timeout: PATIENCE })
    // The list may have been faster than the answer
    const a = askedNow({ id, project, chat: row.id, text, after, state: "sent" }, this.list?.row(row.id) ?? row, this.list?.tasks.rows ?? [])
    if (a && !this.given.some(x => x.id === id)) this.given = [...this.given, a]
    this.changed()
  }

  /** A task by its number, wherever it is. */
  async openTask(key: string) {
    const here = this.list?.tasks.rows.find(t => t.key === key)
    if (here) return go({ at: "task", chat: here.chat ?? "", task: here.id })
    try {
      const t = await this.task(key)
      if (t?.chat) { this.keep(t); go({ at: "task", chat: t.chat, task: t.id }) } else { taskNames.forget(key); this.tell(tr("There's no such task any more", "Такой задачи уже нет")) }
    } catch (e) { this.tell(why(e)) }
  }
  async task(key: string): Promise<Todo | undefined> {
    const b = await this.link.call("GET", `/api/tasks?key=${encodeURIComponent(key)}`)
    return (Array.isArray(b) ? b : b?.tasks ?? [])[0]
  }
  /** Finished long ago, so in no list: those opened by their number. Nothing of them comes by itself. */
  readonly bygone = new Map<string, Todo>()
  keep(t: Todo) {
    this.bygone.set(t.id, t)
    try { if (t.key) sessionStorage.setItem("task " + t.id, t.key) } catch { /* then it isn't found once the page loads anew */ }
  }
  /** Such a one, as it is now. */
  async findBygone(id: string, key?: string) {
    try { key ??= this.bygone.get(id)?.key ?? sessionStorage.getItem("task " + id) ?? undefined } catch { /* unknown */ }
    const t = key ? await this.task(key).catch(() => undefined) : undefined
    if (t?.id === id) { this.keep(t); this.changed() }
  }
  openProject(name: string) { go(this.placeOf(name)) }
  placeOf(project: string): Route {
    const c = this.list?.of(project)
    return c ? { at: "chat", chat: c.id } : { at: "new", project }
  }
}
export { hasId, newId }
