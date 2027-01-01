import { type App, go, type Route, routeOf } from "./app.ts"
import { tongue, tr } from "./model/language.ts"
import { Watched } from "./model/watched.ts"
import { shell } from "./shell.ts"

// The browser's notifications, while the page is open (docs/web-app.md, Notifications). What is told of, and in which words, the computer decides, as for
// the phones (docs/protocol.md, Over the connection); here: whether the person has asked for them, whether it's before their eyes, and where a click leads.

/** As it comes; what isn't there is "" or none. */
export type Note = { title: string; body?: string; chat?: string; task?: string; entry?: string; quiet?: string }

/** A later one about the same takes its place. */
export const aboutOf = (n: Note) => n.task || n.chat || n.entry || ""

/** Where a click leads. */
export function placeOf(n: Note): Route {
  const kind = n.entry?.split("/")[0]
  if (kind === "l") return { at: "usage" } // an agent is signed out: how to sign in is there
  if (!n.chat) return { at: "home" }
  if (n.task) return { at: "task", chat: n.chat, task: n.task }
  if (kind === "q" || kind === "a" || kind === "n") return { at: "entry", entry: n.entry! }
  return { at: kind === "s" ? "todos" : "chat", chat: n.chat } // "s": the project's tasks have stopped
}
/** `wide`: the chat stands beside its tasks. */
export function inSight(r: Route, wide: boolean, n: Note): boolean {
  switch (r.at) {
    case "chat": return n.chat === r.chat
    case "search": return wide && n.chat === r.chat
    case "todos": return n.chat === r.chat && (wide || !!n.task)
    case "task": return n.task === r.task || wide && n.chat === r.chat
    case "changes": return n.task === r.task
    case "entry": return n.entry === r.entry
    default: return false
  }
}

const CHOSEN = "notifications", LAST = "notes-at", EYES = "eyes "
/** A question may get into the inbox a moment after its note. */
const SETTLE = 3000
/** A page loaded again after no more than that is told what came meanwhile. */
const AWAY = 10 * 60_000

type Standing = { note: Note; shown: Notification; since: number; unread: boolean }

/**
 * Of all the tabs one shows them: the one that has the lock "teller", and when it's closed the next. What each tab has before the person's eyes is a lock's
 * name too: the browser takes it back by itself, however a tab ends.
 */
export class Notes extends Watched {
  private app: App
  private sub: { stop(): void } | undefined
  private at = 0
  /** The computer is older than this page, which may be from elsewhere, and tells of nothing over the connection. */
  tooOld = false
  /** Whether this tab shows them; undefined until it has asked to. */
  private teller: boolean | undefined
  private resign = () => {}
  private standing = new Map<string, Standing>()
  private waits = new Set<string>()
  private eyes = ""
  private shut = () => {}
  private tabs: BroadcastChannel | undefined
  constructor(app: App) { super(); this.app = app }

  /** Whether this browser has any that a page can show by itself: a phone's has them for service workers alone. */
  get can() { return typeof Notification === "function" && !!navigator.locks && !/Android|iPhone|iPad/.test(navigator.userAgent) && !(navigator.maxTouchPoints > 1 && /Macintosh/.test(navigator.userAgent)) }
  get refused() { return this.can && Notification.permission === "denied" }
  get on() { return this.can && Notification.permission === "granted" && chosen() }

  start() {
    if (!this.can) return
    try {
      const last = JSON.parse(sessionStorage.getItem(LAST) ?? "null")
      if (last && Date.now() - last.when < AWAY) this.at = last.at
      sessionStorage.removeItem(LAST)
    } catch { /* from now on, then */ }
    this.tabs = new BroadcastChannel("eyes")
    this.tabs.onmessage = e => this.saw(e.data)
    addEventListener("storage", e => { if (e.key === CHOSEN || e.key === null) this.turn() })
    navigator.permissions?.query({ name: "notifications" }).then(p => { p.onchange = () => this.turn() }, () => {})
    for (const what of ["focus", "blur", "hashchange"]) addEventListener(what, () => this.look())
    document.addEventListener("visibilitychange", () => this.look())
    wide().addEventListener("change", () => this.look())
    addEventListener("pagehide", () => {
      if (this.at) try { sessionStorage.setItem(LAST, JSON.stringify({ at: this.at, when: Date.now() })) } catch { /* then without */ }
      this.drop(() => true) // a click on one would lead nowhere
    })
    this.app.watch(() => this.read())
    this.turn()
  }

  /** The person's own press: only then the browser is asked for the permission. */
  async set(on: boolean) {
    if (on && await Notification.requestPermission() !== "granted") return this.changed()
    try { on || shell ? localStorage.setItem(CHOSEN, on ? "on" : "off") : localStorage.removeItem(CHOSEN) } catch { return this.changed() }
    this.turn()
    // Seen at once whether the system lets the browser show any
    if (on) this.show({ title: "Lunokod", body: tr("Notifications are on", "Уведомления включены"), quiet: "1" })
  }

  private turn() {
    if (this.on && !this.sub) {
      this.sub = this.app.link.sub("/notes", () => ({ after: this.at, lang: tongue }), m => this.hear(m), () => { this.tooOld = true; this.changed() })
      this.look()
    } else if (!this.on && this.sub) {
      this.sub.stop(); this.sub = undefined
      this.teller = undefined; this.tooOld = false; this.resign()
      this.drop(() => true); this.look()
    }
    this.changed()
  }

  private async hear(m: { at?: number; notes?: Note[]; waits?: string[] }) {
    this.at = m.at ?? this.at; this.tooOld = false
    this.waits = new Set(m.waits)
    this.over(); setTimeout(() => this.over(), SETTLE + 100)
    if (this.teller === undefined) {
      this.teller = false
      const over = new Promise<void>(r => { this.resign = r }), mine = this.sub
      // One for each computer: another tab may be with another
      navigator.locks.request("teller " + this.app.link.welcome?.name, () => { if (this.sub === mine) this.teller = true; return over })
    }
    if (!m.notes?.length) return
    const looked = (await navigator.locks.query()).held?.flatMap(l => l.name?.startsWith(EYES) ? [l.name] : []) ?? []
    // Only now: the lock asked for above is this tab's by the time the query is answered
    if (this.teller) for (const n of m.notes) if (!looked.some(e => sees(e, n))) this.show(n)
  }

  private show(note: Note) {
    const tag = aboutOf(note), key = tag || crypto.randomUUID(), quiet = note.quiet === "1"
    let shown: Notification
    // `renotify`: heard again when it takes the last one's place; TypeScript doesn't know it
    try { shown = new Notification(note.title, { body: note.body, tag, icon: "/icon.png", silent: quiet, ...(tag && !quiet ? { renotify: true } : {}) }) } catch { return }
    this.standing.set(key, { note, shown, since: Date.now(), unread: false })
    shown.onclose = () => { if (this.standing.get(key)?.shown === shown) this.standing.delete(key) }
    shown.onclick = () => {
      shown.close(); window.focus(); shell?.front()
      if (!tag) return
      this.app.show(undefined); go(placeOf(note))
    }
  }

  // Taking away

  private drop(which: (s: Standing) => boolean) { for (const [k, s] of this.standing) if (which(s)) { this.standing.delete(k); s.shown.close() } }
  /** Answered, here or on another device. */
  private over() { this.drop(s => !!s.note.entry && !this.waits.has(s.note.entry) && Date.now() - s.since > SETTLE) }
  /** An answer read on another device: its chat was marked as unread, and isn't any more. */
  private read() {
    if (this.app.link.state === "out") return this.drop(() => true)
    for (const s of this.standing.values()) if (s.note.chat && !s.note.task && !s.note.entry) {
      const unread = !!this.app.list?.row(s.note.chat)?.unread
      if (unread) s.unread = true
      else if (s.unread) this.drop(x => x === s)
    }
  }
  private saw(eyes: string) { this.drop(s => sees(eyes, s.note)) }

  /** What's before the person's eyes in this tab, told to the others. */
  private look() {
    const eyes = this.sub && !document.hidden && document.hasFocus() ? EYES + (wide().matches ? "1 " : "0 ") + location.hash : ""
    if (eyes === this.eyes) return
    this.eyes = eyes
    this.shut()
    if (!eyes) return
    const over = new Promise<void>(r => { this.shut = r })
    navigator.locks.request(eyes, { mode: "shared" }, () => over)
    this.saw(eyes); this.tabs?.postMessage(eyes)
  }
}

const wide = () => matchMedia("(min-width: 1240px)")
/** An app has them from the start, as the others; a browser once they're asked for. */
const chosen = () => { try { const c = localStorage.getItem(CHOSEN); return shell ? c !== "off" : c === "on" } catch { return false } }
const sees = (eyes: string, n: Note) => inSight(routeOf(eyes.slice(EYES.length + 2)), eyes[EYES.length] === "1", n)

/** Once the chat is there, to what one asked to be shown of it; `away`: it isn't in what's here of the chat. */
export function toItem(item: string, href: string, away: () => void, tries = 30) {
  if (location.hash !== href) { if (tries > 20) setTimeout(() => toItem(item, href, away, tries - 1), 100); return } // gone back to, it opens a moment later
  const e = document.getElementById("r-" + item), f = e?.closest(".feed")
  if (!e || !f) { if (tries > 0) setTimeout(() => toItem(item, href, away, tries - 1), 100); else away(); return }
  if (e.getBoundingClientRect().top < f.getBoundingClientRect().top) e.scrollIntoView({ block: "start" })
  e.classList.add("lit"); setTimeout(() => e.classList.remove("lit"), 2000)
}
