import SwiftUI

/// What a tool call is about, for its one-line card.
struct ToolInfo {
    let icon: String
    let title: String
    let detail: String?
    /// The title is the command itself.
    private(set) var code = false

    init(_ item: Item) {
        let input = item.input ?? PartialJSON.object(item.inputRaw)
        let str = { (k: String) in input?[k]?.string ?? "" }
        let file = { (p: String) in (p as NSString).lastPathComponent }
        switch item.tool ?? "" {
        case "Bash":
            icon = "terminal"
            // Its description, which Claude may leave out; then a name the Mac made up from the
            // command; then the command itself.
            let d = str("description"), command = Self.core(str("command"))
            if !d.isEmpty {
                title = d
            } else if item.state == "streaming" {
                title = tr("Writing a command", "Пишет команду") // its name comes with its end
            } else if let t = Language.shared.russian ? item.titleRu ?? item.title : item.title, !t.isEmpty {
                title = t
            } else if item.kind == "tool", !command.isEmpty {
                title = String(command.prefix { $0 != "\n" }.prefix(90))
                code = true
            } else {
                title = tr("Run a command", "Запуск команды")
            }
            // A question about a command shows all of it.
            detail = item.kind != "tool" ? str("command") : command.isEmpty || code ? nil : command
        case "Read":
            icon = "doc.text"
            title = tr("Read ", "Чтение ") + file(str("file_path"))
            detail = Self.relative(str("file_path"))
        case "Edit", "MultiEdit":
            // The file's text isn't shown as it streams, only how many lines it has come to.
            icon = "pencil.line"
            let streaming = item.state == "streaming"
            title = tr(streaming ? "Editing " : "Edit ", "Правка ") + file(str("file_path"))
            let new = input?["new_string"]?.string ?? input?["edits"]?.array.compactMap { $0["new_string"]?.string }.joined(separator: "\n")
            detail = Self.withLines(streaming ? "" : Self.relative(str("file_path")), new)
        case "Write":
            icon = "square.and.pencil"
            let streaming = item.state == "streaming"
            title = tr(streaming ? "Writing " : "Write ", "Запись ") + file(str("file_path"))
            detail = Self.withLines(streaming ? "" : Self.relative(str("file_path")), input?["content"]?.string)
        case "Delete":
            icon = "trash"
            title = tr("Delete ", "Удаление ") + file(str("file_path"))
            detail = Self.relative(str("file_path"))
        // What Codex asks for (codex_items.go, cxAsked).
        case "ChangeFiles":
            icon = "pencil.line"
            title = tr("Change files", "Изменить файлы")
            detail = str("detail")
        case "Network":
            icon = "network"
            title = tr("Connect to ", "Подключиться к ") + str("detail")
            detail = nil
        case "MoreAccess":
            icon = "lock.open"
            title = tr("Get more access", "Расширить доступ")
            detail = str("detail").split(separator: "\n").map { l in
                l == "network" ? tr("the network", "сеть")
                    : l.hasPrefix("read ") ? tr("read ", "чтение: ") + l.dropFirst(5)
                    : l.hasPrefix("write ") ? tr("write ", "запись: ") + l.dropFirst(6) : String(l)
            }.joined(separator: "\n")
        case "Confirm":
            icon = "puzzlepiece.extension"
            title = tr("Use ", "Использовать ") + str("server")
            detail = str("detail")
        case "NotebookEdit":
            icon = "book"
            title = tr("Edit notebook ", "Правка блокнота ") + file(str("notebook_path"))
            detail = nil
        case "Grep":
            icon = "magnifyingglass"
            title = tr("Search for ", "Поиск: ") + str("pattern")
            detail = str("path").isEmpty ? nil : Self.relative(str("path"))
        case "Glob":
            icon = "folder.badge.questionmark"
            title = tr("Find ", "Поиск файлов: ") + str("pattern")
            detail = nil
        case "WebSearch", "web_search":
            icon = "globe"
            title = tr("Search the web", "Поиск в интернете")
            detail = str("query")
        case "WebFetch":
            icon = "globe"
            title = tr("Read ", "Чтение ") + (URL(string: str("url"))?.host() ?? tr("a web page", "веб-страницы"))
            detail = str("url")
        case "Task", "Agent":
            icon = "person.2"
            title = str("description").isEmpty ? tr("Agent", "Агент") : str("description")
            detail = str("subagent_type").isEmpty ? nil : str("subagent_type")
        case "TodoWrite":
            icon = "checklist"
            title = tr("Plan", "План")
            detail = nil
        case "AskUserQuestion":
            icon = "questionmark.bubble"
            title = tr("Question for you", "Вопрос вам")
            detail = nil
        case "ExitPlanMode":
            icon = "map"
            title = tr("Plan ready", "План готов")
            detail = nil
        default:
            let name = item.tool.map(ServerText.show) ?? tr("Tool", "Инструмент")
            icon = name.hasPrefix("mcp__") ? "puzzlepiece.extension" : "wrench.and.screwdriver"
            title = name.hasPrefix("mcp__") ? name.split(separator: "__").dropFirst().joined(separator: " · ") : name
            detail = nil
        }
    }

    /// The command without what it always starts with: comments, `cd` to the project. The whole of it is
    /// a tap away.
    static func core(_ command: String) -> String {
        var s = Substring(command)
        while true {
            s = s.drop { $0.isWhitespace || $0 == ";" }
            if s.hasPrefix("#") {
                s = s.drop { $0 != "\n" }
            } else if s.hasPrefix("cd "), let end = s.firstIndex(where: { "\n;&".contains($0) }), !s[..<end].contains("(") {
                s = s[end...].drop { $0 == "&" }
            } else {
                break
            }
        }
        return s.isEmpty ? command : String(s)
    }

    /// "path · 180 lines", or the count alone while the text streams in.
    static func withLines(_ path: String, _ text: String?) -> String? {
        guard let text, !text.isEmpty else { return path.isEmpty ? nil : path }
        var n = text.reduce(0) { $1 == "\n" ? $0 + 1 : $0 }
        if !text.hasSuffix("\n") { n += 1 }
        let lines = tr(n == 1 ? "1 line" : "\(n) lines", many(n, "строка", "строки", "строк"))
        return path.isEmpty ? lines : path + " · " + lines
    }

    /// Paths inside the project read better without the long prefix.
    static func relative(_ p: String) -> String {
        guard !p.isEmpty else { return p }
        let parts = p.split(separator: "/")
        if let i = parts.firstIndex(of: "Dev"), i + 2 < parts.count {
            return parts[(i + 2)...].joined(separator: "/")
        }
        return p.replacingOccurrences(of: "/Users/\(parts.count > 1 ? String(parts[1]) : "")", with: "~")
    }
}

/// Reading tool input while it still streams in: a JSON object cut off anywhere.
enum PartialJSON {
    static func object(_ raw: String?) -> JSONValue? {
        guard let raw, !raw.isEmpty else { return nil }
        if let d = raw.data(using: .utf8), let v = try? JSONDecoder().decode(JSONValue.self, from: d) { return v }
        // Close what is open: a string, then brackets.
        var stack: [Character] = []
        var inString = false, escaped = false
        for ch in raw {
            if inString {
                if escaped { escaped = false } else if ch == "\\" { escaped = true } else if ch == "\"" { inString = false }
                continue
            }
            switch ch {
            case "\"": inString = true
            case "{": stack.append("}")
            case "[": stack.append("]")
            case "}", "]": _ = stack.popLast()
            default: break
            }
        }
        var fixed = raw
        if escaped { fixed.removeLast() }
        if inString { fixed += "\"" }
        let t = fixed.trimmingCharacters(in: .whitespaces)
        if t.hasSuffix(",") || t.hasSuffix(":") { fixed = String(t.dropLast()) + (t.hasSuffix(":") ? ":null" : "") }
        fixed += String(stack.reversed())
        guard let d = fixed.data(using: .utf8) else { return nil }
        return try? JSONDecoder().decode(JSONValue.self, from: d)
    }
}

struct ToolCard: View {
    let box: ItemBox
    let chat: ChatModel
    @State private var open = false

    private var item: Item { box.item }

    var body: some View {
        let info = ToolInfo(item)
        VStack(alignment: .leading, spacing: 0) {
            Button {
                Haptics.tap()
                withAnimation(.spring(response: 0.35, dampingFraction: 0.86)) { open.toggle() }
            } label: {
                HStack(spacing: 11) {
                    ZStack {
                        RoundedRectangle(cornerRadius: 8, style: .continuous).fill(Theme.raised)
                        Image(systemName: info.icon)
                            .font(.ui(13, .semibold))
                            .foregroundStyle(tint)
                    }
                    .frame(width: 30, height: 30)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(info.title)
                            .font(info.code ? .code(13) : .ui(15, .medium))
                            .foregroundStyle(Theme.text)
                            .lineLimit(info.code ? 2 : nil)
                            .fixedSize(horizontal: false, vertical: true)
                        if let d = info.detail, !d.isEmpty {
                            Text(d)
                                .font(Theme.monoSmall)
                                .foregroundStyle(Theme.muted)
                                .lineLimit(1)
                                .truncationMode(.middle)
                        }
                    }
                    Spacer(minLength: 4)
                    status
                }
                .padding(.horizontal, 10)
                .padding(.vertical, 9)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)

            if let n = item.pictures, n > 0 {
                PictureStrip(item: item.id, count: n, chat: chat)
                    .padding(.horizontal, 10)
                    .padding(.bottom, 10)
            }

            if open || liveBody {
                details
                    .padding(.horizontal, 10)
                    .padding(.bottom, 10)
                    .transition(.opacity.combined(with: .move(edge: .top)))
            }
        }
        .background(Theme.surface, in: .rect(cornerRadius: 14, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 14, style: .continuous).strokeBorder(Theme.line))
    }

    /// Open by themselves: the plan, and an agent at work. A file being written is not: its card
    /// counts the lines instead (ToolInfo), and the text is a tap away.
    private var liveBody: Bool {
        item.tool == "TodoWrite"
            || ((item.tool == "Task" || item.tool == "Agent") && running)
    }

    /// Still at it: the call itself, or what it left running in the background.
    private var running: Bool { item.state == "running" || item.bg?.running == true }

    /// A background command that ended badly: failed, or exited with an error code.
    private var bgFailed: Bool {
        guard let bg = item.bg else { return false }
        return bg.status == "failed" || (bg.exitCode ?? 0) != 0
    }

    private var tint: Color {
        if bgFailed { return Theme.red }
        switch item.state {
        case "error", "denied": return Theme.red
        case "interrupted": return Theme.muted
        default: return Theme.accent
        }
    }

    @ViewBuilder private var status: some View {
        HStack(spacing: 7) {
            if let bg = item.bg { bgLabel(bg) }
            elapsed
            mark
        }
    }

    /// A timer while it runs in the background (as the list marks such chats); how it ended
    /// when that isn't plain success.
    @ViewBuilder private func bgLabel(_ bg: Background) -> some View {
        let text: String? = switch bg.status {
        case "running": nil
        case "killed", "stopped": tr("stopped", "остановлено")
        default: bgFailed ? (bg.exitCode.map { tr("exit \($0)", "код \($0)") } ?? tr("failed", "ошибка")) : nil
        }
        if bg.running || text != nil {
            Group {
                if let text {
                    Text(text).font(.ui(12, .medium))
                        .foregroundStyle(bgFailed ? Theme.red.opacity(0.9) : Theme.faint)
                        .lineLimit(1)
                        .fixedSize()
                } else {
                    Image(systemName: "timer").font(.ui(12, .semibold)).foregroundStyle(Theme.accent.opacity(0.85))
                        .accessibilityLabel(tr("In the background", "В фоне"))
                }
            }
            .padding(.horizontal, 7)
            .padding(.vertical, 2.5)
            .background(Theme.raised, in: .capsule)
            .accessibilityIdentifier("tool.bg")
        }
    }

    /// How long the tool ran (from the Mac), or has been running: counted live after a few seconds.
    @ViewBuilder private var elapsed: some View {
        if running, let ts = item.ts {
            TimelineView(.periodic(from: .now, by: 1)) { ctx in
                let ms = Int(ctx.date.timeIntervalSince(ts) * 1000)
                if ms >= 3000 { durationText(ms) }
            }
        } else if let ms = item.durationMs, ms >= 1000, item.state != "streaming" {
            durationText(ms)
        }
    }

    private func durationText(_ ms: Int) -> some View {
        Text(ms < 60_000 ? tr("\(ms / 1000)s", "\(ms / 1000) с") : formatDuration(ms))
            .font(.ui(12.5, .medium))
            .monospacedDigit()
            .foregroundStyle(Theme.faint)
            .lineLimit(1)
            .fixedSize()
            .contentTransition(.numericText())
    }

    @ViewBuilder private var mark: some View {
        if let bg = item.bg, !bg.running, item.state == "done" {
            switch bg.status {
            case "completed" where !bgFailed:
                Image(systemName: "checkmark").font(.ui(12, .bold)).foregroundStyle(Theme.green.opacity(0.85))
            case "completed", "failed":
                Image(systemName: "exclamationmark.triangle.fill").font(.ui(12)).foregroundStyle(Theme.red)
            default:
                Image(systemName: "stop.circle").font(.ui(12)).foregroundStyle(Theme.muted)
            }
        } else if running {
            Beacon(mode: .working, size: 7)
        } else {
            plainMark
        }
    }

    @ViewBuilder private var plainMark: some View {
        switch item.state {
        case "streaming", "running":
            Beacon(mode: .working, size: 7)
        case "done":
            Image(systemName: "checkmark").font(.ui(12, .bold)).foregroundStyle(Theme.green.opacity(0.85))
        case "error":
            Image(systemName: "exclamationmark.triangle.fill").font(.ui(12)).foregroundStyle(Theme.red)
        case "denied":
            Image(systemName: "hand.raised.fill").font(.ui(12)).foregroundStyle(Theme.red)
        default:
            Image(systemName: "stop.circle").font(.ui(12)).foregroundStyle(Theme.muted)
        }
    }

    @ViewBuilder private var details: some View {
        let input = item.input ?? PartialJSON.object(item.inputRaw)
        VStack(alignment: .leading, spacing: 8) {
            switch item.tool ?? "" {
            case "Bash":
                OutputBox(text: "$ " + (input?["command"]?.string ?? ""), color: Theme.codeText, limit: 12)
                if let r = item.result, !r.isEmpty {
                    // A background command's output: its end is what matters (the exit code).
                    OutputBox(text: r, color: resultColor, limit: 30, tail: item.bg != nil)
                } else if item.bg?.running == true {
                    LiveOutput(task: item.bg?.task ?? "", chat: chat, limit: 12)
                }
            case "Edit":
                DiffView(old: input?["old_string"]?.string ?? "", new: input?["new_string"]?.string ?? "",
                         lang: Syntax.lang(forPath: input?["file_path"]?.string ?? ""))
                if item.state == "error", let r = item.result { OutputBox(text: r, color: Theme.red, limit: 8) }
            case "MultiEdit":
                ForEach(Array((input?["edits"]?.array ?? []).enumerated()), id: \.offset) { _, e in
                    DiffView(old: e["old_string"]?.string ?? "", new: e["new_string"]?.string ?? "",
                             lang: Syntax.lang(forPath: input?["file_path"]?.string ?? ""))
                }
            case "Write":
                OutputBox(text: input?["content"]?.string ?? "", color: Theme.text.opacity(0.9), limit: 40,
                          streaming: item.state == "streaming",
                          lang: Syntax.lang(forPath: input?["file_path"]?.string ?? ""))
            case "TodoWrite":
                TodoList(todos: input?["todos"]?.array ?? [])
            case "Task", "Agent":
                AgentSteps(children: chat.children(of: item.toolId))
                if let bg = item.bg, bg.running, (bg.steps ?? 0) > 0 || (bg.tokens ?? 0) > 0 {
                    Text(agentProgress(bg)).font(.ui(13)).foregroundStyle(Theme.faint)
                }
                if !running, let r = item.result, !r.isEmpty {
                    MarkdownView(text: r).font(.ui(15))
                }
            case "Read", "Grep", "Glob", "WebFetch", "WebSearch", "web_search":
                if let r = item.result, !r.isEmpty { OutputBox(text: r, color: resultColor, limit: 24) }
            default:
                if let input, input != .object([:]) { OutputBox(text: input.pretty, color: Theme.muted, limit: 20) }
                if let r = item.result, !r.isEmpty { OutputBox(text: r, color: resultColor, limit: 24) }
            }
        }
    }

    private var resultColor: Color { item.state == "error" ? Theme.red : Theme.text.opacity(0.85) }

    /// "12 steps · 48k tokens"
    private func agentProgress(_ bg: Background) -> String {
        var parts: [String] = []
        if let n = bg.steps, n > 0 { parts.append(tr(n == 1 ? "1 step" : "\(n) steps", many(n, "шаг", "шага", "шагов"))) }
        if let t = bg.tokens, t > 0 { parts.append((t >= 1000 ? "\(t / 1000)k" : "\(t)") + tr(" tokens", " токенов")) }
        return parts.joined(separator: " · ")
    }
}

/// Monospaced output, cut to a few lines until asked for more.
struct OutputBox: View {
    let text: String
    var color: Color = Theme.text
    var limit = 20
    var streaming = false
    /// Cut from the start instead: the end is what matters (a background command's output).
    var tail = false
    /// Colors the text as code in this language (a file Claude writes).
    var lang: Syntax.Lang? = nil
    @State private var all = false

    var body: some View {
        let lines = text.split(separator: "\n", omittingEmptySubsequences: false)
        let cut = !all && lines.count > limit
        // While streaming, show the end: that's where the writing happens.
        let shown = cut ? (streaming || tail ? lines.suffix(limit) : lines.prefix(limit)) : lines[...]
        VStack(alignment: .leading, spacing: 6) {
            ScrollView(.horizontal, showsIndicators: false) {
                Group {
                    if lang != nil {
                        CodeText(code: shown.joined(separator: "\n"), lang: lang, font: Fonts.code(12),
                                 plain: UIColor(color), cursor: streaming)
                    } else {
                        Text(shown.joined(separator: "\n") + (streaming ? " ▍" : ""))
                            .font(Theme.monoSmall)
                            .foregroundStyle(color)
                            .lineSpacing(2.5)
                            .textSelection(.enabled)
                    }
                }
                .fixedSize(horizontal: true, vertical: false)
                .padding(10)
            }
            if cut && !streaming {
                Button(tr("Show all \(lines.count) lines", "Показать все строки: \(lines.count)")) { withAnimation(.snappy) { all = true } }
                    .font(.ui(13, .medium))
                    .foregroundStyle(Theme.accent)
                    .padding(.leading, 10)
                    .padding(.bottom, 8)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.codeBg, in: .rect(cornerRadius: 10, style: .continuous))
    }
}

struct DiffView: View {
    let old: String
    let new: String
    var lang: Syntax.Lang? = nil

    var body: some View {
        let rows = Self.diff(old.components(separatedBy: "\n"), new.components(separatedBy: "\n"))
        ScrollView(.horizontal, showsIndicators: false) {
            VStack(alignment: .leading, spacing: 0) {
                ForEach(Array(rows.prefix(80).enumerated()), id: \.offset) { _, r in
                    HStack(spacing: 8) {
                        Text(r.0 == 0 ? " " : r.0 > 0 ? "+" : "−")
                            .foregroundStyle(r.0 == 0 ? Theme.faint : r.0 > 0 ? Theme.green : Theme.red)
                        Text(r.1.isEmpty ? AttributedString(" ") : Syntax.highlight(r.1, lang))
                            .foregroundStyle(r.0 == 0 ? Theme.muted : Theme.text)
                            .opacity(r.0 == 0 && lang != nil ? 0.6 : 1)
                    }
                    .font(Theme.monoSmall)
                    .padding(.horizontal, 10)
                    .padding(.vertical, 1.5)
                    .frame(minWidth: 0, maxWidth: .infinity, alignment: .leading)
                    .background(r.0 == 0 ? Color.clear : (r.0 > 0 ? Theme.green : Theme.red).opacity(0.13))
                }
            }
            .fixedSize(horizontal: true, vertical: false)
            .padding(.vertical, 8)
        }
        .background(Theme.codeBg, in: .rect(cornerRadius: 10, style: .continuous))
    }

    /// Line diff (LCS); fine for the small hunks Edit sends.
    static func diff(_ a: [String], _ b: [String]) -> [(Int, String)] {
        let n = a.count, m = b.count
        guard n * m < 250_000 else { return a.map { (-1, $0) } + b.map { (1, $0) } }
        var dp = Array(repeating: Array(repeating: 0, count: m + 1), count: n + 1)
        for i in stride(from: n - 1, through: 0, by: -1) {
            for j in stride(from: m - 1, through: 0, by: -1) {
                dp[i][j] = a[i] == b[j] ? dp[i + 1][j + 1] + 1 : max(dp[i + 1][j], dp[i][j + 1])
            }
        }
        var out: [(Int, String)] = []
        var i = 0, j = 0
        while i < n && j < m {
            if a[i] == b[j] { out.append((0, a[i])); i += 1; j += 1 }
            else if dp[i + 1][j] >= dp[i][j + 1] { out.append((-1, a[i])); i += 1 }
            else { out.append((1, b[j])); j += 1 }
        }
        while i < n { out.append((-1, a[i])); i += 1 }
        while j < m { out.append((1, b[j])); j += 1 }
        return out
    }
}

struct TodoList: View {
    let todos: [JSONValue]

    var body: some View {
        VStack(alignment: .leading, spacing: 7) {
            ForEach(Array(todos.enumerated()), id: \.offset) { _, t in
                let st = t["status"]?.string ?? "pending"
                HStack(alignment: .firstTextBaseline, spacing: 9) {
                    Image(systemName: st == "completed" ? "checkmark.circle.fill" : st == "in_progress" ? "circle.dotted.circle" : "circle")
                        .font(.ui(14))
                        .foregroundStyle(st == "completed" ? Theme.green : st == "in_progress" ? Theme.accent : Theme.faint)
                    Text(st == "in_progress" ? (t["activeForm"]?.string ?? t["content"]?.string ?? "") : (t["content"]?.string ?? ""))
                        .font(.system(size: 15, weight: st == "in_progress" ? .medium : .regular))
                        .foregroundStyle(st == "completed" ? Theme.muted : Theme.text)
                        .strikethrough(st == "completed", color: Theme.muted)
                }
            }
        }
        .padding(.leading, 4)
    }
}

/// A subagent's tool calls, compact, newest last.
struct AgentSteps: View {
    /// Of those this app can't show, one line for several in a row.
    private let children: [ItemBox]

    init(children: [ItemBox]) {
        self.children = children.indices.filter { !children[$0].item.isUnknown || $0 == 0 || !children[$0 - 1].item.isUnknown }.map { children[$0] }
    }

    var body: some View {
        if !children.isEmpty {
            VStack(alignment: .leading, spacing: 5) {
                if children.count > 6 {
                    Text(tr("\(children.count - 6) earlier steps", "Шагов раньше: \(children.count - 6)")).font(.ui(12)).foregroundStyle(Theme.faint)
                }
                ForEach(children.suffix(6)) { c in
                    let info = ToolInfo(c.item)
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        Image(systemName: c.item.isUnknown ? UnknownRow.icon : info.icon).font(.ui(11)).foregroundStyle(Theme.muted).frame(width: 16)
                        Text(c.item.isUnknown ? UnknownRow.words(1) : info.title).font(.ui(13)).foregroundStyle(Theme.text.opacity(0.85))
                            .fixedSize(horizontal: false, vertical: true)
                        Spacer()
                        if c.item.state == "running" { Beacon(mode: .working, size: 5) }
                    }
                }
            }
            .padding(10)
            .background(Theme.codeBg, in: .rect(cornerRadius: 10, style: .continuous))
        }
    }
}

/// Pictures in a tool's result (a screenshot, a picture it read): thumbnails from the Mac, tap
/// for full screen.
struct PictureStrip: View {
    let item: String
    let count: Int
    let chat: ChatModel
    @State private var images: [Int: UIImage] = [:]
    @State private var viewing = false
    @State private var page = 0
    @Namespace private var ns

    private static let corner = RoundedRectangle(cornerRadius: 10, style: .continuous)

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 6) {
                ForEach(0..<count, id: \.self) { n in
                    if let img = images[n] {
                        Button {
                            Haptics.tap()
                            page = n
                            viewing = true
                        } label: {
                            Image(uiImage: img).resizable().scaledToFill()
                                .frame(width: thumbWidth(img), height: 120)
                                .clipShape(Self.corner)
                                .overlay(Self.corner.strokeBorder(Theme.line))
                        }
                        .buttonStyle(.plain)
                        .matchedTransitionSource(id: n, in: ns) { $0.clipShape(Self.corner) }
                        .accessibilityIdentifier("tool.picture")
                    } else {
                        Self.corner.fill(Theme.raised)
                            .frame(width: 120, height: 120)
                            .overlay(ProgressView().tint(Theme.muted))
                    }
                }
            }
        }
        .task(id: item) {
            for n in 0..<count where images[n] == nil {
                if let img = await chat.fullImage(item: item, n: n) { images[n] = img }
            }
        }
        .fullScreenCover(isPresented: $viewing) {
            let shown = (0..<count).compactMap { images[$0] }
            ImageViewer(thumbs: shown, page: $page) { n in shown.indices.contains(n) ? shown[n] : nil }
                .navigationTransition(.zoom(sourceID: page, in: ns))
        }
    }

    /// As wide as the picture's shape at 120 tall, within reason.
    private func thumbWidth(_ img: UIImage) -> CGFloat {
        guard img.size.height > 0 else { return 120 }
        return min(max(120 * img.size.width / img.size.height, 60), 280)
    }
}
