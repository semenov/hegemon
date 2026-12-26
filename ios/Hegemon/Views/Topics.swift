import SwiftUI

// Topics: light chats outside the projects, to ask, to talk something over, to get something small done (the user, Dec 26).
// The main screen shows them in place of the projects by the switch at its top. What was agreed and why: docs/topics.md.

/// A message a topic is begun from: "Discuss separately". The chat it's in hears nothing of it.
struct Aside: Hashable {
    let chat: String
    let item: String
    /// The project's name, or HQ's.
    let from: String
    /// What was said there, to show above the box.
    let text: String
    /// The part of it that was selected.
    var part: String?

    var body: [String: Any] {
        var b = ["chat": chat, "item": item]
        b["part"] = part
        return b
    }
}

extension AppStore {
    /// Whether topics have a place on the screen: not with a server that has none, nor before the first project, where there's
    /// one thing to begin with. As it was the last time, until the list has come.
    var hasTopics: Bool {
        guard topics != nil else { return !listLoaded && UserDefaults.standard.bool(forKey: hasTopicsKey) }
        return topicsBegun || (few?.total ?? 0) > 0
    }
    private var topicsBegun: Bool { topics?.isEmpty == false || olderTopics > 0 }
    private var hasTopicsKey: String { "hasTopics.\(mac?.id ?? "")" }
    func learnTopics() {
        if few != nil || topicsBegun || topics == nil { UserDefaults.standard.set(hasTopics, forKey: hasTopicsKey) }
    }

    /// The main screen is on the topics now.
    var onTopics: Bool { showsTopics && hasTopics }

    /// The chat's row, a project's or a topic's.
    func row(_ id: String) -> ChatSummary? {
        chats.first { $0.id == id } ?? topics?.first { $0.id == id } ?? foundTopics[id]
    }

    /// The main screen goes over to where the chat is, so that Back leads there.
    func turn(to id: String) {
        guard let r = row(id), r.isTopic != showsTopics else { return }
        showsTopics = r.isTopic
    }

    /// What the other half of the main screen has for you: pink, it waits for an answer; mint, something new to read.
    func calls(topics other: Bool) -> Beacon.Mode? {
        let rows = other ? topics ?? [] : chats.filter { $0.archived != true }
        if rows.contains(where: { $0.waiting == true }) || !other && allTasks.contains(where: { $0.todo.status == .needsYou }) { return .waiting }
        return rows.contains { $0.unread == true && !$0.busy } ? .unread : nil
    }
}

/// "Projects | Topics" in place of the main screen's title. What it shows is given to it by the list: watching the store from inside
/// the bar, it now and then missed the change (the dot didn't come in 2 launches of 8).
struct HomeSwitch: View {
    let onTopics: Bool
    /// Of the other half.
    let calls: Beacon.Mode?
    let turn: (Bool) -> Void
    @Namespace private var ns

    var body: some View {
        HStack(spacing: 0) {
            half(tr("Projects", "Проекты"), topics: false, id: "home.projects")
            half(tr("Topics", "Темы"), topics: true, id: "home.topics")
        }
        .padding(3)
        .background(Theme.surface, in: Capsule())
        .overlay(Capsule().strokeBorder(Theme.line))
        .fixedSize()
        .accessibilityElement(children: .contain)
    }

    private func half(_ name: String, topics: Bool, id: String) -> some View {
        let on = onTopics == topics, calls = on ? nil : calls
        return Button {
            guard !on else { return }
            Haptics.tap()
            hideKeyboard()
            withAnimation(.snappy(duration: 0.28)) { turn(topics) }
        } label: {
            Text(name)
                .font(.ui(15.5, .semibold))
                .foregroundStyle(on ? Theme.text : Theme.muted)
                .padding(.horizontal, 17)
                .frame(height: 34)
                .background { if on { Capsule().fill(Theme.raised).matchedGeometryEffect(id: "on", in: ns) } }
                .overlay(alignment: .topTrailing) {
                    // Always there: put in and out with a transition, in the bar it sometimes never came.
                    Circle().fill(calls == .waiting ? Theme.attention : Theme.accent).frame(width: 7, height: 7)
                        .offset(x: -8, y: 7).opacity(calls == nil ? 0 : 1)
                }
                .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityValue(calls == .waiting ? tr("Waiting for you", "Ждёт вас") : calls == .unread ? tr("Something new", "Есть новое") : "")
        .accessibilityIdentifier(id)
    }
}

/// The topics in the main list, in place of the projects.
struct TopicRows: View {
    @Environment(AppStore.self) private var store
    let query: String
    /// What the computer has found for it; nil while it looks.
    let found: [ChatSummary]?
    let selected: String?
    let background: Color
    let open: (String) -> Void
    @State private var renaming: ChatSummary?
    @State private var name = ""
    @State private var deleting: ChatSummary?
    @State private var problem: String?

    private var q: String { query.lowercased().trimmingCharacters(in: .whitespaces) }

    private var rows: [ChatSummary] {
        let here = store.topics ?? []
        guard !q.isEmpty else { return here }
        guard let found else {
            return here.filter { ListEntry.wordStarts($0.name.lowercased(), q) || ListEntry.wordStarts(($0.preview ?? "").lowercased(), q) }
        }
        let live = Dictionary(here.map { ($0.id, $0) }, uniquingKeysWith: { a, _ in a })
        return found.map { live[$0.id] ?? $0 }
    }

    var body: some View {
        ForEach(rows) { row($0) }
            .alert(tr("Rename", "Переименовать"), isPresented: Binding(get: { renaming != nil }, set: { if !$0 { renaming = nil } }), presenting: renaming) { t in
                TextField(tr("Title", "Название"), text: $name)
                Button(tr("Rename", "Переименовать")) { act { await store.retitle(t.id, name) } }
                Button(tr("Cancel", "Отмена"), role: .cancel) {}
            }
        if rows.isEmpty, store.topics != nil, q.isEmpty || found != nil { empty }
        if q.isEmpty, store.olderTopics > 0 { older }
    }

    private func act(_ call: @escaping () async -> String?) {
        Task { problem = await call() }
    }

    private func row(_ t: ChatSummary) -> some View {
        Button { open(t.id) } label: { ChatRow(chat: t) }
            .buttonStyle(RowStyle())
            .accessibilityIdentifier("topic." + t.id)
            .listRowBackground(t.id == selected ? Theme.raised : background)
            .listRowSeparatorTint(Theme.line)
            .listRowInsets(EdgeInsets())
            .contextMenu {
                Button { name = t.name; renaming = t } label: { Label(tr("Rename", "Переименовать"), systemImage: "pencil") }
                Button(role: .destructive) { deleting = t } label: { Label(tr("Delete", "Удалить"), systemImage: "trash") }
            }
            .swipeActions(edge: .trailing, allowsFullSwipe: false) {
                Button { deleting = t } label: { Label(tr("Delete", "Удалить"), systemImage: "trash.fill") }
                    .tint(Theme.red)
                    .accessibilityIdentifier("swipe.delete")
            }
            .confirmationDialog(Self.deleteTitle(t.name), isPresented: Binding(get: { deleting?.id == t.id }, set: { if !$0 { deleting = nil } }), titleVisibility: .visible) {
                Button(tr("Delete", "Удалить"), role: .destructive) { act { await store.delete(t.id) } }
            } message: { Text(Self.deleteNote) }
            .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { problem != nil && t.id == rows.first?.id }, set: { if !$0 { problem = nil } })) {
                Button("OK") {}
            } message: { Text(problem ?? "") }
    }

    static func deleteTitle(_ name: String) -> String { tr("Delete “\(name)”?", "Удалить «\(name)»?") }
    static var deleteNote: String {
        tr("The topic leaves the list. If files were made in it, they go to the computer's Trash.", "Тема уйдёт из списка. Если в ней появились файлы, они отправятся в Корзину компьютера.")
    }

    @ViewBuilder private var empty: some View {
        VStack(spacing: 14) {
            if q.isEmpty { Beacon(mode: .idle, size: 14) }
            Text(q.isEmpty ? tr("Ask or talk something over", "Спросить или обсудить") : tr("Nothing found", "Ничего не нашлось"))
                .font(.ui(20, .semibold)).foregroundStyle(Theme.text)
            if q.isEmpty {
                Text(Self.about).font(.ui(15)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
            }
        }
        .frame(maxWidth: .infinity)
        .padding(.top, 70)
        .padding(.horizontal, 24)
        .listRowBackground(Color.clear)
        .listRowSeparator(.hidden)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("topics.empty")
    }

    static var about: String {
        tr("A question, an idea to think through, something small to get done, apart from your projects.",
           "Вопрос, мысль, которую надо обдумать, мелкое дело: отдельно от проектов.")
    }

    private var older: some View {
        Label(tr("\(store.olderTopics) older, found by search", "Ещё " + many(store.olderTopics, "старая тема находится поиском", "старые темы находятся поиском", "старых тем находятся поиском")), systemImage: "magnifyingglass")
            .font(.ui(14 * ChatRow.k, .medium)).foregroundStyle(Theme.faint)
            .listRowBackground(Color.clear)
            .listRowSeparator(.hidden)
            .listRowInsets(EdgeInsets(top: 18, leading: 16, bottom: 10, trailing: 16))
            .accessibilityIdentifier("topics.older")
    }
}

extension AppStore {
    /// Another title for a topic; what went wrong, if anything.
    func retitle(_ id: String, _ name: String) async -> String? {
        let name = name.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !name.isEmpty else { return nil }
        do {
            _ = try await call("PATCH", "/api/chats/\(id)", body: ["title": name])
            if let i = topics?.firstIndex(where: { $0.id == id }) { topics?[i].title = name }
            foundTopics[id]?.title = name
            Haptics.done()
            return nil
        } catch {
            return error.localizedDescription
        }
    }
}

/// Where a topic was begun, beside its name: the project.
struct TopicFrom: View {
    let project: String
    var size: CGFloat = 13
    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 5) {
            Image(systemName: Self.icon).font(.ui(size - 1))
            Text(project).font(.ui(size, .medium)).lineLimit(1)
        }
        .foregroundStyle(Theme.violet)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(tr("From \(project)", "Из \(project)"))
    }
    static let icon = "arrow.turn.down.right"
}

/// The message a topic is about: above the first question, and in its draft.
struct AsideCard: View {
    let title: String
    let text: String
    var lines = 5
    var opens = false

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(spacing: 6) {
                Text(title).font(.ui(13, .medium)).foregroundStyle(Theme.violet)
                if opens { Image(systemName: "chevron.right").font(.ui(10, .semibold)).foregroundStyle(Theme.muted) }
            }
            if !text.isEmpty {
                Text(Self.plain(text)).font(.ui(14.5)).foregroundStyle(Theme.muted).lineLimit(lines).multilineTextAlignment(.leading)
            }
        }
        .padding(.leading, 13)
        .overlay(alignment: .leading) { Capsule().fill(Theme.violet).frame(width: 3) }
        .frame(maxWidth: .infinity, alignment: .leading)
        .contentShape(Rectangle())
    }

    /// Without the marks of code and bold: a few lines of it, not the message itself.
    private static func plain(_ s: String) -> String {
        s.replacingOccurrences(of: "`", with: "").replacingOccurrences(of: "**", with: "")
    }
}

extension EnvironmentValues {
    /// Begins a topic from the message whose text this is, with what's selected in it; set by the message's row where it can be done.
    @Entry var discuss: ((String?) -> Void)? = nil
}

extension ChatModel {
    /// A message here can be talked over in a topic.
    var canDiscuss: Bool { store?.topics != nil && !meta.isTopic }

    func discuss(_ item: Item, part: String? = nil) {
        guard canDiscuss else { return }
        let text = QuickReplies.split(item.text ?? "").text.trimmingCharacters(in: .whitespacesAndNewlines)
        let part = part?.trimmingCharacters(in: .whitespacesAndNewlines)
        Haptics.tap()
        hideKeyboard()
        Push.shared.aside = Aside(chat: id, item: item.id, from: meta.isPlanning ? ChatMeta.planning : meta.project, text: text, part: part == text || part?.contains(where: \.isWhitespace) != true ? nil : part) // one word is selected just to get at the menu
    }

    /// The last words of the answer a turn's footer closes.
    func answer(endingAt box: ItemBox) -> Item? {
        guard let i = boxes.firstIndex(where: { $0 === box }) else { return nil }
        for b in boxes[..<i].reversed() {
            if b.item.kind == "user" || b.item.kind == "turn" { return nil }
            if b.item.kind == "text", b.item.parent == nil, !(b.item.text ?? "").isEmpty { return b.item }
        }
        return nil
    }
}
