import SwiftUI
import UIKit

// A Markdown file as a document (docs/files.md, The document). All of it is parsed, cut into small rows and measured off the main thread before
// it's shown, so the scroll knows where everything is, and only the rows near the screen are there. A LazyVStack of big pieces did it before: it guessed
// the heights of those not seen yet, wrong by half, and laid a whole piece out as it came near: stops of up to a second, and the text and the bar jumped (hgm-kvhmrv).

/// One row: a few paragraphs or items, a code block, one row of a table, a picture.
struct DocumentRow: Identifiable, @unchecked Sendable {
    enum Kind {
        case prose(ProseText)
        case code(lang: String, code: String, CodeText.Ready)
        /// A table's row, its columns as wide as in all the others.
        case cells([NSAttributedString], widths: [CGFloat], first: Bool, last: Bool)
        /// A table too wide for the page: a card for each row.
        case card(title: NSAttributedString, lines: [(name: String, text: NSAttributedString)], first: Bool, last: Bool)
        case picture(alt: String, src: String)
    }
    let kind: Kind
    /// What it was made from: the same text is the same row when the file changes.
    let source: String
    /// In how many quotes, and whether the bar beside goes on to the next row.
    let quotes: Int
    var barGoesOn = false
    var height: CGFloat
    /// The room under it.
    var gap: CGFloat
    var id = ""
    var y: CGFloat = 0
}

/// Makes the rows, off the main thread.
struct DocumentMaker {
    let width: CGFloat
    /// A code block without its lines.
    let codeFrame: CGFloat
    /// The size of the letters it's made for (`Fonts.grow`).
    let grow = Fonts.grow
    private let ruler = Ruler()

    /// Letters of prose in a row: small enough to be laid out within a frame. A selection stays in its row.
    private static let prose = 700
    static let between: CGFloat = 14, indent: CGFloat = 14

    init(width: CGFloat, codeFrame: CGFloat) { (self.width, self.codeFrame) = (width, codeFrame) }

    /// Lays text out as a UITextView does, without one.
    private final class Ruler {
        private let content = NSTextContentStorage(), layout = NSTextLayoutManager(), box = NSTextContainer()
        init() {
            box.lineFragmentPadding = 0
            layout.textContainer = box
            content.addTextLayoutManager(layout)
        }
        func size(_ s: NSAttributedString, _ width: CGFloat) -> CGSize {
            let b = exact(s, width)
            return CGSize(width: ceil(b.width), height: ceil(b.height))
        }
        func exact(_ s: NSAttributedString, _ width: CGFloat) -> CGSize {
            box.size = CGSize(width: width, height: 1e7)
            content.textStorage = NSTextStorage(attributedString: s)
            layout.ensureLayout(for: layout.documentRange)
            return layout.usageBoundsForTextContainer.size
        }
    }

    /// `old`: rows made before, taken as they are where the text is the same. `begun`: the first screens, before the rest is ready.
    func make(_ text: String, old: [String: DocumentRow], begun: ([DocumentRow]) -> Void) -> [DocumentRow] {
        var out: [DocumentRow] = [], told = false, tall: CGFloat = 0
        for b in MD.parse(text, softBreaks: true).runs {
            let from = out.count
            add(b, quotes: 0, old, &out)
            guard !told else { continue }
            tall += out[from...].reduce(0) { $0 + $1.height + $1.gap }
            if tall > 4000 { told = true; begun(Self.placed(out)) }
            if Task.isCancelled { return [] }
        }
        return Self.placed(out)
    }

    static func placed(_ rows: [DocumentRow]) -> [DocumentRow] {
        var out = rows, y: CGFloat = 0, seen: [String: Int] = [:]
        for i in out.indices {
            let n = seen[out[i].source, default: 0]
            seen[out[i].source] = n + 1
            (out[i].id, out[i].y) = ("\(n) \(out[i].source)", y)
            y += out[i].height + out[i].gap
        }
        return out
    }

    private func add(_ run: MD.Run, quotes: Int, _ old: [String: DocumentRow], _ out: inout [DocumentRow]) {
        let w = width - CGFloat(quotes) * Self.indent
        func put(_ source: String, gap: CGFloat = Self.between, _ make: () -> (DocumentRow.Kind, CGFloat)) {
            let source = "\(quotes) \(grow) \(source)"
            if var r = old[source] {
                (r.gap, r.barGoesOn) = (gap, false)
                out.append(r)
            } else {
                let (kind, height) = make()
                out.append(DocumentRow(kind: kind, source: source, quotes: quotes, height: height, gap: gap))
            }
        }
        switch run {
        case .prose(let blocks):
            let units = Prose.units(blocks)
            var part: [Prose.Unit] = [], size = 0
            func close(_ next: Prose.Unit?) {
                guard var end = part.popLast() else { return }
                // The space a break within a text would take: the paragraph's, the next one's and the line's.
                var gap = Self.between
                if let next {
                    gap = 12 + 5
                    if case .item(_, let after, _) = end { gap = after + 5 }
                    if next.isHeading { gap += 6 }
                }
                switch end {
                case .block(let b, let first, _): end = .block(b, first: first || part.isEmpty, last: true)
                case .item(let li, let after, _): end = .item(li, after: after, last: true)
                }
                part.append(end)
                if case .block(let b, _, let last) = part[0] { part[0] = .block(b, first: true, last: last) }
                let made = part
                put("p \(made)", gap: gap) {
                    let s = NSMutableAttributedString()
                    for u in made { s.append(Prose.build(u, base: quotes > 0 ? Prose.dimmed : Prose.text)) }
                    return (.prose(ProseText(string: s)), ruler.size(s, w).height)
                }
                (part, size) = ([], 0)
            }
            for u in units {
                // A heading begins a row, so a change in the text moves no row beyond the next one; and it's never left alone at a row's end.
                if !part.isEmpty, u.isHeading || size + u.letters > Self.prose, part.last?.isHeading != true { close(u) }
                part.append(u)
                size += u.letters
            }
            close(nil)
        case .other(.quote(let inner)):
            let from = out.count
            for r in inner.runs { add(r, quotes: quotes + 1, old, &out) }
            guard out.count > from else { return }
            for i in from..<(out.count - 1) { out[i].barGoesOn = true }
            out[out.count - 1].gap = Self.between
        case .other(.code(let lang, let code, _)):
            put("c \(lang)\n\(code)") {
                let ready = CodeText.Ready(code, Syntax.lang(lang), cut: true)
                return (.code(lang: lang, code: code, ready), codeFrame + ready.size.height)
            }
        case .other(.image(let alt, let src)):
            put("i \(alt)\n\(src)") { (.picture(alt: alt, src: src), 64) }
        case .other(.table(let rows)):
            table(TableBlock.padded(rows), w, put: { put($0, gap: $1, $2) })
        case .other: break
        }
    }

    private func table(_ rows: [[String]], _ w: CGFloat, put: (String, CGFloat, () -> (DocumentRow.Kind, CGFloat)) -> Void) {
        let n = TableBlock.columns(rows), room = w - 24, space: CGFloat = 14
        var least = Array(repeating: CGFloat(0), count: n)
        for (r, row) in rows.enumerated() { for c in 0..<n { least[c] = max(least[c], TableBlock.longestWord(row[c], head: r == 0)) } }
        if n <= 4, least.reduce(0, +) + space * CGFloat(n - 1) <= room {
            let cells = rows.enumerated().map { r, row in row.map { TableBlock.cellString($0, head: r == 0) } }
            var ideal = Array(repeating: CGFloat(0), count: n)
            for row in cells { for c in 0..<n { ideal[c] = max(ideal[c], ruler.size(row[c], 1e4).width) } }
            let widths = ColumnsLayout.widths(ideal: ideal, least: least, in: room, spacing: space)
            for (r, row) in cells.enumerated() {
                let first = r == 0, last = r == cells.count - 1
                put("t \(widths) \(first) \(last) \(rows[r])", last ? Self.between : 0) {
                    let tall = zip(row, widths).map { ruler.size($0, $1).height }.max() ?? 0
                    return (.cells(row, widths: widths, first: first, last: last), tall + (first ? 12 : 9) + (last ? 12 : 9))
                }
            }
            return
        }
        let head = rows[0], small = Fonts.ui(12, .medium)
        for (r, row) in rows.enumerated().dropFirst() {
            let first = r == 1, last = r == rows.count - 1
            put("d \(first) \(last) \(head) \(row)", last ? Self.between : 0) {
                let title = TableBlock.titleString(row[0])
                var tall = ruler.size(title, w - 28).height + 20 + (first ? 2 : 0) + (last ? 2 : 0)
                let lines = zip(head, row).dropFirst().filter { !$1.isEmpty }.map { (name: $0, text: TableBlock.cellString($1, head: false)) }
                for l in lines {
                    let called = NSAttributedString(string: l.name, attributes: [.font: small])
                    if CardLine<EmptyView>.stacked {
                        tall += 5 + 2 + ruler.size(called, w - 28).height + ruler.size(l.text, w - 28).height
                        continue
                    }
                    let beside = CardLine<EmptyView>.beside, name = ruler.exact(called, beside).height
                    tall += 5 + max(ruler.size(l.text, w - 28 - 8 - beside).height, Fonts.ui(14).ascender - small.ascender + name)
                }
                return (.card(title: title, lines: lines, first: first, last: last), tall)
            }
        }
    }
}

extension MD {
    /// Prose blocks in a row are one text; what's between them stands by itself.
    enum Run { case prose([Block]), other(Block) }
}

extension [MD.Block] {
    var runs: [MD.Run] {
        var out: [MD.Run] = [], run: [MD.Block] = []
        for b in self {
            switch b {
            case .code, .table, .quote, .image:
                if !run.isEmpty { out.append(.prose(run)); run = [] }
                out.append(.other(b))
            default: run.append(b)
            }
        }
        if !run.isEmpty { out.append(.prose(run)) }
        return out
    }
}

private extension Prose.Unit {
    var isHeading: Bool { if case .block(.heading, _, _) = self { return true }; return false }
    var letters: Int {
        switch self {
        case .block(.paragraph(let s), _, _), .block(.heading(_, let s), _, _): s.utf16.count
        case .item(let li, _, _): li.text.utf16.count
        default: 0
        }
    }
}

/// The rows of a file and which of them are near the screen.
@MainActor @Observable
final class DocumentRows {
    private(set) var rows: [DocumentRow] = []
    private(set) var height: CGFloat = 0
    /// Those that are there: a screen or so beyond what's seen, so that they're ready before they come.
    private(set) var near: Range<Int> = 0..<0
    private(set) var width: CGFloat = 0
    @ObservationIgnored private var grow: CGFloat = 0
    /// Where to scroll for what's on the screen to stay: something above it has another height now.
    @ObservationIgnored var keep: (CGFloat) -> Void = { _ in }
    /// What's seen, in the rows' own measure.
    @ObservationIgnored private var top: CGFloat = 0
    @ObservationIgnored private var view: CGFloat = 0
    @ObservationIgnored var moving = false
    @ObservationIgnored private var making: Task<Void, Never>?
    @ObservationIgnored private var made: (text: String, width: CGFloat, grow: CGFloat)?
    /// Heights that came with a picture.
    @ObservationIgnored private var grown: [String: CGFloat] = [:]
    @ObservationIgnored private var pictures: [String: ShownPicture] = [:]
    private static let ahead: CGFloat = 900

    func show(_ text: String, width: CGFloat) {
        let grow = Fonts.grow
        guard width > 40, made?.text != text || made?.width != width || made?.grow != grow else { return }
        let same = made?.width == width && made?.grow == grow
        made = (text, width, grow)
        making?.cancel()
        let old = same ? Dictionary(rows.map { ($0.source, $0) }, uniquingKeysWith: { a, _ in a }) : [:]
        let maker = DocumentMaker(width: width, codeFrame: Self.codeFrame(grow)), fresh = rows.isEmpty
        #if DEBUG
        let began = CACurrentMediaTime()
        #endif
        let (stream, tell) = AsyncStream.makeStream(of: [DocumentRow].self)
        let work = Task.detached(priority: .userInitiated) {
            let all = maker.make(MarkdownDoc.body(text), old: old) { if fresh { tell.yield($0) } }
            if !Task.isCancelled { tell.yield(all) }
            tell.finish()
        }
        making = Task {
            await withTaskCancellationHandler {
                for await r in stream {
                    guard !Task.isCancelled else { return }
                    // Not under a moving finger: rows changed above it would take the text along. What only goes on at the end does no harm.
                    while moving, !goesOn(r) { try? await Task.sleep(for: .milliseconds(100)); if Task.isCancelled { return } }
                    set(r, width, grow)
                    #if DEBUG
                    Log.probe("document: \(r.count) rows, \(Int(height)) pt, made in \(Int((CACurrentMediaTime() - began) * 1000)) ms")
                    #endif
                }
            } onCancel: { work.cancel() }
        }
    }

    private func goesOn(_ new: [DocumentRow]) -> Bool { width == made?.width && new.count >= rows.count && zip(rows.dropLast(), new).allSatisfy { $0.source == $1.source } }

    private func set(_ new: [DocumentRow], _ width: CGFloat, _ grow: CGFloat) {
        var new = new
        if !grown.isEmpty {
            for i in new.indices { if let h = grown[new[i].source] { new[i].height = max(new[i].height, h) } }
            new = DocumentMaker.placed(new)
        }
        let to = place(in: new, relaid: width != self.width || grow != self.grow)
        (rows, self.width, self.grow) = (new, width, grow)
        height = new.last.map { $0.y + $0.height } ?? 0
        if let to, abs(to - top) > 0.5 { top = to; keep(to) }
        look()
    }

    /// Where the row at the top of the screen is among the new ones: the same one, or the one after what was before it.
    private func place(in new: [DocumentRow], relaid: Bool) -> CGFloat? {
        guard top > 0, !rows.isEmpty, !new.isEmpty else { return nil }
        let i = row(at: top), into = top - rows[i].y
        if relaid { // the same text otherwise laid out: the part of it that was read
            let part = Double(i) / Double(rows.count), j = new.count == rows.count ? i : min(new.count - 1, Int(part * Double(new.count)))
            return new[j].y + into / max(1, rows[i].height) * new[j].height
        }
        var head = 0
        while head < min(rows.count, new.count), rows[head].source == new[head].source { head += 1 }
        if i < head { return new[i].y + into }
        var tail = 0
        while tail < min(rows.count, new.count) - head, rows[rows.count - 1 - tail].source == new[new.count - 1 - tail].source { tail += 1 }
        let j = i >= rows.count - tail ? i + new.count - rows.count : min(i, new.count - 1)
        return new[j].y + min(into, new[j].height)
    }

    /// The last row that begins at or before `y`.
    private func row(at y: CGFloat) -> Int {
        var lo = 0, hi = rows.count
        while lo < hi { let m = (lo + hi) / 2; if rows[m].y <= y { lo = m + 1 } else { hi = m } }
        return max(0, lo - 1)
    }

    func scrolled(_ top: CGFloat, view: CGFloat) {
        (self.top, self.view) = (top, view)
        look()
    }

    private func look() {
        guard !rows.isEmpty else { near = 0..<0; return }
        let r = row(at: top - Self.ahead)..<(row(at: top + view + Self.ahead) + 1)
        if r != near { near = r }
    }

    /// A row turned out to be of another height: a picture came.
    func turned(_ row: DocumentRow, _ real: CGFloat) {
        guard let i = rows.firstIndex(where: { $0.id == row.id }), abs(rows[i].height - real) > 0.5 else { return }
        // It's laid out anew each time it comes near: the place it had taken stays its own meanwhile.
        if case .picture = row.kind, real < rows[i].height { return }
        #if DEBUG
        Log.probe("document: a row of \(rows[i].source.prefix(3)) was thought \(Int(rows[i].height)) pt, is \(Int(real))")
        #endif
        let d = real - rows[i].height
        grown[row.source] = real
        rows[i].height = real
        for j in rows.indices.dropFirst(i + 1) { rows[j].y += d }
        height += d
        if rows[i].y + rows[i].height - d <= top { top += d; keep(top) }
        look()
    }

    /// The phone is short of memory: what's near the screen keeps its own.
    func spare() { pictures = [:] }

    func picture(_ src: String, _ load: (String) async throws -> ShownPicture) async throws -> ShownPicture {
        if let p = pictures[src] { return p }
        let p = try await load(src)
        pictures[src] = p
        return p
    }

    /// What a code block has around its lines, asked of one.
    private static func codeFrame(_ grow: CGFloat) -> CGFloat {
        if let f = frames[grow] { return f }
        let ready = CodeText.Ready("a", nil)
        let v = UIHostingController(rootView: CodeBlock(lang: "a", code: "a", ready: ready).dynamicTypeSize(...Fonts.largest))
        v.safeAreaRegions = []
        let f = v.sizeThatFits(in: CGSize(width: 300, height: 1e4)).height - ready.size.height
        frames[grow] = f
        return f
    }
    private static var frames: [CGFloat: CGFloat] = [:]
}

struct DocumentView: View {
    let text: String
    /// The end is near: the next part.
    var more: () -> Void = {}
    @State private var doc = DocumentRows()
    @State private var position = ScrollPosition()
    @Environment(\.loadPicture) private var load

    private struct Seen: Equatable { var top: CGFloat, view: CGFloat }

    var body: some View {
        ScrollView {
            ZStack(alignment: .topLeading) {
                Color.clear.frame(height: doc.height)
                ForEach(doc.rows[doc.near]) { r in
                    DocumentRowView(row: r) { doc.turned(r, $0) }
                        .equatable()
                        .frame(width: doc.width, height: r.height, alignment: .topLeading)
                        .offset(y: r.y)
                }
            }
            .frame(maxWidth: .infinity, alignment: .topLeading)
            .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { doc.show(text, width: $0) }
            .padding(.horizontal, 18).padding(.top, 14).padding(.bottom, 30)
            .readable()
        }
        .scrollPosition($position)
        .environment(\.loadPicture) { [doc, load] src in
            guard let load else { throw CancellationError() }
            return try await doc.picture(src, load)
        }
        .onScrollGeometryChange(for: Seen.self) { Seen(top: $0.contentOffset.y + $0.contentInsets.top - 14, view: $0.containerSize.height) } action: { _, s in
            doc.scrolled(s.top, view: s.view)
            if s.top + s.view * 3 > doc.height { more() }
        }
        .onChange(of: text) { doc.show(text, width: doc.width) }
        .onReceive(NotificationCenter.default.publisher(for: UIApplication.didReceiveMemoryWarningNotification)) { _ in doc.spare() }
        .onChange(of: Fonts.grow) { doc.show(text, width: doc.width) }
        .onAppear { doc.keep = { y in
            var t = Transaction()
            t.disablesAnimations = true
            withTransaction(t) { position.scrollTo(y: y + 14) }
        } }
        .onScrollPhaseChange { _, new in doc.moving = new != .idle }
        #if DEBUG
        .onScrollPhaseChange { _, new in if new == .idle { Frames.shared.stop("document") } else { Frames.shared.start(texts: true) } }
        .onScrollGeometryChange(for: CGFloat.self) { $0.contentSize.height } action: { a, b in Frames.note("height changed"); Log.probe("document: height \(Int(a)) → \(Int(b))") }
        #endif
    }
}

private struct DocumentRowView: View, Equatable {
    let row: DocumentRow
    let real: (CGFloat) -> Void

    nonisolated static func == (a: Self, b: Self) -> Bool { a.row.id == b.row.id && a.row.barGoesOn == b.row.barGoesOn && a.row.gap == b.row.gap }

    var body: some View {
        #if DEBUG
        let _ = Frames.note("row")
        #endif
        content
            .frame(maxWidth: .infinity, alignment: .leading)
            .fixedSize(horizontal: false, vertical: true)
            .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { real($0) }
            .padding(.leading, CGFloat(row.quotes) * DocumentMaker.indent)
            .overlay(alignment: .topLeading) {
                ZStack(alignment: .topLeading) {
                    ForEach(0..<row.quotes, id: \.self) { i in
                        Rectangle().fill(Theme.violet.opacity(0.55)).frame(width: 3)
                            .padding(.leading, CGFloat(i) * DocumentMaker.indent)
                    }
                }
                .padding(.bottom, row.barGoesOn ? -row.gap : 0)
            }
    }

    @ViewBuilder private var content: some View {
        switch row.kind {
        case .prose(let t): RichText(t)
        case .code(let lang, let code, let ready): CodeBlock(lang: lang, code: code, ready: ready)
        case .picture(let alt, let src): AnswerPicture(alt: alt, src: src)
        case .cells(let cells, let widths, let first, let last):
            HStack(alignment: .top, spacing: 14) {
                ForEach(cells.indices, id: \.self) { c in
                    RichText(attributed: cells[c], hugs: true).frame(width: widths[c], alignment: .topLeading)
                }
            }
            .padding(.horizontal, 12).padding(.top, first ? 12 : 9).padding(.bottom, last ? 12 : 9)
            .tablePart(first, last)
        case .card(let title, let lines, let first, let last):
            VStack(alignment: .leading, spacing: 5) {
                RichText(attributed: title, hugs: true)
                ForEach(lines.indices, id: \.self) { i in
                    CardLine(name: lines[i].name) {
                        RichText(attributed: lines[i].text, hugs: true).alignmentGuide(.firstTextBaseline) { _ in Fonts.ui(14).ascender }
                    }
                }
            }
            .padding(.horizontal, 14).padding(.top, first ? 12 : 10).padding(.bottom, last ? 12 : 10)
            .tablePart(first, last)
        }
    }
}

private extension View {
    /// A row's part of the table's ground, and the line between it and the next.
    func tablePart(_ first: Bool, _ last: Bool) -> some View {
        frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.surface, in: UnevenRoundedRectangle(topLeadingRadius: first ? 12 : 0, bottomLeadingRadius: last ? 12 : 0,
                                                                  bottomTrailingRadius: last ? 12 : 0, topTrailingRadius: first ? 12 : 0, style: .continuous))
            .overlay(alignment: .bottom) { if !last { Rectangle().fill(Theme.line).frame(height: 1).padding(.horizontal, 12) } }
    }
}

/// Long code within its block: a part is there only near the screen.
struct CodeParts: View {
    let ready: CodeText.Ready

    var body: some View {
        VStack(alignment: .leading, spacing: 0) { ForEach(ready.parts) { One(part: $0, width: ready.size.width) } }
            .frame(width: ready.size.width, height: ready.size.height, alignment: .topLeading)
    }

    private struct One: View {
        let part: CodeText.Ready.Part, width: CGFloat
        @State private var near = false
        var body: some View {
            ZStack(alignment: .topLeading) {
                Color.clear
                if near {
                    CodeText(code: "part \(part.id)", lang: nil, ready: .init(whole: part.text, size: CGSize(width: width, height: part.height)))
                }
            }
            .frame(width: width, height: part.height, alignment: .topLeading)
            .onGeometryChange(for: Bool.self) { g in
                let f = g.frame(in: .global)
                return f.maxY > -700 && f.minY < 2100
            } action: { near = $0 }
        }
    }
}
