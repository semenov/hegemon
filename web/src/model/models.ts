import { type Agent, type Engine, engineName, googleKeeps, running } from "./agents.ts"
import type { Chat } from "./chat.ts"
import { works } from "./items.ts"
import { tr } from "./language.ts"

// The models to choose from, and what's asked before a chat goes over to another agent (Models.kt, SwitchSheet.swift; docs/engines.md).

/** A model and how hard it thinks, as chosen: "" is the default model, and the model's usual level. */
export type ModelPick = { model: string; effort: string }
export const samePick = (a: ModelPick, b: ModelPick) => a.model === b.model && a.effort === b.effort
/** `model`: Antigravity has a model for each level. */
export type Level = { id: string; model?: string }
/** GET /api/models. `value` "default" is none; `overflow`: an older one, not offered; `level`: its usual one. */
export type ModelInfo = { value: string; resolvedModel?: string; displayName: string; description?: string; overflow?: boolean; levels?: Level[]; level?: string }

const holds = (m: ModelInfo, model: string) => m.value === (model || "default") || !!m.levels?.some(l => l.model === model)
export const modelOf = (all: ModelInfo[], model: string) => all.find(m => holds(m, model))
/** The level it's at with that choice: the one chosen, else its usual; "" isn't known. */
export const effortOf = (m: ModelInfo, p: ModelPick) => m.levels?.find(l => l.model && l.model === p.model)?.id ?? (m.levels?.some(l => l.id === p.effort) ? p.effort : m.level ?? "")
/** The choice of it at a level, "" for its usual; one it hasn't is its usual too. */
export function pickOf(m: ModelInfo, effort: string): ModelPick {
  const l = m.levels?.find(l => l.id === effort)
  return l?.model ? { model: l.model, effort: "" } : { model: m.value === "default" ? "" : m.value, effort: l?.id ?? "" }
}
/** A line under its name: OpenCode's prices per million; of Claude's only what Default is. */
export function modelNote(m: ModelInfo): string | undefined {
  if (!m.description) return
  if (running(m.value) === "opencode") { const p = m.description.match(/\$[0-9.]+/g) ?? []; return p.length === 2 ? tr(`${p[0]} in · ${p[1]} out`, `${p[0]} вход · ${p[1]} выход`) : m.description }
  return m.value === "default" ? m.description.split(" · ")[0] : undefined
}
/** The agents' own words for the levels, the same in every language. */
export const effortName = (id: string) => id === "none" ? tr("Off", "Выкл") : id === "xhigh" ? "XHigh" : id.slice(0, 1).toUpperCase() + id.slice(1)
/** The level to show with a choice, "" where it isn't known. */
export const levelOf = (all: ModelInfo[], p: ModelPick) => { const m = modelOf(all, p.model); return m ? effortOf(m, p) : p.effort }

/** claude-opus-5-5 → Opus 5.5 */
function parse(id: string): string {
  const parts = id.replace("claude-", "").split("-").filter(Boolean), name = parts[0] ?? ""
  return [name.slice(0, 1).toUpperCase() + name.slice(1), parts.slice(1, 3).filter(p => /^\d{1,2}$/.test(p)).join(".")].filter(Boolean).join(" ") || id
}
/** The model the agent said it runs (`id`), else the one chosen, by the list; the default is what it is now. */
export function modelLabel(all: ModelInfo[], chosen: string, id?: string): string {
  const named = all.filter(m => m.value !== "default"), e = running(chosen), raw = e === "codex" || e === "antigravity"
  if (id) return named.find(m => m.resolvedModel === id || holds(m, `ag:${id}`))?.displayName ?? (raw ? id : parse(id))
  if (!chosen || chosen === "default") {
    const none = modelOf(all, ""), now = none?.resolvedModel
    return now && named.find(m => m.resolvedModel === now)?.displayName || none && modelNote(none) || tr("Default", "По умолчанию")
  }
  return modelOf(all, chosen)?.displayName ?? (raw ? chosen.slice(3) : chosen.startsWith("claude-") ? parse(chosen) : chosen.slice(0, 1).toUpperCase() + chosen.slice(1))
}
/** What tells a model from its neighbors, in one word, where there's no room: "DeepSeek V4.1 Flash" → "Flash", "Opus 5.6" → "Opus" (Models.swift). */
export function shortModel(name: string): string {
  const whole = name.replace(/ \([^()]*\)$/, ""), words = whole.split(" ").filter(Boolean), last = words.at(-1) ?? "", big = (w: string) => /^\p{Lu}/u.test(w)
  if (words.length < 2 || /^\p{Ll}/u.test(last)) return whole // "По умолчанию"
  return words.filter(w => big(w) && !/\d/.test(w)).at(-1) ?? whole
}
/** A model by the name the statistics have for it. */
export function modelName(all: ModelInfo[] | undefined, value: string): string {
  const m = all?.find(m => m.value !== "default" && (m.resolvedModel === value || m.value.endsWith(`:${value}`) || m.levels?.some(l => l.model?.endsWith(`:${value}`))))
  return m?.displayName ?? (value.startsWith("claude-") ? parse(value) : value)
}

/** The agent's models, by whose limit they go; none of an agent that isn't on the computer. */
export function offered(all: ModelInfo[], agents: Agent[], e: Engine): { title: string; models: ModelInfo[] }[] {
  const mine = agents.find(a => a.engine === e)?.state === "absent" ? [] : all.filter(m => running(m.value) === e && !m.overflow), gemini = (m: ModelInfo) => m.value.startsWith("ag:gemini")
  const parts = e === "opencode" ? [{ title: tr("Go subscription", "Подписка Go"), models: mine }]
    : e === "antigravity" ? [{ title: tr("Google keeps the conversations", "Google хранит разговоры"), models: mine.filter(gemini) }, { title: tr("Others, with a limit of their own", "Другие, со своим лимитом"), models: mine.filter(m => !gemini(m)) }]
    : [{ title: "", models: mine }]
  return parts.filter(p => p.models.length)
}

/** What has to be told before the chat goes over; nothing: it goes at once. `before`, `google`: what the person has gone over to already, on any device. */
export function switchAsks(chat: Chat, p: ModelPick, switched: { before?: boolean; google?: boolean }): string[] {
  const to = running(p.model)
  if (to === (chat.meta.engine ?? "claude")) return []
  const google = to === "antigravity" ? [googleKeeps()] : [], open = chat.todos.rows.filter(t => !t.done)
  const going = open.filter(t => !t.chosen), stay = open.length - going.length, left = (all?: unknown[]) => !!all?.length
  const ended = left(chat.state.background) || going.some(t => t.running && left(t.background)) ? [tr("What runs in the background is ended.", "То, что работает в фоне, остановится.")] : []
  if (switched.before) return [...ended, ...(switched.google ? [] : google)]
  const n = going.length, some: string[] = []
  if (n) some.push(tr(`The project's tasks go too (${n})`, `Задачи проекта перейдут тоже (${n})`) + (going.some(t => t.running) ? tr(", the one being done from where it is.", ", начатая — с того же места.") : "."))
  if (stay) some.push(tr(`Those you picked an agent for stay with it (${stay}).`, `Те, для которых вы сами выбрали агента, останутся у него (${stay}).`))
  return [
    tr("It gets this conversation: the latest messages whole, the earlier ones in short.", "Он получит этот разговор: последние сообщения целиком, более ранние коротко."),
    ...(works(chat.state) ? [tr("What's being done now is cut off, and it goes on from the same place.", "То, что делается сейчас, прервётся, и он продолжит с того же места.")] : []),
    ...ended, ...(some.length ? [some.join(" ")] : []), plan(to), ...google,
  ]
}
/** Whose limits it takes. */
function plan(e: Engine): string {
  switch (e) {
    case "claude": return tr("It uses your Claude plan.", "Расходуются лимиты вашей подписки Claude.")
    case "codex": return tr("It uses your ChatGPT plan.", "Расходуются лимиты вашей подписки ChatGPT.")
    case "opencode": return tr("It uses your OpenCode Go plan.", "Расходуются лимиты подписки OpenCode Go.")
    case "antigravity": return tr("It uses your Google account's limits.", "Расходуются лимиты вашего аккаунта Google.")
  }
}
export const engineLabel = (model: string) => engineName[running(model)]
