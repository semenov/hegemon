#if DEBUG
import SwiftUI

/// Drafts of how an answer's closing question and its quick replies look (the user asked,
/// Dec 18: nicer buttons that hold up with long text, and the question standing out).
/// -demoQuestion YES shows the one in use (QuestionBlock); -questionStyle 1|2|3 the drafts.
struct QuestionGallery: View {
    static let body = """
    **What changes:**

    - In OpenRouter chats, answers ending with a short question would get the same buttons. The app already shows them for any chat.
    - The instruction adds about 150 words to each request. On the cheap models that's fractions of a cent.
    - Cheap models like DeepSeek Flash may follow the format less reliably than Claude.

    I haven't checked one thing yet: that opencode 2.4.6 really reads an instruction file at a full path outside the project.
    """
    static let question = "Should I make quick replies work in OpenRouter chats too?"
    static let replies = ["Да, делай", "Нет, оставим только Claude", "Сначала расскажи подробнее, сколько это стоит и что может сломаться"]

    var style: Int { let s = UserDefaults.standard.integer(forKey: "questionStyle"); return (1...3).contains(s) ? s : 4 }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                MarkdownView(text: Self.body)
                switch style {
                case 4: QuestionBlock(question: Self.question, replies: Self.replies) { _ in }
                case 1: CardQuestion(question: Self.question, replies: Self.replies)
                case 2: GlowQuestion(question: Self.question, replies: Self.replies)
                default: BubbleQuestion(question: Self.question, replies: Self.replies)
                }
                Text("00:41 · 13s · $0.17").font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
            }
            .padding(.horizontal, 16)
            .padding(.top, 60)
        }
        .defaultScrollAnchor(.bottom)
        .background(Theme.ground)
    }
}

/// 1: a card — the question on top, the replies as full-width rows under it.
private struct CardQuestion: View {
    let question: String
    let replies: [String]

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                Image(systemName: "questionmark.bubble.fill")
                    .font(.ui(16, .semibold)).foregroundStyle(Theme.violet)
                Text(question)
                    .font(.ui(17, .semibold)).foregroundStyle(Theme.text)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .padding(16)
            ForEach(replies, id: \.self) { r in
                Rectangle().fill(Theme.line).frame(height: 1)
                HStack(spacing: 12) {
                    Text(r).font(.ui(16, .medium)).foregroundStyle(Theme.text)
                        .fixedSize(horizontal: false, vertical: true)
                    Spacer(minLength: 8)
                    Image(systemName: "arrow.up.circle.fill")
                        .font(.ui(20)).foregroundStyle(Theme.accent)
                }
                .padding(.horizontal, 16).padding(.vertical, 13)
            }
        }
        .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
        .overlay(alignment: .leading) {
            UnevenRoundedRectangle(topLeadingRadius: 18, bottomLeadingRadius: 18, style: .continuous)
                .fill(Theme.violet).frame(width: 4)
        }
        .clipShape(.rect(cornerRadius: 18, style: .continuous))
    }
}

/// 2: the question in large type with a violet glow; the replies as gradient-edged pills that
/// wrap their text and take a whole row when long.
private struct GlowQuestion: View {
    let question: String
    let replies: [String]

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            Text(question)
                .font(.ui(19, .semibold)).foregroundStyle(Theme.text)
                .fixedSize(horizontal: false, vertical: true)
                .padding(.leading, 14)
                .overlay(alignment: .leading) { Capsule().fill(Theme.aurora).frame(width: 3) }
            FlowLayout(spacing: 8) {
                ForEach(replies, id: \.self) { r in
                    Text(r)
                        .font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                        .multilineTextAlignment(.leading)
                        .fixedSize(horizontal: false, vertical: true)
                        .padding(.horizontal, 16).padding(.vertical, 10)
                        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                        .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.aurora, lineWidth: 1.2).opacity(0.8))
                        .shadow(color: Theme.violet.opacity(0.25), radius: 8, y: 2)
                }
            }
        }
        .padding(.top, 4)
    }
}

/// 3: as the conversation itself — the question in a violet-tinted bubble from Claude, the
/// replies on the right as your bubbles-to-be, outlined until you tap one.
private struct BubbleQuestion: View {
    let question: String
    let replies: [String]

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(question)
                .font(.ui(17, .medium)).foregroundStyle(Theme.text)
                .fixedSize(horizontal: false, vertical: true)
                .padding(.horizontal, 14).padding(.vertical, 11)
                .background(Theme.violet.opacity(0.16), in: .rect(cornerRadius: 20, style: .continuous))
                .overlay(RoundedRectangle(cornerRadius: 20, style: .continuous).strokeBorder(Theme.violet.opacity(0.45)))
                .padding(.trailing, 40)
            VStack(alignment: .trailing, spacing: 8) {
                ForEach(replies, id: \.self) { r in
                    Text(r)
                        .font(.ui(16, .medium)).foregroundStyle(Theme.text)
                        .multilineTextAlignment(.trailing)
                        .fixedSize(horizontal: false, vertical: true)
                        .padding(.horizontal, 14).padding(.vertical, 10)
                        .background(Theme.userBubble, in: .rect(cornerRadius: 20, style: .continuous))
                        .overlay(RoundedRectangle(cornerRadius: 20, style: .continuous).strokeBorder(Theme.accent.opacity(0.5), style: StrokeStyle(lineWidth: 1.2, dash: [5, 4])))
                }
            }
            .frame(maxWidth: .infinity, alignment: .trailing)
            .padding(.leading, 50)
        }
    }
}
#endif
