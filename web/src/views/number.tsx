import { useSyncExternalStore } from "react"
import { asWritten, taskNames } from "../model/names.ts"
import { useApp } from "./use.ts"

/** A task in a text: "◆ " and its title, or its number while nobody here knows that one. `still`: it stands on what's pressed itself. */
export function TaskNumber({ of, still, inline }: { of?: string; still?: boolean; inline?: boolean }) {
  const app = useApp(), key = of?.toLowerCase() ?? "", name = useSyncExternalStore(taskNames.watch, () => taskNames.of(key))
  if (!of) return null
  const look = { className: "number" + (inline ? " inline" : "") + (name ? " named" : ""), "data-task": name && key, title: name && key }, inside = "◆\u00a0" + (name ?? of)
  return still ? <span {...look}>{inside}</span>
    // Not a button: one is a box, and a long title has to go on in the next line as the words around it do
    : <a {...look} role="button" tabIndex={0} onClick={e => { e.preventDefault(); e.stopPropagation(); app.openTask(key) }} onKeyDown={e => { if (e.key === "Enter") { e.preventDefault(); e.stopPropagation(); app.openTask(key) } }}>{inside}</a>
}

const marked = (r: Range) => [...r.cloneContents().querySelectorAll<HTMLElement>("[data-task]")]
/** What's selected, with the tasks' numbers where their titles are shown. */
export function written(s: Selection): string {
  if (!s.rangeCount) return ""
  return asWritten(s.toString(), marked(s.getRangeAt(0)).map(e => ({ key: e.dataset.task!, shown: e.textContent! })))
}
/** Copied by the browser itself: the same. */
export function copyWritten(e: ClipboardEvent) {
  const s = getSelection()
  if (e.defaultPrevented || !e.clipboardData || !s?.rangeCount || s.isCollapsed || (e.target as Element).closest?.("textarea, input")) return
  const room = document.createElement("div")
  room.append(s.getRangeAt(0).cloneContents())
  const all = [...room.querySelectorAll<HTMLElement>("[data-task]")]
  if (!all.length) return
  const text = written(s)
  for (const m of all) m.replaceWith(m.dataset.task!)
  e.preventDefault(); e.clipboardData.setData("text/plain", text); e.clipboardData.setData("text/html", room.innerHTML)
}
