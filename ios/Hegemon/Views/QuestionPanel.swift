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

    /// And it stands at the very end, right over the buttons: no card or notice after it either.
    func endsWith(_ q: OpenQuestion) -> Bool {
        guard let i = index[q.id] else { return false }
        return boxes[(i + 1)...].allSatisfy { $0.item.parent != nil || $0.item.kind == "turn" && $0.item.error == nil }
    }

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

/// Whether the question can be read in the chat itself, right now (hgm-zcywqf; the user, Dec 26, of a chat scrolled up a little: "it's unclear what the question is").
/// Told by the row and by the panel as they move, it changes only when the answer does.
@MainActor @Observable
final class QuestionSight {
    private(set) var hidden = false
    /// How far the card reaches up over the chat, above its own place.
    var rise: CGFloat = 0
    /// Of every question that has a block in the chat: there may be several.
    @ObservationIgnored private var rows: [String: CGRect] = [:]
    @ObservationIgnored private var asked: String?
    @ObservationIgnored private var top: CGFloat = 0
    @ObservationIgnored private var panel: CGFloat = 0

    func at(row id: String, _ frame: CGRect) {
        rows[id] = frame
        if id == asked { look() }
    }
    func at(top y: CGFloat) { top = y; look() }
    func at(panel y: CGFloat, of id: String) { panel = y; asked = id; look() }

    private func look() {
        guard let row = asked.flatMap({ rows[$0] }) else { return set(false) }
        // Its end is what asks: a long one may reach under the bar.
        set(row.maxY > panel + 1 || row.minY < top - 1 && row.maxY < top + 120)
    }

    private func set(_ v: Bool) { if hidden != v { hidden = v } }
}

extension View {
    /// The question's place in the chat, for `QuestionSight`.
    func question(_ id: String, _ chat: ChatModel) -> some View {
        onGeometryChange(for: CGRect.self) { $0.frame(in: .global) } action: { chat.sight.at(row: id, $0) }
    }
}

/// What stands over the open part of the card.
struct OverQuestion: ViewModifier {
    let sight: QuestionSight
    func body(content: Content) -> some View { content.padding(.bottom, sight.rise).animation(.snappy(duration: 0.22), value: sight.rise) }
}

/// Buttons in one row over the whole width when they fit: all alike if the longest fits so, else each by its words, so that none is cut or
/// wrapped. When they don't, one per row, all of a width; with `scrolls`, the row is as long as its words.
/// Not with ViewThatFits: with one beside the chat every change of a text in the chat, each second of a counter too, took 0.75 s (hgm-cwsswm).
struct ReplyRow: Layout {
    var spacing: CGFloat = 8
    var between: CGFloat = 6
    /// The width it has in a horizontal scroll view, which offers none.
    var scrolls: CGFloat? = nil

    private func least(_ own: [CGSize]) -> CGFloat { own.reduce(0) { $0 + $1.width } + spacing * CGFloat(max(0, own.count - 1)) }
    private func inRow(_ own: [CGSize], _ width: CGFloat) -> Bool { scrolls != nil || own.count < 2 || least(own) <= width + 0.5 }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let own = subviews.map { $0.sizeThatFits(.unspecified) }
        let width = scrolls.map { max($0, least(own)) } ?? proposal.width ?? least(own)
        if inRow(own, width) {
            let one = own.count == 1 && scrolls == nil
            return CGSize(width: width, height: one ? subviews[0].sizeThatFits(ProposedViewSize(width: width, height: nil)).height : own.map(\.height).max() ?? 0)
        }
        let heights = subviews.map { $0.sizeThatFits(ProposedViewSize(width: width, height: nil)).height }
        return CGSize(width: width, height: heights.reduce(0, +) + between * CGFloat(heights.count - 1))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard !subviews.isEmpty else { return }
        let own = subviews.map { $0.sizeThatFits(.unspecified) }
        guard inRow(own, bounds.width) else {
            var y = bounds.minY
            for v in subviews {
                let h = v.sizeThatFits(ProposedViewSize(width: bounds.width, height: nil)).height
                v.place(at: CGPoint(x: bounds.minX, y: y), proposal: ProposedViewSize(width: bounds.width, height: h))
                y += h + between
            }
            return
        }
        let n = CGFloat(own.count), room = bounds.width - spacing * (n - 1)
        let alike = (own.map(\.width).max() ?? 0) * n <= room
        let more = (room - own.reduce(0) { $0 + $1.width }) / n
        var x = bounds.minX
        for (i, v) in subviews.enumerated() {
            let w = alike || n == 1 ? room / n : own[i].width + more
            v.place(at: CGPoint(x: x, y: bounds.minY), proposal: ProposedViewSize(width: w, height: bounds.height))
            x += w + spacing
        }
    }
}

/// One card on the field: the question and its buttons. The buttons stay where they are, whatever comes and wherever the chat is scrolled. At the
/// chat's end, with the question right above, its words aren't said twice; scrolled out of sight they come out of the card's top, over the chat,
/// so that nothing in it moves. Once something stands after the question, they have a place of their own.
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
        let own = count > 1 || !chat.endsWith(question)
        let up = !own && chat.sight.hidden && !crowded
        VStack(spacing: 0) {
            if own { words(count).transition(.opacity) }
            buttons.padding(10)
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
        .onGeometryChange(for: CGFloat.self) { $0.frame(in: .global).minY } action: { chat.sight.at(panel: $0, of: question.id) }
        .onChange(of: up ? wordsHeight : 0, initial: true) { chat.sight.rise = $1 }
        .onDisappear { chat.sight.rise = 0 }
        .padding(.bottom, 8)
        .onChange(of: question.replies) { since = .now }
        .onChange(of: question.id) {
            whole = false
            chat.sight.at(panel: .infinity, of: question.id)
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("question.panel")
    }

    /// All in one row when they fit, else one per row, all of a width: two in a row and one under looked uneven (the user).
    @ViewBuilder private var buttons: some View {
        if compact {
            ScrollView(.horizontal, showsIndicators: false) { ReplyRow(scrolls: max(0, width - 20)) { each } }
                .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
                .scrollClipDisabled()
                .mask(RoundedRectangle(cornerRadius: 18, style: .continuous).padding(.vertical, -20))
        } else {
            ReplyRow { each }
        }
    }

    private var each: some View {
        ForEach(question.replies, id: \.self) { reply in
            Button {
                guard Date.now.timeIntervalSince(since) > 0.6 else { return }
                answer(reply)
            } label: { ReplyLabel(text: reply, fills: true).lineLimit(compact ? 1 : nil) }
                .buttonStyle(.plain)
                .accessibilityIdentifier("reply.\(reply)")
        }
    }

    /// What's asked stands at the end of a long one: its last sentences, as many as fit, or the end of the last one.
    static func ending(_ text: String, _ most: Int) -> String {
        guard text.count > most else { return text }
        var parts: [Substring] = []
        text.enumerateSubstrings(in: text.startIndex..., options: [.bySentences, .substringNotRequired]) { _, r, _, _ in parts.append(text[r]) }
        guard var last = parts.popLast().map(String.init) else { return text }
        while let p = parts.last, last.count + p.count <= most { last = p + last; parts.removeLast() }
        if last.count > most {
            let end = last.suffix(most)
            last = String(end.firstIndex(of: " ").map { end[end.index(after: $0)...] } ?? end)
        } else if parts.isEmpty { return text }
        return "… " + last
    }

    private func words(_ count: Int) -> some View {
        HStack(alignment: .top, spacing: 4) {
            Button { withAnimation(.snappy(duration: 0.25)) { whole.toggle() } } label: {
                Text(MD.inline(whole ? question.text : Self.ending(question.text, compact ? (width > 520 ? 90 : 36) : width > 520 ? 170 : 80), codeSize: 14))
                    .font(.ui(15, .medium)).foregroundStyle(Theme.text)
                    .multilineTextAlignment(.leading)
                    .lineLimit(whole ? 14 : compact ? 1 : 3)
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
