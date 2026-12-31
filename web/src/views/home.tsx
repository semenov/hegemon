import { memo, type ReactNode, useState } from "react"
import { go, hrefOf, newId, type Route, why } from "../app.ts"
import { entryAsks, entryNeeds, entryPlace, type InboxEntry } from "../model/inbox.ts"
import { chatName, isBusy } from "../model/items.ts"
import { saidMessage, tr } from "../model/language.ts"
import { atWork, type ChatRow, doing, type Entry, homeOf, projectAbout } from "../model/lists.ts"
import { plain } from "../model/markdown.ts"
import { section, standing, type Todo, worksOf } from "../model/tasks.ts"
import { ago, type Ms, moment } from "../model/times.ts"
import { Composer } from "./composer.tsx"
import { FilesPill } from "./files.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { Beacon, connectionWords, Empty, IconPress } from "./parts.tsx"
import { stageColor, tasksWords } from "./tasks.tsx"
import { AgentsCard } from "./usage.tsx"
import { useApp, useNow, useWatched } from "./use.ts"

/** Everything there is: what waits, the tasks, the projects, the topics. Beside a chat, or a page of its own where it's narrow. */
export function Home({ route }: { route: Route }) {
  const app = useWatched(useApp()), now = useNow(30_000), list = app.list, state = app.link.state
  const at = "chat" in route ? route.chat : "", waiting = app.waiting
  const [rest, showRest] = useState(false), [archived, showArchived] = useState(false), [all, showAll] = useState(false)
  if (!list) return <nav className="pane home"><Top on={route.at === "settings" || route.at === "devices"} /><div className="wait"><span className="spinner big" /></div></nav>
  const home = homeOf(list.chats.rows.filter(c => c.project), app.projects ?? [], now), general = list.general, topics = list.topics.rows
  const line = (e: Entry) => e.chat ? <ChatLine key={e.id} c={e.chat} name={e.name} on={at === e.chat.id} tasks={list.tasks.rows} asked={asks(waiting, e.chat.id)} now={now} />
    : <Line key={e.id} href={hrefOf({ at: "new", project: e.name })} on={route.at === "new" && route.project === e.name} light={<span className="hollow" />} name={e.name} pinned={e.pinned} when={e.active} now={now} words={projectAbout(e.project)} />
  return <nav className="pane home" aria-label={tr("Projects", "Проекты")}><Top on={route.at === "settings" || route.at === "devices"} />
    <div className="home-in">
      {state !== "online" && <div className="off">{connectionWords(state)}</div>}
      {waiting.length > 0 && <section className="waits"><h2 className="attention"><Icon of="tray" size={15} />{tr("Waiting for you", "Ждут вас")} <span>{waiting.length}</span></h2>
        {(all || waiting.length < 5 ? waiting : waiting.slice(0, 3)).map(e => <WaitRow key={e.id} e={e} now={now} />)}
        {waiting.length > 4 && <button className="more" aria-expanded={all} onClick={() => showAll(!all)}>{all ? tr("Show less", "Свернуть") : tr(`${waiting.length - 3} more`, `и ещё ${waiting.length - 3}`)}</button>}</section>}
      <AgentsCard on={route.at === "usage" || route.at === "usageOf"} now={now} />
      <TaskCounts all={list.tasks.rows} on={route.at === "tasks"} />
      {general ? <ChatLine c={general} name={chatName(general)} on={at === general.id} tasks={list.tasks.rows} asked={asks(waiting, general.id)} now={now} sign="hall" /> : null}
      <h2 className="home-head">{tr("Projects", "Проекты")}</h2>
      {app.projects && home.recent.length + home.rest.length === 0 && <p className="muted pad">{tr("No projects yet", "Проектов пока нет")}</p>}
      {home.recent.map(line)}
      {home.rest.length > 0 && (home.recent.length === 0 ? home.rest.map(line) : <><Fold sign="folder" name={tr("Other projects", "Остальные проекты")} n={home.rest.length} open={rest} turn={() => showRest(!rest)} />{rest && home.rest.map(line)}</>)}
      {home.archived.length > 0 && <><Fold sign="archive" name={tr("Archived", "Архив")} n={home.archived.length} open={archived} turn={() => showArchived(!archived)} />{archived && home.archived.map(line)}</>}
      {topics.length > 0 && <><h2 className="home-head">{tr("Topics", "Темы")}</h2>{topics.map(c => <ChatLine key={c.id} c={c} name={saidMessage(c.title)} on={at === c.id} tasks={list.tasks.rows} asked={asks(waiting, c.id)} now={now} />)}</>}
    </div>
  </nav>
}
const asks = (all: InboxEntry[], chat: string) => { const e = all.find(e => e.chat === chat && !e.task); return e && plain(entryAsks(e)) }

function Top({ on }: { on: boolean }) {
  const app = useWatched(useApp()), s = app.link.state
  const at = <><span className={"dot " + s} /><span className="cut">{s === "online" ? app.link.welcome?.name : connectionWords(s)}</span></>
  return <header className="top"><img src="/icon.svg" width={26} height={26} alt="" /><b>Lunokod</b><span className="grow" />
    {app.remote ? <a className="small muted line where" href={hrefOf({ at: "computer" })} aria-label={tr("Computer", "Компьютер")}>{at}</a> : <span className="small muted line where">{at}</span>}
    <a className={"icon-press" + (on ? " on" : "")} href={hrefOf({ at: "settings" })} aria-label={tr("Settings", "Настройки")} title={tr("Settings", "Настройки")}><Icon of="gear" size={18} /></a></header>
}

function WaitRow({ e, now }: { e: InboxEntry; now: Ms }) {
  const href = e.chat ? hrefOf(e.task ? { at: "task", chat: e.chat, task: e.task } : { at: "chat", chat: e.chat }) : undefined
  const words = plain(entryAsks(e)) || e.title || e.command || ""
  const inside = <><div className="line small"><span className="attention strong">{entryNeeds(e)}</span><span className="violet cut">{entryPlace(e)}</span><span className="time at-end">{e.at && ago(e.at, now)}</span></div><div className="clamp2">{words}</div></>
  return href ? <a className="wait-row" href={href}>{inside}</a> : <div className="wait-row">{inside}</div>
}

function TaskCounts({ all, on }: { all: Todo[]; on: boolean }) {
  const of = (s: string) => all.filter(t => standing(t) === s), counts = [["needs_you", of("needs_you").length], ["running", worksOf(of("running")).length], ["waiting", of("waiting").length], ["new", of("new").length]] as const
  return <a className={"counts" + (on ? " on" : "")} href={hrefOf({ at: "tasks" })}><div className="line"><Icon of="list" size={15} color="var(--violet)" /><b>{tr("Tasks", "Задачи")}</b><Icon of="right" size={12} color="var(--faint)" className="at-end" /></div>
    <div className="count-row">{counts.filter(([s, n]) => n > 0 || s !== "waiting").map(([s, n]) => <span key={s}><b style={{ color: n ? stageColor[s] : "var(--faint)" }}>{n}</b><span>{section(s)}</span></span>)}</div></a>
}
const Fold = ({ sign, name, n, open, turn }: { sign: Sign; name: string; n: number; open: boolean; turn(): void }) =>
  <button className="fold" aria-expanded={open} onClick={turn}><Icon of={sign} size={15} /><span>{name}</span><span className="faint">{n}</span><Icon of={open ? "down" : "right"} size={12} className="at-end" /></button>

function Line({ href, on, light, name, pinned, when, now, marks, words, loud }: { href: string; on: boolean; light: ReactNode; name: string; pinned?: boolean; when?: Ms; now: Ms; marks?: ReactNode; words?: string; loud?: string }) {
  return <a className={"row" + (on ? " on" : "")} aria-current={on ? "page" : undefined} href={href}><span className="light">{light}</span><div>
    <div className="line"><span className="name cut">{name}</span>{pinned && <Icon of="pin" size={12} color="var(--faint)" label={tr("Pinned", "Закреплён")} />}<span className="grow" />{marks}{!!when && <span className="time">{ago(when, now)}</span>}</div>
    {words !== undefined && <div className={"clamp2 says " + (loud ?? "")}>{words}</div>}</div></a>
}
const ChatLine = memo(function ChatLine({ c, name, on, tasks, asked, now, sign }: { c: ChatRow; name: string; on: boolean; tasks: Todo[]; asked?: string; now: Ms; sign?: Sign }) {
  const own = atWork(c, tasks), unread = !!c.unread && !own && !c.waiting, n = c.todos ?? 0
  const glow = c.waiting ? "waiting" : isBusy(c) ? "busy" : unread ? "unread" : "idle"
  let words = plain(c.preview ?? "").split("\n")[0]
  if (words.startsWith("You: ")) words = tr("You: ", "Вы: ") + words.slice(5) // the computer's
  if (own) words = doing(c) ?? (c.status === "thinking" ? tr("Thinking…", "Думает…") : tr("Working…", "Работает…"))
  if (c.waiting) words = asked || tr("Waiting for your answer", "Ждёт вашего ответа")
  return <Line href={hrefOf({ at: "chat", chat: c.id })} on={on} name={name} pinned={c.pinned} when={moment(c.updated)} now={now} words={words} loud={c.waiting ? "attention" : unread ? "bright" : ""}
    light={sign && glow === "idle" ? <Icon of={sign} size={14} color="var(--violet)" /> : <Beacon is={glow} label={c.waiting ? tr("Waiting for you", "Ждёт вас") : unread ? tr("Something new", "Есть новое") : isBusy(c) ? tr("Working", "Работает") : undefined} />}
    marks={<>{n > 0 && <span className="mark" title={tasksWords(n)} style={{ color: c.need_you ? "var(--attention)" : undefined }}><Icon of="list" size={13} />{n}</span>}{!!c.background && <span className="mark accent" title={tr(`${c.background} in the background`, `${c.background} в фоне`)}><Icon of="timer" size={13} />{c.background > 1 && c.background}</span>}</>} />
})

/** A project nothing has been said in yet. */
export function NewChat({ project, back }: { project: string; back: boolean }) {
  const app = useWatched(useApp()), p = app.projects?.find(p => p.name === project)
  return <main className="pane chat"><header>{back && <IconPress of="left" label={tr("Back", "Назад")} onClick={() => go({ at: "home" })} />}<div className="head-name"><h1 className="cut">{project}</h1></div><FilesPill project={project} /></header>
    <div className="wait"><Empty title={project} words={projectAbout(p) || tr("Say what to do here.", "Напишите, что здесь сделать.")} /></div>
    <Composer key={project} keep={"new " + project} focus hint={tr("Message", "Сообщение")} send={async (text, enclosed) => {
      try { await app.begin(project, text, enclosed, numberOf(project, [text, ...enclosed.map(e => e.id)].join("\n"))); return true } catch (e) { app.tell(why(e)); return false }
    }} />
  </main>
}
/** The same message sent again after a break has the same number: no second chat for it. */
const numbers = new Map<string, string>()
const numberOf = (project: string, text: string) => { const k = project + "\n" + text; numbers.set(k, numbers.get(k) ?? newId()); return numbers.get(k)! }
