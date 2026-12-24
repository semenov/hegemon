import SwiftUI

/// Every project's tasks on one screen (the user asked, Dec 23), behind the Today block at the top of the
/// list, whose counts open it at their section. A task opens as a page over it, a project's name over its
/// open ones that project's tasks, and Back is here again, at the same place (`TaskOver`).
struct AllTasksView: View {
    @Environment(AppStore.self) private var store
    /// The section to begin at.
    var from: Todo.Status?
    @State private var over: TaskOver?

    private func open(_ chat: String, _ task: String? = nil) {
        Haptics.tap()
        over = TaskOver(store, chat: chat, task: task)
    }

    private func of(_ s: Todo.Status) -> [TaskRow] { store.allTasks.filter { $0.todo.status == s } }

    /// The open ones by project, each in its own order.
    private var projects: [(chat: String, name: String, tasks: [TaskRow])] {
        Dictionary(grouping: of(.new), by: \.chat).map { ($0.key, $0.value[0].project, $0.value) }
            .sorted { $0.name.lowercased() < $1.name.lowercased() }
    }

    var body: some View {
        let done = of(.done)
        ScrollViewReader { scroll in
            // Not a List, nor lazy: those guess the heights, and opened at a section they missed it.
            ScrollView { VStack(alignment: .leading, spacing: 10) {
                section("Needs you", .needsYou, of(.needsYou))
                section("In progress", .running, of(.running))
                if !of(.new).isEmpty {
                    title("Open", .new, of(.new).count).id(Todo.Status.new)
                    ForEach(projects, id: \.chat) { p in
                        Button { open(p.chat) } label: {
                            HStack(spacing: 5) {
                                Text(p.name).font(.ui(14, .semibold)).foregroundStyle(Theme.violet)
                                Image(systemName: "chevron.right").font(.ui(10.5, .semibold)).foregroundStyle(Theme.faint)
                                Spacer()
                            }
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .padding(.leading, 4).padding(.top, 4)
                        .accessibilityIdentifier("all.project")
                        ForEach(p.tasks) { card($0, project: false) }
                    }
                }
                if !done.isEmpty {
                    // By the minute: left open over 5:00, the day starts anew here as in Today's count.
                    TimelineView(.everyMinute) { ctx in
                        let today = done.filter { $0.today(at: ctx.date) }
                        VStack(alignment: .leading, spacing: 10) {
                            section("Done today", .done, today)
                            section("Done earlier", today.isEmpty ? .done : nil, done.filter { !$0.today(at: ctx.date) })
                        }
                    }
                }
            }
            .padding(.horizontal, 16).padding(.bottom, 24)
            }
            .onAppear { if let from, from != .needsYou { scroll.scrollTo(from, anchor: .top) } }
        }
        .background(Theme.ground)
        .navigationTitle("Tasks")
        .taskOver($over)
        .overlay {
            if store.allTasks.isEmpty {
                VStack(spacing: 10) {
                    Text("No tasks").font(.ui(18, .semibold)).foregroundStyle(Theme.text)
                    Text("Ask for something in a project's chat, or add one there: + Task by its box.")
                        .font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
                }
                .padding(32)
            }
        }
    }

    @ViewBuilder private func section(_ name: String, _ s: Todo.Status?, _ list: [TaskRow]) -> some View {
        if !list.isEmpty {
            if let s { title(name, s, list.count).id(s) } else { title(name, .done, list.count) }
            ForEach(list) { card($0, project: true) }
        }
    }

    private func title(_ name: String, _ s: Todo.Status, _ n: Int) -> some View {
        Text("\(name) · \(n)").font(.ui(13.5, .medium).monospacedDigit())
            .foregroundStyle(s.color)
            .padding(.leading, 4).padding(.top, 12)
            .accessibilityIdentifier("all.section.\(name)")
    }

    private func card(_ r: TaskRow, project: Bool) -> some View {
        Button { open(r.chat, r.todo.id) } label: { TaskCard(task: r.todo, project: project ? r.project : nil) }
            .buttonStyle(.plain)
            .accessibilityIdentifier("all.task")
    }
}

extension TaskRow {
    /// Finished today, by this device's clock and a day that starts at 5:00.
    func today(at now: Date) -> Bool {
        todo.done.map { Date(timeIntervalSince1970: $0 / 1000) >= Self.dayStart(now) } ?? false
    }

    /// The last 5:00 (the user, Dec 24): at midnight the evening's work is still today's, "Done 0" at 00:06
    /// looked like a bug.
    static func dayStart(_ now: Date, _ cal: Calendar = .current) -> Date {
        let five = cal.date(bySettingHour: 5, minute: 0, second: 0, of: now) ?? cal.startOfDay(for: now)
        return five <= now ? five : cal.date(byAdding: .day, value: -1, to: five) ?? five
    }
}

/// The top of the list (the user, Dec 23, step 3 of docs/tasks-plan.md: "see from the main screen what
/// was done today, what is being done, what's ahead"): four counts, each opening all the tasks at its
/// section, and the ones that matter now, those that need the user and those under way, a line each.
struct TodayBlock: View {
    let tasks: [TaskRow]
    let all: (Todo.Status) -> Void
    let task: (TaskRow) -> Void

    private static let most = 3

    var body: some View {
        let need = tasks.filter { $0.todo.status == .needsYou }, running = tasks.filter { $0.todo.status == .running }
        let now = need + running
        VStack(alignment: .leading, spacing: 0) {
            Text("Today").font(.ui(13.5 * ChatRow.k, .medium)).foregroundStyle(Theme.muted)
                .padding(.horizontal, 16).padding(.top, 12)
            HStack(alignment: .top, spacing: 0) {
                count(need.count, "Needs you", .needsYou)
                count(running.count, "In progress", .running)
                count(tasks.count { $0.todo.status == .new }, "Open", .new)
                TimelineView(.everyMinute) { ctx in count(tasks.count { $0.today(at: ctx.date) }, "Done", .done) }
            }
            .padding(.horizontal, 6)
            .padding(.bottom, now.isEmpty ? 6 : 2)
            ForEach(now.prefix(Self.most)) { line($0) }
            if now.count > Self.most {
                Button { all(need.count > Self.most ? .needsYou : .running) } label: {
                    Text("\(now.count - Self.most) more").font(.ui(13 * ChatRow.k)).foregroundStyle(Theme.muted)
                        .padding(.horizontal, 16).padding(.vertical, 6).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
            }
        }
        .padding(.bottom, now.isEmpty ? 0 : 8)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("today")
    }

    private func count(_ n: Int, _ name: String, _ s: Todo.Status) -> some View {
        Button { Haptics.tap(); all(s) } label: {
            VStack(alignment: .leading, spacing: 1) {
                Text("\(n)").font(.ui(22 * ChatRow.k, .semibold).monospacedDigit()).foregroundStyle(n == 0 ? Theme.faint : s.color)
                    .contentTransition(.numericText())
                Text(name).font(.ui(12.5 * ChatRow.k)).foregroundStyle(Theme.muted).lineLimit(1).minimumScaleFactor(0.8)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 10).padding(.vertical, 7)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(name): \(n)")
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier("today.\(name)")
    }

    private func line(_ r: TaskRow) -> some View {
        Button { Haptics.tap(); task(r) } label: {
            HStack(spacing: 10) {
                Capsule().fill(r.todo.edge).frame(width: 3, height: 17 * ChatRow.k)
                LinkedText(r.todo.title ?? r.todo.text, size: 15 * ChatRow.k, links: false).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 6)
                Text(r.project).font(.ui(13 * ChatRow.k)).foregroundStyle(Theme.faint).lineLimit(1).layoutPriority(1)
            }
            .padding(.horizontal, 16).padding(.vertical, 7)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("today.task")
    }
}
