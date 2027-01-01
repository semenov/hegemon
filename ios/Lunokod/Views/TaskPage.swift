import SwiftUI

// The parts of a task's page, the same in the same order whatever its state (the user, Dec 25: the task's text and the
// agent's words took turns in one place, and one couldn't tell whose they were): the title, what was asked for, then
// the agent's place with a heading that says what its words are and whose, a talk in it, and the history below.

/// A long text folded to a few lines, everywhere on the page by one rule: only where at least as much again is
/// hidden, so that "Show all" always opens something (the user, Dec 25: it opened two lines more).
struct Folded<Whole: View>: View {
    let text: String
    let size: CGFloat
    var spacing: CGFloat = 0
    var color = Theme.text
    /// Else it's whole, however long.
    var folds = true
    var id = "history"
    /// As it's shown unfolded, if that's more than the plain text: Markdown.
    @ViewBuilder let whole: () -> Whole

    static var lines: Int { 4 }
    /// Its height, all of it as plain text; known after the first layout, and only where the text may be too long.
    @State private var height: CGFloat?
    @State private var open = false

    private var mayBeLong: Bool { folds && (text.count > 120 || text.count { $0 == "\n" } >= Self.lines * 2 - 1) }
    private var long: Bool {
        guard mayBeLong else { return false }
        guard let height else { return text.count > 700 } // surely, on any screen of a phone: no flash of all of it
        return height > (Fonts.ui(size).lineHeight + spacing) * (CGFloat(Self.lines * 2) - 0.5)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 3) {
            Group {
                if long, !open {
                    LinkedText(text, size: size).lineSpacing(spacing).foregroundStyle(color)
                        .lineLimit(Self.lines)
                        .fixedSize(horizontal: false, vertical: true)
                } else {
                    whole()
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(alignment: .top) {
                if mayBeLong {
                    LinkedText(text, size: size, links: false).lineSpacing(spacing).fixedSize(horizontal: false, vertical: true).hidden()
                        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
                        .accessibilityHidden(true)
                }
            }
            if long {
                Button { Haptics.tap(); withAnimation(.snappy) { open.toggle() } } label: {
                    Text(open ? tr("Hide", "Скрыть") : tr("Show all", "Показать целиком"))
                        .font(.ui(13, .medium)).foregroundStyle(Theme.accent)
                        .padding(.vertical, 5).contentShape(.rect)
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier(id + ".more")
            }
        }
        .contentShape(.rect)
        .onTapGesture { if long, !open { Haptics.tap(); withAnimation(.snappy) { open = true } } else { hideKeyboard() } }
    }
}

extension Todo {
    /// The agent has written something: then what was asked for steps back to a few lines.
    var hasWords: Bool { status == .needsYou || status == .done || status == .cancelled || thread != nil || lastStep != nil }

    /// What it's at: the last step of this go.
    var lastStep: TaskStep? {
        guard status == .running, let s = steps?.last else { return nil }
        let from = events?.last { $0.kind == "started" }?.at ?? 0
        return s.at >= from ? s : nil
    }

    /// What the agent's place holds.
    var placeName: String {
        if waitsForRun { return Self.longRunning }
        switch status {
        case .new: return toMerge ? tr("Finished", "Работа готова") : asker != nil ? tr("It's asked", "Её спрашивают") : relay != nil && isParked ? tr("Waits for an answer", "Ждёт ответа") : isParked ? tr("Waits for others", "Ждёт других") : answered || goesOn ? tr("Goes on", "Продолжится") : sent == true && waits == nil ? tr("Stopped", "Остановлена") : tr("Not started yet", "Ещё не начата")
        case .running: return tr("How it's going", "Как идёт")
        case .needsYou: return failed == true ? tr("What went wrong", "Что пошло не так") : tr("Question", "Вопрос")
        case .done: return tr("Result", "Результат")
        case .cancelled: return tr("Cancelled", "Отменена")
        }
    }

    /// The lines of the agent's place: its report, and what was said since.
    var lines: [TalkLine] {
        if let thread { return thread }
        switch status {
        case .needsYou: return [TalkLine(at: 0, kind: failed == true ? "failed" : "asked")]
        case .done: return [TalkLine(at: 0, kind: "done")]
        default: return []
        }
    }
}

/// The heading of the agent's place: what it is, in the state's color, and who writes it.
struct PlaceHeading: View {
    let task: Todo
    var name: String?
    /// It's at it this moment.
    var working = false

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 6) {
            Text(name ?? task.placeName).font(.ui(17, .semibold)).foregroundStyle(task.standing.color)
                .accessibilityAddTraits(.isHeader)
                .accessibilityIdentifier("task.place")
            if task.status != .cancelled, !task.waitsForRun, task.hasWords || task.status == .running {
                Text("· " + task.agent).font(.ui(14)).foregroundStyle(Theme.muted)
                    .accessibilityIdentifier("task.writer")
            }
            if working { // level with the small letters, not standing on their line
                Beacon(mode: .working, size: 7).alignmentGuide(.firstTextBaseline) { $0[VerticalAlignment.center] + 5 * Fonts.k }.padding(.leading, 4).accessibilityHidden(true)
            }
            Spacer(minLength: 0)
        }
        .lineLimit(1)
        .padding(.top, 14)
        .overlay(alignment: .top) { Theme.line.frame(height: 1) }
    }
}

/// The way into the task's chat, right under the agent's heading, whatever the state (the user, hgm-ygjsww: "how do I get
/// into the task's chat? I see it here, but it isn't so noticeable").
struct TaskChatRow: View {
    let task: Todo
    /// It's at it this moment.
    var working = false
    let open: () -> Void

    var body: some View {
        Button { Haptics.tap(); hideKeyboard(); open() } label: {
            HStack(spacing: 12) {
                Image(systemName: "bubble.left.and.text.bubble.right.fill").font(.ui(15, .semibold)).foregroundStyle(Theme.accent)
                    .frame(width: 38, height: 38)
                    .background(Theme.accent.opacity(0.14), in: .rect(cornerRadius: 11, style: .continuous))
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 2) {
                    Text(tr("Task's chat", "Чат задачи")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Text(working ? tr("What \(task.agent) is doing now", "Что \(task.agent) делает сейчас")
                         : tr("All that \(task.agent) wrote and did", "Всё, что \(task.agent) писал и делал"))
                        .font(.ui(13)).foregroundStyle(Theme.muted).lineLimit(1)
                }
                Spacer(minLength: 8)
                Image(systemName: "chevron.right").font(.ui(11, .medium)).foregroundStyle(Theme.faint).accessibilityHidden(true)
            }
            .pageCard()
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("task.session")
    }
}

/// Where the question is, seen from the page: "To the question" shows while it's out of sight.
enum QuestionPlace { case seen, above, below }

/// Over the box while the question is out of sight: it waits, and this is the way to it.
struct ToQuestion: View {
    let place: QuestionPlace
    let go: () -> Void

    var body: some View {
        Button { Haptics.tap(); go() } label: {
            HStack(spacing: 7) {
                Image(systemName: place == .above ? "arrow.up" : "arrow.down").font(.ui(12.5, .semibold)).foregroundStyle(Theme.attention)
                Text(tr("To the question", "К вопросу")).font(.ui(14.5, .medium)).foregroundStyle(Theme.text)
            }
            .padding(.horizontal, 16).frame(height: 38)
            .background(Theme.raised, in: Capsule())
            .overlay(Capsule().strokeBorder(Theme.line))
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("task.toQuestion")
        .offset(y: -46)
    }
}
