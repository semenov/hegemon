import SwiftUI

// A question of the chat's that you haven't answered stays over the field with its buttons, whatever comes into the chat after it
// (hgm-cdvnxa; the user, Dec 26: news took the buttons away, and changed them right under the finger). The Mac keeps the questions
// (backend/open_question.go); with one that doesn't yet, the buttons are under the chat's last word, as before (ItemRow).

struct OpenQuestion: Codable, Equatable, Identifiable, Sendable {
    /// The message it ends.
    var id: String
    var text: String
    var replies: [String]
}

extension ChatModel {
    /// Those to answer, the one to show first. One still being written out comes when it's whole.
    var openQuestions: [OpenQuestion] {
        guard task == nil else { return [] }
        return (meta.questions ?? []).filter { q in
            !answeredHere.contains(q.id) && !(index[q.id].map { boxes[$0].revealing || boxes[$0].item.state == "streaming" } ?? false)
        }
    }

    var shownQuestion: OpenQuestion? {
        let list = openQuestions
        return list.first { $0.id == pickedQuestion } ?? list.first
    }

    /// Its message is the last one in the chat.
    func isInSight(_ q: OpenQuestion) -> Bool { index[q.id].map { isLastWord(boxes[$0]) } ?? false }

    /// Another of them.
    func nextQuestion() {
        let list = openQuestions
        guard let now = shownQuestion, let i = list.firstIndex(of: now) else { return }
        pickedQuestion = list[(i + 1) % list.count].id
    }

    /// Away with it, without an answer.
    func dropQuestion(_ q: OpenQuestion) {
        answeredHere.insert(q.id)
        Task {
            do { try await store?.call("POST", "/api/chats/\(id)/question", body: ["id": q.id], timeout: 40) }
            catch { answeredHere.remove(q.id) }
        }
    }
}

/// Whether the question can be read in the chat itself (hgm-zcywqf; the user, Dec 26, of a chat scrolled up a little: "it's unclear what the question is").
/// Told by its block, the chat and the card as they move, it changes only when the answer does.
@MainActor @Observable
final class QuestionSight {
    /// Not where the chat is scrolled to now.
    private(set) var hidden = false
    /// Not at the chat's end either: too much stands after it. The same wherever the chat is scrolled.
    private(set) var far = false
    /// The card stays without the question's words, though something came after it, while it can be read where the chat is held (ChatHold.swift).
    private(set) var kept = false
    /// The card says the question in a place of its own.
    @ObservationIgnored var said = false
    func keep(_ on: Bool) {
        let k = on && (kept || !said && !hidden)
        if kept != k { kept = k }
    }
    /// How far the card reaches up over the chat, above its own place.
    var rise: CGFloat = 0
    /// Of every question that has a block in the chat (there may be several): where it is on the screen, and where it ends in the chat's column.
    @ObservationIgnored private var rows: [String: CGRect] = [:]
    @ObservationIgnored private var ends: [String: CGFloat] = [:]
    @ObservationIgnored private var asked: String?
    @ObservationIgnored private var top: CGFloat = 0
    @ObservationIgnored private var panel: CGFloat = 0
    @ObservationIgnored private var column: CGFloat = 0

    func at(row id: String, _ frame: CGRect) {
        rows[id] = frame
        if id == asked { look() }
    }
    func at(end id: String, _ y: CGFloat) {
        ends[id] = y
        if id == asked { look() }
    }
    func at(top y: CGFloat) { top = y; look() }
    func at(column height: CGFloat) { column = height; look() }
    /// The card's top without the question's words: they come and go by what's found here.
    func at(panel y: CGFloat, of id: String) { panel = y; asked = id; look() }

    /// A short one is there whole; of a long one a line or two may be under the bar or the card, and it's still clear.
    private func read(_ from: CGFloat, _ to: CGFloat) -> Bool {
        let h = to - from
        return min(to, panel) - max(from, top) >= h - (h > 110 ? h * 0.25 : 2)
    }

    private func look() {
        guard let id = asked, let row = rows[id] else { return set(false, false) }
        let after = max(0, column - (ends[id] ?? column))
        set(!read(row.minY, row.maxY), !read(panel - after - row.height, panel - after))
    }

    private func set(_ h: Bool, _ f: Bool) {
        if hidden != h { hidden = h }
        if h, kept { kept = false }
        if far != f { far = f }
    }
}

extension View {
    /// The question's place in the chat, for `QuestionSight`. With `last`, only the end of what's here: the question isn't set apart in it.
    func question(_ id: String, _ chat: ChatModel, last: Bool = false) -> some View {
        onGeometryChange(for: CGRect.self) {
            let f = $0.frame(in: .global), cut = last ? max(0, f.height - 100) : 0
            return CGRect(x: 0, y: f.minY + cut, width: f.width, height: f.height - cut)
        } action: { chat.sight.at(row: id, $0) }
        .onGeometryChange(for: CGFloat.self) { $0.frame(in: .named(ChatView.column)).maxY } action: { chat.sight.at(end: id, $0) }
    }
}

/// What stands over the open part of the card.
struct OverQuestion: ViewModifier {
    let sight: QuestionSight
    func body(content: Content) -> some View { content.padding(.bottom, sight.rise).animation(.snappy(duration: 0.22), value: sight.rise) }
}

/// Replies in as little height as they can be read in, in columns that fill the whole width: one row if each fits in a line; two or three
/// that don't, side by side in two lines; four, two by two; what's longer still, one under another. No word is broken for it. Never two and one
/// under them: that looked uneven to the user.
/// Not with ViewThatFits: with one beside the chat every change of a text in the chat, each second of a counter too, took 0.75 s (hgm-cwsswm).
struct ReplyGrid: Layout {
    var gap: CGFloat = 8
    /// The width it has in a horizontal scroll view, which offers none: one row there, as long as its words.
    var scrolls: CGFloat? = nil

    /// The least width a reply takes with its longest word whole.
    struct Word: LayoutValueKey { static let defaultValue: CGFloat = 0 }

    private struct Line { var of: Range<Int>; var widths: [CGFloat]; var height: CGFloat }

    private func lines(_ v: Subviews, _ width: CGFloat) -> [Line] {
        let n = v.count, own = v.map { $0.sizeThatFits(.unspecified) }
        guard n > 0, let one = own.map(\.height).max() else { return [] }
        func share(_ k: Int) -> CGFloat { (width - gap * CGFloat(k - 1)) / CGFloat(k) }
        func tall(_ i: Int, _ w: CGFloat) -> CGFloat { v[i].sizeThatFits(ProposedViewSize(width: w, height: nil)).height }
        let sum = own.reduce(0) { $0 + $1.width }, room = width - gap * CGFloat(n - 1)
        if scrolls != nil || sum <= room + 0.5 {
            let w = share(n), alike = own.allSatisfy { $0.width <= w }, more = max(0, room - sum) / CGFloat(n)
            return [Line(of: 0..<n, widths: own.map { alike ? w : $0.width + more }, height: one)]
        }
        let k = n > 3 ? 2 : n, part = share(k)
        if k > 1, v.indices.allSatisfy({ v[$0][Word.self] <= part && tall($0, part) < one * 1.8 }) {
            return stride(from: 0, to: n, by: k).map { a in
                let of = a..<min(a + k, n), w = share(of.count)
                return Line(of: of, widths: of.map { _ in w }, height: of.map { tall($0, w) }.max() ?? one)
            }
        }
        return v.indices.map { Line(of: $0..<$0 + 1, widths: [width], height: tall($0, width)) }
    }

    private func width(_ proposal: ProposedViewSize, _ v: Subviews) -> CGFloat {
        let least = v.reduce(gap * CGFloat(max(0, v.count - 1))) { $0 + $1.sizeThatFits(.unspecified).width }
        return scrolls.map { max($0, least) } ?? proposal.width ?? least
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let w = width(proposal, subviews), all = lines(subviews, w)
        return CGSize(width: w, height: all.reduce(gap * CGFloat(max(0, all.count - 1))) { $0 + $1.height })
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var y = bounds.minY
        for l in lines(subviews, bounds.width) {
            var x = bounds.minX
            for (i, w) in zip(l.of, l.widths) {
                subviews[i].place(at: CGPoint(x: x, y: y), proposal: ProposedViewSize(width: w, height: l.height))
                x += w + gap
            }
            y += l.height + gap
        }
    }
}

/// A reply in the card: quiet, all of them alike, the gradient only a hint at the edge (the user, Dec 27, of four bright ones over the whole width:
/// "looks crooked").
struct CardReply: View {
    let text: String
    var line = false
    static let side: CGFloat = 8

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: 16, style: .continuous)
        Text(text)
            .font(.ui(14.5, .medium)).foregroundStyle(Theme.text)
            .multilineTextAlignment(.center)
            .lineLimit(line ? 1 : nil)
            .padding(.horizontal, Self.side).padding(.vertical, 9)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Theme.raised, in: shape)
            .overlay(shape.strokeBorder(Theme.aurora.opacity(0.45)))
            .contentShape(shape)
    }

    /// With its longest word whole.
    static func least(_ text: String) -> CGFloat {
        let font = Fonts.ui(14.5, .medium)
        return (text.split(separator: " ").map { (String($0) as NSString).size(withAttributes: [.font: font]).width }.max() ?? 0).rounded(.up) + 2 * side + 1
    }
}

/// One card on the field: the question and its buttons. The buttons stay where they are, whatever comes and wherever the chat is scrolled. While
/// the question can be read in the chat its words aren't said twice; scrolled out of sight they come out of the card's top, over the chat, so that
/// nothing in it moves. They have a place of their own once the question can't be read at the chat's end either.
struct QuestionPanel: View {
    let chat: ChatModel
    let question: OpenQuestion
    /// The keyboard is up: one line of each.
    var compact = false
    /// Something else stands right over the card.
    var crowded = false
    let answer: (String) -> Void

    @State private var whole = false
    /// When the buttons became what they are: a tap meant for the ones before doesn't count.
    @State private var since = Date.now
    @State private var width: CGFloat = 0
    @State private var wordsHeight: CGFloat = 0

    var body: some View {
        let count = chat.openQuestions.count
        let own = (count > 1 || !chat.isInSight(question) || chat.sight.far) && !chat.sight.kept
        let up = !own && chat.sight.hidden && !crowded
        VStack(spacing: 0) {
            if own { words(count).transition(.opacity) }
            buttons.padding(10)
                .onGeometryChange(for: CGFloat.self) { $0.frame(in: .global).minY } action: { chat.sight.at(panel: $0, of: question.id) }
        }
        .background(alignment: .bottom) {
            RoundedRectangle(cornerRadius: 26, style: .continuous).fill(Theme.surface)
                .overlay(RoundedRectangle(cornerRadius: 26, style: .continuous).strokeBorder(Theme.line))
                .shadow(color: .black.opacity(up ? 0.4 : 0), radius: 14)
                .padding(.top, up ? -wordsHeight : 0)
        }
        .overlay(alignment: .top) {
            // No height of its own: the words stand on the card's edge.
            ZStack {
                if up {
                    words(count)
                        .fixedSize(horizontal: false, vertical: true)
                        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { wordsHeight = $0 }
                        .transition(.opacity)
                }
            }
            .frame(height: 0, alignment: .bottom)
        }
        .animation(.snappy(duration: 0.22), value: up)
        .animation(.snappy(duration: 0.22), value: wordsHeight)
        .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { width = $0 }
        .onChange(of: up ? wordsHeight : 0, initial: true) { chat.sight.rise = $1 }
        .onChange(of: own, initial: true) { chat.sight.said = $1 }
        .onDisappear { chat.sight.rise = 0 }
        .padding(.bottom, 8)
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { chat.place.card = $0 }
        .onChange(of: question.replies) { since = .now }
        .onChange(of: question.id) {
            whole = false
            chat.sight.at(panel: .infinity, of: question.id)
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("question.panel")
    }

    @ViewBuilder private var buttons: some View {
        if compact {
            ScrollView(.horizontal, showsIndicators: false) { ReplyGrid(scrolls: max(0, width - 20)) { each } }
                .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
                .mask(RoundedRectangle(cornerRadius: 16, style: .continuous))
        } else {
            ReplyGrid { each }
        }
    }

    private var each: some View {
        ForEach(question.replies, id: \.self) { reply in
            Button {
                guard Date.now.timeIntervalSince(since) > 0.6 else { return }
                answer(reply)
            } label: { CardReply(text: reply, line: compact) }
                .buttonStyle(.plain)
                .layoutValue(key: ReplyGrid.Word.self, value: CardReply.least(reply))
                .accessibilityIdentifier("reply.\(reply)")
        }
    }

    /// Of several sentences too long to be shown whole, those from the one that asks on: the last with a question mark, else the last. From its
    /// beginning, whatever is cut at the end: the end alone was a scrap that said nothing (the user, Dec 27).
    static func asking(_ text: String, _ most: Int) -> String {
        guard text.count > most else { return text }
        var parts: [Substring] = []
        text.enumerateSubstrings(in: text.startIndex..., options: [.bySentences, .substringNotRequired]) { _, r, _, _ in parts.append(text[r]) }
        guard parts.count > 1 else { return text }
        var i = parts.lastIndex { $0.contains("?") } ?? parts.count - 1
        while i > 0, parts[(i - 1)...].reduce(0, { $0 + $1.count }) <= most { i -= 1 }
        return parts[i...].joined().trimmingCharacters(in: .whitespacesAndNewlines)
    }

    private func words(_ count: Int) -> some View {
        HStack(alignment: .top, spacing: 4) {
            Button { withAnimation(.snappy(duration: 0.25)) { whole.toggle() } } label: {
                Text(MD.inline(whole ? question.text : Self.asking(question.text, compact ? (width > 520 ? 90 : 36) : width > 520 ? 160 : 70), codeSize: 14))
                    .font(.ui(15, .medium)).foregroundStyle(Theme.text)
                    .multilineTextAlignment(.leading)
                    .lineLimit(whole ? 14 : compact ? 1 : 2)
                    .padding(.leading, 12)
                    .overlay(alignment: .leading) { Capsule().fill(Theme.aurora).frame(width: 3) }
                    .padding(.top, 12).padding(.bottom, 2)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("question.text")
            if count > 1 {
                let n = (chat.openQuestions.firstIndex(of: question) ?? 0) + 1
                Button {
                    Haptics.tap()
                    withAnimation(.snappy(duration: 0.25)) { chat.nextQuestion() }
                } label: {
                    HStack(spacing: 4) {
                        Text(tr("\(n) of \(count)", "\(n) из \(count)")).monospacedDigit()
                        Image(systemName: "chevron.right").font(.ui(11, .semibold))
                    }
                    .font(.ui(13, .medium)).foregroundStyle(Theme.violet)
                    .padding(.horizontal, 8).frame(height: 42)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .fixedSize()
                .accessibilityLabel(tr("Next question, \(n) of \(count)", "Следующий вопрос, \(n) из \(count)"))
                .accessibilityIdentifier("question.next")
            }
            Button {
                Haptics.tap()
                withAnimation(.snappy(duration: 0.25)) { chat.dropQuestion(question) }
            } label: {
                Image(systemName: "xmark").font(.ui(13, .semibold)).foregroundStyle(Theme.muted)
                    .frame(width: 40, height: 42)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(tr("Leave the question unanswered", "Оставить вопрос без ответа"))
            .accessibilityIdentifier("question.close")
        }
        .padding(.leading, 16).padding(.trailing, 4)
    }
}
