import Foundation

/// Where dictated words go in the text that's already there (the user asked, Dec 22): at the
/// cursor, or in place of what's selected. The model doesn't know the text around, so in the
/// middle of a sentence its capital and its full stop are tidied away. At the end of the text,
/// with nothing selected, the words go in as they were heard.
struct Splice: Equatable {
    var before = ""
    var after = ""
    var tidy = false

    /// `range` counts UTF-16, as UITextView does; nil is the end.
    init(_ text: String, at range: NSRange? = nil) {
        guard let range, let r = Range(range, in: text) else { before = text; return }
        before = String(text[..<r.lowerBound])
        after = String(text[r.upperBound...])
        tidy = !r.isEmpty || !after.isEmpty
    }

    private static let closing = Set<Character>(".,!?;:…)]}»”")
    private static let opening = Set<Character>("([{«“\"")

    /// The words go on a sentence begun before them.
    private var midSentence: Bool {
        guard let c = before.last(where: { $0 != " " && $0 != "\t" }) else { return false }
        return !c.isNewline && !".!?…".contains(c)
    }

    /// What was heard, as it reads in this place. `isWord`: the dictionary has it in lower case.
    func fit(_ said: String, isWord: (String) -> Bool) -> String {
        guard tidy, !said.isEmpty else { return said }
        var s = said
        let first = String(s.prefix { $0.isLetter })
        // A Russian word that isn't a name ("Москва" isn't a word as "москва") nor "США".
        // English ones stay: Claude, Xcode.
        if midSentence, let c = first.first, c.isUppercase, Self.cyrillic(c),
           first.count == 1 || first != first.uppercased(), isWord(first.lowercased()) {
            s = first.lowercased() + s.dropFirst(first.count)
        }
        if let next = after.first(where: { $0 != " " && $0 != "\t" }), !next.isNewline {
            let goesOn = !next.isUppercase || midSentence && !Self.cyrillic(next)
            if goesOn, s.hasSuffix("."), !s.hasSuffix("..") { s.removeLast() }
        }
        return s
    }

    private static func cyrillic(_ c: Character) -> Bool {
        c.unicodeScalars.first.map { (0x400...0x4FF).contains($0.value) } ?? false
    }

    /// Words that came back into the field meanwhile (a message taken back) stand before all that's in it.
    mutating func precede(_ words: String) { before = words + "\n\n" + before }

    /// Between the text before and the words, and between the words and the text after.
    var gapBefore: String {
        guard let c = before.last, !c.isWhitespace, !(tidy && Self.opening.contains(c)) else { return "" }
        return " "
    }
    var gapAfter: String {
        guard let c = after.first, !c.isWhitespace, !Self.closing.contains(c) else { return "" }
        return " "
    }

    func text(_ fitted: String) -> String { before + gapBefore + fitted + gapAfter + after }
}
