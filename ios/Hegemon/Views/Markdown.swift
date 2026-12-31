import SwiftUI
import UIKit
import UniformTypeIdentifiers

/// Markdown as Claude writes it: paragraphs, headings, lists, quotes, fenced code, tables, rules.
/// Tolerant of half-written input, since it renders while the text streams in (an open code
/// fence is code up to the end).
enum MD {
    indirect enum Block: Equatable {
        case paragraph(String)
        case heading(Int, String)
        case list([ListItem])
        /// Quoted markdown, parsed in full: Claude puts lists and code in quotes too.
        case quote([Block])
        case code(lang: String, code: String, open: Bool)
        case table([[String]])
        case rule
        /// A picture on a line of its own: `![alt](src)`.
        case image(alt: String, src: String)
    }

    struct ListItem: Equatable {
        var marker: String // "•" or "3." or "☐"/"☑"
        var text: String
        var indent: Int
    }

    /// `softBreaks`: a line break inside a paragraph is a space, as Markdown has it (files,
    /// which are often wrapped at 80 or 100 columns); two spaces or a backslash at the end of a
    /// line still break it. Answers keep their breaks: Claude puts them there on purpose.
    static func parse(_ text: String, softBreaks: Bool = false) -> [Block] {
        var blocks: [Block] = []
        let lines = text.components(separatedBy: "\n")
        var i = 0
        var para: [String] = []
        func flushPara() {
            guard !para.isEmpty else { return }
            if softBreaks {
                var out = ""
                for (n, l) in para.enumerated() {
                    if n > 0 {
                        let hard = out.hasSuffix("  ") || out.hasSuffix("\\")
                        if out.hasSuffix("\\") { out.removeLast() }
                        out = out.replacing(/\s+$/, with: "") + (hard ? "\n" : " ")
                    }
                    out += n > 0 ? String(l.drop { $0 == " " || $0 == "\t" }) : l // its end says how it breaks
                }
                blocks.append(.paragraph(out))
            } else {
                blocks.append(.paragraph(para.joined(separator: "\n")))
            }
            para = []
        }
        while i < lines.count {
            let line = lines[i]
            let trimmed = line.trimmingCharacters(in: .whitespaces)
            if let fence = Fence(trimmed) {
                flushPara()
                let indent = line.prefix { $0 == " " }.count // in a list: the code is as far in as its fence
                var code: [String] = []
                i += 1
                var closed = false
                while i < lines.count {
                    if fence.ends(lines[i].trimmingCharacters(in: .whitespaces)) { closed = true; break }
                    code.append(String(lines[i].dropFirst(min(indent, lines[i].prefix { $0 == " " }.count))))
                    i += 1
                }
                blocks.append(.code(lang: fence.lang, code: code.joined(separator: "\n"), open: !closed))
                i += 1
                continue
            }
            if trimmed.isEmpty { flushPara(); i += 1; continue }
            if let h = heading(trimmed) { flushPara(); blocks.append(h); i += 1; continue }
            if let img = imageLine(trimmed) { flushPara(); blocks.append(img); i += 1; continue }
            if trimmed == "---" || trimmed == "***" || trimmed == "___" { flushPara(); blocks.append(.rule); i += 1; continue }
            if trimmed.hasPrefix(">") {
                flushPara()
                var q: [String] = []
                while i < lines.count, lines[i].trimmingCharacters(in: .whitespaces).hasPrefix(">") {
                    q.append(String(lines[i].trimmingCharacters(in: .whitespaces).dropFirst()).trimmingCharacters(in: .whitespaces))
                    i += 1
                }
                blocks.append(.quote(parse(q.joined(separator: "\n"), softBreaks: softBreaks)))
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
                    } else if !lines[i].trimmingCharacters(in: .whitespaces).isEmpty, lines[i].hasPrefix("  "), !items.isEmpty,
                              Fence(lines[i].trimmingCharacters(in: .whitespaces)) == nil {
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

    /// The line a code block begins with, and which one ends it: the same marks, no fewer, and nothing after them. So a block of four
    /// may have one of three in it, and "```ls```" alone on a line is no block.
    struct Fence {
        let marks: String, lang: String
        init?(_ line: String) {
            guard let c = line.first, c == "`" || c == "~" else { return nil }
            marks = String(line.prefix { $0 == c })
            lang = line.dropFirst(marks.count).trimmingCharacters(in: .whitespaces)
            guard marks.count >= 3, c == "~" || !lang.contains("`") else { return nil }
        }
        func ends(_ line: String) -> Bool { line.hasPrefix(marks) && line.allSatisfy { $0 == marks.first } }
    }

    private static func heading(_ s: String) -> Block? {
        var level = 0
        for ch in s { if ch == "#" { level += 1 } else { break } }
        guard (1...6).contains(level), s.dropFirst(level).first == " " else { return nil }
        return .heading(level, String(s.dropFirst(level + 1)))
    }

    /// `![alt](src)`, `![alt](<src with spaces>)`, with an optional "title", alone on the line.
    private static func imageLine(_ s: String) -> Block? {
        guard s.hasPrefix("!["), s.hasSuffix(")"), let close = s.range(of: "](") else { return nil }
        let alt = String(s[s.index(s.startIndex, offsetBy: 2)..<close.lowerBound])
        var inner = String(s[close.upperBound..<s.index(before: s.endIndex)]).trimmingCharacters(in: .whitespaces)
        guard !alt.contains("]"), !inner.isEmpty else { return nil }
        if inner.hasPrefix("<"), let end = inner.firstIndex(of: ">") {
            inner = String(inner[inner.index(after: inner.startIndex)..<end])
        } else {
            inner = String(inner.prefix { !$0.isWhitespace })
            guard !inner.contains(")") else { return nil }
        }
        return inner.isEmpty ? nil : .image(alt: alt, src: inner)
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
        if r.hasSuffix("|"), !r.hasSuffix("\\|") { r.removeLast() }
        // "\|" is a stroke in a cell, not the end of it.
        return r.replacingOccurrences(of: "\\|", with: "\u{0}").components(separatedBy: "|")
            .map { $0.replacingOccurrences(of: "\u{0}", with: "|").trimmingCharacters(in: .whitespaces) }
    }

    /// In one line, without the marks: for a row in a list. Only the start of a long one: a row has a few lines.
    static func plain(_ s: String) -> String {
        let cut = s.count > 700
        var out = plain(parse(cut ? String(s.prefix(700)) + "…" : s))
        // Cut off in the middle, here or on the Mac: a mark may have lost its pair.
        if cut || s.hasSuffix("…") || s.hasPrefix("…") {
            for m in ["**", "`"] { out = out.replacingOccurrences(of: m, with: "") }
        }
        return out
    }

    private static func plain(_ blocks: [Block]) -> String {
        func line(_ s: String) -> String {
            String(inline(s.split(whereSeparator: \.isWhitespace).joined(separator: " ")).characters)
        }
        return blocks.enumerated().map { i, b in
            switch b {
            case .paragraph(let s): line(s)
            // On a line with what follows, a heading needs an end.
            case .heading(_, let s): line(s) + (i < blocks.count - 1 && line(s).last.map { $0.isLetter || $0.isNumber } == true ? ":" : "")
            case .list(let items): items.map { $0.marker + " " + line($0.text) }.joined(separator: " ")
            case .quote(let inner): plain(inner)
            case .code(_, let code, _): code.split(whereSeparator: \.isWhitespace).joined(separator: " ")
            case .table(let rows): rows.map { $0.map(line).filter { !$0.isEmpty }.joined(separator: " · ") }.joined(separator: "; ")
            case .image(let alt, let src): alt.isEmpty ? (src as NSString).lastPathComponent : alt
            case .rule: ""
            }
        }
        .filter { !$0.isEmpty }.joined(separator: " ")
    }

    /// Inline markdown (bold, italic, code, links) as an attributed string.
    static func inline(_ s: String, base: Font = Theme.prose, codeSize: CGFloat = 15) -> AttributedString {
        var a = (try? AttributedString(markdown: s, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace,
                                                                   failurePolicy: .returnPartiallyParsedIfPossible)))
            ?? AttributedString(s)
        for run in a.runs {
            if let intent = run.inlinePresentationIntent, intent.contains(.code) {
                a[run.range].font = .code(codeSize)
                a[run.range].foregroundColor = Theme.codeText
                a[run.range].backgroundColor = Theme.raised
            }
            if run.link != nil {
                a[run.range].foregroundColor = Theme.link
                a[run.range].underlineStyle = .single
            }
        }
        return a
    }
}

struct MarkdownView: View {
    let text: String
    var streaming = false
    /// Characters at the end still fading in (see ItemBox.fade).
    var fade: Double = 0
    /// Already parsed (a quote's contents); `text` is ignored then.
    var blocks: [MD.Block]? = nil
    /// Inside a quote: the same markdown, its text a little dimmer.
    var quoted = false
    /// Line breaks inside paragraphs are spaces (a Markdown file; see MD.parse).
    var softBreaks = false
    /// In a bubble: no wider than its text.
    var hugs = false

    /// Prose blocks in a row share one text view, so a selection can run across paragraphs and
    /// lists; code and tables sit between them as their own views.
    private enum Segment { case prose([MD.Block]), other(MD.Block) }
    /// While the text is written on, what's done of it stays done (Written.swift).
    @State private var written = Written()

    var body: some View {
        #if DEBUG
        let _ = Frames.note("prose")
        #endif
        let segs = Self.segments(blocks ?? written.parse(text, softBreaks: softBreaks))
        VStack(alignment: .leading, spacing: 12) {
            ForEach(Array(segs.enumerated()), id: \.offset) { i, seg in
                let last = i == segs.count - 1
                switch seg {
                case .prose(let blocks):
                    RichText(written.prose(i, blocks, fade: last ? fade : 0, base: quoted ? Prose.dimmed : Prose.text), hugs: hugs)
                case .other(let b):
                    other(b, last: last)
                }
            }
        }
        .frame(maxWidth: hugs ? nil : .infinity, alignment: .leading)
    }

    private static func segments(_ blocks: [MD.Block]) -> [Segment] {
        var out: [Segment] = []
        var run: [MD.Block] = []
        for b in blocks {
            switch b {
            case .code, .table, .quote, .image:
                if !run.isEmpty { out.append(.prose(run)); run = [] }
                out.append(.other(b))
            default:
                run.append(b)
            }
        }
        if !run.isEmpty { out.append(.prose(run)) }
        return out
    }

    @ViewBuilder
    private func other(_ b: MD.Block, last: Bool) -> some View {
        switch b {
        case .code("replies", _, _):
            EmptyView() // quick replies: buttons under the answer (QuickReplies)
        case .code(let lang, let code, let open):
            CodeBlock(lang: lang, code: code, streaming: open && streaming && last)
        case .table(let rows):
            TableBlock(rows: rows)
        case .quote(let inner):
            MarkdownView(text: "", streaming: streaming && last, fade: last ? fade : 0, blocks: inner, quoted: true, hugs: hugs)
                .padding(.leading, 14)
                .overlay(alignment: .leading) { Capsule().fill(Theme.violet.opacity(0.55)).frame(width: 3) }
        case .image(let alt, let src):
            AnswerPicture(alt: alt, src: src)
        default:
            EmptyView()
        }
    }
}

/// Markdown prose as one attributed string for UITextView.
enum Prose {
    static var body: UIFont { Fonts.ui(17) }
    static let text = UIColor(Theme.text)
    static let dimmed = text.withAlphaComponent(0.8)
    static let muted = UIColor(Theme.muted)
    static let amber = UIColor(Theme.accent)
    static let link = UIColor(Theme.link)

    /// What the text is put together from: a block, or one item of a list. Each brings the line break after it.
    enum Unit: Equatable {
        case block(MD.Block, first: Bool, last: Bool)
        case item(MD.ListItem, after: CGFloat, last: Bool)
    }

    static func units(_ blocks: [MD.Block]) -> [Unit] {
        var out: [Unit] = []
        for (i, b) in blocks.enumerated() {
            let last = i == blocks.count - 1
            guard case .list(let items) = b else { out.append(.block(b, first: i == 0, last: last)); continue }
            for (j, li) in items.enumerated() {
                let end = j == items.count - 1
                out.append(.item(li, after: end && !last ? 12 : 6, last: end && last))
            }
        }
        return out
    }

    static func build(_ blocks: [MD.Block]) -> NSAttributedString {
        let out = NSMutableAttributedString()
        for u in units(blocks) { out.append(build(u, base: text)) }
        return out
    }

    static func build(_ unit: Unit, base text: UIColor) -> NSAttributedString {
        let out = NSMutableAttributedString()
        switch unit {
        case .block(let b, let first, let last):
            switch b {
            case .paragraph(let s):
                out.append(inline(s, font: body, color: text, para: style(after: last ? 0 : 12)))
            case .heading(let level, let s):
                let size: CGFloat = level == 1 ? 23 : level == 2 ? 20 : 18
                out.append(inline(s, font: Fonts.ui(size, .semibold), color: text,
                                  para: style(before: first ? 0 : 6, after: last ? 0 : 8)))
            case .rule:
                out.append(NSAttributedString(string: "\u{2500}\u{2500}\u{2500}", attributes: [.foregroundColor: UIColor(Theme.faint), .font: body, .paragraphStyle: style(after: 12)]))
            default:
                break
            }
            if !last { out.append(NSAttributedString(string: "\n", attributes: [.font: body])) }
        case .item(let li, let after, let last):
            let indent = CGFloat(li.indent) * 22 * Fonts.grow
            let markerW = (li.marker.hasSuffix(".") ? 26 : 20) * Fonts.grow
            let p = style(after: after)
            p.headIndent = indent + markerW
            p.firstLineHeadIndent = indent
            p.tabStops = [NSTextTab(textAlignment: .left, location: indent + markerW)]
            let done = li.marker == "☑"
            let numbered = li.marker.hasSuffix(".")
            let bullet = li.marker == "•"
            let color = done ? UIColor(Theme.green) : amber
            if bullet {
                // A solid dot, larger than the font's bullet, lifted to the middle of the x-height.
                let dot = UIFont.systemFont(ofSize: 10 * Fonts.k, weight: .black)
                out.append(NSAttributedString(string: "\u{25CF}", attributes: [
                    .font: dot, .foregroundColor: color, .paragraphStyle: p,
                    .baselineOffset: (body.xHeight - dot.xHeight) / 2 + 0.5 * Fonts.k]))
                out.append(NSAttributedString(string: "\t", attributes: [.font: body, .paragraphStyle: p]))
            } else {
                // As a sign, not as the iPhone's grey emoji: after that one, with struck out words beside it, nothing of the text was drawn (hgm-kvhmrv).
                out.append(NSAttributedString(string: (done ? li.marker + "\u{FE0E}" : li.marker) + "\t", attributes: [
                    .font: numbered ? Fonts.ui(16, .semibold) : Fonts.ui(16),
                    .foregroundColor: color, .paragraphStyle: p]))
            }
            let from = out.length
            out.append(inline(li.text, font: body, color: done ? muted : text, para: p))
            if done { out.addAttribute(.strikethroughStyle, value: 1, range: NSRange(location: from, length: out.length - from)) }
            if !last { out.append(NSAttributedString(string: "\n", attributes: after == 6 ? [.paragraphStyle: p] : [.font: body])) }
        }
        return out
    }

    /// The newest characters fade in: the last one is nearly transparent, `over` characters back
    /// they are solid. Eased, so the edge reads as a soft glow rather than a gradient.
    static func applyFade(_ s: NSMutableAttributedString, over: Double) {
        let n = min(s.length, Int(over.rounded(.up)))
        guard n > 0 else { return }
        let start = s.length - n
        for i in 0..<n {
            let r = NSRange(location: start + i, length: 1)
            guard let c = s.attribute(.foregroundColor, at: r.location, effectiveRange: nil) as? UIColor else { continue }
            let t = Double(i + 1) / Double(n) // 1 at the newest character, near 0 at the oldest
            let eased = 1 - t * t * (3 - 2 * t)
            var a: CGFloat = 0
            c.getRed(nil, green: nil, blue: nil, alpha: &a)
            s.addAttribute(.foregroundColor, value: c.withAlphaComponent(a * CGFloat(0.08 + 0.92 * eased)), range: r)
        }
    }

    static func style(before: CGFloat = 0, after: CGFloat) -> NSMutableParagraphStyle {
        let p = NSMutableParagraphStyle()
        p.lineSpacing = 5
        p.paragraphSpacing = after
        p.paragraphSpacingBefore = before
        return p
    }

    /// Bold, italic, `code` and links, from Foundation's inline markdown.
    static func inline(_ s: String, font: UIFont, color: UIColor, para: NSParagraphStyle, codeSize: CGFloat? = nil) -> NSAttributedString {
        let a = (try? AttributedString(markdown: s, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace,
                                                                   failurePolicy: .returnPartiallyParsedIfPossible))) ?? AttributedString(s)
        let out = NSMutableAttributedString()
        for run in a.runs {
            let str = String(a[run.range].characters)
            var f = font
            let size = font.pointSize / Fonts.k // Fonts.* scale again
            var attrs: [NSAttributedString.Key: Any] = [.foregroundColor: color, .paragraphStyle: para]
            let intent = run.inlinePresentationIntent ?? []
            if intent.contains(.stronglyEmphasized) { f = Fonts.ui(size, .bold) }
            else if intent.contains(.emphasized) { f = Fonts.italic(size) }
            if intent.contains(.code) {
                f = Fonts.code(codeSize ?? size - 2.5)
                attrs[.foregroundColor] = UIColor(Theme.codeText)
                attrs[.backgroundColor] = UIColor(Theme.raised)
                attrs[.inlineCode] = true
            }
            if intent.contains(.strikethrough) { attrs[.strikethroughStyle] = 1 }
            if let url = run.link {
                attrs[.link] = url
                attrs[.foregroundColor] = link
                attrs[.underlineStyle] = NSUnderlineStyle.single.rawValue
            }
            attrs[.font] = f
            out.append(NSAttributedString(string: str, attributes: attrs))
        }
        for (r, url) in SiteLink.ranges(in: out.string) { // a local address, as agents write it
            var span = NSRange()
            if out.attribute(.link, at: r.location, effectiveRange: nil) != nil { continue }
            if out.attribute(.inlineCode, at: r.location, longestEffectiveRange: &span, in: NSRange(location: 0, length: out.length)) != nil, span != r { continue } // a command
            out.addAttributes([.link: url, .foregroundColor: link, .underlineStyle: NSUnderlineStyle.single.rawValue], range: r)
        }
        TaskKey.link(out, size: codeSize.map { $0 + 1 } ?? font.pointSize / Fonts.k)
        ProjectLink.link(out, size: font.pointSize / Fonts.k)
        return out
    }
}

/// Selectable rich text that sizes itself to the width it gets.
/// Copies two versions of the selection, as the Claude app does: plain text ("• " and "1. "
/// markers) for messengers, and HTML (bold, italic, code, links, headings, real lists) for
/// Notes and Mail. Each app takes the richest one it reads.
///
/// A tap on `inline code` copies all of it (as Telegram does with monospace): a long press picks
/// only a word of it, and a path breaks at every slash.
final class PlainCopyTextView: UITextView, UIGestureRecognizerDelegate {
    override init(frame: CGRect, textContainer: NSTextContainer?) {
        super.init(frame: frame, textContainer: textContainer)
        let tap = UITapGestureRecognizer(target: self, action: #selector(tapCode(_:)))
        tap.delegate = self
        addGestureRecognizer(tap)
    }
    required init?(coder: NSCoder) { fatalError() }

    /// The inline code span under a point, and its rects.
    private func codeSpan(at p: CGPoint) -> (NSRange, [CGRect])? {
        guard let text = attributedText, text.length > 0, let pos = closestPosition(to: p) else { return nil }
        let i = offset(from: beginningOfDocument, to: pos)
        for idx in [i, i - 1] where idx >= 0 && idx < text.length {
            var r = NSRange()
            guard text.attribute(.inlineCode, at: idx, longestEffectiveRange: &r,
                                 in: NSRange(location: 0, length: text.length)) != nil,
                  let a = position(from: beginningOfDocument, offset: r.location),
                  let b = position(from: a, offset: r.length), let tr = textRange(from: a, to: b) else { continue }
            var rects = selectionRects(for: tr).map(\.rect).filter { $0.width > 0 }
            // the text's own segments, tight to the glyphs (selection rects run to the edge
            // on a line the span crosses)
            if let tlm = textLayoutManager, let tcm = tlm.textContentManager,
               let s = tcm.location(tcm.documentRange.location, offsetBy: r.location),
               let e = tcm.location(s, offsetBy: r.length), let range = NSTextRange(location: s, end: e) {
                var tight: [CGRect] = []
                tlm.enumerateTextSegments(in: range, type: .standard, options: []) { _, f, _, _ in
                    if f.width > 0 { tight.append(f.offsetBy(dx: textContainerInset.left, dy: textContainerInset.top)) }
                    return true
                }
                if !tight.isEmpty { rects = tight }
            }
            if rects.contains(where: { $0.insetBy(dx: -4, dy: -4).contains(p) }) { return (r, rects) }
        }
        return nil
    }

    override func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
        guard g.delegate === self else { return super.gestureRecognizerShouldBegin(g) }
        return codeSpan(at: g.location(in: self)) != nil
    }

    func gestureRecognizer(_ g: UIGestureRecognizer, shouldRecognizeSimultaneouslyWith other: UIGestureRecognizer) -> Bool { true }

    @objc private func tapCode(_ g: UITapGestureRecognizer) {
        guard let (range, rects) = codeSpan(at: g.location(in: self)), let text = attributedText else { return }
        let code = Clipboard.clean(text.attributedSubstring(from: range)).string
        UIPasteboard.general.string = code
        Haptics.tap()
        Log.add("copied inline code, \(code.count) chars")
        for r in rects {
            let flash = UIView(frame: r.insetBy(dx: -2, dy: 0))
            flash.backgroundColor = UIColor(Theme.accent).withAlphaComponent(0.35)
            flash.layer.cornerRadius = 4
            flash.isUserInteractionEnabled = false
            addSubview(flash)
            UIView.animate(withDuration: 0.5, delay: 0.25, options: [.curveEaseOut]) { flash.alpha = 0 } completion: { _ in flash.removeFromSuperview() }
        }
        guard let first = rects.first else { return }
        let label = UILabel()
        label.text = tr("Copied", "Скопировано")
        label.font = Fonts.ui(12, .medium)
        label.textColor = UIColor(Theme.ground)
        label.backgroundColor = UIColor(Theme.accent)
        label.textAlignment = .center
        label.layer.cornerRadius = 9
        label.layer.masksToBounds = true
        label.sizeToFit()
        label.frame.size = CGSize(width: label.frame.width + 16, height: 18 * Fonts.k)
        label.center = CGPoint(x: min(max(first.midX, label.frame.width / 2), bounds.width - label.frame.width / 2),
                               y: first.minY - label.frame.height / 2 - 4)
        label.isUserInteractionEnabled = false
        addSubview(label)
        clipsToBounds = false
        UIView.animate(withDuration: 0.3, delay: 0.7, options: []) { label.alpha = 0 } completion: { _ in label.removeFromSuperview() }
    }

    /// The selection as the system takes it for Share, Look Up and Translate.
    override func text(in range: UITextRange) -> String? {
        guard selectedRange.length > 0, range == selectedTextRange, let full = attributedText,
              NSMaxRange(selectedRange) <= full.length else { return super.text(in: range) }
        return Clipboard.clean(full.attributedSubstring(from: selectedRange)).string
    }

    #if targetEnvironment(macCatalyst)
    /// A text selected in the chat keeps the focus, so that it can be copied; letters typed then are for the box.
    override func pressesBegan(_ presses: Set<UIPress>, with event: UIPressesEvent?) {
        let box = (delegate as? LinkHandler)?.replyBox
        guard let key = presses.first?.key, key.modifierFlags.isDisjoint(with: [.command, .control]), let box,
              let c = key.characters.unicodeScalars.first, key.characters.count == 1, !CharacterSet.controlCharacters.contains(c),
              !(0xF700...0xF8FF).contains(c.value) else { return super.pressesBegan(presses, with: event) } // the arrows and the like
        BoxFocus.back(box.components(separatedBy: "|").last, typed: key.characters)
    }
    #endif

    override func copy(_ sender: Any?) {
        guard selectedRange.length > 0, let full = attributedText else { return super.copy(sender) }
        let (plain, html) = Clipboard.render(full.attributedSubstring(from: selectedRange))
        UIPasteboard.general.setItems([[UTType.utf8PlainText.identifier: plain, UTType.html.identifier: html]])
    }
}

extension NSAttributedString.Key {
    /// Marks `inline code` in prose (a tap copies the whole span).
    static let inlineCode = NSAttributedString.Key("hegemon.inlineCode")
}

/// Turns Prose's attributed text back into plain text and HTML.
enum Clipboard {
    private enum Kind: Equatable { case para, bullet, number, heading(Int) }

    /// Task keys as they're written: no diamond, a plain hyphen.
    static func clean(_ marked: NSAttributedString) -> NSAttributedString {
        let s = NSMutableAttributedString(attributedString: marked)
        s.enumerateAttribute(.taskMark, in: NSRange(location: 0, length: s.length), options: .reverse) { v, r, _ in
            if let plain = v as? String { s.replaceCharacters(in: r, with: plain) }
        }
        return s
    }

    static func render(_ marked: NSAttributedString) -> (plain: String, html: String) {
        let s = clean(marked)
        let ns = s.string as NSString
        var plain: [String] = []
        var html = "<meta charset=\"utf-8\">"
        var list: String?
        func closeList() { if let l = list { html += "</\(l)>"; list = nil } }

        var loc = 0
        while loc <= ns.length {
            let nl = ns.range(of: "\n", options: [], range: NSRange(location: loc, length: ns.length - loc))
            let end = nl.location == NSNotFound ? ns.length : nl.location
            let line = ns.substring(with: NSRange(location: loc, length: end - loc))

            // List lines start with a short marker and a tab (see Prose.build).
            var kind = Kind.para
            var marker = ""
            var skip = 0
            if let tab = line.firstIndex(of: "\t"), line.distance(from: line.startIndex, to: tab) <= 4 {
                let m = line[..<tab].replacingOccurrences(of: "\u{FE0E}", with: "")
                if m == "\u{25CF}" { kind = .bullet; marker = "• " }
                else if m == "☐" || m == "☑" { kind = .bullet; marker = m + " " }
                else if m.hasSuffix("."), m.dropLast().allSatisfy(\.isNumber) { kind = .number; marker = m + " " }
                if kind != .para { skip = line[..<tab].utf16.count + 1 }
            }
            let body = NSRange(location: loc + skip, length: end - loc - skip)
            if kind == .para, body.length > 0, let f = s.attribute(.font, at: body.location, effectiveRange: nil) as? UIFont,
               f.fontName.contains("SemiBold"), f.pointSize > Prose.body.pointSize + 0.5 {
                kind = .heading(f.pointSize >= Fonts.ui(22).pointSize ? 2 : f.pointSize >= Fonts.ui(19.5).pointSize ? 3 : 4)
            }

            let text = ns.substring(with: body)
            plain.append((kind == .bullet || kind == .number ? marker : "") + text)

            if !text.trimmingCharacters(in: .whitespaces).isEmpty {
                let inner = inline(s, body, heading: { if case .heading = kind { return true }; return false }())
                switch kind {
                case .bullet, .number:
                    let tag = kind == .bullet ? "ul" : "ol"
                    if list != tag {
                        closeList()
                        // Keep the first number when the selection starts mid-list.
                        let first = kind == .number ? Int(marker.dropLast(2)) ?? 1 : 1
                        html += first > 1 ? "<ol start=\"\(first)\">" : "<\(tag)>"
                        list = tag
                    }
                    let box = marker.hasPrefix("☐") || marker.hasPrefix("☑") ? escape(marker) : ""
                    html += "<li>\(box)\(inner)</li>"
                case .heading(let level):
                    closeList(); html += "<h\(level)>\(inner)</h\(level)>"
                case .para:
                    closeList(); html += "<p>\(inner)</p>"
                }
            }
            if nl.location == NSNotFound { break }
            loc = end + 1
        }
        closeList()
        return (plain.joined(separator: "\n"), html)
    }

    private static func inline(_ s: NSAttributedString, _ range: NSRange, heading: Bool) -> String {
        var out = ""
        s.enumerateAttributes(in: range) { a, r, _ in
            var t = escape((s.string as NSString).substring(with: r))
            let name = (a[.font] as? UIFont)?.fontName ?? ""
            if name.contains("JetBrains") {
                t = "<code>\(t)</code>"
            } else {
                if name.contains("Italic") { t = "<i>\(t)</i>" }
                if !heading, name.hasSuffix("-Bold") { t = "<b>\(t)</b>" }
            }
            if a[.strikethroughStyle] != nil { t = "<s>\(t)</s>" }
            if let url = (a[.link] as? URL)?.absoluteString ?? (a[.link] as? String),
               !url.hasPrefix(TaskKey.scheme + ":"), !url.hasPrefix(ProjectLink.scheme + ":") {
                t = "<a href=\"\(escape(url))\">\(t)</a>"
            }
            out += t
        }
        return out
    }

    private static func escape(_ s: String) -> String {
        s.replacingOccurrences(of: "&", with: "&amp;").replacingOccurrences(of: "<", with: "&lt;")
            .replacingOccurrences(of: ">", with: "&gt;").replacingOccurrences(of: "\"", with: "&quot;")
    }
}

struct RichText: UIViewRepresentable {
    let text: ProseText
    /// A table's cell: as wide as its text when that's less than the width offered, where prose
    /// takes all of it.
    var hugs = false

    init(_ text: ProseText, hugs: Bool = false) { (self.text, self.hugs) = (text, hugs) }
    init(attributed: NSAttributedString, hugs: Bool = false) { self.init(ProseText(string: attributed), hugs: hugs) }

    func makeCoordinator() -> LinkHandler { LinkHandler() }

    func makeUIView(context: Context) -> UITextView {
        let v = PlainCopyTextView()
        v.delegate = context.coordinator
        v.textDragDelegate = context.coordinator
        v.isEditable = false
        v.isSelectable = true
        v.isScrollEnabled = false
        v.backgroundColor = .clear
        v.textContainerInset = .zero
        v.textContainer.lineFragmentPadding = 0
        if !hugs { v.textContainer.widthTracksTextView = false; v.textContainer.heightTracksTextView = false } // `laidOut` sets it
        v.tintColor = UIColor(Theme.accent)
        v.linkTextAttributes = [:] // as Prose sets them: a task's key looks other than a link
        v.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
        v.setContentHuggingPriority(.defaultLow, for: .horizontal)
        return v
    }

    func updateUIView(_ v: UITextView, context: Context) {
        #if DEBUG
        Frames.note("updated")
        #endif
        context.coordinator.openMacFile = context.environment.openMacFile
        context.coordinator.taskLinks = context.environment.taskLinks
        context.coordinator.discuss = context.environment.discuss
        context.coordinator.replyBox = context.environment.replyBox
        // Compared with what was given before, not with what the view says: it puts other fonts in for characters ours don't have.
        let old = context.coordinator.shown
        guard old?.string !== text.string else { return }
        context.coordinator.shown = text
        if let old, old.string.isEqual(to: text.string) { return }
        v.show(text, after: old)
        v.mark(context.environment.searchWords)
        context.coordinator.sizes = [:]
    }

    func sizeThatFits(_ proposal: ProposedViewSize, uiView v: UITextView, context: Context) -> CGSize? {
        // Asked for the same widths again on every pass of the layout: measured once each.
        let w = hugs ? min(max(proposal.width ?? 10_000, 1), 10_000) : proposal.width ?? UIScreen.main.bounds.width - 32
        if let s = context.coordinator.sizes[w] { return s }
        #if DEBUG
        Frames.note("measured")
        #endif
        // Prose is measured by its layout: UITextView's own measuring throws away the layout of the whole text each time.
        let s = !hugs ? v.laidOut(width: w) : v.sizeThatFits(CGSize(width: w, height: .greatestFiniteMagnitude))
        let size = CGSize(width: hugs ? min(ceil(s.width), w) : w, height: ceil(s.height))
        context.coordinator.sizes[w] = size
        return size
    }
}

struct CodeBlock: View {
    let lang: String
    let code: String
    var streaming = false
    var ready: CodeText.Ready?
    @State private var copied = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                Text(lang.isEmpty ? tr("code", "код") : lang)
                    .font(.ui(12, .medium))
                    .foregroundStyle(Theme.muted)
                Spacer()
                Button {
                    UIPasteboard.general.string = code
                    Haptics.tap()
                    withAnimation { copied = true }
                    Task { try? await Task.sleep(for: .seconds(1.5)); withAnimation { copied = false } }
                } label: {
                    Label(copied ? tr("Copied", "Скопировано") : tr("Copy", "Скопировать"), systemImage: copied ? "checkmark" : "doc.on.doc")
                        .font(.ui(12, .medium))
                        .foregroundStyle(copied ? Theme.green : Theme.muted)
                }
                .buttonStyle(.plain)
            }
            .padding(.horizontal, 12)
            .padding(.vertical, 8)
            Rectangle().fill(Theme.line).frame(height: 1)
            ScrollView(.horizontal, showsIndicators: false) {
                Group {
                    if let ready, !ready.parts.isEmpty { CodeParts(ready: ready) } else {
                        CodeText(code: code, lang: Syntax.lang(lang), cursor: streaming, ready: ready)
                    }
                }
                .padding(12)
                .fixedSize(horizontal: true, vertical: false)
            }
        }
        .background(Theme.codeBg, in: .rect(cornerRadius: 12, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).strokeBorder(Theme.line))
    }
}

/// Links in prose: web addresses open as usual; a path (no scheme, or file://) is a file on the
/// Mac, which comes over and opens in Quick Look; a task's key opens the task (TaskLinks.swift).
final class LinkHandler: NSObject, UITextViewDelegate, UITextDragDelegate {
    var openMacFile: ((String) -> Void)?
    var taskLinks: TaskLinks?
    var discuss: ((String?) -> Void)?
    var replyBox: String?
    var shown: ProseText?
    /// Sizes measured for the text shown, by the width offered (`RichText.sizeThatFits`).
    var sizes: [CGFloat: CGSize] = [:]

    func textView(_ textView: UITextView, primaryActionFor textItem: UITextItem, defaultAction: UIAction) -> UIAction? {
        guard case .link(let url) = textItem.content else { return defaultAction }
        if let key = TaskKey.of(url) { return UIAction { [taskLinks] _ in taskLinks?.tapped = key } }
        if let project = ProjectLink.of(url) { return UIAction { _ in ProjectLink.open(project) } }
        guard let open = openMacFile, LinkHandler.isMacFile(url) else { return defaultAction }
        return UIAction { _ in open(url.absoluteString) }
    }

    /// Held, a task's key or a project link can be copied; the system's menu is for web links (and would load a preview).
    func textView(_ textView: UITextView, menuConfigurationFor textItem: UITextItem, defaultMenu: UIMenu) -> UITextItem.MenuConfiguration? {
        guard case .link(let url) = textItem.content else { return UITextItem.MenuConfiguration(menu: defaultMenu) }
        if let key = TaskKey.of(url) {
            return UITextItem.MenuConfiguration(preview: nil, menu: UIMenu(children: [
                UIAction(title: tr("Open the task", "Открыть задачу"), image: UIImage(systemName: "checklist")) { [taskLinks] _ in taskLinks?.tapped = key },
                UIAction(title: tr("Copy \(key)", "Скопировать номер"), image: UIImage(systemName: "doc.on.doc")) { _ in UIPasteboard.general.string = key },
            ]))
        }
        if let project = ProjectLink.of(url) {
            return UITextItem.MenuConfiguration(preview: nil, menu: UIMenu(children: [
                UIAction(title: tr("Open the project", "Открыть проект"), image: UIImage(systemName: "folder")) { _ in ProjectLink.open(project) },
                UIAction(title: tr("Copy \(project)", "Скопировать имя"), image: UIImage(systemName: "doc.on.doc")) { _ in UIPasteboard.general.string = project },
            ]))
        }
        return UITextItem.MenuConfiguration(menu: defaultMenu)
    }

    /// Selected text: "Reply" (Quotes.swift) and "Discuss separately" (Topics.swift) right after Copy.
    func textView(_ textView: UITextView, editMenuForTextIn range: NSRange, suggestedActions: [UIMenuElement]) -> UIMenu? {
        guard range.length > 0, let part = textView.attributedText?.attributedSubstring(from: range) else { return nil }
        var own: [UIMenuElement] = []
        if let replyBox, let q = Quote(selected: part) { own.append(replyAction(replyBox, q, textView)) }
        if let discuss { own.append(UIAction(title: tr("Discuss separately", "Обсудить отдельно"), image: UIImage(systemName: "bubble.left.and.text.bubble.right")) { _ in discuss(Clipboard.clean(part).string) }) }
        guard !own.isEmpty else { return nil }
        var all = suggestedActions
        all.insert(contentsOf: own, at: min(1, all.count))
        return UIMenu(children: all)
    }

    /// Text with a task's key in it is dragged as it's copied.
    func textDraggableView(_ view: UIView & UITextDraggable, itemsForDrag request: UITextDragRequest) -> [UIDragItem] {
        guard let v = view as? UITextView, let full = v.attributedText else { return request.suggestedItems }
        let from = v.offset(from: v.beginningOfDocument, to: request.dragRange.start)
        let r = NSRange(location: from, length: v.offset(from: request.dragRange.start, to: request.dragRange.end))
        guard r.length > 0, NSMaxRange(r) <= full.length else { return request.suggestedItems }
        let marked = full.attributedSubstring(from: r), plain = Clipboard.clean(marked).string
        return plain == marked.string ? request.suggestedItems : [UIDragItem(itemProvider: NSItemProvider(object: plain as NSString))]
    }

    static func isMacFile(_ url: URL) -> Bool {
        guard let scheme = url.scheme?.lowercased() else { return true }
        return scheme == "file" || SiteLink.of(url.absoluteString) != nil // a site on the computer opens from there too
    }
}

extension EnvironmentValues {
    /// Opens a file on the Mac that an answer links, by the link's target; set by the answer's row.
    @Entry var openMacFile: ((String) -> Void)? = nil
    /// Loads a picture an answer shows, by its `src`; set by the answer's row.
    @Entry var loadPicture: ((String) async throws -> ShownPicture)? = nil
}

/// A picture in an answer: loaded from the Mac, as wide as the text (at most 360 tall), tap
/// to see it full screen. One from the internet waits for a tap and says where it's from: its address alone, asked for, can carry out
/// what an agent has read, past the computer's sandboxes (the audit, Dec 25).
struct AnswerPicture: View {
    let alt: String
    let src: String
    @Environment(\.loadPicture) private var load
    @State private var picture: ShownPicture?
    /// Its size, once it has been here: it keeps its place when it's let go of (`spare`).
    @State private var size: CGSize?
    @State private var failure: String?
    @State private var viewing = false
    @State private var page = 0
    /// Not read by the body, so scrolling past draws nothing anew.
    @State private var onScreen = true
    /// From the internet, and not tapped yet.
    @State private var web: Bool
    @Namespace private var ns

    init(alt: String, src: String) {
        (self.alt, self.src) = (alt, src)
        _web = State(initialValue: WebPicture(src).map { !$0.allowed } ?? false)
    }

    private static let corner = RoundedRectangle(cornerRadius: 14, style: .continuous)

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            if let size {
                Button {
                    guard picture != nil else { Task { await fetch() }; return }
                    Haptics.tap()
                    viewing = true
                } label: {
                    Group {
                        if let picture { Image(uiImage: picture.small).resizable() } else { Theme.surface }
                    }
                        .aspectRatio(size, contentMode: .fit)
                        .clipShape(Self.corner)
                        .overlay(Self.corner.strokeBorder(Theme.line))
                        .frame(maxWidth: size.width, maxHeight: ShownPicture.Place.tall, alignment: .leading)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
                .buttonStyle(.plain)
                .matchedTransitionSource(id: 0, in: ns) { $0.clipShape(Self.corner) }
                .fullScreenCover(isPresented: $viewing) {
                    if let picture {
                        ImageViewer(thumbs: [picture.small], page: $page) { _ in await picture.whole() }
                            .navigationTransition(.zoom(sourceID: 0, in: ns))
                    }
                }
                .onScrollVisibilityChange(threshold: 0.01) { seen in
                    onScreen = seen
                    if seen, picture == nil { Task { await fetch() } }
                }
                .onReceive(NotificationCenter.default.publisher(for: UIApplication.didReceiveMemoryWarningNotification)) { _ in spare() }
                .accessibilityIdentifier("answer.picture")
            } else {
                HStack(spacing: 10) {
                    if web, failure == nil {
                        Image(systemName: "arrow.down.circle").font(.ui(19)).foregroundStyle(Theme.accent)
                    } else if failure == nil {
                        ProgressView().tint(Theme.muted)
                    } else {
                        Image(systemName: "photo.badge.exclamationmark").font(.ui(17)).foregroundStyle(Theme.muted)
                    }
                    VStack(alignment: .leading, spacing: 2) {
                        Text(alt.isEmpty ? (src as NSString).lastPathComponent : alt)
                            .font(.ui(14, .medium)).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
                        if let failure {
                            Text(failure).font(.ui(12)).foregroundStyle(Theme.muted).lineLimit(2)
                        } else if web {
                            Text(tr("Picture from the internet. Tap to load", "Картинка из интернета. Нажмите, чтобы загрузить"))
                                .font(.ui(12)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                        }
                        if let host = WebPicture(src)?.host { // its end says whose it is
                            Text(host).font(.code(12)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.head)
                        }
                    }
                }
                .padding(.horizontal, 14)
                .padding(.vertical, 10)
                .frame(maxWidth: .infinity, minHeight: 64, alignment: .leading)
                .background(Theme.surface, in: Self.corner)
                .contentShape(Self.corner)
                .onTapGesture {
                    guard web || failure != nil else { return }
                    WebPicture(src)?.allow()
                    web = false
                    Task { await fetch() }
                }
                .accessibilityElement(children: .combine)
                .accessibilityAddTraits(web ? .isButton : [])
                .accessibilityIdentifier(web ? "answer.web" : "answer.loading")
            }
            if !alt.isEmpty, size != nil {
                Text(alt).font(.ui(13)).foregroundStyle(Theme.muted)
            }
        }
        .task(id: src) {
            web = WebPicture(src).map { !$0.allowed } ?? false
            if !web { await fetch() }
        }
    }

    /// The phone is short of memory: what isn't on the screen goes, and comes back when it's scrolled to.
    private func spare() {
        if !onScreen, !viewing { picture = nil }
    }

    private func fetch() async {
        guard let load else { failure = tr("Not available here", "Здесь недоступно"); return }
        failure = nil
        do {
            let p = try await load(src)
            (picture, size) = (p, p.size)
        } catch is CancellationError {
        } catch {
            if size == nil { failure = error.localizedDescription } // else its place stays, and it's asked for again when it's next seen
        }
    }
}
