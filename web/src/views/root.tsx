import "../style.css" // here, not in main.tsx: remote.tsx is to have the same
import "../files.css"
import "../tasks.css"
import "../task.css"
import { type ReactNode, useEffect } from "react"
import { type App, cameFrom, goBack, hrefOf, leave, type Route, routeOf } from "../app.ts"
import { tr } from "../model/language.ts"
import { AsideChat } from "./aside.tsx"
import { ChangesPage } from "./changes.tsx"
import { ChatPane } from "./chat.tsx"
import { Viewer } from "./enclosed.tsx"
import { FilesPage } from "./files.tsx"
import { Home, NewChat, Nothing } from "./home.tsx"
import { EntryPage, InboxPage } from "./inbox.tsx"
import { useKeyboard } from "./keyboard.ts"
import { KeysPanel, useKeys } from "./keys.tsx"
import { Empty, IconPress, Press } from "./parts.tsx"
import { Asked } from "./project.tsx"
import { ReplyOver } from "./quotes.tsx"
import { FoundPane, SearchPane } from "./search.tsx"
import { DevicesPage, DictationPage, inSheets, SettingsPage, SettingsSheets } from "./settings.tsx"
import { Stack } from "./stack.tsx"
import { TalkPane } from "./talk.tsx"
import { TaskPane } from "./task.tsx"
import { HistoryPage } from "./done.tsx"
import { Activity } from "./happened.tsx"
import { NewTask } from "./newtask.tsx"
import { AllTasks, CrossHead, ProjectTasks } from "./tasks.tsx"
import { UsageOfPage, usageOfTitle, UsagePage } from "./usage.tsx"
import { AppContext, ChatContext, useApp, useOpenChat, useWatched, useWide } from "./use.ts"
import { copyWritten } from "./number.tsx"

document.addEventListener("copy", copyWritten)

/** What the page for other devices shows in place of what's here (tie.tsx): it's given from outside, so that the page on the computer itself has none of it. */
export type Remote = { out(): ReactNode; away(app: App): ReactNode; page(back?: () => void): ReactNode }

/** One pane, two or three, by the room there is. */
export function Root({ app, remote }: { app: App; remote?: Remote }) {
  useWatched(app)
  useKeys(app)
  useKeyboard()
  const s = app.link.state
  if (s === "out" && remote) return remote.out()
  if (s === "out" || s === "ticket") return <Door old={s === "ticket"} again={() => app.link.retry()} />
  if (s === "connecting" && !app.link.welcome) return <div className="wait full"><span className="spinner big" /></div>
  if (!app.link.welcome && remote) return remote.away(app)
  if (!app.link.welcome) return <div className="door"><Empty title={tr("The computer can't be reached", "Компьютер не отвечает")} words={tr("Lunokod isn't running on it, or is just starting. The page connects by itself.", "Lunokod на нём не запущен или только запускается. Страница подключится сама.")} /><Press onClick={() => app.link.hurry()}>{tr("Try again", "Попробовать снова")}</Press></div>
  return <AppContext value={app}><Panes route={app.route} remote={remote} /><ReplyOver />{app.keys && <KeysPanel />}{app.shown && <Viewer of={app.shown} />}{app.asks && <Asked key={"rename" in app.asks ? "name" : app.asks.about} of={app.asks} />}{app.notice && <div className="notice" role="status">{app.notice}</div>}</AppContext>
}

function Panes({ route, remote }: { route: Route; remote?: Remote }) {
  const wide = useWide(1240), room = useWide(800), app = useApp(), n = app.waiting.length
  useEffect(() => { document.title = (n ? `(${n}) ` : "") + "Lunokod"; return () => { document.title = "Lunokod" } }, [n])
  if (!room) return <Stack draw={href => <One route={routeOf(href)} remote={remote} />} />
  // A task's changes are two columns of code: they get the whole window; a project's files, if it isn't wide enough for three
  const two = room && route.at !== "changes" && (wide || route.at !== "files")
  return <One route={route} remote={remote} two={two} />
}
/** The screen of one place, with the list beside it where there's room. */
function One({ route, remote, two = false }: { route: Route; remote?: Remote; two?: boolean }) {
  if (!two && (route.at === "home" || inSheets(route.at))) return <><Home route={route} />{route.at !== "home" && <SettingsSheets at={route.at} />}</>
  return <div className="panes">{two && <Home route={route} />}{route.at === "computer" && remote ? remote.page(two ? undefined : () => goBack({ at: "home" })) : <Main route={route} back={!two} />}</div>
}

function Main({ route, back }: { route: Route; back: boolean }) {
  const app = useApp()
  switch (route.at) {
    case "home": case "computer": return <Nothing />
    case "inbox": return <Side title={route.chat ? tr("Questions", "Вопросы") : tr("Inbox", "Входящие")} back={route.chat ? { at: "chat", chat: route.chat } : back ? { at: "home" } : undefined} main><InboxPage key={route.chat} chat={route.chat} /></Side>
    case "entry": return <EntryPage key={route.entry} id={route.entry} narrow={back} />
    case "tasks": return <Side title={tr("Tasks", "Задачи")} back={back ? { at: "home" } : undefined} main><AllTasks /></Side>
    case "newTask": return <NewTask />
    case "history": return <Side title={route.tab === "usage" ? tr("Agents and usage", "Агенты и расход") : tr("Done tasks", "Сделанные задачи")} back={{ at: "tasks" }} main><HistoryPage tab={route.tab} /></Side>
    case "feed": return <Side title={tr("Activity", "Лента")} back={back ? { at: "home" } : { at: "tasks" }} main><Activity /></Side>
    case "files": return <FilesPage key={route.project} route={route} />
    case "changes": return <ChangesPage key={route.task} route={route} />
    case "new": return <NewChat key={route.project} of={route} back={back} />
    case "topic": case "general": return <NewChat key={route.at} of={{ at: route.at }} back={back} />
    case "aside": return <AsideChat key={route.item} route={route} />
    case "settings": return <Alone title={tr("Settings", "Настройки")} back={back ? { at: "home" } : undefined}><SettingsPage /></Alone>
    case "devices": return <Alone title={tr("Devices", "Устройства")} back={{ at: "settings" }}><DevicesPage /></Alone>
    case "dictation": return <Alone title={tr("Dictation", "Диктовка")} back={{ at: "settings" }}><DictationPage /></Alone>
    case "usage": return <Alone title={tr("Agents and usage", "Агенты и расход")} back={back ? app.before ?? { at: "home" } : undefined}><UsagePage /></Alone>
    case "usageOf": return <Alone key={hrefOf(route)} title={usageOfTitle(app, route)} back={{ at: "usage" }}><UsageOfPage of={route} /></Alone>
    default: return <ChatPanes route={route} back={back} />
  }
}

/** A chat, and beside it, where it's wide, the project's tasks or one of them. */
function ChatPanes({ route, back }: { route: Route & { at: "chat" | "todos" | "task" | "talk" | "search" | "found" }; back: boolean }) {
  const app = useApp(), three = useWide(1240), open = useOpenChat(app, route.chat), topic = open.model.meta.project.startsWith("topic/")
  const here: Route = { at: "chat", chat: route.chat }, todos: Route = { at: "todos", chat: route.chat }
  const found = route.at === "found" && <FoundPane key={route.item} open={open} route={route} back={!three} />
  const side = route.at === "search" || found && three ? <SearchPane key={"s " + route.chat} open={open} route={route as Route & { at: "search" | "found" }} narrow={!three} /> : found ? null : route.at === "task" ? <TaskPane key={route.task} id={route.task} back={cameFrom()?.at === "inbox" ? () => leave({ at: "inbox" }) : app.over ?? todos} />
    : route.at === "talk" ? <TalkPane key={"t " + route.task} id={route.task} />
    : route.at === "todos" && !three ? <section className="pane side over-chat"><CrossHead title={tr("Tasks", "Задачи")} to={here} /><div className="page"><div className="page-in"><ProjectTasks /></div></div></section>
    : three && !topic ? <Side title={tr("Tasks", "Задачи")}><div className="page"><div className="page-in"><ProjectTasks /></div></div></Side> : null
  return <ChatContext value={open}>{(three || route.at === "chat") && <ChatPane open={open} back={back} tasks={!three} over={three && found || undefined} />}{!three && found}{side}</ChatContext>
}
/** A page that has no chat beside it. */
const Alone = ({ title, back, children }: { title: string; back?: Route; children: ReactNode }) => <Side title={title} back={back} main><div className="page"><div className="page-in">{children}</div></div></Side>
function Side({ title, back, main, children }: { title: string; back?: Route | (() => void); main?: boolean; children: ReactNode }) {
  return <section className={"pane side" + (main ? " main" : "")}><header>{back && <IconPress of="left" label={tr("Back", "Назад")} onClick={() => typeof back === "function" ? back() : goBack(back)} />}<div className="head-name"><h1 className="cut">{title}</h1></div></header>{children}</section>
}

/** This browser isn't let in yet. */
function Door({ old, again }: { old: boolean; again(): void }) {
  return <div className="door"><img src="/icon.svg" width={72} height={72} alt="" />
    <h1>{old ? tr("This link doesn't work any more", "Эта ссылка больше не действует") : tr("This browser isn't let in yet", "Этот браузер ещё не подключён")}</h1>
    <p className="muted">{old ? tr("A link lets one browser in, once, within ten minutes. Get a new one: run this in the computer's Terminal.", "Ссылка подключает один браузер, один раз и в течение десяти минут. Получите новую: выполните это в Терминале на компьютере.")
      : tr("Run this in the computer's Terminal: the page opens and lets this browser in.", "Выполните это в Терминале на компьютере: страница откроется и подключит браузер.")}</p>
    <pre className="command">~/.local/bin/lunokod web</pre><Press onClick={again}>{tr("Try again", "Попробовать снова")}</Press></div>
}
