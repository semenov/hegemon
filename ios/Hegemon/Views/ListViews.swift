import SwiftUI

enum Route: Hashable {
    case chat(String)
    case draft(String) // a project, before the first message
    case topic(Aside?) // a new topic before its first message, begun from a message or from nothing
    case tasks(Todo.Stage?) // all projects' (AllTasksView), from that section on
    case history // the finished ones (DoneHistory)
    case usage // the agents, their limits and what they use (UsageScreen)
    case feed // what happened (FeedView)
    case inbox // what waits for you, from all projects (InboxView)
}

/// Whether the iPad gives the app a part of its screen: the window's own buttons stand in the bar then. Never on the phone and the Mac.
@MainActor @Observable final class WindowPart {
    static let shared = WindowPart()
    private(set) var on = false

    func look(_ window: CGSize) {
        #if !targetEnvironment(macCatalyst)
        guard UIDevice.current.userInterfaceIdiom == .pad, window.width > 0,
              let screen = UIApplication.shared.connectedScenes.compactMap({ ($0 as? UIWindowScene)?.screen.bounds.size }).first else { return }
        // The sides in order: the window may turn a moment before the screen does. A keyboard takes nothing here, the bar over the example some.
        let now = min(window.width, window.height) < min(screen.width, screen.height) - 60 || max(window.width, window.height) < max(screen.width, screen.height) - 60
        if on != now { on = now }
        #endif
    }
}

struct WindowWatch: View {
    var body: some View {
        Color.clear.ignoresSafeArea().onGeometryChange(for: CGSize.self) { $0.size } action: { WindowPart.shared.look($0) }
    }
}

struct RootView: View {
    @Environment(AppStore.self) private var store
    @Environment(\.scenePhase) private var phase
    /// What's open on each computer, by its ID.
    @State private var paths = FewProjects.start
    @State private var pairLink: PairLink?
    /// On the way to a tapped notification's place (`go`).
    @State private var going: Task<Void, Never>?
    @Environment(\.horizontalSizeClass) private var sizeClass

    var body: some View {
        Group {
            if store.mac == nil || FirstLaunch.shared.going {
                FirstLaunchView(link: pairLink)
            } else {
                #if targetEnvironment(macCatalyst)
                WideSplit(route: route)
                #else
                // The iPad full screen (or a wide half) gets the Mac's layout, a narrow one the phone's.
                if sizeClass == .regular {
                    WideSplit(route: route).exampleBar(store.isExample)
                } else {
                    NavigationStack(path: pathBinding) {
                        ChatListView(path: pathBinding)
                            .navigationDestination(for: Route.self) { r in
                                switch r {
                                // .id: a push or a link goes from one chat straight to another, and the
                                // screen kept the first one's model.
                                case .chat(let id): ChatScreen(id: id).id(id)
                                case .draft(let project): DraftChatView(project: project, path: pathBinding).id("draft:" + project)
                                case .topic(let a): DraftChatView(project: DraftChatView.topic, aside: a, path: pathBinding).id(a)
                                case .tasks(let from): AllTasksView(from: from)
                                case .history: DoneHistory()
                                case .usage: UsageScreen()
                                case .feed: FeedView { path.append($0) }
                                case .inbox: InboxView()
                                }
                            }
                    }
                    .exampleBar(store.isExample)
                }
                #endif
            }
        }
        .id(FirstLaunch.shared.going ? "" : store.mac?.id ?? "") // another computer: other screens, nothing of the last one's stays in them; the first launch goes on
        .tint(Theme.accent)
        .preferredColorScheme(.dark)
        .onOpenURL { url in
            if let l = OpenLink(url) { Push.shared.open(l); return } // the widget, the lock screen
            if let l = PairLink(url.absoluteString) {
                Computers.shared.leaveExample() // to the first screen, as with no computer
                let store = Computers.shared.current
                if store.mac != nil { LinkOpened.show(l, store) }
                else if l.elsewhere { LinkOpened.show(l, store) { pairLink = l } }
                else { pairLink = l } // the camera on the code at the first launch: nothing to ask
            }
        }
        .onChange(of: Push.shared.opened, initial: true) {
            guard let id = Push.shared.opened else { return }
            Push.shared.opened = nil
            go { from in
                await Push.shared.clearPages()
                let elsewhere = from.map { $0 != store.mac?.id } ?? false
                guard !Task.isCancelled, arrive(.chat(id), from), !elsewhere else { return }
                if path.last != .chat(id) { path = [.chat(id)] }
            }
        }
        .onChange(of: Push.shared.aside) { _, a in
            guard let a else { return }
            Push.shared.aside = nil
            go { _ in
                await Push.shared.clearPages()
                guard !Task.isCancelled else { return }
                if wide { path = [.topic(a)] } else { path.append(.topic(a)) } // on the phone Back leads to the chat it's from
            }
        }
        #if !targetEnvironment(macCatalyst)
        .onChange(of: DictateAsk.shared.times, initial: true) { _, n in if n > 0 { QuickDictation.show() } }
        #endif
        .onChange(of: Push.shared.openedProject) { _, name in
            guard let name else { return }
            Push.shared.openedProject = nil
            go { _ in await openProject(name) }
        }
        .environment(\.openURL, OpenURLAction { url in
            if let project = ProjectLink.of(url) {
                ProjectLink.open(project)
                return .handled
            }
            return .systemAction
        })
        .onChange(of: Push.shared.openedTask?.task, initial: true) {
            guard let t = Push.shared.openedTask else { return }
            Push.shared.openedTask = nil
            go { from in
                guard await arriveOver(from) else { return }
                TaskOver.show(Computers.shared.current, chat: t.chat, task: t.task)
            }
        }
        .onChange(of: Push.shared.openedEntry?.entry, initial: true) {
            guard let t = Push.shared.openedEntry else { return }
            Push.shared.openedEntry = nil
            go { from in
                guard await arriveOver(from) else { return }
                TaskOver.show(Computers.shared.current, chat: t.chat, entry: t.entry)
            }
        }
        // Begun in the only project's chat (FewProjects), which has gone from the computer meanwhile.
        .onChange(of: store.listLoaded) { _, loaded in
            guard loaded, case .chat(let id) = path.first else { return }
            if store.row(id) == nil { path = [] } else { store.turn(to: id) }
        }
        .onChange(of: path.first, initial: true) { _, first in
            switch first {
            case .chat(let id): store.turn(to: id)
            case .topic: store.showsTopics = true
            default: break
            }
        }
        // A topic has become a project while it was open: Back leads to the projects from then on.
        .onChange(of: openTopic) {
            if case .chat(let id) = path.first { store.turn(to: id) }
        }
        .onChange(of: path, initial: true) {
            if case .chat(let id) = path.last { Push.shared.visibleChat = id } else { Push.shared.visibleChat = nil }
        }
        .onChange(of: phase, initial: true) {
            #if DEBUG
            Log.probe("scene: \(phase)")
            #endif
            if phase == .active { Computers.shared.start() } else if phase == .background { Computers.shared.pause() }
        }
        .task {
            #if DEBUG
            if UserDefaults.standard.bool(forKey: "demoCode") { Log.add("pair code: \(ours: PairCode.selfCheck ? "same as the server's" : "APART from the server's")") }
            if let s = UserDefaults.standard.string(forKey: "pairLink"), let l = PairLink(s), store.mac?.id != l.macID {
                try? await store.pair(l)
                if UserDefaults.standard.string(forKey: "demoLaunch") == "agents" { FirstLaunch.shared.tied() } // as after a code typed at the first launch
            }
            if UserDefaults.standard.bool(forKey: "demoQuick") { DictateAsk.shared.times += 1 } // as from the Action button
            if let id = UserDefaults.standard.string(forKey: "openChat") {
                path = [id.hasPrefix("draft:") ? .draft(String(id.dropFirst(6))) : .chat(id)]
            }
            await demoMidway()
            // -demoReopen <times> [-demoReopenChats <id,id>]: chats opened from the list and closed again, for a freeze that comes now and then (HangWatch).
            if case let n = UserDefaults.standard.integer(forKey: "demoReopen"), n > 0 {
                let ids = (UserDefaults.standard.string(forKey: "demoReopenChats") ?? UserDefaults.standard.string(forKey: "openChat") ?? "").split(separator: ",").map(String.init)
                for i in 0..<(ids.isEmpty ? 0 : n) {
                    try? await Task.sleep(for: .milliseconds(1500))
                    path = []
                    try? await Task.sleep(for: .milliseconds(700))
                    path = [.chat(ids[i % ids.count])]
                    Log.probe("reopened \(i + 1) of \(n)")
                }
            }
            #endif
        }
    }
}

extension RootView {
    private var wide: Bool {
        #if targetEnvironment(macCatalyst)
        true
        #else
        sizeClass == .regular
        #endif
    }

    /// Whether the chat that's open is a topic; nil: none is, or it isn't known yet.
    private var openTopic: Bool? { if case .chat(let id) = path.first { store.row(id)?.isTopic } else { nil } }

    private var path: [Route] {
        get { paths[store.mac?.id ?? ""] ?? [] }
        nonmutating set { paths[store.mac?.id ?? ""] = newValue }
    }

    /// This computer's: what was begun on it ends there, with another one on the screen by then.
    private var pathBinding: Binding<[Route]> {
        let id = store.mac?.id ?? ""
        return Binding(get: { paths[id] ?? [] }, set: { paths[id] = $0 })
    }

    private var route: Binding<Route?> {
        let p = pathBinding
        return Binding(get: { p.wrappedValue.last }, set: { p.wrappedValue = $0.map { [$0] } ?? [] })
    }

    /// Opens a project tapped as a link in a message: its chat if it has one, else its draft.
    /// On the phone pushes onto the stack so Back returns where the tap was; in split view replaces the right pane.
    private func openProject(_ name: String) async {
        let target: Route
        if let c = store.chats.first(where: { !$0.isPlanning && !$0.isTopic && $0.project.caseInsensitiveCompare(name) == .orderedSame }) {
            target = .chat(c.id)
        } else if let p = store.projects.first(where: { $0.name.caseInsensitiveCompare(name) == .orderedSame }) {
            target = .draft(p.name)
        } else {
            let a = UIAlertController(title: tr("No project \(name)", "Проекта \(name) нет"),
                                      message: trc("It was deleted, or it's on another Mac.", "Его удалили, или он на другом Маке."),
                                      preferredStyle: .alert)
            a.addAction(UIAlertAction(title: "OK", style: .cancel))
            MacFiles.topController()?.present(a, animated: true)
            return
        }
        await Push.shared.clearPages()
        guard !Task.isCancelled else { return }
        if case .draft = target { store.showsTopics = false }
        if wide {
            if path != [target] { path = [target] }
        } else {
            if path.last == target { return }
            if let i = path.lastIndex(of: target) {
                path = Array(path[...i])
            } else {
                path.append(target)
            }
        }
    }

    #if DEBUG
    /// -demoMidway "<chat>,<another>,<ms>,open|leave": the other's notification tapped so long after the first began to open or go (PushTap).
    private func demoMidway() async {
        guard let s = UserDefaults.standard.string(forKey: "demoMidway") else { return }
        let parts: [String] = s.components(separatedBy: ",")
        guard parts.count == 4, let ms = Int(parts[2]) else { return }
        try? await Task.sleep(for: .seconds(2))
        path = [Route.chat(parts[0])]
        if parts[3] == "leave" {
            try? await Task.sleep(for: .seconds(2))
            path = []
        }
        try? await Task.sleep(for: .milliseconds(ms))
        Push.shared.opened = parts[1]
    }
    #endif

    /// Leads to what was tapped, by `from`'s computer; the last tap counts, one still on its way gives up.
    private func go(_ there: @escaping (_ from: String?) async -> Void) {
        let from = Push.shared.from
        Push.shared.from = nil
        going?.cancel()
        going = Task { await there(from) }
    }

    /// The same for a page that opens over whatever is there; on another computer that goes first.
    private func arriveOver(_ from: String?) async -> Bool {
        let elsewhere = from.map { $0 != store.mac?.id } ?? false
        if elsewhere { await Push.shared.clearPages() }
        guard !Task.isCancelled, arrive(nil, from), store.mac != nil else { return false }
        if elsewhere { try? await Task.sleep(for: .seconds(0.4)) }
        return !Task.isCancelled
    }

    /// Goes over to the computer a tapped notification came from, to that place on it; false if this device isn't tied to it any more.
    private func arrive(_ r: Route?, _ from: String?) -> Bool {
        guard let mac = from, let was = store.mac?.id, mac != was else { return true }
        guard Macs.all.contains(where: { $0.id == mac }) else { return false }
        if let r { paths[mac] = [r] }
        if !wide { paths[was] = [] } // on the phone the way back is by the list; beside it, the chat stays where it was
        return Computers.shared.show(mac)
    }
}

/// A `hegemon://` link opened while the app has a computer already: asked about first, unless it's the one this device was taken
/// off. By UIKit, over whatever is on the screen: the root view's own alert doesn't come up over an open panel.
/// Any page or message can hold such a link, so one that isn't quite what this device knows says what's different.
@MainActor
enum LinkOpened {
    static func show(_ l: PairLink, _ store: AppStore, go: (() -> Void)? = nil) {
        let same = l.macID == store.mac?.id, go = go ?? { connect(l, store) }
        if l.differs { return ask(l, different: true) { if $0 { go() } } }
        if same, store.connection == .offline(.removed) { return go() }
        ask(l, different: false, about: store.mac.map { mac in
            same ? tr("This device is connected to it already.", "Это устройство уже к нему подключено.")
                : tr("The app will go over to its chats. \(mac.name) stays connected: tap the computer's name on the main screen to go back.",
                     "Приложение перейдёт к его чатам. \(mac.name) останется подключён: чтобы вернуться, нажмите на имя компьютера на главном экране.")
        }) { if $0 { go() } }
    }

    /// Asked about a code that was scanned or typed too: a known computer with another key or server.
    static func sure(_ l: PairLink) async -> Bool {
        await withCheckedContinuation { c in ask(l, different: true) { c.resume(returning: $0) } }
    }

    private static func ask(_ l: PairLink, different: Bool, about: String? = nil, then: @escaping (Bool) -> Void) {
        var text = [about].compactMap { $0 }
        if different, let was = l.known {
            text = [was.macKey != l.macKey
                ? tr("This link has another key than \(was.name) had when you connected it. It may lead to somebody else's computer.",
                     "Ключ в этой ссылке не тот, что был у \(was.name) при подключении. Она может вести на чужой компьютер.")
                : tr("\(was.name) was reached through another server until now.", "Раньше связь с \(was.name) шла через другой сервер.")]
        }
        if l.elsewhere { text.append(tr("The link goes through the server \(l.host), not Lunokod's own.", "Ссылка ведёт через сервер \(l.host), а не через сервер Lunokod.")) }
        if different || l.elsewhere { text.append(tr("Connect only if you made this link yourself just now.", "Подключайтесь, только если вы сами только что получили эту ссылку.")) }
        let a = UIAlertController(title: tr("Connect to \(l.name)?", "Подключиться к \(l.name)?"), message: text.joined(separator: "\n\n"), preferredStyle: .alert)
        a.addAction(UIAlertAction(title: tr("Cancel", "Отмена"), style: .cancel) { _ in then(false) })
        a.addAction(UIAlertAction(title: tr("Connect", "Подключить"), style: different ? .destructive : .default) { _ in then(true) })
        present(a) { then(false) }
    }

    private static func connect(_ l: PairLink, _ store: AppStore) {
        let done = MacFiles.wait(tr("Connecting to \(l.name)…", "Подключаюсь к \(l.name)…"))
        Task {
            do {
                try await store.pair(l, asked: true)
                done()
            } catch {
                done()
                let a = UIAlertController(title: tr("Couldn't connect", "Не удалось подключиться"), message: error.localizedDescription, preferredStyle: .alert)
                a.addAction(UIAlertAction(title: "OK", style: .cancel))
                present(a)
            }
        }
    }

    /// The link may be what started the app: there's no window at first.
    private static func present(_ a: UIAlertController, failed: (() -> Void)? = nil) {
        Task {
            for _ in 0..<50 {
                if let top = MacFiles.topController(), top.view.window != nil, !top.isBeingPresented, !top.isBeingDismissed {
                    return top.present(a, animated: true)
                }
                try? await Task.sleep(for: .seconds(0.1))
            }
            failed?()
        }
    }
}

/// One row of the list: a folder with its chat, or a project that has none yet.
enum ListEntry: Identifiable {
    case chat(ChatSummary, Project?)
    case project(Project)

    var id: String {
        switch self {
        case .chat(let c, _): c.id
        case .project(let p): "p:" + p.name
        }
    }
    var name: String {
        switch self {
        case .chat(let c, _): c.name
        case .project(let p): p.name
        }
    }
    var project: Project? {
        switch self {
        case .chat(_, let p): p
        case .project(let p): p
        }
    }
    var pinned: Bool {
        switch self {
        case .chat(let c, _): c.pinned == true
        case .project(let p): p.pinned == true
        }
    }
    var archived: Bool {
        switch self {
        case .chat(let c, _): c.archived == true
        case .project(let p): p.archived == true
        }
    }
    /// When it last spoke or a task of its came, began, asked or ended; a project without a chat, when its files last changed.
    /// One connected just now (`hegemon add`) is wanted at hand before its first message too.
    var lastChat: Date? {
        switch self {
        case .chat(let c, _): c.updated
        case .project(let p): p.since
        }
    }
    /// What the list is sorted by, the time the row shows: a chat's last message or its tasks' last
    /// event, as the server has it (`Chat.place`; the folder's changes counted too, and a chat from last week sat above today's; the user asked), and
    /// for a project without a chat its files.
    var active: Date {
        switch self {
        case .chat(let c, _): c.updated ?? .distantPast
        case .project(let p): p.active ?? .distantPast
        }
    }
    var isPlanning: Bool { if case .chat(let c, _) = self { c.isPlanning } else { false } }

    /// How well it matches a search, best first: 0 the name starts with it, 1 a word of the
    /// name does, 2 the name has it, 3 a word of the description starts with it, 4 a word of
    /// the last message does; nil no match. Descriptions and messages only at a word's start:
    /// "ho" found "iPhone" in every other preview (the user saw it).
    func rank(_ q: String) -> Int? {
        let n = name.lowercased()
        if n.hasPrefix(q) { return 0 }
        if Self.wordStarts(n, q) { return 1 }
        if n.contains(q) { return 2 }
        if Self.wordStarts((project?.description ?? "").lowercased(), q) { return 3 }
        if case .chat(let c, _) = self, Self.wordStarts((c.preview ?? "").lowercased(), q) { return 4 }
        return nil
    }

    /// Whether a word in the text starts with q (words split at anything not a letter or digit).
    static func wordStarts(_ text: String, _ q: String) -> Bool {
        var from = text.startIndex
        while let r = text.range(of: q, range: from..<text.endIndex) {
            if r.lowerBound == text.startIndex { return true }
            let before = text[text.index(before: r.lowerBound)]
            if !before.isLetter && !before.isNumber { return true }
            from = text.index(after: r.lowerBound)
        }
        return false
    }
}

/// What the list's panel is about: a project, by name.
struct About: Identifiable {
    let name: String
    var id: String { name }

    init?(_ e: ListEntry) {
        switch e {
        case .chat(_, let p?): name = p.name
        case .chat(let c, _) where !c.isPlanning: name = c.project
        case .project(let p): name = p.name
        default: return nil
        }
    }
}

/// The main list (the user asked, Dec 8): every folder, with a chat or not. Recent are the
/// pinned and those with something new in the last 14 days; the rest under "Other projects", folded;
/// archived ones under "Archived" (out of Recent too). Search covers all of them.
struct ChatListView: View {
    @Environment(AppStore.self) private var store
    @Binding var path: [Route]
    /// The chat open beside the list (the Mac's split view), drawn as selected.
    var selected: String? = nil
    @State private var showArchived = false
    @AppStorage("showAllProjects") private var showAll = false
    @State private var query = ""
    /// The topics the computer has found, and for which words.
    @State private var found: (q: String, topics: [ChatSummary])?
    @State private var about: About?
    /// A task opened from Today.
    @State private var over: TaskOver?
    @State private var settings = false
    @State private var again = false
    /// The menu with the computers, its button's place on the screen, and the panel that adds one.
    @State private var computers = false
    @State private var badge = CGRect.zero
    @State private var adding = false
    @State private var actionError: String?
    #if targetEnvironment(macCatalyst)
    private let background = Theme.sidebar
    #else
    private let background = Theme.ground
    #endif

    static let recentDays = 14.0

    private var entries: [ListEntry] {
        let byName = Dictionary(store.projects.map { ($0.name, $0) }, uniquingKeysWith: { a, _ in a })
        var out: [ListEntry] = store.chats.map { c in .chat(c, byName[c.project]) }
        let talked = Set(store.chats.map(\.project))
        out += store.projects.filter { !talked.contains($0.name) }.map { .project($0) }
        return out
    }

    var body: some View {
        let all = entries
        let cutoff = Date().addingTimeInterval(-Self.recentDays * 86400)
        let live = all.filter { !$0.archived && !$0.isPlanning }
        let recent = live.filter { $0.pinned || ($0.lastChat ?? .distantPast) > cutoff }
            .sorted { ($0.pinned ? 1 : 0, $0.active) > ($1.pinned ? 1 : 0, $1.active) }
        let recentIDs = Set(recent.map(\.id))
        let rest = live.filter { !recentIDs.contains($0.id) }.sorted { $0.active > $1.active }
        let archived = all.filter { $0.archived && !$0.isPlanning }.sorted { $0.active > $1.active }
        List {
            HStack(spacing: 8) {
                ConnectionBadge(open: Computers.shared.all.count < 2 ? nil : { Haptics.tap(); hideKeyboard(); computers = true })
                    .onGeometryChange(for: CGRect.self) { $0.frame(in: .global) } action: { badge = $0 }
                Spacer(minLength: 0)
            }
                .dynamicTypeSize(...Fonts.largestControls)
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
                .listRowInsets(EdgeInsets(top: 4, leading: 20, bottom: 8, trailing: 16))
            if case .offline(let trouble) = store.connection, query.isEmpty {
                OfflineNote(trouble: trouble, name: store.mac?.name ?? "", here: store.isThisMac) { again = true }
                    .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                    .listRowBackground(Color.clear)
                    .listRowSeparator(.hidden)
                    .listRowInsets(EdgeInsets(top: 2, leading: 16, bottom: 10, trailing: 16))
            }
            if store.connection == .online, store.server?.tooOld == true, query.isEmpty {
                OldComputerNote()
                    .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                    .listRowBackground(Color.clear)
                    .listRowSeparator(.hidden)
                    .listRowInsets(EdgeInsets(top: 2, leading: 16, bottom: 10, trailing: 16))
            }
            if store.connection == .online, query.isEmpty, Direct.shared.offers(store.mac, store.server?.direct) {
                LocalNetworkCard()
                    .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                    .listRowBackground(Color.clear)
                    .listRowSeparator(.hidden)
                    .listRowInsets(EdgeInsets(top: 2, leading: 16, bottom: 10, trailing: 16))
            }
            if query.isEmpty, case let shared = ShareInbox.shared.messages.filter({ $0.computer == store.mac?.id }), !shared.isEmpty {
                SharedWaiting(messages: shared)
                    .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                    .listRowBackground(Color.clear)
                    .listRowSeparator(.hidden)
                    .listRowInsets(EdgeInsets(top: 2, leading: 16, bottom: 10, trailing: 16))
            }
            if store.onTopics {
                TopicRows(query: query, found: found?.q == query ? found?.topics : nil, selected: selected, background: background) { go(.chat($0)) }
            } else if !query.isEmpty {
                searchResults(all)
            } else {
                if case .offline = store.connection, all.isEmpty {
                    // The note says it: nothing is on its way, and a chat can't be started.
                } else if !store.listLoaded && all.isEmpty {
                    HStack { Spacer(); ProgressView().tint(Theme.muted); Spacer() }
                        .listRowBackground(Color.clear).padding(.top, 80)
                }
                if store.listLoaded || !all.isEmpty {
                    let few = store.fewProjects, plans = all.first(where: \.isPlanning)
                    agents
                    inbox
                    // Nothing has been asked for yet with one project or none: a card of zeros says nothing.
                    if !few || !store.allTasks.isEmpty || store.chats.contains(where: { !$0.isPlanning }) { today }
                    if !few || plans != nil { planning(plans) }
                    if store.few?.total == 0 { first }
                }
                ForEach(recent) { row($0) }
                if recent.isEmpty { // folded away, there'd be no project on the screen at all
                    ForEach(rest) { row($0) }
                } else if !rest.isEmpty {
                    fold(FoldRow(title: tr("Other projects", "Остальные проекты"), icon: "folder", count: rest.count, open: showAll, id: "list.all") {
                        withAnimation(.snappy) { showAll.toggle() }
                    })
                    if showAll { ForEach(rest) { row($0) } }
                }
                if !archived.isEmpty {
                    fold(FoldRow(title: tr("Archived", "Архив"), icon: "archivebox", count: archived.count, open: showArchived, id: "list.archived") {
                        withAnimation(.snappy) { showArchived.toggle() }
                    })
                    if showArchived { ForEach(archived) { row($0) } }
                }
            }
        }
        .listStyle(.plain)
        .environment(\.defaultMinListRowHeight, 1) // the computer's row took 44 points for a line of 13
        .id(store.onTopics) // each from its top
        .scrollContentBackground(.hidden)
        .background { if !FewProjects.start.isEmpty { TitleOpens().allowsHitTesting(false) } }
        .background(background)
        .overlay(alignment: .bottomTrailing) { AloudPill() }
        .navigationTitle(store.hasTopics ? "" : "Lunokod")
        .navigationBarTitleDisplayMode(store.hasTopics ? .inline : .large)
        .onChange(of: store.onTopics) { query = "" }
        .task(id: store.onTopics ? query : "") {
            guard store.onTopics, !query.trimmingCharacters(in: .whitespaces).isEmpty else { return }
            try? await Task.sleep(for: .milliseconds(250)) // while it's being typed
            guard !Task.isCancelled else { return }
            let q = query
            if let t = try? await store.findTopics(q), !Task.isCancelled { found = (q, t) }
        }
        #if targetEnvironment(macCatalyst)
        .modifier(Searched(on: store.onTopics ? searchesTopics : !store.fewProjects, topics: store.onTopics, ground: background, query: $query))
        .safeAreaInset(edge: .bottom) { if query.isEmpty { newButton } }
        .modifier(TellsMenu(rows: menuRows(over: all.first(where: \.isPlanning), recent + (showAll || recent.isEmpty ? rest : []) + (showArchived ? archived : [])),
                            new: new, settings: { hideKeyboard(); settings = true }, open: { r in
            let there = path.last == r
            go(r)
            if there, case .chat(let id) = r { BoxFocus.back(id) } // the focus was elsewhere, in the search say
        }))
        #else
        .scrollDismissesKeyboard(.immediately)
        // Behind the keyboard too: as it went down, the stack's own black showed there.
        .containerBackground(background, for: .navigation)
        .safeAreaInset(edge: .bottom, spacing: 0) {
            ListBar(query: $query, few: store.onTopics ? !searchesTopics : store.fewProjects, topics: store.onTopics) { new() }
        }
        #endif
        .toolbar { toolbar }
        .overlay { if computers { ComputersMenu(under: badge) { computers = false } add: { adding = true } } }
        .addComputer($adding, store)
        .taskOver($over)
        .task {
            #if DEBUG
            if UserDefaults.standard.bool(forKey: "demoSettings") { settings = true } // -demoSettings YES: for the Mac, where tests can't click
            if let p = UserDefaults.standard.string(forKey: "demoFiles") { try? await Task.sleep(for: .seconds(4)); over = TaskOver(store, files: p) } // -demoFiles <project> [-demoOpenFile <path>|*]
            if let p = UserDefaults.standard.string(forKey: "demoTask")?.split(separator: "/"), p.count == 2 { for _ in 0..<40 where store.connection != .online { try? await Task.sleep(for: .milliseconds(100)) }; try? await Task.sleep(for: .milliseconds(500)); over = TaskOver(store, chat: String(p[0]), task: String(p[1])) } // -demoTask <chat>/<task's id> [-demoChanges *|<path>]
            if UserDefaults.standard.string(forKey: "demoSchedule") != nil { try? await Task.sleep(for: .seconds(4)); if let s = store.schedules.last(where: { !$0.project.isEmpty }) { over = TaskOver(store, chat: s.chat) } } // -demoSchedule: SchedulesPanel.swift
            if UserDefaults.standard.bool(forKey: "demoComputers") { try? await Task.sleep(for: .seconds(2)); computers = true } // -demoComputers YES: the menu with the computers
            if UserDefaults.standard.bool(forKey: "demoUsage") { go(.usage) } // -demoUsage YES: the agents and usage, for the same
            #endif
            if store.projects.isEmpty { await store.loadProjects() }
        }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { actionError != nil }, set: { if !$0 { actionError = nil } })) {
            Button("OK") {}
        } message: {
            Text(actionError ?? "")
        }
        // The store by hand: a sheet doesn't get it from the environment on the Mac.
        .panel(isPresented: $settings) { SettingsSheet().environment(store) }
        .connectAgain($again, store)
        .panel(item: $about) { a in
            ProjectSheet(name: a.name) { route in
                about = nil
                if let route { go(route) }
            }
            .environment(store)
        }
    }

    #if targetEnvironment(macCatalyst)
    /// The chats as they stand in the list, for the menu and ⌘1 to ⌘9.
    private func menuRows(over: ListEntry?, _ shown: [ListEntry]) -> ListKeys.Rows {
        func row(_ e: ListEntry) -> ListKeys.Row {
            switch e {
            case .chat(let c, _): .init(name: c.name, route: .chat(c.id))
            case .project(let p): .init(name: p.name, route: .draft(p.name))
            }
        }
        if store.onTopics { return .init(chats: (store.topics ?? []).prefix(9).map { .init(name: $0.name, route: .chat($0.id)) }, topics: true) }
        return .init(over: over.map(row), chats: shown.prefix(9).map(row))
    }
    #endif

    /// Nothing to look for among none.
    private var searchesTopics: Bool { store.topics?.isEmpty == false || store.olderTopics > 0 }

    private func new() { go(store.onTopics ? .topic(nil) : .draft(DraftChatView.fresh)) }

    /// The keyboard goes first: left to the push, iOS gives the search field its focus back on
    /// Back, and the keyboard comes up over the list.
    private func go(_ r: Route) {
        #if !targetEnvironment(macCatalyst)
        hideKeyboard()
        #endif
        path.append(r)
    }

    /// Opens a project by name: its chat if it has one, a draft if not, a new folder if there's none.
    private func open(name: String) {
        if let c = store.chats.first(where: { $0.project == name }) {
            go(.chat(c.id))
        } else if store.projects.contains(where: { $0.name == name }) {
            go(.draft(name))
        } else {
            go(.draft("+" + name))
        }
    }

    /// Names first (starting with it, then containing it), then descriptions and last messages;
    /// archived ones after the rest at each level; then by recency. A new project by that name
    /// comes last, under what's there already.
    @ViewBuilder private func searchResults(_ all: [ListEntry]) -> some View {
        let q = query.lowercased().trimmingCharacters(in: .whitespaces)
        let found = all.compactMap { e in e.rank(q).map { (e, $0) } }
            .sorted { a, b in (a.1, a.0.archived ? 1 : 0, b.0.active) < (b.1, b.0.archived ? 1 : 0, a.0.active) }
            .map(\.0)
        let slug = ProjectName.slug(query)
        ForEach(found) { row($0) }
        // A name in Russian gives no folder's name either, and the screen stayed empty.
        if found.isEmpty {
            Text(tr("Nothing found", "Ничего не нашлось"))
                .font(.ui(16)).foregroundStyle(Theme.muted)
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
                .listRowInsets(EdgeInsets(top: 12, leading: 16, bottom: 12, trailing: 16))
        }
        if ProjectName.valid(slug), !all.contains(where: { $0.name.lowercased() == slug }) {
            Button { open(name: slug) } label: {
                Label(tr("New project \u{201C}\(slug)\u{201D}", "Новый проект «\(slug)»"), systemImage: "folder.badge.plus")
                    .font(.ui(16, .semibold)).foregroundStyle(Theme.accent)
            }
            .listRowBackground(background)
            .listRowSeparatorTint(Theme.line)
            .listRowInsets(EdgeInsets(top: 12, leading: 16, bottom: 12, trailing: 16))
            .accessibilityIdentifier("search.new")
        }
    }

    private func fold(_ v: FoldRow) -> some View {
        v.listRowBackground(background)
            .listRowSeparator(.hidden)
            .listRowInsets(EdgeInsets(top: 18, leading: 16, bottom: 10, trailing: 16))
    }

    /// What waits for you, from all of them; not there while nothing does.
    @ViewBuilder private var inbox: some View {
        let rows = store.waiting()
        if !rows.isEmpty {
            InboxBlock(rows: rows) { go(.inbox) } open: { e in
                hideKeyboard()
                over = TaskOver(store, e)
            }
            .listRowBackground(Color.clear)
            .listRowSeparator(.hidden)
            .listRowInsets(EdgeInsets(top: 4, leading: 16, bottom: 10, trailing: 16))
        }
    }

    /// All projects' tasks, above the chats.
    private var today: some View {
        TodayBlock(tasks: store.allTasks) { go(.tasks($0)) } history: { go(.history) } feed: { go(.feed) } task: { r in
            hideKeyboard()
            over = TaskOver(store, chat: r.chat, task: r.todo.id)
        }
        .dynamicTypeSize(...Fonts.largestControls)
        .listRowBackground(Color.clear)
        .listRowSeparator(.hidden)
        .listRowInsets(EdgeInsets(top: 4, leading: 16, bottom: 12, trailing: 16))
    }

    /// The agents' limits, or a way to connect one; nothing while the Mac hasn't said what it has.
    @ViewBuilder private var agents: some View {
        if store.agentsKnown {
            AgentsPanel { Haptics.tap(); hideKeyboard(); go(.usage) }
                .dynamicTypeSize(...Fonts.largestControls)
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
                .listRowInsets(EdgeInsets(top: 2, leading: 16, bottom: 6, trailing: 16))
        }
    }

    /// The chat over all the projects: always first, before its first message too; no swipes or menu, it can't go. A card
    /// of its own, violet, so that it doesn't look like one more project (the user, Dec 25: the manager of the managers).
    private func planning(_ e: ListEntry?) -> some View {
        Button {
            if case .chat(let c, _) = e { go(.chat(c.id)) } else { go(.draft(DraftChatView.planning)) }
        } label: {
            if case .chat(let c, _) = e { ChatRow(chat: c) } else { PlanningRow() }
        }
        .buttonStyle(PlanningStyle(selected: { if case .chat(let c, _) = e { c.id == selected } else { false } }()))
        .listRowBackground(Color.clear)
        .listRowSeparator(.hidden)
        .listRowInsets(EdgeInsets(top: 0, leading: 16, bottom: 10, trailing: 16))
        .accessibilityIdentifier("row.planning")
    }

    /// The tasks Claude is at in that chat's project.
    private func running(_ e: ListEntry) -> [TaskRow] {
        guard case .chat(let c, _) = e else { return [] }
        return store.allTasks.filter { $0.chat == c.id && $0.todo.status == .running }
    }

    @ViewBuilder private func row(_ e: ListEntry) -> some View {
        if e.isPlanning { planning(e) } else { projectRow(e) }
    }

    private func projectRow(_ e: ListEntry) -> some View {
        let tasks = running(e), works = Todo.works(tasks, \.todo)
        return VStack(spacing: 0) {
            Button {
                switch e {
                case .chat(let c, _): go(.chat(c.id))
                case .project(let p): go(.draft(p.name))
                }
            } label: {
                switch e {
                case .chat(let c, _): ChatRow(chat: c, tasks: tasks.map(\.todo))
                case .project(let p): ProjectRow(project: p)
                }
            }
            .buttonStyle(RowStyle())
            .accessibilityIdentifier("row." + e.name)
            // Beside the row's button, not in its label: a button there wouldn't get the tap.
            VStack(spacing: RunningLine.gap) {
                ForEach(works, id: \.[0].todo.id) { w in
                    let task = w[0]
                    Button {
                        Haptics.tap()
                        hideKeyboard()
                        over = TaskOver(store, chat: task.chat, task: task.todo.id, session: true)
                    } label: {
                        RunningLine(tasks: w.map(\.todo))
                    }
                    .buttonStyle(RunningLineStyle())
                    .accessibilityLabel(tr("Task's chat: ", "Чат задачи: ") + w.map(\.todo.name).joined(separator: ", "))
                    .accessibilityIdentifier("row.task")
                    .transition(.opacity)
                }
            }
            .padding(.leading, 16 + 28 * ChatRow.k) // under the project's words
            .padding(.trailing, 16)
            .modifier(Unfold(height: RunningLine.room(works.map(\.count))))
        }
        .listRowBackground({ if case .chat(let c, _) = e, c.id == selected { Theme.raised } else { background } }())
        .listRowSeparatorTint(Theme.line)
        .listRowInsets(EdgeInsets())
        .contextMenu { menu(e) }
        // Swipes (the user asked): right to pin, left to archive (a full swipe does it) or More,
        // the project's panel (Delete is there, with what it would lose).
        .swipeActions(edge: .leading, allowsFullSwipe: true) {
            Button {
                Task { actionError = await pin(e, !e.pinned) }
            } label: {
                Label(e.pinned ? tr("Unpin", "Открепить") : tr("Pin", "Закрепить"), systemImage: e.pinned ? "pin.slash.fill" : "pin.fill")
            }
            .tint(Theme.violet)
            .accessibilityIdentifier("swipe.pin")
        }
        .swipeActions(edge: .trailing, allowsFullSwipe: true) {
            Button {
                Task { actionError = await archive(e, !e.archived) }
            } label: {
                Label(e.archived ? tr("Unarchive", "Вернуть из архива") : tr("Archive", "В архив"), systemImage: e.archived ? "tray.and.arrow.up.fill" : "archivebox.fill")
            }
            .tint(Color(white: 0.38))
            .accessibilityIdentifier("swipe.archive")
            if let a = About(e) {
                Button { hideKeyboard(); about = a } label: { Label(tr("More", "Ещё"), systemImage: "ellipsis.circle.fill") }
                    .tint(Theme.link)
                    .accessibilityIdentifier("swipe.more")
            }
        }
    }

    /// Press and hold a row: pin it, archive it, or (a project) see all about it.
    @ViewBuilder private func menu(_ e: ListEntry) -> some View {
        Button {
            Task { actionError = await pin(e, !e.pinned) }
        } label: {
            Label(e.pinned ? tr("Unpin", "Открепить") : tr("Pin", "Закрепить"), systemImage: e.pinned ? "pin.slash" : "pin")
        }
        Button {
            Task { actionError = await archive(e, !e.archived) }
        } label: {
            Label(e.archived ? tr("Unarchive", "Вернуть из архива") : tr("Archive", "В архив"), systemImage: e.archived ? "tray.and.arrow.up" : "archivebox")
        }
        if let a = About(e) {
            Button { hideKeyboard(); about = a } label: { Label(tr("About the project", "О проекте"), systemImage: "info.circle") }
        }
    }

    private func pin(_ e: ListEntry, _ v: Bool) async -> String? {
        switch e {
        case .chat(let c, _): await store.pin(c.id, v)
        case .project(let p): await store.pinProject(p.name, v)
        }
    }

    private func archive(_ e: ListEntry, _ v: Bool) async -> String? {
        switch e {
        case .chat(let c, _):
            let r = await store.archive(c.id, v)
            if r == nil, v, let i = store.chats.firstIndex(where: { $0.id == c.id }) { store.chats[i].pinned = false }
            return r
        case .project(let p): return await store.archiveProject(p.name, v)
        }
    }

    @ToolbarContentBuilder private var toolbar: some ToolbarContent {
            if store.hasTopics {
                ToolbarItem(placement: .principal) { HomeSwitch(onTopics: store.showsTopics, calls: store.calls(topics: !store.showsTopics), tight: WindowPart.shared.on) { store.showsTopics = $0 } }.ownGlass()
            }
            if let i = store.inbox {
                ToolbarItem(placement: .topBarLeading) {
                    InboxButton(count: store.waiting().count, news: i.open.contains { !$0.waits && !store.closedHere.contains($0.id) }) { go(.inbox) }
                }
            }
            ToolbarItem(placement: .topBarTrailing) {
                Button {
                    Haptics.tap()
                    hideKeyboard() // else the Mac's search takes the panel's first Escape
                    settings = true
                } label: {
                    Image(systemName: "gearshape").foregroundStyle(Theme.muted)
                        .overlay(alignment: .topTrailing) { // something in there is to be updated
                            if store.server?.old == true || store.server?.wantsNewerApp == true {
                                Circle().fill(Theme.accent).frame(width: 7, height: 7).offset(x: 2, y: -1)
                            }
                        }
                }
                .accessibilityLabel(tr("Settings", "Настройки"))
                .accessibilityIdentifier("list.settings")
            }
    }

    /// New: a project whose folder is named from the first message (the user asked, Dec 16: just
    /// the button, no panel). One with a name of the user's comes from search.
    /// The Mac's: elsewhere it's in `ListBar`.
    private var newButton: some View {
        NewButton(topics: store.onTopics) { new() }
            .padding(.bottom, 24) // no home indicator's margin below it on the Mac
    }

    /// No projects at all: what to begin with. New is right below.
    private var first: some View {
        VStack(spacing: 14) {
            Text(tr("Your first project", "Первый проект")).font(.ui(20, .semibold)).foregroundStyle(Theme.text)
            Text(tr("Say what to build, research or try. An agent does it on \(store.mac?.name ?? tr("your computer", "вашем компьютере")), and you follow along here.",
                    "Скажите, что сделать, исследовать или попробовать. Агент сделает это на \(store.mac?.name ?? tr("your computer", "вашем компьютере")), а вы следите за ним здесь."))
                .font(.ui(15)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
        }
        .frame(maxWidth: .infinity)
        .padding(.top, 36)
        .padding(.horizontal, 24)
        .listRowBackground(Color.clear)
        .listRowSeparator(.hidden)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("list.first")
    }
}

/// Under the list on the phone and the iPad (the user's idea, Dec 20, after the system's search
/// field with New floating over it covered two chats): two buttons in a row, search and New. A
/// tap on search widens it into the field and New gives way to a close button. All of it stays
/// in the layout and folds: a view that's removed fades where it was, and the field has to be
/// there to take the focus in the same tap.
struct ListBar: View {
    @Binding var query: String
    /// One project or none: nothing to look for, New alone.
    var few = false
    var topics = false
    let new: () -> Void
    @State private var searching = false
    @FocusState private var focused: Bool

    private static let h = NewButton.height

    var body: some View {
        HStack(spacing: 12) {
            if !few || searching { HStack(spacing: 10) {
                Image(systemName: "magnifyingglass")
                    .font(.ui(18, .semibold))
                    .foregroundStyle(searching ? Theme.muted : Theme.text)
                    .frame(width: 24)
                TextField(ListBar.prompt(topics: topics), text: $query)
                    .font(.ui(17))
                    .foregroundStyle(Theme.text)
                    .focused($focused)
                    .submitLabel(.search)
                    .autocorrectionDisabled()
                    .textInputAutocapitalization(.never)
                    .opacity(searching ? 1 : 0)
                    .accessibilityHidden(!searching)
                    .accessibilityIdentifier("list.query")
            }
            .padding(.leading, (Self.h - 24) / 2)
            .padding(.trailing, searching ? 16 : 0)
            .frame(maxWidth: searching ? .infinity : Self.h, alignment: .leading)
            .frame(height: Self.h)
            .clipShape(Capsule())
            .background(Theme.surface.opacity(0.75), in: Capsule()) // the rows under it mixed with the text
            .titleGlass()
            .overlay {
                if !searching {
                    Button(action: open) { Color.clear.contentShape(Capsule()) }
                        .buttonStyle(.plain)
                        .accessibilityLabel(tr("Search", "Поиск"))
                        .accessibilityIdentifier("list.search")
                }
            } }
            ZStack {
                NewButton(topics: topics, action: new)
                    .scaleEffect(searching ? 0.6 : 1)
                    .opacity(searching ? 0 : 1)
                    .allowsHitTesting(!searching)
                    .accessibilityHidden(searching)
                Button(action: close) {
                    Image(systemName: "xmark")
                        .font(.ui(17, .semibold))
                        .foregroundStyle(Theme.text)
                        .frame(width: Self.h, height: Self.h)
                        .contentShape(Circle())
                }
                .buttonStyle(.plain)
                .background(Theme.surface.opacity(0.75), in: Circle())
                .titleGlass()
                .scaleEffect(searching ? 1 : 0.6)
                .opacity(searching ? 1 : 0)
                .allowsHitTesting(searching)
                .accessibilityHidden(!searching)
                .accessibilityLabel(tr("Close search", "Закрыть поиск"))
                .accessibilityIdentifier("list.search.close")
            }
            .frame(width: searching ? Self.h : nil)
        }
        .dynamicTypeSize(...Fonts.largestControls)
        .frame(maxWidth: .infinity)
        .padding(.horizontal, 16)
        .padding(.top, 12)
        .padding(.bottom, 8)
        .background {
            LinearGradient(colors: [Theme.ground.opacity(0), Theme.ground.opacity(0.9)], startPoint: .top, endPoint: .bottom)
                .ignoresSafeArea()
                .allowsHitTesting(false)
        }
        // The keyboard put away with nothing typed: there's no search, back to the two buttons.
        .onChange(of: focused) { _, f in if !f, query.isEmpty, searching { close() } }
        .onChange(of: topics) { if searching { close() } }
        // A found chat opened: the search is done, and Back leads to the list (the user asked,
        // Dec 23). Here the chat already covers the list, so the rows don't change in sight.
        .onDisappear {
            guard searching else { return }
            var still = Transaction()
            still.disablesAnimations = true
            withTransaction(still) {
                focused = false
                query = ""
                searching = false
            }
        }
    }

    static func prompt(topics: Bool) -> String { topics ? tr("Find a topic", "Найти тему") : tr("Find or name a project", "Найти или назвать проект") }

    private func open() {
        Haptics.tap()
        withAnimation(.snappy(duration: 0.35)) { searching = true }
        focused = true
    }

    private func close() {
        focused = false
        // The list comes back at once: animated, the found rows slid over the returning ones.
        var still = Transaction()
        still.disablesAnimations = true
        withTransaction(still) { query = "" }
        DispatchQueue.main.async {
            withAnimation(.snappy(duration: 0.35)) { searching = false }
        }
    }
}

/// The New button: a gradient capsule that starts a project.
struct NewButton: View {
    var topics = false
    /// The screen of all tasks'.
    var task = false
    let action: () -> Void

    static let height: CGFloat = 52

    var body: some View {
        Button {
            Haptics.tap()
            action()
        } label: {
            Label(task ? tr("New task", "Новая задача") : topics ? tr("New topic", "Новая тема") : tr("New project", "Новый проект"), systemImage: "plus")
                .font(.ui(17, .semibold))
                .foregroundStyle(Theme.ground)
                .padding(.horizontal, 22)
                .frame(height: Self.height)
                .fixedSize()
                .background(Theme.aurora, in: Capsule())
                .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .shadow(color: Theme.violet.opacity(0.45), radius: 18, y: 6)
        .accessibilityIdentifier(task ? "all.new" : "list.new")
    }
}

/// A row's "now", "5m", "2h", counted again every minute: drawn once, it said "now" an hour later.
struct RowTime: View {
    let date: Date?

    var body: some View {
        TimelineView(.everyMinute) { _ in
            Text(date?.short ?? "")
                .font(.ui(13 * ChatRow.k).monospacedDigit())
                .foregroundStyle(Theme.faint)
        }
    }
}

/// A project with no chat yet: its name, when its files last changed, what it is.
struct ProjectRow: View {
    let project: Project

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 12) {
            Circle().strokeBorder(Theme.faint, lineWidth: 1.2)
                .frame(width: 8 * ChatRow.k, height: 8 * ChatRow.k)
                .frame(width: 16 * ChatRow.k, height: 16 * ChatRow.k) // the beacon's frame: names line up
                .alignmentGuide(.firstTextBaseline) { d in d[VerticalAlignment.center] + Fonts.ui(16.5 * ChatRow.k, .semibold).xHeight / 2 }
            VStack(alignment: .leading, spacing: 4) {
                HStack(alignment: .firstTextBaseline) {
                    Text(project.name)
                        .font(.ui(16.5 * ChatRow.k, .semibold))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                    if project.pinned == true { ChatRow.pin }
                    Spacer(minLength: 8)
                    RowTime(date: [project.modified, project.since].compactMap { $0 }.max())
                }
                if project.folder == "gone" {
                    Text(tr("The folder isn't there", "Папка не найдена"))
                        .font(.ui(14.5 * ChatRow.k)).foregroundStyle(Theme.attention)
                } else if let d = project.about, !d.isEmpty {
                    Text(d)
                        .font(.ui(14.5 * ChatRow.k))
                        .foregroundStyle(Theme.muted)
                        .lineLimit(2)
                        .multilineTextAlignment(.leading)
                }
            }
        }
        .contentShape(Rectangle())
    }
}

/// The chat over all the projects before its first message.
struct PlanningRow: View {
    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 12) {
            Beacon(mode: .idle, size: 8 * ChatRow.k)
                .alignmentGuide(.firstTextBaseline) { d in d[VerticalAlignment.center] + Fonts.ui(16.5 * ChatRow.k, .semibold).xHeight / 2 }
            VStack(alignment: .leading, spacing: 4) {
                HStack(alignment: .firstTextBaseline) {
                    Text(ChatMeta.planning)
                        .font(.ui(16.5 * ChatRow.k, .semibold))
                        .foregroundStyle(Theme.text)
                    ChatRow.over
                    Spacer(minLength: 8)
                }
                Text(ChatMeta.planningAbout)
                    .font(.ui(14.5 * ChatRow.k))
                    .foregroundStyle(Theme.muted)
                    .lineLimit(2, reservesSpace: true)
                    .multilineTextAlignment(.leading)
            }
        }
        .contentShape(Rectangle())
    }
}

/// The mark of the chat over all the projects: one above several.
struct PlanningMark: View {
    let size: CGFloat
    var body: some View {
        Image(systemName: "square.stack.3d.up.fill").font(.ui(size)).foregroundStyle(Theme.violet).accessibilityHidden(true)
    }
}

/// Its row, a card.
private struct PlanningStyle: ButtonStyle {
    let selected: Bool
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .padding(.horizontal, 14).padding(.vertical, 12)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.violet.opacity(configuration.isPressed ? 0.24 : selected ? 0.2 : 0.11), in: .rect(cornerRadius: 18, style: .continuous))
            .contentShape(.rect(cornerRadius: 18, style: .continuous))
    }
}

/// A row's button, from edge to edge. With the list's own style a tap anywhere in the row could go to
/// one of its tasks (on the iPad it did).
struct RowStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .padding(.horizontal, 16).padding(.vertical, 12)
            .frame(maxWidth: .infinity, alignment: .leading)
            .contentShape(Rectangle())
            .background(Theme.text.opacity(configuration.isPressed ? 0.09 : 0))
    }
}

/// A task under way, below its project's message: a small task card of one line, a thing of its own to tap
/// (as a line of the preview it was hard to hit, and nobody would guess it was a button; the user, Dec 24).
/// Its title, not its last step: that changes all the time. Tasks done in one session are one card, a line for each:
/// the tap opens the same session.
private struct RunningLine: View {
    let tasks: [Todo]

    static let height: CGFloat = 46 * ChatRow.k
    static let gap: CGFloat = 6
    /// What so many take in the row, the margin below them too.
    static func room(_ works: [Int]) -> CGFloat { works.isEmpty ? 0 : works.reduce(0) { $0 + height(of: $1) + gap } - gap + 14 }
    private static func height(of n: Int) -> CGFloat { height + CGFloat(n - 1) * 25 * ChatRow.k }

    var body: some View {
        HStack(spacing: 9) {
            Image(systemName: tasks[0].standing.icon).font(.ui(12.5 * ChatRow.k, .semibold)).foregroundStyle(tasks[0].standing.color)
            VStack(alignment: .leading, spacing: 0) {
                ForEach(tasks) { t in
                    LinkedText(t.name, size: 14.5 * ChatRow.k, links: false).foregroundStyle(Theme.text).lineLimit(1)
                        .frame(height: 25 * ChatRow.k)
                }
            }
            Spacer(minLength: 4)
            Image(systemName: "chevron.right").font(.ui(11 * ChatRow.k, .semibold)).foregroundStyle(Theme.faint)
        }
        .padding(.leading, 15).padding(.trailing, 12)
        .frame(height: Self.height(of: tasks.count))
        .background(alignment: .leading) { tasks[0].edge.frame(width: 4) }
    }
}

/// A height that goes frame by frame. The list sets a row's new height at once and only moves what's in it:
/// the project's name jumped by half a task and slid back (seen on video).
private struct Unfold: ViewModifier, Animatable {
    var height: CGFloat
    var animatableData: CGFloat {
        get { height }
        set { height = newValue }
    }

    func body(content: Content) -> some View {
        content.frame(height: max(0, height), alignment: .top).clipped()
    }
}

/// Its card: over the ground, and over the open chat's row, which has the cards' own color.
private struct RunningLineStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(Theme.text.opacity(configuration.isPressed ? 0.18 : 0.08))
            .clipShape(.rect(cornerRadius: 13, style: .continuous))
            .contentShape(Rectangle())
    }
}

struct ChatRow: View {
    @Environment(AppStore.self) private var store
    let chat: ChatSummary
    /// The project's tasks under way: the list shows them below, here they only tell the chat's own turn from theirs.
    var tasks: [Todo] = []
    #if targetEnvironment(macCatalyst)
    /// The list's text a bit larger again on the Mac (the user asked), over Fonts.scale there:
    /// the same size as before the chat's text grew.
    static let k: CGFloat = 1.07
    #else
    static let k: CGFloat = 1
    #endif

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 12) {
            // The dot's center sits at the middle of the title's lowercase letters.
            Beacon(mode: Beacon.mode(status: chat.status, waiting: chat.waiting == true, unread: unread), size: 8 * Self.k)
                .alignmentGuide(.firstTextBaseline) { d in d[VerticalAlignment.center] + Fonts.ui(16.5 * Self.k, .semibold).xHeight / 2 }
            VStack(alignment: .leading, spacing: 4) {
                HStack(alignment: .firstTextBaseline) {
                    Text(chat.name)
                        .font(.ui(16.5 * Self.k, .semibold))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                        .layoutPriority(1) // what doesn't fit is taken from the model's name
                    if chat.isPlanning { Self.over.layoutPriority(0.5) } // before the model: that one took its words' room
                    if chat.pinned == true { Self.pin }
                    modelTag
                    Spacer(minLength: 8)
                    if let n = chat.todos, n > 0 {
                        // Tasks put aside there (TaskList.swift).
                        HStack(spacing: 3) {
                            Image(systemName: "checklist")
                            Text("\(n)")
                        }
                            .font(.ui(12.5 * Self.k, .medium).monospacedDigit())
                            .fixedSize()
                            .foregroundStyle((chat.needYou ?? 0) > 0 ? Theme.attention : Theme.muted)
                            .accessibilityElement(children: .ignore)
                            .accessibilityLabel(tr(n == 1 ? "1 task" : "\(n) tasks", many(n, "задача", "задачи", "задач")) + ((chat.needYou ?? 0) > 0 ? tr(", needs you", ", ждёт вас") : ""))
                    }
                    if let n = chat.background, n > 0 {
                        // Something still runs in the background (backend/background.go).
                        HStack(spacing: 3) {
                            Image(systemName: "timer")
                            if n > 1 { Text("\(n)") }
                        }
                            .font(.ui(12.5 * Self.k, .medium).monospacedDigit())
                            .fixedSize()
                            .foregroundStyle(Theme.accent.opacity(0.85))
                            .accessibilityLabel(tr("\(n) in the background", "\(n) в фоне"))
                    }
                    RowTime(date: chat.updated).fixedSize()
                }
                if let from = chat.topicOf { TopicFrom(project: from, size: 13 * Self.k) }
                // Always two lines' room: a step's description often takes two, "Thinking…"
                // one, and the row changing height as Claude works shook the list.
                LinkedText(subtitle, size: 14.5 * Self.k, links: false)
                    .foregroundStyle(chat.waiting == true ? Theme.attention : notSent ? Theme.red : unread ? Theme.text.opacity(0.85) : Theme.muted)
                    .lineLimit(2, reservesSpace: true)
                    .multilineTextAlignment(.leading) // a button's label centers it on the Mac
            }
        }
        .contentShape(Rectangle())
    }

    /// The chat's own turn, not the task's: the Mac calls a chat with a running task "working" on its title.
    private var busy: Bool {
        guard chat.busy, let a = chat.activity, chat.status == "working" else { return chat.busy }
        return !tasks.contains { t in
            a == t.title || t.title == nil && (t.text.isEmpty || a.hasPrefix(String(t.text.prefix(20))))
        }
    }

    /// The model, only where its agent isn't the one new projects start on: said in every row, it's noise.
    /// It gives way to the project's name: cut, and gone where only a letter or two would be left.
    @ViewBuilder private var modelTag: some View {
        let e = chat.engine
        if e != Engine(store.startsOn?.model ?? "") {
            let model = Models.known((chat.model, chat.modelId), list: store.models).map(Models.withoutLevel)
            let text = Text(model ?? e.name).font(.ui(12.5 * Self.k)).foregroundStyle(Theme.muted).lineLimit(1)
            ViewThatFits(in: .horizontal) {
                text
                text.frame(minWidth: 44 * Self.k, idealWidth: 44 * Self.k, maxWidth: .infinity, alignment: .leading)
                Color.clear.frame(width: 0, height: 0)
            }
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(model.map { e.name + ", " + $0 } ?? e.name)
        }
    }

    /// What it's over, beside its name.
    static var over: some View { Over() }

    private struct Over: View {
        @Environment(\.dynamicTypeSize) private var typeSize

        var body: some View {
            // In the Mac's narrow list the mark alone: with the words the chat was called "General…". With large letters too,
            // where they pushed its name out altogether.
            ViewThatFits(in: .horizontal) {
                if typeSize <= .xLarge {
                    HStack(alignment: .firstTextBaseline, spacing: 5) {
                        PlanningMark(size: 12.5 * k)
                        Text(ChatMeta.planningOf).font(.ui(13 * k, .medium)).foregroundStyle(Theme.violet).fixedSize()
                    }
                }
                PlanningMark(size: 12.5 * k)
            }
        }
    }

    static var pin: some View {
        Image(systemName: "pin.fill")
            .font(.ui(11 * k))
            .foregroundStyle(Theme.faint)
            .rotationEffect(.degrees(45))
            .accessibilityLabel(tr("Pinned", "Закреплён"))
    }

    /// A finished answer nobody has read yet: a steady mint light, the preview brighter.
    private var unread: Bool { chat.unread == true && !busy && chat.waiting != true }

    private var notSent: Bool { Outbox.shared.failed(in: chat.id) }

    /// What it waits for, in its own words: the pink and the dot say that it waits.
    private var asked: String? {
        store.inbox?.open.first { $0.chat == chat.id && $0.waits && !store.closedHere.contains($0.id) }.map { MD.plain($0.asks) }.flatMap { $0.isEmpty ? nil : $0 }
    }

    private var subtitle: String {
        if chat.waiting == true { return asked ?? tr("Waiting for your answer", "Ждёт вашего ответа") }
        if notSent { return tr("Your message wasn't sent", "Ваше сообщение не отправлено") }
        if busy, let a = chat.words { return a }
        if busy { return chat.status == "thinking" ? tr("Thinking…", "Думает…") : tr("Working…", "Работает…") }
        var p = (chat.preview ?? "").replacingOccurrences(of: "`", with: "").replacingOccurrences(of: "**", with: "")
        if p.hasPrefix("You: ") { p = tr("You: ", "Вы: ") + p.dropFirst(5) } // the Mac's (summary, chat.go)
        for m in ["- ", "* ", "• ", "# ", "## ", "### "] where p.hasPrefix(m) { p.removeFirst(m.count) }
        return p
    }
}

/// "Other projects · N", "Archived · N": unfolds the rows below it.
struct FoldRow: View {
    let title: String
    let icon: String
    let count: Int
    let open: Bool
    let id: String
    let toggle: () -> Void

    var body: some View {
        Button(action: toggle) {
            HStack(spacing: 8) {
                Image(systemName: icon).font(.ui(13 * ChatRow.k)).frame(width: 18 * ChatRow.k)
                Text("\(title) · \(count)").font(.ui(14 * ChatRow.k, .medium))
                Image(systemName: "chevron.down").font(.ui(11 * ChatRow.k, .semibold))
                    .rotationEffect(.degrees(open ? 180 : 0))
                Spacer()
            }
            .foregroundStyle(Theme.faint)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier(id)
    }
}

struct ConnectionBadge: View {
    @Environment(AppStore.self) private var store
    /// With several computers it's a button, the way to the others.
    var open: (() -> Void)?

    var body: some View {
        if let open {
            Button(action: open) {
                HStack(spacing: 7) {
                    ConnectionDot(state: store.connection)
                    Text(store.mac?.name ?? "").foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
                }
                .font(.ui(14.5, .semibold))
                .padding(.horizontal, 14).frame(height: 36)
                .background(Theme.raised, in: .capsule)
                .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .animation(.snappy, value: store.connection)
            .padding(.leading, -4) // in line with the rest of the list
            .accessibilityLabel(tr("Computer", "Компьютер"))
            .accessibilityValue(store.mac?.name ?? "")
            .accessibilityIdentifier("list.computer")
        } else { plain }
    }

    private var plain: some View {
        HStack(spacing: 6) {
            switch store.connection {
            case .online:
                Circle().fill(Theme.green).frame(width: 7, height: 7)
                Text(store.mac?.name ?? "").lineLimit(1)
            case .connecting:
                ProgressView().controlSize(.mini).tint(Theme.muted)
                Text(tr("Connecting", "Подключение"))
            case .offline:
                Circle().fill(Theme.red).frame(width: 7, height: 7)
                Text(tr("Offline", "Не в сети"))
            }
        }
        .font(.ui(13, .medium))
        .foregroundStyle(Theme.muted)
        .animation(.snappy, value: store.connection)
    }
}

/// Holds a chat's model while it is on screen (subscribed), and lets it go after.
struct ChatScreen: View {
    @Environment(AppStore.self) private var store
    let id: String
    @State private var model: ChatModel?
    @State private var me = UUID()

    var body: some View {
        Group {
            if let model { ChatView(chat: model) } else { Theme.ground }
        }
        .onAppear {
            if model == nil { model = store.chat(id) }
            if let model { SidePages.shared.shows(model, on: me) }
        }
        .onDisappear {
            // The model's store: another computer's may be on the screen by now.
            if let model, SidePages.shared.gone(me, with: model) { model.store?.close(id) }
            model = nil
        }
    }
}

enum ProjectName {
    /// A folder name from what was typed: lowercase, spaces to hyphens, only ASCII letters,
    /// digits and "-_." (the Mac accepts no more).
    static func slug(_ s: String) -> String {
        s.lowercased().split(whereSeparator: { $0 == " " }).joined(separator: "-")
            .filter { $0.isASCII && ($0.isLetter || $0.isNumber || "-_.".contains($0)) }
    }

    /// Of a connected folder: only its name in Lunokod, so any words will do (goodName in places.go).
    static func free(_ s: String) -> String { s.trimmingCharacters(in: .whitespacesAndNewlines) }
    static func validFree(_ s: String) -> Bool {
        let s = free(s)
        return !s.isEmpty && s.count <= 64 && !s.contains("/") && !".-*~+".contains(s.first!)
    }

    static func valid(_ s: String) -> Bool { s.range(of: #"^[a-z0-9][a-z0-9._-]{0,63}$"#, options: .regularExpression) != nil }
}

/// A chat before its first message: say what you want, and it starts.
struct DraftChatView: View {
    @Environment(AppStore.self) private var store
    let project: String
    /// A new topic's: the message it's begun from.
    var aside: Aside?
    @Binding var path: [Route]
    /// The model picked here; nil: the one from the settings.
    @State private var picked: ModelPick?
    private var pick: ModelPick {
        picked ?? store.startsOn.map { ModelPick($0.model, $0.effort ?? "") } ?? ModelPick(store.settings?.model ?? "", store.settings?.effort ?? "")
    }
    private var model: String { pick.model }
    private var agent: String { Engine(model).agent }
    @State private var sending = false
    @State private var error: String?
    @State private var here = Here()
    @State private var about = false
    @State private var signing: Engine?
    @State private var picking = false
    @State private var agents = false
    /// The panel for a project around repositories.
    @State private var repos = false
    /// Examples of a first task that fit what's in the project's folder.
    @State private var fitting: [String] = []

    /// The draft of a new project that isn't named yet: the Mac names it after the first message (names.go).
    static let fresh = "*new"
    private var isFresh: Bool { project == Self.fresh }
    /// The chat over all the projects before its first message (planning.go on the Mac).
    static let planning = "*planning"
    private var isPlanning: Bool { project == Self.planning }
    /// A topic before its first message.
    static let topic = "*topic"
    private var isTopic: Bool { project == Self.topic }
    private var create: Bool { project.hasPrefix("+") }
    private var name: String { isFresh || isPlanning || isTopic ? "" : create ? String(project.dropFirst()) : project }
    private var info: Project? { store.projects.first { $0.name == name } }
    /// On the phone a new project opens with the keyboard closed: the big mic is easy to hit, and the
    /// first message is often dictated. A named project's draft, and the Mac and iPad, start in the field.
    private var autofocus: Bool { !((isFresh || isPlanning || isTopic) && UIDevice.current.userInterfaceIdiom == .phone) }

    var body: some View {
        // Not a safeAreaInset: with the keyboard up it left the words more room than there was, and the project's name went under Back.
        VStack(spacing: 0) {
            words
            // Over the words, should they not fit on a small screen, and with as much height as it wants: with half of it the field stayed one line high.
            Group {
                if store.cannotWork(Engine(model)) {
                    NoAgentCard(engine: Engine(model), others: ContinueOn(moves: store.moves(from: Engine(model)),
                                                                          title: tr("Or begin with", "Или начать на")) { picked = ModelPick($0.model) },
                                connecting: $signing, picking: $picking, agents: $agents)
                } else {
                    Composer(project: box, agent: Engine(model), busy: false, autofocus: autofocus, onSend: { text, images, files, secrets in
                        start(text, Enclosed(images: images, files: files, secrets: secrets), typed: true)
                    }, examples: examples, model: ComposerModel(pick: pick, label: Models.label((model, nil), list: store.models)) { picked = $0 })
                }
            }
            .disabled(sending)
            .readable()
            #if targetEnvironment(macCatalyst)
            .padding(.bottom, 16) // no home indicator's margin below it on the Mac, as New
            #endif
            .zIndex(1)
            .layoutPriority(1)
        }
        .background(Theme.ground)
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .takesDrops("new:" + box)
        .task { await store.loadCommands(project: isPlanning ? Self.planning : name) }
        .task(id: store.wantsFirstTasks && info?.isEmpty == false) {
            guard store.wantsFirstTasks, info?.isEmpty == false, fitting.isEmpty else { return }
            let files = await store.topFiles(name)
            guard !Task.isCancelled else { return }
            withAnimation(.snappy) { fitting = FirstTasks.of(files) }
        }
        .onAppear {
            here.on = true
            if error == nil, !sending, Drafts.text(key) != nil || !Drafts.enclosed(key).isEmpty { error = Drafts.trouble[key] } // it was left before it failed
        }
        .onDisappear { here.on = false }
        .asksRepos(name)
        .toolbar {
            // A project that's there already: all about it (pin, rename, archive, delete).
            if info != nil {
                ToolbarItem(placement: .topBarTrailing) {
                    Button { about = true } label: { Image(systemName: "info.circle").foregroundStyle(Theme.muted) }
                        .accessibilityIdentifier("draft.about")
                }
            }
        }
        .connects($signing, store)
        .panel(isPresented: $picking) { PickSubscriptionSheet().environment(store) }
        .panel(isPresented: $agents, height: 720) { UsageSheet().environment(store) }
        .panel(isPresented: $repos) {
            AroundSheet(sending: sending, error: error) { text, links in
                start(text, repos: links)
            }
        }
        .panel(isPresented: $about) {
            ProjectSheet(name: name) { route in
                about = false
                // Renamed, archived or deleted: back to the list; its chat: in place of the draft.
                guard route != .draft(name), !path.isEmpty else { return }
                path.removeLast()
                if let route { path.append(route) }
            }
            .environment(store) // as in the list: the Mac's sheets don't get it by themselves
        }
    }

    private var words: some View {
        VStack(alignment: .leading, spacing: 10) {
            Spacer()
            Beacon(mode: .working, size: 12).opacity(sending ? 1 : 0).accessibilityHidden(!sending) // a gray dot over the name said nothing
            Text(isFresh ? tr("New project", "Новый проект") : isTopic ? aside == nil ? tr("New topic", "Новая тема") : tr("Discuss separately", "Обсудить отдельно") : isPlanning ? ChatMeta.planning : name)
                .font(.ui(30, .bold))
                .foregroundStyle(Theme.text)
            if isPlanning {
                HStack(spacing: 7) {
                    PlanningMark(size: 15)
                    Text(ChatMeta.planningOf).font(.ui(16, .medium)).foregroundStyle(Theme.violet)
                }
            }
            Text(isFresh ? tr("Write what you want to build, research or try. The project gets its folder and its name from your first message.", "Напишите, что хотите сделать, исследовать или попробовать. Папку и название проект получит по первому сообщению.")
                 : isTopic ? aside.map { tr("\(agent) gets this message and what was said around it. The chat of \($0.from) goes on and hears nothing of this.", "\(agent) получит это сообщение и то, что было вокруг. Чат «\($0.from)» продолжит своё и ничего об этом не узнает.") } ?? TopicRows.about
                 : isPlanning ? tr("Ask what's going on and what waits for you, give work to any project or to several at once, talk over an idea. \(agent) here sees the tasks of all projects, hands work out and sees it through.", "Спросите, что сейчас идёт и что ждёт вас, дайте дело любому проекту или сразу нескольким, обсудите идею. \(agent) здесь видит задачи всех проектов, раздаёт работу и доводит её до конца.")
                 : create ? tr("A new folder in your projects. Tell \(agent) what to build in it.", "Новая папка среди ваших проектов. Скажите \(agent), что в ней сделать.")
                 : (info?.about ?? tr("What should \(agent) do here?", "Что здесь сделать \(agent)?")))
                .font(.ui(16))
                .foregroundStyle(Theme.muted)
            if let aside {
                AsideCard(title: tr("From \(aside.from)", "Из \(aside.from)"), text: aside.part ?? aside.text).padding(.top, 14)
                    .accessibilityElement(children: .combine).accessibilityIdentifier("draft.aside")
            }
            aboutStart
            // Not beside the very first project: it says nothing yet to who has none.
            if isFresh, store.knowsRepos, (store.few?.total ?? (store.projectsFailed ? 1 : 0)) > 0 {
                Button { Haptics.tap(); hideKeyboard(); error = nil; repos = true } label: {
                    HStack(spacing: 7) {
                        Image(systemName: "folder.badge.gearshape").font(.ui(14, .medium))
                        Text(tr("Around repositories", "Вокруг репозиториев")).font(.ui(15, .medium))
                    }
                    .foregroundStyle(Theme.link).padding(.vertical, 8).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .disabled(sending || store.cannotWork(Engine(model)))
                .accessibilityIdentifier("draft.repos")
            } else if info != nil {
                AroundCard(project: name, say: { start($0) }, brief: true).padding(.top, 14).disabled(sending)
            }
            if let error { Text(error).font(.ui(14)).foregroundStyle(Theme.red).padding(.top, 6) }
            Spacer()
            Spacer()
        }
        .padding(.horizontal, 24)
        .frame(maxWidth: .infinity, alignment: .leading)
        .readable()
        .frame(minHeight: 0, maxHeight: .infinity, alignment: .top)
        .contentShape(Rectangle())
        #if !targetEnvironment(macCatalyst) // there the box keeps the focus
        .onTapGesture { hideKeyboard() }
        #endif
    }

    /// For somebody who hasn't had a task done yet: for a project that's there, by what's in it, once that's known.
    private var examples: [String] {
        guard store.wantsFirstTasks, !isPlanning, !isTopic, !sending else { return [] }
        return info == nil || info?.isEmpty == true ? FirstTasks.general : fitting
    }

    /// What the user should know of the model it starts on: that it isn't the one they chose, and what Google does.
    @ViewBuilder private var aboutStart: some View {
        if picked == nil, let on = store.startsOn, let why = on.why, !store.cannotWork(Engine(model)) { // the card says it then
            // With nobody ready it's still on the chosen one, whose own words will come in the chat.
            let other = on.model != store.settings?.model
            let name = Engine(on.model) == Engine(store.settings?.model ?? "") ? Models.label((on.model, nil), list: store.models) : Engine(on.model).name
            Text(ServerText.show(why) + fullStop + (other ? tr(" This chat starts on \(name).", " Этот чат начнётся на \(name).") : "")).font(.ui(14)).foregroundStyle(Theme.attention).padding(.top, 6)
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityIdentifier("draft.why")
        }
        if Engine(model) == .antigravity {
            Text(Engine.googleKeeps).font(.ui(14)).foregroundStyle(Theme.muted).padding(.top, 6)
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityIdentifier("draft.google")
        }
    }

    /// What the box is for, and where its text is kept.
    private var box: String { isPlanning ? Self.planning : isTopic ? Self.topic + (aside.map { ":" + $0.item } ?? "") : name }
    private var key: String { Composer.draftKey(store.mac?.id, "new:" + box) }
    private var route: Route { isTopic ? .topic(aside) : .draft(project) }

    /// `typed`: from the box, where it's back if it couldn't be sent.
    private func start(_ text: String, _ with: Enclosed = Enclosed(), repos: [String] = [], typed: Bool = false) {
        guard Consent.shared.has(Engine(model)) else {
            Task { if await Consent.shared.ask(Engine(model)) { start(text, with, repos: repos, typed: typed) } }
            return
        }
        sending = true
        error = nil
        let key = typed ? key : key + "|made" // the app's own words, for repositories
        let clientID = Drafts.clientID(text, with, for: key)
        Task {
            var made: ChatSummary?
            let call = { () async -> String? in
                do { made = try await make(text, with, repos, clientID); return nil } catch { return error.localizedDescription }
            }
            let failed = typed ? await Drafts.send(text, with, from: key, by: call) : await Behind.finish("draft", call)
            guard let made else {
                error = failed
                sending = false
                return
            }
            Drafts.made(key)
            Haptics.send()
            self.repos = false
            // Left meanwhile, by Back or for another chat: what's on the screen stays (hgm-mqugmu; it crashed there).
            guard here.on, path.last == route else { return }
            var p = path
            p.removeLast()
            p.append(.chat(made.id))
            var t = Transaction()
            t.disablesAnimations = true
            withTransaction(t) { path = p }
        }
    }

    private func make(_ text: String, _ with: Enclosed, _ repos: [String], _ clientID: String) async throws -> ChatSummary {
        var body: [String: Any] = ["project": isPlanning ? Self.planning : name, "create": create, "idea": isFresh /* its name in the API since it was a sketch */, "text": text, "client_id": clientID,
                                   "images": with.images.map(\.json), "secrets": with.secrets.map(\.value), "shared_secrets": with.sharedSecrets]
        var refs: [[String: Any]] = []
        for f in with.files { refs.append(try await store.upload(f)) }
        body["files"] = refs
        if !repos.isEmpty { body["repos"] = repos }
        // "default" is over the settings' model; a server without settings doesn't know the word.
        if let picked, !picked.model.isEmpty || store.settings != nil {
            body["model"] = picked.model.isEmpty ? "default" : picked.model
            body["effort"] = picked.effort
        }
        let wait: TimeInterval = refs.isEmpty ? 40 : 300
        if isTopic {
            for k in ["project", "create", "idea"] { body[k] = nil }
            body["about"] = aside?.body
            return try await store.createTopic(body, timeout: wait)
        }
        return try Coding.decoder.decode(ChatSummary.self, from: try await store.call("POST", "/api/chats", body: body, timeout: wait))
    }
}

/// Whether a screen is there: asked long after it may have gone, when its own state isn't to be relied on.
private final class Here { var on = false }

/// The Mac and the iPad: the chat list as a sidebar, the open chat (or a new one's draft) beside it.
struct WideSplit: View {
    @Environment(AppStore.self) private var store
    @Binding var route: Route?
    @State private var columns = NavigationSplitViewVisibility.all
    /// Where the right part is, in the window.
    @State private var right = CGRect.zero
    /// The window's right edge.
    @State private var edge: CGFloat = 0
    @State private var hasTasks = false
    /// How wide the column is, or would be if it weren't put away; nil: no room for it.
    @State private var room: CGFloat?

    private var chat: ChatModel? { SidePages.shared.chat(chatID) }
    /// Counted from the list's end to the window's, so the column itself doesn't change it.
    private var free: CGFloat { right.width > 0 ? edge - right.minX : 0 }
    private var column: CGFloat? { hasTasks && !SidePages.shared.columnAway && chat != nil ? room : nil }

    private var chatID: String? { if case .chat(let id) = route { id } else { nil } }
    private var roomFor: String? { hasTasks && room != nil ? chat?.id : nil }
    private var columnOf: String? { column == nil ? nil : chat?.id }

    /// The split view is the same one with the column and without it, only narrower: the chat keeps its place.
    var body: some View {
        sideBySide
            .background { Color.clear.ignoresSafeArea().onGeometryChange(for: CGFloat.self) { $0.frame(in: .global).maxX } action: { edge = $0 } }
            .background { HasTasks(chat: chat) { if let has = $0 { hasTasks = has } } }
            .onChange(of: free, initial: true) { room = TasksColumn.width(in: free, shown: room != nil) }
            .onChange(of: roomFor, initial: true) { SidePages.shared.columnRoom = roomFor }
            .onChange(of: columnOf, initial: true) { SidePages.shared.column = columnOf }
    }

    private var sideBySide: some View {
        HStack(spacing: 0) {
            split
            if let column, let chat {
                TasksColumn(chat: chat, store: store).id(chat.id).frame(width: column)
            }
        }
    }

    private var split: some View {
        NavigationSplitView(columnVisibility: $columns) {
            // The list appends a route as on the phone; here it replaces the chat beside it.
            ChatListView(path: Binding(get: { route.map { [$0] } ?? [] }, set: { SidePages.shared.closeAll(); route = $0.last }),
                         selected: chatID)
                .environment(\.isList, true)
                .navigationSplitViewColumnWidth(min: WindowPart.shared.on ? 430 : 384, ideal: WindowPart.shared.on ? 450 : 420, max: 560) // narrower, the buttons over it lie on the switch
                .overlay(alignment: .trailing) {
                    Rectangle().fill(Color.white.opacity(0.1)).frame(width: 1).ignoresSafeArea()
                }
        } detail: {
            NavigationStack {
                Group {
                    switch route {
                    case .chat(let id): ChatScreen(id: id).id(id)
                    case .draft(let project):
                        DraftChatView(project: project, path: Binding(get: { route.map { [$0] } ?? [] }, set: { route = $0.last }))
                            .id("draft:" + project)
                    case .topic(let a):
                        DraftChatView(project: DraftChatView.topic, aside: a, path: Binding(get: { route.map { [$0] } ?? [] }, set: { route = $0.last })).id(a)
                    case .tasks(let from):
                        AllTasksView(from: from).id(from)
                    case .history:
                        DoneHistory()
                    case .usage:
                        UsageScreen()
                    case .feed:
                        FeedView { route = $0 }
                    case .inbox:
                        InboxView()
                    case nil:
                        VStack(spacing: 14) {
                            Text(store.onTopics ? tr("Pick a topic, or start a new one", "Выберите тему или начните новую") : store.few?.total == 0 ? tr("Begin with your first project", "Начните с первого проекта") : store.few?.only != nil ? tr("Open the project, or start a new one", "Откройте проект или начните новый")
                                 : tr("Pick a chat, or start a new one", "Выберите чат или начните новый")).font(.ui(16)).foregroundStyle(Theme.muted)
                        }
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                        .background(Theme.ground)
                    }
                }
                .besideList()
            }
            .environment(\.coveredByPage, !SidePages.shared.pages.isEmpty)
            .background { Color.clear.ignoresSafeArea().onGeometryChange(for: CGRect.self) { $0.frame(in: .global) } action: { right = $0 } }
        }
        .onAppear { SidePages.shared.appeared() }
        .onDisappear { SidePages.shared.gone() }
        // In a narrow window the system starts without the list, and with nothing open there was nothing to do but to guess its button; on the
        // Mac the menu's commands, which the list tells, were dead too.
        .task(id: route == nil) {
            try? await Task.sleep(for: .milliseconds(700)) // the window has its size by then
            guard !Task.isCancelled, route == nil, right.width > 0, right.minX < 100 else { return }
            columns = .detailOnly // what it is; it may say `.all` still, and the same again changes nothing
            try? await Task.sleep(for: .milliseconds(50))
            withAnimation { columns = .all }
        }
        .onChange(of: route) { SidePages.shared.closeAll() }
        .navigationSplitViewStyle(.balanced)
        .overlay {
            GeometryReader { g in
                let all = g.frame(in: .global)
                SidePagesView().frame(width: max(0, all.maxX - right.minX), height: all.height).offset(x: right.minX - all.minX)
            }
            .ignoresSafeArea(.keyboard)
        }
        // The chat hides the bar the split view puts its "show the list" button in, so it
        // draws that button in its own header (ChatView).
        .environment(\.macSidebar, $columns)
        // The only project's chat is there by itself (FewProjects).
        .onChange(of: Only(chat: store.listLoaded && !store.onTopics ? store.few?.chat : nil, route: route), initial: true) { _, now in
            if now.route == nil, let id = now.chat, store.chats.contains(where: { $0.id == id }) { route = .chat(id) }
        }
        // A chat deleted from its session panel leaves the list: close it here too.
        .onChange(of: (store.chats + (store.topics ?? [])).map(\.id)) {
            if case .chat(let id) = route, store.listLoaded, store.row(id) == nil { route = nil }
        }
    }
}
private struct Only: Equatable { let chat: String?, route: Route? }

#if targetEnvironment(macCatalyst)
/// The search over the Mac's list, where there's something to look for: the app's own field, as over the tasks (the system's had a border and
/// a ring of its own). Cmd-F goes to it; Escape clears it and leaves it.
private struct Searched: ViewModifier {
    let on: Bool
    let topics: Bool
    let ground: Color
    @Binding var query: String
    @FocusState private var typing: Bool

    private func leave() {
        query = ""
        typing = false
    }

    func body(content: Content) -> some View {
        content.safeAreaInset(edge: .top, spacing: 0) {
            if on {
                SearchField(query: $query, hint: ListBar.prompt(topics: topics), id: "list", typing: $typing, ground: ground)
                    .background {
                        Button("") { typing = true }.keyboardShortcut("f").opacity(0).accessibilityHidden(true)
                    }
                    .onReceive(NotificationCenter.default.publisher(for: UITextField.textDidBeginEditingNotification)) { n in
                        guard let field = n.object as? UITextField else { return }
                        DispatchQueue.main.async { if typing { EscapeKey.take(field, leave) } } // `typing` is set a moment later
                    }
                    .onChange(of: typing) {
                        SidePages.shared.leaveSearch = typing ? leave : nil
                        if !typing { EscapeKey.drop() }
                    }
                    .onDisappear { SidePages.shared.leaveSearch = nil; EscapeKey.drop() }
            }
        }
    }
}
#endif

extension EnvironmentValues {
    @Entry var macSidebar: Binding<NavigationSplitViewVisibility>? = nil
}

/// The app may begin in a chat over the list (FewProjects). A list that filled up under a chat keeps its title small after the first
/// Back; this scrolls it up to the large one, as it is after any other Back.
private struct TitleOpens: UIViewControllerRepresentable {
    func makeUIViewController(context: Context) -> Opener { Opener() }
    func updateUIViewController(_ c: Opener, context: Context) {}

    final class Opener: UIViewController {
        private var done = false

        override func viewDidAppear(_ animated: Bool) {
            super.viewDidAppear(animated)
            guard !done, let bar = navigationController?.navigationBar, navigationController?.viewControllers.count == 1 else { return }
            done = true
            var up: UIView? = view
            while let v = up, Opener.list(in: v) == nil { up = v.superview }
            guard let list = up.flatMap(Opener.list) else { return }
            let top = -list.adjustedContentInset.top
            guard bar.frame.height < 80, list.contentOffset.y <= top + 1 else { return }
            UIView.animate(withDuration: 0.25) {
                list.contentOffset.y = top - 60 // the bar grows, and the inset with it
                self.navigationController?.view.layoutIfNeeded()
                list.contentOffset.y = -list.adjustedContentInset.top
                self.navigationController?.view.layoutIfNeeded()
            }
        }

        private static func list(in v: UIView) -> UICollectionView? {
            if let c = v as? UICollectionView { return c }
            for s in v.subviews { if let c = list(in: s) { return c } }
            return nil
        }
    }
}
