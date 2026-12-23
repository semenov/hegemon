import SwiftUI

/// Every project's tasks on one screen (the user asked, Dec 23: a tab on the main screen with what
/// there is to do everywhere). Opened from the row at the top of the list. A task opens in its own
/// chat's task screen, where it's answered, added to or started: one place for that.
struct AllTasksView: View {
    @Environment(AppStore.self) private var store
    /// Opens a chat with one of its tasks.
    let open: (_ chat: String, _ task: String) -> Void

    private func of(_ s: Todo.Status) -> [TaskRow] {
        let list = Array(store.allTasks.enumerated()).filter { $0.element.todo.status == s }
        // Projects together, each in its own order; the newest finished first.
        if s == .done { return list.map(\.element) }
        return list.sorted { ($0.element.project.lowercased(), $0.offset) < ($1.element.project.lowercased(), $1.offset) }.map(\.element)
    }

    var body: some View {
        List {
            section("Needs you", .needsYou)
            section("In progress", .running)
            section("Next", .new)
            section("Done", .done)
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        .background(Theme.ground)
        .navigationTitle("Tasks")
        .overlay {
            if store.allTasks.isEmpty {
                VStack(spacing: 10) {
                    Text("No tasks").font(.ui(18, .semibold)).foregroundStyle(Theme.text)
                    Text("Add them in a project's chat: + Task by its box.")
                        .font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
                }
                .padding(32)
            }
        }
    }

    @ViewBuilder private func section(_ name: String, _ s: Todo.Status) -> some View {
        let list = of(s)
        if !list.isEmpty {
            Text("\(name) · \(list.count)").font(.ui(13.5, .medium).monospacedDigit())
                .foregroundStyle(s == .needsYou ? Theme.attention : Theme.muted)
                .padding(.leading, 4).padding(.top, 10)
                .listRowBackground(Color.clear).listRowSeparator(.hidden)
                .accessibilityIdentifier("all.section.\(name)")
            ForEach(list) { r in
                Button { Haptics.tap(); open(r.chat, r.todo.id) } label: { TaskCard(task: r.todo, project: r.project) }
                    .buttonStyle(.plain)
                    .listRowBackground(Color.clear).listRowSeparator(.hidden)
                    .listRowInsets(EdgeInsets(top: 5, leading: 16, bottom: 5, trailing: 16))
                    .accessibilityIdentifier("all.task")
            }
        }
    }
}

/// The row at the top of the list that opens all the tasks: how many need you, are under way, wait.
struct AllTasksRow: View {
    let tasks: [TaskRow]

    var body: some View {
        let n = { (s: Todo.Status) in tasks.filter { $0.todo.status == s }.count }
        let need = n(.needsYou), running = n(.running), next = n(.new)
        HStack(spacing: 12) {
            Image(systemName: "checklist").font(.ui(17 * ChatRow.k, .medium))
                .foregroundStyle(need > 0 ? Theme.attention : Theme.violet)
                .frame(width: 24 * ChatRow.k)
            VStack(alignment: .leading, spacing: 3) {
                Text("Tasks").font(.ui(16.5 * ChatRow.k, .semibold)).foregroundStyle(Theme.text)
                Group {
                    if need + running + next == 0 {
                        Text(tasks.isEmpty ? "Of all projects" : "All done").foregroundStyle(Theme.muted)
                    } else {
                        Text([need > 0 ? "\(need) need\(need == 1 ? "s" : "") you" : nil,
                              running > 0 ? "\(running) in progress" : nil,
                              next > 0 ? "\(next) next" : nil].compactMap { $0 }.joined(separator: " · "))
                            .foregroundStyle(need > 0 ? Theme.attention : Theme.muted)
                    }
                }
                .font(.ui(14.5 * ChatRow.k)).lineLimit(1)
            }
            Spacer(minLength: 8)
            Image(systemName: "chevron.right").font(.ui(13, .semibold)).foregroundStyle(Theme.faint)
        }
        .contentShape(Rectangle())
    }
}
