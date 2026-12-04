import SwiftUI
import UIKit

/// Markdown as Claude writes it: paragraphs, headings, lists, quotes, fenced code, tables, rules.
/// Tolerant of half-written input, since it renders while the text streams in (an open code
/// fence is code up to the end).
enum MD {
    enum Block: Equatable {
        case paragraph(String)
        case heading(Int, String)
        case list([ListItem])
        case quote(String)
        case code(lang: String, code: String, open: Bool)
        case table([[String]])
        case rule
    }

    struct ListItem: Equatable {
        var marker: String // "•" or "3." or "☐"/"☑"
        var text: String
        var indent: Int
    }

    static func parse(_ text: String) -> [Block] {
        var blocks: [Block] = []
        let lines = text.components(separatedBy: "\n")
        var i = 0
        var para: [String] = []
        func flushPara() {
            if !para.isEmpty { blocks.append(.paragraph(para.joined(separator: "\n"))); para = [] }
        }
        while i < lines.count {
            let line = lines[i]
            let trimmed = line.trimmingCharacters(in: .whitespaces)
            if trimmed.hasPrefix("```") || trimmed.hasPrefix("~~~") {
                flushPara()
                let fence = String(trimmed.prefix(3))
                let lang = String(trimmed.dropFirst(3)).trimmingCharacters(in: .whitespaces)
                var code: [String] = []
                i += 1
                var closed = false
                while i < lines.count {
                    if lines[i].trimmingCharacters(in: .whitespaces).hasPrefix(fence) { closed = true; break }
                    code.append(lines[i])
                    i += 1
                }
                blocks.append(.code(lang: lang, code: code.joined(separator: "\n"), open: !closed))
                i += 1
                continue
            }
            if trimmed.isEmpty { flushPara(); i += 1; continue }
            if let h = heading(trimmed) { flushPara(); blocks.append(h); i += 1; continue }
            if trimmed == "---" || trimmed == "***" || trimmed == "___" { flushPara(); blocks.append(.rule); i += 1; continue }
            if trimmed.hasPrefix(">") {
                flushPara()
                var q: [String] = []
                while i < lines.count, lines[i].trimmingCharacters(in: .whitespaces).hasPrefix(">") {
                    q.append(String(lines[i].trimmingCharacters(in: .whitespaces).dropFirst()).trimmingCharacters(in: .whitespaces))
                    i += 1
                }
                blocks.append(.quote(q.joined(separator: "\n")))
                continue
            }
            if trimmed.hasPrefix("|"), i + 1 < lines.count, isTableRule(lines[i + 1]) {
                flushPara()
                var rows = [cells(trimmed)]
                i += 2
                while i < lines.count, lines[i].trimmingCharacters(in: .whitespaces).hasPrefix("|") {
                    rows.append(cells(lines[i].trimmingCharacters(in: .whitespaces)))
                    i += 1
                }
                blocks.append(.table(rows))
                continue
            }
            if listItem(line) != nil {
                flushPara()
                var items: [ListItem] = []
                while i < lines.count {
                    if let li = listItem(lines[i]) {
                        items.append(li)
                    } else if !lines[i].trimmingCharacters(in: .whitespaces).isEmpty, lines[i].hasPrefix("  "), !items.isEmpty {
                        items[items.count - 1].text += " " + lines[i].trimmingCharacters(in: .whitespaces)
                    } else {
                        break
                    }
                    i += 1
                }
                blocks.append(.list(items))
                continue
            }
            para.append(line)
            i += 1
        }
        flushPara()
        return blocks
    }

    private static func heading(_ s: String) -> Block? {
        var level = 0
        for ch in s { if ch == "#" { level += 1 } else { break } }
        guard (1...6).contains(level), s.dropFirst(level).first == " " else { return nil }
        return .heading(level, String(s.dropFirst(level + 1)))
    }

    private static func listItem(_ line: String) -> ListItem? {
        let indent = line.prefix { $0 == " " }.count / 2
        let s = line.trimmingCharacters(in: .whitespaces)
        for b in ["- ", "* ", "+ "] where s.hasPrefix(b) {
            var text = String(s.dropFirst(2))
            var marker = "•"
            if text.hasPrefix("[ ] ") { marker = "☐"; text = String(text.dropFirst(4)) }
            else if text.lowercased().hasPrefix("[x] ") { marker = "☑"; text = String(text.dropFirst(4)) }
            return ListItem(marker: marker, text: text, indent: indent)
        }
        let digits = s.prefix { $0.isNumber }
        if !digits.isEmpty, digits.count <= 3 {
            let rest = s.dropFirst(digits.count)
            if rest.hasPrefix(". ") || rest.hasPrefix(") ") {
                return ListItem(marker: digits + ".", text: String(rest.dropFirst(2)), indent: indent)
            }
        }
        return nil
    }

    private static func isTableRule(_ line: String) -> Bool {
        let t = line.trimmingCharacters(in: .whitespaces)
        return t.hasPrefix("|") && t.contains("-") && t.allSatisfy { "|-: ".contains($0) }
    }

    private static func cells(_ row: String) -> [String] {
        var r = row
        if r.hasPrefix("|") { r.removeFirst() }
        if r.hasSuffix("|") { r.removeLast() }
        return r.components(separatedBy: "|").map { $0.trimmingCharacters(in: .whitespaces) }
    }

    /// Inline markdown (bold, italic, code, links) as an attributed string.
    static func inline(_ s: String, base: Font = Theme.prose) -> AttributedString {
        var a = (try? AttributedString(markdown: s, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace,
                                                                   failurePolicy: .returnPartiallyParsedIfPossible)))
            ?? AttributedString(s)
        for run in a.runs {
            if let intent = run.inlinePresentationIntent, intent.contains(.code) {
                a[run.range].font = .system(size: 15, design: .monospaced)
                a[run.range].foregroundColor = Color(hex: 0xF7CF86)
                a[run.range].backgroundColor = Theme.raised
            }
            if run.link != nil {
                a[run.range].foregroundColor = Theme.amber
                a[run.range].underlineStyle = .single
            }
        }
        return a
    }
}

struct MarkdownView: View {
    let text: String
    var streaming = false

    var body: some View {
        let blocks = MD.parse(text)
        VStack(alignment: .leading, spacing: 12) {
            ForEach(Array(blocks.enumerated()), id: \.offset) { i, b in
                block(b, last: i == blocks.count - 1)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    @ViewBuilder
    private func block(_ b: MD.Block, last: Bool) -> some View {
        switch b {
        case .paragraph(let s):
            Text(MD.inline(s) + (streaming && last ? caret : AttributedString()))
                .font(Theme.prose)
                .lineSpacing(4.5)
                .foregroundStyle(Theme.text)
                .textSelection(.enabled)
        case .heading(let level, let s):
            Text(MD.inline(s))
                .font(.system(size: level == 1 ? 23 : level == 2 ? 20 : 18, weight: .semibold))
                .foregroundStyle(Theme.text)
                .padding(.top, 6)
        case .list(let items):
            VStack(alignment: .leading, spacing: 7) {
                ForEach(Array(items.enumerated()), id: \.offset) { _, li in
                    HStack(alignment: .firstTextBaseline, spacing: 9) {
                        Text(li.marker)
                            .font(li.marker.hasSuffix(".") ? .system(size: 16, weight: .medium).monospacedDigit() : .system(size: 16))
                            .foregroundStyle(li.marker == "☑" ? Theme.green : Theme.amber.opacity(0.9))
                            .frame(minWidth: 16, alignment: .trailing)
                        Text(MD.inline(li.text))
                            .font(Theme.prose)
                            .lineSpacing(4)
                            .foregroundStyle(li.marker == "☑" ? Theme.muted : Theme.text)
                            .strikethrough(li.marker == "☑", color: Theme.muted)
                            .textSelection(.enabled)
                    }
                    .padding(.leading, CGFloat(li.indent) * 18)
                }
            }
        case .quote(let s):
            Text(MD.inline(s))
                .font(Theme.prose.italic())
                .foregroundStyle(Theme.muted)
                .padding(.leading, 14)
                .overlay(alignment: .leading) { Capsule().fill(Theme.amber.opacity(0.5)).frame(width: 3) }
        case .code(let lang, let code, let open):
            CodeBlock(lang: lang, code: code, streaming: open && streaming)
        case .table(let rows):
            TableBlock(rows: rows)
        case .rule:
            Rectangle().fill(Theme.line).frame(height: 1).padding(.vertical, 4)
        }
    }

    private var caret: AttributedString {
        var c = AttributedString(" ▍")
        c.foregroundColor = Theme.amber
        return c
    }
}

struct CodeBlock: View {
    let lang: String
    let code: String
    var streaming = false
    @State private var copied = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                Text(lang.isEmpty ? "code" : lang)
                    .font(.system(size: 12, weight: .medium))
                    .foregroundStyle(Theme.muted)
                Spacer()
                Button {
                    UIPasteboard.general.string = code
                    Haptics.tap()
                    withAnimation { copied = true }
                    Task { try? await Task.sleep(for: .seconds(1.5)); withAnimation { copied = false } }
                } label: {
                    Label(copied ? "Copied" : "Copy", systemImage: copied ? "checkmark" : "doc.on.doc")
                        .font(.system(size: 12, weight: .medium))
                        .foregroundStyle(copied ? Theme.green : Theme.muted)
                }
                .buttonStyle(.plain)
            }
            .padding(.horizontal, 12)
            .padding(.vertical, 8)
            Rectangle().fill(Theme.line).frame(height: 1)
            ScrollView(.horizontal, showsIndicators: false) {
                Text(code + (streaming ? " ▍" : ""))
                    .font(Theme.mono)
                    .foregroundStyle(Theme.text.opacity(0.92))
                    .lineSpacing(3)
                    .textSelection(.enabled)
                    .padding(12)
                    .fixedSize(horizontal: true, vertical: false)
            }
        }
        .background(Color(hex: 0x0A0F19), in: .rect(cornerRadius: 12, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).strokeBorder(Theme.line))
    }
}

struct TableBlock: View {
    let rows: [[String]]

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            Grid(alignment: .leading, horizontalSpacing: 16, verticalSpacing: 8) {
                ForEach(Array(rows.enumerated()), id: \.offset) { r, row in
                    GridRow {
                        ForEach(Array(row.enumerated()), id: \.offset) { _, cell in
                            Text(MD.inline(cell))
                                .font(.system(size: 15, weight: r == 0 ? .semibold : .regular))
                                .foregroundStyle(r == 0 ? Theme.text : Theme.text.opacity(0.88))
                                .frame(maxWidth: 260, alignment: .leading)
                        }
                    }
                    if r == 0 { Rectangle().fill(Theme.line).frame(height: 1).gridCellUnsizedAxes(.horizontal) }
                }
            }
            .padding(12)
        }
        .background(Theme.surface, in: .rect(cornerRadius: 12, style: .continuous))
    }
}
