import { useEffect, useState } from "react"
import type { OpenChat } from "../app.ts"
import { engineName, running as engineRun } from "../model/agents.ts"
import { isGone, type MadeThing, madeStands, madeTitle } from "../model/made.ts"
import { capital, tr } from "../model/language.ts"
import type { ModelPick } from "../model/models.ts"
import { limitTitle, limitWords, type Move, movesFor, waysOf } from "../model/queue.ts"
import { doer, type Todo } from "../model/tasks.ts"
import { Icon, type Sign } from "./icons.tsx"
import { PanelHead } from "./tasks.tsx"
import { Panel, Sure } from "./parts.tsx"
import { useApp, useWatched } from "./use.ts"

// Parts of a task's page that few tasks have: what it made, the limit it waits for, how it's to be done.

const madeSign = (m: MadeThing): Sign => m.kind === "simulator" ? "phone" : m.kind === "vm" ? "laptop" : m.kind === "process" ? "gear" : m.kind === "elsewhere" ? "cloud" : "parcel"

/** What's still there, each with why; what's removed, in one line (TaskMade.swift). */
export function MadeThings({ t }: { t: Todo }) {
  const gone = t.made!.filter(isGone)
  return <div className="made"><div className="small muted strong">{tr("Made outside the project", "Создано вне проекта")}</div>
    {t.made!.filter(m => !isGone(m)).map(m => <div key={m.kind + " " + m.id}><Icon of={madeSign(m)} size={15} color="var(--muted)" /><div><div className="clamp2">{capital(madeTitle(m))}</div><small className="muted">{madeStands(m, !!t.done)}</small></div></div>)}
    {gone.length > 0 && <div><Icon of="check" size={14} color="var(--accent)" /><div><div>{tr("Removed", "Убрано")}</div><small className="muted">{gone.map(madeTitle).join(", ")}</small></div></div>}</div>
}

/** Its agent's limit ran out, or is kept for the chats: why, till when, and who else can go on from the same place, with this task alone. */
export function Limited({ t, open, asks, start, busy }: { t: Todo; open: OpenChat; /** What's to be told before it goes over. */ asks(p: ModelPick): string[]; start(): void; busy: boolean }) {
  const app = useWatched(useApp()), others = movesFor(t, app.list?.rest.moves), [sure, ask] = useState<Move>(), kept = t.spare !== undefined || !!t.pace
  const go = (m: Move) => { ask(undefined); open.change(t.id, { model: m.model || "default", effort: "" }) }, name = (m: Move) => engineName[engineRun(m.model)]
  return <div className="card left limited"><div><b>{limitTitle(t)}</b><div className="small muted">{limitWords(t, others.length > 0)}</div></div>
    {kept && !t.go && <div className="over-to"><button disabled={busy} onClick={start}><b>{t.running ? tr("Go on now", "Продолжить сейчас") : tr("Start now", "Начать сейчас")}</b></button></div>}
    {others.length > 0 && <><div className="small muted">{tr("Go on from here with", "Продолжить отсюда на")}</div>
      <div className="over-to">{others.map(m => <button key={m.model} onClick={() => asks({ model: m.model, effort: "" }).length ? ask(m) : go(m)}><b>{name(m)}</b>{m.name !== name(m) && <span className="muted">{m.name}</span>}</button>)}</div></>}
    {sure && <Sure title={tr(`Go on with ${name(sure)}?`, `Продолжить на ${name(sure)}?`)} words={asks({ model: sure.model, effort: "" }).join(" ")} yes={tr("Go on", "Продолжить")} no={tr("Cancel", "Отмена")} main onYes={() => go(sure)} onNo={() => ask(undefined)} />}</div>
}

/** How one that hasn't begun is to be done: behind an item of the page's menu, since each needs a word of explanation (TaskWays.swift). */
export function WaysPanel({ t, open, close }: { t: Todo; open: OpenChat; close(): void }) {
  const chat = useWatched(open.model), ways = waysOf(t, chat.todos.rows, chat.meta.auto), none = !ways.length, title = tr("How to do it", "Как выполнять"), after = t.follows && t.continues?.key
  useEffect(() => { if (none) close() }, [none]) // begun meanwhile, or deleted
  const row = (name: string, note: string, on: boolean, set: (on: boolean) => void) => <label className="switch"><span><b>{name}</b><small className="muted">{note}</small></span><input type="checkbox" role="switch" checked={on} onChange={e => set(e.target.checked)} /></label>
  return <Panel close={close} label={title}><div className="tasks-panel ways"><PanelHead title={title} close={close} />
    {ways.includes("follows") && row(tr("Continues the previous one", "Продолжает предыдущую"), after ? tr(`After ${after}, in the same chat`, `После ${after}, в том же чате`) : tr("Begins after it, in the same chat", "Начнётся после неё, в том же чате"), !!t.follows, follows => open.change(t.id, { follows }))}
    {ways.includes("readonly") && row(tr("Changes no files", "Не меняет файлы"), t.readonly ? tr(`${doer(t)} can't write in the project`, `Писать в проект ${doer(t)} не может`) : tr("Then it needn't wait for its turn", "Тогда ей не нужно ждать очереди"), !!t.readonly, readonly => open.change(t.id, { readonly }))}
    {ways.includes("alone") && row(tr("Goes alone", "Идёт одна"), tr("Others that change files wait meanwhile", "Другие, что меняют файлы, ждут её конца"), !!t.alone, alone => open.change(t.id, { alone }))}
  </div></Panel>
}
