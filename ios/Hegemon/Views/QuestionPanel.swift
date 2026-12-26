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

    /// Its message is the last one in the chat, right over the buttons.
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

/// The buttons stand on the field and stay where they are; the question's words come over them once other messages have pushed it away.
struct QuestionPanel: View {
    let chat: ChatModel
    let question: OpenQuestion
    /// The keyboard is up: one line of each.
    var compact = false
    let answer: (String) -> Void

    @State private var whole = false
    /// When the buttons became what they are: a tap meant for the ones before doesn't count.
    @State private var since = Date.now

    var body: some View {
        let count = chat.openQuestions.count
        VStack(alignment: .trailing, spacing: 10) {
            if count > 1 || !chat.isInSight(question) { words(count) }
            if compact {
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 8) { buttons }
                }
                .scrollClipDisabled()
                .defaultScrollAnchor(.trailing, for: .alignment)
            } else {
                VStack(alignment: .trailing, spacing: 8) { buttons } // one per row, as under an answer
            }
        }
        .frame(maxWidth: .infinity, alignment: .trailing)
        .padding(.bottom, 10)
        .onChange(of: question.replies) { since = .now }
        .onChange(of: question.id) { whole = false }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("question.panel")
    }

    private var buttons: some View {
        ForEach(question.replies, id: \.self) { reply in
            Button {
                guard Date.now.timeIntervalSince(since) > 0.6 else { return }
                answer(reply)
            } label: { ReplyLabel(text: reply).lineLimit(compact ? 1 : nil) }
                .buttonStyle(.plain)
                .accessibilityIdentifier("reply.\(reply)")
        }
    }

    /// What's asked stands at the end of a long one: its last sentences, as many as fit.
    static func ending(_ text: String, _ most: Int) -> String {
        guard text.count > most else { return text }
        var parts: [Substring] = []
        text.enumerateSubstrings(in: text.startIndex..., options: [.bySentences, .substringNotRequired]) { _, r, _, _ in parts.append(text[r]) }
        guard var last = parts.popLast().map(String.init) else { return text }
        while let p = parts.last, last.count + p.count <= most { last = p + last; parts.removeLast() }
        return parts.isEmpty ? text : "… " + last
    }

    private func words(_ count: Int) -> some View {
        HStack(alignment: .top, spacing: 4) {
            Button { withAnimation(.snappy(duration: 0.25)) { whole.toggle() } } label: {
                Text(MD.inline(whole ? question.text : Self.ending(question.text, compact ? 45 : 110), codeSize: 14))
                    .font(.ui(15, .medium)).foregroundStyle(Theme.text)
                    .multilineTextAlignment(.leading)
                    .lineLimit(whole ? 14 : compact ? 1 : 3)
                    .padding(.leading, 12)
                    .overlay(alignment: .leading) { Capsule().fill(Theme.aurora).frame(width: 3) }
                    .padding(.vertical, 11)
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
        .padding(.leading, 14)
        .background(Theme.surface, in: .rect(cornerRadius: 20, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 20, style: .continuous).strokeBorder(Theme.line))
        .transition(.opacity)
    }
}
