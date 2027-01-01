import { useState } from "react"
import { go, hrefOf, type OpenChat } from "../app.ts"
import { agentsOf, chatPart, known, partTag, running, windowName } from "../model/agents.ts"
import { entryAsks, type InboxEntry } from "../model/inbox.ts"
import { engineTitle, isBusy, works } from "../model/items.ts"
import { saidMessage, tr, trc } from "../model/language.ts"
import { projectAbout } from "../model/lists.ts"
import { plain } from "../model/markdown.ts"
import { contextWords, costNote, costOf } from "../model/session.ts"
import { Icon } from "./icons.tsx"
import { type ChatPick } from "./model.tsx"
import { Panel, Press, Sure } from "./parts.tsx"
import { Doing, Quiet, renameNote } from "./project.tsx"
import { Working } from "./rows.tsx"
import { useApp, useNow, useWatched } from "./use.ts"

// What stands around a chat on a phone (ChatBar.swift, SessionSheet.swift, TaskList.swift): its panel, the ring of the limit, the questions over the field.

/**
 * The chat's own panel: how big the conversation is, what it has cost, and what can be done with it. Deleting it isn't for the page
 * (docs/web-app.md), so it isn't here.
 */
export function SessionPanel({ open, name, pick, model, close }: { open: OpenChat; name: string; pick?: ChatPick; /** To the choice of the model, in place of this. */ model(): void; close(): void }) {
  const app = useWatched(useApp()), chat = useWatched(open.model), m = chat.meta, now = useNow(60_000), c = contextWords(m), cost = costOf(m), agent = engineTitle(m.engine)
  const topic = m.project.startsWith("topic/"), about = topic ? "" : projectAbout(app.projects?.find(p => p.name === m.project)) ?? "", busy = isBusy(chat.state), [fresh, askFresh] = useState(false)
  const later = tr(`Once ${agent} stops`, `Когда ${agent} остановится`), place = { chat: { id: chat.id }, folder: m.project }
  return <Panel close={close} label={name}><div className="session">
    <div><h2>{name}</h2>{about && <p className="what-it-is">{saidMessage(about)}</p>}</div>
    {busy && !works(chat.state) && <div className="plate own-turn"><p>{tr("Busy by itself: news of the tasks, a command that has ended", "Занят сам: новости задач, закончилась команда")}</p><div className="line"><span className="grow"><Working state={chat.state} /></span><Press small onClick={() => open.act("interrupt")}>{tr("Stop", "Остановить")}</Press></div></div>}
    <div className="sums">
      <div><div className="line"><b>{tr("Context", "Контекст")}</b><span className="at-end muted">{c.value}</span></div>
        <div className="meter" aria-hidden>{c.part > 0 && <i style={{ width: `${c.part * 100}%`, background: c.color }} />}{c.marks.map(x => <s key={x} style={{ insetInlineStart: `${x * 100}%` }} />)}</div><p>{c.note}</p></div>
      <div><div className="line"><b>{tr("This conversation", "Этот разговор")}</b>{cost && <span className="at-end strong">{cost}</span>}</div><p className="faint">{costNote(m, now)}</p></div>
    </div>
    <div className="plate raised doings">
      {pick && <Doing of="chip" name={tr("Model", "Модель")} note={pick.agent + " · " + pick.words} opens press={model} />}
      <Doing of="search" name={tr("Search", "Поиск")} note={tr("In this whole chat, old messages too", "По всему чату, и по старым сообщениям")} press={() => { close(); go({ at: "search", chat: chat.id, q: "" }) }} />
      <Doing of="inward" name={tr("Compact", "Сжать")} note={busy ? tr(`Sums up the conversation once ${agent} is done`, `Перескажет разговор, когда ${agent} закончит`) : tr("Sums up the conversation so far", "Перескажет разговор до этого места")} press={() => { close(); open.send("/compact") }} />
      <Doing of="again" danger off={busy} name={tr("Start fresh", "Начать заново")} note={busy ? later : tr("A new conversation, the history stays", "Новый разговор, история останется")} press={() => askFresh(true)} />
      {m.project && <Doing of="pencil" off={busy && !topic} name={tr("Rename", "Переименовать")} note={topic ? tr("Its title in the list", "Название в списке") : busy ? later : renameNote(app, m.project, true)} press={() => { close(); app.ask({ rename: topic ? { name, chat: chat.id } : { name: m.project, project: m.project, chat: chat.id } }) }} />}
    </div>
    {m.project && !topic && <Quiet all={[
      { of: "pin", name: m.pinned ? tr("Unpin", "Открепить") : tr("Pin", "Закрепить"), press: () => { close(); app.place(place, { pinned: !m.pinned }) } },
      { of: "archive", name: m.archived ? tr("Unarchive", "Вернуть из архива") : tr("Archive", "В архив"), press: () => { close(); app.place(place, { archived: !m.archived }) } },
      { of: "info", name: tr("About the project", "О проекте"), press: () => { close(); app.ask({ about: m.project }) } }]} />}
    {fresh && <Sure title={tr("Start a new conversation?", "Начать новый разговор?")} words={trc(`${agent} forgets what was said here. The history stays, and the old conversation is kept on the Mac.`, `${agent} забудет всё, что здесь было сказано. История останется, прежний разговор сохранится на Маке.`)} yes={tr("Start fresh", "Начать заново")} no={tr("Cancel", "Отмена")} onNo={() => askFresh(false)} onYes={() => { close(); open.act("reset") }} />}
  </div></Panel>
}

/** How much of the limit is used that the chat's model goes by, along the button's edge; to all the limits. */
export function LimitRing({ open }: { open: OpenChat }) {
  const app = useWatched(useApp()), m = useWatched(open.model).meta, model = m.model ?? "", engine = running(model), now = useNow(30_000)
  const p = chatPart(agentsOf(app.list?.rest ?? {}, now), engine, model), n = p.of && known(p.of), c = { cx: 22, cy: 22, r: 20.5, fill: "none", strokeWidth: 2.5 }, of = n === undefined ? undefined : Math.round(n * 100), tag = of === undefined ? "" : partTag(p)
  return <a className="limit-ring glass" href={hrefOf({ at: "usage" })} aria-label={tr("Agents and usage", "Агенты и расход") + (of === undefined ? "" : `: ${of}%`) + (tag ? ", " + windowName(p.of!) : "")}>
    <svg viewBox="0 0 44 44" aria-hidden><circle {...c} stroke="rgb(236 236 238 / .14)" />{n !== undefined && <circle {...c} stroke={p.color} strokeLinecap="round" pathLength={100} strokeDasharray={`${Math.min(100, Math.max(3, n * 100))} 200`} transform="rotate(-90 22 22)" style={{ filter: `drop-shadow(0 0 2px ${p.color})` }} />}</svg>
    <span className={of === undefined ? "muted" : undefined}>{of === undefined ? "—" : <>{of}<small>%</small></>}{tag && <em>{tag}</em>}</span></a>
}

/** Where a question is: its task's page, or its place in the chat one is in. */
const toQuestion = (e: InboxEntry, here: string) => {
  if (!e.chat) return
  if (e.task) return go({ at: "task", chat: e.chat, task: e.task })
  const box = e.chat === here && e.item ? document.getElementById("r-" + e.item) : null
  if (box) box.scrollIntoView({ block: "center", behavior: "smooth" })
  else go(e.item ? { at: "found", chat: e.chat, q: "", item: e.item } : { at: "chat", chat: e.chat })
}
/** One leads to itself, several to their list. */
export const QuestionsPill = ({ all, here, list }: { all: InboxEntry[]; here: string; list(): void }) =>
  <button className="pill" aria-label={tr(`Questions: ${all.length}`, `Вопросы: ${all.length}`)} onClick={() => all.length === 1 ? toQuestion(all[0], here) : list()}><Icon of="ask" size={16} color="var(--attention)" /><span>{tr("Questions", "Вопросы")}</span><b>{all.length}</b></button>
export const QuestionsPanel = ({ all, here, close }: { all: InboxEntry[]; here: string; close(): void }) => <Panel close={close} label={tr("Questions", "Вопросы")}><div className="session"><h2>{tr("Questions", "Вопросы")}</h2>
  <div className="plate raised">{all.map(e => <button key={e.id} className="plate-row" onClick={() => { close(); toQuestion(e, here) }}><Icon of="ask" size={18} color="var(--attention)" /><span className="grow"><b className="clamp2">{plain(entryAsks(e)) || e.title}</b>{e.title && !!entryAsks(e) && <small className="cut">{e.title}</small>}</span><Icon of="right" size={12} color="var(--faint)" /></button>)}</div></div></Panel>
