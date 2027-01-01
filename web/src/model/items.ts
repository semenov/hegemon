import { own, saidMessage, tr } from "./language.ts"
import type { Queue, QuestionPicture } from "./inbox.ts"
import { moment, type Ms } from "./times.ts"
import type { Todo } from "./tasks.ts"

// What a chat is made of, as the computer sends it (docs/protocol.md, Types), under the names it has there. Only the fields something here shows.

export type FileRef = { name: string; size?: number }
/** What a tool left running: running, then completed, failed, killed (the agent stopped it) or stopped (the agent itself went away). */
export type Background = { task?: string; status?: string; type?: string; summary?: string; tokens?: number; steps?: number }
export type BgTask = { task?: string; type?: string; description?: string; start?: number; last?: string; then?: string }
export type NewsLine = { what: string; key?: string; title?: string; project?: string; how?: string; text?: string }
/** Who wrote it; the server tells it, never the text itself. */
export type Author = { kind: string; name?: string; engine?: string; key?: string }

export type Item = {
  id: string; kind: string; text?: string; state?: string; ts?: string
  images?: string[]; files?: FileRef[]; secrets?: string[]
  /** The agent hasn't read it, and the computer can take it back. */ takeable?: boolean
  role?: string; from?: string; by?: Author; news?: NewsLine[]; re?: string
  tool?: string; tool_id?: string; input?: any; input_raw?: string; title?: string; title_ru?: string; result?: string; pictures?: number; bg?: Background
  parent?: string; fold?: string; request_id?: string; answer?: string
  duration_ms?: number; cost_usd?: number; turns?: number; error?: string; signin?: string; until?: number; about?: string
  /** A limit broke the answer off; the chat goes on by itself at `goes_on`, in unix seconds. */ limit?: boolean; goes_on?: number
  /** The server's end broke the answer off; a tap has it go on. */ cut?: boolean
  summary?: string; auto?: boolean; chat?: string; todo?: Todo
  question?: string; replies?: string[]; tail?: string; settled?: string
}

export type ChatState = { status: string; activity?: string; activity_ru?: string; turn_start?: string; compacting?: boolean; own?: boolean; background?: BgTask[] }
/** A question the person hasn't answered; `id` is the item that ends with it. */
export type OpenQuestion = { id: string; text?: string; replies?: string[]; pictures?: QuestionPicture[] }
export type ChatMeta = { id: string; pinned?: boolean; archived?: boolean; holds?: boolean; project: string; title: string; engine?: string; model?: string; model_id?: string; effort?: string; questions?: OpenQuestion[]; auto?: Queue; /** How big the conversation is, and of how much; what it has cost, its answers, its first moment in unix seconds. */ context_tokens?: number; context_window?: number; session_cost?: number; session_turns?: number; session_since?: number; /** What every task of the project is told. */ task_rules?: string }

const known = new Set(["user", "text", "thinking", "tool", "ask", "notice", "turn", "compact", "fresh", "task"])
let unreadable = 0

/** An item, whatever came: of one that can't be read, what can be. */
export function readItem(e: any): Item {
  const text = (k: string) => typeof e?.[k] === "string" ? e[k] as string : undefined
  const words = ["text", "state", "ts", "role", "tool", "parent", "fold", "error", "answer", "result"]
  if (e && text("id") !== undefined && text("kind") !== undefined && words.every(k => e[k] == null || typeof e[k] === "string")
    && ["images", "files", "news", "replies"].every(k => e[k] == null || Array.isArray(e[k]))) return e
  const quiet = text("kind") === "turn" && text("state") === "quiet"
  return { id: text("id") ?? `unreadable-${++unreadable}`, kind: quiet ? "turn" : "unreadable", text: text("text"), state: quiet ? "quiet" : undefined, ts: text("ts"), parent: text("parent"), fold: text("fold") }
}

export const timeOf = (it: Item): Ms | undefined => moment(it.ts)
/** A task's question to this chat. */
export const asksChat = (it: Item) => it.kind === "user" && it.role === "question"
export const isNews = (it: Item) => it.kind === "user" && it.role === "news"
/** What the app says to an agent by itself, to have it go on. */
export const isNudge = (it: Item) => it.kind === "user" && it.role === "nudge"
/** Whatever isn't the person's: another agent's words, a program's. */
export const isLetter = (it: Item) => it.kind === "user" && !!it.role && it.role !== "user" && !isNews(it) && !isNudge(it)
export const isQuiet = (it: Item) => it.kind === "turn" && it.state === "quiet"
/** It waits for a yes or an answer; one the agent no longer waits over holds till it's decided. */
export const asksNow = (it: Item) => it.state === "pending" || it.state === "held"
export const isUnknown = (it: Item) => !known.has(it.kind)
export const hasId = (it: Item) => !it.id.startsWith("unreadable-")
/** It hasn't got to the agent yet. */
export const onItsWay = (it: Item) => it.state === "queued" || it.state === "sending"

const asObject = (x: any): any => x && typeof x === "object" && !Array.isArray(x) ? x : undefined
/** The tool's own JSON, also while it's being written. */
export const given = (it: Item): any => asObject(it.input) ?? partialJson(it.input_raw)
export const str = (o: any, k: string): string => typeof o?.[k] === "string" ? o[k] : ""

/** An object that's still being written: what has come of it, with what's open closed. */
export function partialJson(raw?: string): any {
  if (!raw) return undefined
  const read = (s: string) => { try { return asObject(JSON.parse(s)) } catch { return undefined } }
  const whole = read(raw)
  if (whole) return whole
  const stack: string[] = []
  let inString = false, escaped = false
  for (const c of raw) {
    if (inString) { if (escaped) escaped = false; else if (c === "\\") escaped = true; else if (c === '"') inString = false }
    else if (c === '"') inString = true
    else if (c === "{") stack.push("}")
    else if (c === "[") stack.push("]")
    else if (c === "}" || c === "]") stack.pop()
  }
  let s = escaped ? raw.slice(0, -1) : raw
  if (inString) s = s.replace(/\\u[0-9a-fA-F]{0,3}$/, "") + '"' // a letter cut in its middle
  const t = s.trimEnd()
  if (t.endsWith(",")) s = t.slice(0, -1); else if (t.endsWith(":")) s = t + " null"
  return read(s + stack.reverse().join(""))
}

export const engineTitle = (tag?: string | null): string => engines[tag ?? ""] ?? "Claude"
export const engineOf = (tag?: string | null): string | undefined => engines[tag ?? ""]
const engines: Record<string, string> = { claude: "Claude", codex: "Codex", opencode: "OpenCode", antigravity: "Antigravity" }

/** "You", "Claude", "hegemon project chat"; `here`: the project whose page it is, not to be named again. */
export function authorWords(a: Author, here?: string): string {
  const there = a.name && a.name !== here ? a.name : undefined, agent = engineTitle(a.engine)
  switch (a.kind) {
    case "user": return tr("You", "Вы")
    case "agent": return tr(`${agent} in the task`, `${agent} в задаче`)
    case "topic": return agent
    case "chat": return there ? tr(`${there} project chat`, `Чат проекта ${there}`) : tr("Project chat", "Чат проекта")
    case "hq": return tr("General chat", "Общий чат")
    case "task": return a.key ? tr(`Task ${a.key}`, `Задача ${a.key}`) : tr("Another task", "Другая задача")
    case "project": return there ? tr(`Agent of ${there}`, `Агент из ${there}`) : tr("Another project", "Другой проект")
    case "program": return there ? tr(`Program ${there}`, `Программа ${there}`) : tr("A program", "Программа")
    case "app": return "Lunokod"
    default: return tr("Author not known", "Автор неизвестен")
  }
}

export const isBusy = (s: { status: string }) => s.status !== "idle"
/** It's at work for the person: only then the chat's end says so, and the chat goes along. */
export const works = (s: ChatState) => isBusy(s) && !s.own
export const stateWords = (s: ChatState) => s.activity ? own(s.activity, s.activity_ru) : undefined
export const bgName = (b: BgTask) => b.description || (b.type === "agent" ? tr("Agent", "Агент") : tr("Command", "Команда"))
export const exitCode = (b: Background) => { const m = /exit code (-?\d+)/.exec(b.summary ?? ""); return m ? +m[1] : undefined }
export const bgFailed = (b: Background) => b.status === "failed" || (exitCode(b) ?? 0) !== 0

export const generalName = () => tr("General chat", "Общий чат")
/** What a chat is called: its project, a topic's own title, or the one over all. */
export const chatName = (c: { project: string; title: string }) => !c.project ? generalName() : c.project.startsWith("topic/") ? saidMessage(c.title) : c.project
