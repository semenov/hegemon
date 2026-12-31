package ai.semenov.hegemon

import java.net.URI
import java.net.URISyntaxException

/** What a step of the agent's is about, for its card: ToolInfo in ToolViews.swift. `code`: the title is the command itself. */
class ToolInfo(val glyph: Glyph, val title: String, val detail: String? = null, val code: Boolean = false) {
    companion object {
        fun of(item: Item): ToolInfo {
            val input = item.given
            fun s(k: String) = input.str(k)
            fun file(k: String) = s(k).substringAfterLast('/')
            val streaming = item.state == "streaming"
            return when (item.tool) {
                "Bash" -> {
                    // Its description, which the agent may leave out; then a name the computer made of the command; then the command itself.
                    val command = core(s("command")); val named = (if (Language.russian) item.titleRu ?: item.title else item.title).orEmpty()
                    val bare = s("description").isEmpty() && !streaming && named.isEmpty() && item.kind == "tool" && command.isNotEmpty()
                    val title = when {
                        s("description").isNotEmpty() -> s("description")
                        streaming -> tr("Writing a command", "Пишет команду")
                        named.isNotEmpty() -> named
                        bare -> command.substringBefore('\n').take(90)
                        else -> tr("Run a command", "Запуск команды")
                    }
                    // A question about a command shows all of it.
                    ToolInfo(Glyph.Terminal, title, if (item.kind != "tool") s("command") else command.takeIf { it.isNotEmpty() && !bare }, bare)
                }
                "Read" -> ToolInfo(Glyph.Doc, tr("Read ", "Чтение ") + file("file_path"), relative(s("file_path")))
                "Edit", "MultiEdit" -> {
                    val new = s("new_string").ifEmpty { input.all("edits").joinToString("\n") { it.str("new_string") } }
                    ToolInfo(Glyph.Pencil, tr(if (streaming) "Editing " else "Edit ", "Правка ") + file("file_path"), withLines(if (streaming) "" else relative(s("file_path")), new))
                }
                "Write" -> ToolInfo(Glyph.Compose, tr(if (streaming) "Writing " else "Write ", "Запись ") + file("file_path"), withLines(if (streaming) "" else relative(s("file_path")), s("content")))
                "Delete" -> ToolInfo(Glyph.Trash, tr("Delete ", "Удаление ") + file("file_path"), relative(s("file_path")))
                "ChangeFiles" -> ToolInfo(Glyph.Pencil, tr("Change files", "Изменить файлы"), s("detail"))
                "Network" -> ToolInfo(Glyph.Globe, tr("Connect to ", "Подключиться к ") + s("detail"))
                "MoreAccess" -> ToolInfo(Glyph.Unlock, tr("Get more access", "Расширить доступ"), s("detail").lines().filter { it.isNotEmpty() }.joinToString("\n") { l ->
                    if (l == "network") tr("the network", "сеть") else if (l.startsWith("read ")) tr("read ", "чтение: ") + l.drop(5) else if (l.startsWith("write ")) tr("write ", "запись: ") + l.drop(6) else l
                })
                "Confirm" -> ToolInfo(Glyph.Puzzle, tr("Use ", "Использовать ") + s("server"), s("detail"))
                "NotebookEdit" -> ToolInfo(Glyph.Book, tr("Edit notebook ", "Правка блокнота ") + file("notebook_path"))
                "Grep" -> ToolInfo(Glyph.Search, tr("Search for ", "Поиск: ") + s("pattern"), relative(s("path")))
                "Glob" -> ToolInfo(Glyph.Folder, tr("Find ", "Поиск файлов: ") + s("pattern"))
                "WebSearch", "web_search" -> ToolInfo(Glyph.Globe, tr("Search the web", "Поиск в интернете"), s("query"))
                "WebFetch" -> ToolInfo(Glyph.Globe, tr("Read ", "Чтение ") + ((try { URI(s("url")).host } catch (_: URISyntaxException) { null }) ?: tr("a web page", "веб-страницы")), s("url"))
                "Task", "Agent" -> ToolInfo(Glyph.People, s("description").ifEmpty { tr("Agent", "Агент") }, s("subagent_type"))
                "TodoWrite" -> ToolInfo(Glyph.Checklist, tr("Plan", "План"))
                "AskUserQuestion" -> ToolInfo(Glyph.Ask, tr("Question for you", "Вопрос вам"))
                "ExitPlanMode" -> ToolInfo(Glyph.Map, tr("Plan ready", "План готов"))
                else -> {
                    val name = item.tool?.let(ServerText::show) ?: tr("Tool", "Инструмент")
                    if (name.startsWith("mcp__")) ToolInfo(Glyph.Puzzle, name.split("__").drop(1).filter { it.isNotEmpty() }.joinToString(" · ")) else ToolInfo(Glyph.Wrench, name)
                }
            }
        }

        /** The command without what it always starts with: comments, `cd` to the project. The whole of it is a tap away. */
        fun core(command: String): String {
            var s = command
            while (true) {
                s = s.trimStart { it.isWhitespace() || it == ';' }
                val end = s.indexOfAny(charArrayOf('\n', ';', '&'))
                s = if (s.startsWith("#")) s.substringAfter('\n', "") else if (s.startsWith("cd ") && end > 0 && '(' !in s.take(end)) s.substring(end).trimStart('&') else return s.ifEmpty { command }
            }
        }

        /** "path · 180 lines", or the count alone while the text comes. */
        private fun withLines(path: String, text: String): String? {
            if (text.isEmpty()) return path.ifEmpty { null }
            val n = text.count { it == '\n' } + if (text.endsWith('\n')) 0 else 1
            val lines = tr(if (n == 1) "1 line" else "$n lines", many(n, "строка", "строки", "строк"))
            return if (path.isEmpty()) lines else "$path · $lines"
        }

        /** Paths inside the project read better without the long prefix. */
        fun relative(p: String): String {
            val parts = p.split('/').filter { it.isNotEmpty() }; val i = parts.indexOf("Dev")
            return if (i >= 0 && i + 2 < parts.size) parts.drop(i + 2).joinToString("/") else p.replace(home, "~")
        }
        private val home = Regex("^/(Users|home)/[^/]+")
    }
}

/** Line by line what a change took out (-1), put in (1) and left (0). Fine for the small pieces agents change. */
fun diff(old: String, new: String): List<Pair<Int, String>> {
    val a = old.split('\n'); val b = new.split('\n')
    if (a.size.toLong() * b.size > 250_000) return a.map { -1 to it } + b.map { 1 to it }
    val same = Array(a.size + 1) { IntArray(b.size + 1) }
    for (i in a.indices.reversed()) for (j in b.indices.reversed()) same[i][j] = if (a[i] == b[j]) same[i + 1][j + 1] + 1 else maxOf(same[i + 1][j], same[i][j + 1])
    val out = ArrayList<Pair<Int, String>>(); var i = 0; var j = 0
    while (i < a.size || j < b.size) {
        if (i < a.size && j < b.size && a[i] == b[j]) { out += 0 to a[i++]; j++ }
        else if (j == b.size || i < a.size && same[i + 1][j] >= same[i][j + 1]) out += -1 to a[i++]
        else out += 1 to b[j++]
    }
    return out
}
