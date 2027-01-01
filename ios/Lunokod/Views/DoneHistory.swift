import SwiftUI

/// Behind the screen of all the tasks: every finished one, and how they go (the user picked the tabs, Dec 25).
struct DoneHistory: View {
    @Environment(AppStore.self) private var store
    @State var tab = Tab.tasks

    enum Tab: CaseIterable {
        case tasks, stats, usage
        var name: String { self == .tasks ? tr("Tasks", "Задачи") : self == .usage ? tr("Usage", "Расход") : tr("Statistics", "Статистика") }
    }

    var body: some View {
        // The tasks stay below, with what was searched for and how far down they were.
        ZStack {
            DoneTasks(shown: tab == .tasks)
                .opacity(tab == .tasks ? 1 : 0)
                .allowsHitTesting(tab == .tasks)
                .accessibilityHidden(tab != .tasks)
            if tab == .stats { DoneStats() }
            if tab == .usage { UsageView() }
        }
        .safeAreaInset(edge: .top, spacing: 0) {
            ChoiceBar(all: store.server?.can("usage") == true || tab == .usage ? Tab.allCases : [.tasks, .stats], name: \.name, id: "history.tab", picked: tab, fill: Theme.raised) { tab = $0 }
                .padding(.horizontal, 16).padding(.top, 4).padding(.bottom, 8)
                .readable()
                .background(Theme.ground)
        }
        .background(Theme.ground)
        .navigationTitle(tab == .usage ? UsageView.title : tr("Done tasks", "Сделанные задачи"))
        .navigationBarTitleDisplayMode(.inline)
    }
}

/// Every finished task (the user, Dec 24: how to show them when there are hundreds and thousands), behind the
/// screen of all the tasks, which is about now: the chart on top, the tasks by day below, the older ones fetched
/// on the way down, and a search over all of them with the projects beside it. A bar leads to its day: the list goes on
/// from there, so nothing between has to be fetched.
struct DoneTasks: View {
    let shown: Bool
    @Environment(AppStore.self) private var store
    @State private var list = DoneList()
    @State private var query = ""
    @State private var project: String?
    @State private var scale = DoneBar.Scale.days
    @State private var picked: Date?
    @State private var over: TaskOver?
    @State private var noChat = false
    @State private var atTop = true
    @FocusState private var typing: Bool

    private var words: String { query.trimmingCharacters(in: .whitespacesAndNewlines) }

    var body: some View {
        // By the minute: the day turns at 5:00 here as in Today's count.
        TimelineView(.everyMinute) { ctx in
            let days = DoneDays(list.days ?? store.taskDays ?? TaskDays(days: []), project: project, now: ctx.date)
            ScrollViewReader { scroll in
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 10, pinnedViews: .sectionHeaders) {
                        if store.taskDays?.days.isEmpty == false {
                            VStack(alignment: .leading, spacing: 12) {
                                if words.isEmpty { DoneChart(days: days, scale: $scale, picked: $picked) }
                                projects(days)
                            }
                            .padding(.top, 4)
                            .id("top")
                        }
                        tasks(days)
                    }
                    .padding(.horizontal, 16).padding(.bottom, 24)
                    .readable()
                }
                .scrollDismissesKeyboard(.immediately)
                .onScrollGeometryChange(for: Bool.self) { $0.contentOffset.y + $0.contentInsets.top < 60 } action: { _, top in atTop = top }
                .onChange(of: words) { scroll.scrollTo("top", anchor: .top) }
            }
            .overlay { if list.rows.isEmpty { empty } }
            .task(id: asked(days)) { await list.ask(asked(days), store) }
        }
        .safeAreaInset(edge: .top, spacing: 0) {
            SearchField(query: $query, hint: tr("Words or a task's number", "Слова или номер задачи"), id: "history", typing: $typing)
        }
        .background(Theme.ground)
        .onChange(of: shown) { typing = false }
        .taskOver($over)
        .alert(tr("Couldn't open it", "Не удалось открыть"), isPresented: $noChat) {
            Button("OK") {}
        } message: {
            Text(tr("Its project's chat is gone.", "Чата её проекта больше нет."))
        }
        // One finished, reopened or deleted, or the Mac is back. Not while the user reads further down:
        // the rows would move under the finger; then once they're at the top again.
        .onChange(of: Wants(done: store.allTasks.filter { $0.todo.done != nil }.map(\.id), online: store.connection == .online)) { list.stale = true }
        .onChange(of: list.stale && atTop) { _, now in if now { Task { await list.load(store) } } }
    }

    private struct Wants: Equatable { let done: [String]; let online: Bool }

    private func asked(_ days: DoneDays) -> Ask {
        Ask(q: words, project: project, before: words.isEmpty ? picked.map { days.end($0, scale) } : nil)
    }

    /// `open`: a search has those not done yet too.
    struct Ask: Equatable { var q = "", project: String?, before: Date?, open = false }

    // MARK: The projects

    /// Every project with finished tasks, the most first, always in the same order; the numbers are the picked bar's, or
    /// what the search found.
    @ViewBuilder private func projects(_ days: DoneDays) -> some View {
        let all = (store.taskDays?.days ?? []).reduce(into: [String: Int]()) { $0.merge($1.projects, uniquingKeysWith: +) }
        let names = all.sorted { ($1.value, $0.key.lowercased()) < ($0.value, $1.key.lowercased()) }.map(\.key)
        if names.count > 1 {
            let found = words.isEmpty ? days.projects(picked, scale) : (list.days?.days ?? []).reduce(into: [:]) { $0.merge($1.projects, uniquingKeysWith: +) }
            ScrollView(.horizontal) {
                HStack(spacing: 8) {
                    chip(nil, found.values.reduce(0, +))
                    ForEach(names, id: \.self) { chip($0, found[$0] ?? 0) }
                }
                .padding(.horizontal, 16)
            }
            .scrollIndicators(.hidden)
            .scrollBounceBehavior(.always, axes: .horizontal) // or iOS 26 takes the drag for Back
            .padding(.horizontal, -16)
        }
    }

    private func chip(_ name: String?, _ n: Int) -> some View {
        let on = project == name
        return Button {
            Haptics.tap()
            withAnimation(.snappy(duration: 0.25)) { project = on ? nil : name }
        } label: {
            HStack(spacing: 6) {
                Text(name ?? tr("All", "Все")).font(.ui(14, .medium)).foregroundStyle(name == nil ? Theme.text : Theme.violet)
                Text("\(n)").font(.ui(13).monospacedDigit()).foregroundStyle(n == 0 ? Theme.faint : Theme.muted)
            }
            .lineLimit(1)
            .padding(.horizontal, 13).frame(height: 36)
            .background(on ? Color.white.opacity(0.16) : Theme.raised, in: .capsule)
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(name ?? tr("All", "Все")): \(n)")
        .accessibilityAddTraits(on ? [.isButton, .isSelected] : .isButton)
        .accessibilityIdentifier(name == nil ? "history.all" : "history.project")
    }

    // MARK: The tasks

    @ViewBuilder private func tasks(_ days: DoneDays) -> some View {
        ForEach(list.groups(days)) { g in
            Section {
                ForEach(g.rows) { r in
                    Button { open(r) } label: { TaskCard(task: r.row.todo, project: project == nil ? store.among(r.row.project) : nil, found: r.found) }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("history.task")
                        .onAppear { if list.isNearEnd(r) { Task { await list.more(store) } } }
                }
            } header: {
                // Those cancelled that day are here too, and not counted.
                let n = max(days.count(g.day), g.rows.count { $0.row.todo.status == .done })
                Text(days.title(g.day) + (n > 0 ? " · \(n)" : ""))
                    .font(.ui(13.5, .medium).monospacedDigit()).foregroundStyle(Theme.accent)
                    .padding(.leading, 4).padding(.vertical, 6)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Theme.ground)
                    .accessibilityIdentifier("history.day")
            }
        }
        OlderRows(list: list)
    }

    private func open(_ r: DoneList.Row) {
        Haptics.tap()
        typing = false
        guard !r.row.chat.isEmpty else { noChat = true; return }
        let o = TaskOver(store, chat: r.row.chat, task: r.row.todo.id)
        o.chat.rows[r.row.todo.id] = r.row.todo
        over = o
    }

    @ViewBuilder private var empty: some View {
        if let problem = list.problem {
            note(nil, problem)
        } else if !list.loaded {
            ProgressView().tint(Theme.muted)
        } else if !words.isEmpty {
            note(tr("Nothing found", "Ничего не нашлось"), tr("It looks in the names, texts, reports and numbers of done tasks.", "Поиск идёт по названиям, текстам, отчётам и номерам сделанных задач."))
        } else if store.taskDays?.days.isEmpty != false {
            note(tr("Nothing done yet", "Сделанных задач пока нет"), tr("Once a task is done, it's here.", "Когда задача будет сделана, она появится здесь."))
        }
    }

    private func note(_ title: String?, _ text: String) -> some View {
        VStack(spacing: 10) {
            if let title { Text(title).font(.ui(18, .semibold)).foregroundStyle(Theme.text) }
            Text(text).font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
        }
        .padding(32)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("history.empty")
    }
}

/// At the end of the finished ones here: the older are on their way, or didn't come.
struct OlderRows: View {
    @Environment(AppStore.self) private var store
    let list: DoneList

    var body: some View {
        if list.next != nil {
            Group {
                if list.failed {
                    Button { Task { await list.more(store) } } label: {
                        Text(tr("Couldn't get the older ones. Try again", "Не удалось получить более старые. Попробовать снова")).font(.ui(14)).foregroundStyle(Theme.muted)
                    }
                    .buttonStyle(.plain)
                } else {
                    ProgressView().tint(Theme.muted)
                        .onAppear { Task { await list.more(store) } }
                }
            }
            .id(list.next)
            .frame(maxWidth: .infinity).frame(height: 60)
        }
    }
}

/// The box over the history, over all the tasks and, on the Mac, over the list of chats. Stays while the list slides: with thousands the way back up is long.
struct SearchField: View {
    @Binding var query: String
    let hint: String
    /// What its parts are called in the UI tests.
    let id: String
    var typing: FocusState<Bool>.Binding
    /// What it lies on.
    var ground = Theme.ground

    var body: some View {
        HStack(spacing: 10) {
            Image(systemName: "magnifyingglass").font(.ui(15, .semibold)).foregroundStyle(Theme.muted)
            TextField(hint, text: $query)
                .font(.ui(16)).foregroundStyle(Theme.text).tint(Theme.accent)
                .focused(typing)
                .submitLabel(.search)
                .autocorrectionDisabled()
                .textInputAutocapitalization(.never)
                .accessibilityIdentifier("\(id).query")
            if !query.isEmpty {
                Button { Haptics.tap(); query = "" } label: {
                    Image(systemName: "xmark.circle.fill").font(.ui(15)).foregroundStyle(Theme.muted)
                        .frame(width: 40, height: 44).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(tr("Clear", "Очистить"))
                .accessibilityIdentifier("\(id).clear")
            }
        }
        .padding(.leading, 14).padding(.trailing, query.isEmpty ? 14 : 2)
        .frame(height: 44)
        .background(Theme.raised, in: .capsule)
        .contentShape(Capsule())
        .onTapGesture { typing.wrappedValue = true }
        .padding(.horizontal, 16).padding(.top, 4).padding(.bottom, 8)
        .readable()
        .background(ground)
    }
}

/// The part of the history that's here: from the latest asked for, a page after a page.
@MainActor @Observable
final class DoneList {
    struct Row: Decodable, Identifiable {
        let row: TaskRow
        /// Where a search found it, if the card doesn't show that.
        let found: String?
        var id: String { row.todo.id }
        private enum Keys: String, CodingKey { case found }
        init(from d: Decoder) throws {
            row = try TaskRow(from: d)
            found = try d.container(keyedBy: Keys.self).decodeIfPresent(String.self, forKey: .found)
        }
    }
    struct Page: Decodable { @RowByRow var tasks: [Row]; let next: String; @RowByRowIfAny var open: [Row]? }
    struct Group: Identifiable { let day: Date; var rows: [Row]; var id: Date { day } }

    private(set) var rows: [Row] = []
    private(set) var next: String?
    /// Those not done yet that a search found, if asked for; nil: the Mac's server is from before that.
    private(set) var open: [Row]?
    /// The days with what the search finds; nil without one: the store has them all.
    private(set) var days: TaskDays?
    private(set) var loaded = false
    private(set) var problem: String?
    /// The next page didn't come.
    private(set) var failed = false
    var stale = false
    private var asked = DoneTasks.Ask()
    @ObservationIgnored private var near: Set<String> = []
    @ObservationIgnored private var turn = 0
    /// The page on its way.
    @ObservationIgnored private var getting: String?

    func ask(_ a: DoneTasks.Ask, _ store: AppStore) async {
        // Typed on: only the last word counts.
        if a.q != asked.q, !a.q.isEmpty {
            try? await Task.sleep(for: .milliseconds(200))
            if Task.isCancelled { return }
        }
        asked = a
        await load(store)
    }

    /// From the top, as last asked for.
    func load(_ store: AppStore) async {
        turn += 1
        let mine = turn, a = asked
        stale = false
        do {
            async let all = store.loadTaskDays()
            async let some = a.q.isEmpty ? nil : store.loadTaskDays(a.q)
            async let page = store.loadHistory(a)
            let (d, f, p) = try await (all, some, page)
            guard mine == turn else { return }
            withAnimation(rows.isEmpty ? nil : .snappy(duration: 0.25)) {
                store.taskDays = d
                days = f
                open = p.open
                put(p, over: [])
            }
            (loaded, problem) = (true, nil)
        } catch {
            // Cancelled: another question is on its way.
            guard mine == turn, !Task.isCancelled else { return }
            // With rows here they stay; once the Mac is back it's asked again.
            if rows.isEmpty { problem = error.localizedDescription }
        }
    }

    func more(_ store: AppStore) async {
        guard let next, getting != next else { return }
        getting = next
        failed = false
        defer { if getting == next { getting = nil } }
        let mine = turn
        do {
            let p = try await store.loadHistory(asked, after: next)
            if mine == turn { put(p, over: rows) }
        } catch {
            if mine == turn { failed = true }
        }
    }

    private func put(_ p: Page, over: [Row]) {
        let have = Set(over.map(\.id))
        rows = over + p.tasks.filter { !have.contains($0.id) }
        next = p.next.isEmpty ? nil : p.next
        near = Set(rows.suffix(15).map(\.id))
        failed = false
    }

    func isNearEnd(_ r: Row) -> Bool { next != nil && !failed && near.contains(r.id) }

    func groups(_ days: DoneDays) -> [Group] {
        var out: [Group] = []
        for r in rows {
            let day = days.day(Date(timeIntervalSince1970: (r.row.todo.done ?? 0) / 1000))
            if out.last?.day == day { out[out.count - 1].rows.append(r) } else { out.append(Group(day: day, rows: [r])) }
        }
        return out
    }
}
