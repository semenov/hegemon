import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react"
import { tr } from "../model/language.ts"
import { Icon } from "./icons.tsx"

/** Where one writes. What's written is kept under `keep` till it's sent: also when the page loads anew. */
export function Composer({ keep, hint, busy, stop, send, focus, note }: { keep: string; hint: string; busy?: boolean; stop?(): void; send(s: string): void | Promise<boolean>; focus?: boolean; note?: ReactNode }) {
  const at = "draft " + keep, [text, set] = useState(() => read(at)), ref = useRef<HTMLTextAreaElement>(null), [coarse] = useState(() => matchMedia("(pointer: coarse)").matches), [goes, going] = useState(false)
  useEffect(() => { try { if (text) sessionStorage.setItem(at, text); else sessionStorage.removeItem(at) } catch { /* it's only not kept */ } }, [at, text])
  useLayoutEffect(() => { const e = ref.current!; e.style.height = "0"; e.style.height = e.scrollHeight + "px" }, [text])
  useEffect(() => { if (focus && !coarse) ref.current?.focus({ preventScroll: true }) }, [focus, keep])
  const said = text.trim()
  const press = async () => {
    if (!said || goes) return
    const way = send(said)
    if (!way) return set("")
    going(true)
    const ok = await way
    going(false)
    if (ok) set("")
  }
  return <div className="composer">{note}<div className="field">
    <textarea ref={ref} rows={1} value={text} placeholder={hint} aria-label={hint} readOnly={goes} onChange={e => set(e.target.value)} onKeyDown={e => {
      // Enter that ends a word of an input method isn't one to send; on a phone it's a new line
      if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing && e.keyCode !== 229 && !coarse) { e.preventDefault(); press() }
    }} />
    {busy && !said && stop ? <button className="send stop" aria-label={tr("Stop", "Остановить")} title={tr("Stop", "Остановить")} onClick={stop}><i /></button>
      : <button className="send" disabled={!said || goes} aria-label={tr("Send", "Отправить")} title={tr("Send", "Отправить")} onClick={press}><Icon of="arrowUp" size={20} /></button>}
  </div></div>
}
const read = (at: string) => { try { return sessionStorage.getItem(at) ?? "" } catch { return "" } }
