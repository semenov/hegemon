import SwiftUI

/// What happened in all the projects, the latest first (the user, Dec 25: "we lack a feed of updates... for all projects at once"):
/// tasks added, begun, asking, answered, done or not, and new projects. A row leads to where it happened. The history of done
/// tasks is another thing: each once, with its report, a search and counts; here it's the order of events. No settings and no filters.
struct FeedView: View {
    @Environment(AppStore.self) private var store
    let go: (Route) -> Void
    @State private var list = FeedList()
    @State private var over: TaskOver?
    @State private var atTop = true
    @State private var getting: String?
    @State private var problem: ActionError?

    var body: some View {
        // By the minute: the day turns at 5:00, as in the history.
        TimelineView(.everyMinute) { ctx in
            let days = DoneDays(TaskDays(days: []), now: ctx.date)
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 0, pinnedViews: .sectionHeaders) {
                    ForEach(list.groups(days)) { g in
                        Section {
                            ForEach(g.rows) { r in
                                if r.id == list.firstSeen { seenLine }
                                row(r)
                                    .onAppear { if list.isNearEnd(r) { Task { await list.more(store) } } }
                            }
                        } header: {
                            Text(days.title(g.day)).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
                                .padding(.leading, 4).padding(.vertical, 8)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .background(Theme.ground)
                                .accessibilityIdentifier("feed.day")
                        }
                    }
                    if list.next != nil { older }
                }
                .padding(.horizontal, 16).padding(.bottom, 24)
                .readable()
            }
            .onScrollGeometryChange(for: Bool.self) { $0.contentOffset.y + $0.contentInsets.top < 60 } action: { _, top in atTop = top }
        }
        .background(Theme.ground)
        .overlay { if list.rows.isEmpty { empty } }
        .navigationTitle(tr("Activity", "Лента"))
        .navigationBarTitleDisplayMode(.inline)
        .task { await list.load(store) }
        // Something happened, or the Mac is back. Not while the user reads further down: the rows would move under the finger.
        .onChange(of: store.latest) { list.stale = true }
        .onChange(of: store.connection == .online) { list.stale = true }
        .onChange(of: list.stale && atTop) { _, now in if now { Task { await list.load(store) } } }
        .taskOver($over)
        .alert(problem?.title ?? "", isPresented: Binding(get: { problem != nil }, set: { if !$0 { problem = nil } })) {
            Button("OK") {}
        } message: {
            Text(problem?.message ?? "")
        }
    }

    // MARK: A row

    /// It still waits for the user: only then is it pink, a question answered since is the past.
    private func waits(_ r: FeedRow) -> Bool {
        (r.kind == "asked" || r.kind == "failed") && r.id == list.lastOf[r.task ?? ""]
            && store.allTasks.contains { $0.todo.id == r.task && $0.todo.status == .needsYou }
    }

    private func row(_ r: FeedRow) -> some View {
        let waits = waits(r)
        return Button { open(r) } label: {
            HStack(alignment: .top, spacing: 12) {
                FeedMark(row: r, waits: waits)
                VStack(alignment: .leading, spacing: 3) {
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        LinkedText(r.name, size: 15.5, weight: r.isQuiet ? .regular : .semibold, links: false)
                            .foregroundStyle(r.isQuiet ? Theme.muted : Theme.text).lineLimit(2)
                            .frame(maxWidth: .infinity, alignment: .leading)
                        if getting == r.id {
                            ProgressView().controlSize(.mini).tint(Theme.muted)
                        } else {
                            Text(TimeStamp.clock(r.date)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint)
                        }
                    }
                    Text(about(r, waits)).font(.ui(13)).fixedSize(horizontal: false, vertical: true)
                    if let words = r.words {
                        LinkedText(words, size: 14, links: false).foregroundStyle(waits ? Theme.attention : Theme.muted).lineLimit(waits ? 3 : 2)
                    }
                }
            }
            .multilineTextAlignment(.leading)
            .padding(.vertical, 10).padding(.horizontal, 4)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("feed." + r.kind)
    }

    /// "hegemon · New task, begun at once"
    private func about(_ r: FeedRow, _ waits: Bool) -> AttributedString {
        var what = AttributedString(r.what(waits: waits))
        what.foregroundColor = waits ? Theme.attention : r.kind == "done" ? Theme.accent : Theme.faint
        guard r.kind != "project", let p = store.among(r.project) else { return what }
        var name = AttributedString(p)
        name.foregroundColor = Theme.violet
        var dot = AttributedString(" · ")
        dot.foregroundColor = Theme.faint
        return name + dot + what
    }

    /// Between what came since the feed was last open and the rest.
    private var seenLine: some View {
        HStack(spacing: 10) {
            Rectangle().fill(Theme.accent.opacity(0.35)).frame(height: 1)
            Text(tr("New since last time is above", "Выше — новое с прошлого раза")).font(.ui(12.5)).foregroundStyle(Theme.accent).fixedSize()
            Rectangle().fill(Theme.accent.opacity(0.35)).frame(height: 1)
        }
        .padding(.vertical, 8)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("feed.seen")
    }

    private func open(_ r: FeedRow) {
        guard getting == nil else { return }
        Haptics.tap()
        let gone = tr("Couldn't open it", "Не удалось открыть")
        guard let chat = r.chat else {
            problem = ActionError(title: gone, message: tr("Its project's chat is gone.", "Чата её проекта больше нет."))
            return
        }
        guard let task = r.task, let key = r.key else { go(.chat(chat)); return }
        if store.allTasks.contains(where: { $0.todo.id == task }) {
            over = TaskOver(store, chat: chat, task: task)
            return
        }
        // Done a while ago: the Mac has them all.
        getting = r.id
        Task {
            defer { getting = nil }
            do {
                guard let t = try await store.findTask(key) else {
                    problem = ActionError(title: gone, message: tr("The task was deleted.", "Задачу удалили."))
                    return
                }
                let o = TaskOver(store, chat: chat, task: task)
                o.chat.found[task] = t.todo
                over = o
            } catch {
                problem = ActionError(title: gone, message: error.localizedDescription)
            }
        }
    }

    // MARK: The ends

    private var older: some View {
        Group {
            if list.failed {
                Button { Task { await list.more(store) } } label: {
                    Text(tr("Couldn't get the older ones. Try again", "Не удалось получить более старые. Попробовать снова")).font(.ui(14)).foregroundStyle(Theme.muted)
                }
                .buttonStyle(.plain)
            } else {
                ProgressView().tint(Theme.muted).onAppear { Task { await list.more(store) } }
            }
        }
        .id(list.next)
        .frame(maxWidth: .infinity).frame(height: 60)
    }

    @ViewBuilder private var empty: some View {
        if let p = list.problem {
            Text(p).font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center).padding(32)
        } else if !list.loaded {
            ProgressView().tint(Theme.muted)
        } else {
            Text(tr("Nothing has happened yet", "Пока ничего не происходило")).font(.ui(18, .semibold)).foregroundStyle(Theme.text)
        }
    }
}

/// What kind of a thing it was: a filled one is what matters most, done or waiting for the user.
struct FeedMark: View {
    let row: FeedRow
    var waits = false
    var size: CGFloat = 28

    var body: some View {
        let strong = waits || row.kind == "done"
        Image(systemName: row.icon).font(.ui(size * 0.43, .bold))
            .foregroundStyle(strong ? Theme.ground : color)
            .frame(width: size, height: size)
            .background(strong ? color : color.opacity(0.14), in: .circle)
            .accessibilityHidden(true)
    }

    private var color: Color {
        switch row.kind {
        case "asked", "failed": Theme.attention
        case "added", "answered": Theme.link
        case "project", "review": Theme.violet
        case "cancelled", "undone": Theme.muted
        default: Theme.accent
        }
    }
}

/// The way to the feed in the tasks' block on the main screen: the last thing that happened.
struct FeedLine: View {
    let row: FeedRow
    let open: () -> Void

    var body: some View {
        Button { Haptics.tap(); open() } label: {
            HStack(spacing: 7) {
                Text(tr("Activity", "Лента")).font(.ui(13.5 * ChatRow.k)).foregroundStyle(Theme.muted)
                    .fixedSize().padding(.trailing, 3)
                FeedMark(row: row, waits: row.kind == "asked" || row.kind == "failed", size: 19 * ChatRow.k)
                Text(row.name).font(.ui(14 * ChatRow.k)).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 6)
                Text(TimeStamp.clock(row.date)).font(.ui(12.5 * ChatRow.k).monospacedDigit()).foregroundStyle(Theme.faint).fixedSize()
                Image(systemName: "chevron.right").font(.ui(11 * ChatRow.k, .semibold)).foregroundStyle(Theme.muted)
            }
            .padding(.leading, 16).padding(.trailing, 14)
            .frame(minHeight: 44)
            .contentShape(Rectangle())
        }
        .buttonStyle(CardPress())
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(tr("Activity", "Лента") + ": " + row.what(waits: false) + ", " + row.name)
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier("today.feed")
    }
}

/// One thing that happened (backend/feed.go).
struct FeedRow: Decodable, Identifiable, Equatable, Sendable {
    let id: String
    let at: Double
    let kind: String
    let text: String?
    let who: String?
    let began: Bool?
    let again: Bool?
    let chat: String?
    let project: String
    let task: String?
    let key: String?
    let title: String?

    var date: Date { Date(timeIntervalSince1970: at / 1000) }
    var name: String { kind == "project" ? project : MD.plain(title ?? "") }
    /// Everyday things, beside those that ended or need the user.
    var isQuiet: Bool { ["added", "started", "answered", "reopened", "cancelled", "restored", "undone", "returned", "review"].contains(kind) }

    var icon: String {
        switch kind {
        case "added": "plus"
        case "started": "play.fill"
        case "asked": "questionmark"
        case "failed": "exclamationmark"
        case "answered": "arrowshape.turn.up.left.fill"
        case "done": "checkmark"
        case "reopened": "arrow.counterclockwise"
        case "cancelled": "xmark"
        case "restored", "undone": "arrow.uturn.backward"
        case "returned": "arrow.uturn.forward"
        case "review": "arrow.triangle.pull"
        case "project": "folder.fill"
        default: "circle.fill"
        }
    }

    func what(waits: Bool) -> String {
        switch kind {
        case "added":
            let new = Engine(by: text).map { tr("New task from \($0.name)", "Новая задача от \($0.name)") }
                ?? who.map { tr("New task from “\($0)”", "Новая задача от «\($0)»") } ?? (text == "hq" ? tr("New task from the general chat", "Новая задача из общего чата") : text == "schedule" ? tr("New task on schedule", "Новая задача по расписанию") : tr("New task", "Новая задача"))
            return began == true ? new + tr(", begun at once", ", сразу в работе") : new
        case "started": return again == true ? tr("At work again", "Снова в работе") : tr("Begun", "Началась")
        case "asked": return waits ? tr("Needs you", "Ждёт вас") : tr("Asked you", "Спросила вас")
        case "failed": return tr("Didn't go through", "Не получилось")
        case "answered": return tr("You answered", "Вы ответили")
        case "done": return tr("Done", "Готово")
        case "reopened": return tr("Taken up again", "Снова в работе")
        case "cancelled": return Todo.cancelled(by: who)
        case "restored": return tr("Returned to work", "Возвращена в работу")
        case "undone", "returned": return Todo.undoneWords(back: kind == "returned", by: tr("The agent", "Агент"), user: who == nil)
        case "review": return Todo.reviewed(who)
        case "project": return tr("New project in Lunokod", "Новый проект в Lunokod")
        default: return ""
        }
    }

    /// What was asked, answered or done.
    var words: String? {
        guard let text, !text.isEmpty else { return nil }
        switch kind {
        case "asked", "done", "cancelled": return MD.plain(text)
        case "failed": return MD.plain(ServerText.show(text))
        case "answered": return text // the user's own, as typed
        default: return nil
        }
    }
}

/// The part of the feed that's here: from the latest, a page after a page.
@MainActor @Observable
final class FeedList {
    struct Page: Decodable { @RowByRow var rows: [FeedRow]; let next: String }
    struct Group: Identifiable { let day: Date; var rows: [FeedRow]; var id: Date { day } }

    private(set) var rows: [FeedRow] = []
    private(set) var next: String?
    private(set) var loaded = false
    private(set) var problem: String?
    /// The next page didn't come.
    private(set) var failed = false
    var stale = false
    /// The latest row there was when the feed was last open here; stays while it's open.
    private var seen: Double?
    /// The first row the user has seen, if there are newer ones over it.
    private(set) var firstSeen: String?
    /// Each task's latest row.
    private(set) var lastOf: [String: String] = [:]
    @ObservationIgnored private var near: Set<String> = []
    @ObservationIgnored private var turn = 0
    @ObservationIgnored private var getting: String?

    /// The first page anew. The older ones here stay if they go on from it.
    func load(_ store: AppStore) async {
        turn += 1
        let mine = turn
        stale = false
        do {
            let p = try await store.loadFeed()
            guard mine == turn else { return }
            let key = "feedSeen." + (store.mac?.id ?? "")
            if !loaded, case let at = UserDefaults.standard.double(forKey: key), at > 0 { seen = at }
            if let top = p.rows.first { UserDefaults.standard.set(top.at, forKey: key) }
            let i = p.rows.last.flatMap { l in rows.firstIndex { $0.id == l.id } }
            withAnimation(rows.isEmpty ? nil : .snappy(duration: 0.25)) {
                if let i, next != p.next { put(p.rows + rows[(i + 1)...], next: rows.count > i + 1 ? next : p.next) } else { put(p.rows, next: p.next) }
            }
            (loaded, problem) = (true, nil)
        } catch {
            guard mine == turn, !Task.isCancelled else { return }
            if rows.isEmpty { problem = error.localizedDescription } // with rows here they stay; it's asked again once the Mac is back
        }
    }

    func more(_ store: AppStore) async {
        guard let next, getting != next else { return }
        getting = next
        failed = false
        defer { if getting == next { getting = nil } }
        do {
            let p = try await store.loadFeed(after: next)
            guard self.next == next else { return }
            let have = Set(rows.map(\.id))
            put(rows + p.rows.filter { !have.contains($0.id) }, next: p.next)
        } catch {
            if self.next == next { failed = true }
        }
    }

    private func put(_ all: [FeedRow], next n: String?) {
        rows = all
        next = n?.isEmpty == false ? n : nil
        near = Set(all.suffix(15).map(\.id))
        failed = false
        lastOf = all.reduce(into: [:]) { if let t = $1.task, $0[t] == nil { $0[t] = $1.id } }
        firstSeen = seen.flatMap { s in (all.first?.at ?? 0) > s ? all.first { $0.at <= s }?.id : nil }
    }

    func isNearEnd(_ r: FeedRow) -> Bool { next != nil && !failed && near.contains(r.id) }

    func groups(_ days: DoneDays) -> [Group] {
        var out: [Group] = []
        for r in rows {
            let day = days.day(r.date)
            if out.last?.day == day { out[out.count - 1].rows.append(r) } else { out.append(Group(day: day, rows: [r])) }
        }
        return out
    }
}
