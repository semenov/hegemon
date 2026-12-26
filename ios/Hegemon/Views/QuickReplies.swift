import SwiftUI

/// Short answers Claude offers to its closing question, a list at the end of the answer whose
/// items start with an arrow, "- → Yes, restart it" (the backend's repliesPrompt asks for it; the
/// user asked, Dec 18): the list is hidden, its items are bright buttons under the question, and a
/// tap sends that one. Until Dec 22 it was a ```replies block, ugly in other clients.
struct QuickReplies: View {
    let replies: [String]
    /// You've answered this in the task it was about: they're seen, but can't be sent (hgm-jw4c25).
    var settled = false
    let send: (String) -> Void

    /// The answer without the replies at its end, and the replies; `found` once they've begun. A
    /// list or a block still being written counts too, one with text after it doesn't. The same as
    /// the backend's splitReplies.
    static func split(_ text: String) -> (text: String, replies: [String], found: Bool) {
        splitArrows(text) ?? splitBlock(text)
    }

    /// Takes off a closing list whose every item starts with an arrow.
    private static func splitArrows(_ text: String) -> (text: String, replies: [String], found: Bool)? {
        let marks = CharacterSet(charactersIn: "-*•")
        func trimEnd(_ s: Substring) -> Substring {
            var s = s
            while let c = s.last, c == " " || c.isNewline { s.removeLast() }
            return s
        }
        var out: [String] = []
        var found = false
        var rest = trimEnd(text[...])
        while !rest.isEmpty {
            let start = rest.lastIndex(of: "\n").map { rest.index(after: $0) } ?? rest.startIndex
            let line = rest[start...].trimmingCharacters(in: .whitespaces)
            guard let c = line.unicodeScalars.first, marks.contains(c) else { break }
            let item = String(line.drop { "-*•".contains($0) }).trimmingCharacters(in: .whitespaces)
            if item.hasPrefix("→") {
                found = true
                let r = item.dropFirst().trimmingCharacters(in: .whitespaces)
                if !r.isEmpty { out.insert(r, at: 0) }
            } else if !item.isEmpty || found {
                break // an item without an arrow (a bare "-" at the end is one being written)
            }
            rest = trimEnd(rest[..<start])
        }
        // Inside a code block it's an example.
        guard found, ("\n" + rest).components(separatedBy: "\n```").count % 2 == 1 else { return nil }
        return (String(rest), out, true)
    }

    /// Takes off a trailing ```replies block, the format until Dec 22.
    private static func splitBlock(_ text: String) -> (text: String, replies: [String], found: Bool) {
        guard let r = text.range(of: "```replies", options: .backwards),
              r.lowerBound == text.startIndex || text[text.index(before: r.lowerBound)] == "\n" else { return (text, [], false) }
        var rest = text[r.upperBound...]
        if let end = rest.range(of: "```") {
            guard rest[end.upperBound...].trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else { return (text, [], false) }
            rest = rest[..<end.lowerBound]
        }
        let lines = rest.split(separator: "\n").map {
            $0.trimmingCharacters(in: .whitespaces).trimmingCharacters(in: CharacterSet(charactersIn: "-*• "))
        }.filter { !$0.isEmpty }
        return (String(text[..<r.lowerBound]).trimmingCharacters(in: .whitespacesAndNewlines), lines, true)
    }

    /// While an answer streams, a bullet with nothing after it yet isn't shown: it may be the first
    /// reply's, which would blink before its arrow comes.
    static func withoutBareBullet(_ text: String) -> String {
        for end in ["\n-", "\n- "] where text.hasSuffix(end) { return String(text.dropLast(end.count)) }
        return text
    }

    /// The answer's last paragraph, when it's plain prose (the question or request the replies
    /// answer),
    /// and what comes before it.
    static func question(_ body: String) -> (rest: String, question: String)? {
        let t = body.trimmingCharacters(in: .whitespacesAndNewlines)
        let cut = t.range(of: "\n\n", options: .backwards)
        let q = String(cut.map { t[$0.upperBound...] } ?? t[...]).trimmingCharacters(in: .whitespacesAndNewlines)
        // Claude is told to end with the question, or a request to do something and say when
        // it's done (which has no "?"), right before the replies.
        guard !q.isEmpty, MD.parse(q).count == 1, case .paragraph = MD.parse(q)[0] else { return nil }
        return (cut.map { String(t[..<$0.lowerBound]) } ?? "", q)
    }

    var body: some View {
        VStack(alignment: .trailing, spacing: 8) {
            ForEach(replies, id: \.self) { reply in
                Button {
                    Haptics.send()
                    send(reply)
                } label: {
                    ReplyLabel(text: reply, settled: settled)
                }
                .buttonStyle(.plain)
                .allowsHitTesting(!settled) // not .disabled, which would dim them once more
                .accessibilityRemoveTraits(settled ? .isButton : [])
                .accessibilityIdentifier("reply.\(reply)")
            }
            if settled {
                Label(tr("Answered in the task", "Отвечено в задаче"), systemImage: "checkmark")
                    .font(.ui(13.5)).foregroundStyle(Theme.muted)
                    .accessibilityIdentifier("reply.settled")
            }
        }
        .frame(maxWidth: .infinity, alignment: .trailing)
        .animation(.easeOut(duration: 0.25), value: settled)
        .transition(.opacity)
    }
}

/// A reply's button, under the answer or over the field.
struct ReplyLabel: View {
    let text: String
    var settled = false
    /// As wide as it may be.
    var fills = false

    var body: some View {
        Text(text)
            .font(.ui(15, .semibold))
            .foregroundStyle(settled ? Theme.muted : Theme.ground)
            .multilineTextAlignment(.leading)
            .fixedSize(horizontal: false, vertical: true)
            .padding(.horizontal, 16)
            .padding(.vertical, 10)
            .frame(maxWidth: fills ? .infinity : nil)
            .background(settled ? AnyShapeStyle(Theme.surface) : AnyShapeStyle(Theme.aurora), in: .rect(cornerRadius: 18, style: .continuous))
            .shadow(color: settled || fills ? .clear : Theme.violet.opacity(0.35), radius: 10, y: 3)
            .contentShape(.rect(cornerRadius: 18, style: .continuous))
    }
}

/// The answer's closing question, set apart: larger, with the gradient bar beside it (the user
/// picked it from three drafts, Dec 18), and its replies under it while they can be sent.
struct QuestionBlock: View {
    let question: String
    let replies: [String]
    var settled = false
    let send: (String) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            Group {
                if TaskKey.ranges(in: question).isEmpty, !question.contains("](") {
                    Text(MD.inline(question, codeSize: 15)).font(.ui(17, .medium)).foregroundStyle(Theme.text).textSelection(.enabled)
                } else { // as SelectableText; a link to a file on the Mac opens only from a text view
                    RichText(attributed: Prose.inline(question, font: Fonts.ui(17, .medium), color: Prose.text, para: NSParagraphStyle(), codeSize: 15), hugs: true)
                }
            }
                .fixedSize(horizontal: false, vertical: true)
                .padding(.leading, 14)
                .overlay(alignment: .leading) { Capsule().fill(Theme.aurora).frame(width: 3) }
            if !replies.isEmpty {
                QuickReplies(replies: replies, settled: settled, send: send)
            }
        }
        .padding(.top, 4)
    }
}

/// Lays views out in rows, wrapping to the next row when one doesn't fit.
struct FlowLayout: Layout {
    var spacing: CGFloat = 8

    private func rows(_ width: CGFloat, _ subviews: Subviews) -> [[(Int, CGSize)]] {
        var rows: [[(Int, CGSize)]] = [[]]
        var x: CGFloat = 0
        for (i, s) in subviews.enumerated() {
            let size = s.sizeThatFits(ProposedViewSize(width: width, height: nil))
            if x > 0, x + size.width > width {
                rows.append([])
                x = 0
            }
            rows[rows.count - 1].append((i, size))
            x += size.width + spacing
        }
        return rows
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let width = proposal.width ?? .infinity
        let rs = rows(width, subviews)
        let h = rs.map { $0.map(\.1.height).max() ?? 0 }.reduce(0, +) + spacing * CGFloat(max(rs.count - 1, 0))
        let w = rs.map { r in r.map(\.1.width).reduce(0, +) + spacing * CGFloat(max(r.count - 1, 0)) }.max() ?? 0
        return CGSize(width: proposal.width ?? w, height: h)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var y = bounds.minY
        for r in rows(bounds.width, subviews) {
            var x = bounds.minX
            let h = r.map(\.1.height).max() ?? 0
            for (i, size) in r {
                subviews[i].place(at: CGPoint(x: x, y: y), proposal: ProposedViewSize(size))
                x += size.width + spacing
            }
            y += h + spacing
        }
    }
}
