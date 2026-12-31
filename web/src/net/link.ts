import type { Dial, Obj, Welcome, Wire } from "./wire.ts"

// Requests, subscriptions and connecting anew, over whatever wire there is (docs/protocol.md, Requests).

/** What the computer said no with, or why there's no answer (`status` 0: the connection broke, so it isn't known whether it was done). */
export class CallError extends Error {
  status: number
  code: string
  constructor(status: number, message: string, code = "") { super(message); this.status = status; this.code = code }
  get lost() { return this.status === 0 }
}

export type State = "connecting" | "online" | "offline" | "out" | "ticket"

type Ask = { m: Obj; repeat: boolean; run: string; ok(b: any): void; no(e: CallError): void; timer?: ReturnType<typeof setTimeout> }
type Sub = { path: string; body(): Obj; hear(m: Obj): void; refused(e: CallError): void }

const LOST = "the connection broke"

export class Link {
  state: State = "connecting"
  welcome: Welcome | undefined
  /** The way is there, but the computer isn't: it sleeps, or Lunokod isn't running on it. */
  asleep = false
  /** Whoever wants to know that `state` has changed. */
  onState: () => void = () => {}
  private readonly dial: Dial
  private wire: Wire | undefined
  private asks = new Map<number, Ask>()
  private subs = new Map<string, Sub>()
  private n = 0
  private tries = 0
  private again: ReturnType<typeof setTimeout> | undefined

  constructor(dial: Dial) { this.dial = dial }

  start() {
    clearTimeout(this.again)
    this.wire?.close()
    let mine = true
    this.wire = this.dial({
      welcome: w => { if (mine) this.met(w) },
      message: m => { if (mine) this.hear(m) },
      closed: why => {
        if (!mine) return
        mine = false; this.wire = undefined
        for (const [id, a] of this.asks) if (!a.repeat) { this.asks.delete(id); clearTimeout(a.timer); a.no(new CallError(0, LOST)) }
        if (why === "out" || why === "ticket") return this.set(why)
        const other = this.asleep !== (why === "asleep")
        this.asleep = why === "asleep"
        this.set(this.tries > 0 || this.asleep ? "offline" : "connecting")
        if (other) this.onState()
        // A page nobody looks at doesn't knock all day; looked at again, it's connected at once (hurry)
        const wait = Math.min(300 * 2 ** this.tries++, typeof document !== "undefined" && document.hidden ? 60_000 : 5000)
        this.again = setTimeout(() => this.start(), wait * (0.7 + Math.random() * 0.6))
      },
    })
  }

  /** Now, not when its turn comes: the page is looked at again, or the person asks for it. */
  hurry() { if (this.state === "offline" || this.state === "connecting" && this.wire === undefined) { this.tries = 1; this.start() } }
  retry() { this.tries = 0; this.set("connecting"); this.start() }

  private set(s: State) { if (s !== this.state) { this.state = s; this.onState() } }

  private met(w: Welcome) {
    this.tries = 0; this.asleep = false
    this.welcome = w
    this.set("online")
    this.onState()
    for (const s of this.subs.values()) this.subscribe(s)
    // The computer keeps the answers by their `key`, but only as long as it's the same run of it
    for (const [id, a] of this.asks) {
      if (a.m.method === "GET" || a.m.body?.client_id || a.run === w.run) this.wire?.send(a.m)
      else { this.asks.delete(id); clearTimeout(a.timer); a.no(new CallError(0, LOST)) }
    }
  }

  private hear(m: Obj) {
    if (m.id !== undefined && m.status !== undefined) {
      const a = this.asks.get(m.id)
      if (!a) return
      this.asks.delete(m.id); clearTimeout(a.timer)
      if (m.status >= 200 && m.status < 300) a.ok(m.body)
      else a.no(new CallError(m.status, m.body?.error ?? String(m.status), m.body?.code))
      return
    }
    this.subs.get(m.chat ? "/chats/" + m.chat : m.t === "list" || m.t === "list+" ? "/chats" : m.t === "notes" ? "/notes" : "")?.hear(m)
  }

  /** `repeat`: sent again after a break, until its time is over. Off for what's better said to have failed at once. */
  call(method: string, path: string, body?: Obj, o: { timeout?: number; repeat?: boolean } = {}): Promise<any> {
    return new Promise((ok, no) => {
      const id = ++this.n
      const m: Obj = { id, method, path }
      if (body) m.body = body
      if (method !== "GET") m.key = crypto.randomUUID()
      const timer = setTimeout(() => { this.asks.delete(id); no(new CallError(0, "no answer")) }, o.timeout ?? 30_000)
      this.asks.set(id, { m, repeat: o.repeat ?? true, run: this.welcome?.run ?? "", ok, no, timer })
      if (this.state === "online") this.wire?.send(m)
    })
  }

  private subscribe(s: Sub) {
    if (this.state !== "online") return
    const id = ++this.n
    this.asks.set(id, { m: {}, repeat: false, run: "", ok: () => {}, no: e => { if (!e.lost && this.subs.get(s.path) === s) s.refused(e) } })
    this.wire?.send({ id, method: "SUB", path: s.path, body: s.body() })
  }

  /** Whatever comes for `path` goes to `hear`, also after a break. `anew`: the whole has to come again. */
  sub(path: string, body: () => Obj, hear: (m: Obj) => void, refused: (e: CallError) => void = () => {}): { anew(): void; stop(): void } {
    const s: Sub = { path, body, hear, refused }
    this.subs.set(path, s)
    this.subscribe(s)
    return {
      anew: () => this.subscribe(s),
      stop: () => {
        if (this.subs.get(path) !== s) return
        this.subs.delete(path)
        if (this.state === "online") this.wire?.send({ id: ++this.n, method: "UNSUB", path })
      },
    }
  }
}
