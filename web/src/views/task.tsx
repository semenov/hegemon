import { type ReactNode, useEffect, useState } from "react"
import { newId, why } from "../app.ts"
import { cancelledWords, type Comment, commentWords, eventWords, remarks, reports } from "../model/comments.ts"
import { type Author, authorWords, chatName, engineOf } from "../model/items.ts"
import { type Enclosed } from "../model/enclosed.ts"
import { entryWaits } from "../model/inbox.ts"
import { tr } from "../model/language.ts"
import { plain } from "../model/markdown.ts"
import {
  attachedWords, canCancel, canStart, isMarkdown, isParked, isUndone, lastStep, leftWords, placeName, questionWords, report, standsLine, statusOf, taskAttached, thingWords, type Todo, waitsForRun,
} from "../model/tasks.ts"
import { clock, dated, dayLabel, running } from "../model/times.ts"
import { canUndo, undoName } from "../model/undo.ts"
import { Replies } from "./asks.tsx"
import { ChangesCard } from "./changes.tsx"
import { Composer } from "./composer.tsx"
import { FromTask, QuestionPictures } from "./enclosed.tsx"
import { Icon } from "./icons.tsx"
import { hideKeyboard } from "./keyboard.ts"
import { AuthorName, Beacon, Press, Sure, TaskNumber } from "./parts.tsx"
import { Text, Typed, Words } from "./prose.tsx"
import { SaidWords } from "./quotes.tsx"
import { Changes, stepsWords } from "./tool.tsx"
import { useClamp } from "./rows.tsx"
import { Meta, Runs, tint } from "./tasks.tsx"
import { Undone, UndoPanel } from "./undo.tsx"
import { useApp, useChat, useNow, useWatched } from "./use.ts"

/** A task's page: what was asked for, how it stands, what the agent says, and all that was said and happened. As TaskPage.kt. */
export function TaskPage({ id }: { id: string }) {
  const app = useWatched(useApp()), open = useChat()!, chat = useWatched(open.model)
  const row = app.list?.tasks.rows.find(t => t.id === id && t.chat === chat.id), live = chat.task(id)
  // One finished long ago isn't in the lists: the computer has it by its number, which its comments' answers tell too
  const [comments, set] = useState<Comment[]>(), [missing, miss] = useState(""), [mine, say] = useState<Comment[]>([]), [sure, ask] = useState(false), [busy, begin] = useState(false), [undoing, undo] = useState(false)
  const [kept, keep] = useState(live ?? row)
  useEffect(() => { if (live) keep(live) }, [live])
  // The row of the list of all has only what a row shows
  const t = live ?? app.bygone.get(id) ?? row ?? kept, stamp = t && [t.stage, t.events?.length, t.events?.at(-1)?.at, t.steps?.at(-1)?.at, t.steps?.length, t.thread?.length, !!t.talking].join()
  const online = app.link.state === "online"
  useEffect(() => {
    if (!online || !chat.loaded) return
    let over = false
    open.comments(id).then(c => { if (!over) { set(c); say(m => m.filter(x => !c.some(y => y.id === x.id || y.text === x.text && (y.at ?? 0) >= (x.at ?? 0) - 5000))) } }, e => { if (!over && !t) miss(why(e)) })
    return () => { over = true }
  }, [id, stamp, online, chat.loaded])
  const found = () => { if (!live) app.findBygone(id, t?.key) }
  useEffect(() => { if (online && chat.loaded) found() }, [id, !live, row, online, chat.loaded])
  if (!t) return <div className="wait">{missing || chat.loaded && comments ? <p className="muted">{missing || tr("There's no such task any more", "Такой задачи уже нет")}</p> : <span className="spinner big" />}</div>

  const s = statusOf(t), here = chat.meta.project, all = [...comments ?? [], ...mine], works = s === "running" && !waitsForRun(t) && !t.background?.length
  const now = s === "needs_you" || s === "done" ? all.findLast(reports) : undefined, added = all.find(c => c.event?.kind === "added"), attached = attachedWords(taskAttached(t))
  const act = async (what: string) => { begin(true); await open.act(what, { id }); begin(false) }
  const speak = async (text: string, answer: boolean, enclosed: Enclosed[] = []) => {
    const c: Comment = { id: "local-" + newId(), at: Date.now(), by: { kind: "user" }, kind: "say", text, state: "sending" }, pictures = enclosed.filter(e => e.is === "picture").length
    if (enclosed.length) c.with = { pictures, files: enclosed.flatMap(e => e.is === "file" ? [{ name: e.name, size: e.file.size }] : []) }
    say(m => [...m, c])
    try { await open.say(id, text, answer, enclosed); say(m => m.map(x => x === c ? { ...x, state: undefined } : x)); found(); return true } catch (e) { say(m => m.filter(x => x !== c)); app.tell(why(e)); return false }
  }
  return <FromTask task={id}>
    <div className="page" onClick={hideKeyboard} onTouchMove={hideKeyboard} data-reply={s === "cancelled" ? undefined : `${chat.id} ${id}`}><div className="page-in">
      <div className="small violet strong">{chatName(chat.meta)}</div>
      {t.title && <h1 className="task-name"><Words of={t.title} /></h1>}
      <Meta t={t} color={tint(t)} page />
      {t.readonly && <div className="small muted line"><Icon of="eye" size={14} />{tr("Changes no files", "Не меняет файлы")}</div>}
      <Runs t={t} />
      {t.continues && <div className="card left"><div className="small muted line"><Icon of="into" size={13} />{tr("Continues", "Продолжает")}<TaskNumber of={t.continues.gone ? undefined : t.continues.key} /></div><div>{t.continues.name}</div></div>}
      {added?.by && <div className="small line"><span className="muted">{tr("Set by:", "Поставил:")}</span><AuthorName of={added.by} here={here} /><span className="faint">{added.at && dated(added.at)}</span></div>}
      {t.text && <Folded on={!!report(t) || s === "running"} text={t.text}>{isMarkdown(t) ? <Text of={t.text} /> : <div className="typed"><Typed of={t.text} /></div>}</Folded>}
      {attached && <div className="small muted line"><Icon of="clip" size={13} />{attached}</div>}
      <hr />
      <h2 className="line" style={{ color: tint(t) }}>{placeName(t)}{works && <Beacon is="busy" />}</h2>
      <Place t={t} words={now && commentWords(now)} answer={w => speak(w, true)} />
      <div className="presses left">
        {t.failed && s === "needs_you" && <Press main off={busy} onClick={() => act("starttodo")}>{tr("Continue", "Продолжить")}</Press>}
        {canStart(t) && !isParked(t) && <Press main off={busy} onClick={() => act("starttodo")}>{tr("Start now", "Начать сейчас")}</Press>}
        {s === "cancelled" && <Press off={busy} onClick={() => act("restoretodo")}>{tr("Return to work", "Вернуть в работу")}</Press>}
        {canCancel(t) && s !== "cancelled" && s !== "done" && <Press off={busy} onClick={() => ask(true)}>{tr("Cancel the task", "Отменить задачу")}</Press>}
      </div>
      <ChangesCard t={t} chat={chat.id} />
      {s === "done" && <Undone t={t} open={() => undo(true)} drop={async () => { if (await open.act("undotodo", { id, drop: true })) found() }} />}
      {canUndo(t) && !isUndone(t) && !(t.undoing && !t.undoing.agent) && <div className="presses left"><Press onClick={() => undo(true)}>{undoName(false)}</Press></div>}
      <Commits t={t} />
      <hr />
      <h2>{tr("Comments", "Комментарии")}</h2>
      <Comments all={all} t={t} here={here} above={now?.id} />
      {t.talking && <div className="line"><AuthorName of={{ kind: "agent", engine: t.engine }} /><span className="muted shimmer">{tr("is writing an answer", "пишет ответ")}</span></div>}
    </div></div>
    {undoing && <UndoPanel t={t} close={() => undo(false)} done={found} />}
    {sure && <Sure title={tr("Cancel the task?", "Отменить задачу?")} yes={tr("Cancel the task", "Отменить задачу")} no={tr("Keep it", "Не отменять")} onNo={() => ask(false)} onYes={() => { ask(false); act("canceltodo") }} />}
    {s !== "cancelled" && <Composer key={"t " + id} keep={`${chat.id} ${id}`} hint={tr("Write a comment", "Написать комментарий")} send={(w, enclosed) => speak(w, false, enclosed)} />}
  </FromTask>
}

/** The agent's place: how it stands, or what it says. */
function Place({ t, words, answer }: { t: Todo; words?: string; answer(s: string): void }) {
  const app = useApp(), s = statusOf(t), step = lastStep(t), now = useNow(1000, waitsForRun(t))
  const things = !!t.things?.length && <div className="small muted">{t.things.map((x, i) => <div key={i}>{thingWords(x)}</div>)}</div>
  if (waitsForRun(t)) return <>{t.long!.map((r, i) => <div key={i} className="card left"><div className="line"><b className="cut">{r.description}</b>{r.start && <span className="time">{running(Math.max(0, now - r.start))}</span>}</div><div className="mono small muted">{r.last || tr("No output yet", "Вывода пока нет")}</div></div>)}<p className="muted">{standsLine(t)}</p></>
  if (s === "running") return <>{step ? <div><Words of={plain(step.text ?? "")} /> <span className="time">{step.at && clock(step.at)}</span></div> : <p className="muted">{tr("It has begun; its first step will show here.", "Начал; первый сделанный шаг появится здесь.")}</p>}{things}</>
  if (s === "cancelled") return <>{t.result && <Text of={t.result} />}<p className="muted">{[cancelledWords(t.events?.findLast(e => e.kind === "cancelled")?.who) + ".", leftWords(t)].filter(Boolean).join(" ")}</p></>
  if (s === "new") { const line = standsLine(t); return <>{line && <p className="muted">{line}</p>}{things}</> }
  const said = words || report(t), q = s === "needs_you" && !t.failed ? questionWords(t) : undefined
  if (!q || !said.endsWith(q)) return <Text of={said} />
  const rest = said.slice(0, -q.length).trim(), e = app.list?.inbox.find(e => e.task === t.id && entryWaits(e))
  return <>{rest && <Text of={rest} />}
    <div className="question open"><div className="asked"><Text of={q} /></div>{/* A report shows its own */ e && !rest.includes("![") && <QuestionPictures entry={e.id} of={e.pictures} />}{!!t.replies?.length && <Replies all={t.replies} on send={answer} entry={e?.id} pictures={e?.pictures} />}</div>
    <p className="small muted">{t.replies?.length ? tr("Tap an answer, and the task goes on. To ask something first, write below.", "Нажмите на ответ, и задача пойдёт дальше. Чтобы сначала спросить, напишите ниже.")
      : tr("Write your answer below, or ask something first.", "Напишите ответ ниже или сначала спросите.")}</p></>
}

function Folded({ on, text, children }: { on: boolean; text: string; children: ReactNode }) {
  const [open, set] = useState(!on), [ref, more] = useClamp(open, text)
  return <div><div ref={ref} className={open ? "" : "folded" + (more ? " long" : "")}>{children}</div>
    {(more || open && on) && <button className="link" aria-expanded={open} onClick={() => set(!open)}>{open ? tr("Hide", "Скрыть") : tr("Show all", "Показать целиком")}</button>}</div>
}

function Commits({ t }: { t: Todo }) {
  const parts = (t.work?.parts ?? []).filter(p => p.commits?.length)
  return parts.map((p, i) => <div key={i} className="card left">
    <div className="small muted">{[p.branch ? "" : tr("Commits", "Коммиты"), p.repo, p.branch && tr("branch ", "ветка ") + p.branch].filter(Boolean).join(" · ")}</div>
    {p.commits!.map((c, k) => <div key={k} className="commit"><code>{(c.hash ?? "").slice(0, 8)}</code><span>{c.subject}</span></div>)}
    {!!p.more && <div className="small faint">{tr(`${p.more} earlier`, `Раньше: ${p.more}`)}</div>}
  </div>)
}

export function Comments({ all, t, here, above }: { all: Comment[]; /** None: they are under a question. */ t?: Todo; here: string; above?: string }) {
  const rows = remarks(all)
  if (!rows.length) return <p className="faint">{tr("Nothing yet", "Пока ничего")}</p>
  return <div className="comments">{rows.map(r => r.is === "day" ? <div key={r.key} className="small muted strong">{dayLabel(r.at)}</div> : r.is === "steps" ? <StepRows key={r.key} all={r.all} here={here} />
    : r.c.kind === "event" || r.c.id === above ? <EventRow key={r.key} c={r.c} t={t} here={here} above={r.c.id === above} /> : <CommentRow key={r.key} c={r.c} here={here} />)}</div>
}
const nobody: Author = { kind: "" }
const Spot = ({ color }: { color: string }) => <span className="spot"><i style={{ background: color }} /></span>
const At = ({ c }: { c: Comment }) => c.at ? <span className="time">{clock(c.at)}</span> : null

function StepRows({ all, here }: { all: Comment[]; here: string }) {
  const [open, set] = useState(false), last = all.at(-1)!, n = all.length, who = engineOf(last.by?.engine) ?? authorWords(last.by ?? nobody, here)
  return <div>
    <button className="remark steps-head" aria-expanded={open} onClick={() => set(!open)}><span className="spot"><Icon of={open ? "down" : "right"} size={12} /></span><span>{who}: {stepsWords(n)}</span><At c={last} /></button>
    {(open ? all : [last]).map(c => <div key={c.id} className="remark"><Spot color="var(--accent)" /><span><Words of={plain(commentWords(c))} /></span>{open && <At c={c} />}</div>)}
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
  return <div className="comment"><div className="line"><AuthorName of={by} here={here} /><At c={c} /></div>
    {what && <div className="small" style={{ color }}>{what}</div>}
    {c.kind === "edit" && c.was ? <Changes old={c.was} now={words} /> : words && <Folded on={by.kind !== "user" && words.length > 1500} text={words}>{own ? <SaidWords of={words} /> : <Text of={words} />}</Folded>}
    {w && <div className="small muted line"><Icon of="clip" size={13} />{w}</div>}
    {(c.state === "sending" || c.state === "queued") && <div className="time">{tr("On its way", "Отправляется")}</div>}
    {c.state === "failed" && <div className="time bad">{tr("Not sent", "Не отправлено")}</div>}
  </div>
}
