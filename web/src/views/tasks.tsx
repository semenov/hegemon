import { type CSSProperties, memo, type ReactNode, useEffect, useRef, useState } from "react"
import { bgName, engineTitle, type Item } from "../model/items.ts"
import { many, said, tr } from "../model/language.ts"
import { plain } from "../model/markdown.ts"
import {
  agentAndMoney, asker, attachedWords, canStart, doer, everywhere, isMarkdown, isParked, isUndone, mergeBrief, ofProject, type Queued, questionWords, section, type Section, sharedOf, signedOut, signedOutWords, skippedWords, type Stage, standing, stateName,
  statusOf, taskAttached, taskName, taskTime, type Thing, thingMoved, thingWords, togetherWords, toMerge, type Todo, waiting, waitsFor,
} from "../model/tasks.ts"
import { running } from "../model/times.ts"
import { DoneDays } from "../model/history.ts"
import { type Asked, askedWords, autoNote, fewWords, heldBy, holdWords, movable, movedTo, schedulesOf, together } from "../model/queue.ts"
import { goBack, hrefOf, type OpenChat, type Route } from "../app.ts"
import { type Finding, LatelyBars, useFound } from "./done.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { among, Older, Scrolls, useKept, useTaskDays } from "./lists.tsx"
import { WithMenu } from "./hold.tsx"
import { usePlaces } from "./newtask.tsx"
import { Movable } from "./order.tsx"
import { SchedulesRow } from "./schedules.tsx"
import { Beacon, connectionWords, Empty, IconPress, OwnNumber, Panel, PanelHead } from "./parts.tsx"
import { Text, Words } from "./prose.tsx"
import { SearchField } from "./search.tsx"
import { useApp, useChat, useNow, useWatched } from "./use.ts"
import { Numbered } from "./lines.tsx"

/** One color and sign for a state everywhere. */
export const stageColor: Record<Stage, string> = { needs_you: "var(--attention)", running: "var(--accent)", done: "var(--accent)", review: "var(--violet)", waiting: "var(--violet)", new: "var(--link)", cancelled: "var(--muted)" }
export const stageSign: Record<Stage, Sign> = { needs_you: "alertFull", running: "dotted", done: "check", review: "branch", waiting: "hourglass", new: "circle", cancelled: "cross" }
/** The card's edge: quieter once it's over. */
const edge = (t: Todo) => { const s = statusOf(t), c = tint(t); return s === "done" || s === "cancelled" ? `color-mix(in srgb, ${c} 40%, transparent)` : c }
export const tint = (t: Todo) => isUndone(t) ? "var(--muted)" : stageColor[standing(t)]

/** Of a task in the chat: as it is now, or as it was if it's no longer in the list. */
export function ChatTask({ item }: { item: Item }) {
  const chat = useWatched(useChat()!.model), was = item.todo
  if (!was) return null
  const live = chat.task(was.id), gone = item.state === "deleted" ? tr("Deleted", "Удалена") : item.state === "chat" ? tr("Started in the chat", "Начата в чате") : undefined
  return <TaskCard t={live ?? was} gone={gone} href={!live && item.state ? undefined : hrefOf({ at: "task", chat: chat.id, task: was.id })} />
}

/** The same everywhere: a colored edge for the state, the title on top; state, time and number on a quiet line below. */
export const TaskCard = memo(function TaskCard({ t, gone, project, href, on, found }: { t: Todo; gone?: string; project?: string; href?: string; on?: boolean; /** The words around what was looked for. */ found?: string }) {
  const color = gone ? "var(--faint)" : tint(t), says = found ? [null, plain(found)] : detail(t), needs = statusOf(t) === "needs_you"
  const inside: ReactNode = <>
    {project && <div className="small violet strong cut">{project}</div>}
    <div className={"task-title " + (t.title ? "clamp2" : "clamp3") + (statusOf(t) === "cancelled" ? " muted" : "")}><Words of={t.title || taskWhole(t)} /></div>
    {says && <div className={"task-says" + (needs ? " attention clamp2" : " cut")}>{says[0] && <b>{says[0]}: </b>}<Numbered of={says[1] ?? ""} /></div>}
    {!gone && <><Runs t={t} />{t.things?.[0] && <Line of={t.things[0]} />}</>}
    <Meta t={t} gone={gone} color={color} />
  </>
  return href ? <a className={"task" + (on ? " on" : "")} style={{ "--edge": gone ? color : edge(t) } as CSSProperties} href={href}>{inside}</a> : <div className="task" style={{ "--edge": gone ? color : edge(t) } as CSSProperties}>{inside}</div>
})
const taskWhole = (t: Todo) => isMarkdown(t) ? plain(t.text ?? "") : t.text ?? ""

/** In the line for something there's only one of, and who has moved it there. */
function Line({ of }: { of: Thing }) {
  const moved = thingMoved(of)
  return <><div className="small muted line"><Icon of="order" size={12} />{thingWords(of)}</div>{moved && <div className="small muted clamp2">{moved}</div>}</>
}

/** What it left running. */
export function Runs({ t }: { t: Todo }) {
  const s = statusOf(t), long = s === "new" || s === "running" ? t.long ?? [] : [], all = long.length ? long : s === "running" ? t.background ?? [] : [], now = useNow(1000, all.length > 0)
  if (!all.length) return null
  return <><div className="small muted line"><Icon of="timer" size={13} color="var(--accent)" /><span className="cut">{bgName(all[0])}{all.length > 1 && tr(` and ${all.length - 1} more`, ` и ещё ${all.length - 1}`)}</span>{all[0].start && <span className="time">{running(Math.max(0, now - all[0].start))}</span>}</div>
    {long[0]?.last && <div className="mono small muted cut">{long[0].last}</div>}</>
}

/** The one thing that matters now, and what it is. */
function detail(t: Todo): [string | null, string] | null {
  const s = statusOf(t), out = signedOut(t.signin, t.skipped)
  if (out) return [null, signedOutWords(out)]
  const skipped = skippedWords(t)
  if (skipped) return t.failed ? [null, plain(skipped)] : [tr("Question", "Вопрос"), plain(questionWords(t) ?? skipped)]
  if (s === "cancelled") return t.result ? [tr("Why", "Почему"), plain(t.result)] : null
  if (s === "new" && t.lost) return [null, tr(`Continues the cancelled ${t.lost.key}`, `Продолжала отменённую ${t.lost.key}`)]
  if (t.result) return [tr("Result", "Результат"), plain(t.result)]
  const a = s === "new" && asker(t)
  if (a) return [tr(`${a.project} asks`, `${a.project} спрашивает`), plain(a.asks ?? "")]
  if (isParked(t)) { const w = waitsFor(t); if (w) return [null, w] }
  if (toMerge(t)) return [null, mergeBrief(t)]
  if (s === "new" && t.continues) return [tr("Continues", "Продолжает"), plain(t.continues.name ?? "")]
  const step = s === "running" ? t.steps?.at(-1)?.text : ""
  return step ? [tr("Now", "Сейчас"), plain(step)] : null
}

/** The state as a badge, then quietly when; the number at the end. */
export function Meta({ t, gone, color, page }: { t: Todo; gone?: string; color: string; page?: boolean }) {
  const now = useNow(60_000, statusOf(t) === "running" && !gone), rest = [!gone && waiting(t), ...taskTime(t, now).split(" · ")].filter(Boolean), has = taskAttached(t), attached = attachedWords(has), number = (has.pictures ?? 0) + (has.files?.length ?? 0) + (has.secrets ?? 0)
  return <div className="meta">
    <span className="badge" style={{ color: gone ? "var(--muted)" : color }}>{!gone && <Icon of={isUndone(t) ? "back" : stageSign[standing(t)]} size={13} />}{gone ?? stateName(t)}</span>
    {rest.length > 0 && <span className="faint rest">{rest.map((w, i) => <span key={i}>{i > 0 && "\u00a0· "}{w}</span>)}</span>}
    {!gone && doer(t) !== "Claude" && <span className="muted">{agentAndMoney(t)}</span>}
    {!gone && !page && t.readonly && <Icon of="eye" size={13} color="var(--faint)" label={tr("Changes no files", "Не меняет файлы")} />}
    {attached && <span className="clip faint" title={tr(`Attached: ${attached}`, `Прикреплено: ${attached}`)}><Icon of="clip" size={12} label={tr(`Attached: ${attached}`, `Прикреплено: ${attached}`)} />{number > 1 && number}</span>}
    {page && t.key && <span className="at-end"><OwnNumber of={t.key} /></span>}
  </div>
}

/** Several that one agent does in one session: what they share is said once, below. */
function SharedCard({ of, project }: { of: Todo[]; project?: string }) {
  const t = sharedOf(of), step = of.flatMap(x => x.steps?.at(-1) ?? []).sort((a, b) => (b.at ?? 0) - (a.at ?? 0))[0]?.text, things = of.flatMap(x => x.things?.[0] ?? [])
  return <div className="task shared" style={{ "--edge": edge(t) } as CSSProperties}>
    {project && <div className="small violet strong cut">{project}</div>}
    <div className="small muted line"><Icon of="stack" size={13} />{togetherWords(of.length)}</div>
    {of.map(x => <WithMenu key={x.id} t={x}><a className="shared-row" href={hrefOf({ at: "task", chat: x.chat ?? "", task: x.id })}><span className="grow task-title clamp2"><Words of={taskName(x)} /></span><Icon of="right" size={11} color="var(--faint)" /></a></WithMenu>)}
    {step && <div className="task-says clamp2"><Numbered of={plain(step)} /></div>}
    <Runs t={t} />{things[0] && <Line of={things[0]} />}
    <Meta t={t} color={tint(t)} />
  </div>
}
/** Cards of tasks; `chat`: all of this one. */
function Cards({ of, chat, project, on, found }: { of: Todo[][]; chat?: string; /** What the card says it's of. */ project?(t: Todo): string | undefined; on?: string; found?: boolean }) {
  return <>{of.map(work => work.length > 1 ? <SharedCard key={work[0].id} of={chat ? work.map(t => ({ ...t, chat })) : work} project={project?.(work[0])} /> : <Card key={(work[0].chat ?? "") + "/" + work[0].id} t={work[0]} chat={chat} project={project?.(work[0])} on={on === work[0].id} found={found} />)}</>
}
export function Card({ t, chat = t.chat, project, on, found }: { t: Todo & { found?: string }; chat?: string; project?: string; on?: boolean; found?: boolean }) {
  const app = useApp()
  // The project's chat is gone: there's no page for it
  if (!chat) return <button className="bare" onClick={() => app.tell(tr("Couldn't open it", "Не удалось открыть") + ". " + tr("Its project's chat is gone.", "Чата её проекта больше нет."))}><TaskCard t={t} project={project} found={t.found} /></button>
  const card = <TaskCard t={t} project={project} href={hrefOf({ at: "task", chat, task: t.id })} on={on} found={found ? t.found : undefined} />
  // Of a found one the page is opened with what came here: it may be in no list
  return <WithMenu t={{ ...t, chat }}>{found ? <div onClickCapture={() => app.keep(t)}>{card}</div> : card}</WithMenu>
}
export const SectionTitle = ({ stage, title, count }: { stage: Stage; title: string; count: number }) => <h2 style={{ color: stageColor[stage] }}>{title} · {count}</h2>
function Sections({ of, moves, ...rest }: { of: Section[]; chat?: string; on?: string; project?(t: Todo): string | undefined; /** Of the queue: which of a part change places, and how one does. */ moves?: { of(s: Stage): Todo[]; go(s: Stage, id: string, to: number): void } }) {
  return <>{of.map(s => {
    const may = moves && (s.stage === "new" || s.stage === "waiting") ? moves.of(s.stage) : []
    if (may.length < 2) return <section key={s.stage}><SectionTitle {...s} /><Cards of={s.works} {...rest} /></section>
    const still = s.works.filter(w => !may.includes(w[0]))
    return <section key={s.stage}><SectionTitle {...s} /><Cards of={still} {...rest} />{may.map((t, i) => <Movable key={t.id} id={t.id} at={i} of={may.length} go={to => moves!.go(s.stage, t.id, to)}><Cards of={[[t]]} {...rest} /></Movable>)}</section>
  })}</>
}
/** Tasks that aren't here yet: on their way, or no connection; never "No tasks". */
function Coming() {
  const s = useWatched(useApp()).link.state
  return s === "offline" ? <Empty title={connectionWords(s)} words={tr("The computer can't be reached", "Компьютер не отвечает")} /> : <div className="wait"><span className="spinner big" /></div>
}

/** Of all the projects, as they stand now, and a search over all there ever were (AllTasks.swift). */
export function AllTasks() {
  const app = useWatched(useApp()), all = app.list?.tasks.rows, now = useNow(60_000), [query, type] = useKept("tasks query", ""), [top, atTop] = useState(true), found = useFound("tasks", query, undefined, undefined, top), places = usePlaces(), searching = !!query.trim()
  const days = useTaskDays()
  if (!all) return <div className="page"><Coming /></div>
  const s = everywhere(all, now), today = s.done.length, name = (t: Todo) => among(app, t.project)
  const held = app.list!.chats.rows.map(c => heldBy(c.auto, now)).find(Boolean), schedules = schedulesOf(app.list!.rest), empty = !s.first.length && !s.queued.length && !s.review.length && !app.given.length
  const counted = days.all && new DoneDays(days.all, now), known = today > 0 || !!counted?.total, latest = [...s.done].sort((a, b) => (b.done ?? 0) - (a.done ?? 0))
  const anything = all.length > 0 || known
  return <Scrolls page="tasks" className="all-tasks" top={atTop} end={searching ? () => { found.pages.more() } : undefined}
    over={anything && <SearchField id="find-task" value={query} set={type} hint={tr("Search all tasks", "Искать по всем задачам")} step={() => {}} enter={() => {}} away={() => type("")} />}
    under={!searching && places?.length ? <div className="new-task"><a href={hrefOf({ at: "newTask" })}><Icon of="plus" size={18} />{tr("New task", "Новая задача")}</a></div> : undefined}>
    {searching ? <Found of={found} name={name} /> : <div className="sections">
      {schedules.length > 0 && <SchedulesRow of={schedules} named />}
      {app.given.map(a => <AskedRow key={a.id} of={a} />)}
      <Sections of={s.first} project={name} />
      {held && !s.queued.length && s.first.some(x => x.stage === "waiting") && <p className="side-note">{holdWords(held)}</p>}
      {s.queued.length > 0 && <section><SectionTitle stage="new" title={section("new")} count={s.queued.reduce((n, q) => n + q.tasks.length, 0)} />
        {held && <p className="side-note">{holdWords(held)}</p>}
        {s.queued.map(q => <QueuedOf key={q.chat} of={q} name={among(app, q.project)} />)}</section>}
      <Sections of={s.review} project={name} />
      {!anything && empty && <Empty title={tr("No tasks", "Задач нет")} words={tr("Ask for something here or in a project's chat, and it becomes a task.", "Попросите о чём-нибудь здесь или в чате проекта, и это станет задачей.")} />}
      {known && <section>
        <a className="done-card" href={hrefOf({ at: "history", tab: "tasks" })} aria-label={tr(`Done today: ${today}. History`, `Готово сегодня: ${today}. История`)}>
          <span className="line"><b className="accent">{tr("Done today", "Готово сегодня")} · {today}</b><span className="at-end">{tr("History", "История")}</span><Icon of="right" size={11} color="var(--faint)" /></span>
          {counted && <LatelyBars all={counted.lately(today)} />}</a>
        <Cards of={latest.slice(0, 5).map(t => [t])} project={name} />
        {latest.length > 5 && <a className="all-of-day" href={hrefOf({ at: "history", tab: "tasks" })}>{tr(`All ${latest.length} done today`, `Все ${latest.length} за сегодня`)}</a>}
      </section>}
      {s.cancelled.length > 0 && <section><SectionTitle stage="cancelled" title={tr("Cancelled today", "Отменены сегодня")} count={s.cancelled.length} /><Cards of={s.cancelled.slice(0, 5).map(t => [t])} project={name} /></section>}
      {anything && <a className="plate plate-row" href={hrefOf({ at: "feed" })}><span className="grow">{tr("Activity", "Лента")}</span><Icon of="right" size={12} color="var(--faint)" /></a>}
    </div>}
  </Scrolls>
}
/** A project's queue: its name leads to all its tasks. */
const QueuedOf = ({ of, name }: { of: Queued; name?: string }) => <>{name && <h3><a href={hrefOf({ at: "todos", chat: of.chat })}>{name}<Icon of="right" size={10.5} color="var(--faint)" /></a></h3>}<Cards of={of.tasks.map(t => [t])} /></>

/** What the search over all tasks has found: those not finished as the list has them, then the finished by pages. */
function Found({ of, name }: { of: Finding; name(t: Todo): string | undefined }) {
  const { pages, days } = of
  if (pages.problem) return <Empty title={pages.problem} />
  if (!pages.loaded) return <div className="wait"><span className="spinner big" /></div>
  const open = pages.extra ?? [], done = pages.rows, cancelled = done.filter(t => statusOf(t) === "cancelled").length, n = Math.max(done.length, cancelled + (days?.reduce((n, d) => n + d.n, 0) ?? 0))
  if (!open.length && !done.length) return <Empty title={tr("Nothing found", "Ничего не нашлось")} words={tr("It looks in the names, texts, reports and numbers of all tasks.", "Поиск идёт по названиям, текстам, отчётам и номерам всех задач.")} />
  return <div className="sections">
    {(["needs_you", "running", "waiting", "new"] as const).map(s => { const rows = open.filter(t => standing(t) === s); return rows.length > 0 && <section key={s}><SectionTitle stage={s} title={section(s)} count={rows.length} /><Cards of={rows.map(t => [t])} project={name} found /></section> })}
    {done.length > 0 && <section><SectionTitle stage="done" title={cancelled ? tr("Done and cancelled", "Готово и отменено") : section("done")} count={n} /><Cards of={done.map(t => [t])} project={name} found /><Older of={pages} /></section>}
  </div>
}

/** Given here and not a task yet: how far it is, a tap leads to the project's chat. */
function AskedRow({ of }: { of: Asked }) {
  const app = useApp(), answered = of.state === "answered"
  return <div className="given-row"><a href={hrefOf({ at: "chat", chat: of.chat })} onClick={() => { if (answered) app.dropAsked(of.id) }}><Beacon is={answered ? "unread" : "busy"} /><span className="grow"><span className="clamp2">{of.text}</span><small>{of.project} · {askedWords(of)}</small></span></a>
    {answered && <IconPress of="cross" size={14} label={tr("Remove", "Убрать")} onClick={() => app.dropAsked(of.id)} />}</div>
}

/** A page that lies over another, as a window of the app's: its name at the left, a cross at the right. */
export function CrossHead({ title, to }: { title: string; to: Route }) {
  return <header className="cross-head"><h1 className="cut">{title}</h1><IconPress of="cross" size={18} label={tr("Close", "Закрыть")} onClick={() => goBack(to)} /></header>
}

// A project's

/** How many go at once: picked here, as the project's rules have it (AtOnce.swift). */
function AtOnce({ open, close }: { open: OpenChat; close(): void }) {
  const app = useApp(), meta = useWatched(open.model).meta, auto = meta.auto, [can, know] = useState<{ most?: number; why?: string }>(), [picked, set] = useState<number>(), wait = useRef(0), is = auto?.serial ? 1 : together(auto), now = picked ?? is, name = tr("Tasks at once", "Сколько задач сразу")
  useEffect(() => { app.link.call("GET", `/api/chats/${meta.id}/parallel`).then(know, () => {}) }, [meta.id])
  const serial = auto?.serial || can?.why, most = Math.max(can?.most ?? 3, is)
  // What the computer says now is so, unless a finger is still at it
  useEffect(() => { if (!wait.current) set(undefined) }, [is])
  /** Sent once the finger has stopped: the numbers on the way start nothing. Goes on if the panel is closed. */
  const step = (n: number) => {
    set(n); clearTimeout(wait.current)
    wait.current = window.setTimeout(async () => { wait.current = 0; if (n === is || !await open.act("auto", { at_once: n })) set(x => x === n ? undefined : x) }, 600)
  }
  return <Panel close={close} label={name}><div className="tasks-panel"><PanelHead title={name} close={close} />
    {!serial && <div className="how-many" role="group" aria-label={name}><button aria-label={tr("One fewer", "На одну меньше")} disabled={now <= 1} onClick={() => step(now - 1)}><Icon of="minus" size={20} /></button>
      <output>{now}</output><button aria-label={tr("One more", "На одну больше")} disabled={now >= most} onClick={() => step(now + 1)}><Icon of="plus" size={20} /></button></div>}
    <p>{serial ? said(serial) : now === 1 ? tr("Tasks that change files go one after another, each in a copy of the project.", "Задачи, которые меняют файлы, идут по одной, каждая в своей копии проекта.")
      : tr("Each in a copy of the project, merged one at a time. Those that change no files go beside them.", "Каждая в своей копии проекта, сливаются по очереди. Те, что не меняют файлы, идут рядом.")}</p>
    {meta.task_rules ? <div className="task-rules"><h3>{tr("The project's rules for tasks", "Правила проекта для задач")}</h3><p className="muted">{tr("Every task of this project gets them. To change them, say so in the chat.", "Их получает каждая задача этого проекта. Чтобы поменять, скажите в чате.")}</p><Text of={meta.task_rules} /></div>
      : !serial && <p className="muted">{tr("What they share here and what must go alone, say in the chat.", "Что у них здесь общее и что делать только по одной, скажите в чате.")}</p>}
  </div></Panel>
}
const noTasks = (agent: string) => {
  switch (agent) {
    case "Codex": return tr("Ask Codex for something in the chat, and it becomes a task here.", "Попросите о чём-нибудь Codex в чате, и здесь появится задача.")
    case "OpenCode": return tr("Ask OpenCode for something in the chat, and it becomes a task here.", "Попросите о чём-нибудь OpenCode в чате, и здесь появится задача.")
    case "Antigravity": return tr("Ask Antigravity for something in the chat, and it becomes a task here.", "Попросите о чём-нибудь Antigravity в чате, и здесь появится задача.")
    default: return tr("Ask Claude for something in the chat, and it becomes a task here.", "Попросите о чём-нибудь Claude в чате, и здесь появится задача.")
  }
}
export function ProjectTasks({ on }: { on?: string }) {
  const app = useWatched(useApp()), open = useChat()!, chat = useWatched(open.model), queue = chat.queue, s = ofProject(queue, chat.done.rows), auto = chat.meta.auto, now = useNow(30_000), [picks, pick] = useState(false)
  if (!chat.loaded) return <Coming />
  const few = fewWords(auto, chat.todos.rows), schedules = schedulesOf(app.list?.rest).filter(x => x.chat === chat.id), byHand = chat.todos.rows.some(t => canStart(t) && (!t.auto || !auto?.on))
  return <div className="sections">
    {chat.meta.project && <section className="auto"><label className="switch"><span><b>{tr("Auto-start", "Автозапуск")}</b><small>{autoNote(auto, chat.todos.rows, now)}</small></span><input type="checkbox" role="switch" checked={!!auto?.on} onChange={e => open.act("auto", { on: e.target.checked })} /></label>
      {auto?.at_once != null && <button className="plate plate-row quiet" onClick={() => pick(true)}><span className="grow">{tr("At once", "Сколько сразу")}{few && <small>{few}</small>}</span><b>{auto.serial ? 1 : together(auto)}</b><Icon of="right" size={12} color="var(--faint)" /></button>}
      {schedules.length > 0 && <SchedulesRow of={schedules} />}
      {byHand && <p className="side-note">{matchMedia("(pointer: coarse)").matches ? tr("To start one yourself, hold a finger on it.", "Чтобы запустить самому, задержите палец на задаче.") : tr("To start one yourself, right-click it.", "Чтобы запустить самому, щёлкните правой кнопкой.")}</p>}
    </section>}
    {s.length ? <Sections of={s} chat={chat.id} on={on} moves={{ of: s => movable(queue, s), go: (s, id, to) => { open.arrange(movedTo(queue, s, id, to)) } }} /> : <Empty title={tr("No tasks", "Задач нет")} words={chat.meta.project ? noTasks(engineTitle(chat.meta.engine)) : tr("From here, tasks go to the projects' own lists.", "Отсюда задачи уходят в списки самих проектов.")} />}
    {picks && <AtOnce open={open} close={() => pick(false)} />}
  </div>
}
export const tasksWords = (n: number) => tr(n === 1 ? "1 task" : `${n} tasks`, many(n, "задача", "задачи", "задач"))
