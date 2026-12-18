import SwiftUI

/// Short answers Claude offers to its closing question, in a ```replies block at the end of the
/// answer (the backend's repliesPrompt asks for it; the user asked, Dec 18): the block is hidden,
/// its lines are bright buttons under the question, and a tap sends that line.
struct QuickReplies: View {
    let replies: [String]
    let send: (String) -> Void

    /// The answer without a trailing ```replies block, and the block's lines. An unclosed block at
    /// the end (still streaming) counts too; one with text after it doesn't.
    static func split(_ text: String) -> (text: String, replies: [String]) {
        guard let r = text.range(of: "```replies", options: .backwards),
              r.lowerBound == text.startIndex || text[text.index(before: r.lowerBound)] == "\n" else { return (text, []) }
        var rest = text[r.upperBound...]
        if let end = rest.range(of: "```") {
            guard rest[end.upperBound...].trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else { return (text, []) }
            rest = rest[..<end.lowerBound]
        }
        let lines = rest.split(separator: "\n").map {
            $0.trimmingCharacters(in: .whitespaces).trimmingCharacters(in: CharacterSet(charactersIn: "-*• "))
        }.filter { !$0.isEmpty }
        return (String(text[..<r.lowerBound]).trimmingCharacters(in: .whitespacesAndNewlines), lines)
    }

    /// The answer's last paragraph, when it's plain prose (the question the replies answer),
    /// and what comes before it.
    static func question(_ body: String) -> (rest: String, question: String)? {
        let t = body.trimmingCharacters(in: .whitespacesAndNewlines)
        let cut = t.range(of: "\n\n", options: .backwards)
        let q = String(cut.map { t[$0.upperBound...] } ?? t[...]).trimmingCharacters(in: .whitespacesAndNewlines)
        guard !q.isEmpty, MD.parse(q).count == 1, case .paragraph = MD.parse(q)[0] else { return nil }
        return (cut.map { String(t[..<$0.lowerBound]) } ?? "", q)
    }

    var body: some View {
        FlowLayout(spacing: 8, trailing: true) {
            ForEach(replies, id: \.self) { reply in
                Button {
                    Haptics.send()
                    send(reply)
                } label: {
                    Text(reply)
                        .font(.ui(15, .semibold))
                        .foregroundStyle(Theme.ground)
                        .multilineTextAlignment(.leading)
                        .fixedSize(horizontal: false, vertical: true)
                        .padding(.horizontal, 16)
                        .padding(.vertical, 10)
                        .background(Theme.aurora, in: .rect(cornerRadius: 18, style: .continuous))
                        .shadow(color: Theme.violet.opacity(0.35), radius: 10, y: 3)
                        .contentShape(.rect(cornerRadius: 18, style: .continuous))
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("reply.\(reply)")
            }
        }
        .transition(.opacity)
    }
}

/// The answer's closing question, set apart: larger, with the gradient bar beside it (the user
/// picked it from three drafts, Dec 18), and its replies under it while they can be sent.
struct QuestionBlock: View {
    let question: String
    let replies: [String]
    let send: (String) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            Text(MD.inline(question, codeSize: 15))
                .font(.ui(17, .medium))
                .foregroundStyle(Theme.text)
                .fixedSize(horizontal: false, vertical: true)
                .textSelection(.enabled)
                .padding(.leading, 14)
                .overlay(alignment: .leading) { Capsule().fill(Theme.aurora).frame(width: 3) }
            if !replies.isEmpty {
                QuickReplies(replies: replies, send: send)
            }
        }
        .padding(.top, 4)
    }
}

/// Lays views out in rows, wrapping to the next row when one doesn't fit.
struct FlowLayout: Layout {
    var spacing: CGFloat = 8
    /// Rows pressed to the right edge (quick replies, the user asked: like your own messages).
    var trailing = false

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
            let rw = r.map(\.1.width).reduce(0, +) + spacing * CGFloat(max(r.count - 1, 0))
            var x = trailing ? bounds.maxX - rw : bounds.minX
            let h = r.map(\.1.height).max() ?? 0
            for (i, size) in r {
                subviews[i].place(at: CGPoint(x: x, y: y), proposal: ProposedViewSize(size))
                x += size.width + spacing
            }
            y += h + spacing
        }
    }
}
