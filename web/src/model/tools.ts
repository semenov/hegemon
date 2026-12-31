import { given, type Item, str } from "./items.ts"
import { many, own, said, tr } from "./language.ts"

export type Glyph = "terminal" | "doc" | "pencil" | "trash" | "globe" | "lock" | "puzzle" | "book" | "search" | "folder" | "people" | "list" | "ask" | "map" | "wrench"
/** What a step of the agent's is about, for its card. `code`: the title is the command itself. As Tools.kt. */
export type ToolInfo = { glyph: Glyph; title: string; detail?: string; code?: boolean }

export function toolInfo(item: Item): ToolInfo {
  const input = given(item), s = (k: string) => str(input, k), file = (k: string) => s(k).slice(s(k).lastIndexOf("/") + 1)
  const streaming = item.state === "streaming", path = () => streaming ? "" : relative(s("file_path"))
  switch (item.tool) {
    case "Bash": {
      // Its description, which the agent may leave out; then a name the computer made of the command; then the command itself
      const command = core(s("command")), named = own(item.title ?? "", item.title_ru)
      const bare = !s("description") && !streaming && !named && item.kind === "tool" && !!command
      const title = s("description") || (streaming ? tr("Writing a command", "Пишет команду") : named || (bare ? command.split("\n")[0].slice(0, 90) : tr("Run a command", "Запуск команды")))
      return { glyph: "terminal", title, detail: item.kind !== "tool" ? s("command") : bare ? undefined : command, code: bare }
    }
    case "Read": return { glyph: "doc", title: tr("Read ", "Чтение ") + file("file_path"), detail: relative(s("file_path")) }
    case "Edit": case "MultiEdit": {
      const now = s("new_string") || (Array.isArray(input?.edits) ? input.edits.map((e: any) => str(e, "new_string")).join("\n") : "")
      return { glyph: "pencil", title: (streaming ? tr("Editing ", "Правка ") : tr("Edit ", "Правка ")) + file("file_path"), detail: withLines(path(), now) }
    }
    case "Write": return { glyph: "pencil", title: (streaming ? tr("Writing ", "Запись ") : tr("Write ", "Запись ")) + file("file_path"), detail: withLines(path(), s("content")) }
    case "Delete": return { glyph: "trash", title: tr("Delete ", "Удаление ") + file("file_path"), detail: relative(s("file_path")) }
    case "ChangeFiles": return { glyph: "pencil", title: tr("Change files", "Изменить файлы"), detail: s("detail") }
    case "Network": return { glyph: "globe", title: tr("Connect to ", "Подключиться к ") + s("detail") }
    case "MoreAccess": return {
      glyph: "lock", title: tr("Get more access", "Расширить доступ"),
      detail: s("detail").split("\n").filter(Boolean).map(l => l === "network" ? tr("the network", "сеть") : l.startsWith("read ") ? tr("read ", "чтение: ") + l.slice(5) : l.startsWith("write ") ? tr("write ", "запись: ") + l.slice(6) : l).join("\n"),
    }
    case "Confirm": return { glyph: "puzzle", title: tr("Use ", "Использовать ") + s("server"), detail: s("detail") }
    case "NotebookEdit": return { glyph: "book", title: tr("Edit notebook ", "Правка блокнота ") + file("notebook_path") }
    case "Grep": return { glyph: "search", title: tr("Search for ", "Поиск: ") + s("pattern"), detail: relative(s("path")) }
    case "Glob": return { glyph: "folder", title: tr("Find ", "Поиск файлов: ") + s("pattern") }
    case "WebSearch": case "web_search": return { glyph: "globe", title: tr("Search the web", "Поиск в интернете"), detail: s("query") }
    case "WebFetch": return { glyph: "globe", title: tr("Read ", "Чтение ") + (host(s("url")) || tr("a web page", "веб-страницы")), detail: s("url") }
    case "Task": case "Agent": return { glyph: "people", title: s("description") || tr("Agent", "Агент"), detail: s("subagent_type") }
    case "TodoWrite": return { glyph: "list", title: tr("Plan", "План") }
    case "AskUserQuestion": return { glyph: "ask", title: tr("Question for you", "Вопрос вам") }
    case "ExitPlanMode": return { glyph: "map", title: tr("Plan ready", "План готов") }
  }
  const name = item.tool ? said(item.tool) : tr("Tool", "Инструмент")
  return name.startsWith("mcp__") ? { glyph: "puzzle", title: name.split("__").slice(1).filter(Boolean).join(" · ") } : { glyph: "wrench", title: name }
}

const host = (url: string) => { try { return new URL(url).host } catch { return "" } }

/** The command without what it always starts with: comments, `cd` to the project. The whole of it is a click away. */
export function core(command: string): string {
  let s = command
  for (;;) {
    s = s.replace(/^[\s;]+/, "")
    const end = s.search(/[\n;&]/)
    if (s.startsWith("#")) { const nl = s.indexOf("\n"); s = nl < 0 ? "" : s.slice(nl + 1) }
    else if (s.startsWith("cd ") && end > 0 && !s.slice(0, end).includes("(")) s = s.slice(end).replace(/^&+/, "")
    else return s || command
  }
}

/** "path · 180 lines", or the count alone while the text comes. */
function withLines(path: string, text: string): string {
  if (!text) return path
  const n = text.split("\n").length - (text.endsWith("\n") ? 1 : 0)
  const lines = n === 1 ? tr("1 line", many(n, "строка", "строки", "строк")) : tr(`${n} lines`, many(n, "строка", "строки", "строк"))
  return path ? `${path} · ${lines}` : lines
}

/** Paths inside the project read better without the long prefix. */
export function relative(p: string): string {
  const parts = p.split("/").filter(Boolean), i = parts.indexOf("Dev")
  return i >= 0 && i + 2 < parts.length ? parts.slice(i + 2).join("/") : p.replace(/^\/(Users|home)\/[^/]+/, "~")
}

/** Line by line what a change took out (-1), put in (1) and left (0). Fine for the small pieces agents change. */
export function diff(old: string, now: string): [number, string][] {
  const a = old.split("\n"), b = now.split("\n")
  if (a.length * b.length > 250_000) return [...a.map(l => [-1, l] as [number, string]), ...b.map(l => [1, l] as [number, string])]
  const same = Array.from({ length: a.length + 1 }, () => new Int32Array(b.length + 1))
  for (let i = a.length - 1; i >= 0; i--) for (let j = b.length - 1; j >= 0; j--) same[i][j] = a[i] === b[j] ? same[i + 1][j + 1] + 1 : Math.max(same[i + 1][j], same[i][j + 1])
  const out: [number, string][] = []
  let i = 0, j = 0
  while (i < a.length || j < b.length) {
    if (i < a.length && j < b.length && a[i] === b[j]) { out.push([0, a[i++]]); j++ }
    else if (j === b.length || i < a.length && same[i + 1][j] >= same[i][j + 1]) out.push([-1, a[i++]])
    else out.push([1, b[j++]])
  }
  return out
}
