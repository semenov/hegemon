import UIKit

/// What stands at a line of a change, beside it: its number and whether it was put in or taken out. The text itself has no signs in it, so what's copied is code.
struct DiffLine: Equatable, Sendable {
    enum Kind: Sendable { case same, added, removed, gap, note }
    var kind: Kind
    /// In the file as it became; for a line taken out, as it was.
    var number: Int?
}

/// A change made ready for `CodeView`, off the main thread: from git's lines ("@@", " ", "+", "-", and "=" between two pieces with others' work between).
enum DiffSheet {
    private static let colored = 2_000_000

    /// The widest number, for the column.
    static func digits(_ raw: String) -> Int {
        var most = 0
        raw.enumerateSubstrings(in: raw.startIndex..., options: .byLines) { l, _, _, _ in
            if let l, l.hasPrefix("@@"), let h = head(l) { most = max(most, h.old + h.oldCount, h.new + h.newCount) }
        }
        return String(most).count
    }

    static func make(_ raw: String, lang: Syntax.Lang?, look: CodeSheet.Look, later: String) -> CodeSheet {
        var out = "", lines: [DiffLine] = [], spans: [Syntax.Span] = []
        var place = 0 // in UTF-16
        // One hunk's two sides, each colored as a text of its own: a string or a comment taken out doesn't color what's there now.
        struct Side { var text = "", length = 0, at: [(side: Int, out: Int, length: Int)] = [] }
        var old = Side(), new = Side()
        let colors = lang != nil && raw.utf16.count <= colored

        func color(_ s: Side) {
            guard let lang, !s.at.isEmpty else { return }
            var i = 0
            for sp in Syntax.spans(s.text, lang) where sp.kind != .plain {
                let from = sp.range.location, to = NSMaxRange(sp.range)
                while i > 0, i < s.at.count, s.at[i].side > from { i -= 1 }
                while i < s.at.count, s.at[i].side + s.at[i].length <= from { i += 1 }
                var j = i
                while j < s.at.count, s.at[j].side < to {
                    let l = s.at[j], a = max(from, l.side), b = min(to, l.side + l.length)
                    if b > a { spans.append(.init(range: NSRange(location: l.out + a - l.side, length: b - a), kind: sp.kind)) }
                    j += 1
                }
            }
        }
        func close() {
            if colors { color(old); color(new) }
            (old, new) = (Side(), Side())
        }
        func put(_ s: String, _ line: DiffLine) {
            if !lines.isEmpty { out += "\n"; place += 1 }
            let n = s.utf16.count
            out += s
            lines.append(line)
            if colors {
                func add(_ side: inout Side, shown: Bool) {
                    if shown { side.at.append((side.length, place, n)) }
                    side.text += s + "\n"
                    side.length += n + 1
                }
                switch line.kind {
                case .same: add(&old, shown: false); add(&new, shown: true)
                case .added: add(&new, shown: true)
                case .removed: add(&old, shown: true)
                case .gap, .note: break
                }
            }
            place += n
        }

        var a = 0, b = 0
        var all = raw.components(separatedBy: "\n")
        if all.last?.isEmpty == true { all.removeLast() }
        for l in all {
            switch l.first {
            case "@":
                close()
                guard let h = head(l) else { continue }
                (a, b) = (h.old, h.new)
                // Above the first line nothing was left out.
                if max(a, b) > 1 { put(h.place, DiffLine(kind: .gap)) }
            case "=":
                close()
                put(later, DiffLine(kind: .note))
            case "+":
                put(String(l.dropFirst()), DiffLine(kind: .added, number: b)); b += 1
            case "-":
                put(String(l.dropFirst()), DiffLine(kind: .removed, number: a)); a += 1
            case "\\": break // no line end at the file's end
            default:
                put(String(l.dropFirst()), DiffLine(kind: .same, number: b)); a += 1; b += 1
            }
        }
        close()
        return CodeSheet.make(out, lang: nil, marks: [], look: look, spans: spans, diff: lines)
    }

    /// "@@ -1,3 +1,4 @@ func a()": where it begins on both sides, and the place's name.
    private static func head(_ l: String) -> (old: Int, oldCount: Int, new: Int, newCount: Int, place: String)? {
        guard let end = l.range(of: " @@", range: l.index(l.startIndex, offsetBy: 2)..<l.endIndex) else { return nil }
        let n = l[..<end.lowerBound].split(separator: " ").dropFirst().map { $0.dropFirst().split(separator: ",").compactMap { Int($0) } }
        guard n.count == 2, let a = n[0].first, let b = n[1].first else { return nil }
        return (a, n[0].count > 1 ? n[0][1] : 1, b, n[1].count > 1 ? n[1][1] : 1, l[end.upperBound...].trimmingCharacters(in: .whitespaces))
    }
}
