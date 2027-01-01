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
    case "agent": case "topic": return ["spark", "var(--accent)"]
    case "chat": return ["bubble", "var(--violet)"]
    case "hq": return ["hall", "var(--violet)"]
    case "task": return ["hammer", "var(--violet)"]
    case "project": return ["folder", "var(--violet)"]
    case "program": return ["terminal", "var(--muted)"]
    case "app": return ["gear", "var(--muted)"]
    default: return ["unknown", "var(--muted)"]
  }
}
export function AuthorName({ of, here, name = true, round }: { of: Author; here?: string; name?: boolean; /** Its sign on a circle, as on the cards. */ round?: boolean }) {
  const [sign, color] = authorSign(of)
  return <span className={"author" + (round ? " round" : "")} style={{ color }}><Icon of={sign} size={13} label={name ? undefined : authorWords(of, here)} />{name && authorWords(of, here)}</span>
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
  return <button className={"press" + (main ? " main" : "") + (small ? " small" : "") + (danger ? " danger" : "")} disabled={off} onClick={onClick}>{children}</button>
}
export const IconPress = ({ of, label, onClick, size = 18 }: { of: Sign; label: string; onClick(): void; size?: number }) =>
  <button className="icon-press" aria-label={label} title={label} onClick={onClick}><Icon of={of} size={size} /></button>

/** A window over the page. The browser's own: focus, Esc and what's behind it are its care. */
export function Panel({ close, wide, label, children }: { close(): void; wide?: boolean; label?: string; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => { ref.current?.showModal() }, [])
  return <dialog ref={ref} aria-label={label} className={wide ? "wide" : undefined} onCancel={e => { e.preventDefault(); close() }} onMouseDown={e => { if (e.target === ref.current) close() }}>{children}</dialog>
}

/** Asks once more before what's hard to take back. */
export function Sure({ title, words, yes, no, main, onYes, onNo }: { title: string; words?: string; yes: string; no: string; /** Nothing is lost by it. */ main?: boolean; onYes(): void; onNo(): void }) {
  return <Panel close={onNo}>
    <div className="sure"><h2>{title}</h2>{words && <p>{words}</p>}<div className="presses"><Press onClick={onNo}>{no}</Press><Press danger={!main} main={main} onClick={onYes}>{yes}</Press></div></div>
  </Panel>
}

/** A few choices in a row, one picked. */
export function Choices<T extends string | number | boolean>({ all, picked, name, pick, label, small }: { all: T[]; picked?: T; name(x: T): string; pick(x: T): void; label?: string; small?: boolean }) {
  return <div className={"choices" + (small ? " small" : "")} role="radiogroup" aria-label={label}>{all.map(x => <button key={`${x}`} role="radio" aria-checked={x === picked} onClick={() => pick(x)}>{name(x)}</button>)}</div>
}
/** What's picked, as a word that opens the others. */
export function Pick<T extends string | number>({ all, picked, name, pick, label }: { all: T[]; picked: T; name(x: T): string; pick(x: T): void; label: string }) {
  return <span className="pick"><select aria-label={label} value={picked} onChange={e => pick(all.find(x => `${x}` === e.target.value)!)}>{all.map(x => <option key={x} value={x}>{name(x)}</option>)}</select><Icon of="down" size={11} /></span>
}
export const Empty = ({ title, words }: { title: string; words?: string }) => <div className="empty"><h2>{title}</h2>{words && <p>{words}</p>}</div>
