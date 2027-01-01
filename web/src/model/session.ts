import type { Engine } from "./agents.ts"
import { type ChatMeta, engineTitle } from "./items.ts"
import { many, tongue, tr } from "./language.ts"
import { clock, dayLabel, dollars, type Ms, sameDay } from "./times.ts"

// How big a chat's conversation is and what it has cost, for its head and its panel (SessionSheet.swift, ChatBar.swift).

/** By tokens, not by the share of the window: every step of an answer reads all of it again. */
const bounds = [100_000, 250_000, 500_000]
export const contextLevel = (tokens: number) => bounds.filter(b => tokens >= b).length
const colors = ["var(--green)", "var(--link)", "var(--yellow)", "var(--red)"]
export const contextColor = (tokens: number) => colors[contextLevel(tokens)]
/** In the head the lightest is mint, as in the app. */
export const headColor = (tokens: number) => contextLevel(tokens) === 0 ? "var(--accent)" : contextColor(tokens)
/** "64k" in the head; nothing until the first answer has told it. */
export const headSize = (m: ChatMeta) => m.context_tokens ? `${Math.floor((m.context_tokens + 500) / 1000)}k` : undefined

function contextNote(tokens: number): string {
  switch (contextLevel(tokens)) {
    case 0: return tr("Light: each step is cheap", "Лёгкий: каждый шаг стоит мало")
    case 1: return tr("Medium: each step reads it all again, so costs more of your limits", "Средний: каждый шаг перечитывает всё заново и тратит больше лимита")
    case 2: return tr("Heavy: steps eat into your limits fast. Compact soon", "Тяжёлый: шаги быстро съедают лимит. Скоро пора сжать")
    default: return tr("Very heavy: each step costs several times more. Compact or start fresh", "Очень тяжёлый: каждый шаг стоит в разы больше. Сожмите или начните заново")
  }
}
/** 850, 64k, 200k, 1M, 1.5M */
export const tokenWords = (n: number) => n >= 1_000_000 ? `${(n / 1_000_000).toFixed(1).replace(/\.0$/, "")}M` : n >= 1000 ? `${Math.floor(n / 1000)}k` : `${n}`

/** `marks`: where the next level begins, as parts of the window. */
export type ContextWords = { value: string; part: number; color: string; note: string; marks: number[] }
export function contextWords(m: ChatMeta): ContextWords {
  const n = m.context_tokens, w = m.context_window, agent = engineTitle(m.engine)
  return {
    value: !n ? "—" : w ? tokenWords(n) + tr(" of ", " из ") + tokenWords(w) : tokenWords(n) + tr(" tokens", " токенов"),
    part: n && w ? Math.min(1, n / w) : 0, color: contextColor(n ?? 0), marks: w ? bounds.map(b => b / w).filter(x => x < 1) : [],
    note: n ? contextNote(n) : tr(`Known after ${agent}'s next answer`, `Станет известно после следующего ответа ${agent}`),
  }
}

/** What Claude says the conversation has cost; the others name no price. */
export const costOf = (m: ChatMeta) => (m.engine ?? "claude") === "claude" && m.session_cost ? "≈ " + dollars(m.session_cost) : ""
export function costNote(m: ChatMeta, now: Ms): string {
  const n = m.session_turns ?? 0, parts = [tr(n === 1 ? "1 answer" : `${n} answers`, many(n, "ответ", "ответа", "ответов"))]
  if (m.session_since) {
    const at = m.session_since * 1000, label = dayLabel(at, now), day = label === tr("Yesterday", "Вчера") ? tr("yesterday", "вчера") : ["en", "de"].includes(tongue) ? label : label.slice(0, 1).toLowerCase() + label.slice(1)
    parts.push(tr("since ", "начало: ") + (sameDay(at, now) ? "" : day + ", ") + clock(at))
  }
  return [...parts, covered((m.engine ?? "claude") as Engine, m.session_cost ?? 0)].join(" · ")
}
function covered(e: Engine, cost: number): string {
  switch (e) {
    case "codex": return tr("your ChatGPT plan covers it", "входит в вашу подписку ChatGPT")
    case "antigravity": return tr("your Google account covers it", "входит в ваш аккаунт Google")
    case "opencode": return tr("your OpenCode Go plan covers it", "входит в подписку OpenCode Go")
    default: return cost > 0 ? tr("at API prices, your plan covers it", "по ценам API, входит в вашу подписку") : tr("your plan covers it", "входит в вашу подписку")
  }
}
