import SwiftUI

/// Every project's tasks on one screen (the user asked, Dec 23), behind the Today block at the top of the
/// list, whose counts open it at their section. A task opens as a page over it, a project's name over its
/// open ones that project's tasks, and Back is here again, at the same place (`TaskOver`). On top a search over
/// all of them, done ones too, whenever that was; the way to those is the chart over Done today (the user picked it
/// from three, Dec 25: tools/tasks-entry-drafts).
struct AllTasksView: View {
    @Environment(AppStore.self) private var store
    /// The section to begin at.
    var from: Todo.Stage?
    @State private var over: TaskOver?
    @State private var history = false
    @State private var query = ""
    @State private var placed = false
    @State private var found = DoneList()
    /// The panel of a new task.
    @State private var adding = false
    @FocusState private var typing: Bool

    /// The screen is about now and stays short: of a hundred done today the latest, the rest are in the history.
    private static let latest = 5

    private var words: String { query.trimmingCharacters(in: .whitespacesAndNewlines) }

    private func open(_ chat: String, _ task: String? = nil) {
        Haptics.tap()
        typing = false
        over = TaskOver(store, chat: chat, task: task)
    }

    private func of(_ s: Todo.Stage) -> [TaskRow] { store.allTasks.filter { $0.todo.standing == s } }

    /// The open ones by project, each in its own order.
    private var projects: [(chat: String, name: String, tasks: [TaskRow])] {
        Dictionary(grouping: of(.new), by: \.chat).map { ($0.key, $0.value[0].project, $0.value) }
            .sorted { $0.name.lowercased() < $1.name.lowercased() }
    }

    /// The queues wait for the server's restart: the same in every project.
    private var held: AutoMode.Hold? { store.chats.lazy.compactMap { $0.auto?.held }.first }

    @Environment(\.isBesideList) private var besideList
    private var aside = Beside()

    var body: some View {
        // Not a Group: it gives each branch a search box of its own, and the first letter took the keyboard away.
        ZStack {
            if words.isEmpty { now } else { TasksFound(list: found, words: words, open: openFound) }
        }
        .scrollDismissesKeyboard(.immediately)
        .safeAreaInset(edge: .top, spacing: 0) {
            if !store.allTasks.isEmpty {
                SearchField(query: $query, hint: tr("Search all tasks", "Искать по всем задачам"), id: "all", typing: $typing)
            }
        }
        .task(id: words) { if !words.isEmpty { await found.ask(.init(q: words, open: true), store) } }
        // Something changed, or the Mac is back: what's found is asked again, at the top of the list.
        .onChange(of: store.allTasks) { if !words.isEmpty { found.stale = true } }
        .onChange(of: store.connection == .online) { if !words.isEmpty { found.stale = true } }
        .background(Theme.ground)
        .navigationTitle(tr("Tasks", "Задачи"))
        .navigationBarTitleDisplayMode(.inline)
        .safeAreaInset(edge: .bottom, spacing: 0) { if words.isEmpty, !typing, canAdd { addButton } }
        .panel(isPresented: $adding, height: 620) { NewTaskSheet().environment(store) }
        .taskOver($over)
        .navigationDestination(isPresented: $history) { DoneHistory().besideList(besideList).pushed(aside) }
        .overlay {
            if store.allTasks.isEmpty, store.schedules.isEmpty, store.askedTasks.isEmpty {
                if !store.listLoaded { ChatComes(store: store).padding(.horizontal, 16) } else { VStack(spacing: 10) {
                    Text(tr("No tasks", "Задач нет")).font(.ui(18, .semibold)).foregroundStyle(Theme.text)
                    Text(tr("Ask for something here or in a project's chat, and it becomes a task.", "Попросите о чём-нибудь здесь или в чате проекта, и это станет задачей."))
                        .font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
                }
                .padding(32) }
            }
        }
    }

    private func openFound(_ r: TaskRow) {
        open(r.chat, r.todo.id)
        over?.chat.rows[r.todo.id] = r.todo
    }

    /// There's a project to give it to.
    private var canAdd: Bool { store.listLoaded && !store.taskPlaces.isEmpty }

    private var addButton: some View {
        NewButton(task: true) { typing = false; adding = true }
            .padding(.top, 10).padding(.bottom, 8)
            .frame(maxWidth: .infinity)
            .background {
                LinearGradient(colors: [Theme.ground.opacity(0), Theme.ground.opacity(0.9)], startPoint: .top, endPoint: .bottom)
                    .ignoresSafeArea().allowsHitTesting(false)
            }
    }

    /// Why none of them starts just now.
    @ViewBuilder private var holding: some View {
        if let held {
            Text(held.words).font(.ui(13)).foregroundStyle(Theme.muted)
                .fixedSize(horizontal: false, vertical: true)
                .padding(.leading, 4)
                .accessibilityIdentifier("all.held")
        }
    }

    private var now: some View {
        let done = store.allTasks.filter { $0.todo.status == .done } // those in review too: they were done that day
        return ScrollViewReader { scroll in
            // Not a List, nor lazy: those guess the heights, and opened at a section they missed it.
            ScrollView { VStack(alignment: .leading, spacing: 10) {
                SchedulesRow(store: store).padding(.horizontal, 4)
                ForEach(store.askedTasks) { AskedTaskRow(asked: $0) }
                section(tr("Needs you", "Ждёт вас"), .needsYou, of(.needsYou))
                let works = Todo.works(of(.running), \.todo)
                if !works.isEmpty {
                    title(tr("In progress", "В работе"), .running, works.count).id(Todo.Stage.running)
                    ForEach(works, id: \.[0].id) { w in
                        if w.count == 1 { card(w[0], project: true) } else { shared(w) }
                    }
                }
                section(Todo.Stage.waitingName, .waiting, of(.waiting))
                if of(.new).isEmpty, !of(.waiting).isEmpty { holding }
                if !of(.new).isEmpty {
                    title(Todo.Stage.newName, .new, of(.new).count).id(Todo.Stage.new)
                    holding
                    ForEach(projects, id: \.chat) { p in
                        if store.among(p.name) != nil { Button { open(p.chat) } label: {
                            HStack(spacing: 5) {
                                Text(p.name).font(.ui(14, .semibold)).foregroundStyle(Theme.violet)
                                Image(systemName: "chevron.right").font(.ui(10.5, .semibold)).foregroundStyle(Theme.faint)
                                Spacer()
                            }
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .padding(.leading, 4).padding(.top, 4)
                        .accessibilityIdentifier("all.project") }
                        ForEach(p.tasks) { card($0, project: false) }
                    }
                }
                section(Todo.Stage.reviewName, .review, of(.review))
                if !done.isEmpty || store.taskDays != nil { // with nothing done today too: the way to the history
                    // By the minute: left open over 5:00, the day starts anew here as in the main screen's count.
                    TimelineView(.everyMinute) { ctx in
                        let today = done.filter { $0.today(at: ctx.date) }
                        VStack(alignment: .leading, spacing: 10) {
                            toHistory(today.count, ctx.date)
                            ForEach(today.prefix(Self.latest)) { card($0, project: true) }
                            if today.count > Self.latest { rest(today.count) }
                        }
                        .task(id: DaysAsked(ctx.date, store)) { await store.refreshTaskDays(for: TaskRow.dayStart(ctx.date)) }
                    }
                    .padding(.top, 12)
                    .id(Todo.Stage.done)
                }
                TimelineView(.everyMinute) { ctx in
                    let off = of(.cancelled).filter { $0.today(at: ctx.date) }
                    if !off.isEmpty {
                        VStack(alignment: .leading, spacing: 10) {
                            title(tr("Cancelled today", "Отменены сегодня"), .cancelled, off.count)
                            ForEach(off.prefix(Self.latest)) { card($0, project: true) }
                        }
                    }
                }
            }
            .padding(.horizontal, 16).padding(.bottom, 24)
            .readable()
            }
            // A moment later: with the search box over it, the scroll was still at no height as it appeared. Once only: also
            // back from a search or a task this appears again.
            .task {
                guard !placed else { return }
                placed = true
                guard let from, from != .needsYou else { return }
                try? await Task.sleep(for: .milliseconds(20))
                scroll.scrollTo(from, anchor: .top)
            }
        }
    }

    @ViewBuilder private func section(_ name: String, _ s: Todo.Stage, _ list: [TaskRow]) -> some View {
        if !list.isEmpty {
            title(name, s, list.count).id(s)
            ForEach(list) { card($0, project: true) }
        }
    }

    /// Done today, with the last two weeks: the way to the history of the finished ones (`DoneHistory`).
    private func toHistory(_ today: Int, _ now: Date) -> some View {
        Button { Haptics.tap(); typing = false; history = true } label: {
            VStack(alignment: .leading, spacing: 10) {
                HStack(spacing: 5) {
                    Text(tr("Done today", "Готово сегодня") + " · \(today)").font(.ui(14, .semibold).monospacedDigit()).foregroundStyle(Theme.accent)
                    Spacer(minLength: 8)
                    Text(tr("History", "История")).font(.ui(13.5, .medium)).foregroundStyle(Theme.text)
                    Image(systemName: "chevron.right").font(.ui(11, .semibold)).foregroundStyle(Theme.muted)
                }
                if let d = store.taskDays { LatelyBars(days: d.lately(today, now: now), height: 40, spacing: 5) }
            }
            .padding(.leading, 16).padding(.trailing, 14).padding(.vertical, 12)
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(tr("Done today: \(today). History", "Готово сегодня: \(today). История"))
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier("all.history")
    }

    /// Where the others done today are.
    private func rest(_ n: Int) -> some View {
        Button { Haptics.tap(); typing = false; history = true } label: {
            HStack(spacing: 10) {
                Text(tr("All \(n) done today", "Все \(n) за сегодня")).font(.ui(15)).foregroundStyle(Theme.text)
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

    private func title(_ name: String, _ s: Todo.Stage, _ n: Int) -> some View {
        Text("\(name) · \(n)").font(.ui(13.5, .medium).monospacedDigit())
            .foregroundStyle(s.color)
            .padding(.leading, 4).padding(.top, 12)
            .accessibilityIdentifier("all.section.\(name)")
    }

    private func shared(_ w: [TaskRow]) -> some View {
        SharedCard(tasks: w.map(\.todo), project: store.among(w[0].project), later: w[0].todo.isLater) { open(w[0].chat, $0.id) } session: {
            Haptics.tap()
            typing = false
            over = TaskOver(store, chat: w[0].chat, task: w[0].todo.id, session: true)
        }
        .openBeside(w.map(\.todo.id), of: w[0].chat)
    }

    private func card(_ r: TaskRow, project: Bool) -> some View {
        Button { open(r.chat, r.todo.id) } label: { TaskCard(task: r.todo, project: project ? store.among(r.project) : nil, later: r.todo.isLater).openBeside([r.todo.id], of: r.chat) }
            .buttonStyle(.plain)
            .accessibilityIdentifier("all.task")
    }
}

/// When the small charts' days are asked for: the Mac is there, a new day.
private struct DaysAsked: Equatable {
    let day: Date, online: Bool
    @MainActor init(_ now: Date, _ store: AppStore) { (day, online) = (TaskRow.dayStart(now), store.connection == .online) }
}

/// What a search over all the tasks found: those going on by state, as on the screen under it, then the done ones, the
/// latest first, the older fetched on the way down.
private struct TasksFound: View {
    @Environment(AppStore.self) private var store
    let list: DoneList
    let words: String
    let open: (TaskRow) -> Void
    @State private var atTop = true
    @State private var noChat = false

    private struct Hit: Identifiable { let row: TaskRow, found: String?; var id: String { row.todo.id } }

    /// A server from before the search over open ones: those here, by what the app has of them.
    private var going: [Hit] {
        if let o = list.open { return o.map { Hit(row: $0.row, found: $0.found) } }
        guard list.loaded || list.problem != nil else { return [] }
        let parts = Self.plain(words).split(separator: " ")
        return store.allTasks.filter { r in
            let t = Self.plain([r.todo.key, r.todo.title, r.todo.text, r.todo.skipped].compactMap { $0 }.joined(separator: "\n"))
            return r.todo.done == nil && parts.allSatisfy { t.contains($0) }
        }.map { Hit(row: $0, found: nil) }
    }

    private static func plain(_ s: String) -> String {
        s.lowercased().replacingOccurrences(of: "ё", with: "е").replacingOccurrences(of: "\u{2011}", with: "-")
    }

    var body: some View {
        let going = going
        ScrollViewReader { scroll in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 10) {
                    Color.clear.frame(height: 0).id("top")
                    section(tr("Needs you", "Ждёт вас"), .needsYou, going)
                    section(tr("In progress", "В работе"), .running, going)
                    section(Todo.Stage.waitingName, .waiting, going)
                    section(Todo.Stage.newName, .new, going)
                    if !list.rows.isEmpty {
                        // The days count the done ones alone.
                        let off = list.rows.count { $0.row.todo.status == .cancelled }
                        title(off == 0 ? tr("Done", "Готово") : tr("Done and cancelled", "Готово и отменено"), .done, max(list.rows.count, off + (list.days?.days.reduce(0) { $0 + $1.n } ?? 0)))
                        ForEach(list.rows) { r in
                            card(Hit(row: r.row, found: r.found))
                                .onAppear { if list.isNearEnd(r) { Task { await list.more(store) } } }
                        }
                        OlderRows(list: list)
                    }
                }
                .padding(.horizontal, 16).padding(.bottom, 24)
                .readable()
            }
            .onScrollGeometryChange(for: Bool.self) { $0.contentOffset.y + $0.contentInsets.top < 60 } action: { _, top in atTop = top }
            .onChange(of: words) { scroll.scrollTo("top", anchor: .top) }
        }
        // Not while the user reads further down: the rows would move under the finger.
        .onChange(of: list.stale && atTop) { _, now in if now { Task { await list.load(store) } } }
        .overlay { if going.isEmpty && list.rows.isEmpty { empty } }
        .alert(tr("Couldn't open it", "Не удалось открыть"), isPresented: $noChat) {
            Button("OK") {}
        } message: {
            Text(tr("Its project's chat is gone.", "Чата её проекта больше нет."))
        }
    }

    @ViewBuilder private func section(_ name: String, _ s: Todo.Stage, _ all: [Hit]) -> some View {
        let some = all.filter { $0.row.todo.standing == s }
        if !some.isEmpty {
            title(name, s, some.count)
            ForEach(some) { card($0) }
        }
    }

    private func title(_ name: String, _ s: Todo.Stage, _ n: Int) -> some View {
        Text("\(name) · \(n)").font(.ui(13.5, .medium).monospacedDigit()).foregroundStyle(s.color)
            .padding(.leading, 4).padding(.top, 12)
            .accessibilityIdentifier("found.section.\(name)")
    }

    private func card(_ h: Hit) -> some View {
        Button { if h.row.chat.isEmpty { Haptics.tap(); noChat = true } else { open(h.row) } } label: {
            TaskCard(task: h.row.todo, project: store.among(h.row.project), later: h.row.todo.isLater, found: h.found, more: h.row.todo.mates(store.allTasks.lazy.map(\.todo)))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("found.task")
    }

    @ViewBuilder private var empty: some View {
        Group {
            if let problem = list.problem {
                Text(problem).font(.ui(14.5)).foregroundStyle(Theme.muted)
            } else if !list.loaded {
                ProgressView().tint(Theme.muted)
            } else {
                VStack(spacing: 10) {
                    Text(tr("Nothing found", "Ничего не нашлось")).font(.ui(18, .semibold)).foregroundStyle(Theme.text)
                    Text(tr("It looks in the names, texts, reports and numbers of all tasks.", "Поиск идёт по названиям, текстам, отчётам и номерам всех задач."))
                        .font(.ui(14.5)).foregroundStyle(Theme.muted)
                }
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("found.empty")
            }
        }
        .multilineTextAlignment(.center).padding(32)
    }
}

extension TaskRow {
    /// Finished or cancelled today, by this device's clock and a day that starts at 5:00.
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

/// The way into the tasks, at the top of the list (the user, Dec 23: "see from the main screen what was done today, what
/// is being done, what's ahead"; Dec 25: "it isn't even obvious it can be tapped", and picked this of three): the
/// title opens all of them, a count its section, the line of done ones their history, and there's a line for each one
/// that needs the user. Those under way are lines in their projects' rows (`ChatRow`), not here too.
struct TodayBlock: View {
    @Environment(AppStore.self) private var store
    let tasks: [TaskRow]
    let all: (Todo.Stage?) -> Void
    let history: () -> Void
    let feed: () -> Void
    let task: (TaskRow) -> Void

    private static let most = 3

    var body: some View {
        let need = tasks.filter { $0.todo.status == .needsYou }
        VStack(alignment: .leading, spacing: 0) {
            Button { Haptics.tap(); all(nil) } label: {
                HomeHead(icon: "checklist", title: tr("Tasks", "Задачи"), tint: Theme.violet, note: tr("All", "Все"))
            }
            .buttonStyle(CardPress())
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(tr("All tasks", "Все задачи"))
            .accessibilityAddTraits(.isButton)
            .accessibilityIdentifier("today.all")
            HStack(alignment: .top, spacing: 0) {
                count(need.count, tr("Needs you", "Ждёт вас"), .needsYou)
                count(Todo.works(tasks.filter { $0.todo.standing == .running }, \.todo).count, tr("In progress", "В работе"), .running)
                let waiting = tasks.count { $0.todo.standing == .waiting }
                if waiting > 0 { count(waiting, Todo.Stage.waitingName, .waiting) }
                count(tasks.count { $0.todo.standing == .new }, Todo.Stage.newName, .new)
            }
            .padding(.bottom, 2)
            // They stand in the inbox, over this.
            let lines = store.inbox == nil ? need : []
            ForEach(lines.prefix(Self.most)) { line($0) }
            if lines.count > Self.most {
                Button { all(.needsYou) } label: {
                    Text(tr("\(need.count - Self.most) more", "и ещё \(need.count - Self.most)")).font(.ui(13 * ChatRow.k)).foregroundStyle(Theme.muted)
                        .padding(.horizontal, 16).padding(.vertical, 6).contentShape(Rectangle())
                }
                .buttonStyle(CardPress())
            }
            Rectangle().fill(Theme.line).frame(height: 1).padding(.horizontal, 16).padding(.top, 2)
            TimelineView(.everyMinute) { ctx in
                done(tasks.count { $0.todo.status == .done && $0.today(at: ctx.date) }, ctx.date)
                    .task(id: DaysAsked(ctx.date, store)) { await store.refreshTaskDays(for: TaskRow.dayStart(ctx.date)) }
            }
            if let last = store.latest {
                Rectangle().fill(Theme.line).frame(height: 1).padding(.horizontal, 16)
                FeedLine(row: last, open: feed)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised)
        .clipShape(.rect(cornerRadius: 18, style: .continuous))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("today")
    }

    /// Only this counts a day; the bars are the last two weeks.
    private func done(_ n: Int, _ now: Date) -> some View {
        Button { Haptics.tap(); history() } label: {
            HStack(spacing: 7) {
                Text("\(n)").font(.ui(18 * ChatRow.k, .semibold).monospacedDigit()).foregroundStyle(n == 0 ? Theme.faint : Theme.accent)
                    .contentTransition(.numericText())
                Text(tr("done today", "готово сегодня")).font(.ui(13.5 * ChatRow.k)).foregroundStyle(Theme.muted).lineLimit(1)
                Spacer(minLength: 8)
                if let d = store.taskDays { LatelyBars(days: d.lately(n, now: now)).frame(width: 118) }
                Image(systemName: "chevron.right").font(.ui(11 * ChatRow.k, .semibold)).foregroundStyle(Theme.muted)
            }
            .padding(.leading, 16).padding(.trailing, 14)
            .frame(minHeight: 44)
            .contentShape(Rectangle())
        }
        .buttonStyle(CardPress())
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(tr("Done today: \(n)", "Готово сегодня: \(n)"))
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier("today.Done")
    }

    private func count(_ n: Int, _ name: String, _ s: Todo.Stage) -> some View {
        Button { Haptics.tap(); all(s) } label: {
            VStack(spacing: 1) { // in the middle
                Text("\(n)").font(.ui(22 * ChatRow.k, .semibold).monospacedDigit()).foregroundStyle(n == 0 ? Theme.faint : s.color)
                    .contentTransition(.numericText())
                Text(name).font(.ui(12.5 * ChatRow.k)).foregroundStyle(Theme.muted).lineLimit(1).minimumScaleFactor(0.8)
            }
            .frame(maxWidth: .infinity)
            .padding(.horizontal, 4).padding(.top, 1).padding(.bottom, 6)
            .contentShape(Rectangle())
        }
        .buttonStyle(CardPress())
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(name): \(n)")
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier("today.\(name)")
    }

    private func line(_ r: TaskRow) -> some View {
        Button { Haptics.tap(); task(r) } label: {
            HStack(spacing: 10) {
                Capsule().fill(r.todo.edge).frame(width: 3, height: 17 * ChatRow.k)
                LinkedText(r.todo.name, size: 15 * ChatRow.k, links: false).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 6)
                Text(store.among(r.project) ?? "").font(.ui(13 * ChatRow.k)).foregroundStyle(Theme.faint).lineLimit(1).layoutPriority(1)
            }
            .padding(.horizontal, 16).padding(.vertical, 7)
            .contentShape(Rectangle())
        }
        .buttonStyle(CardPress())
        .accessibilityIdentifier("today.task")
    }
}
