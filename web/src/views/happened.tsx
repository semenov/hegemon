import { useMemo, useState } from "react"
import { hrefOf } from "../app.ts"
import { type Happening, happened, happeningName, happeningWords, isQuietly, lastOfEach } from "../model/happened.ts"
import { byDay, DoneDays, Pages, tasksQuery } from "../model/history.ts"
import { tr } from "../model/language.ts"
import { standing } from "../model/tasks.ts"
import { clock } from "../model/times.ts"
import { Icon, type Sign } from "./icons.tsx"
import { kept, Older, Scrolls, useFresh, why } from "./lists.tsx"
import { Empty } from "./parts.tsx"
import { useApp, useEvery, useNow, useWatched } from "./use.ts"
import { Numbered } from "./lines.tsx"

export const happenedSign = (kind: string): Sign => {
  switch (kind) {
    case "added": return "plus"
    case "started": return "play"
    case "asked": return "question"
    case "answered": case "restored": case "undone": return "back"
    case "done": return "check"
    case "reopened": return "again"
    case "cancelled": return "cross"
    case "returned": return "forth"
    case "review": return "branch"
    case "project": return "folder"
    default: return "dot"
  }
}
export const happenedColor = (kind: string) => kind === "asked" || kind === "failed" ? "var(--attention)" : kind === "added" || kind === "answered" ? "var(--link)" : kind === "project" || kind === "review" ? "var(--violet)" : kind === "cancelled" || kind === "undone" ? "var(--muted)" : "var(--accent)"

/** What happened in all the projects, the latest first (Feed.swift). */
export function Activity() {
  const app = useWatched(useApp()), list = kept(app, "feed list", () => new Pages<Happening>(why)), { rows, problem, loaded } = useWatched(list), now = useNow(60_000), [top, atTop] = useState(true), days = useMemo(() => new DoneDays([], now), [now])
  // The latest there was when it was last open here: what's over it is new. Stays while it's open.
  const key = "feedSeen." + (app.link.welcome?.name ?? ""), [seen] = useState(() => kept(app, "feed seen", () => { try { return +(localStorage.getItem(key) ?? 0) } catch { return 0 } }))
  const load = (keep: boolean) => (keep ? list.load(true) : list.ask(after => app.link.call("GET", tasksQuery("feed", { after })))).then(() => { const at = list.rows[0]?.at; if (at) try { localStorage.setItem(key, `${at}`) } catch { /* then all of it is new the next time */ } })
  useEvery(600_000, list, () => { load(list.loaded) })
  useFresh(JSON.stringify(app.list?.rest.feed ?? null), top, () => { load(true) })
  const last = lastOfEach(rows), waiting = new Set((app.list?.tasks.rows ?? []).filter(t => standing(t) === "needs_you").map(t => t.id)), first = seen && (rows[0]?.at ?? 0) > seen ? rows.find(r => r.at <= seen)?.id : undefined
  return <Scrolls page="feed" top={atTop} end={() => { list.more() }}>
    {problem ? <Empty title={problem} /> : !loaded ? <div className="wait"><span className="spinner big" /></div> : !rows.length ? <Empty title={tr("Nothing has happened yet", "Пока ничего не происходило")} />
      : <div className="by-day happened">{byDay(rows, r => days.day(r.at)).map(g => <section key={g.day}><h2>{days.title(g.day)}</h2>{g.rows.map(r => <div key={r.id}>
        {r.id === first && <div className="seen"><span>{tr("New since last time is above", "Выше — новое с прошлого раза")}</span></div>}
        <One of={r} waits={(r.kind === "asked" || r.kind === "failed") && !!r.task && last.get(r.task) === r.id && waiting.has(r.task)} /></div>)}</section>)}<Older of={list} /></div>}
  </Scrolls>
}

function One({ of: r, waits }: { of: Happening; waits: boolean }) {
  const app = useApp(), words = happeningWords(r), strong = waits || r.kind === "done", c = happenedColor(r.kind), here = !!r.task && app.list?.tasks.rows.some(t => t.id === r.task)
  const inside = <><span className={"event-sign" + (r.kind === "project" ? " full" : "")} style={strong ? { background: c, color: "var(--ground)" } : { background: `color-mix(in srgb, ${c} 14%, transparent)`, color: c }}>{r.kind === "failed" ? "!" : <Icon of={happenedSign(r.kind)} size={14} />}</span>
    <span className="grow"><span className="line"><span className={"clamp2 " + (isQuietly(r) && !waits ? "muted" : "strong")}>{happeningName(r)}</span><span className="time at-end">{clock(r.at)}</span></span>
      <span className="small faint">{r.kind !== "project" && <><span className="violet">{r.project || tr("General chat", "Общий чат")}</span> · </>}<span className={waits ? "attention" : r.kind === "done" ? "accent" : undefined}>{happened(r, waits)}</span></span>
      {words && <span className={"words " + (waits ? "attention clamp3" : "muted clamp2")}><Numbered of={words} /></span>}</span></>
  if (!r.chat) return <button className="thing" onClick={() => app.tell(tr("Its project's chat is gone.", "Чата её проекта больше нет."))}>{inside}</button>
  // Finished long ago, it's in no list: asked for by its number
  if (r.task && !here && r.key) return <button className="thing" onClick={() => app.openTask(r.key!)}>{inside}</button>
  return <a className="thing" href={hrefOf(r.task ? { at: "task", chat: r.chat, task: r.task } : { at: "chat", chat: r.chat })}>{inside}</a>
}
