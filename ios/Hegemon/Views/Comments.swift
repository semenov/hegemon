import SwiftUI

// Comments as one is used to them from trackers (the user, Dec 27: "let's make it like comments… so that it's what one is used to"): the matter on top,
// under it who said what and when, a field below. The same view under a question (EntryPage) and on a task's page, where what
// happened to the task stands between the words, so there's no history apart.

struct CommentsFeed: View {
    let comments: [Comment]
    let chat: ChatModel
    /// For files and pictures in the words, and for what an event says.
    var task: Todo? = nil
    /// The comment that stands whole at the page's top: here it's a line.
    var above: String? = nil
    /// Whose answer is on its way.
    var answering: Author? = nil
    /// It waits for a decision.
    var open = true
    @State private var steps: Set<String> = []

    private enum Row: Identifiable {
        case one(Comment)
        case steps([Comment])
        var id: String { switch self { case .one(let c): c.id; case .steps(let s): "steps-" + s[0].id } }
        var date: Date { switch self { case .one(let c): c.date; case .steps(let s): s[0].date } }
    }

    /// What the agent logged on the way is one row till it's asked for: 30 lines of it hid the words.
    private var rows: [Row] {
        var out: [Row] = []
        for c in comments {
            if c.kind == "step" {
                if case .steps(let s) = out.last { out[out.count - 1] = .steps(s + [c]) } else { out.append(.steps([c])) }
            } else { out.append(.one(c)) }
        }
        return out
    }

    var body: some View {
        let rows = rows
        VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 6) {
                Text(tr("Comments", "Комментарии")).font(.ui(17, .semibold)).foregroundStyle(Theme.text).accessibilityAddTraits(.isHeader)
                let n = comments.count { $0.isTalk }
                if n > 0 { Text("\(n)").font(.ui(14).monospacedDigit()).foregroundStyle(Theme.muted) }
            }
            .padding(.top, 14).padding(.bottom, 14)
            .frame(maxWidth: .infinity, alignment: .leading)
            .overlay(alignment: .top) { Theme.line.frame(height: 1) }
            ForEach(Array(rows.enumerated()), id: \.element.id) { i, r in
                if startsDay(r.date, after: i > 0 ? rows[i - 1].date : nil) {
                    Text(TimeStamp.dated(r.date)).font(.ui(12.5, .medium)).foregroundStyle(Theme.muted)
                        .padding(.top, i == 0 ? 0 : 4).padding(.bottom, 10)
                        .accessibilityAddTraits(.isHeader)
                        .accessibilityIdentifier("comments.day")
                }
                switch r {
                case .one(let c) where c.kind == "event" || c.id == above: EventRow(comment: c, chat: chat, task: task, above: c.id == above).id("comment-" + c.id).padding(.bottom, 12)
                case .one(let c): CommentRow(comment: c, chat: chat, task: task).id("comment-" + c.id).padding(.bottom, 18)
                case .steps(let s): stepRows(s, r.id)
                }
            }
            if let answering {
                HStack(spacing: 10) {
                    AuthorIcon(by: answering)
                    Text(answering.words(here: chat.meta.name)).font(.ui(14, .semibold)).foregroundStyle(answering.color)
                    Text(tr("is writing an answer", "пишет ответ")).font(.ui(14)).foregroundStyle(Theme.muted).shimmer(true)
                }
                .padding(.bottom, 14)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("comments.answering")
            }
            if comments.isEmpty, answering == nil {
                Text(open ? tr("Ask anything about it here. The question stays open till you decide.", "Здесь можно спросить о чём угодно. Вопрос останется открытым, пока вы не решите.")
                    : tr("No comments", "Комментариев нет"))
                    .font(.ui(14.5)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("comments.empty")
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("comments")
    }

    @ViewBuilder private func stepRows(_ s: [Comment], _ id: String) -> some View {
        let open = steps.contains(id), last = s[s.count - 1]
        VStack(alignment: .leading, spacing: 9) {
            Button {
                Haptics.tap()
                withAnimation(.snappy) { if open { steps.remove(id) } else { steps.insert(id) } }
            } label: {
                HStack(alignment: .firstTextBaseline, spacing: 7) {
                    Image(systemName: "chevron.right").font(.ui(10.5, .semibold)).rotationEffect(.degrees(open ? 90 : 0)).frame(width: 28)
                    Text(tr(s.count == 1 ? "1 step of \(who(last))" : "\(s.count) steps of \(who(last))", "\(who(last)): " + many(s.count, "шаг", "шага", "шагов")))
                        .font(.ui(13.5, .medium))
                    Spacer(minLength: 6)
                    Text(TimeStamp.clock(last.date)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint)
                }
                .foregroundStyle(Theme.muted).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("comments.steps")
            ForEach(open ? s : [last]) { c in
                HStack(alignment: .firstTextBaseline, spacing: 7) {
                    Circle().fill(Theme.accent.opacity(0.7)).frame(width: 5, height: 5).frame(width: 28)
                        .alignmentGuide(.firstTextBaseline) { $0[VerticalAlignment.center] + 5 }
                    Folded(text: MD.plain(c.words), size: 14.5, color: Theme.muted, id: "comment") {
                        LinkedText(MD.plain(c.words), size: 14.5).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                    }
                    if open { Text(TimeStamp.clock(c.date)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint) }
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("history.text")
            }
        }
        .padding(.bottom, 14)
    }

    private func who(_ c: Comment) -> String { c.by.who?.name ?? c.by.words(here: chat.meta.name) }

    /// The first of a day; for today's only if there are earlier ones.
    private func startsDay(_ d: Date, after last: Date?) -> Bool {
        guard let last else { return !Calendar.current.isDateInToday(d) }
        return !Calendar.current.isDate(d, inSameDayAs: last)
    }
}

/// Something said: whose, when, the words.
struct CommentRow: View {
    let comment: Comment
    let chat: ChatModel
    var task: Todo?

    var body: some View {
        let c = comment
        HStack(alignment: .top, spacing: 10) {
            AuthorIcon(by: c.by)
            VStack(alignment: .leading, spacing: 5) {
                VStack(alignment: .leading, spacing: 1) {
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        Text(c.by.words(here: chat.meta.name)).font(.ui(14.5, .semibold)).foregroundStyle(c.by.color)
                            .fixedSize(horizontal: false, vertical: true)
                            .accessibilityIdentifier("author." + c.by.kind)
                        Text(TimeStamp.clock(c.date)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint)
                    }
                    if let k = kind { Text(k.text).font(.ui(13, .medium)).foregroundStyle(k.color).accessibilityIdentifier("comment.kind") }
                }
                .padding(.top, 4)
                if c.kind == "edit" {
                    WasNow(was: c.was, now: c.words)
                } else if !c.words.isEmpty {
                    Folded(text: MD.plain(c.words), size: 16, spacing: 3, folds: c.by.kind != "user" && c.words.count > 1500, id: "comment") {
                        if c.by.kind == "user", c.passed != true {
                            SelectableText(text: c.words, size: 16.5, spacing: 3)
                        } else {
                            MarkdownView(text: c.words)
                        }
                    }
                    .modifier(CommentFiles(chat: chat, task: task?.id, text: c.words))
                }
                if let w = c.with?.words { Label(w, systemImage: "paperclip").font(.ui(13)).foregroundStyle(Theme.muted) }
                switch c.state {
                case "sending", "queued": Text(tr("On its way", "Отправляется")).font(.ui(12)).foregroundStyle(Theme.faint)
                case "failed": Label(tr("Not sent", "Не отправлено"), systemImage: "exclamationmark.circle").font(.ui(12)).foregroundStyle(Theme.red)
                default: EmptyView()
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("comment.\(c.kind).\(c.by.kind)")
    }

    /// What the words are, when they aren't just words.
    private var kind: (text: String, color: Color)? {
        switch comment.kind {
        case "ask": (tr("Asks you", "Спрашивает вас"), Theme.attention)
        case "report": (tr("Report", "Отчёт"), Theme.accent)
        case "failed": (tr("Didn't go through", "Не получилось"), Theme.attention)
        case "edit": (tr("Changed the task's text", "Изменил текст задачи"), Theme.muted)
        default: comment.decided == true ? (tr("Decision", "Решение"), Theme.accent) : comment.passed == true ? (tr("Handed on to the task", "Передано в задачу"), Theme.muted) : nil
        }
    }
}

private struct CommentFiles: ViewModifier {
    let chat: ChatModel
    let task: String?
    let text: String
    func body(content: Content) -> some View {
        if let task { content.taskFiles(chat, task, in: text) } else { content }
    }
}

/// What of a text went and what came: only the lines that changed, all of it by a tap.
struct WasNow: View {
    let was: String?
    let now: String
    @State private var whole = false

    private struct Line: Identifiable { let id: Int; let text: String; let new: Bool }

    private var changes: [Line] {
        let split = { (s: String) in s.components(separatedBy: "\n").map { $0.trimmingCharacters(in: .whitespaces) }.filter { !$0.isEmpty } }
        let d = split(now).difference(from: split(was ?? ""))
        // Where they stood: what went, then what came in its place.
        return (d.removals.map { c in if case .remove(let o, let e, _) = c { (o, false, e) } else { (0, false, "") } }
            + d.insertions.map { c in if case .insert(let o, let e, _) = c { (o, true, e) } else { (0, true, "") } })
            .sorted { ($0.0, $0.1 ? 1 : 0) < ($1.0, $1.1 ? 1 : 0) }
            .enumerated().map { Line(id: $0.offset, text: $0.element.2, new: $0.element.1) }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 7) {
            if let was, !was.isEmpty {
                let all = changes
                ForEach(whole ? all : Array(all.prefix(6))) { l in
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        Text(l.new ? "+" : "−").font(.code(14)).foregroundStyle(l.new ? Theme.green : Theme.red)
                        Text(MD.plain(l.text)).font(.ui(14.5)).strikethrough(!l.new, color: Theme.muted)
                            .foregroundStyle(l.new ? Theme.text : Theme.muted)
                            .lineLimit(whole ? nil : 3).fixedSize(horizontal: false, vertical: true)
                    }
                    .accessibilityElement(children: .combine)
                    .accessibilityLabel((l.new ? tr("Now: ", "Стало: ") : tr("Was: ", "Было: ")) + l.text)
                    .accessibilityIdentifier(l.new ? "edit.now" : "edit.was")
                }
                if all.count > 6 || all.contains(where: { $0.text.count > 150 }) {
                    Button { Haptics.tap(); withAnimation(.snappy) { whole.toggle() } } label: {
                        Text(whole ? tr("Hide", "Скрыть") : tr("Show all changes", "Показать все изменения")).font(.ui(13, .medium)).foregroundStyle(Theme.accent)
                            .padding(.vertical, 4).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                }
            } else {
                Folded(text: MD.plain(now), size: 14.5, color: Theme.muted) { MarkdownView(text: now) }
            }
        }
    }
}

/// Something that happened, in a quiet line. `above`: a report that stands whole at the page's top.
private struct EventRow: View {
    let comment: Comment
    let chat: ChatModel
    let task: Todo?
    let above: Bool

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 7) {
            Circle().fill(above ? comment.by.color : dot).frame(width: 6, height: 6).frame(width: 28)
                .alignmentGuide(.firstTextBaseline) { $0[VerticalAlignment.center] + 5 }
            LinkedText(words, size: 14).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 6)
            Text(TimeStamp.clock(comment.date)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint)
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("history.text")
    }

    private var words: String {
        let who = comment.by.words(here: chat.meta.name)
        if above {
            switch comment.kind {
            case "ask": return tr("\(who): asks you, the question is above", "\(who): задал вопрос, он вверху страницы")
            case "report": return tr("\(who): the report is above", "\(who): отчёт вверху страницы")
            default: return tr("\(who): what went wrong is above", "\(who): что пошло не так, написано вверху")
            }
        }
        guard let e = comment.event, let task else { return comment.words }
        return task.eventWords(e, by: comment.by, here: chat.meta.name)
    }

    private var dot: Color {
        switch comment.event?.kind {
        case "started", "reopened", "ready", "merged", "done", "runs", "ran": Theme.accent
        case "failed": Theme.attention
        case "added", "agreed", "restored": Theme.link
        default: Theme.faint
        }
    }
}
