import SwiftUI

/// Every project's tasks on one screen (the user asked, Dec 23), behind the Today block at the top of the
/// list, whose counts open it at their section. A task opens as a page over it, a project's name over its
/// open ones that project's tasks, and Back is here again, at the same place (`TaskOver`).
struct AllTasksView: View {
    @Environment(AppStore.self) private var store
    /// The section to begin at.
    var from: Todo.Status?
    @State private var over: TaskOver?
    @State private var history = false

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

    /// The queues wait for the server's restart: the same in every project.
    private var held: AutoMode.Hold? { store.chats.lazy.compactMap { $0.auto?.held }.first }

    var body: some View {
        let done = of(.done)
        ScrollViewReader { scroll in
            // Not a List, nor lazy: those guess the heights, and opened at a section they missed it.
            ScrollView { VStack(alignment: .leading, spacing: 10) {
                section(tr("Needs you", "Ждёт вас"), .needsYou, of(.needsYou))
                section(tr("In progress", "В работе"), .running, of(.running))
                if !of(.new).isEmpty {
                    title(tr("Open", "Открыты"), .new, of(.new).count).id(Todo.Status.new)
                    if let held {
                        Text(held.words).font(.ui(13)).foregroundStyle(Theme.muted)
                            .fixedSize(horizontal: false, vertical: true)
                            .padding(.leading, 4)
                            .accessibilityIdentifier("all.held")
                    }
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
                            HStack(alignment: .lastTextBaseline) {
                                title(tr("Done today", "Готово сегодня"), .done, today.count)
                                Spacer()
                                toHistory
                            }
                            .id(Todo.Status.done)
                            ForEach(today) { card($0, project: true) }
                            earlier
                        }
                    }
                }
            }
            .padding(.horizontal, 16).padding(.bottom, 24)
            }
            .onAppear { if let from, from != .needsYou { scroll.scrollTo(from, anchor: .top) } }
        }
        .background(Theme.ground)
        .navigationTitle(tr("Tasks", "Задачи"))
        .toolbar {
            if store.allTasks.contains(where: { $0.todo.status == .done }) {
                ToolbarItem(placement: .topBarTrailing) {
                    Button { Haptics.tap(); history = true } label: { Image(systemName: "chart.bar.fill").foregroundStyle(Theme.muted) }
                        .accessibilityLabel(tr("History of done tasks", "История сделанных задач"))
                        .accessibilityIdentifier("all.historyIcon")
                }
            }
        }
        .taskOver($over)
        .navigationDestination(isPresented: $history) { DoneHistory() }
        .overlay {
            if store.allTasks.isEmpty {
                VStack(spacing: 10) {
                    Text(tr("No tasks", "Задач нет")).font(.ui(18, .semibold)).foregroundStyle(Theme.text)
                    Text(tr("Ask for something in a project's chat, and it becomes a task.", "Попросите о чём-нибудь в чате проекта, и это станет задачей."))
                        .font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
                }
                .padding(32)
            }
        }
    }

    @ViewBuilder private func section(_ name: String, _ s: Todo.Status, _ list: [TaskRow]) -> some View {
        if !list.isEmpty {
            title(name, s, list.count).id(s)
            ForEach(list) { card($0, project: true) }
        }
    }

    /// To the history of the finished ones (`DoneHistory`), beside their title.
    private var toHistory: some View {
        Button { Haptics.tap(); history = true } label: {
            HStack(spacing: 5) {
                Image(systemName: "chart.bar.fill").font(.ui(11.5))
                Text(tr("History", "История")).font(.ui(13.5, .medium))
                Image(systemName: "chevron.right").font(.ui(10.5, .semibold)).foregroundStyle(Theme.faint)
            }
            .foregroundStyle(Theme.text)
            .padding(.leading, 12).padding(.trailing, 4).padding(.top, 12).padding(.bottom, 4)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("all.history")
    }

    /// Where the older ones went, at the end of today's.
    private var earlier: some View {
        Button { Haptics.tap(); history = true } label: {
            HStack(spacing: 10) {
                Image(systemName: "magnifyingglass").font(.ui(15, .medium)).foregroundStyle(Theme.muted)
                Text(tr("Done earlier: history and search", "Сделанные раньше: история и поиск")).font(.ui(15)).foregroundStyle(Theme.text)
                    .lineLimit(1).minimumScaleFactor(0.8)
                Spacer(minLength: 6)
                Image(systemName: "chevron.right").font(.ui(12, .semibold)).foregroundStyle(Theme.faint)
            }
            .padding(.horizontal, 16).frame(minHeight: 50)
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("all.earlier")
    }

    private func title(_ name: String, _ s: Todo.Status, _ n: Int) -> some View {
        Text("\(name) · \(n)").font(.ui(13.5, .medium).monospacedDigit())
            .foregroundStyle(s.color)
            .padding(.leading, 4).padding(.top, 12)
            .accessibilityIdentifier("all.section.\(name)")
    }

    private func card(_ r: TaskRow, project: Bool) -> some View {
        Button { open(r.chat, r.todo.id) } label: { TaskCard(task: r.todo, project: project ? r.project : nil, later: r.todo.isLater()) }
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
/// section, and a line for each one that needs the user. Those under way are lines in their projects' rows
/// (`ChatRow`), not here too.
struct TodayBlock: View {
    let tasks: [TaskRow]
    let all: (Todo.Status) -> Void
    let task: (TaskRow) -> Void

    private static let most = 3

    var body: some View {
        let need = tasks.filter { $0.todo.status == .needsYou }
        VStack(alignment: .leading, spacing: 0) {
            Text(tr("Today", "Сегодня")).font(.ui(13.5 * ChatRow.k, .medium)).foregroundStyle(Theme.muted)
                .padding(.horizontal, 16).padding(.top, 12)
            HStack(alignment: .top, spacing: 0) {
                count(need.count, tr("Needs you", "Ждёт вас"), .needsYou)
                count(tasks.count { $0.todo.status == .running }, tr("In progress", "В работе"), .running)
                count(tasks.count { $0.todo.status == .new }, tr("Open", "Открыты"), .new)
                TimelineView(.everyMinute) { ctx in count(tasks.count { $0.today(at: ctx.date) }, tr("Done", "Готово"), .done) }
            }
            .padding(.horizontal, 6)
            .padding(.bottom, need.isEmpty ? 6 : 2)
            ForEach(need.prefix(Self.most)) { line($0) }
            if need.count > Self.most {
                Button { all(.needsYou) } label: {
                    Text(tr("\(need.count - Self.most) more", "и ещё \(need.count - Self.most)")).font(.ui(13 * ChatRow.k)).foregroundStyle(Theme.muted)
                        .padding(.horizontal, 16).padding(.vertical, 6).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
            }
        }
        .padding(.bottom, need.isEmpty ? 0 : 8)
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
