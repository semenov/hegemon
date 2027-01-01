import { type ReactNode, useEffect, useRef, useState } from "react"
import { type App, type Begun, go, goBack, hrefOf, newId, type Route, why } from "../app.ts"
import { chatName, generalName, isBusy } from "../model/items.ts"
import { many, saidMessage, tr } from "../model/language.ts"
import { type ChatRow, type Entry, findIn, homeOf, projectAbout, rank, slugOf } from "../model/lists.ts"
import { inboxAt, OfflineNote, TaskCounts, Waits } from "./cards.tsx"
import { effortName, levelOf, modelLabel, type ModelPick } from "../model/models.ts"
import { Composer } from "./composer.tsx"
import { FilesPill } from "./files.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { mod } from "./keys.tsx"
import { ModelPanel } from "./model.tsx"
import { Held } from "./menu.tsx"
import { connectionWords, Empty, IconPress } from "./parts.tsx"
import { AboutAll, actsOf, asks, ChatLine, Line, ProjectLine, TopicLine, topicActs } from "./lines.tsx"
import { SearchField } from "./search.tsx"
import { AgentsCard, useNoAgent } from "./usage.tsx"
import { useApp, useNow, useWatched, useWide } from "./use.ts"
import "../home.css"

/** Everything there is: what waits, the tasks, the projects, the topics. Beside a chat, or a page of its own where it's narrow. */
export function Home({ route }: { route: Route }) {
  const room = useWide(800)
  return room ? <Beside route={route} /> : <Phone route={route} />
}

/** What both have, as it is now. */
function useHome(route: Route, query: string) {
  const app = useWatched(useApp()), now = useNow(30_000), list = app.list, at = "chat" in route ? route.chat ?? "" : "", waiting = app.waiting, tasks = list?.tasks.rows ?? [], topics = list?.topics.rows ?? []
  const home = homeOf((list?.chats.rows ?? []).filter(c => c.project), app.projects ?? [], now), entries = [...home.recent, ...home.rest, ...home.archived], q = query.trim().toLowerCase(), found = useTopics(query.trim())
  const project = (e: Entry) => <ProjectLine key={e.id} e={e} on={e.chat ? at === e.chat.id : route.at === "new" && route.project === e.name} tasks={tasks} waiting={waiting} now={now} />
  const topic = (c: ChatRow) => <TopicLine key={c.id} c={c} on={at === c.id} tasks={tasks} waiting={waiting} now={now} />
  const foundTopics = q ? [...topics.filter(t => rank(q, saidMessage(t.title)) !== undefined), ...found ?? []].filter((t, i, a) => a.findIndex(x => x.id === t.id) === i).map(t => topics.find(x => x.id === t.id) ?? t) : []
  const acts = (id: string) => { const e = entries.find(e => e.id === id), t = topics.find(t => t.id === id) ?? found?.find(t => t.id === id); return e ? actsOf(app, e) : t ? topicActs(app, t) : [] }
  return { app, now, list, at, waiting, tasks, topics, home, entries, q, found, foundTopics, project, topic, acts, general: list?.general }
}
type Seen = ReturnType<typeof useHome>

/** The chat about all the projects; before its first message, what it's for. None beside an only project. */
function General({ h, route }: { h: Seen; route: Route }) {
  const { general: c, now } = h
  if (c) return <ChatLine c={c} name={chatName(c)} on={h.at === c.id} tasks={h.tasks} asked={asks(h.waiting, c.id)} now={now} hall />
  return h.entries.length < 2 ? null : <Line kind=" all-of-them" href={hrefOf({ at: "general" })} on={route.at === "general"} light={<span className="hollow" />} name={generalName()} beside={<AboutAll />} now={now} words={aboutGeneral()} />
}
function Projects({ h }: { h: Seen }) {
  const { home, project } = h, [rest, showRest] = useState(false), [archived, showArchived] = useState(false)
  return <>{home.recent.map(project)}
    {home.rest.length > 0 && (home.recent.length === 0 ? home.rest.map(project) : <><Fold sign="folder" name={tr("Other projects", "Остальные проекты")} n={home.rest.length} open={rest} turn={() => showRest(!rest)} />{rest && home.rest.map(project)}</>)}
    {home.archived.length > 0 && <><Fold sign="archive" name={tr("Archived", "Архив")} n={home.archived.length} open={archived} turn={() => showArchived(!archived)} />{archived && home.archived.map(project)}</>}</>
}
const Cards = ({ h, route }: { h: Seen; route: Route }) => <><AgentsCard on={route.at === "usage" || route.at === "usageOf"} now={h.now} />
  {h.waiting.length > 0 && <Waits all={h.waiting} />}
  {(h.entries.length > 1 || h.tasks.length > 0 || h.entries.some(e => e.chat)) && <TaskCounts all={h.tasks} on={route.at === "tasks"} now={h.now} />}</>
const Loading = () => <div className="wait"><span className="spinner big" /></div>

/** As on the iPhone (ListViews.swift): the projects or the topics, what's pressed most at the thumb. */
function Phone({ route }: { route: Route }) {
  const [query, look] = useState(""), [seeking, seek] = useState(false), h = useHome(route, query), { app, list, q } = h, older: number = list?.rest.older_topics ?? 0
  const both = !!list && (h.topics.length > 0 || older > 0 || h.entries.length > 0), topics = both && app.topics, slug = slugOf(query), hits = findIn(h.entries, q)
  const open = () => { const e = hits[0], t = h.foundTopics[0]; if (topics ? t : e) go(topics ? { at: "chat", chat: t.id } : e.chat ? { at: "chat", chat: e.chat.id } : { at: "new", project: e.name }) }
  return <main className="pane home phone"><PhoneHead h={h} both={both} topics={topics} />
    {!list ? <Loading /> : <Held className="home-in" acts={h.acts}><Where app={app} />
      {!seeking && <OfflineNote />}
      {topics ? q ? <>{h.foundTopics.map(h.topic)}{!h.foundTopics.length && h.found && <p className="nothing">{tr("Nothing found", "Ничего не нашлось")}</p>}</>
        : <>{h.topics.map(h.topic)}{!h.topics.length && <div className="first-of-all lower"><h2>{tr("Ask or talk something over", "Спросить или обсудить")}</h2><p>{aboutTopic()}</p></div>}
          {older > 0 && <p className="fold"><Icon of="search" size={14} /><span>{tr(`${older} older, found by search`, "Ещё " + many(older, "старая тема находится поиском", "старые темы находятся поиском", "старых тем находятся поиском"))}</span></p>}</>
      : q ? <>{h.general && rank(q, generalName()) !== undefined && <General h={h} route={route} />}{hits.map(h.project)}{!hits.length && <p className="nothing">{tr("Nothing found", "Ничего не нашлось")}</p>}
          {slug && !h.entries.some(e => e.name.toLowerCase() === slug) && <a className="make-it" href={hrefOf({ at: "new", project: slug })}><Icon of="folderPlus" size={24} /><span className="cut">{tr(`New project “${slug}”`, `Новый проект «${slug}»`)}</span></a>}</>
      : <><Cards h={h} route={route} /><General h={h} route={route} />
          {app.projects && !h.entries.length && <div className="first-of-all"><h2>{tr("Your first project", "Первый проект")}</h2><p>{aboutFirst(app)}</p></div>}
          <Projects h={h} /></>}
    </Held>}
    {list && <ListBar topics={topics} finds={topics ? h.topics.length + older > 0 : h.entries.length > 1} query={query} look={look} seeking={seeking} seek={seek} enter={open} />}
  </main>
}
function PhoneHead({ h, both, topics }: { h: Seen; both: boolean; topics: boolean }) {
  const { app } = h, n = h.waiting.length, news = !!h.list?.inbox.some(e => e.need === "know" && !e.closed), word = tr("Inbox", "Входящие")
  const calls = (rows: ChatRow[], tasks: boolean) => rows.some(c => c.waiting) || tasks && h.tasks.some(t => t.stage === "needs_you") ? "waiting" : rows.some(c => c.unread && !isBusy(c)) ? "unread" : undefined
  const half = (name: string, is: boolean) => { const on = topics === is, call = on ? undefined : is ? calls(h.topics, false) : calls(h.list?.chats.rows.filter(c => !c.archived) ?? [], true)
    return <button role="tab" aria-selected={on} onClick={() => app.turnTo(is)}>{name}{call && <i className={call} role="img" aria-label={call === "waiting" ? tr("Waiting for you", "Ждёт вас") : tr("Something new", "Есть новое")} />}</button> }
  return <header className="top"><a className="glass to-inbox" href={hrefOf(inboxAt)} aria-label={n ? `${word}: ${n}` : word}><Icon of="tray" size={22} />{n > 0 ? <b>{Math.min(n, 99)}</b> : news && <i />}</a>
    {both ? <div className={"home-switch" + (topics ? " second" : "")} role="tablist">{half(tr("Projects", "Проекты"), false)}{half(tr("Topics", "Темы"), true)}</div> : <b>Lunokod</b>}
    <a className="glass to-settings" href={hrefOf({ at: "settings" })} aria-label={tr("Settings", "Настройки")}><Icon of="gear" size={21} /></a></header>
}
/** The computer, and whether it's there. */
function Where({ app }: { app: App }) {
  const s = app.link.state, name = app.link.welcome?.name, inside = <>{s === "connecting" ? <span className="spinner" /> : <span className={"dot " + s} />}<span className="cut">{s === "online" ? name : [name, connectionWords(s)].filter(Boolean).join(" · ")}</span></>
  return app.remote ? <a className="where" href={hrefOf({ at: "computer" })}>{inside}</a> : <div className="where">{inside}</div>
}
/** Over the list: the search, a round button that widens into a field, and what begins something new (ListBar.swift). */
function ListBar({ topics, finds, query, look, seeking, seek, enter }: { topics: boolean; finds: boolean; query: string; look(s: string): void; seeking: boolean; seek(on: boolean): void; enter(): void }) {
  const ref = useRef<HTMLInputElement>(null), close = () => { look(""); seek(false); ref.current?.blur() }, app = useApp()
  useEffect(() => { if (app.seeking && ref.current) { app.seeking = false; ref.current.focus() } })
  return <div className={"list-bar" + (seeking ? " seeking" : "")}>
    {finds && <label className="glass seek"><Icon of="search" size={21} />
      <input ref={ref} id="find" className="low" value={query} aria-label={tr("Search", "Поиск")} placeholder={topics ? tr("Find a topic", "Найти тему") : tr("Find or name a project", "Найти или назвать проект")} autoComplete="off" autoCapitalize="none" autoCorrect="off" spellCheck={false} enterKeyHint="search"
        onFocus={() => seek(true)} onBlur={() => { if (!query.trim()) { look(""); seek(false) } }} onChange={e => look(e.target.value)}
        onKeyDown={e => { if (e.nativeEvent.isComposing || e.keyCode === 229) return; if (e.key === "Enter") { e.preventDefault(); if (matchMedia("(pointer: coarse)").matches) ref.current?.blur(); else enter() } else if (e.key === "Escape") close() }} /></label>}
    {seeking ? <button className="glass shut" aria-label={tr("Close search", "Закрыть поиск")} onPointerDown={e => e.preventDefault()} onClick={close}><Icon of="cross" size={18} /></button>
      : <a className="begin" href={hrefOf(topics ? { at: "topic" } : { at: "new", project: "" })}><Icon of="plus" size={18} />{topics ? tr("New topic", "Новая тема") : tr("New project", "Новый проект")}</a>}
  </div>
}

/** Beside what's open, where it's wide: the projects and the topics one under the other, the search on top. */
function Beside({ route }: { route: Route }) {
  const [query, look] = useState(""), [pick, move] = useState(0), h = useHome(route, query), { app, list, general, q, home, entries, topics } = h
  if (!list) return <nav className="pane home"><Top on={route.at === "settings" || route.at === "devices"} /><Loading /></nav>
  const hits: { id: string; to: Route; row: ReactNode }[] = q ? [...general && rank(q, chatName(general)) !== undefined ? [{ id: general.id, to: { at: "chat", chat: general.id } as Route, row: <ChatLine c={general} name={chatName(general)} on={h.at === general.id} tasks={h.tasks} asked={asks(h.waiting, general.id)} now={h.now} sign="hall" /> }] : [],
    ...findIn(entries, q).map(e => ({ id: e.id, to: (e.chat ? { at: "chat", chat: e.chat.id } : { at: "new", project: e.name }) as Route, row: h.project(e) })), ...h.foundTopics.map(c => ({ id: c.id, to: { at: "chat", chat: c.id } as Route, row: h.topic(c) }))] : []
  const open = () => { const x = hits[pick]; if (!x) return; go(x.to); look(""); (document.activeElement as HTMLElement).blur() }
  return <nav className="pane home" aria-label={tr("Projects", "Проекты")}><Top on={route.at === "settings" || route.at === "devices"} />
    {entries.length + topics.length > 1 && <SearchField id="find" value={query} set={s => { look(s); move(0) }} hint={tr("Find a project or a chat", "Найти проект или чат") + (matchMedia("(pointer: coarse)").matches ? "" : ` (${mod("K")})`)} step={by => move(Math.max(0, Math.min(hits.length - 1, pick + by)))} enter={open} away={() => look("")}
      taken={e => { if (app.seeking) { app.seeking = false; e.focus(); e.select() } }} />}
    <Held className="home-in" acts={h.acts}>{q ? <>{hits.map((x, i) => <div key={x.id} className={i === pick ? "picked" : ""} ref={i === pick ? e => { e?.scrollIntoView({ block: "nearest" }) } : undefined}>{x.row}</div>)}
      {!hits.length && h.found && <p className="muted pad">{tr("Nothing found", "Ничего не нашлось")}</p>}</> : <>
      <OfflineNote /><Cards h={h} route={route} /><General h={h} route={route} />
      <div className="line"><h2 className="home-head grow">{tr("Projects", "Проекты")}</h2><a className="new-project" href={hrefOf({ at: "new", project: "" })} aria-current={route.at === "new" && !route.project ? "page" : undefined}><Icon of="plus" size={14} />{tr("New project", "Новый проект")}</a></div>
      {app.projects && home.recent.length + home.rest.length === 0 && <div className="pad none-yet"><p className="muted">{tr("No projects yet", "Проектов пока нет")}</p></div>}
      <Projects h={h} />
      {entries.length + topics.length > 0 && <div className="line"><h2 className="home-head grow">{tr("Topics", "Темы")}</h2><a className="new-project" href={hrefOf({ at: "topic" })} aria-current={route.at === "topic" ? "page" : undefined}><Icon of="plus" size={14} />{tr("New topic", "Новая тема")}</a></div>}
      {topics.map(h.topic)}</>}
    </Held>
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

function Top({ on }: { on: boolean }) {
  const app = useWatched(useApp()), s = app.link.state
  const at = <><span className={"dot " + s} /><span className="cut">{s === "online" ? app.link.welcome?.name : connectionWords(s)}</span></>
  return <header className="top"><img src="/icon.svg" width={26} height={26} alt="" /><b>Lunokod</b><span className="grow" />
    {app.remote ? <a className="small muted line where" href={hrefOf({ at: "computer" })} aria-label={tr("Computer", "Компьютер")}>{at}</a> : <span className="small muted line where">{at}</span>}
    <a className={"icon-press" + (on ? " on" : "")} href={hrefOf({ at: "settings" })} aria-label={tr("Settings", "Настройки")} title={tr("Settings", "Настройки")}><Icon of="gear" size={18} /></a></header>
}

const Fold = ({ sign, name, n, open, turn }: { sign: Sign; name: string; n: number; open: boolean; turn(): void }) =>
  <button className="fold" aria-expanded={open} onClick={turn}><Icon of={sign} size={15} /><span>{name}</span><span className="how-many">{n}</span><Icon of="down" size={12} className="at-end turns" /></button>

const aboutFirst = (app: App) => { const mac = app.link.welcome?.name ?? ""; return tr(`Say what to build, research or try. An agent does it on ${mac}, and you follow along here.`, `Скажите, что сделать, исследовать или попробовать. Агент сделает это на ${mac}, а вы следите за ним здесь.`) }
const aboutGeneral = () => tr("What’s going on and what waits for you, work for any project, a new idea", "Что идёт и что ждёт вас, дело для любого проекта, новая идея")
const aboutTopic = () => tr("A question, an idea to think through, something small to get done, apart from your projects.", "Вопрос, мысль, которую надо обдумать, мелкое дело: отдельно от проектов.")
const aboutFresh = () => tr("Write what you want to build, research or try. The project gets its folder and its name from your first message.", "Напишите, что хотите сделать, исследовать или попробовать. Папку и название проект получит по первому сообщению.")
/** Before the first message: of a project nothing has been said in yet ("" is one the computer names after that message), of a topic, or of the chat about all the projects. */
export function NewChat({ of, back }: { of: Begun; back: boolean }) {
  const app = useWatched(useApp()), project = of.at === "new" ? of.project : "", p = app.projects?.find(p => p.name === project), noAgent = useNoAgent(), room = useWide(800), create = !!project && !!app.projects && !p && !app.list?.of(project)
  const name = of.at === "topic" ? tr("New topic", "Новая тема") : of.at === "general" ? generalName() : project || tr("New project", "Новый проект"), keep = of.at === "new" ? "new " + project : "new/" + of.at
  const words = of.at === "topic" ? aboutTopic() : of.at === "general" ? aboutGeneral() : !project ? aboutFresh() : create ? tr("A new folder in your projects. Say what to do in it.", "Новая папка среди ваших проектов. Напишите, что в ней сделать.") : projectAbout(p) || tr("Say what to do here.", "Напишите, что здесь сделать.")
  const files = project && !create && <FilesPill project={project} />
  // As it will begin: with what's picked here, else with the settings' one
  const all = app.models, [picked, pick] = useState<ModelPick>(), [choosing, choose] = useState(false), now = picked ?? { model: app.settings?.model ?? "", effort: app.settings?.effort ?? "" }, level = all && levelOf(all, now)
  return <main className="pane chat"><header className={room ? undefined : "middle-head"}>{back && <IconPress of="left" label={tr("Back", "Назад")} onClick={() => goBack({ at: "home" })} />}{room ? <><div className="head-name"><h1 className="cut">{name}</h1></div>{p && <IconPress of="info" label={tr("About the project", "О проекте")} onClick={() => app.ask({ about: p.name })} />}{files}</> : <><div className="head-room">{p ? <button className="capsule" onClick={() => app.ask({ about: p.name })}><h1 className="cut">{name}</h1></button> : <div className="capsule"><h1 className="cut">{name}</h1></div>}</div>{back && <span className="icon-press" />}</>}</header>
    <div className="wait"><Empty title={name} words={words} /></div>
    {noAgent ?? <Composer key={keep} keep={keep} note={!room && files ? <div className="over-field">{files}</div> : undefined} focus hint={tr("Message", "Сообщение")} commands={create ? undefined : project || undefined} model={!room && all ? { name: modelLabel(all, now.model), level: level ? effortName(level) : "", choose: () => choose(true) } : undefined} send={async (text, enclosed) => {
      const said = keep + "\n" + [text, ...enclosed.map(e => e.id)].join("\n")
      try { await app.begin(of.at === "new" ? { ...of, create } : of, text, enclosed, numberOf(said), picked); numbers.delete(said); return true } catch (e) { app.tell(why(e)); return false }
    }} />}
    {choosing && <ModelPanel now={now} close={() => choose(false)} set={pick} />}
  </main>
}
/** Beside the list with nothing chosen in it. Without a project the first message can be written right here; and it stays so while it's on its way, though the project is in the list by then. */
export function Nothing() {
  const app = useWatched(useApp()), [first, stay] = useState(false)
  if (app.noProjects && !first) stay(true)
  if (first) return <NewChat of={{ at: "new", project: "" }} back={false} />
  return <main className="pane empty-pane">{app.noProjects !== undefined && <Empty title={tr("Choose a project", "Выберите проект")} words={tr("Its chat opens here.", "Здесь откроется его чат.")} />}</main>
}
/** The same message sent again after a break has the same number: no second chat for it. Once it's there, the same words begin another. */
const numbers = new Map<string, string>()
const numberOf = (said: string) => { numbers.set(said, numbers.get(said) ?? newId()); return numbers.get(said)! }
