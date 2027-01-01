import UIKit

// An answer grows at its end, on every frame while it's written. What's above the end was parsed, turned into an attributed string, laid out
// and drawn anew each time, 16 to 30 ms a frame for a long answer, and the chat's scroll jerked (hgm-ktk8y3). Here it's kept, and only the end is done again.

/// Prose as it's shown, and how much of its beginning stays when it's written on.
struct ProseText {
    let string: NSAttributedString
    /// Texts of one stem begin with the same characters, as far as both are `solid`.
    var stem: NSObject?
    var solid = 0
}

/// What a MarkdownView has parsed and built so far.
final class Written {
    // MARK: Parsing

    private var head = "", blocks: [MD.Block] = [], soft = false
    private var whole: (text: String, blocks: [MD.Block])?

    /// The same as MD.parse. An empty line outside a code block ends whatever was before it, so what's above the last one is parsed once.
    func parse(_ text: String, softBreaks: Bool) -> [MD.Block] {
        if let whole, soft == softBreaks, whole.text == text { return whole.blocks }
        if soft != softBreaks || !text.utf8.starts(with: head.utf8, fast: head) { (head, blocks, soft) = ("", [], softBreaks) }
        let rest = text.utf8.dropFirst(head.utf8.count)
        if let cut = Self.settled(rest) {
            let done = String(text[rest.startIndex..<cut])
            blocks += MD.parse(done, softBreaks: softBreaks)
            head = String(text[..<cut])
        }
        let all = blocks + MD.parse(String(text[text.utf8.index(text.startIndex, offsetBy: head.utf8.count)...]), softBreaks: softBreaks)
        whole = (text, all)
        return all
    }

    /// The place after the last empty line that isn't in a code block.
    private static func settled(_ s: Substring.UTF8View) -> String.Index? {
        guard !s.isEmpty else { return nil }
        // Line by line, as MD.parse goes: a fence opens a block, the same marks close it.
        var fence: MD.Fence?, cut: String.Index?, at = s.startIndex
        while let nl = s[at...].firstIndex(of: 10) {
            let line = Substring(s[at..<nl]).trimmingCharacters(in: .whitespaces)
            at = s.index(after: nl)
            if let f = fence {
                if f.ends(line) { fence = nil }
            } else if let f = MD.Fence(line) {
                fence = f
            } else if line.isEmpty {
                cut = at
            }
        }
        return cut
    }

    // MARK: Prose

    /// A run of prose blocks: its parts that no longer change, joined.
    private final class Run {
        var units: [Prose.Unit] = [], base: UIColor?, projectRev = -1, grow: CGFloat = 0, stem = NSObject()
        var joined = NSMutableAttributedString()
        var last: (units: [Prose.Unit], fade: Double, projectRev: Int, grow: CGFloat, text: ProseText)?
    }
    private var runs: [Int: Run] = [:]

    /// The run of prose number `n` of the text.
    func prose(_ n: Int, _ blocks: [MD.Block], fade: Double, base: UIColor) -> ProseText {
        let rev = ProjectLink.revision, grow = Fonts.grow
        let r = runs[n] ?? Run()
        runs[n] = r
        let units = Prose.units(blocks)
        if let l = r.last, r.base === base, l.fade == fade, l.projectRev == rev, l.grow == grow, l.units == units { return l.text }
        // The last one still changes, and so does the space after it.
        let done = units.dropLast()
        if r.base !== base || r.projectRev != rev || r.grow != grow || r.units.count > done.count || !zip(r.units, done).allSatisfy({ $0 == $1 }) {
            (r.units, r.base, r.projectRev, r.grow, r.stem, r.joined) = ([], base, rev, grow, NSObject(), NSMutableAttributedString())
        }
        for u in done.dropFirst(r.units.count) {
            r.joined.append(Prose.build(u, base: base))
            r.units.append(u)
        }
        let out = NSMutableAttributedString(attributedString: r.joined)
        if let u = units.last { out.append(Prose.build(u, base: base)) }
        if fade >= 1 { Prose.applyFade(out, over: fade) }
        let text = ProseText(string: out, stem: r.stem, solid: min(r.joined.length, out.length - (fade >= 1 ? Int(fade.rounded(.up)) : 0)))
        r.last = (units, fade, rev, grow, text)
        return text
    }
}

private extension String.UTF8View {
    /// Swift's own hasPrefix goes by characters; the bytes are enough here.
    func starts(with other: String.UTF8View, fast: String) -> Bool {
        let n = other.count
        guard count >= n else { return false }
        return withContiguousStorageIfAvailable { a in
            other.withContiguousStorageIfAvailable { b in n == 0 || memcmp(a.baseAddress!, b.baseAddress!, n) == 0 }
        }.flatMap { $0 } ?? starts(with: other)
    }
}

extension UITextView {
    /// Shows `new` in place of `old`, changing only what differs after the beginning they share: the rest keeps its layout and isn't drawn again.
    func show(_ new: ProseText, after old: ProseText?) {
        guard let old, let stem = new.stem, old.stem === stem, textStorage.length == old.string.length else {
            attributedText = new.string
            return
        }
        let same = max(0, min(old.solid, new.solid))
        guard same > 0 else { attributedText = new.string; return }
        textStorage.beginEditing()
        textStorage.replaceCharacters(in: NSRange(location: same, length: old.string.length - same),
                                      with: new.string.attributedSubstring(from: NSRange(location: same, length: new.string.length - same)))
        textStorage.endEditing()
    }
}

extension UITextView {
    /// The size of the text at this width, only what has changed laid out anew. The container keeps its size meanwhile: a change of it is a new layout of everything.
    func laidOut(width: CGFloat) -> CGSize {
        let size = CGSize(width: width, height: 1e7)
        if textContainer.size != size { textContainer.size = size }
        guard let m = textLayoutManager else { return sizeThatFits(CGSize(width: width, height: .greatestFiniteMagnitude)) }
        m.ensureLayout(for: m.documentRange)
        return m.usageBoundsForTextContainer.size
    }
}
