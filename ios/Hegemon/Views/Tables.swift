import SwiftUI

/// A Markdown table in an answer. Cells wrap instead of being cut; inline code is drawn at the
/// cell's size.
struct TableBlock: View {
    let rows: [[String]]

    /// Up to four columns the table fits the answer's width when its words allow; a wider one
    /// becomes a card per row (the user picked the two together, Dec 11).
    var body: some View {
        if TableBlock.columns(rows) <= 4 {
            ViewThatFits(in: .horizontal) {
                FitTable(rows: rows)
                CardTable(rows: rows)
            }
        } else {
            CardTable(rows: rows)
        }
    }

    static func cell(_ s: String, head: Bool) -> some View {
        Text(MD.inline(s, codeSize: 13))
            .font(.ui(head ? 13 : 14, head ? .semibold : .regular))
            .foregroundStyle(head ? Theme.muted : Theme.text.opacity(0.92))
            .fixedSize(horizontal: false, vertical: true)
    }

    static func longestWord(_ s: String, head: Bool) -> CGFloat {
        let plain = String(MD.inline(s, codeSize: 13).characters)
        let font = head ? Fonts.ui(13, .semibold) : Fonts.ui(14)
        let code = Fonts.code(13)
        return plain.split(whereSeparator: { $0 == " " || $0 == "\n" }).map { w in
            max((String(w) as NSString).size(withAttributes: [.font: font]).width,
                (String(w) as NSString).size(withAttributes: [.font: code]).width)
        }.max().map { ceil($0) + 2 } ?? 0
    }

    static func columns(_ rows: [[String]]) -> Int { rows.map(\.count).max() ?? 0 }
    static func padded(_ rows: [[String]]) -> [[String]] {
        let n = columns(rows)
        return rows.map { $0 + Array(repeating: "", count: max(0, n - $0.count)) }
    }
}

/// The table fits the answer's width; columns get what they need, the widest share the rest,
/// and their cells wrap.
private struct FitTable: View {
    let rows: [[String]]

    var body: some View {
        let rows = TableBlock.padded(rows)
        let n = TableBlock.columns(rows)
        return ColumnsLayout(columns: n, spacing: 14) {
            ForEach(Array(rows.enumerated()), id: \.offset) { r, row in
                ForEach(Array(row.enumerated()), id: \.offset) { _, cell in
                    TableBlock.cell(cell, head: r == 0)
                        .frame(maxWidth: .infinity, alignment: .topLeading)
                        .layoutValue(key: MinWidth.self, value: TableBlock.longestWord(cell, head: r == 0))
                }
            }
            ForEach(0..<max(rows.count - 1, 0), id: \.self) { _ in
                Rectangle().fill(Theme.line).frame(height: 1).layoutValue(key: IsRule.self, value: true)
            }
        }
        .padding(12)
        .background(Theme.surface, in: .rect(cornerRadius: 12, style: .continuous))
    }
}

/// The widest word in a cell: its column is never narrower (words aren't broken).
struct MinWidth: LayoutValueKey { static let defaultValue: CGFloat = 0 }

/// A line between rows, placed by ColumnsLayout after the cells.
struct IsRule: LayoutValueKey { static let defaultValue = false }

/// Lays cells out row by row in `columns` columns. Each column wants its widest cell; when they
/// don't all fit, columns narrower than a fair share keep their width and the rest split what's
/// left equally (and wrap).
struct ColumnsLayout: Layout {
    let columns: Int
    var spacing: CGFloat = 14
    var rowSpacing: CGFloat = 9

    struct Cache { var widths: [CGFloat] = []; var heights: [CGFloat] = []; var width: CGFloat = -1; var narrowest: CGFloat = 0 }
    func makeCache(subviews: Subviews) -> Cache { Cache() }

    private func solve(_ width: CGFloat, _ all: Subviews, _ cache: inout Cache) {
        if cache.width == width { return }
        let subviews = all.filter { !$0[IsRule.self] }
        let n = max(columns, 1)
        var ideal = Array(repeating: CGFloat(0), count: n)
        var least = Array(repeating: CGFloat(0), count: n)
        for (i, s) in subviews.enumerated() {
            ideal[i % n] = max(ideal[i % n], ceil(s.sizeThatFits(.unspecified).width))
            least[i % n] = max(least[i % n], s[MinWidth.self])
        }
        for c in 0..<n { least[c] = min(least[c], ideal[c]) }
        var avail = width - spacing * CGFloat(n - 1)
        var widths = Array(repeating: CGFloat(0), count: n)
        var open = Set(0..<n)
        while !open.isEmpty {
            let fair = avail / CGFloat(open.count)
            // a column that fits in a fair share takes what it needs; one whose longest word is
            // wider than that takes the word; the rest share what's left
            let fixed = open.compactMap { c -> (Int, CGFloat)? in
                ideal[c] <= fair ? (c, ideal[c]) : least[c] >= fair ? (c, least[c]) : nil
            }
            if fixed.isEmpty {
                for c in open { widths[c] = floor(fair) }
                break
            }
            for (c, w) in fixed { widths[c] = w; avail -= w; open.remove(c) }
        }
        let rowsCount = (subviews.count + n - 1) / n
        var heights = Array(repeating: CGFloat(0), count: rowsCount)
        for (i, s) in subviews.enumerated() {
            let h = s.sizeThatFits(ProposedViewSize(width: widths[i % n], height: nil)).height
            heights[i / n] = max(heights[i / n], ceil(h))
        }
        cache = Cache(widths: widths, heights: heights, width: width,
                      narrowest: least.reduce(0, +) + spacing * CGFloat(n - 1))
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout Cache) -> CGSize {
        // with no width given (ViewThatFits asking, a sideways scroll view) the table is as
        // narrow as its words allow
        if proposal.width == nil { solve(10_000, subviews, &cache) }
        let width = proposal.width ?? cache.narrowest
        solve(width, subviews, &cache)
        let used = cache.widths.reduce(0, +) + spacing * CGFloat(max(columns - 1, 0))
        let h = cache.heights.reduce(0, +) + (rowSpacing * 2) * CGFloat(max(cache.heights.count - 1, 0))
        return CGSize(width: max(width, used), height: h)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews all: Subviews, cache: inout Cache) {
        solve(bounds.width, all, &cache)
        let subviews = all.filter { !$0[IsRule.self] }
        let rules = all.filter { $0[IsRule.self] }
        let n = max(columns, 1)
        var y = bounds.minY
        for r in 0..<cache.heights.count {
            var x = bounds.minX
            for c in 0..<n {
                let i = r * n + c
                guard i < subviews.count else { break }
                subviews[i].place(at: CGPoint(x: x, y: y), anchor: .topLeading,
                                  proposal: ProposedViewSize(width: cache.widths[c], height: cache.heights[r]))
                x += cache.widths[c] + spacing
            }
            y += cache.heights[r] + rowSpacing
            if r < rules.count {
                rules[r].place(at: CGPoint(x: bounds.minX, y: y), anchor: .leading,
                               proposal: ProposedViewSize(width: bounds.width, height: 1))
            }
            y += rowSpacing
        }
    }
}

/// Each row a card: the first cell its title, the others under it with their column's name.
private struct CardTable: View {
    let rows: [[String]]

    var body: some View {
        let rows = TableBlock.padded(rows)
        let head = rows.first ?? []
        VStack(alignment: .leading, spacing: 0) {
            ForEach(Array(rows.dropFirst().enumerated()), id: \.offset) { r, row in
                if r > 0 { Rectangle().fill(Theme.line).frame(height: 1) }
                VStack(alignment: .leading, spacing: 5) {
                    Text(MD.inline(row.first ?? "", codeSize: 14))
                        .font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                        .fixedSize(horizontal: false, vertical: true)
                    ForEach(Array(row.enumerated().dropFirst()), id: \.offset) { c, cell in
                        if !cell.isEmpty {
                            HStack(alignment: .firstTextBaseline, spacing: 8) {
                                Text(c < head.count ? head[c] : "")
                                    .font(.ui(12, .medium)).foregroundStyle(Theme.muted)
                                    .frame(width: 92, alignment: .leading)
                                TableBlock.cell(cell, head: false)
                            }
                        }
                    }
                }
                .padding(.vertical, 10)
                .frame(maxWidth: .infinity, alignment: .leading)
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 2)
        .background(Theme.surface, in: .rect(cornerRadius: 12, style: .continuous))
    }
}

#if DEBUG
/// -demoTables YES: sample tables as answers show them.
struct TableGallery: View {
    static let sample = """
    ### When it's downloaded

    | Who | When |
    |---|---|
    | App | every time it's opened or brought to the front |
    | VPN extension | every 6 hours (`refresh_s` 21600) |
    | VPN extension | right away if the server reports a newer serial |
    | VPN extension | when all profiles fail, at most once every 5 minutes |

    | Server | Region | Serial | Signed by |
    |---|---|---|---|
    | `msk-1` | Moscow | 10 | `k1` |
    | `fra-2` | Frankfurt | 10 | `k1`, `k2` |

    | Server | Region | Serial | Signed by | Status |
    |---|---|---|---|---|
    | `msk-1` | Moscow | 10 | `k1` | serving |
    | `fra-2` | Frankfurt | 10 | `k1`, `k2` | serving, behind a CDN |

    | Key | Value |
    |---|---|
    | Context | 183k |
    | Model | Opus 5.5 |
    """

    static let selection = """
    Run `hegemon install` once, then check `~/Library/LaunchAgents/ai.semenov.hegemon.plist` is there.

    ```sh
    cd backend && go build -o hegemon . && go vet ./...
    launchctl kickstart -k gui/501/ai.semenov.hegemon
    ```

    After that the log is in `~/Library/Logs/hegemon.log`.
    """

    var body: some View {
        ScrollView {
            MarkdownView(text: UserDefaults.standard.bool(forKey: "demoSelect") ? Self.selection : Self.sample)
                .padding(.horizontal, 16)
                .padding(.top, 70)
        }
        .background(Theme.ground)
    }
}
#endif
