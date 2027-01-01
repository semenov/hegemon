import { type ReactNode, useEffect, useState } from "react"
import { tr, trc } from "../model/language.ts"
import { plain } from "../model/markdown.ts"
import { isWhole, late, nextWords, ruleWords, type Run, runMoment, runWords, type Schedule, scheduleChange, soonest, type When, whenOf } from "../model/queue.ts"
import { format, type Ms } from "../model/times.ts"
import { Icon } from "./icons.tsx"
import { Choices, IconPress, Panel, PanelHead, Press, Sure } from "./parts.tsx"
import { useApp, useNow } from "./use.ts"

// What goes by the clock (SchedulesPanel.swift): a line over the tasks, its list, one of them, and that one being changed.

export function SchedulesRow({ of, named }: { of: Schedule[]; named?: boolean }) {
  const [open, set] = useState(false), now = useNow(60_000), next = soonest(of)
  return <><button className="plate plate-row quiet" onClick={() => set(true)}><span className="grow"><span>{tr("On schedule", "По расписанию")} <span className="faint">{of.length}</span></span></span><span className="faint">{next ? nextWords(next, now) : tr("Paused", "На паузе")}</span><Icon of="right" size={12} color="var(--faint)" /></button>
    {open && <Schedules of={of} named={named} now={now} close={() => set(false)} />}</>
}

function Schedules({ of, named, now, close }: { of: Schedule[]; named?: boolean; now: Ms; close(): void }) {
  const [id, look] = useState(""), [edits, edit] = useState(false), s = of.find(s => s.id === id), name = tr("On schedule", "По расписанию")
  const back = () => edits ? edit(false) : id ? look("") : close()
  // Deleted, or it was for once
  useEffect(() => { if (id && !s) { look(""); edit(false) } }, [id, !s])
  return <Panel close={back} label={name}><div className="tasks-panel" key={edits ? "edit" : id}>
    {s && edits ? <Editor of={s} now={now} done={() => edit(false)} /> : s ? <One of={s} now={now} back={() => look("")} change={() => edit(true)} close={close} /> : <><PanelHead title={name} close={close} />
      {of.map(s => <button key={s.id} className="schedule" onClick={() => look(s.id)}><span>{named && <span className="small violet strong">{s.project || tr("General chat", "Общий чат")}</span>}<b>{plain(s.title)}</b><span className="muted">{ruleWords(s, now)}</span>
        {s.paused ? <span className="faint">{tr("Paused", "На паузе")}</span> : !s.once && s.next && <span className="accent">{nextIs(s, now)}</span>}</span><Icon of="right" size={12} color="var(--faint)" /></button>)}
      <p className="muted">{tr("To add one, say in the chat what is to be done and when.", "Чтобы добавить, скажите в чате, что и когда делать.")}</p></>}</div></Panel>
}
const nextIs = (s: Schedule, now: Ms) => tr(`Next: ${nextWords(s, now)}`, `Следующий раз: ${nextWords(s, now)}`)

function One({ of: s, now, back, change, close }: { of: Schedule; now: Ms; back(): void; change(): void; close(): void }) {
  const app = useApp(), [busy, work] = useState(false), [wrong, say] = useState<string>(), [sure, ask] = useState(false), runs = s.runs ?? []
  const run = async (what: Promise<string | undefined>) => { work(true); say(undefined); say(await what); work(false) }
  const color = (r: Run) => r.stage === "needs_you" ? "var(--attention)" : r.stage === "running" || r.stage === "done" ? "var(--accent)" : "var(--muted)"
  return <><div className="panel-head"><IconPress of="left" size={18} label={tr("Back", "Назад")} onClick={back} /><IconPress of="cross" size={18} label={tr("Close", "Закрыть")} onClick={close} /></div>
    <div><h2>{plain(s.title)}</h2><p>{ruleWords(s, now)}</p>{s.readonly && <p className="small muted">{tr("Changes no files", "Не меняет файлы")}</p>}</div>
    <label className="switch"><span><b>{s.paused ? tr("Paused", "На паузе") : tr("On", "Включено")}</b><small>{s.paused ? tr("Doesn’t start by itself.", "Само не начинается.") : nextIs(s, now)}</small></span><input type="checkbox" role="switch" checked={!s.paused} disabled={busy} onChange={() => run(app.schedule("PATCH", s.id, { paused: !s.paused }))} /></label>
    <p className="schedule typed">{s.text}</p>
    {wrong && <p className="attention" role="alert">{wrong}</p>}
    <div className="two"><Press off={busy} onClick={change}>{tr("Change", "Изменить")}</Press><Press off={busy} onClick={() => run(app.schedule("POST", s.id))}>{tr("Start now", "Начать сейчас")}</Press></div>
    {runs.length > 0 && <div className="went"><h3>{tr("Runs", "Запуски")}</h3>{runs.map(r => {
      const key = r.over ?? (r.stage ? r.key : undefined), inside: ReactNode = <><span className="grow"><span>{runMoment(r.at, now)}</span>{late(r) && <small>{tr(`Was due ${runMoment(r.due, now)}`, `По расписанию: ${runMoment(r.due, now)}`)}</small>}</span><span style={{ color: color(r) }}>{runWords(r)}</span></>
      return key ? <button key={r.at + r.due} onClick={() => { close(); app.openTask(key) }}>{inside}<Icon of="right" size={11} color="var(--faint)" /></button> : <div key={r.at + r.due} className="muted">{inside}</div>
    })}</div>}
    <Press danger off={busy} onClick={() => ask(true)}>{tr("Delete schedule", "Удалить расписание")}</Press>
    {sure && <Sure title={tr("Delete this schedule?", "Удалить это расписание?")} words={tr("What it has done stays in the history.", "Всё, что по нему сделано, останется в истории.")} yes={tr("Delete", "Удалить")} no={tr("Cancel", "Отмена")} onNo={() => ask(false)} onYes={() => { ask(false); run(app.schedule("DELETE", s.id)) }} />}
  </>
}

const kindName = (k: When["kind"]) => k === "daily" ? tr("Daily", "Каждый день") : k === "weekly" ? tr("Weekly", "Дни") : k === "monthly" ? tr("Monthly", "Числа") : tr("Once", "Один раз")
const weekday = (d: number) => format({ weekday: "short" }, new Date(2024, 0, d).getTime()) // the 1st was a Monday
const two = (n: number) => `${n}`.padStart(2, "0")
/** As the browser's own field for a day and a time has it. */
const local = (at: Ms) => { const d = new Date(at); return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}T${two(d.getHours())}:${two(d.getMinutes())}` }
const upTo = (n: number) => Array.from({ length: n }, (_, i) => i + 1)

function Editor({ of: s, now, done }: { of: Schedule; now: Ms; done(): void }) {
  const app = useApp(), [was] = useState(() => whenOf(s, now)), [w, put] = useState(was), [title, name] = useState(s.title), [text, write] = useState(s.text), [busy, work] = useState(false), [wrong, say] = useState<string>()
  const ready = !!title.trim() && !!text.trim() && isWhole(w, Date.now()) && !busy
  const save = async () => {
    const body = scheduleChange(s, title, text, was, w)
    if (!Object.keys(body).length) return done()
    work(true)
    const e = await app.schedule("PATCH", s.id, body)
    if (e) { say(e); work(false) } else done()
  }
  const chips = (n: number, picked: number[], pick: (n: number[]) => void, word: (n: number) => string) => <div className="day-chips">{upTo(n).map(d => { const on = picked.includes(d); return <button key={d} type="button" aria-pressed={on} onClick={() => pick(on ? picked.filter(x => x !== d) : [...picked, d])}>{word(d)}</button> })}</div>
  const time = (i: number, t?: string) => put({ ...w, times: t === undefined ? w.times.filter((_, j) => j !== i) : w.times.map((x, j) => j === i ? t : x) })
  return <form className="editor" onSubmit={e => { e.preventDefault(); if (ready) save() }}><h2>{tr("Schedule", "Расписание")}</h2>
    <Choices all={["daily", "weekly", "monthly", "once"] as const} picked={w.kind} name={kindName} pick={kind => put({ ...w, kind })} label={tr("When", "Когда")} small />
    {w.kind === "once" ? <label className="at-time"><span>{tr("When", "Когда")}</span><input type="datetime-local" value={local(w.once)} min={local(now)} onChange={e => { const at = new Date(e.target.value).getTime(); if (at) put({ ...w, once: at }) }} /></label> : <>
      {w.kind === "weekly" && chips(7, w.days, days => put({ ...w, days }), weekday)}
      {w.kind === "monthly" && chips(31, w.dates, dates => put({ ...w, dates }), d => `${d}`)}
      <div className="times">{w.times.map((t, i) => <div key={i} className="at-time"><label><span>{tr("Time", "Время")}</span><input type="time" value={t} onChange={e => time(i, e.target.value)} /></label>{w.times.length > 1 && <button type="button" className="icon-press" aria-label={tr("Remove", "Убрать")} onClick={() => time(i)}><Icon of="minusCircle" size={18} /></button>}</div>)}
        {w.times.length < 24 && <button type="button" className="link line" onClick={() => put({ ...w, times: [...w.times, "18:00"] })}><Icon of="plus" size={14} />{tr("Another time", "Ещё время")}</button>}
        <p className="small muted">{trc("By the clock of the Mac.", "По часам Мака.")}</p></div></>}
    <label className="named"><span>{tr("Name", "Название")}</span><input className="reason" value={title} onChange={e => name(e.target.value)} /></label>
    <label className="named"><span>{tr("What to do", "Что делать")}</span><textarea className="reason" rows={5} value={text} onChange={e => write(e.target.value)} /></label>
    {wrong && <p className="attention" role="alert">{wrong}</p>}
    <div className="two"><Press onClick={done}>{tr("Cancel", "Отмена")}</Press><Press main off={!ready} onClick={save}>{tr("Save", "Сохранить")}</Press></div>
  </form>
}
