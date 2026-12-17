import SwiftUI

/// Short answers Claude offers to its closing question, in a ```replies block at the end of the
/// answer (the backend's repliesPrompt asks for it; the user asked, Dec 18): the block is hidden,
/// its lines are buttons under the last answer, and a tap sends that line.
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

    var body: some View {
        FlowLayout(spacing: 8) {
            ForEach(replies, id: \.self) { reply in
                Button {
                    Haptics.send()
                    send(reply)
                } label: {
                    Text(reply)
                        .font(.ui(15, .medium))
                        .foregroundStyle(Theme.text)
                        .padding(.horizontal, 14)
                        .padding(.vertical, 9)
                        .background(Theme.raised, in: Capsule())
                        .overlay(Capsule().strokeBorder(Theme.accent.opacity(0.35)))
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("reply.\(reply)")
            }
        }
        .transition(.opacity)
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
