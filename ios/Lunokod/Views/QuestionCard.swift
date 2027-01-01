import SwiftUI

// A question of the chat's is a card right in the feed, where it was asked (hgm-bhm8v2; the user, Dec 27: "show these questions as cards inside the
// chat simply… below a little button \"questions\""). Until then its buttons were a card pinned over the field (hgm-cdvnxa). The computer keeps the
// questions (backend/open_question.go), so whatever comes into the chat after one, its buttons stay; the way to them from anywhere is
// "Questions" by the field and the inbox. With a server that doesn't keep them the buttons are under the chat's last word (QuestionBlock).

struct OpenQuestion: Codable, Equatable, Identifiable, Sendable {
    /// The message it ends.
    var id: String
    var text: String
    var replies: [String]
    var brief: Brief?
    var pictures: [QuestionPicture]?
}

extension ChatModel {
    /// Those still to answer.
    var openQuestions: [OpenQuestion] {
        guard task == nil else { return [] }
        return (meta.questions ?? []).filter { !answeredHere.contains($0.id) }
    }

    /// Its message is the last one in the chat.
    func isInSight(_ q: OpenQuestion) -> Bool { index[q.id].map { isLastWord(boxes[$0]) } ?? false }

    /// Away with it, without an answer.
    func dropQuestion(_ q: OpenQuestion) {
        answeredHere.insert(q.id)
        Task {
            do { try await store?.call("POST", "/api/chats/\(id)/question", body: ["id": q.id], timeout: 40) }
            catch { answeredHere.remove(q.id) }
        }
    }

    /// The line of the inbox about an item of this chat.
    func entry(of item: String) -> InboxEntry? { store?.inbox?.open.first { $0.chat == id && $0.item == item } }
}

/// Replies in as little height as they can be read in, in columns that fill the whole width: one row if each fits in a line; two or three
/// that don't, side by side in two lines; four, two by two; what's longer still, one under another. No word is broken for it. Never two and one
/// under them: that looked uneven to the user.
/// Not with ViewThatFits: with one beside the chat every change of a text in the chat, each second of a counter too, took 0.75 s (hgm-cwsswm).
struct ReplyGrid: Layout {
    var gap: CGFloat = 8

    /// The least width a reply takes with its longest word whole.
    struct Word: LayoutValueKey { static let defaultValue: CGFloat = 0 }

    private struct Line { var of: Range<Int>; var widths: [CGFloat]; var height: CGFloat }

    private func lines(_ v: Subviews, _ width: CGFloat) -> [Line] {
        let n = v.count, own = v.map { $0.sizeThatFits(.unspecified) }
        guard n > 0, let one = own.map(\.height).max() else { return [] }
        func share(_ k: Int) -> CGFloat { (width - gap * CGFloat(k - 1)) / CGFloat(k) }
        func tall(_ i: Int, _ w: CGFloat) -> CGFloat { v[i].sizeThatFits(ProposedViewSize(width: w, height: nil)).height }
        let sum = own.reduce(0) { $0 + $1.width }, room = width - gap * CGFloat(n - 1)
        if sum <= room + 0.5 {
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
        return proposal.width ?? least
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
    var on = true
    static let side: CGFloat = 8

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: 16, style: .continuous)
        Text(text)
            .font(.ui(14.5, .medium)).foregroundStyle(on ? Theme.text : Theme.faint)
            .multilineTextAlignment(.center)
            .padding(.horizontal, Self.side).padding(.vertical, 9)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Theme.raised, in: shape)
            .overlay(shape.strokeBorder(Theme.aurora.opacity(on ? 0.45 : 0.12)))
            .contentShape(shape)
    }

    /// With its longest word whole.
    static func least(_ text: String) -> CGFloat {
        let font = Fonts.ui(14.5, .medium)
        return (text.split(separator: " ").map { (String($0) as NSString).size(withAttributes: [.font: font]).width }.max() ?? 0).rounded(.up) + 2 * side + 1
    }
}

/// The question in the feed: its words, its answers, and the way to talk it over.
struct QuestionCard: View {
    enum Stand {
        /// Being written, or its turn goes on: the buttons can't be pressed yet.
        case coming
        case open(OpenQuestion)
        /// It went by itself while the chat is on the screen: as high as it was, so that nothing moves.
        case gone
        /// Answered in the task it was about.
        case settled
    }
    let id: String
    let question: String
    let replies: [String]
    let stand: Stand
    let chat: ChatModel
    /// When the buttons became what they are: a tap meant for what was there before doesn't count.
    @State private var since = Date.now

    /// Its pictures, also once it's gone by itself.
    @State private var had: [QuestionPicture] = []

    private var open: OpenQuestion? { if case .open(let q) = stand { q } else { nil } }

    var body: some View {
        let e = open == nil ? nil : chat.entry(of: id), pictures = open.map { $0.pictures ?? [] } ?? had
        VStack(alignment: .leading, spacing: 12) {
            HStack(alignment: .top, spacing: 6) {
                RichQuestion(text: question)
                    .frame(maxWidth: .infinity, alignment: .leading)
                if let q = open {
                    Button {
                        Haptics.tap()
                        withAnimation(.snappy(duration: 0.25)) { chat.dropQuestion(q) }
                    } label: {
                        Image(systemName: "xmark").font(.ui(12.5, .semibold)).foregroundStyle(Theme.faint)
                            .frame(width: 34, height: 34).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .padding(.top, -8).padding(.trailing, -8)
                    .accessibilityLabel(tr("Leave the question unanswered", "Оставить вопрос без ответа"))
                    .accessibilityIdentifier("question.close")
                }
            }
            SharedPictures(entry: "q/\(chat.id)/\(id)", list: pictures.filter { $0.reply == nil && $0.inText != true })
            if !replies.isEmpty {
                PictureReplies(entry: "q/\(chat.id)/\(id)", pictures: pictures, replies: replies, on: open != nil) { r in
                    guard let q = open, Date.now.timeIntervalSince(since) > 0.6 else { return }
                    withAnimation(.smooth(duration: 0.3)) { chat.send(r, images: [], answers: q) }
                }
            }
            footer(e)
        }
        .padding(14)
        .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(open == nil ? AnyShapeStyle(Theme.line) : AnyShapeStyle(Theme.attention.opacity(0.45))))
        .onChange(of: replies) { since = .now }
        .onChange(of: open != nil) { since = .now }
        .onChange(of: open?.pictures, initial: true) { _, now in
            guard let now, now != had else { return }
            (had, since) = (now, .now)
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier(open == nil ? "question.past" : "question.card")
    }

    /// One line, always there: what comes and goes in it moves nothing.
    private func footer(_ e: InboxEntry?) -> some View {
        HStack(spacing: 8) {
            switch stand {
            case .open where chat.store?.inbox != nil:
                DiscussLink(comments: e?.comments ?? 0, busy: e?.busy == true) { chat.tappedEntry = e?.id ?? "q/\(chat.id)/\(id)" }
            case .settled:
                Label(tr("Answered in the task", "Отвечено в задаче"), systemImage: "checkmark").font(.ui(13.5)).foregroundStyle(Theme.muted)
                    .accessibilityElement(children: .ignore).accessibilityLabel(tr("Answered in the task", "Отвечено в задаче"))
                    .accessibilityIdentifier("reply.settled")
            case .gone:
                Label(tr("Not waiting for an answer any more", "Ответ больше не нужен"), systemImage: "minus").font(.ui(13.5)).foregroundStyle(Theme.muted)
                    .accessibilityIdentifier("question.gone")
            default: Color.clear.frame(width: 1)
            }
            Spacer(minLength: 0)
        }
        .frame(height: 24)
    }
}

/// Under a question or a request in the feed: the way to its comments.
struct DiscussLink: View {
    var comments = 0
    var busy = false
    let open: () -> Void

    var body: some View {
        Button { Haptics.tap(); hideKeyboard(); open() } label: {
            HStack(spacing: 7) {
                Image(systemName: "bubble.left").font(.ui(12.5, .semibold))
                if busy {
                    Text(tr("Being answered", "Вам отвечают")).shimmer(true)
                } else {
                    Text(comments > 0 ? tr(comments == 1 ? "1 comment" : "\(comments) comments", many(comments, "комментарий", "комментария", "комментариев")) : tr("Ask about it", "Спросить подробнее"))
                }
                Image(systemName: "chevron.right").font(.ui(10.5, .semibold)).foregroundStyle(Theme.faint)
            }
            .font(.ui(13.5, .medium)).foregroundStyle(Theme.violet)
            .padding(.vertical, 8).padding(.trailing, 12)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .padding(.vertical, -8)
        .accessibilityIdentifier("question.discuss")
    }
}

/// A question's words, larger, with the gradient bar beside them.
struct RichQuestion: View {
    let text: String
    var body: some View {
        let _ = ProjectLink.revision
        Group {
            if TaskKey.ranges(in: text).isEmpty, !text.contains("]("), !ProjectLink.mightMatch(text) {
                Text(MD.inline(text, codeSize: 15)).font(.ui(17, .medium)).foregroundStyle(Theme.text).textSelection(.enabled)
            } else { // as SelectableText; a link to a file on the Mac opens only from a text view
                RichText(attributed: Prose.inline(text, font: Fonts.ui(17, .medium), color: Prose.text, para: NSParagraphStyle(), codeSize: 15), hugs: true)
            }
        }
        .fixedSize(horizontal: false, vertical: true)
        .padding(.leading, 14)
        .overlay(alignment: .leading) { Capsule().fill(Theme.aurora).frame(width: 3) }
        .accessibilityIdentifier("question.text")
    }
}

/// Ready answers, the same wherever a question is: in the feed, on its page, on a task's.
struct Replies: View {
    let replies: [String]
    var on = true
    let send: (String) -> Void

    var body: some View {
        ReplyGrid {
            ForEach(replies, id: \.self) { r in
                Button { Haptics.send(); send(r) } label: { CardReply(text: r, on: on) }
                    .buttonStyle(.plain)
                    .allowsHitTesting(on) // not .disabled, which would dim them once more
                    .accessibilityRemoveTraits(on ? [] : .isButton)
                    .layoutValue(key: ReplyGrid.Word.self, value: CardReply.least(r))
                    .accessibilityIdentifier("reply.\(r)")
            }
        }
    }
}
