import { type ReactNode, useEffect, useState } from "react"
import { entryRoute, hrefOf, type Route } from "../app.ts"
import { entryAsks, entryNeeds, entryPlace, type InboxEntry } from "../model/inbox.ts"
import { tr } from "../model/language.ts"
import { type Happening, happeningName } from "../model/happened.ts"
import { DoneDays } from "../model/history.ts"
import { plain } from "../model/markdown.ts"
import { doneToday, section, standing, type Todo, worksOf } from "../model/tasks.ts"
import { clock, type Ms } from "../model/times.ts"
import { LatelyBars } from "./done.tsx"
import { entryPicture } from "./enclosed.tsx"
import { happenedColor, happenedSign } from "./happened.tsx"
import { Icon } from "./icons.tsx"
import { stageColor } from "./tasks.tsx"
import { Numbered } from "./lines.tsx"
import { useTaskDays } from "./lists.tsx"
import { useApp, useWatched } from "./use.ts"

// The cards over the projects: what waits, the tasks, and what there is instead of a connection (InboxView.swift, AllTasks.swift, OfflineNote.swift).

/** Where the inbox is seen whole, and what happened with the tasks. */
export const inboxAt: Route = { at: "inbox" }, feedAt: Route = { at: "feed" }

/** What waits for an answer, of all the projects: the first ones, and the way to the others. */
export function Waits({ all }: { all: InboxEntry[] }) {
  const most = 3, rest = all.length - most
  return <section className="waits"><a className="card-head" href={hrefOf(inboxAt)}><Icon of="trayFull" color="var(--attention)" /><b>{tr("Inbox", "Входящие")}</b><b className="count">{all.length}</b><span className="at-end muted">{tr("All", "Все")}</span><Icon of="right" size={12} /></a>
    {all.slice(0, most).map(e => <WaitRow key={e.id} e={e} />)}
    {rest > 0 && <a className="more" href={hrefOf(inboxAt)}>{tr(`${rest} more`, `и ещё ${rest}`)}</a>}</section>
}
export function WaitRow({ e }: { e: InboxEntry }) {
  const href = hrefOf(entryRoute(e)), asks = plain(entryAsks(e)) || e.title || "", picture = e.pictures?.[0]
  const inside = <><Icon of={e.need === "allow" ? "lock" : e.need === "do" ? "hand" : e.need === "know" ? "info" : e.failed ? "warning" : "question"} size={15} color="var(--attention)" /><div>
    {asks && <div className="clamp2"><Numbered of={asks} /></div>}{e.command && <div className="mono cut">{e.command}</div>}<div className="small cut"><span className="violet">{entryPlace(e)}</span><span className="muted"> · {entryNeeds(e)}</span></div></div>{picture && <Thumb key={picture.id} path={entryPicture(e.id, picture, true)} />}</>
  return <a className="wait-row" href={href}>{inside}</a>
}
/** Small, and not pressed by itself: the row is. */
function Thumb({ path }: { path: string }) {
  const app = useApp(), [shot, set] = useState(() => app.pictures.now(path)), online = useWatched(app).link.state === "online"
  useEffect(() => { let mine = true; if (!shot && online) app.pictures.get(path).then(s => { if (mine) set(s) }, () => {}); return () => { mine = false } }, [path, online])
  return <span className="wait-thumb">{shot && <img src={shot.url} alt="" draggable={false} />}</span>
}

export function TaskCounts({ all, on, now }: { all: Todo[]; on: boolean; now: Ms }) {
  const app = useApp(), of = (s: string) => all.filter(t => standing(t) === s), counts = [["needs_you", of("needs_you").length], ["running", worksOf(of("running")).length], ["waiting", of("waiting").length], ["new", of("new").length]] as const, done = doneToday(all, now)
  const days = useTaskDays().all, feed: Happening | undefined = app.list?.rest.feed, href = hrefOf({ at: "tasks" })
  return <section className={"counts tasks" + (on ? " on" : "")}><a href={href}><div className="card-head"><Icon of="list" color="var(--violet)" /><b>{tr("Tasks", "Задачи")}</b><span className="at-end muted">{tr("All", "Все")}</span><Icon of="right" size={12} /></div>
    <div className="count-row">{counts.filter(([s, n]) => n > 0 || s !== "waiting").map(([s, n]) => <span key={s}><b style={{ color: n ? stageColor[s] : "var(--faint)" }}>{n}</b><span>{section(s)}</span></span>)}</div></a>
    <a className="today" href={hrefOf({ at: "history", tab: "tasks" })}><b style={{ color: done ? "var(--accent)" : "var(--faint)" }}>{done}</b><span className="muted">{tr("done today", "готово сегодня")}</span>
      {days && <LatelyBars all={new DoneDays(days, now).lately(done)} />}<Icon of="right" size={11} /></a>
    {feed?.kind && <Happened of={feed} />}</section>
}

/** The last thing that happened with the tasks. */
const Happened = ({ of }: { of: Happening }) => <a className="today last-thing" href={hrefOf(feedAt)}><span className="muted">{tr("Activity", "Лента")}</span><span className={"feed-mark" + (["asked", "failed", "done"].includes(of.kind) ? " strong" : "")} style={{ "--of": happenedColor(of.kind) } as React.CSSProperties}><Icon of={of.kind === "failed" ? "bang" : happenedSign(of.kind)} size={10} /></span>
  <span className="cut grow">{happeningName(of)}</span><span className="time">{clock(of.at)}</span><Icon of="right" size={11} /></a>

/** No connection: whose trouble it is, and what helps (Trouble.swift). */
export function OfflineNote(): ReactNode {
  const app = useApp(), name = app.link.welcome?.name ?? "", [none, set] = useState(() => navigator.onLine === false)
  useEffect(() => { const look = () => set(navigator.onLine === false); addEventListener("online", look); addEventListener("offline", look); return () => { removeEventListener("online", look); removeEventListener("offline", look) } }, [])
  if (app.link.state !== "offline") return null
  const [title, advice] = none ? [tr("There's no internet on this device", "На этом устройстве нет интернета"), tr("The app connects by itself once it's back.", "Когда он появится, приложение подключится само.")]
    : app.link.asleep ? [tr(`${name} is offline`, `Компьютер ${name} не в сети`), tr("Check that it's on, awake and on the internet, and that Lunokod runs on it. The app connects by itself then.", "Проверьте, что он включён, не спит, подключён к интернету и на нём работает Lunokod. Тогда приложение подключится само.")]
    : [tr(`${name} doesn't answer`, `Компьютер ${name} не отвечает`), tr("The internet may be slow, here or there. The app keeps trying by itself.", "Возможно, интернет медленный, здесь или у него. Приложение само пробует снова.")]
  return <section className="offline-note" role="status"><b>{title}</b><p>{advice}</p><button className="link" onClick={() => app.link.hurry()}>{tr("Try again", "Попробовать снова")}</button></section>
}
