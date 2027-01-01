import { memo, type ReactNode, useEffect, useState } from "react"
import { entryRoute, go, goBack, hrefOf, newId, type Route, why } from "../app.ts"
import { entryAsks, entryNeeds, entryPlace, type InboxEntry } from "../model/inbox.ts"
import { chatName, isBusy } from "../model/items.ts"
import { saidMessage, tr } from "../model/language.ts"
import { atWork, type ChatRow, doing, type Entry, findIn, homeOf, projectAbout, rank } from "../model/lists.ts"
import { plain } from "../model/markdown.ts"
import { effortName, levelOf, modelLabel, type ModelPick } from "../model/models.ts"
import { doneToday, section, standing, type Todo, worksOf } from "../model/tasks.ts"
import { ago, type Ms, moment } from "../model/times.ts"
import { Composer } from "./composer.tsx"
import { FilesPill } from "./files.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { mod } from "./keys.tsx"
import { ModelPanel } from "./model.tsx"
import { Beacon, connectionWords, Empty, IconPress, Press } from "./parts.tsx"
import { SearchField } from "./search.tsx"
import { stageColor, tasksWords } from "./tasks.tsx"
import { AgentsCard, useNoAgent } from "./usage.tsx"
import { useApp, useNow, useWatched, useWide } from "./use.ts"

/** Everything there is: what waits, the tasks, the projects, the topics. Beside a chat, or a page of its own where it's narrow. */
export function Home({ route }: { route: Route }) {
  const app = useWatched(useApp()), now = useNow(30_000), list = app.list, state = app.link.state
  const at = "chat" in route ? route.chat : "", waiting = app.waiting
  const [rest, showRest] = useState(false), [archived, showArchived] = useState(false), [query, look] = useState(""), topicsFound = useTopics(query.trim()), [pick, move] = useState(0), room = useWide(800)
  if (!list) return <nav className="pane home"><Top on={route.at === "settings" || route.at === "devices"} /><div className="wait"><span className="spinner big" /></div></nav>
  const home = homeOf(list.chats.rows.filter(c => c.project), app.projects ?? [], now), general = list.general, topics = list.topics.rows
  const line = (e: Entry) => e.chat ? <ChatLine key={e.id} c={e.chat} name={e.name} on={at === e.chat.id} tasks={list.tasks.rows} asked={asks(waiting, e.chat.id)} now={now} />
    : <Line key={e.id} href={hrefOf({ at: "new", project: e.name })} on={route.at === "new" && route.project === e.name} light={<span className="hollow" />} name={e.name} pinned={e.pinned} when={e.active} now={now} words={projectAbout(e.project)} />
  const q = query.trim().toLowerCase(), entries = [...home.recent, ...home.rest, ...home.archived]
  const hits = q ? [...general && rank(q, chatName(general)) !== undefined ? [{ id: general.id, name: chatName(general), c: general }] : [], ...findIn(entries, q).map(e => ({ id: e.id, name: e.name, c: e.chat, e })),
    ...[...topics.filter(t => rank(q, saidMessage(t.title)) !== undefined), ...topicsFound ?? []].filter((t, i, a) => a.findIndex(x => x.id === t.id) === i).map(c => ({ id: c.id, name: saidMessage(c.title), c }))] : []
  const open = () => { const h = hits[pick]; if (!h) return; go(h.c ? { at: "chat", chat: h.c.id } : { at: "new", project: h.name }); look(""); (document.activeElement as HTMLElement).blur() }
  return <nav className="pane home" aria-label={tr("Projects", "Проекты")}><Top on={route.at === "settings" || route.at === "devices"} />
    {entries.length + topics.length > 1 && <SearchField id="find" value={query} set={s => { look(s); move(0) }} hint={tr("Find a project or a chat", "Найти проект или чат") + (matchMedia("(pointer: coarse)").matches ? "" : ` (${mod("K")})`)} step={by => move(Math.max(0, Math.min(hits.length - 1, pick + by)))} enter={open} away={() => look("")}
      taken={e => { if (app.seeking) { app.seeking = false; e.focus(); e.select() } }} />}
    {q ? <div className="home-in">{hits.map((h, i) => <div key={h.id} className={i === pick ? "picked" : ""} ref={i === pick ? e => { e?.scrollIntoView({ block: "nearest" }) } : undefined}>{"e" in h ? line(h.e) : <ChatLine c={h.c} name={h.name} on={at === h.id} tasks={list.tasks.rows} asked={asks(waiting, h.id)} now={now} sign={h.c === general ? "hall" : undefined} />}</div>)}
      {!hits.length && topicsFound && <p className="muted pad">{tr("Nothing found", "Ничего не нашлось")}</p>}</div> : <div className="home-in">
      {state !== "online" && <div className="off">{connectionWords(state)}</div>}
      <AgentsCard on={route.at === "usage" || route.at === "usageOf"} now={now} />
      {waiting.length > 0 && <Waits all={waiting} />}
      <TaskCounts all={list.tasks.rows} on={route.at === "tasks"} now={now} />
      {general ? <ChatLine c={general} name={chatName(general)} on={at === general.id} tasks={list.tasks.rows} asked={asks(waiting, general.id)} now={now} hall /> : null}
      <div className="line"><h2 className="home-head grow">{tr("Projects", "Проекты")}</h2><a className="new-project" href={hrefOf({ at: "new", project: "" })} aria-current={route.at === "new" && !route.project ? "page" : undefined}><Icon of="plus" size={14} />{tr("New project", "Новый проект")}</a></div>
      {app.projects && home.recent.length + home.rest.length === 0 && <div className="pad none-yet"><p className="muted">{tr("No projects yet", "Проектов пока нет")}</p>
        {!room && <><p className="muted small">{aboutFresh()}</p><Press main onClick={() => go({ at: "new", project: "" })}>{tr("New project", "Новый проект")}</Press></>}</div>}
      {home.recent.map(line)}
      {home.rest.length > 0 && (home.recent.length === 0 ? home.rest.map(line) : <><Fold sign="folder" name={tr("Other projects", "Остальные проекты")} n={home.rest.length} open={rest} turn={() => showRest(!rest)} />{rest && home.rest.map(line)}</>)}
      {home.archived.length > 0 && <><Fold sign="archive" name={tr("Archived", "Архив")} n={home.archived.length} open={archived} turn={() => showArchived(!archived)} />{archived && home.archived.map(line)}</>}
      {topics.length > 0 && <><h2 className="home-head">{tr("Topics", "Темы")}</h2>{topics.map(c => <ChatLine key={c.id} c={c} name={saidMessage(c.title)} on={at === c.id} tasks={list.tasks.rows} asked={asks(waiting, c.id)} now={now} />)}</>}
    </div>}
  </nav>
}
/** Topics by what was said in them, and those gone from the list with time: the computer looks. Undefined while it does. */
function useTopics(q: string): ChatRow[] | undefined {
  const app = useApp(), [got, set] = useState<{ q: string; rows: ChatRow[] }>()
  useEffect(() => {
    if (!q) return
    const t = setTimeout(() => { const say = (rows: ChatRow[]) => set({ q, rows }); app.link.call("GET", `/api/topics?q=${encodeURIComponent(q)}`).then(b => say((Array.isArray(b) ? b : []).filter((c: any) => typeof c?.id === "string")), () => say([])) }, 250)
    return () => clearTimeout(t)
  }, [q])
  return got?.q === q ? got.rows : undefined
}
const asks = (all: InboxEntry[], chat: string) => { const e = all.find(e => e.chat === chat && !e.task); return e && plain(entryAsks(e)) }

function Top({ on }: { on: boolean }) {
  const app = useWatched(useApp()), s = app.link.state
  const at = <><span className={"dot " + s} /><span className="cut">{s === "online" ? app.link.welcome?.name : connectionWords(s)}</span></>
  return <header className="top"><img src="/icon.svg" width={26} height={26} alt="" /><b>Lunokod</b><span className="grow" />
    {app.remote ? <a className="small muted line where" href={hrefOf({ at: "computer" })} aria-label={tr("Computer", "Компьютер")}>{at}</a> : <span className="small muted line where">{at}</span>}
    <a className={"icon-press" + (on ? " on" : "")} href={hrefOf({ at: "settings" })} aria-label={tr("Settings", "Настройки")} title={tr("Settings", "Настройки")}><Icon of="gear" size={18} /></a></header>
}

/** What waits for an answer, of all the projects: the first ones at once, the others by a press. As InboxBlock in InboxView.swift, which has a page for them. */
function Waits({ all }: { all: InboxEntry[] }) {
  const most = 3, rest = all.length - most, title = tr("Inbox", "Входящие"), href = hrefOf({ at: "inbox" })
  const head = <><Icon of="trayFull" color="var(--attention)" /><b>{title}</b><b className="count">{all.length}</b></>
  return <section className="waits"><a className="card-head" href={href}>{head}<span className="at-end muted">{tr("All", "Все")}</span><Icon of="right" size={12} /></a>
    {all.slice(0, most).map(e => <WaitRow key={e.id} e={e} />)}
    {rest > 0 && <a className="more" href={href}>{tr(`${rest} more`, `и ещё ${rest}`)}</a>}</section>
}
function WaitRow({ e }: { e: InboxEntry }) {
  const href = hrefOf(entryRoute(e)), asks = plain(entryAsks(e)) || e.title || ""
  const inside = <><Icon of={e.need === "allow" ? "lock" : e.need === "do" ? "hand" : e.need === "know" ? "info" : e.failed ? "warning" : "question"} size={15} color="var(--attention)" /><div>
    {asks && <div className="clamp2">{asks}</div>}{e.command && <div className="mono cut">{e.command}</div>}<div className="small cut"><span className="violet">{entryPlace(e)}</span><span className="muted"> · {entryNeeds(e)}</span></div></div></>
  return <a className="wait-row" href={href}>{inside}</a>
}

function TaskCounts({ all, on, now }: { all: Todo[]; on: boolean; now: Ms }) {
  const of = (s: string) => all.filter(t => standing(t) === s), counts = [["needs_you", of("needs_you").length], ["running", worksOf(of("running")).length], ["waiting", of("waiting").length], ["new", of("new").length]] as const, done = doneToday(all, now)
  return <a className={"counts tasks" + (on ? " on" : "")} href={hrefOf({ at: "tasks" })}><div className="card-head"><Icon of="list" color="var(--violet)" /><b>{tr("Tasks", "Задачи")}</b><span className="at-end muted">{tr("All", "Все")}</span><Icon of="right" size={12} /></div>
    <div className="count-row">{counts.filter(([s, n]) => n > 0 || s !== "waiting").map(([s, n]) => <span key={s}><b style={{ color: n ? stageColor[s] : "var(--faint)" }}>{n}</b><span>{section(s)}</span></span>)}</div>
    <div className="today"><b style={{ color: done ? "var(--accent)" : "var(--faint)" }}>{done}</b><span className="muted">{tr("done today", "готово сегодня")}</span></div></a>
}
const Fold = ({ sign, name, n, open, turn }: { sign: Sign; name: string; n: number; open: boolean; turn(): void }) =>
  <button className="fold" aria-expanded={open} onClick={turn}><Icon of={sign} size={15} /><span>{name}</span><span className="faint">{n}</span><Icon of={open ? "down" : "right"} size={12} className="at-end" /></button>

function Line({ kind = "", href, on, light, name, beside, pinned, when, now, marks, words, loud }: { kind?: string; href: string; on: boolean; light: ReactNode; name: string; beside?: ReactNode; pinned?: boolean; when?: Ms; now: Ms; marks?: ReactNode; words?: string; loud?: string }) {
  return <a className={"row" + kind + (on ? " on" : "")} aria-current={on ? "page" : undefined} href={href}><span className="light">{light}</span><div>
    <div className="line"><span className="name cut">{name}</span>{beside}{pinned && <Icon of="pin" size={12} color="var(--faint)" label={tr("Pinned", "Закреплён")} />}<span className="grow" />{marks}{!!when && <span className="time">{ago(when, now)}</span>}</div>
    {words !== undefined && <div className={"clamp2 says " + (loud ?? "")}>{words}</div>}</div></a>
}
const ChatLine = memo(function ChatLine({ c, name, on, tasks, asked, now, sign, hall }: { c: ChatRow; name: string; on: boolean; tasks: Todo[]; asked?: string; now: Ms; sign?: Sign; /** The chat about all the projects: a card of its own among the others. */ hall?: boolean }) {
  const own = atWork(c, tasks), unread = !!c.unread && !own && !c.waiting, n = c.todos ?? 0
  const glow = c.waiting ? "waiting" : isBusy(c) ? "busy" : unread ? "unread" : "idle"
  let words = plain(c.preview ?? "").split("\n")[0]
  if (words.startsWith("You: ")) words = tr("You: ", "Вы: ") + words.slice(5) // the computer's
  if (own) words = doing(c) ?? (c.status === "thinking" ? tr("Thinking…", "Думает…") : tr("Working…", "Работает…"))
  if (c.waiting) words = asked || tr("Waiting for your answer", "Ждёт вашего ответа")
  return <Line kind={hall ? " all-of-them" : ""} href={hrefOf({ at: "chat", chat: c.id })} on={on} name={name} beside={hall && <span className="of-all"><Icon of="stack" size={14} />{tr("About all projects", "Про все проекты")}</span>} pinned={c.pinned} when={moment(c.updated)} now={now} words={words} loud={c.waiting ? "attention" : unread ? "bright" : ""}
    light={sign && glow === "idle" ? <Icon of={sign} size={14} color="var(--violet)" /> : <Beacon is={glow} label={c.waiting ? tr("Waiting for you", "Ждёт вас") : unread ? tr("Something new", "Есть новое") : isBusy(c) ? tr("Working", "Работает") : undefined} />}
    marks={<>{n > 0 && <span className="mark" title={tasksWords(n)} style={{ color: c.need_you ? "var(--attention)" : undefined }}><Icon of="list" size={13} />{n}</span>}{!!c.background && <span className="mark accent" title={tr(`${c.background} in the background`, `${c.background} в фоне`)}><Icon of="timer" size={13} />{c.background > 1 && c.background}</span>}</>} />
})

const aboutFresh = () => tr("Write what you want to build, research or try. The project gets its folder and its name from your first message.", "Напишите, что хотите сделать, исследовать или попробовать. Папку и название проект получит по первому сообщению.")
/** A project nothing has been said in yet; "" is one that will be made by the first message. */
export function NewChat({ project, back }: { project: string; back: boolean }) {
  const app = useWatched(useApp()), p = app.projects?.find(p => p.name === project), noAgent = useNoAgent(), name = project || tr("New project", "Новый проект"), room = useWide(800)
  const files = project && <FilesPill project={project} />
  // As it will begin: with what's picked here, else with the settings' one
  const all = app.models, [picked, pick] = useState<ModelPick>(), [choosing, choose] = useState(false), now = picked ?? { model: app.settings?.model ?? "", effort: app.settings?.effort ?? "" }, level = all && levelOf(all, now)
  return <main className="pane chat"><header className={room ? undefined : "middle-head"}>{back && <IconPress of="left" label={tr("Back", "Назад")} onClick={() => goBack({ at: "home" })} />}{room ? <><div className="head-name"><h1 className="cut">{name}</h1></div>{files}</> : <><div className="head-room"><div className="capsule"><h1 className="cut">{name}</h1></div></div>{back && <span className="icon-press" />}</>}</header>
    <div className="wait"><Empty title={name} words={project ? projectAbout(p) || tr("Say what to do here.", "Напишите, что здесь сделать.") : aboutFresh()} /></div>
    {noAgent ?? <Composer key={project} keep={"new " + project} note={!room && files ? <div className="over-field">{files}</div> : undefined} focus hint={tr("Message", "Сообщение")} commands={project || undefined} model={!room && all ? { name: modelLabel(all, now.model), level: level ? effortName(level) : "", choose: () => choose(true) } : undefined} send={async (text, enclosed) => {
      const said = project + "\n" + [text, ...enclosed.map(e => e.id)].join("\n")
      try { await app.begin(project, text, enclosed, numberOf(said), picked); numbers.delete(said); return true } catch (e) { app.tell(why(e)); return false }
    }} />}
    {choosing && <ModelPanel now={now} close={() => choose(false)} set={pick} />}
  </main>
}
/** Beside the list with nothing chosen in it. Without a project the first message can be written right here; and it stays so while it's on its way, though the project is in the list by then. */
export function Nothing() {
  const app = useWatched(useApp()), [first, stay] = useState(false)
  if (app.noProjects && !first) stay(true)
  if (first) return <NewChat project="" back={false} />
  return <main className="pane empty-pane">{app.noProjects !== undefined && <Empty title={tr("Choose a project", "Выберите проект")} words={tr("Its chat opens here.", "Здесь откроется его чат.")} />}</main>
}
/** The same message sent again after a break has the same number: no second chat for it. Once it's there, the same words begin another. */
const numbers = new Map<string, string>()
const numberOf = (said: string) => { numbers.set(said, numbers.get(said) ?? newId()); return numbers.get(said)! }
