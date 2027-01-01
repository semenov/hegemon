import { tr } from "./language.ts"
import { plain } from "./markdown.ts"
import type { Ms } from "./times.ts"

// What a task has made outside its project: a container, a simulator, a server left running. As TaskMade.swift.

/** `state`: none, it's there; "gone", "removed" by the server; "kept" on purpose, "used" since by somebody, "unsure", "other": something else is under its name. `stopped`: turned off after the task, removed a week later. */
export type MadeThing = { kind: string; id: string; name?: string; state?: string; why?: string; trouble?: string; stopped?: Ms }
export const isGone = (m: MadeThing) => m.state === "gone" || m.state === "removed"

function kindName(kind: string): string {
  switch (kind) {
    case "container": return tr("container", "контейнер")
    case "image": return tr("image", "образ")
    case "volume": return tr("volume", "том")
    case "network": return tr("network", "сеть")
    case "simulator": return tr("simulator", "симулятор")
    case "vm": return tr("virtual machine", "виртуальная машина")
    case "process": return tr("process", "процесс")
    default: return ""
  }
}
export const madeTitle = (m: MadeThing) => [kindName(m.kind), m.name || m.id].filter(Boolean).join(" ")
/** Why it's still there, or what becomes of it. `over`: the task is. */
export function madeStands(m: MadeThing, over: boolean): string {
  if (m.kind === "elsewhere") return tr("Not on this computer: Lunokod doesn't remove it", "Не на этом компьютере: Lunokod сам не удаляет")
  switch (m.state) {
    case undefined: case "": break
    case "kept": return tr("Stays: ", "Оставлено: ") + plain(m.why ?? "")
    case "used": return tr("Stays: it was used after the task", "Оставлено: им пользовались после задачи")
    case "unsure": return tr("Stays: it can't be told whether anybody has used it since", "Оставлено: не узнать, пользовались ли ею после задачи")
    case "other": return tr("There's something else under this name now, it stays", "Под этим именем теперь другое, его не трогаем")
    default: return tr("Stays", "Оставлено") // from a newer server
  }
  if (m.trouble) return tr("Couldn't be removed yet: ", "Пока не удалось убрать: ") + m.trouble
  if (m.stopped) return tr("Turned off. Will be removed in a week if nobody starts it", "Остановлено. Уберётся через неделю, если никто не запустит")
  return over ? tr("Will be removed by itself once nobody needs it", "Уберётся само, когда станет не нужно") : tr("There while the task goes on", "Есть, пока задача идёт")
}
