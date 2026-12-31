import SwiftUI
import UIKit

/// A place that's answered: words of a message, or lines of a file. In what's sent, and in the draft, it's plain Markdown before the user's words (lines
/// with "> "), so nothing but the box and the bubble has to know of it (docs/chat-ui.md, Replying to a place).
struct Quote: Equatable, Sendable {
    /// Without the "> ".
    let body: String

    init(_ body: String) { self.body = body }

    /// Code, with where it stands: "ios/App.swift:12-14".
    init(code: String, lang: String = "", place: String? = nil, note: String = "") {
        let run = code.split(whereSeparator: { $0 != "`" }).map(\.count).max() ?? 0
        let fence = String(repeating: "`", count: max(3, run + 1))
        body = (place.map { "`\($0)`" + (note.isEmpty ? "" : " (\(note))") + "\n" } ?? "") + fence + lang + "\n" + code + "\n" + fence
    }

    /// Selected words, as they'd be copied.
    init?(selected: NSAttributedString) {
        let s = Clipboard.render(selected).plain.replacingOccurrences(of: "\u{2028}", with: "\n").replacingOccurrences(of: "\u{FFFC}", with: "")
            .trimmingCharacters(in: .whitespacesAndNewlines)
        guard !s.isEmpty else { return nil }
        self.init(s)
    }

    /// The code in it and where it stands, if it's code.
    var code: (place: String?, text: String)? {
        var lines = body.components(separatedBy: "\n")
        var place: String?
        if lines.count > 2, lines[0].hasPrefix("`"), MD.Fence(lines[0]) == nil { place = lines.removeFirst().replacingOccurrences(of: "`", with: "") }
        guard lines.count > 1, let f = MD.Fence(lines[0]), f.ends(lines.last!) else { return nil }
        return (place, lines.dropFirst().dropLast().joined(separator: "\n"))
    }

    private var marked: String { body.components(separatedBy: "\n").map { $0.isEmpty ? ">" : "> " + $0 }.joined(separator: "\n") }

    static func join(_ quotes: [Quote], _ words: String) -> String {
        guard !quotes.isEmpty else { return words }
        return quotes.map(\.marked).joined(separator: "\n\n") + (words.isEmpty ? "" : "\n\n" + words)
    }

    /// The quotes a text begins with, and the rest. Only when `join` gives the very same text: nothing typed changes by being read.
    static func split(_ text: String) -> (quotes: [Quote], words: String) {
        guard text.hasPrefix(">") else { return ([], text) }
        let lines = text.components(separatedBy: "\n")
        var out: [Quote] = [], i = 0
        while i < lines.count, lines[i].hasPrefix(">") {
            var body: [Substring] = []
            while i < lines.count, lines[i].hasPrefix(">") {
                body.append(lines[i].dropFirst(lines[i].hasPrefix("> ") ? 2 : 1))
                i += 1
            }
            out.append(Quote(body.joined(separator: "\n")))
            guard i < lines.count else { break }
            guard lines[i].isEmpty else { return ([], text) }
            i += 1
        }
        let words = lines[min(i, lines.count)...].joined(separator: "\n")
        return join(out, words) == text ? (out, words) : ([], text)
    }

    /// Two texts in one box: the quotes of both, then the words of both.
    static func together(_ a: String, _ b: String) -> String {
        let (a, b) = (split(a), split(b))
        return join(a.quotes + b.quotes.filter { !a.quotes.contains($0) }, [a.words, b.words].filter { !$0.isEmpty }.joined(separator: "\n\n"))
    }
}

extension Drafts {
    /// The box that is to get the keyboard once it's on the screen.
    static var wanted: String?

    /// Puts a quote over what's typed in that box.
    static func quote(_ q: Quote, in id: String) {
        var (quotes, words) = Quote.split(text(id) ?? "")
        if !quotes.contains(q) { quotes.append(q) }
        keep(Quote.join(quotes, words), for: id)
        wanted = id
        Haptics.tap()
        NotificationCenter.default.post(name: changed, object: id)
    }
}

extension EnvironmentValues {
    /// The box (`Composer.draftKey`) that a reply to a place in this text goes to; nil: there's none.
    @Entry var replyBox: String? = nil
}

extension View {
    /// The scroll of a conversation: a reply to a place in it goes to that box, and scrolling puts the keyboard away. One modifier, since the chats' bodies are at
    /// the edge of what the compiler takes. `elsewhere`: the box is on another screen, which this opens.
    func repliesGo(to box: String?, elsewhere: (() -> Void)? = nil) -> some View { modifier(RepliesGo(box: box, elsewhere: elsewhere)) }
}

private struct RepliesGo: ViewModifier {
    let box: String?
    let elsewhere: (() -> Void)?

    func body(content: Content) -> some View {
        content
            .scrollDismissesKeyboard(.immediately)
            .environment(\.replyBox, box)
            .onReceive(NotificationCenter.default.publisher(for: Drafts.changed)) { n in
                if let elsewhere, let box, n.object as? String == box, Drafts.wanted == box { elsewhere() }
            }
    }
}

/// "Reply" in the menu of selected text.
@MainActor func replyAction(_ box: String, _ quote: Quote, _ view: UITextView) -> UIAction {
    UIAction(title: tr("Reply", "Ответить"), image: UIImage(systemName: "arrowshape.turn.up.left")) { [weak view] _ in
        view?.selectedRange = NSRange(location: 0, length: 0)
        Drafts.quote(quote, in: box)
    }
}

/// A quote as it looks in the box and in the message sent.
struct QuoteView: View {
    let quote: Quote
    var lines = 3

    var body: some View {
        VStack(alignment: .leading, spacing: 3) {
            if let p = quote.sitePlace {
                Text(p.address).font(.code(12, .medium)).foregroundStyle(Theme.violet).lineLimit(1).truncationMode(.middle)
                Text(p.selector).font(.code(12)).foregroundStyle(Theme.muted).lineLimit(lines > 5 ? 8 : 1).truncationMode(.head)
                if lines > 5 { Text(quote.body.components(separatedBy: "\n")[3]).font(.code(12)).foregroundStyle(Theme.muted).multilineTextAlignment(.leading) }
            } else if let c = quote.code {
                if let p = c.place { Text(p).font(.code(12, .medium)).foregroundStyle(Theme.violet).lineLimit(1).truncationMode(.head) }
                Text(c.text).font(.code(12)).foregroundStyle(Theme.muted).lineLimit(lines).multilineTextAlignment(.leading)
            } else {
                Text(quote.body).font(.ui(14.5)).foregroundStyle(Theme.muted).lineLimit(lines).multilineTextAlignment(.leading)
            }
        }
        .padding(.leading, 11)
        .overlay(alignment: .leading) { Capsule().fill(Theme.violet).frame(width: 3) }
        .accessibilityElement(children: .combine)
    }
}

/// The quotes over the words, in the composer.
struct QuotesOver: View {
    let quotes: [Quote]
    let remove: (Int) -> Void

    var body: some View {
        if quotes.count > 3 { ScrollView { rows }.frame(height: 190) } else { rows }
    }

    private var rows: some View {
        VStack(alignment: .leading, spacing: 8) {
            ForEach(quotes.indices, id: \.self) { i in
                HStack(alignment: .top, spacing: 4) {
                    QuoteView(quote: quotes[i], lines: quotes.count > 1 ? 2 : 3)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .accessibilityIdentifier("composer.quote")
                    Button { Haptics.tap(); remove(i) } label: {
                        Image(systemName: "xmark").font(.ui(12, .semibold)).foregroundStyle(Theme.muted)
                            .frame(width: 36, height: 32).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(tr("Remove the quote", "Убрать цитату"))
                    .accessibilityIdentifier("composer.unquote")
                }
            }
        }
        .padding(.leading, 10).padding(.top, 8).padding(.bottom, 4)
    }
}

/// The user's words with what they answer over them; a long quote opens by a tap.
struct SaidWords: View {
    let text: String
    @State private var whole = false

    var body: some View {
        let (quotes, words) = Quote.split(text)
        if quotes.isEmpty { SelectableText(text: text, size: 16.5, spacing: 3) } else {
            VStack(alignment: .leading, spacing: 9) {
                ForEach(quotes.indices, id: \.self) { i in
                    QuoteView(quote: quotes[i], lines: whole ? 400 : 5)
                        .contentShape(Rectangle())
                        .onTapGesture { withAnimation(.snappy) { whole.toggle() } }
                        .accessibilityIdentifier("message.quote")
                }
                if !words.isEmpty { SelectableText(text: words, size: 16.5, spacing: 3) }
            }
        }
    }
}

/// Lines of a file to be written about.
extension CodeSheet {
    /// The whole lines that selection touches, with their numbers. Of a change: with + and −, and nothing for a gap between its pieces.
    func quote(_ path: String, _ r: NSRange) -> Quote? {
        guard r.length > 0, NSMaxRange(r) <= shown.length else { return nil }
        let from = max(1, number(at: r.location)), to = max(from, number(at: NSMaxRange(r) - 1))
        var picked = Array(from...to)
        func isCode(_ n: Int) -> Bool { diff.map { n <= $0.count && ![.gap, .note].contains($0[n - 1].kind) } ?? true }
        while let l = picked.last, !isCode(l) { picked.removeLast() }
        while let f = picked.first, !isCode(f) { picked.removeFirst() }
        guard let first = picked.first, let last = picked.last else { return nil }
        let kinds = diff.map { d in picked.map { d[$0 - 1].kind } } ?? []
        let changed = kinds.contains(.added) || kinds.contains(.removed)
        // As much as shows the place: the agent has the file itself.
        var out: [String] = [], room = 8000, cut = false
        for n in picked {
            guard out.count < 200, room > 0 else { cut = true; break }
            var l = line(n)
            if l.count > room { l = String(l.prefix(room)); cut = true }
            room -= l.count + 1
            guard let d = diff?[n - 1], changed else { out.append(isCode(n) ? l : "…"); continue }
            let shown = switch d.kind { case .added: "+" + l; case .removed: "-" + l; case .same: " " + l; case .gap, .note: "@@" }
            out.append(shown)
        }
        if cut { out.append("…") }
        guard out.contains(where: { $0.contains { !$0.isWhitespace } }) else { return nil }
        var numbers = (first, last), gone = false
        if let diff {
            let there = picked.filter { [.same, .added].contains(diff[$0 - 1].kind) }.compactMap { diff[$0 - 1].number }
            let was = picked.filter { diff[$0 - 1].kind == .removed }.compactMap { diff[$0 - 1].number }
            gone = there.isEmpty
            let all = gone ? was : there
            guard let a = all.first, let b = all.last else { return nil }
            numbers = (a, b)
        }
        let place = path + ":\(numbers.0)" + (numbers.1 > numbers.0 ? "-\(numbers.1)" : "")
        return Quote(code: out.joined(separator: "\n"), lang: changed ? "diff" : (path as NSString).pathExtension.lowercased(), place: place,
                     note: gone ? tr("taken out, by the old numbers", "убрано, номера прежние") : "")
    }

    /// A line as it is in the file, from 1.
    private func line(_ n: Int) -> String {
        let begin = lines[n - 1], end = n < lines.count ? lines[n] - 1 : shown.length
        guard end > begin else { return "" }
        let part = NSMutableAttributedString(attributedString: shown.attributedSubstring(from: NSRange(location: begin, length: end - begin)))
        part.dropPieceEnds()
        return part.string
    }
}

/// The box at the foot of a page with code, once lines are picked there to write about, or something unsent is left from before.
struct WritesAbout: ViewModifier {
    let project: String, agent: Engine, chat: String, box: String
    let words: String
    /// What the page says once it has gone.
    let went: String
    @Binding var on: Bool
    let send: (String, Enclosed) async -> String?
    /// How high the box stands, with the keyboard: what's under it can be scrolled out.
    @State private var room: CGFloat = 0
    @State private var said = false
    @State private var error: String?

    func body(content: Content) -> some View {
        let key = Composer.draftKey(Computers.shared.current.mac?.id, box)
        content
            .environment(\.boxRoom, on ? room : 0)
            .contentMargins(.bottom, on ? room : 0, for: .scrollContent)
            // Over the page, not a `safeAreaInset`: with a UITextView under it that took the page 38 pt up beneath the bar once the keyboard was there.
            .overlay(alignment: .bottom) {
                if on {
                    Composer(project: project, agent: agent, chatID: chat, busy: false, onSend: { text, images, files, secrets in
                        go(text, Enclosed(images: images, files: files, secrets: secrets), key)
                    }, draftID: box, placeholderText: words, onEmpty: { withAnimation(.snappy) { on = false } })
                        .readable()
                        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { room = $0 }
                        .transition(.move(edge: .bottom).combined(with: .opacity))
                }
            }
            .ignoresSafeArea(.keyboard, edges: .bottom)
            .overlay(alignment: .bottom) { if said { PageNote(text: went, icon: "checkmark").accessibilityIdentifier("about.sent") } }
            .onAppear { if Drafts.text(key) != nil || !Drafts.enclosed(key).isEmpty { on = true } }
            .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) { Button("OK") {} } message: { Text(error ?? "") }
    }

    private func go(_ text: String, _ with: Enclosed, _ key: String) {
        withAnimation(.snappy) { on = false }
        Task {
            if let e = await Drafts.send(text, with, from: key, by: { await send(text, with) }) {
                error = e
                withAnimation(.snappy) { on = true } // it's back in the box
                return
            }
            withAnimation { said = true }
            try? await Task.sleep(for: .seconds(2.5))
            withAnimation { said = false }
        }
    }
}

/// A few words at a page's foot, for a moment.
struct PageNote: View {
    let text: String, icon: String
    var body: some View {
        Label(text, systemImage: icon)
            .font(.ui(13.5, .medium)).foregroundStyle(Theme.text)
            .padding(.horizontal, 16).frame(height: 38)
            .background(Theme.raised, in: Capsule()).overlay(Capsule().strokeBorder(Theme.line))
            .padding(.bottom, 26).transition(.opacity).allowsHitTesting(false)
    }
}

extension EnvironmentValues {
    /// What the box over a page of code covers of it (`WritesAbout`).
    @Entry var boxRoom: CGFloat = 0
}
