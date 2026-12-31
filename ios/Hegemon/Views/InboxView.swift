import SwiftUI

/// What waits for you from all the projects, or from one (`chat`), then what has been closed, the latest first (the user, Dec 27: "let's make an inbox in the app").
struct InboxView: View {
    @Environment(AppStore.self) private var store
    var chat: String?
    @State private var over: TaskOver?
    @State private var past: [InboxEntry] = []
    @State private var more = false
    @State private var loaded = false
    @State private var getting = false
    @State private var problem: String?

    var body: some View {
        let open = (store.inbox?.open ?? []).filter { !store.closedHere.contains($0.id) && (chat == nil || $0.chat == chat) }
        let wait = open.filter(\.waits), read = open.filter { !$0.waits }
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 10) {
                if wait.isEmpty { nothing } else {
                    title(tr("Waiting for you", "Ждут вас") + " · \(wait.count)", Theme.attention)
                    ForEach(wait) { row($0) }
                }
                if !read.isEmpty {
                    title(tr("Important", "Важное") + " · \(read.count)", Theme.accent)
                    ForEach(read) { row($0) }
                }
                if !past.isEmpty {
                    title(tr("Closed", "Закрытые"), Theme.muted)
                    // An id of its own: under the one it had above, the lazy stack moves the row here as it was drawn, still asking (hgm-j3byf6).
                    ForEach(past, id: \.closedRow) { e in
                        row(e).onAppear { if more, e.id == past.last?.id { Task { await older() } } }
                    }
                }
                if let problem { Text(problem).font(.ui(14)).foregroundStyle(Theme.muted).padding(.top, 8) }
                else if !loaded || getting { ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.top, 20) }
            }
            .padding(.horizontal, 16).padding(.top, 6).padding(.bottom, 24)
            .readable()
        }
        .background(Theme.ground)
        .navigationTitle(chat == nil ? tr("Inbox", "Входящие") : tr("Questions", "Вопросы"))
        .navigationBarTitleDisplayMode(.inline)
        .task(id: Key(at: store.inbox?.history, online: store.connection == .online)) { await load() }
        .taskOver($over)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("inbox")
    }

    private struct Key: Equatable { let at: Double?, online: Bool }

    private func mine(_ p: AppStore.InboxPage) -> [InboxEntry] { p.rows.filter { chat == nil || $0.chat == chat } }

    /// The first page anew; what was scrolled to further down stays.
    private func load() async {
        do {
            let p = try await store.inboxHistory()
            let new = mine(p), ids = Set(p.rows.map(\.id))
            let rest = past.filter { !ids.contains($0.id) }
            withAnimation(loaded ? .snappy : nil) { past = new + rest }
            if rest.isEmpty { (more, last) = (p.more, p.rows.last?.id) }
            (loaded, problem) = (true, nil)
            if chat != nil, past.count < 8, more { await older() }
        } catch {
            if !Task.isCancelled, !loaded { (problem, loaded) = (error.localizedDescription, true) }
        }
    }

    /// Of all the projects' rows, not only of those shown.
    @State private var last: String?

    private func older() async {
        guard !getting, more, let from = last else { return }
        getting = true
        defer { getting = false }
        // One project's may be far apart.
        for _ in 0..<6 {
            guard more, let p = try? await store.inboxHistory(before: last ?? from) else { return }
            let ids = Set(past.map(\.id)), new = mine(p).filter { !ids.contains($0.id) }
            past += new
            (more, last) = (p.more, p.rows.last?.id ?? last)
            if !new.isEmpty { return }
        }
    }

    private var nothing: some View {
        VStack(spacing: 8) {
            Image(systemName: "tray").font(.ui(26)).foregroundStyle(Theme.faint)
            Text(tr("Nothing waits for you", "Вас ничего не ждёт")).font(.ui(17, .semibold)).foregroundStyle(Theme.text)
            Text(tr("Questions, requests for a permission and important news from all the projects come here.", "Сюда приходят вопросы, просьбы о разрешении и важные новости из всех проектов."))
                .font(.ui(14)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
        }
        .frame(maxWidth: .infinity).padding(.horizontal, 20).padding(.vertical, 30)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("inbox.empty")
    }

    private func title(_ s: String, _ c: Color) -> some View {
        Text(s).font(.ui(13.5, .medium).monospacedDigit()).foregroundStyle(c).padding(.leading, 4).padding(.top, 10)
            .accessibilityAddTraits(.isHeader)
    }

    private func row(_ e: InboxEntry) -> some View {
        Button { Haptics.tap(); hideKeyboard(); over = TaskOver(store, e) } label: { InboxCard(entry: e, project: chat == nil) }
            .buttonStyle(.plain)
            .accessibilityIdentifier(e.closed == nil ? "inbox.row" : "inbox.past")
    }
}

extension TaskOver {
    /// The page of a line of the inbox: a task's is the task's own.
    @MainActor init(_ store: AppStore, _ e: InboxEntry) {
        self.init(store, chat: e.chat, task: e.task)
        if e.task == nil { entry = e.id }
    }
}

struct InboxCard: View {
    let entry: InboxEntry
    var project = true

    var body: some View {
        let e = entry
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 8) {
                Label(e.closed == nil ? e.needs : e.ended ?? "", systemImage: e.closed == nil ? e.icon : e.endedIcon)
                    .font(.ui(13, .semibold)).foregroundStyle(e.waits ? Theme.attention : e.closed == nil ? Theme.accent : Theme.muted).lineLimit(2)
                Spacer(minLength: 6)
                Text(TimeStamp.moment(e.closedDate ?? e.date)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint).fixedSize()
            }
            LinkedText(MD.plain(e.asks), size: 16, weight: e.closed == nil ? .medium : .regular, links: false)
                .foregroundStyle(e.closed == nil ? Theme.text : Theme.muted).lineLimit(e.closed == nil ? 4 : 2).multilineTextAlignment(.leading)
                .fixedSize(horizontal: false, vertical: true)
            if e.closed == nil, let c = e.command, !c.isEmpty {
                Text(c).font(.code(12.5)).foregroundStyle(Theme.codeText).lineLimit(2).truncationMode(.tail)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(8).background(Theme.codeBg, in: .rect(cornerRadius: 9, style: .continuous))
            }
            HStack(spacing: 6) {
                if project { Text(e.place).foregroundStyle(Theme.violet).lineLimit(1) }
                Text([project ? "·" : nil, e.title.map { MD.plain($0) } ?? e.by.words(here: e.project)].compactMap { $0 }.joined(separator: " ")).foregroundStyle(Theme.muted).lineLimit(1)
                Spacer(minLength: 6)
                if e.busy == true { Beacon(mode: .working, size: 6) }
                if let n = e.comments, n > 0 { Label("\(n)", systemImage: "bubble.left").foregroundStyle(Theme.muted).fixedSize() }
            }
            .font(.ui(13))
        }
        .padding(.horizontal, 16).padding(.vertical, 13)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised.opacity(e.closed == nil ? 1 : 0.55), in: .rect(cornerRadius: 18, style: .continuous))
        .contentShape(Rectangle())
    }
}

/// On the main screen, over the tasks: the latest that wait. Not there while nothing does.
struct InboxBlock: View {
    let rows: [InboxEntry]
    let all: () -> Void
    let open: (InboxEntry) -> Void
    private static let most = 3

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Button { Haptics.tap(); all() } label: {
                HStack(spacing: 7) {
                    Text(tr("Inbox", "Входящие")).font(.ui(17 * ChatRow.k, .semibold)).foregroundStyle(Theme.text)
                    Text("\(rows.count)").font(.ui(14 * ChatRow.k, .bold).monospacedDigit()).foregroundStyle(Theme.ground)
                        .padding(.horizontal, 7).frame(minWidth: 22, minHeight: 21).background(Theme.attention, in: Capsule())
                        .contentTransition(.numericText())
                    Spacer(minLength: 8)
                    Text(tr("All", "Все")).font(.ui(13.5 * ChatRow.k, .medium)).foregroundStyle(Theme.text)
                    Image(systemName: "chevron.right").font(.ui(11 * ChatRow.k, .semibold)).foregroundStyle(Theme.muted)
                }
                .padding(.leading, 16).padding(.trailing, 14).padding(.top, 12).padding(.bottom, 6)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(tr("Inbox: \(rows.count)", "Входящие: \(rows.count)"))
            .accessibilityAddTraits(.isButton)
            .accessibilityIdentifier("home.inbox")
            ForEach(rows.prefix(Self.most)) { e in
                Rectangle().fill(Theme.line).frame(height: 1).padding(.horizontal, 16)
                Button { Haptics.tap(); open(e) } label: {
                    HStack(alignment: .top, spacing: 11) {
                        Image(systemName: e.icon).font(.ui(13 * ChatRow.k, .semibold)).foregroundStyle(Theme.attention).frame(width: 20, height: 20)
                        VStack(alignment: .leading, spacing: 3) {
                            Text(MD.plain(e.asks)).font(.ui(15 * ChatRow.k)).foregroundStyle(Theme.text).lineLimit(2)
                            if let c = e.command, !c.isEmpty { Text(c).font(.code(12 * ChatRow.k)).foregroundStyle(Theme.codeText).lineLimit(1) }
                            HStack(spacing: 5) {
                                Text(e.place).foregroundStyle(Theme.violet)
                                Text("· " + e.needs).foregroundStyle(Theme.muted)
                            }
                            .font(.ui(12.5 * ChatRow.k)).lineLimit(1)
                        }
                        Spacer(minLength: 0)
                    }
                    .multilineTextAlignment(.leading)
                    .padding(.horizontal, 16).padding(.vertical, 9)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("home.entry")
            }
            if rows.count > Self.most {
                Button { Haptics.tap(); all() } label: {
                    Text(tr("\(rows.count - Self.most) more", "и ещё \(rows.count - Self.most)")).font(.ui(13 * ChatRow.k)).foregroundStyle(Theme.muted)
                        .padding(.horizontal, 16).padding(.vertical, 6).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
            }
            Color.clear.frame(height: 5)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("home.inboxBlock")
    }
}

/// The way to the inbox in the main screen's bar, always there: how many wait, or a dot for an important notice not read yet.
struct InboxButton: View {
    let count: Int
    let news: Bool
    let open: () -> Void

    var body: some View {
        Button { Haptics.tap(); open() } label: {
            #if targetEnvironment(macCatalyst)
            // The Mac's bar takes one picture from a button and leaves out what's beside it, so the count is in the picture.
            if count > 0 { Image(uiImage: drawn).renderingMode(.original) } else { tray }
            #else
            tray
            #endif
        }
        .accessibilityLabel(tr("Inbox", "Входящие"))
        .accessibilityValue(count > 0 ? tr("\(count) waiting", "Ждут: \(count)") : news ? tr("Something new", "Есть новое") : "")
        .accessibilityIdentifier("list.inbox")
    }

    private var tray: some View {
        HStack(spacing: 5) { // the count beside the icon: over its corner the bar cut it off
            Image(systemName: count > 0 ? "tray.full" : "tray").foregroundStyle(count > 0 ? Theme.text : Theme.muted)
                .overlay(alignment: .topTrailing) { Circle().fill(Theme.accent).frame(width: 7, height: 7).offset(x: 2, y: -1).opacity(count == 0 && news ? 1 : 0) }
            if count > 0 { Text("\(min(count, 99))").font(.ui(15, .bold).monospacedDigit()).foregroundStyle(Theme.attention).contentTransition(.numericText()) }
        }
    }

    #if targetEnvironment(macCatalyst)
    @MainActor private var drawn: UIImage {
        let r = ImageRenderer(content: tray.font(.ui(17.5)).padding(2)) // as large as the bar's own icons
        r.scale = 2
        return r.uiImage ?? UIImage()
    }
    #endif
}
