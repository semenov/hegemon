import { type CSSProperties, memo, type ReactNode } from "react"
import { bgName, type Item } from "../model/items.ts"
import { many, tr } from "../model/language.ts"
import { plain } from "../model/markdown.ts"
import {
  agentAndMoney, attachedWords, doer, everywhere, isMarkdown, isParked, isUndone, mergeWords, ofProject, questionWords, type Section, signedOut, signedOutWords, skippedWords, type Stage, standing, stateName,
  statusOf, taskAttached, taskTime, thingWords, toMerge, type Todo, waiting, waitsFor,
} from "../model/tasks.ts"
import { running } from "../model/times.ts"
import { hrefOf } from "../app.ts"
import { Icon, type Sign } from "./icons.tsx"
import { connectionWords, Empty, TaskNumber } from "./parts.tsx"
import { Words } from "./prose.tsx"
import { useApp, useChat, useNow, useWatched } from "./use.ts"

/** One color and sign for a state everywhere. */
export const stageColor: Record<Stage, string> = { needs_you: "var(--attention)", running: "var(--accent)", done: "var(--accent)", waiting: "var(--violet)", new: "var(--link)", cancelled: "var(--muted)" }
const stageSign: Record<Stage, Sign> = { needs_you: "alertFull", running: "dotted", done: "check", waiting: "hourglass", new: "circle", cancelled: "cross" }
export const tint = (t: Todo) => isUndone(t) ? "var(--muted)" : stageColor[standing(t)]

/** Of a task in the chat: as it is now, or as it was if it's no longer in the list. */
export function ChatTask({ item }: { item: Item }) {
  const chat = useWatched(useChat()!.model), was = item.todo
  if (!was) return null
  const live = chat.task(was.id), gone = item.state === "deleted" ? tr("Deleted", "Удалена") : item.state === "chat" ? tr("Started in the chat", "Начата в чате") : undefined
  return <TaskCard t={live ?? was} gone={gone} href={!live && item.state ? undefined : hrefOf({ at: "task", chat: chat.id, task: was.id })} />
}

/** The same everywhere: a colored edge for the state, the title on top; state, time and number on a quiet line below. */
export const TaskCard = memo(function TaskCard({ t, gone, project, href, on }: { t: Todo; gone?: string; project?: string; href?: string; on?: boolean }) {
  const color = gone ? "var(--faint)" : tint(t), says = detail(t), needs = statusOf(t) === "needs_you"
  const inside: ReactNode = <>
    {project && <div className="small violet strong cut">{project}</div>}
    <div className={"task-title " + (t.title ? "clamp2" : "clamp3") + (statusOf(t) === "cancelled" ? " muted" : "")}><Words of={t.title || taskWhole(t)} /></div>
    {says && <div className={"task-says" + (needs ? " attention clamp2" : " cut")}>{says[0] && <b>{says[0]}: </b>}{says[1]}</div>}
    {!gone && <><Runs t={t} />{t.things?.[0] && <div className="small muted line"><Icon of="order" size={12} />{thingWords(t.things[0])}</div>}</>}
    <Meta t={t} gone={gone} color={color} />
  </>
  return href ? <a className={"task" + (on ? " on" : "")} style={{ "--edge": color } as CSSProperties} href={href}>{inside}</a> : <div className="task" style={{ "--edge": color } as CSSProperties}>{inside}</div>
})
const taskWhole = (t: Todo) => isMarkdown(t) ? plain(t.text ?? "") : t.text ?? ""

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
  if (t.result) return [tr("Result", "Результат"), plain(t.result)]
  if (isParked(t)) { const w = waitsFor(t); if (w) return [null, w] }
  if (toMerge(t)) return [null, mergeWords(t)]
  if (s === "new" && t.continues) return [tr("Continues", "Продолжает"), plain(t.continues.name ?? "")]
  const step = s === "running" ? t.steps?.at(-1)?.text : ""
  return step ? [tr("Now", "Сейчас"), plain(step)] : null
}

/** The state as a badge, then quietly when; the number at the end. */
export function Meta({ t, gone, color, page }: { t: Todo; gone?: string; color: string; page?: boolean }) {
  const now = useNow(60_000, statusOf(t) === "running" && !gone), rest = [!gone && waiting(t), taskTime(t, now)].filter(Boolean).join(" · "), has = taskAttached(t), attached = attachedWords(has), number = (has.pictures ?? 0) + (has.files?.length ?? 0) + (has.secrets ?? 0)
  return <div className="meta">
    <span className="badge" style={{ color: gone ? "var(--muted)" : color }}>{!gone && <Icon of={isUndone(t) ? "back" : stageSign[standing(t)]} size={11} />}{gone ?? stateName(t)}</span>
    {rest && <span className="faint">{rest}</span>}
    {!gone && doer(t) !== "Claude" && <span className="muted">{agentAndMoney(t)}</span>}
    {!gone && !page && t.readonly && <Icon of="eye" size={13} color="var(--faint)" label={tr("Changes no files", "Не меняет файлы")} />}
    {attached && <span className="clip faint" title={tr(`Attached: ${attached}`, `Прикреплено: ${attached}`)}><Icon of="clip" size={12} label={tr(`Attached: ${attached}`, `Прикреплено: ${attached}`)} />{number > 1 && number}</span>}
    {t.key && <span className="at-end"><TaskNumber of={t.key} still /></span>}
  </div>
}

function Sections({ of, chat, on }: { of: Section[]; chat?: string; on?: string }) {
  return <div className="sections">{of.map(s => <section key={s.key}>
    {s.title && <h2 style={{ color: stageColor[s.stage] }}>{s.title} <span className="muted">{s.count}</span></h2>}
    {s.of !== undefined && <h3>{s.of || tr("General chat", "Общий чат")}</h3>}
    {s.tasks.map(t => <TaskCard key={(t.chat ?? "") + "/" + t.id} t={t} project={chat || s.of !== undefined ? undefined : t.project || tr("General chat", "Общий чат")} href={hrefOf({ at: "task", chat: chat ?? t.chat ?? "", task: t.id })} on={on === t.id} />)}
  </section>)}</div>
}
/** Tasks that aren't here yet: on their way, or no connection; never "No tasks". */
function Coming() {
  const s = useWatched(useApp()).link.state
  return s === "offline" ? <Empty title={connectionWords(s)} words={tr("The computer can't be reached", "Компьютер не отвечает")} /> : <div className="wait"><span className="spinner big" /></div>
}
export function AllTasks() {
  const app = useWatched(useApp()), all = app.list?.tasks.rows, now = useNow(60_000)
  if (!all) return <Coming />
  const s = everywhere(all, now)
  return s.length ? <Sections of={s} /> : <Empty title={tr("No tasks", "Задач нет")} words={tr("Ask for something in a project's chat, and it becomes a task.", "Попросите о чём-нибудь в чате проекта, и это станет задачей.")} />
}
export function ProjectTasks({ on }: { on?: string }) {
  const chat = useWatched(useChat()!.model), open = useChat()!, s = ofProject(chat.todos.rows, chat.done.rows), auto = chat.meta.auto
  if (!chat.loaded) return <Coming />
  return <>
    {chat.meta.project && <label className="switch"><span><b>{tr("Auto-start", "Автозапуск")}</b></span><input type="checkbox" role="switch" checked={!!auto?.on} onChange={e => open.act("auto", { on: e.target.checked })} /></label>}
    {s.length ? <Sections of={s} chat={chat.id} on={on} /> : <Empty title={tr("No tasks", "Задач нет")} words={tr("Ask for something in a project's chat, and it becomes a task.", "Попросите о чём-нибудь в чате проекта, и это станет задачей.")} />}
  </>
}
export const tasksWords = (n: number) => tr(n === 1 ? "1 task" : `${n} tasks`, many(n, "задача", "задачи", "задач"))
