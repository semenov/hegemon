import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react"
import { type App, why } from "../app.ts"
import { tr } from "../model/language.ts"
import { canCancel, canStart, doer, statusOf, type Todo } from "../model/tasks.ts"
import { Icon, type Sign } from "./icons.tsx"
import { Panel, Press, Sure } from "./parts.tsx"
import { useApp } from "./use.ts"

// What a long press on a task's card offers, or the right button of a mouse: as in the app.

type Spot = { x: number; y: number }
/** Held by a finger, or pressed by the mouse's other button. The tap that would follow opens nothing. */
export function Held({ open, children }: { open(at: Spot): void; children: ReactNode }) {
  const press = useRef<{ x: number; y: number; timer: ReturnType<typeof setTimeout>; held: boolean } | undefined>(undefined)
  const off = () => { clearTimeout(press.current?.timer) }
  useEffect(() => off, [])
  const hold = (x: number, y: number) => { const p = press.current; if (p?.held) return; if (p) { clearTimeout(p.timer); p.held = true } open({ x, y }) }
  return <div className="holds"
    onTouchStart={e => { off(); const { clientX: x, clientY: y } = e.touches[0]; press.current = e.touches.length > 1 ? undefined : { x, y, held: false, timer: setTimeout(() => hold(x, y), 450) } }}
    onTouchMove={e => { const p = press.current, t = e.touches[0]; if (p && !p.held && Math.hypot(t.clientX - p.x, t.clientY - p.y) > 9) off() }}
    onTouchEnd={e => { off(); if (press.current?.held) e.preventDefault(); press.current = undefined }} onTouchCancel={() => { off(); press.current = undefined }}
    onContextMenu={e => { if ((e.target as Element).closest("input, textarea")) return; e.preventDefault(); hold(e.clientX, e.clientY) }}>{children}</div>
}

const post = (app: App, t: Todo, what: string, body: object = {}) => app.link.call("POST", `/api/chats/${t.chat}/${what}`, { id: t.id, ...body }).then(() => true, e => { app.tell(why(e)); return false })

/** The card with its menu, if there's anything to do with the task. `t.chat` is needed. */
export function WithMenu({ t, children }: { t: Todo; children: ReactNode }) {
  const app = useApp(), [at, open] = useState<Spot>(), [asks, ask] = useState<"cancel" | "delete">(), s = statusOf(t)
  const all: [string, Sign, () => void, boolean?][] = [
    ...(canStart(t) ? [[tr("Start", "Начать"), "play", () => { post(app, t, "starttodo") }]] as [string, Sign, () => void][] : []),
    ...(s === "cancelled" ? [[tr("Return to work", "Вернуть"), "back", () => { post(app, t, "restoretodo") }]] as [string, Sign, () => void][] : []),
    ...(canCancel(t) && s !== "cancelled" ? [[tr("Cancel", "Отменить"), "cross", () => ask("cancel")]] as [string, Sign, () => void][] : []),
    ...(s !== "running" ? [[tr("Delete", "Удалить"), "trash", () => ask("delete"), true]] as [string, Sign, () => void, boolean][] : []),
  ]
  return <><Held open={open}>{children}</Held>
    {at && <Menu at={at} all={all} close={() => open(undefined)} />}
    {asks === "cancel" && <CancelTask t={t} close={() => ask(undefined)} />}
    {asks === "delete" && <DeleteTask t={t} close={() => ask(undefined)} />}</>
}

function Menu({ at, all, close }: { at: Spot; all: [string, Sign, () => void, boolean?][]; close(): void }) {
  const ref = useRef<HTMLDialogElement>(null)
  useLayoutEffect(() => {
    const d = ref.current!
    d.showModal()
    if (matchMedia("(pointer: coarse)").matches) d.focus()
    const { width: w, height: h } = d.getBoundingClientRect(), gap = 12
    d.style.left = Math.max(gap, Math.min(at.x - (matchMedia("(pointer: coarse)").matches ? w / 2 : 0), innerWidth - w - gap)) + "px"
    d.style.top = (at.y + 14 + h + gap > innerHeight ? Math.max(gap, at.y - h - 14) : at.y + 14) + "px"
  }, [])
  return <dialog ref={ref} tabIndex={-1} className="alert card-menu" onCancel={e => { e.preventDefault(); close() }} onMouseDown={e => { if (e.target === ref.current) close() }} onContextMenu={e => e.preventDefault()}>
    <div role="menu">{all.map(([name, sign, run, bad]) => <button key={name} role="menuitem" className={bad ? "bad" : undefined} onClick={() => { close(); run() }}><Icon of={sign} size={17} />{name}</button>)}</div>
  </dialog>
}

/** Asked before a task is deleted. */
export function DeleteTask({ t, close, done }: { t: Todo; close(): void; done?(): void }) {
  const app = useApp()
  return <Sure title={tr("Delete the task?", "Удалить задачу?")} words={tr("It can't be brought back.", "Вернуть её будет нельзя.")} yes={tr("Delete", "Удалить")} no={tr("Cancel", "Отмена")} onNo={close}
    onYes={() => { close(); app.link.call("DELETE", `/api/chats/${t.chat}/todos?todo=${encodeURIComponent(t.id)}`).then(done, e => app.tell(why(e))) }} />
}

/** Asked before a task is cancelled: why, if one wants to say, and what becomes of it. */
export function CancelTask({ t, close }: { t: Todo; close(): void }) {
  const app = useApp(), [reason, set] = useState(""), agent = doer(t), name = tr("Cancel the task?", "Отменить задачу?")
  const yes = () => { close(); post(app, t, "canceltodo", { reason: reason.trim() }) }
  return <Panel close={close} alert label={name}><form className="sure why" onSubmit={e => { e.preventDefault(); yes() }}>
    <h2>{name}</h2>
    <p>{t.running ? tr(`${agent} stops, with all it's running. The task stays in the list, and you can return it to work.`, `${agent} остановится вместе со всем, что запустил. Задача останется в списке, и её можно будет вернуть в работу.`)
      : tr("It won't be done. It stays in the list, and you can return it to work.", "Она не будет выполняться, но останется в списке, и её можно будет вернуть в работу.")}</p>
    <input className="reason" value={reason} onChange={e => set(e.target.value)} placeholder={tr("Why (optional)", "Почему (необязательно)")} aria-label={tr("Why (optional)", "Почему (необязательно)")} enterKeyHint="done" />
    <div className="presses"><Press onClick={close}>{tr("Keep it", "Не отменять")}</Press><Press danger onClick={yes}>{tr("Cancel the task", "Отменить задачу")}</Press></div>
  </form></Panel>
}
