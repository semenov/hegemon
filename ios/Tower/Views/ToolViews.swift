import SwiftUI

/// What a tool call is about, for its one-line card.
struct ToolInfo {
    let icon: String
    let title: String
    let detail: String?

    init(_ item: Item) {
        let input = item.input ?? PartialJSON.object(item.inputRaw)
        let str = { (k: String) in input?[k]?.string ?? "" }
        let file = { (p: String) in (p as NSString).lastPathComponent }
        switch item.tool ?? "" {
        case "Bash":
            icon = "terminal"
            let d = str("description")
            title = d.isEmpty ? "Run a command" : d
            detail = str("command").isEmpty ? nil : str("command")
        case "Read":
            icon = "doc.text"
            title = "Read " + file(str("file_path"))
            detail = Self.relative(str("file_path"))
        case "Edit", "MultiEdit":
            icon = "pencil.line"
            title = "Edit " + file(str("file_path"))
            detail = Self.relative(str("file_path"))
        case "Write":
            icon = "square.and.pencil"
            title = "Write " + file(str("file_path"))
            detail = Self.relative(str("file_path"))
        case "NotebookEdit":
            icon = "book"
            title = "Edit notebook " + file(str("notebook_path"))
            detail = nil
        case "Grep":
            icon = "magnifyingglass"
            title = "Search for " + str("pattern")
            detail = str("path").isEmpty ? nil : Self.relative(str("path"))
        case "Glob":
            icon = "folder.badge.questionmark"
            title = "Find " + str("pattern")
            detail = nil
        case "WebSearch", "web_search":
            icon = "globe"
            title = "Search the web"
            detail = str("query")
        case "WebFetch":
            icon = "globe"
            title = "Read " + (URL(string: str("url"))?.host() ?? "a web page")
            detail = str("url")
        case "Task", "Agent":
            icon = "person.2"
            title = str("description").isEmpty ? "Agent" : str("description")
            detail = str("subagent_type").isEmpty ? nil : str("subagent_type")
        case "TodoWrite":
            icon = "checklist"
            title = "Plan"
            detail = nil
        case "AskUserQuestion":
            icon = "questionmark.bubble"
            title = "Question for you"
            detail = nil
        case "ExitPlanMode":
            icon = "map"
            title = "Plan ready"
            detail = nil
        default:
            let name = item.tool ?? "Tool"
            icon = name.hasPrefix("mcp__") ? "puzzlepiece.extension" : "wrench.and.screwdriver"
            title = name.hasPrefix("mcp__") ? name.split(separator: "__").dropFirst().joined(separator: " · ") : name
            detail = nil
        }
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
                            .font(.system(size: 13, weight: .semibold))
                            .foregroundStyle(tint)
                    }
                    .frame(width: 30, height: 30)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(info.title)
                            .font(.system(size: 15, weight: .medium))
                            .foregroundStyle(Theme.text)
                            .lineLimit(1)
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

    /// While a file is being written its content streams into the card, open or not.
    private var liveBody: Bool {
        item.state == "streaming" && (item.tool == "Write" || item.tool == "Edit") && (item.inputRaw?.count ?? 0) > 40
            || item.tool == "TodoWrite"
            || ((item.tool == "Task" || item.tool == "Agent") && item.state == "running")
    }

    private var tint: Color {
        switch item.state {
        case "error", "denied": Theme.red
        case "interrupted": Theme.muted
        default: Theme.amber
        }
    }

    @ViewBuilder private var status: some View {
        switch item.state {
        case "streaming", "running":
            Beacon(mode: .working, size: 7)
        case "done":
            Image(systemName: "checkmark").font(.system(size: 12, weight: .bold)).foregroundStyle(Theme.green.opacity(0.85))
        case "error":
            Image(systemName: "exclamationmark.triangle.fill").font(.system(size: 12)).foregroundStyle(Theme.red)
        case "denied":
            Image(systemName: "hand.raised.fill").font(.system(size: 12)).foregroundStyle(Theme.red)
        default:
            Image(systemName: "stop.circle").font(.system(size: 12)).foregroundStyle(Theme.muted)
        }
    }

    @ViewBuilder private var details: some View {
        let input = item.input ?? PartialJSON.object(item.inputRaw)
        VStack(alignment: .leading, spacing: 8) {
            switch item.tool ?? "" {
            case "Bash":
                OutputBox(text: "$ " + (input?["command"]?.string ?? ""), color: Color(hex: 0xF7CF86), limit: 12)
                if let r = item.result, !r.isEmpty { OutputBox(text: r, color: resultColor, limit: 30) }
            case "Edit":
                DiffView(old: input?["old_string"]?.string ?? "", new: input?["new_string"]?.string ?? "")
                if item.state == "error", let r = item.result { OutputBox(text: r, color: Theme.red, limit: 8) }
            case "MultiEdit":
                ForEach(Array((input?["edits"]?.array ?? []).enumerated()), id: \.offset) { _, e in
                    DiffView(old: e["old_string"]?.string ?? "", new: e["new_string"]?.string ?? "")
                }
            case "Write":
                OutputBox(text: input?["content"]?.string ?? "", color: Theme.text.opacity(0.9), limit: 40,
                          streaming: item.state == "streaming")
            case "TodoWrite":
                TodoList(todos: input?["todos"]?.array ?? [])
            case "Task", "Agent":
                AgentSteps(children: chat.children(of: item.toolId))
                if item.state != "running", let r = item.result, !r.isEmpty {
                    MarkdownView(text: r).font(.system(size: 15))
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
}

/// Monospaced output, cut to a few lines until asked for more.
struct OutputBox: View {
    let text: String
    var color: Color = Theme.text
    var limit = 20
    var streaming = false
    @State private var all = false

    var body: some View {
        let lines = text.split(separator: "\n", omittingEmptySubsequences: false)
        let cut = !all && lines.count > limit
        // While streaming, show the end: that's where the writing happens.
        let shown = cut ? (streaming ? lines.suffix(limit) : lines.prefix(limit)) : lines[...]
        VStack(alignment: .leading, spacing: 6) {
            ScrollView(.horizontal, showsIndicators: false) {
                Text(shown.joined(separator: "\n") + (streaming ? " ▍" : ""))
                    .font(Theme.monoSmall)
                    .foregroundStyle(color)
                    .lineSpacing(2.5)
                    .textSelection(.enabled)
                    .fixedSize(horizontal: true, vertical: false)
                    .padding(10)
            }
            if cut && !streaming {
                Button("Show all \(lines.count) lines") { withAnimation(.snappy) { all = true } }
                    .font(.system(size: 13, weight: .medium))
                    .foregroundStyle(Theme.amber)
                    .padding(.leading, 10)
                    .padding(.bottom, 8)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Color(hex: 0x0A0F19), in: .rect(cornerRadius: 10, style: .continuous))
    }
}

struct DiffView: View {
    let old: String
    let new: String

    var body: some View {
        let rows = Self.diff(old.components(separatedBy: "\n"), new.components(separatedBy: "\n"))
        ScrollView(.horizontal, showsIndicators: false) {
            VStack(alignment: .leading, spacing: 0) {
                ForEach(Array(rows.prefix(80).enumerated()), id: \.offset) { _, r in
                    HStack(spacing: 8) {
                        Text(r.0 == 0 ? " " : r.0 > 0 ? "+" : "−")
                            .foregroundStyle(r.0 == 0 ? Theme.faint : r.0 > 0 ? Theme.green : Theme.red)
                        Text(r.1.isEmpty ? " " : r.1)
                            .foregroundStyle(r.0 == 0 ? Theme.muted : Theme.text)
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
        .background(Color(hex: 0x0A0F19), in: .rect(cornerRadius: 10, style: .continuous))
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
                        .font(.system(size: 14))
                        .foregroundStyle(st == "completed" ? Theme.green : st == "in_progress" ? Theme.amber : Theme.faint)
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
    let children: [ItemBox]

    var body: some View {
        if !children.isEmpty {
            VStack(alignment: .leading, spacing: 5) {
                if children.count > 6 {
                    Text("\(children.count - 6) earlier steps").font(.system(size: 12)).foregroundStyle(Theme.faint)
                }
                ForEach(children.suffix(6)) { c in
                    let info = ToolInfo(c.item)
                    HStack(spacing: 8) {
                        Image(systemName: info.icon).font(.system(size: 11)).foregroundStyle(Theme.muted).frame(width: 16)
                        Text(info.title).font(.system(size: 13)).foregroundStyle(Theme.text.opacity(0.85)).lineLimit(1)
                        Spacer()
                        if c.item.state == "running" { Beacon(mode: .working, size: 5) }
                    }
                }
            }
            .padding(10)
            .background(Color(hex: 0x0A0F19), in: .rect(cornerRadius: 10, style: .continuous))
        }
    }
}
