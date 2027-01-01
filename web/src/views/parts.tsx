import { type ReactNode, useEffect, useRef, useState } from "react"
import { type Author, authorWords } from "../model/items.ts"
import { tr } from "../model/language.ts"
import type { State } from "../net/link.ts"
import { Icon, type Sign } from "./icons.tsx"
import { useApp } from "./use.ts"

/** Copies, and says for a moment that it's done. */
export function copied(): [boolean, (s: string) => void] {
  const [done, set] = useState(false)
  useEffect(() => { if (!done) return; const t = setTimeout(() => set(false), 1500); return () => clearTimeout(t) }, [done])
  return [done, s => { navigator.clipboard?.writeText(s).then(() => set(true), () => {}) }]
}

/** A line for the terminal, copied by a press. */
export function CopyLine({ line }: { line: string }) {
  const [done, copy] = copied()
  return <button className="copy-line" onClick={() => copy(line)} aria-label={tr("Copy", "Скопировать")}><code>{line}</code><Icon of={done ? "check" : "copy"} size={15} color={done ? "var(--accent)" : "var(--muted)"} /></button>
}

export type Glow = "idle" | "busy" | "unread" | "waiting" | "offline"
export const Beacon = ({ is, label }: { is: Glow; label?: string }) => <span className={"beacon " + is} role={label ? "img" : undefined} aria-label={label} title={label} />
export const connectionWords = (s: State) => s === "online" ? tr("Connected", "На связи") : s === "connecting" ? tr("Connecting", "Подключение") : tr("Offline", "Не в сети")

const authorSign = (a: Author): [Sign, string] => {
  switch (a.kind) {
    case "user": return ["person", "var(--link)"]
    case "agent": return ["hammer", "var(--accent)"]
    case "topic": return ["spark", "var(--accent)"]
    case "chat": return ["speaks", "var(--violet)"]
    case "hq": return ["hall", "var(--violet)"]
    case "task": return ["list", "var(--violet)"]
    case "project": return ["folder", "var(--violet)"]
    case "program": return ["terminal", "var(--muted)"]
    case "app": return ["gear", "var(--muted)"]
    default: return ["unknown", "var(--muted)"]
  }
}
export function AuthorName({ of, here, name = true, round, bare }: { of: Author; here?: string; name?: boolean; /** Its sign on a circle, as on the cards. */ round?: boolean; /** Without its sign, which stands elsewhere. */ bare?: boolean }) {
  const [sign, color] = authorSign(of)
  return <span className={"author" + (round ? " round" : "")} style={{ color }}>{!bare && <Icon of={sign} size={13} label={name ? undefined : authorWords(of, here)} />}{name && authorWords(of, here)}</span>
}

/** A task's number; a click opens the task, unless it stands on what opens it anyway. */
export function TaskNumber({ of, still }: { of?: string; still?: boolean }) {
  const app = useApp()
  if (!of) return null
  return still ? <span className="number">◆ {of}</span> : <button className="number" onClick={e => { e.stopPropagation(); app.openTask(of) }}>◆ {of}</button>
}

/** An output: its first lines (or last, of what still runs), the rest behind a click. */
export function Output({ of, max, last, className }: { of: string; max: number; last?: boolean; className?: string }) {
  const [all, set] = useState(false), lines = of.replace(/\n$/, "").split("\n"), n = lines.length, cut = !all && n > max
  return <div className={"output " + (className ?? "")}>
    <pre>{(cut ? last ? lines.slice(-max) : lines.slice(0, max) : lines).join("\n")}</pre>
    {cut && <button className="more" onClick={() => set(true)}>{tr(`Show all ${n} lines`, `Показать все строки: ${n}`)}</button>}
  </div>
}

export function Press({ children, main, onClick, off, small, danger }: { children: ReactNode; main?: boolean; onClick(): void; off?: boolean; small?: boolean; danger?: boolean }) {
  return <button type="button" className={"press" + (main ? " main" : "") + (small ? " small" : "") + (danger ? " danger" : "")} disabled={off} onClick={onClick}>{children}</button>
}
export const IconPress = ({ of, label, onClick, size = 18 }: { of: Sign; label: string; onClick(): void; size?: number }) =>
  <button className="icon-press" aria-label={label} title={label} onClick={onClick}><Icon of={of} size={size} /></button>

const sheet = matchMedia("(max-width: 799px)")
/** A window over the page. The browser's own: focus, Esc and what's behind it are its care. */
export function Panel({ close, wide, alert, label, children }: { close(): void; wide?: boolean; /** Only a question, yes or no: in the middle on a phone too. */ alert?: boolean; label?: string; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null), out = useRef(close)
  out.current = close
  useEffect(() => {
    ref.current?.showModal()
    // By touch no button in it is to look picked
    if (matchMedia("(pointer: coarse)").matches && !document.activeElement?.matches("input, textarea")) ref.current?.focus()
    const d = ref.current
    return () => d?.close() // its screen went under another (stack.tsx)
  }, [])
  // On a phone it's a sheet from below, as the app's: pulled down by its upper edge it goes away
  useEffect(() => {
    const d = ref.current
    if (!d || alert) return
    let from: number | undefined, by = 0
    const down = (e: TouchEvent) => { if ((e.target as Element).closest("dialog") !== d) return; /* one over it has its own edge */ const y = e.touches[0].clientY; from = sheet.matches && e.touches.length === 1 && y - d.getBoundingClientRect().top < 64 ? y : undefined; by = 0 }
    const move = (e: TouchEvent) => { if (from === undefined) return; by = Math.max(0, e.touches[0].clientY - from); e.preventDefault(); d.style.transition = "none"; d.style.translate = `0 ${by}px` }
    const up = () => {
      if (from === undefined) return
      from = undefined; d.style.transition = "translate .22s ease-out"
      if (by > 90) { d.style.translate = "0 100%"; setTimeout(() => out.current(), 200) } else d.style.translate = ""
    }
    d.addEventListener("touchstart", down, { passive: true }); d.addEventListener("touchmove", move, { passive: false }); d.addEventListener("touchend", up); d.addEventListener("touchcancel", up)
    return () => { d.removeEventListener("touchstart", down); d.removeEventListener("touchmove", move); d.removeEventListener("touchend", up); d.removeEventListener("touchcancel", up) }
  }, [alert])
  return <dialog ref={ref} tabIndex={-1} aria-label={label} className={alert ? "alert" : wide ? "wide" : undefined} onCancel={e => { if (e.target !== ref.current) return; /* one inside it: React passes it on */ e.preventDefault(); close() }} onMouseDown={e => { if (e.target === ref.current) close() }}>{children}</dialog>
}

/** Asks once more before what's hard to take back. */
export function Sure({ title, words, yes, no, main, onYes, onNo }: { title: string; words?: string; yes: string; no: string; /** Nothing is lost by it. */ main?: boolean; onYes(): void; onNo(): void }) {
  return <Panel close={onNo} alert>
    <div className="sure"><h2>{title}</h2>{words && <p>{words}</p>}<div className="presses"><Press onClick={onNo}>{no}</Press><Press danger={!main} main={main} onClick={onYes}>{yes}</Press></div></div>
  </Panel>
}

/** A few choices in a row, one picked. */
export function Choices<T extends string | number | boolean>({ all, picked, name, pick, label, small, quiet }: { all: T[]; picked?: T; name(x: T): string; pick(x: T): void; label?: string; small?: boolean; /** What one looks at, not a setting: as the system's own, gray. */ quiet?: boolean }) {
  return <div className={"choices" + (small ? " small" : "") + (quiet ? " looks" : "")} role="radiogroup" aria-label={label}>{all.map(x => <button key={`${x}`} role="radio" aria-checked={x === picked} onClick={() => pick(x)}>{name(x)}</button>)}</div>
}
/** What's picked, as a word that opens the others. */
export function Pick<T extends string | number>({ all, picked, name, pick, label }: { all: T[]; picked: T; name(x: T): string; pick(x: T): void; label: string }) {
  return <span className="pick"><select aria-label={label} value={picked} onChange={e => pick(all.find(x => `${x}` === e.target.value)!)}>{all.map(x => <option key={x} value={x}>{name(x)}</option>)}</select><Icon of="down" size={11} /></span>
}
export const Empty = ({ title, words }: { title: string; words?: string }) => <div className="empty"><h2>{title}</h2>{words && <p>{words}</p>}</div>
export const PanelHead = ({ title, close }: { title: string; close(): void }) => <div className="panel-head"><h2>{title}</h2><IconPress of="cross" size={18} label={tr("Close", "Закрыть")} onClick={close} /></div>
