import { useEffect } from "react"
import { type App, go, type Route } from "../app.ts"
import { works } from "../model/items.ts"
import { tr } from "../model/language.ts"
import { homeOf } from "../model/lists.ts"
import { canChange, takeBack } from "../queued.ts"
import { Panel, Press } from "./parts.tsx"
import { useApp } from "./use.ts"

const mac = /Mac|iPhone|iPad/.test(navigator.platform)
/** As the keyboard of this computer has it. */
export const mod = (k: string) => mac ? "⌘" + k : tr("Ctrl", "Ctrl") + "+" + k
const alt = (k: string) => mac ? "⌥" + k : "Alt+" + k

const field = () => document.activeElement instanceof HTMLTextAreaElement || document.activeElement instanceof HTMLInputElement ? document.activeElement : undefined
const message = () => [...document.querySelectorAll<HTMLTextAreaElement>(".pane.chat .composer textarea")].find(e => !e.closest("[inert]"))

/** The chats as they stand in the list: the one over all, those at hand, the topics. */
function inOrder(app: App): string[] {
  const l = app.list
  return l ? [l.general?.id, ...homeOf(l.chats.rows.filter(c => c.project), app.projects ?? [], Date.now()).recent.map(e => e.chat?.id), ...l.topics.rows.map(c => c.id)].flatMap(id => id ?? []) : []
}

/** The last message still in the queue comes back to be changed. */
export function changeQueued(app: App): boolean {
  if (app.route.at !== "chat") return false
  const open = app.chat(app.route.chat), b = open.model.boxes.findLast(b => canChange(b.item))
  if (b) takeBack(app, open, b.item, true)
  return !!b
}

/** Keys for the whole page. The browser's own aren't taken, but the search: on a chat it would look only through its end. */
export function useKeys(app: App) {
  useEffect(() => {
    const press = (e: KeyboardEvent) => {
      if (e.defaultPrevented || e.isComposing || document.querySelector("dialog[open]")) return
      const r: Route = app.route, chat = "chat" in r && r.at !== "inbox" ? r.chat ?? "" : "", main = mac ? e.metaKey && !e.ctrlKey : e.ctrlKey && !e.metaKey, on = field(), take = (f: () => void) => { e.preventDefault(); f() }
      if (main && !e.altKey && !e.shiftKey) switch (e.code) {
        case "KeyK": return take(() => app.seek())
        case "KeyF": {
          if (!chat || r.at === "task" || r.at === "changes") return
          const find = document.querySelector<HTMLInputElement>("#find-here:not([inert] *)")
          // Once more: the browser's own
          if (find && find === document.activeElement) return
          return take(() => { if (find) { find.focus(); find.select() } else go({ at: "search", chat, q: "" }) })
        }
        case "Slash": return take(() => app.showKeys(true))
        case "Period": if (chat && works(app.chat(chat).model.state)) take(() => app.chat(chat).act("interrupt")); return
      }
      if (e.altKey && !e.metaKey && !e.ctrlKey && !e.shiftKey && (e.key === "ArrowUp" || e.key === "ArrowDown")) {
        if (on?.value) return // there it moves among the words
        const all = inOrder(app), i = all.indexOf(chat), to = i < 0 ? all[0] : all[i + (e.key === "ArrowUp" ? -1 : 1)]
        return take(() => { if (to) go({ at: "chat", chat: to }) })
      }
      if (e.key === "Escape" && !on && (r.at === "search" || r.at === "found")) return take(() => go({ at: "chat", chat }))
      // Letters typed with nothing chosen go to the box
      const at = document.activeElement
      if (e.key.length === 1 && e.key !== " " && !e.metaKey && !e.ctrlKey && !e.altKey && (!at || at === document.body || at.classList.contains("feed"))) message()?.focus({ preventScroll: true })
    }
    addEventListener("keydown", press)
    return () => removeEventListener("keydown", press)
  }, [app])
}

export function KeysPanel() {
  const app = useApp(), close = () => app.showKeys(false)
  const rows: [string, string][] = [
    [mod("K"), tr("Find a project or a chat", "Найти проект или чат")], [mod("F"), tr("Search in the chat", "Поиск по чату")], [`${alt("↑")} ${alt("↓")}`, tr("The chat above or below in the list", "Чат выше или ниже в списке")],
    ["Enter", tr("Send", "Отправить")], [(mac ? "⇧" : "Shift+") + "Enter", tr("New line", "Новая строка")], ["↑", tr("In an empty box: change the message in the queue", "В пустом поле: изменить сообщение в очереди")],
    [mod("."), tr("Stop the agent", "Остановить агента")], ["Esc", tr("Close search", "Закрыть поиск")], [mod("/"), tr("This list", "Этот список")],
  ]
  return <Panel close={close} label={tr("Keyboard shortcuts", "Сочетания клавиш")}><div className="sure"><h2>{tr("Keyboard shortcuts", "Сочетания клавиш")}</h2>
    <dl className="keys">{rows.map(([k, w]) => <div key={k}><dt>{k.split(" ").map(x => <kbd key={x}>{x}</kbd>)}</dt><dd>{w}</dd></div>)}</dl>
    <div className="presses"><Press onClick={close}>{tr("Close", "Закрыть")}</Press></div></div></Panel>
}
