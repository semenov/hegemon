import Foundation

/// Where a Markdown link or picture leads. The server has the same rule (link_target.go), and so has the app for Android: what's asked for
/// has to be what the server finds in the text. All read protocol/links.json in their tests.
enum LinkTarget {
    typealias Scalars = Substring.UnicodeScalarView
    struct Found { let src: String, end: String.Index, asIs: Bool }

    private static func blank(_ c: Unicode.Scalar) -> Bool { c == " " || c == "\t" || c == "\n" || c == "\r" }
    private static func mark(_ c: Unicode.Scalar) -> Bool { c.isASCII && c.value > 32 && c.value < 127 && !c.properties.isAlphabetic && !("0"..."9" ~= c) }

    /// Reads what follows "](": the target, and the place after its closing bracket. First as CommonMark has it: in <...>, or without spaces
    /// and with its brackets in pairs, and a title after it. Else a path written as it is (`asIs`): agents write
    /// /Users/x/Library/Application Support/a.png so.
    static func read(_ text: Substring) -> Found? {
        let s = text.unicodeScalars
        let from = skip(s, s.startIndex)
        if from < s.endIndex, s[from] == "<" {
            var j = s.index(after: from)
            let a = j
            while j < s.endIndex, s[j] != "\n" {
                if s[j] == ">" {
                    let src = unescaped(s[a..<j], spaces: false)
                    return src.isEmpty ? nil : closed(s, s.index(after: j)).map { Found(src: src, end: $0, asIs: false) }
                }
                if s[j] == "\\" { s.formIndex(after: &j); if j == s.endIndex { break } }
                s.formIndex(after: &j)
            }
            return nil
        }
        var depth = 0, j = from
        while j < s.endIndex, !blank(s[j]) {
            if s[j] == "\\" {
                let next = s.index(after: j)
                if next < s.endIndex, mark(s[next]) { j = next }
            } else if s[j] == "(" {
                depth += 1
            } else if s[j] == ")" {
                depth -= 1
                if depth < 0 { break }
            }
            s.formIndex(after: &j)
        }
        if j > from, depth <= 0, let end = closed(s, j) { return Found(src: unescaped(s[from..<j], spaces: false), end: end, asIs: false) }
        return pathAsIs(text)
    }

    /// Up to the bracket that closes the link, or, if those in the name have no pair, the first one after a file's extension.
    private static func pathAsIs(_ text: Substring) -> Found? {
        var s = text.unicodeScalars
        if let n = s.firstIndex(of: "\n") { s = s[..<n] }
        if let next = Substring(s).range(of: "](", options: .literal) { s = s[..<next.lowerBound] } // the next link
        var depth = 0, loose: Found?, i = s.startIndex
        while i < s.endIndex {
            let c = s[i], after = s.index(after: i)
            if c == "\\" {
                i = after < s.endIndex ? s.index(after: after) : after
                continue
            }
            if c == "(" { depth += 1 }
            if c == ")" {
                depth -= 1
                let whole = trimmed(s[..<i])
                let src = unescaped(trimmed(titleless(whole)), spaces: true)
                let file = src.contains(/\.[A-Za-z0-9]{1,10}(?:#L\d+(?:-L?\d+)?|:\d+(?:-\d+)?(?::\d+)?)?$/) && (!src.contains("://") || src.hasPrefix("file:/"))
                if depth < 0 {
                    if file || src.prefixMatch(of: /\/|~\/|\.\.?\/|file:\//) != nil { return Found(src: src, end: after, asIs: true) }
                    return loose
                }
                if file, loose == nil { loose = Found(src: src, end: after, asIs: true) }
            }
            i = after
        }
        return loose
    }

    private static func titleless(_ s: Scalars) -> Scalars {
        guard let q = s.last, q == "\"" || q == "'" else { return s }
        let inner = s.dropLast()
        guard let open = inner.lastIndex(of: q), open > s.startIndex, [" ", "\t"].contains(s[s.index(before: open)]) else { return s }
        return s[..<open]
    }

    private static func trimmed(_ s: Scalars) -> Scalars {
        var s = s
        while let c = s.first, blank(c) { s.removeFirst() }
        while let c = s.last, blank(c) { s.removeLast() }
        return s
    }

    private static func skip(_ s: Scalars, _ from: String.Index) -> String.Index {
        s[from...].firstIndex { !blank($0) } ?? s.endIndex
    }

    /// After what may stand behind a target: a title and the closing bracket.
    private static func closed(_ s: Scalars, _ at: String.Index) -> String.Index? {
        var i = skip(s, at)
        if i > at, i < s.endIndex, s[i] == "\"" || s[i] == "'" {
            guard let end = s[s.index(after: i)...].firstIndex(of: s[i]) else { return nil }
            i = skip(s, s.index(after: end))
        }
        return i < s.endIndex && s[i] == ")" ? s.index(after: i) : nil
    }

    /// Without the backslashes; `spaces`: before a space too, as a shell has it.
    private static func unescaped(_ s: Scalars, spaces: Bool) -> String {
        guard s.contains("\\") else { return String(s) }
        var out = String.UnicodeScalarView(), i = s.startIndex
        while i < s.endIndex {
            let next = s.index(after: i)
            if s[i] == "\\", next < s.endIndex, mark(s[next]) || spaces && s[next] == " " { i = next }
            out.append(s[i])
            s.formIndex(after: &i)
        }
        return String(out)
    }

    /// A text for the system's Markdown, which knows no path with a bare space: such targets as %20 has them. Code stays as it is.
    static func mended(_ text: String) -> String {
        guard text.contains("](") else { return text }
        let s = text.unicodeScalars
        var out = "", done = s.startIndex, i = s.startIndex, open = 0
        while i < s.endIndex {
            let c = s[i]
            var next = s.index(after: i)
            switch c {
            case "\\":
                if next < s.endIndex { s.formIndex(after: &next) }
            case "`":
                next = s[i...].firstIndex { $0 != "`" } ?? s.endIndex
                let marks = s.distance(from: i, to: next)
                var j = next
                while let a = s[j...].firstIndex(of: "`") {
                    let b = s[a...].firstIndex { $0 != "`" } ?? s.endIndex
                    if s.distance(from: a, to: b) == marks { next = b; break }
                    j = b
                }
            case "[":
                open += 1
            case "]" where open > 0:
                open -= 1
                guard next < s.endIndex, s[next] == "(" else { break }
                let from = s.index(after: next)
                guard let t = read(text[from...]) else { break }
                if t.asIs || isLine(t.src) && !t.src.utf8.allSatisfy({ $0 < 128 }) { // "отчёт.md:3" bare is no address to the system, and no link
                    out += text[done..<from] + coded(t.src) + ")"
                    done = t.end
                }
                next = t.end
            default: break
            }
            i = next
        }
        return done == s.startIndex ? text : out + text[done...]
    }

    /// A path as an address has it; what's in it as %20 already stays so.
    private static func coded(_ src: String) -> String {
        let plain = src.removingPercentEncoding ?? src
        var ok = CharacterSet.urlPathAllowed
        ok.remove(charactersIn: "()'\\")
        // A line, #L12, stays what it is.
        let line = plain.firstRange(of: /#L\d+(?:-L?\d+)?$/)
        let path = line.map { plain[..<$0.lowerBound] } ?? plain[...]
        return (path.addingPercentEncoding(withAllowedCharacters: ok) ?? String(path)) + (line.map { String(plain[$0]) } ?? "")
    }

    /// "main.go:12", "main.go:12:3", "main.go:12-20": a line of a file, not an address with the scheme main.go.
    static func isLine(_ src: String) -> Bool { src.wholeMatch(of: /[^\/:]+\.[^\/:]+(?::\d+(?:-\d+)?){1,2}/) != nil }

    /// The lines a link to a file means, from 1: main.go:12, :12:3 (the column is left out), :12-20, #L12, #L12-L20.
    static func lines(_ src: String) -> ClosedRange<Int>? {
        guard let m = (src.removingPercentEncoding ?? src).firstMatch(of: lineEnd) else { return nil }
        let (a, b) = (m.1 ?? m.3, m.2 ?? m.4)
        guard let from = a.flatMap({ Int($0) }), from > 0 else { return nil }
        let to = b.flatMap { Int($0) } ?? from
        return to < 1 ? from...from : min(from, to)...max(from, to)
    }

    /// The name of the file it means, for people.
    static func name(_ src: String) -> String {
        let path = (src.removingPercentEncoding ?? src).replacing(lineEnd, with: "")
        return ((path.components(separatedBy: "#").first ?? path) as NSString).lastPathComponent
    }

    /// As the server has it (`lineSuffix`, sendfile.go).
    private static var lineEnd: Regex<(Substring, Substring?, Substring?, Substring?, Substring?)> { /(?:#L(\d+)(?:-L?(\d+))?|:(\d+)(?:-(\d+))?(?::\d+)?)$/ }

    /// Inline Markdown as the system reads it: bold, italic, code, links.
    static func inline(_ s: String) -> AttributedString {
        (try? AttributedString(markdown: mended(s), options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace,
                                                                   failurePolicy: .returnPartiallyParsedIfPossible))) ?? AttributedString(s)
    }
}
