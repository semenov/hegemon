import SwiftUI

extension Todo {
    /// The tasks as they're worked on: those one session does at once are one work (backend/together.go). It's what
    /// "In progress" counts and shows everywhere, as "At once" does: with 2 set, three separate cards looked like a
    /// bug (the user, Dec 25). Each work is where its first task was.
    static func works<T>(_ list: [T], _ todo: (T) -> Todo) -> [[T]] {
        var out: [[T]] = [], at: [String: Int] = [:]
        for x in list {
            let t = todo(x)
            if t.running == true, let room = t.room {
                if let i = at[room] { out[i].append(x); continue }
                at[room] = out.count
            }
            out.append([x])
        }
        return out
    }

    /// How many others of these its session does now. Not `with`: that has those already done too.
    func mates(_ all: some Sequence<Todo>) -> Int {
        guard running == true, let room else { return 0 }
        return all.count { $0.running == true && $0.room == room && $0.id != id }
    }
}

/// Tasks one agent does together in one session, as one card (the user, Dec 25). Each has a row of its own, which opens
/// its page; what they share is below, once, and leads to that session.
struct SharedCard: View {
    let tasks: [Todo]
    var project: String?
    var later = false
    let open: (Todo) -> Void
    let session: () -> Void

    static func words(_ n: Int) -> String {
        tr("\(n) tasks together, one agent", many(n, "задача", "задачи", "задач") + " вместе, один агент")
    }

    /// What's the same for all: the state, the agent, what runs. The time is of the one worked on the longest, the step the
    /// latest of any. No forecast: what's usual is known of one task, not of several.
    private var shared: Todo {
        var t = tasks[0]
        (t.key, t.with, t.usual, t.readonly) = (nil, nil, nil, nil)
        (t.pictures, t.files, t.secrets) = (nil, nil, nil)
        t.began = tasks.compactMap(\.began).min()
        t.cost = tasks.compactMap(\.cost).max()
        return t
    }

    private var step: String? { tasks.compactMap { $0.steps?.last }.max { $0.at < $1.at }.map { MD.plain($0.text) } }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            VStack(alignment: .leading, spacing: 4) {
                if let project { Text(project).font(.ui(13, .semibold)).foregroundStyle(Theme.violet).lineLimit(1) }
                HStack(spacing: 5) {
                    Image(systemName: "square.stack").font(.ui(12, .medium)).accessibilityHidden(true)
                    Text(Self.words(tasks.count)).font(.ui(13)).lineLimit(1).minimumScaleFactor(0.8)
                }
                .foregroundStyle(Theme.muted)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("shared.words")
            }
            .padding(.top, 12).padding(.bottom, 2)
            ForEach(tasks) { t in
                Button { open(t) } label: { row(t) }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("shared.task")
                Rectangle().fill(Theme.line).frame(height: 1)
            }
            Button(action: session) {
                VStack(alignment: .leading, spacing: 4) {
                    if let step {
                        LinkedText(step, size: 14, links: false).foregroundStyle(Theme.muted).lineLimit(2)
                            .accessibilityIdentifier("task.detail")
                    }
                    BackgroundNote(task: shared)
                    LineNote(task: shared)
                    TaskMeta(task: shared, later: later, toSession: true).padding(.top, 3)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.top, 9).padding(.bottom, 12)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("shared.session")
        }
        .multilineTextAlignment(.leading)
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.leading, 18).padding(.trailing, 14)
        .background(alignment: .leading) { shared.edge.frame(width: 4) }
        .background(Theme.raised)
        .clipShape(.rect(cornerRadius: 18, style: .continuous))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("shared.card")
    }

    private func row(_ t: Todo) -> some View {
        HStack(spacing: 10) {
            VStack(alignment: .leading, spacing: 3) {
                LinkedText(t.name, size: 16, weight: .semibold, links: false).foregroundStyle(Theme.text).lineLimit(2)
                HStack(spacing: 8) {
                    if let k = t.key { TaskKey.label(k, size: 12.75).fixedSize().accessibilityLabel(k) }
                    if let a = t.attached {
                        Image(systemName: "paperclip").font(.ui(12, .medium)).foregroundStyle(Theme.faint)
                            .accessibilityLabel(tr("Attached: \(a)", "Прикреплено: \(a)"))
                    }
                }
            }
            Spacer(minLength: 0)
            Image(systemName: "chevron.right").font(.ui(11, .semibold)).foregroundStyle(Theme.faint).accessibilityHidden(true)
        }
        .padding(.vertical, 9)
        .frame(maxWidth: .infinity, alignment: .leading)
        .contentShape(Rectangle())
    }
}
