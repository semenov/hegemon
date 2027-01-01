import SwiftUI
import UIKit

// A file's text on its page (docs/files.md): numbered lines, colored, wrapped with the rest of a long line under its beginning, and
// all of it one text, so a selection goes over any number of lines. The text view lays out only what's on the screen (TextKit 2); don't touch its
// `layoutManager`, one look at that turns it into the old kind, which lays out all of it.

/// What's drawn, made off the main thread: a file of thousands of lines takes a moment.
struct CodeSheet: @unchecked Sendable {
    let text: String
    let shown: NSAttributedString
    /// Where each line begins.
    let lines: [Int]
    let marks: [Int: FileState]
    /// Where lines were taken out: after these.
    let cuts: Set<Int>
    let look: Look
    /// Not a file but a change of one (DiffSheet.swift): what stands at each line.
    var diff: [DiffLine]?

    /// The fonts and the numbers' column.
    struct Look: @unchecked Sendable, Equatable {
        let font: UIFont, small: UIFont
        let digits: Int
        /// With a column for + and −.
        var signs = false
        var gutter: CGFloat { ceil(CGFloat(digits) * width(small)) + (signs ? 27 : 22) }
        /// Where the numbers end.
        var numbers: CGFloat { gutter - (signs ? 20 : 12) }
        var char: CGFloat { width(font) }
        private func width(_ f: UIFont) -> CGFloat { ("0" as NSString).size(withAttributes: [.font: f]).width }

        @MainActor init(digits: Int, signs: Bool = false) { (self.digits, self.signs, font, small) = (max(signs ? 2 : 3, digits), signs, Fonts.block(12), Fonts.block(10)) }
    }

    /// Of one color: some megabytes of a log, or minified code in lines of thousands of letters.
    private static let colored = 2_000_000
    /// A line's piece, some 45 rows on a phone.
    private static let longest = 2000

    static func make(_ text: String, lang: Syntax.Lang?, marks: [LineMark], look: Look, spans: [Syntax.Span] = [], diff: [DiffLine]? = nil) -> CodeSheet {
        let length = text.utf16.count
        let out = NSMutableAttributedString(string: text, attributes: [.font: look.font, .foregroundColor: UIColor(Theme.text.opacity(0.92))])
        if length <= colored {
            for sp in lang.map({ Syntax.spans(text, $0) }) ?? spans where sp.kind != .plain && NSMaxRange(sp.range) <= length {
                out.addAttribute(.foregroundColor, value: Syntax.uiColor(sp.kind), range: sp.range)
            }
        }
        if let diff {
            var at = 0, n = 0
            for l in text.components(separatedBy: "\n") {
                let len = l.utf16.count
                if n < diff.count, diff[n].kind == .gap || diff[n].kind == .note {
                    out.addAttribute(.foregroundColor, value: UIColor(diff[n].kind == .gap ? Theme.muted : Theme.text), range: NSRange(location: at, length: len))
                }
                at += len + 1
                n += 1
            }
        }
        // A line of thousands of letters (minified code) is laid out for ever: it's cut into pieces, which copying puts together again.
        var u = Array(text.utf16)
        var breaks: [Int] = [], begins = 0
        for i in u.indices {
            if u[i] == 10 { begins = i + 1 } else if i - begins >= longest, u[i] & 0xFC00 != 0xDC00 { breaks.append(i); begins = i }
        }
        if !breaks.isEmpty {
            out.beginEditing()
            for i in breaks.reversed() {
                out.replaceCharacters(in: NSRange(location: i, length: 0), with: NSAttributedString(string: "\n", attributes: [.font: look.font, .pieceEnd: true]))
            }
            out.endEditing()
            u = Array(out.string.utf16)
        }
        let soft = Set(breaks.enumerated().map { $0.offset + $0.element })
        // The lines, and the indent of each: what doesn't fit goes on two letters further in.
        var lines = [0], a = 0
        var styles: [Int: NSParagraphStyle] = [:]
        var run = (from: 0, indent: -1)
        func close(_ at: Int) {
            guard at > run.from, run.indent >= 0 else { return }
            let st = styles[run.indent] ?? style(run.indent, look)
            styles[run.indent] = st
            out.addAttribute(.paragraphStyle, value: st, range: NSRange(location: run.from, length: at - run.from))
        }
        while a < u.count {
            var b = a, indent = 0, begun = false
            while b < u.count, u[b] != 10 {
                if !begun { if u[b] == 32 { indent += 1 } else if u[b] == 9 { indent += 4 - indent % 4 } else { begun = true } }
                b += 1
            }
            indent = min(indent, 16)
            if indent != run.indent { close(a); run = (a, indent) }
            if b < u.count, !soft.contains(b) { lines.append(b + 1) }
            a = b + 1
        }
        close(u.count)
        var at: [Int: FileState] = [:], cuts: Set<Int> = []
        for m in marks {
            if m.state == .deleted { cuts.insert(m.from) } else { for n in m.from..<(m.from + max(1, m.lines ?? 1)) { at[n] = m.state } }
        }
        return CodeSheet(text: text, shown: out, lines: lines, marks: at, cuts: cuts, look: look, diff: diff)
    }

    private static func style(_ indent: Int, _ look: Look) -> NSParagraphStyle {
        let p = NSMutableParagraphStyle()
        p.firstLineHeadIndent = look.gutter
        p.headIndent = look.gutter + CGFloat(indent + 2) * look.char
        p.tabStops = (1...24).map { NSTextTab(textAlignment: .left, location: look.gutter + CGFloat($0 * 4) * look.char) }
        p.defaultTabInterval = 4 * look.char
        p.lineSpacing = 3
        p.lineBreakMode = .byWordWrapping
        return p
    }

    /// How many lines, as an editor counts them: the end of the last one begins none.
    var count: Int { text.hasSuffix("\n") ? lines.count - 1 : lines.count }

    /// The number of the line that begins at or before that place, from 1.
    func number(at place: Int) -> Int {
        var lo = 0, hi = lines.count
        while lo < hi { let m = (lo + hi) / 2; if lines[m] <= place { lo = m + 1 } else { hi = m } }
        return lo
    }

    /// Where a place of the old text is in this one: what's before and after the change stays itself.
    func moved(_ place: Int, from old: CodeSheet) -> Int {
        let a = Array(old.shown.string.utf16), b = Array(shown.string.utf16)
        var head = 0
        while head < min(a.count, b.count), a[head] == b[head] { head += 1 }
        if place <= head { return min(place, b.count) }
        var tail = 0
        while tail < min(a.count, b.count) - head, a[a.count - 1 - tail] == b[b.count - 1 - tail] { tail += 1 }
        if place >= a.count - tail { return place + b.count - a.count }
        return min(place, b.count)
    }
}

extension NSMutableAttributedString {
    /// Without the line ends that aren't in the file.
    func dropPieceEnds() {
        enumerateAttribute(.pieceEnd, in: NSRange(location: 0, length: length), options: .reverse) { v, r, _ in if v != nil { deleteCharacters(in: r) } }
    }
}

private extension NSAttributedString.Key {
    /// A line's end that isn't in the file.
    static let pieceEnd = NSAttributedString.Key("lunokod.pieceEnd")
}

struct CodeView: UIViewRepresentable {
    let sheet: CodeSheet
    /// The file, and what's done with lines of it picked to write about; nil: they can only be copied.
    var path = ""
    var write: ((Quote) -> Void)?
    /// The lines a link led to: gone to once, and lit. nil also while they aren't here yet.
    var lines: ClosedRange<Int>?
    /// The end is near: the next part.
    let more: () -> Void

    func makeCoordinator() -> Holder { Holder() }

    func makeUIView(context: Context) -> CodeTextView {
        let v = CodeTextView(usingTextLayoutManager: true)
        v.isEditable = false
        v.isSelectable = true
        v.alwaysBounceVertical = true
        v.backgroundColor = .clear
        v.tintColor = UIColor(Theme.accent)
        v.indicatorStyle = .white
        v.textContainerInset = UIEdgeInsets(top: 8, left: 0, bottom: 24, right: 10)
        v.textContainer.lineFragmentPadding = 0
        v.accessibilityIdentifier = "file.text"
        v.textLayoutManager?.delegate = context.coordinator
        v.delegate = context.coordinator
        context.coordinator.view = v
        return v
    }

    func updateUIView(_ v: CodeTextView, context: Context) {
        context.coordinator.more = more
        (context.coordinator.path, context.coordinator.write) = (path, write)
        context.coordinator.show(sheet)
        context.coordinator.lead(to: lines)
        let room = context.environment.boxRoom
        if v.contentInset.bottom != room { (v.contentInset.bottom, v.verticalScrollIndicatorInsets.bottom) = (room, room) }
    }

    final class Holder: NSObject, UITextViewDelegate, NSTextLayoutManagerDelegate {
        weak var view: CodeTextView?
        var more: () -> Void = {}
        var path = "", write: ((Quote) -> Void)?
        private(set) var sheet: CodeSheet?
        /// What came while something was selected: shown once it isn't.
        private var waiting: CodeSheet?
        private(set) var lines: ClosedRange<Int>?

        /// The first of them comes a quarter down the screen, once the view has its size.
        func lead(to new: ClosedRange<Int>?) {
            guard let new, new != lines, let v = view else { return }
            lines = new
            v.sized = { [weak self, weak v] in
                guard let self, let v, let sheet else { return }
                go(v, to: sheet.lines[min(new.lowerBound, max(1, sheet.count)) - 1], -v.bounds.height / 4)
            }
            v.setNeedsLayout()
        }

        func show(_ new: CodeSheet) {
            guard let v = view, new.shown !== sheet?.shown else { return }
            guard let old = sheet else {
                sheet = new
                #if DEBUG
                let began = CACurrentMediaTime()
                #endif
                v.attributedText = new.shown
                #if DEBUG
                v.layoutIfNeeded()
                Log.probe("file: shown in \(Int((CACurrentMediaTime() - began) * 1000)) ms")
                #endif
                return
            }
            // The next part: put to the end.
            if new.look == old.look, new.marks == old.marks, new.cuts == old.cuts, new.shown.length > old.shown.length, new.shown.string.hasPrefix(old.shown.string) {
                sheet = new
                let from = old.shown.length
                v.textStorage.append(new.shown.attributedSubstring(from: NSRange(location: from, length: new.shown.length - from)))
                return
            }
            if v.selectedRange.length > 0 { waiting = new; return }
            let top = place(v)
            sheet = new
            v.attributedText = new.shown
            if let top { go(v, to: new.moved(top.at, from: old), top.off) }
        }

        func textView(_ v: UITextView, editMenuForTextIn range: NSRange, suggestedActions: [UIMenuElement]) -> UIMenu? {
            guard let write, let q = sheet?.quote(path, range) else { return nil }
            var all = suggestedActions
            all.insert(UIAction(title: tr("Write about it", "Написать об этом"), image: UIImage(systemName: "square.and.pencil")) { [weak v] _ in
                v?.selectedRange = NSRange(location: 0, length: 0)
                write(q)
            }, at: min(1, all.count))
            return UIMenu(children: all)
        }

        func textViewDidChangeSelection(_ textView: UITextView) {
            guard textView.selectedRange.length == 0, let w = waiting else { return }
            waiting = nil
            DispatchQueue.main.async { self.show(w) }
        }

        #if DEBUG
        func scrollViewWillBeginDragging(_ v: UIScrollView) { Frames.shared.start() }
        func scrollViewDidEndDecelerating(_ v: UIScrollView) { Frames.shared.stop() }
        func scrollViewDidEndDragging(_ v: UIScrollView, willDecelerate d: Bool) { if !d { Frames.shared.stop() } }
        #endif

        func scrollViewDidScroll(_ v: UIScrollView) {
            if v.contentOffset.y + v.bounds.height * 3 > v.contentSize.height { more() }
        }

        /// The line at the top of the screen, and how far it's scrolled past it.
        private func place(_ v: UITextView) -> (at: Int, off: CGFloat)? {
            guard let m = v.textLayoutManager, let c = m.textContentManager else { return nil }
            let y = v.contentOffset.y + v.adjustedContentInset.top - v.textContainerInset.top
            guard y > 1, let f = m.textLayoutFragment(for: CGPoint(x: 1, y: y)) else { return nil }
            return (c.offset(from: c.documentRange.location, to: f.rangeInElement.location), y - f.layoutFragmentFrame.minY)
        }

        private func go(_ v: UITextView, to place: Int, _ off: CGFloat) {
            guard let m = v.textLayoutManager, let c = m.textContentManager, let at = c.location(c.documentRange.location, offsetBy: place) else { return }
            // Only this moves what's drawn along with it: by the offset alone, on an iPad, the lines drawn were those of the first guess, sixty further down.
            v.contentOffset.y = max(0, m.textViewportLayoutController.relocateViewport(to: at))
            v.layoutIfNeeded()
            // Again until it stands still: once the view is there, the lines around are laid out, and the place is known better than from a guess.
            var last: CGFloat?
            for _ in 0..<8 {
                var y: CGFloat?
                m.enumerateTextLayoutFragments(from: at, options: [.ensuresLayout]) { f in y = f.layoutFragmentFrame.minY; return false }
                guard let y, y != last else { return }
                last = y
                v.setContentOffset(CGPoint(x: 0, y: max(-v.adjustedContentInset.top, min(y + off + v.textContainerInset.top - v.adjustedContentInset.top, v.contentSize.height + v.adjustedContentInset.bottom - v.bounds.height))), animated: false)
                v.layoutIfNeeded()
            }
        }

        func textLayoutManager(_ m: NSTextLayoutManager, textLayoutFragmentFor location: any NSTextLocation, in element: NSTextElement) -> NSTextLayoutFragment {
            let f = NumberedLine(textElement: element, range: element.elementRange)
            f.holder = self
            return f
        }
    }
}

/// Copied as plain text: its fonts and colors are only for looking at.
final class CodeTextView: UITextView {
    /// Done once, when it's laid out in its place.
    var sized: (() -> Void)?

    override func layoutSubviews() {
        super.layoutSubviews()
        guard let done = sized, window != nil, bounds.width > 0, bounds.height > 0 else { return }
        sized = nil
        done()
    }

    /// Without the colors: with them the system goes through every colored word of the file, and a file of 6000 lines held VoiceOver
    /// (and the UI tests) for minutes.
    override var accessibilityAttributedValue: NSAttributedString? {
        get { NSAttributedString(string: textStorage.string) }
        set {}
    }
    override var accessibilityValue: String? {
        get { textStorage.string }
        set {}
    }

    override func copy(_ sender: Any?) {
        guard let t = attributedText, selectedRange.length > 0 else { return }
        let part = NSMutableAttributedString(attributedString: t.attributedSubstring(from: selectedRange))
        part.dropPieceEnds()
        UIPasteboard.general.string = part.string
    }
}

/// A line of the file with its number, and a bar where it isn't as in the last commit.
private final class NumberedLine: NSTextLayoutFragment {
    weak var holder: CodeView.Holder?

    /// In a change, and under the lines a link led to, the ground goes from edge to edge.
    private var across: CGFloat { holder?.sheet?.diff == nil && holder?.lines == nil ? holder?.sheet?.look.gutter ?? 0 : max(holder?.view?.bounds.width ?? 0, textLayoutManager?.textContainer?.size.width ?? 0) }

    override var renderingSurfaceBounds: CGRect {
        super.renderingSurfaceBounds.union(CGRect(x: -layoutFragmentFrame.minX, y: 0, width: across, height: layoutFragmentFrame.height))
    }

    private func drawChange(_ line: DiffLine, begins: Bool, _ look: CodeSheet.Look, at point: CGPoint, left: CGFloat, first: NSTextLineFragment, in ctx: CGContext) {
        let color: UIColor? = switch line.kind {
        case .added: UIColor(FileState.added.color)
        case .removed: UIColor(FileState.deleted.color)
        default: nil
        }
        if let ground = color?.withAlphaComponent(0.13) ?? (line.kind == .same ? nil : UIColor(Theme.raised)) {
            ctx.setFillColor(ground.cgColor)
            ctx.fill(CGRect(x: left, y: point.y, width: across, height: layoutFragmentFrame.height))
        }
        guard begins else { return }
        let sign = switch line.kind { case .added: "+"; case .removed: "\u{2212}"; case .gap: "\u{22EF}"; case .same, .note: "" }
        let y = point.y + first.typographicBounds.minY + look.font.ascender - look.small.ascender
        UIGraphicsPushContext(ctx)
        if let n = line.number {
            let word = NSAttributedString(string: String(n), attributes: [.font: look.small, .foregroundColor: color?.withAlphaComponent(0.75) ?? UIColor(Theme.faint)])
            word.draw(at: CGPoint(x: left + look.numbers - word.size().width, y: y))
        }
        NSAttributedString(string: sign, attributes: [.font: look.small, .foregroundColor: color ?? UIColor(Theme.muted)]).draw(at: CGPoint(x: left + look.numbers + 6, y: y))
        UIGraphicsPopContext()
    }

    override func draw(at point: CGPoint, in ctx: CGContext) {
        guard let sheet = holder?.sheet, let c = textLayoutManager?.textContentManager, let first = textLineFragments.first else { return super.draw(at: point, in: ctx) }
        let place = c.offset(from: c.documentRange.location, to: rangeInElement.location)
        let n = sheet.number(at: place), begins = n > 0 && sheet.lines[n - 1] == place
        let left = point.x - layoutFragmentFrame.minX, look = sheet.look
        if let diff = sheet.diff { // its ground goes under the text
            if n > 0, n <= diff.count { drawChange(diff[n - 1], begins: begins, look, at: point, left: left, first: first, in: ctx) }
            return super.draw(at: point, in: ctx)
        }
        if holder?.lines?.contains(n) == true {
            ctx.setFillColor(UIColor(Theme.accent).withAlphaComponent(0.16).cgColor)
            // The file's last line has the empty one after it in its fragment.
            let empty = textLineFragments.count > 1 ? textLineFragments.last.flatMap { $0.characterRange.length == 0 ? $0.typographicBounds.minY : nil } : nil
            ctx.fill(CGRect(x: left, y: point.y, width: across, height: empty ?? layoutFragmentFrame.height))
        }
        super.draw(at: point, in: ctx)
        let state = sheet.marks[n]
        let word = NSAttributedString(string: begins ? String(n) : "", attributes: [.font: look.small, .foregroundColor: state.map { UIColor($0.color).withAlphaComponent(0.75) } ?? UIColor(Theme.faint)])
        let size = word.size()
        UIGraphicsPushContext(ctx)
        word.draw(at: CGPoint(x: left + look.numbers - size.width, y: point.y + first.typographicBounds.minY + look.font.ascender - look.small.ascender))
        UIGraphicsPopContext()
        if let state {
            ctx.setFillColor(UIColor(state.color).withAlphaComponent(0.8).cgColor)
            ctx.fill(CGRect(x: left + look.gutter - 8, y: point.y, width: 2.5, height: layoutFragmentFrame.height))
        }
        if sheet.cuts.contains(n) || n == 1 && sheet.cuts.contains(0) {
            ctx.setFillColor(UIColor(FileState.deleted.color).withAlphaComponent(0.9).cgColor)
            ctx.fill(CGRect(x: left + look.gutter - 12, y: n == 1 && sheet.cuts.contains(0) ? point.y : point.y + layoutFragmentFrame.height - 2, width: 9, height: 2))
        }
    }
}
