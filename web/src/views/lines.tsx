import { Fragment, memo, type ReactNode, useEffect, useMemo, useRef } from "react"
import { type App, hrefOf } from "../app.ts"
import { engineName, type Engine, running } from "../model/agents.ts"
import { entryAsks, type InboxEntry } from "../model/inbox.ts"
import { chatName, isBusy } from "../model/items.ts"
import { saidMessage, tr } from "../model/language.ts"
import { atWork, type ChatRow, doing, type Entry, projectAbout } from "../model/lists.ts"
import { marks, plain } from "../model/markdown.ts"
import { modelLabel } from "../model/models.ts"
import { standing, taskName, type Todo, worksOf } from "../model/tasks.ts"
import { ago, type Ms, moment } from "../model/times.ts"
import { Icon, type Sign } from "./icons.tsx"
import type { Act } from "./menu.tsx"
import { TaskNumber } from "./number.tsx"
import { Beacon } from "./parts.tsx"
import { stageSign, tasksWords, tint } from "./tasks.tsx"
import { useApp } from "./use.ts"

// The rows of the main list, as ChatRow, ListRow and Topics.swift have them: a project or a topic, what's being done there, a swipe and a long press.

/** A line with tasks' numbers marked as everywhere; the row itself is what's pressed. */
export const Numbered = memo(function Numbered({ of }: { of: string }) {
  return <>{useMemo(() => marks(of), [of]).map((r, i) => r.link?.to === "task" ? <TaskNumber key={i} of={r.link.key} still inline /> : <Fragment key={i}>{r.text}</Fragment>)}</>
})
export const asks = (all: InboxEntry[], chat: string) => { const e = all.find(e => e.chat === chat && !e.task); return e && plain(entryAsks(e)) }

export function Line({ kind = "", href, on, light, name, beside, pinned, when, now, marks, from, words, loud, hold }: { kind?: string; href: string; on: boolean; light: ReactNode; name: string; beside?: ReactNode; pinned?: boolean; when?: Ms; now: Ms; marks?: ReactNode; /** The project it was begun from. */ from?: string; words?: string; loud?: string; /** What its menu is of (menu.tsx). */ hold?: string }) {
  return <a className={"row" + kind + (on ? " on" : "")} aria-current={on ? "page" : undefined} href={href} data-hold={hold} draggable={false}><span className="light">{light}</span><div>
    <div className="line"><span className="name cut">{name}</span>{pinned && <Icon of="pin" size={12} color="var(--faint)" label={tr("Pinned", "Закреплён")} />}{beside}<span className="grow" />{marks}{!!when && <span className="time">{ago(when, now)}</span>}</div>
    {from && <div className="from-project line"><Icon of="into" size={12} /><span className="cut">{from}</span></div>}
    {words !== undefined && <div className={"clamp2 says " + (loud ?? "")}><Numbered of={words} /></div>}</div></a>
}
export const AboutAll = () => <span className="of-all"><Icon of="stack" size={14} /><span>{tr("About all projects", "Про все проекты")}</span></span>

/** The model, only where the agent isn't the one new projects begin on: said in every row it's noise. */
function otherModel(app: App, c: ChatRow): string | undefined {
  const start = app.list?.rest.start?.model, e = (c.engine ?? "claude") as Engine
  if (typeof start !== "string" || e === running(start)) return
  return c.model_id || c.model ? modelLabel(app.models ?? [], c.model ?? "", c.model_id).replace(/ \([^()]*\)$/, "") : engineName[e]
}

type Said = { c: ChatRow; name: string; on: boolean; tasks: Todo[]; asked?: string; now: Ms; sign?: Sign; /** The chat about all the projects: a card of its own among the others. */ hall?: boolean; hold?: string }
export function ChatLine(p: Said) { const app = useApp(); return <Said {...p} lost={!p.c.waiting && app.notSent(p.c.id)} model={otherModel(app, p.c)} /> }
const Said = memo(function Said({ c, name, on, tasks, asked, now, sign, hall, hold, lost, model }: Said & { lost: boolean; model?: string }) {
  const own = atWork(c, tasks), unread = !!c.unread && !own && !c.waiting, n = c.todos ?? 0
  const glow = c.waiting ? "waiting" : isBusy(c) ? "busy" : unread ? "unread" : "idle"
  let words = plain(c.preview ?? "").replace(/\s*\n\s*/g, " ").replace(/^• /, "")
  if (words.startsWith("You: ")) words = tr("You: ", "Вы: ") + words.slice(5) // the computer's
  if (own) words = doing(c) ?? (c.status === "thinking" ? tr("Thinking…", "Думает…") : tr("Working…", "Работает…"))
  if (lost) words = tr("Your message wasn't sent", "Ваше сообщение не отправлено")
  if (c.waiting) words = asked || tr("Waiting for your answer", "Ждёт вашего ответа")
  return <Line kind={hall ? " all-of-them" : ""} href={hrefOf({ at: "chat", chat: c.id })} on={on} name={name} hold={hold} beside={<>{hall && <AboutAll />}{model && <span className="model-tag cut">{model}</span>}</>} pinned={c.pinned} when={moment(c.updated)} now={now}
    from={c.topic_of && saidMessage(c.topic_of)} words={words} loud={c.waiting ? "attention" : lost ? "bad" : unread ? "bright" : ""}
    light={sign && glow === "idle" ? <Icon of={sign} size={14} color="var(--violet)" /> : <Beacon is={glow} label={c.waiting ? tr("Waiting for you", "Ждёт вас") : unread ? tr("Something new", "Есть новое") : isBusy(c) ? tr("Working", "Работает") : undefined} />}
    marks={<>{n > 0 && <span className="mark" title={tasksWords(n)} style={{ color: c.need_you ? "var(--attention)" : undefined }}><Icon of="list" size={13} />{n}</span>}{!!c.background && <span className="mark accent" title={tr(`${c.background} in the background`, `${c.background} в фоне`)}><Icon of="timer" size={13} />{c.background > 1 && c.background}</span>}</>} />
})

/** What's being done in the project, under its row: the way to that very task. Those done in one session are one card. */
function Works({ chat, tasks }: { chat: string; tasks: Todo[] }) {
  const all = worksOf(tasks.filter(t => t.chat === chat && standing(t) === "running"))
  if (!all.length) return null
  return <div className="works">{all.map(w => <a key={w[0].id} href={hrefOf({ at: "task", chat, task: w[0].id })} style={{ "--edge": tint(w[0]) } as React.CSSProperties}><Icon of={stageSign[standing(w[0])]} size={14} color={tint(w[0])} /><span>{w.map(t => <span key={t.id} className="cut"><Numbered of={taskName(t)} /></span>)}</span><Icon of="right" size={11} color="var(--faint)" /></a>)}</div>
}

/** A project in the list. */
export function ProjectLine({ e, on, tasks, waiting, now }: { e: Entry; on: boolean; tasks: Todo[]; waiting: InboxEntry[]; now: Ms }) {
  const app = useApp()
  return <Slide left={{ name: e.pinned ? tr("Unpin", "Открепить") : tr("Pin", "Закрепить"), of: "pin", go: () => app.place(e, { pinned: !e.pinned }) }} right={{ name: e.archived ? tr("Unarchive", "Вернуть из архива") : tr("Archive", "В архив"), of: "archive", go: () => app.place(e, { archived: !e.archived }) }}>
    {e.chat ? <><ChatLine c={e.chat} name={e.name} on={on} tasks={tasks} asked={asks(waiting, e.chat.id)} now={now} hold={e.id} /><Works chat={e.chat.id} tasks={tasks} /></>
      : <Line href={hrefOf({ at: "new", project: e.name })} on={on} light={<span className="hollow" />} name={e.name} pinned={e.pinned} when={e.active} now={now} hold={e.id}
        words={e.project?.folder === "gone" ? tr("The folder isn't there", "Папка не найдена") : projectAbout(e.project) ?? ""} loud={e.project?.folder === "gone" ? "attention" : ""} />}</Slide>
}
export const TopicLine = ({ c, on, tasks, waiting, now }: { c: ChatRow; on: boolean; tasks: Todo[]; waiting: InboxEntry[]; now: Ms }) =>
  <div className="slide"><ChatLine c={c} name={chatName(c)} on={on} tasks={tasks} asked={asks(waiting, c.id)} now={now} hold={c.id} /></div>

/** What a long press on a row offers: the swipes, and the project's other places. */
export function actsOf(app: App, e: Entry): Act[] {
  const c = e.chat
  return [
    { name: e.pinned ? tr("Unpin", "Открепить") : tr("Pin", "Закрепить"), of: "pin", go: () => app.place(e, { pinned: !e.pinned }) },
    { name: e.archived ? tr("Unarchive", "Вернуть из архива") : tr("Archive", "В архив"), of: "archive", go: () => app.place(e, { archived: !e.archived }) },
    ...c?.unread ? [readAct(app, c)] : [],
    ...c ? [{ name: tr("Tasks", "Задачи"), of: "list" as Sign, go: () => { location.hash = hrefOf({ at: "todos", chat: c.id }) } }] : [],
    { name: tr("Files", "Файлы"), of: "folder", go: () => { location.hash = hrefOf({ at: "files", project: e.folder }) } },
    { name: tr("Rename", "Переименовать"), of: "pencil", apart: true, go: () => app.ask({ rename: { name: e.folder, project: e.folder, chat: c?.id } }) },
    { name: tr("About the project", "О проекте"), of: "info", go: () => app.ask({ about: e.folder }) },
  ]
}
export const topicActs = (app: App, c: ChatRow): Act[] => [...c.unread ? [readAct(app, c)] : [], { name: tr("Rename", "Переименовать"), of: "pencil", go: () => app.ask({ rename: { name: chatName(c), chat: c.id } }) }]
export const readAct = (app: App, c: ChatRow): Act => ({ name: tr("Mark as read", "Отметить прочитанным"), of: "check", go: () => app.read(c.id) })

const OPEN = 88
/** A row moved by a finger, as the system's list: to the right is `left`, to the left `right`; far enough does it at once, a little leaves the button open. */
function Slide({ left, right, children }: { left: Act; right: Act; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null), acts = useRef({ left, right })
  acts.current = { left, right }
  useEffect(() => {
    const box = ref.current!, row = box.lastElementChild as HTMLElement
    let from: { x: number; y: number; at: number } | undefined, moves = false, x = 0
    const put = (to: number, slow: boolean) => {
      x = to; row.style.transition = slow ? "translate .25s cubic-bezier(.2, .8, .2, 1)" : "none"; row.style.translate = to ? `${to}px` : ""
      box.style.setProperty("--by", `${Math.abs(to)}px`); box.classList.toggle("to-right", to > 0); box.classList.toggle("to-left", to < 0); box.classList.toggle("far", Math.abs(to) > box.clientWidth * .55)
    }
    const down = (e: TouchEvent) => { const t = e.touches[0]; moves = false; from = e.touches.length === 1 && t.clientX > 24 ? { x: t.clientX, y: t.clientY, at: x } : undefined } // from the very edge it's Safari's way back
    const move = (e: TouchEvent) => {
      if (!from || document.querySelector("dialog[open]")) return
      const t = e.touches[0], dx = t.clientX - from.x, dy = t.clientY - from.y
      if (!moves) {
        if (Math.hypot(dx, dy) < 8) return
        if (Math.abs(dx) < Math.abs(dy) * 1.3 || !e.cancelable) { from = undefined; return }
        moves = true
      }
      e.preventDefault(); put(from.at + dx, false)
    }
    const up = (e: TouchEvent) => {
      if (!from || !moves) { if (x && from && row.contains(e.target as Node)) { e.preventDefault(); put(0, true) } from = undefined; return }
      from = undefined
      const far = box.classList.contains("far"), act = x > 0 ? acts.current.left : acts.current.right
      if (far) { put(0, true); act.go() } else put(Math.abs(x) > OPEN / 2 ? Math.sign(x) * OPEN : 0, true)
    }
    const away = (e: Event) => { if (x && !box.contains(e.target as Node)) put(0, true) }, press = (e: Event) => { if (x && !row.contains(e.target as Node)) put(0, true) }
    const cut = () => { from = undefined; put(0, true) }
    box.addEventListener("touchstart", down, { passive: true }); box.addEventListener("touchmove", move, { passive: false }); box.addEventListener("touchend", up, { passive: false }); box.addEventListener("touchcancel", cut); box.addEventListener("click", press)
    document.addEventListener("touchstart", away, { passive: true })
    return () => { box.removeEventListener("touchstart", down); box.removeEventListener("touchmove", move); box.removeEventListener("touchend", up); box.removeEventListener("touchcancel", cut); box.removeEventListener("click", press); document.removeEventListener("touchstart", away) }
  }, [])
  // The buttons are the finger's alone: the same is in the menu of the row, and a keyboard doesn't stop on what isn't seen
  const button = (a: Act, side: string) => <button className={"slid " + side} tabIndex={-1} aria-hidden onClick={a.go}><span><Icon of={a.of} size={19} />{a.name}</span></button>
  return <div ref={ref} className="slide">{button(left, "pin")}{button(right, "put-away")}<div className="slides">{children}</div></div>
}
