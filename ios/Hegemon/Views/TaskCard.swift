import SwiftUI

/// A task's card, the same everywhere it shows: all projects' list, a project's, the chat (the user,
/// Dec 23: "it should all look alike"). Of three they picked this: a colored edge for the state, the
/// title and the text on top, to scan; state, time and ID on a quiet line below. No play button: it
/// pushed the text aside and said nothing to them; tasks mostly start by themselves.
struct TaskCard: View {
    let task: Todo
    /// Over the title, where tasks of several projects are together.
    var project: String?
    /// It can be dragged to its place: a grip at the end of the last line, so nothing moves for it.
    var grip = false
    /// A limit is waited out in the middle of it.
    var later = false
    /// Instead of its state: a card in the chat of a task no longer in the list.
    var gone: String?

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            VStack(alignment: .leading, spacing: 4) {
                if let project {
                    Text(project).font(.ui(13, .semibold)).foregroundStyle(Theme.violet).lineLimit(1)
                }
                if let title = task.title {
                    Text(title).font(.ui(16, .semibold)).foregroundStyle(Theme.text).lineLimit(2)
                        .accessibilityIdentifier("task.title")
                } else if !task.text.isEmpty {
                    Text(task.text).font(.ui(16, .medium)).foregroundStyle(Theme.text).lineLimit(3)
                }
                if let d = detail {
                    Text(d).font(.ui(14)).foregroundStyle(task.status == .needsYou ? Theme.attention : Theme.muted)
                        .lineLimit(task.status == .needsYou ? 3 : 2)
                        .accessibilityIdentifier(task.status == .needsYou ? "task.skipped" : "task.detail")
                }
                TaskMeta(task: task, later: later, gone: gone, grip: grip).padding(.top, 3)
            }
            .multilineTextAlignment(.leading)
            .frame(maxWidth: .infinity, alignment: .leading)
            if let b = task.thumb, let d = Data(base64Encoded: b), let img = UIImage(data: d) {
                Image(uiImage: img).resizable().scaledToFill()
                    .frame(width: 44, height: 44)
                    .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
            }
        }
        .padding(.leading, 18).padding(.trailing, 14).padding(.vertical, 12)
        .background(alignment: .leading) { (gone == nil ? task.edge : Theme.faint).frame(width: 4) }
        .background(Theme.raised)
        .clipShape(.rect(cornerRadius: 18, style: .continuous))
        .contentShape(Rectangle())
        // Lifted to be moved, the row is drawn by this shape: without it, the whole width, black.
        .contentShape(.dragPreview, .rect(cornerRadius: 18, style: .continuous))
    }

    /// What matters now: the question, what came of it, what Claude is at, or the task's own text.
    private var detail: String? {
        if let why = task.skipped {
            return task.failed == true ? why : MD.plain(QuickReplies.question(why)?.question ?? why)
        }
        if let r = task.result, !r.isEmpty { return MD.plain(r) }
        if task.status == .running, let s = task.steps?.last { return s.text }
        return task.title == nil || task.text.isEmpty ? nil : task.text
    }
}

/// A task's quiet line: its state, when, and its ID at the end.
struct TaskMeta: View {
    let task: Todo
    var later = false
    var gone: String?
    var grip = false

    var body: some View {
        HStack(spacing: 5) {
            Text(gone ?? state).foregroundStyle(gone == nil && task.status == .needsYou ? Theme.attention
                                                : gone == nil && task.status == .running ? Theme.accent : Theme.muted)
                .layoutPriority(1)
            if !rest.isEmpty { Text("· " + rest).foregroundStyle(Theme.faint).truncationMode(.middle) }
            Spacer(minLength: 8)
            if let k = task.key {
                Text(k).font(.code(11.5)).foregroundStyle(Theme.faint).fixedSize()
                    .accessibilityIdentifier("task.key")
            }
            if grip {
                // Press and hold, then drag: the list's own move. Nothing showed it could be done.
                Image(systemName: "line.3.horizontal").font(.ui(13, .medium)).foregroundStyle(Theme.faint)
                    .padding(.leading, 5)
                    .accessibilityHidden(true)
            }
        }
        .font(.ui(13)).lineLimit(1)
    }

    private var state: String {
        switch task.status {
        case .needsYou: task.failed == true ? "Didn't go through" : "Needs you"
        case .running: task.starting == true ? "Starting" : later ? "Goes on later" : "In progress"
        case .done: "Done"
        case .new: task.answer != nil ? "Answered, next" : task.waits != nil ? "Waits for the one before"
            : task.go == true ? "Starts next" : task.auto == false ? "Not started" : "Next"
        }
    }

    private var rest: String {
        var parts: [String] = []
        if task.status == .new, task.waits == nil, task.follows == true { parts.append("continues") }
        if let d = task.done.map({ Date(timeIntervalSince1970: $0 / 1000) }) ?? task.date { parts.append(d.short) }
        if task.by == "claude", task.status == .new { parts.append("by Claude") }
        if task.status == .new, let a = task.attached { parts.append(a) }
        return parts.joined(separator: " · ")
    }
}

extension Todo {
    /// The card's edge.
    var edge: Color {
        switch status {
        case .needsYou: Theme.attention
        case .running: Theme.accent
        case .done: Theme.accent.opacity(0.4)
        case .new: Theme.faint
        }
    }
}

/// In the chat: a task Claude added here, as it is now (backend/tasks.go, showTasks). A tap opens
/// its page, while it's in the chat's list.
struct ChatTaskCard: View {
    let item: Item
    let chat: ChatModel

    var body: some View {
        if let was = item.todo {
            let live = (chat.todos + chat.doneTodos).first { $0.id == was.id }
            Button {
                Haptics.tap()
                Push.shared.openedTask = was.id
            } label: {
                TaskCard(task: live ?? was, gone: item.state == "deleted" ? "Deleted" : item.state == "chat" ? "Started in the chat" : nil)
            }
            .buttonStyle(.plain)
            .disabled(live == nil)
            .accessibilityIdentifier("chat.task")
        }
    }
}

/// What happened with a task, line by line.
struct TaskHistory: View {
    let task: Todo

    private struct Line: Identifiable { let id: Int; let date: Date; let text: String; let color: Color }

    private var lines: [Line] {
        let ev = task.events ?? (task.steps ?? []).map { TaskEvent(at: $0.at, kind: "step", text: $0.text) }
        return ev.enumerated().map { i, e in
            let words = MD.plain(e.text ?? "")
            let (s, c): (String, Color) = switch e.kind {
            case "added": (e.text == "claude" ? "Added by Claude" : e.text == "talk" ? "From the conversation" : e.text == "chat" ? "From the chat" : "You added it", Theme.muted)
            case "edited": ("You changed the text", Theme.muted)
            case "started": ("Claude started", Theme.muted)
            case "asked": ("Claude asked: \(words)", Theme.attention)
            case "failed": ("Didn't go through: \(words)", Theme.attention)
            case "answered": ("You: \(words)", Theme.text)
            case "done": ("Done", Theme.accent)
            case "reopened": ("Taken up again", Theme.muted)
            case "chat": ("Started in the chat", Theme.muted)
            case "stopped": ("You stopped it", Theme.muted)
            default: (words, Theme.text)
            }
            return Line(id: i, date: Date(timeIntervalSince1970: e.at / 1000), text: s, color: c)
        }
    }

    var body: some View {
        let list = lines
        if !list.isEmpty {
            VStack(alignment: .leading, spacing: 9) {
                Text("History").font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
                ForEach(list) { l in
                    HStack(alignment: .firstTextBaseline, spacing: 10) {
                        Text(when(l, after: l.id > 0 ? list[l.id - 1].date : nil))
                            .font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint)
                            .frame(minWidth: 40, alignment: .leading)
                        Text(l.text).font(.ui(14.5)).foregroundStyle(l.color).lineLimit(4)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                }
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("task.steps")
        }
    }

    /// The time; with the day where it changes.
    private func when(_ l: Line, after last: Date?) -> String {
        let clock = TimeStamp.clock(l.date), cal = Calendar.current
        if cal.isDate(l.date, inSameDayAs: last ?? Date()) { return clock }
        return l.date.formatted(.dateTime.day().month(.abbreviated)) + " " + clock
    }
}
