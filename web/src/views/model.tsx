import { useEffect, useRef, useState } from "react"
import { type OpenChat, why } from "../app.ts"
import { agentsOf, type Engine, engineName, engines, running } from "../model/agents.ts"
import { tr } from "../model/language.ts"
import { effortName, effortOf, levelOf, type ModelInfo, modelLabel, modelNote, modelOf, type ModelPick, offered, pickOf, samePick, switchAsks } from "../model/models.ts"
import { Icon } from "./icons.tsx"
import { Choices, Panel, Press } from "./parts.tsx"
import { useApp, useWatched } from "./use.ts"

/** What runs in the chat, in words, and how another is chosen. */
export type ChatPick = { now: ModelPick; agent: string; /** "Haiku 5.5" */ name: string; /** "Medium"; "" isn't known. */ level: string; words: string; ask(p: ModelPick): string[]; set(p: ModelPick): void }
/** Undefined until the models have come. */
export function useChatPick(open: OpenChat): ChatPick | undefined {
  const app = useWatched(useApp()), chat = useWatched(open.model), all = app.models, m = chat.meta
  if (!all || !chat.loaded) return
  const now: ModelPick = { model: m.model ?? "", effort: m.effort ?? "" }, id = levelOf(all, now), level = id && effortName(id), name = modelLabel(all, now.model, m.model_id)
  return {
    now, agent: engineName[running(now.model)], name, level, words: [name, level].filter(Boolean).join(" · "), ask: p => switchAsks(chat, p, app.list?.rest.switched ?? {}),
    set: async p => { try { await app.link.call("PATCH", `/api/chats/${chat.id}`, { ...p, go_on: running(p.model) !== (m.engine ?? "claude") }) } catch (e) { app.tell(why(e)) } },
  }
}
export const ChatModelPanel = ({ pick, close }: { pick: ChatPick; close(): void }) => <ModelPanel now={pick.now} begun ask={pick.ask} close={close} set={pick.set} />
/** The chat's model and level, in a wide chat's head; a click opens the choice. */
export const ChatModel = ({ pick, choose }: { pick: ChatPick; choose(): void }) =>
  <button className="chat-model line" aria-label={tr("Agent and model", "Агент и модель") + ": " + pick.words} onClick={choose}><span className="cut">{pick.words}</span><Icon of="down" size={10} /></button>

/**
 * Where a model is picked and how hard it thinks (ModelPanel.kt, ModelSheet.swift): the agents, an agent's models, the chosen one's levels, a button. What's picked
 * takes effect once, when the panel closes: each change leaves a line in the chat and goes to its tasks. But over to another agent only by the button (`begun`: it's
 * a chat that has one), and so whatever has a question to be answered first (`ask`), which comes in this same panel.
 */
export function ModelPanel({ now, begun, asChat, ask, close, set }: { now: ModelPick; begun?: boolean; /** Of a task: the chat's own, whatever that is; `on`: it's so now. */ asChat?: { pick: ModelPick; on: boolean; take(): void }; ask?(p: ModelPick): string[]; close(): void; set(p: ModelPick): void }) {
  const app = useApp(), all = app.models ?? [], agents = agentsOf(app.list?.rest ?? {}, Date.now()), own = running(now.model)
  const tabs = engines.filter(e => offered(all, agents, e).length > 0)
  const [tab, turn] = useState<Engine>(tabs.includes(own) ? own : tabs[0] ?? own), [picked, pick] = useState(now), [other, pickOther] = useState<ModelPick>(), [asking, setAsking] = useState(false), [like, asIt] = useState(!!asChat?.on)
  const elsewhere = !!begun && tab !== own, at = elsewhere ? other : picked, here = at && running(at.model) === tab ? at : undefined
  const parts = offered(all, agents, tab), chosen = !like && here && parts.flatMap(p => p.models).find(m => m === modelOf(all, here.model))
  const take = (p: ModelPick) => { asIt(false); if (elsewhere) pickOther(p); else pick(p) }
  const over = elsewhere && !!here, mine = like ? asChat!.pick : picked, moved = like !== !!asChat?.on || !like && !samePick(picked, now), goes = over ? here! : mine, change = over || !elsewhere && moved, lines = change ? ask?.(goes) ?? [] : []
  const done = (p: ModelPick) => { close(); if (like) { if (moved) asChat!.take() } else if (moved || !samePick(p, now)) set(p) }
  // Closed with a question not answered, it's as it was
  const left = () => { if (moved && !ask?.(mine).length) done(mine); else close() }
  if (asking) return <Panel close={() => setAsking(false)} label={tr("Switch to another agent?", "Сменить агента?")}><div className="sure"><h2>{tr("Switch to another agent?", "Сменить агента?")}</h2>
    <div className="from-to">{[now, goes].map((p, i) => <div key={i}>{i > 0 && <Icon of="right" size={15} color="var(--accent)" />}<span><small>{engineName[running(p.model)]}</small><b className={i ? "" : "muted"}>{modelLabel(all, p.model)}</b><small>{levelOf(all, p) && effortName(levelOf(all, p))}</small></span></div>)}</div>
    {lines.map(l => <p key={l}>{l}</p>)}
    <div className="presses"><Press onClick={() => setAsking(false)}>{tr("Cancel", "Отмена")}</Press><Press main onClick={() => done(goes)}>{tr("Switch", "Сменить")}</Press></div></div></Panel>
  // Another model of the same agent keeps the level, if it has it
  const level = here && chosen ? here.effort || (chosen.levels?.find(l => l.model && l.model === here.model)?.id ?? "") : ""
  return <Panel close={left} wide label={tr("Agent and model", "Агент и модель")}><div className="model-panel">
    {asChat && <div className="plate raised"><button className="plate-row" aria-pressed={like} onClick={() => asIt(true)}><span className="grow"><b>{tr("As the chat", "Как в чате")}</b><small>{[engineName[running(asChat.pick.model)], modelLabel(all, asChat.pick.model), levelOf(all, asChat.pick) && effortName(levelOf(all, asChat.pick)!)].filter(Boolean).join(" · ")}</small></span>{like && <Icon of="check" size={15} color="var(--accent)" />}</button></div>}
    {tabs.length > 1 && <Choices<Engine> all={tabs} picked={tab} name={e => engineName[e]} pick={turn} label={tr("Agent and model", "Агент и модель")} />}
    <div className="models" key={tab}>{parts.map(p => <section key={p.title}>{p.title && <h3>{p.title}</h3>}<div className="plate raised">{p.models.map(m => <ModelRow key={m.value} of={m} on={m === chosen} pick={() => take(pickOf(m, level))} />)}</div></section>)}</div>
    {chosen && here && !!chosen.levels?.length && <Levels of={chosen} now={here} take={e => take(pickOf(chosen, e))} />}
    <Press main={over} onClick={() => lines.length ? setAsking(true) : done(goes)}>{over ? tr(`Switch to ${engineName[tab]}`, `Сменить на ${engineName[tab]}`) + (lines.length ? "…" : "") : lines.length ? tr("Next", "Далее") : tr("Done", "Готово")}</Press>
  </div></Panel>
}

function ModelRow({ of, on, pick }: { of: ModelInfo; on: boolean; pick(): void }) {
  const ref = useRef<HTMLButtonElement>(null), note = modelNote(of)
  useEffect(() => { if (on) ref.current?.scrollIntoView({ block: "nearest" }) }, [on])
  return <button ref={ref} className="plate-row" aria-pressed={on} onClick={pick}><span className="grow"><b>{of.value === "default" ? tr("Default", "По умолчанию") : of.displayName}</b>{note && <small>{note}</small>}</span>{on && <Icon of="check" size={15} color="var(--accent)" />}</button>
}

function Levels({ of, now, take }: { of: ModelInfo; now: ModelPick; take(e: string): void }) {
  const at = effortOf(of, now), usual = of.level && effortName(of.level)
  // Where the usual one isn't known (OpenCode), it's a choice of its own
  return <section><h3 className="strong">{tr("Effort", "Уровень размышления")}</h3>
    <Choices small label={tr("Effort", "Уровень размышления")} all={[...(of.level === undefined ? [""] : []), ...of.levels!.map(l => l.id)]} picked={at} name={e => e ? effortName(e) : tr("Usual", "Обычный")} pick={take} />
    <p className="fine">{at === "ultra" ? tr("Ultra also gives parts of the work to several subagents at once. The limit goes fastest.", "Ultra ещё и раздаёт части работы нескольким субагентам сразу. Лимит уходит быстрее всего.")
      : (usual ? tr(`Usual for it: ${usual}. `, `Обычный для неё: ${usual}. `) : "") + tr("Higher thinks longer and uses more of the limit.", "Чем выше, тем дольше думает и больше тратит лимит.")}</p></section>
}
