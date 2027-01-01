import { useEffect } from "react"
import { goBack, type Route } from "../app.ts"
import { isBusy } from "../model/items.ts"
import { tr } from "../model/language.ts"
import { doer, standing, stateName, statusOf, taskName } from "../model/tasks.ts"
import { Feed } from "./feed.tsx"
import { Icon } from "./icons.tsx"
import { type Act, MenuPress } from "./menu.tsx"
import { IconPress, TaskNumber } from "./parts.tsx"
import { Words } from "./prose.tsx"
import { copyNumber, stopAct, useTask } from "./task.tsx"
import { stageSign, tint } from "./tasks.tsx"
import { ChatContext, useWatched, useWide } from "./use.ts"

/** A task's conversation as a chat, live while the agent is at it, only to read: one writes on the task's page. As TaskSessionView in TaskSession.swift. */
export function TalkPane({ id }: { id: string }) {
  const { app, chat, t } = useTask(id), room = useWide(800), page: Route = { at: "task", chat: chat.id, task: id }, to = () => goBack(page)
  const open = app.talkOf(chat.id, id, t?.room), ready = !!t || chat.loaded, talk = useWatched(open.model)
  // One from before rooms is known for that only once the task is here
  useEffect(() => { if (ready) return open.open() }, [open, ready])
  const acts = (): Act[] => t ? [{ name: tr("About the task", "О задаче"), of: "info", go: to }, ...(isBusy(talk.state) || t.merge === "waits" ? stopAct(app, chat, t) : []), ...copyNumber(t)] : []
  const name = t ? <Words of={taskName(t)} /> : tr("Task's chat", "Чат задачи"), stands = t && <span className="cut stands" style={{ color: tint(t) }}><Icon of={stageSign[standing(t)]} size={11} />{stateName(t)}{t.key && <> <span className="muted">·</span> <TaskNumber of={t.key} still /></>}</span>
  const back = <IconPress of="left" label={tr("Back", "Назад")} onClick={to} />, more = t ? <MenuPress acts={acts} /> : <span className="icon-press" />
  return <section className="pane side talk-pane">
    {room ? <header>{back}<div className="head-name"><h1 className="cut">{name}</h1>{stands && <span className="small">{stands}</span>}</div>{more}</header>
      : <header className="middle-head">{back}<div className="head-room"><button className="capsule" onClick={to}><h1 className="cut">{name}</h1>{stands}</button></div>{more}</header>}
    <ChatContext value={open}><Feed key={talk.id} open={open} reply={t && statusOf(t) !== "cancelled" ? `${chat.id} ${id}` : ""} none={tr("The conversation isn't in the project's chat any more.", "В чате проекта этого разговора больше нет.")} /></ChatContext>
    {t && statusOf(t) !== "cancelled" && <div className="task-float"><button onClick={to}><Icon of="bubble" size={17} color="var(--violet)" />{tr(`Write to ${doer(t)}`, `Написать ${doer(t)}`)}</button></div>}
  </section>
}
