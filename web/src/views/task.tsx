import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react"
import { type App, go, goBack, hrefOf, newId, type OpenChat, type Route, why } from "../app.ts"
import { googleKeeps, running as engineRun } from "../model/agents.ts"
import type { Chat } from "../model/chat.ts"
import { cancelledWords, type Comment, commentWords, eventWords, isTalk, remarks, reports, wasNow } from "../model/comments.ts"
import { type Author, authorWords, chatName, engineOf } from "../model/items.ts"
import { type Enclosed } from "../model/enclosed.ts"
import { entryWaits } from "../model/inbox.ts"
import { capital, fullStop, many, tr } from "../model/language.ts"
import { plain } from "../model/markdown.ts"
import { effortName, levelOf, modelLabel, type ModelPick } from "../model/models.ts"
import {
  answersSoon, answersWhen, asker, attachedWords, canCancel, canChange, canStart, choosesAuto, choosesDoer, doer, hasWords, isMarkdown, isParked, isUndone, lastStep, leftWords, type Linked, linkedNeedsYou, linkedStands,
  placeName, questionWords, report, standing, standsLine, stateName, statusOf, taskAttached, taskName, thingWords, type Todo, toMerge, waitsForRun,
} from "../model/tasks.ts"
import { goesAlone, startNote, waysOf } from "../model/queue.ts"
import { clock, dated, dayLabel, running } from "../model/times.ts"
import { canUndo, undoName } from "../model/undo.ts"
import { Replies } from "./asks.tsx"
import { ChangesCard } from "./changes.tsx"
import { Composer } from "./composer.tsx"
import { FromTask, QuestionPictures } from "./enclosed.tsx"
import { CancelTask, DeleteTask } from "./hold.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { hideKeyboard } from "./keyboard.ts"
import { type Act, MenuPress } from "./menu.tsx"
import { ModelPanel } from "./model.tsx"
import { AuthorName, Beacon, IconPress } from "./parts.tsx"
import { Text, Typed, Words } from "./prose.tsx"
import { SaidWords } from "./quotes.tsx"
import { ReviewCard, ReviewPanel } from "./review.tsx"
import { Meta, Runs, stageSign, tint } from "./tasks.tsx"
import { Undone, UndoPanel } from "./undo.tsx"
import { useApp, useChat, useNow, useWatched, useWide } from "./use.ts"
import { Limited, MadeThings, WaysPanel } from "./ways.tsx"
import { TaskNumber } from "./number.tsx"

/** A task by its id, wherever it is: among the chat's, in the list of all, which has only what a row shows, or finished long ago, which the computer finds by its number. */
export function useTask(id: string) {
  const app = useWatched(useApp()), open = useChat()!, chat = useWatched(open.model), row = app.list?.tasks.rows.find(t => t.id === id && t.chat === chat.id), live = chat.task(id)
  const [kept, keep] = useState(live ?? row), online = app.link.state === "online"
  useEffect(() => { if (live) keep(live) }, [live])
  const t: Todo | undefined = live ?? app.bygone.get(id) ?? row ?? kept, find = () => { if (!live) app.findBygone(id, t?.key) }
  useEffect(() => { if (online && chat.loaded) find() }, [id, !live, row, online, chat.loaded])
  return { app, open, chat, t, live, online, find }
}

const mates = (chat: Chat, t: Todo) => t.running && t.room ? chat.todos.rows.filter(x => x.running && x.room === t.room).length : 1
/** For the session, so for all that it does. */
export function stopAct(app: App, chat: Chat, t: Todo): Act[] {
  const n = mates(chat, t)
  return t.running && t.room ? [{ name: n > 1 ? tr(`Stop all ${n}`, `Остановить все ${n}`) : tr("Stop", "Остановить"), of: "stop", go: () => app.chat(t.room!).act("interrupt") }] : []
}
const copy = (s: string) => { navigator.clipboard?.writeText(s).catch(() => {}) }
export const copyNumber = (t: Todo): Act[] => t.key ? [{ name: tr("Copy number", "Копировать номер"), of: "copy", go: () => copy(t.key!) }] : []

/** A task's page: what was asked for, how it stands, what the agent says, and all that was said and happened. As TaskPage.swift, and its order. */
export function TaskPane({ id, back }: { id: string; back: Route | (() => void) }) {
  const { app, open, chat, t, live, online, find } = useTask(id), room = useWide(800)
  const [comments, set] = useState<Comment[]>(), [missing, miss] = useState(""), [mine, say] = useState<Comment[]>([]), [sure, ask] = useState<"cancel" | "delete">(), [busy, begin] = useState(false), [undoing, undo] = useState(false), [panel, show] = useState<"review" | "ways">()
  const page = useRef<HTMLDivElement>(null)
  const stamp = t && [t.stage, t.events?.length, t.events?.at(-1)?.at, t.steps?.at(-1)?.at, t.steps?.length, t.thread?.length, !!t.talking].join()
  useEffect(() => {
    if (!online || !chat.loaded) return
    let over = false
    open.comments(id).then(c => { if (!over) { set(c); say(m => m.filter(x => !c.some(y => y.id === x.id || y.text === x.text && (y.at ?? 0) >= (x.at ?? 0) - 5000))) } }, e => { if (!over && !t) miss(why(e)) })
    return () => { over = true }
  }, [id, stamp, online, chat.loaded])
  const s = t && statusOf(t), asks = s === "needs_you" && !t!.failed, question = useQuestion(page, asks, stamp)
  const act = async (what: string, more: object = {}) => { begin(true); await open.act(what, { id, ...more }); begin(false) }
  const leaveIt = () => typeof back === "function" ? back() : goBack(back)
  const acts = (): Act[] => {
    if (!t) return []
    const next = !t.readonly && chat.todos.rows.some(x => x.id !== id && x.running && !x.readonly)
    return [...(canStart(t) ? [{ name: next ? tr("Do it next", "Начать следом") : tr("Start now", "Начать сейчас"), of: "play" as const, go: () => act("starttodo") }] : []),
      ...(waysOf(t, chat.todos.rows, chat.meta.auto).length ? [{ name: tr("How to do it", "Как выполнять"), of: "sliders" as const, apart: canStart(t), go: () => show("ways") }] : []),
      ...stopAct(app, chat, t), ...copyNumber(t), ...(t.text ? [{ name: tr("Copy text", "Копировать текст"), of: "doc" as const, go: () => copy(t.text!) }] : []),
      ...(canUndo(t) && !(t.undoing && !t.undoing.agent) ? [{ name: undoName(isUndone(t)), of: isUndone(t) ? "forth" as const : "back" as const, apart: true, go: () => undo(true) }] : []),
      ...(canCancel(t) && s !== "cancelled" && s !== "done" ? [{ name: tr("Cancel the task", "Отменить задачу"), of: "cross" as const, apart: true, go: () => ask("cancel") }] : []),
      ...(s !== "running" && (live || t.done) ? [{ name: tr("Delete", "Удалить"), of: "trash" as const, danger: true, apart: !canCancel(t) || s === "cancelled" || s === "done", go: () => ask("delete") }] : [])]
  }
  const head = <header><IconPress of="left" label={tr("Back", "Назад")} onClick={leaveIt} />{room ? <div className="head-name"><h1 className="cut">{tr("Task", "Задача")}</h1></div> : <span className="grow" />}{t && <MenuPress acts={acts} />}</header>
  if (!t) return <section className="pane side task-pane">{head}<div className="wait">{missing || chat.loaded && comments ? <p className="muted">{missing || tr("There's no such task any more", "Такой задачи уже нет")}</p> : <span className="spinner big" />}</div></section>

  const here = chat.meta.project, all = [...comments ?? [], ...mine], works = s === "running" && !waitsForRun(t) && !t.background?.length && !((t.until ?? 0) > Date.now())
  const now = s === "needs_you" || s === "done" ? all.findLast(reports) : undefined, added = all.find(c => c.event?.kind === "added"), attached = attachedWords(taskAttached(t)), change = !!live && canChange(t)
  const speak = async (text: string, answer: boolean, enclosed: Enclosed[] = []) => {
    const c: Comment = { id: "local-" + newId(), at: Date.now(), by: { kind: "user" }, kind: "say", text, state: "sending" }, pictures = enclosed.filter(e => e.is === "picture").length
    if (enclosed.length) c.with = { pictures, files: enclosed.flatMap(e => e.is === "file" ? [{ name: e.name, size: e.file.size }] : []) }
    say(m => [...m, c])
    try { await open.say(id, text, answer, enclosed); say(m => m.map(x => x === c ? { ...x, state: undefined } : x)); find(); return true } catch (e) { say(m => m.filter(x => x !== c)); app.tell(why(e)); return false }
  }
  /** Its text is changed by the project's chat: that opens with the task's number in its box. */
  const toChange = () => {
    const d = app.drafts.of(chat.id)
    app.drafts.wanted = chat.id
    app.drafts.put(chat.id, d.words.includes(t.key!) ? d : { ...d, words: (d.words.trim() ? d.words.trimEnd() + "\n\n" : "") + t.key + ": " })
    go({ at: "chat", chat: chat.id })
  }
  const linked = <LinkedTasks t={t} />
  return <section className="pane side task-pane">{head}<FromTask task={id}>
    <div className={"page" + (change || s === "cancelled" ? " floats" : "")} ref={page} onClick={hideKeyboard} onTouchMove={hideKeyboard} data-reply={change || s === "cancelled" ? undefined : `${chat.id} ${id}`}><div className="page-in">
      <div className="task-head">
        <a className="of-project" href={hrefOf({ at: "todos", chat: chat.id })}>{chatName(chat.meta)}<Icon of="right" size={11} color="var(--faint)" /></a>
        {t.title && <h1 className="task-name"><Words of={t.title} /></h1>}
        <Meta t={t} color={tint(t)} page />
        {t.readonly ? <div className="small muted line"><Icon of="eye" size={14} />{tr("Changes no files", "Не меняет файлы")}</div>
          : live && t.alone && goesAlone(t, chat.meta.auto) && <div className="small muted line"><Icon of="dashed" size={14} />{tr("Goes alone", "Идёт одна")}</div>}
        {!t.long?.length && <Runs t={t} />}
      </div>
      {t.continues && <Continues t={t} />}
      {(t.text || attached) && <div className="assignment">
        {added?.by && <div className="set-by"><AuthorName of={added.by} here={here} round name={false} /><span><span className="muted">{tr("Set by:", "Поставил:")}</span> <AuthorName of={added.by} here={here} bare /></span>{added.at && <span className="time">{dated(added.at)}</span>}</div>}
        {t.text && <Folded on={hasWords(t)} text={t.text}>{isMarkdown(t) ? <Text of={t.text} /> : <div className="typed"><Typed of={t.text} /></div>}</Folded>}
        {attached && <div className="small muted line"><Icon of="clip" size={13} />{attached}</div>}
      </div>}
      <div className="place">
        <h2 className="line" style={{ color: tint(t) }}>{placeName(t)}{s !== "cancelled" && !waitsForRun(t) && (hasWords(t) || s === "running") && <span className="by">· {doer(t)}</span>}{works && <Beacon is="busy" />}</h2>
        {t.work?.session && <a className="card leads way" href={hrefOf({ at: "talk", chat: chat.id, task: id })}><Icon of="bubble" size={18} color="var(--accent)" /><div><b>{tr("Task's chat", "Чат задачи")}</b>
          <div className="small muted cut">{works ? tr(`What ${doer(t)} is doing now`, `Что ${doer(t)} делает сейчас`) : tr(`All that ${doer(t)} wrote and did`, `Всё, что ${doer(t)} писал и делал`)}</div></div><Icon of="right" size={12} color="var(--faint)" /></a>}
        <ChangesCard t={t} chat={chat.id} />
        {s === "done" && <Undone t={t} open={() => undo(true)} drop={async () => { if (await open.act("undotodo", { id, drop: true })) find() }} />}
        <ReviewCard t={t} project={here} open={() => show("review")} />
        <Place t={t} words={now && commentWords(now)} answer={w => speak(w, true)} />
        {!!t.made?.length && <MadeThings t={t} />}
        {t.failed && s === "needs_you" && <button className="go-on" disabled={busy} onClick={() => act("starttodo")}><Icon of="play" size={21} />{tr("Continue", "Продолжить")}</button>}
        {(isParked(t) || s === "new" && asker(t)) && linked}
        {live && choosesAuto(t) && <AutoStart t={t} chat={chat} set={auto => open.change(id, { auto })} />}
      </div>
      {live && (t.limit || t.pace) && t.model !== undefined && <Limited t={t} open={open} asks={p => overAsks(app, t, p)} busy={busy} start={() => act("starttodo")} />}
      {live && here && choosesDoer(t) && <Doer t={t} open={open} />}
      {!!t.with?.length && <Together keys={t.with} chat={chat} />}
      {!isParked(t) && !(s === "new" && asker(t)) && linked}
      <Commits t={t} />
      <Comments all={all} t={t} here={here} above={now?.id} asks={s === "needs_you"} />
    </div></div>
    {undoing && <UndoPanel t={t} close={() => undo(false)} done={find} />}
    {panel === "review" && <ReviewPanel t={t} close={() => show(undefined)} done={find} />}
    {panel === "ways" && <WaysPanel t={t} open={open} close={() => show(undefined)} />}
    {sure === "cancel" && <CancelTask t={{ ...t, chat: chat.id }} close={() => ask(undefined)} />}
    {sure === "delete" && <DeleteTask t={{ ...t, chat: chat.id }} close={() => ask(undefined)} done={leaveIt} />}
    {change ? <div className="task-float"><button onClick={toChange}><Icon of="pencil" size={17} color="var(--violet)" />{tr("Change", "Изменить")}</button></div>
      : s === "cancelled" ? <div className="task-float"><button disabled={busy} onClick={() => act("restoretodo")}><Icon of="back" size={17} color="var(--violet)" />{tr("Return to work", "Вернуть в работу")}</button></div>
        : <>{question.place && <div className="to-question"><button onClick={question.go}><Icon of={question.place === "above" ? "arrowUp" : "arrowDown"} size={14} color="var(--attention)" />{tr("To the question", "К вопросу")}</button></div>}
          <Composer key={"t " + id} keep={`${chat.id} ${id}`} hint={tr("Write a comment", "Написать комментарий")} send={(w, enclosed) => speak(w, false, enclosed)} /></>}
  </FromTask></section>
}

/** Where the question is while it's out of sight, and the way to it. */
function useQuestion(page: React.RefObject<HTMLDivElement | null>, on: boolean, stamp: unknown) {
  const [place, set] = useState<"above" | "below">(), find = () => page.current?.querySelector<HTMLElement>(".question")
  useEffect(() => {
    const q = on ? find() : undefined
    if (!q) return set(undefined)
    const look = () => { const a = q.getBoundingClientRect(), p = page.current!.getBoundingClientRect(); set(p.bottom - a.top < Math.min(60, a.height) ? "below" : a.bottom - p.top < 30 ? "above" : undefined) }
    const size = new ResizeObserver(look), e = page.current!
    look(); size.observe(e); size.observe(e.firstElementChild!); e.addEventListener("scroll", look, { passive: true })
    return () => { size.disconnect(); e.removeEventListener("scroll", look) }
  }, [on, stamp])
  return { place, go: () => { hideKeyboard(); find()?.scrollIntoView({ block: "center", behavior: "smooth" }) } }
}

/** Which one it goes on after, in that one's session, and what this means. */
function Continues({ t }: { t: Todo }) {
  const app = useApp(), c = t.continues!, inside = <><div>
    <div className="small muted line"><Icon of="into" size={13} />{tr("Continues", "Продолжает")}</div>
    {c.name ? <div className="name clamp2"><Words of={c.name} /></div> : c.key && <div className="cut"><TaskNumber of={c.key} still /></div>}
    <div className="small muted">{c.gone ? tr("That task was deleted. The agent remembers it all the same.", "Ту задачу удалили, но агент её помнит.")
      : statusOf(t) === "new" && !t.ready ? tr("Begins after that one, in the same chat: the agent will know what was done there.", "Начнётся после неё, в том же чате: агент будет знать, что там сделано.")
        : tr("In the same chat: the agent knows what was done there.", "В том же чате: агент знает, что там сделано.")}</div></div></>
  return c.gone || !c.key ? <div className="card">{inside}</div> : <button className="card leads" onClick={() => app.openTask(c.key!)}>{inside}<Icon of="right" size={12} color="var(--faint)" /></button>
}

function AutoStart({ t, chat, set }: { t: Todo; chat: Chat; set(on: boolean): void }) {
  const now = useNow(30_000)
  return <>{t.lost && <p className="muted"><Typed of={tr(`It was to continue ${t.lost.key}, which was cancelled, so it doesn't start by itself. Start it if it makes sense alone, or cancel it too.`,
    `Она должна была продолжить ${t.lost.key}, а ту отменили, поэтому сама она не начнётся. Запустите её, если она нужна и без той, или тоже отмените.`)} /></p>}
    <label className="card leads switch"><span className="grow"><b>{tr("Auto-start", "Автозапуск")}</b><small className="muted">{startNote(t, chat.meta.auto, chat.todos.rows, now, canStart(t))}</small></span><input type="checkbox" role="switch" checked={!!t.auto} onChange={e => set(e.target.checked)} /></label></>
}

/** What's to be told before another agent takes it over. */
const overAsks = (app: App, t: Todo, p: ModelPick) => engineRun(p.model) === engineRun(t.model === "default" ? "" : t.model ?? "") ? [] : [...(t.running && t.background?.length ? [tr("What this task runs in the background is ended.", "То, что эта задача запустила в фоне, остановится.")] : []),
  ...(engineRun(p.model) === "antigravity" && !app.list?.rest.switched?.google ? [googleKeeps()] : [])]

/** Who does it: the chat's model, unless another is picked, here or by a word in the chat. */
function Doer({ t, open }: { t: Todo; open: OpenChat }) {
  const app = useWatched(useApp()), [choosing, choose] = useState(false), all = app.models, m = open.model.meta
  if (!all) return null
  const bare = (s = "") => s === "default" ? "" : s, now: ModelPick = { model: bare(t.model), effort: t.effort ?? "" }, e = engineRun(now.model), level = levelOf(all, now)
  const from = t.chosen ? tr("Picked for this task", "Выбрано для этой задачи") : tr("As in the chat", "Как в чате")
  const who = e === "codex" ? tr("Codex, on your ChatGPT plan", "Codex, по вашей подписке ChatGPT") : e === "opencode" ? tr("OpenCode, on your Go subscription", "OpenCode, по вашей подписке Go")
    : e === "antigravity" ? tr("Antigravity, on your Google account", "Antigravity, по вашему аккаунту Google") : tr("on your Claude plan", "по вашей подписке Claude")
  const note = [from, who].join(e === "claude" ? ", " : ": ") + fullStop()
  return <><button className="card leads doer" onClick={() => choose(true)}><div>
    <div className="doer-head"><b>{tr("Who does it", "Кто делает")}</b><span className="accent">{[modelLabel(all, now.model), level && effortName(level)].filter(Boolean).join(" · ")}</span><Icon of="right" size={12} color="var(--faint)" /></div>
    <div className="small muted">{note}{t.running && tr(" Another would go on from the same place.", " Другой продолжит с того же места.")}</div>
    {e === "antigravity" && <div className="small muted">{googleKeeps()}</div>}</div></button>
    {choosing && <ModelPanel now={now} asChat={{ pick: { model: bare(m.model), effort: m.effort ?? "" }, on: !t.chosen, take: () => open.change(t.id, { model: "chat", effort: "" }) }} ask={p => overAsks(app, t, p)} close={() => choose(false)} set={p => open.change(t.id, { model: p.model || "default", effort: p.effort })} />}</>
}

/** The others its session did, or does. */
function Together({ keys, chat }: { keys: string[]; chat: Chat }) {
  const app = useApp(), all = [...chat.todos.rows, ...chat.done.rows]
  return <div className="together"><div className="small muted">{tr("Done together, in one chat", "Делаются вместе, в одном чате")}</div>
    {keys.map(k => { const t = all.find(t => t.key === k); return <button key={k} className="card leads" onClick={() => app.openTask(k)}>{t && <Icon of={stageSign[standing(t)]} size={14} color={tint(t)} label={stateName(t)} />}<div className="cut">{t ? taskName(t) : <TaskNumber of={k} still />}</div><Icon of="right" size={12} color="var(--faint)" /></button> })}</div>
}

const linkedName = (l: Linked) => l.title ?? (l.kind === "ask" ? tr("an answer to a question", "ответ на вопрос") : tr("the project's chat", "чат проекта"))
/** Who asks it something, what it waits for in other projects, and what goes on by itself after it. */
function LinkedTasks({ t }: { t: Todo }) {
  const app = useApp(), some = t.awaits ?? [], next = t.next ?? [], parts: [string, Sign, Linked[], (l: Linked) => string | undefined, boolean][] = [
    [tr("Asks this task", "Спрашивает эту задачу"), "ask", some.filter(l => l.asks), () => answersSoon(t), false], [tr("Waits for", "Ждёт"), "hourglass", some.filter(l => !l.asks), linkedStands, true],
    t.relay ? [tr("Waits for an answer from", "Ждёт ответа от"), "hourglass", next, l => capital(answersWhen(l) ?? ""), true] : [tr("Goes on after it", "После неё продолжится"), "into", next, () => undefined, false]]
  if (!parts.some(p => p[2].length)) return null
  return <div className="card left linked">{parts.map(([name, of, all, how, waits]) => all.length > 0 && <div key={name}><div className="small muted line"><Icon of={of} size={13} />{name}</div>
    {all.map((l, i) => { const h = how(l); return <div key={i}><div className="small violet strong">{l.project}</div>{l.key ? <button className="opens" onClick={() => app.openTask(l.key!)}><Words of={linkedName(l)} /><Icon of="right" size={11} color="var(--faint)" /></button> : <div><Words of={linkedName(l)} /></div>}
      {l.asks && <div className="asks"><Words of={tr(`“${plain(l.asks)}”`, `«${plain(l.asks)}»`)} /></div>}{h && <div className={"how " + (waits && linkedNeedsYou(l) ? "attention" : "muted")}>{h}</div>}</div> })}</div>)}</div>
}

/** The agent's place: how it stands, or what it says. */
function Place({ t, words, answer }: { t: Todo; words?: string; answer(s: string): void }) {
  const app = useApp(), s = statusOf(t), step = lastStep(t), now = useNow(1000, waitsForRun(t))
  const things = !!t.things?.length && <div className="small muted">{t.things.map((x, i) => <div key={i}>{thingWords(x)}</div>)}</div>
  if (waitsForRun(t)) return <>{t.long!.map((r, i) => <div key={i} className="card left"><div className="line"><b className="cut">{r.description}</b>{r.start && <span className="time">{running(Math.max(0, now - r.start))}</span>}</div><div className="mono small muted">{r.last || tr("No output yet", "Вывода пока нет")}</div></div>)}<p className="muted">{standsLine(t)}</p></>
  if (s === "running") return <>{step ? <div className="going"><Words of={plain(step.text ?? "")} />{step.at && <div className="time">{clock(step.at)}</div>}</div> : <p className="muted">{tr("It has begun; its first step will show here.", "Начал; первый сделанный шаг появится здесь.")}</p>}{things}</>
  if (s === "cancelled") return <>{t.result && <Text of={t.result} />}<p className="muted">{[[cancelledWords(t.events?.findLast(e => e.kind === "cancelled")?.who), t.done && dated(t.done)].filter(Boolean).join(", ") + fullStop(), leftWords(t)].filter(Boolean).join(" ")}</p></>
  if (s === "new") { const line = isParked(t) || asker(t) ? "" : standsLine(t); return <>{line && <p className="muted">{line}</p>}{things}</> }
  const said = words || report(t), q = s === "needs_you" && !t.failed ? questionWords(t) : undefined
  if (!q || !said.endsWith(q)) return <Text of={said} />
  const rest = said.slice(0, -q.length).trim(), e = app.list?.inbox.find(e => e.task === t.id && entryWaits(e))
  return <>{rest && <Text of={rest} />}
    <div className="question open"><div className="asked"><Text of={q} /></div>{/* A report shows its own */ e && !rest.includes("![") && <QuestionPictures entry={e.id} of={e.pictures} />}{!!t.replies?.length && <Replies all={t.replies} on send={answer} entry={e?.id} pictures={e?.pictures} />}</div>
    {!t.thread && <p className="small muted">{t.replies?.length ? tr("Tap an answer, and the task goes on. To ask something first, write below.", "Нажмите на ответ, и задача пойдёт дальше. Чтобы сначала спросить, напишите ниже.")
      : tr("Write your answer below, or ask something first.", "Напишите ответ ниже или сначала спросите.")}</p>}</>
}

/** Folded to four lines, only where at least as much again is hidden: so "Show all" always opens something. `on`: else it's whole, however long. */
function Folded({ on, text, children }: { on: boolean; text: string; children: ReactNode }) {
  const [open, set] = useState(false), [long, more] = useState(on && text.length > 700), ref = useRef<HTMLDivElement>(null)
  useLayoutEffect(() => {
    const e = ref.current!, look = () => more(on && e.scrollHeight > 7.5 * parseFloat(getComputedStyle(e).fontSize) * 1.362)
    const size = new ResizeObserver(look)
    look(); size.observe(e)
    return () => size.disconnect()
  }, [on, text])
  return <div><div ref={ref} className={long && !open ? "folded long" : ""} onClick={long && !open ? () => { if (getSelection()?.isCollapsed !== false) set(true) } : undefined}>{children}</div>
    {long && <button className="link" aria-expanded={open} onClick={() => set(!open)}>{open ? tr("Hide", "Скрыть") : tr("Show all", "Показать целиком")}</button>}</div>
}

function Commits({ t }: { t: Todo }) {
  const parts = (t.work?.parts ?? []).filter(p => p.commits?.length), s = statusOf(t)
  return parts.map((p, i) => <div key={i} className="commits">
    <div className="small faint"><span className="muted">{!p.branch ? tr("Commits", "Коммиты") : s === "done" || s === "cancelled" ? tr("Not merged", "Не слито") : toMerge(t) ? tr("To be merged", "Ждут слияния") : tr("Unfinished", "Не закончено")}</span>
      {[p.repo, p.branch && tr("branch ", "ветка ") + p.branch].filter(Boolean).map((x, i) => <span key={i}>{i ? ", " : " · "}{x}</span>)}</div>
    {!!p.more && <div className="small faint">{tr(`${p.more} earlier`, `Раньше: ${p.more}`)}</div>}
    {p.commits!.map((c, k) => <div key={k} className="commit"><code>{(c.hash ?? "").slice(0, 8)}</code><span>{c.subject}</span></div>)}
  </div>)
}

export function Comments({ all, t, here, above, asks }: { all: Comment[]; /** None: they are under a question, which has a title of its own for them. */ t?: Todo; here: string; above?: string; /** It waits for a decision. */ asks?: boolean }) {
  const rows = remarks(all), n = all.filter(isTalk).length
  return <div className="comments">{t && <h2 className="line">{tr("Comments", "Комментарии")}{n > 0 && <span className="by">{n}</span>}</h2>}
    {rows.map(r => r.is === "day" ? <div key={r.key} className="day-of">{dayLabel(r.at)}</div> : r.is === "steps" ? <StepRows key={r.key} all={r.all} here={here} />
      : r.c.kind === "event" || r.c.id === above ? <EventRow key={r.key} c={r.c} t={t} here={here} above={r.c.id === above} /> : <CommentRow key={r.key} c={r.c} here={here} />)}
    {!t ? null : t.talking ? <div className="line writes"><AuthorName of={{ kind: "agent", engine: t.engine }} round /><span className="muted shimmer">{tr("is writing an answer", "пишет ответ")}</span></div>
      : !rows.length && <p className="muted">{asks ? tr("Ask anything about it here. The question stays open till you decide.", "Здесь можно спросить о чём угодно. Вопрос останется открытым, пока вы не решите.") : tr("No comments", "Комментариев нет")}</p>}</div>
}
const nobody: Author = { kind: "" }
const Spot = ({ color }: { color: string }) => <span className="spot"><i style={{ background: color }} /></span>
const At = ({ c }: { c: Comment }) => c.at ? <span className="time">{clock(c.at)}</span> : null

function StepRows({ all, here }: { all: Comment[]; here: string }) {
  const [open, set] = useState(false), last = all.at(-1)!, n = all.length, who = engineOf(last.by?.engine) ?? authorWords(last.by ?? nobody, here)
  return <div className="steps-of">
    <button className="remark steps-head" aria-expanded={open} onClick={() => set(!open)}><span className="spot"><Icon of={open ? "down" : "right"} size={12} /></span><span>{tr(n === 1 ? `1 step of ${who}` : `${n} steps of ${who}`, `${who}: ` + many(n, "шаг", "шага", "шагов"))}</span><At c={last} /></button>
    {(open ? all : [last]).map(c => <div key={c.id} className="remark step"><Spot color="rgb(92 242 207 / .7)" /><span><Words of={plain(commentWords(c))} /></span>{open && <At c={c} />}</div>)}
  </div>
}
function EventRow({ c, t, here, above }: { c: Comment; t?: Todo; here: string; above: boolean }) {
  const by = c.by ?? nobody, who = authorWords(by, here), k = c.event?.kind ?? ""
  const words = above ? c.kind === "ask" ? tr(`${who}: asks you, the question is above`, `${who}: задал вопрос, он вверху страницы`) : c.kind === "report" ? tr(`${who}: the report is above`, `${who}: отчёт вверху страницы`) : tr(`${who}: what went wrong is above`, `${who}: что пошло не так, написано вверху`)
    : c.event ? eventWords(t ?? { id: "" }, c.event, by, here) : commentWords(c)
  const color = above || ["started", "reopened", "ready", "merged", "done", "runs", "ran"].includes(k) ? "var(--accent)" : k === "failed" ? "var(--attention)" : ["added", "agreed", "restored"].includes(k) ? "var(--link)" : "var(--faint)"
  return <div className="remark"><Spot color={color} /><span><Typed of={words} /></span><At c={c} /></div>
}
function CommentRow({ c, here }: { c: Comment; here: string }) {
  const by = c.by ?? nobody, words = commentWords(c), own = by.kind === "user" && !c.passed, w = c.with && attachedWords(c.with)
  const [what, color] = c.kind === "ask" ? [tr("Asks you", "Спрашивает вас"), "var(--attention)"] : c.kind === "report" ? [tr("Report", "Отчёт"), "var(--accent)"] : c.kind === "failed" ? [tr("Didn't go through", "Не получилось"), "var(--attention)"]
    : c.kind === "edit" ? [tr("Changed the task's text", "Изменил текст задачи"), "var(--muted)"] : c.decided ? [tr("Decision", "Решение"), "var(--accent)"] : c.passed ? [tr("Handed on to the task", "Передано в задачу"), "var(--muted)"] : []
  return <div className="comment"><AuthorName of={by} here={here} round name={false} /><div><div className="line"><AuthorName of={by} here={here} bare /><At c={c} /></div>
    {what && <div className="kind" style={{ color }}>{what}</div>}
    {c.kind === "edit" && c.was ? <WasNow was={c.was} now={words} /> : words && <Folded on={by.kind !== "user" && words.length > 1500} text={words}>{own ? <SaidWords of={words} /> : <Text of={words} />}</Folded>}
    {w && <div className="small muted line"><Icon of="clip" size={13} />{w}</div>}
    {(c.state === "sending" || c.state === "queued") && <div className="time">{tr("On its way", "Отправляется")}</div>}
    {c.state === "failed" && <div className="time bad">{tr("Not sent", "Не отправлено")}</div>}
  </div></div>
}
/** What of a text went and what came: only the lines that changed, all of it by a click. */
function WasNow({ was, now }: { was: string; now: string }) {
  const [whole, set] = useState(false), all = wasNow(was, now)
  return <div className="was-now">{(whole ? all : all.slice(0, 6)).map(([k, l], i) => <div key={i} className={k > 0 ? "now" : "was"} role="group" aria-label={k > 0 ? tr("Now: ", "Стало: ") + l : tr("Was: ", "Было: ") + l}><b>{k > 0 ? "+" : "−"}</b><span className={whole ? "" : "clamp3"}>{plain(l)}</span></div>)}
    {(all.length > 6 || all.some(([, l]) => l.length > 150)) && <button className="link" aria-expanded={whole} onClick={() => set(!whole)}>{whole ? tr("Hide", "Скрыть") : tr("Show all changes", "Показать все изменения")}</button>}</div>
}
