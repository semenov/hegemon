import SwiftUI

enum Route: Hashable {
    case chat(String)
    case draft(String) // a project, before the first message
}

struct RootView: View {
    @Environment(AppStore.self) private var store
    @Environment(\.scenePhase) private var phase
    @State private var path: [Route] = []
    @State private var pairLink: PairLink?
    @Environment(\.horizontalSizeClass) private var sizeClass

    var body: some View {
        Group {
            if store.mac == nil {
                PairView(link: pairLink)
            } else {
                #if targetEnvironment(macCatalyst)
                WideSplit(route: Binding(get: { path.last }, set: { path = $0.map { [$0] } ?? [] }))
                #else
                // The iPad full screen (or a wide half) gets the Mac's layout, a narrow one the phone's.
                if sizeClass == .regular {
                    WideSplit(route: Binding(get: { path.last }, set: { path = $0.map { [$0] } ?? [] }))
                } else {
                    NavigationStack(path: $path) {
                        ChatListView(path: $path)
                            .navigationDestination(for: Route.self) { r in
                                switch r {
                                case .chat(let id): ChatScreen(id: id)
                                case .draft(let project): DraftChatView(project: project, path: $path)
                                }
                            }
                    }
                }
                #endif
            }
        }
        .tint(Theme.accent)
        .preferredColorScheme(.dark)
        .onOpenURL { url in
            if let l = PairLink(url.absoluteString) {
                pairLink = l
                if store.mac != nil { Task { try? await store.pair(l) } }
            }
        }
        .onChange(of: Push.shared.opened) {
            guard let id = Push.shared.opened else { return }
            Push.shared.opened = nil
            if path.last != .chat(id) { path = [.chat(id)] }
        }
        .onChange(of: path, initial: true) {
            if case .chat(let id) = path.last { Push.shared.visibleChat = id } else { Push.shared.visibleChat = nil }
        }
        .onChange(of: phase, initial: true) {
            #if DEBUG
            Log.probe("scene: \(phase)")
            #endif
            if phase == .active { store.start() } else if phase == .background { store.pause() }
        }
        .task {
            #if DEBUG
            if let s = UserDefaults.standard.string(forKey: "pairLink"), let l = PairLink(s), store.mac?.id != l.macID {
                try? await store.pair(l)
            }
            if let id = UserDefaults.standard.string(forKey: "openChat") {
                path = [id.hasPrefix("draft:") ? .draft(String(id.dropFirst(6))) : .chat(id)]
            }
            #endif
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
    /// When it last spoke; a project without a chat, when its files last changed.
    var lastChat: Date? {
        switch self {
        case .chat(let c, _): c.updated
        case .project: nil
        }
    }
    var active: Date {
        switch self {
        case .chat(let c, let p): [c.updated, p?.modified].compactMap { $0 }.max() ?? .distantPast
        case .project(let p): p.active ?? .distantPast
        }
    }
    var isIdea: Bool { if case .chat(let c, _) = self { c.idea == true } else { false } }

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

/// What the list's panel is about: a project (by name), or a sketch (its chat).
struct About: Identifiable {
    let name: String
    var sketch: String? = nil
    var id: String { sketch ?? name }

    init?(_ e: ListEntry) {
        switch e {
        case .chat(let c, _) where c.idea == true: name = c.name; sketch = c.id
        case .chat(_, let p?): name = p.name
        case .project(let p): name = p.name
        default: return nil
        }
    }
}

/// The main list (the user asked, Dec 8): every folder, with a chat or not. Recent are the
/// pinned and those that spoke in the last 14 days; the rest under "All projects", folded;
/// archived ones under "Archived" (out of Recent too). Search covers all of them.
struct ChatListView: View {
    @Environment(AppStore.self) private var store
    @Binding var path: [Route]
    /// The chat open beside the list (the Mac's split view), drawn as selected.
    var selected: String? = nil
    @State private var showArchived = false
    @AppStorage("showAllProjects") private var showAll = false
    @State private var query = ""
    @State private var naming = false
    @State private var newOpen = false
    @State private var newName = ""
    @State private var about: About?
    @State private var actionError: String?
    #if targetEnvironment(macCatalyst)
    private let background = Theme.sidebar
    #else
    private let background = Theme.ground
    #endif

    static let recentDays = 14.0

    private var entries: [ListEntry] {
        let byName = Dictionary(store.projects.map { ($0.name, $0) }, uniquingKeysWith: { a, _ in a })
        var out: [ListEntry] = store.chats.map { c in .chat(c, c.idea == true ? nil : byName[c.project]) }
        let talked = Set(store.chats.filter { $0.idea != true }.map(\.project))
        out += store.projects.filter { !talked.contains($0.name) }.map { .project($0) }
        return out
    }

    var body: some View {
        let all = entries
        let cutoff = Date().addingTimeInterval(-Self.recentDays * 86400)
        let live = all.filter { !$0.archived }
        let recent = live.filter { $0.pinned || ($0.lastChat ?? .distantPast) > cutoff }
            .sorted { ($0.pinned ? 1 : 0, $0.active) > ($1.pinned ? 1 : 0, $1.active) }
        let recentIDs = Set(recent.map(\.id))
        let rest = live.filter { !recentIDs.contains($0.id) }.sorted { $0.active > $1.active }
        let archived = all.filter(\.archived).sorted { $0.active > $1.active }
        List {
            ConnectionBadge()
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
                .listRowInsets(EdgeInsets(top: 0, leading: 20, bottom: 6, trailing: 16))
            if !query.isEmpty {
                searchResults(all)
            } else {
                if !store.listLoaded && all.isEmpty {
                    HStack { Spacer(); ProgressView().tint(Theme.muted); Spacer() }
                        .listRowBackground(Color.clear).padding(.top, 80)
                } else if all.isEmpty {
                    empty.listRowBackground(Color.clear)
                }
                ForEach(recent) { row($0) }
                if !rest.isEmpty {
                    fold(FoldRow(title: "All projects", icon: "folder", count: rest.count, open: showAll, id: "list.all") {
                        withAnimation(.snappy) { showAll.toggle() }
                    })
                    if showAll { ForEach(rest) { row($0) } }
                }
                if !archived.isEmpty {
                    fold(FoldRow(title: "Archived", icon: "archivebox", count: archived.count, open: showArchived, id: "list.archived") {
                        withAnimation(.snappy) { showArchived.toggle() }
                    })
                    if showArchived { ForEach(archived) { row($0) } }
                }
            }
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        .background(background)
        .navigationTitle("Hegemon")
        .searchable(text: $query, prompt: "Find or name a project")
        .toolbar { toolbar }
        // The list dims under the open New panel; a tap anywhere closes it.
        .overlay {
            Color.black.opacity(newOpen ? 0.45 : 0)
                .ignoresSafeArea()
                .allowsHitTesting(newOpen)
                .onTapGesture { withAnimation(NewButton.close) { newOpen = false } }
        }
        .safeAreaInset(edge: .bottom) { if query.isEmpty { newButton } }
        .onChange(of: query) { if !query.isEmpty { newOpen = false } }
        .task { if store.projects.isEmpty { await store.loadProjects() } }
        #if DEBUG
        .task { if UserDefaults.standard.bool(forKey: "demoNewChat") { naming = true } } // -demoNewChat YES: New project
        #endif
        .alert("New project", isPresented: $naming) {
            TextField("name", text: $newName)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
            Button("Create") { open(name: ProjectName.slug(newName)) }
                .disabled(!ProjectName.valid(ProjectName.slug(newName)))
            Button("Cancel", role: .cancel) {}
        } message: {
            Text("A new folder in your projects. Claude starts there with your first message.")
        }
        .alert("Couldn't do that", isPresented: Binding(get: { actionError != nil }, set: { if !$0 { actionError = nil } })) {
            Button("OK") {}
        } message: {
            Text(actionError ?? "")
        }
        .sheet(item: $about) { a in
            ProjectSheet(name: a.name, sketch: a.sketch) { route in
                about = nil
                if let route { path.append(route) }
            }
        }
    }

    /// Opens a project by name: its chat if it has one, a draft if not, a new folder if there's none.
    private func open(name: String) {
        if let c = store.chats.first(where: { $0.project == name && $0.idea != true }) {
            path.append(.chat(c.id))
        } else if store.projects.contains(where: { $0.name == name }) {
            path.append(.draft(name))
        } else {
            path.append(.draft("+" + name))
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
        if ProjectName.valid(slug), !all.contains(where: { $0.name.lowercased() == slug }) {
            Button { open(name: slug) } label: {
                Label("New project \u{201C}\(slug)\u{201D}", systemImage: "folder.badge.plus")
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

    private func row(_ e: ListEntry) -> some View {
        Button {
            switch e {
            case .chat(let c, _): path.append(.chat(c.id))
            case .project(let p): path.append(.draft(p.name))
            }
        } label: {
            switch e {
            case .chat(let c, _): ChatRow(chat: c)
            case .project(let p): ProjectRow(project: p)
            }
        }
        .listRowBackground({ if case .chat(let c, _) = e, c.id == selected { Theme.raised } else { background } }())
        .listRowSeparatorTint(Theme.line)
        .listRowInsets(EdgeInsets(top: 12, leading: 16, bottom: 12, trailing: 16))
        .accessibilityIdentifier("row." + e.name)
        .contextMenu { menu(e) }
        // Swipes (the user asked): right to pin, left to archive (a full swipe does it) or More,
        // the project's panel (Delete is there, with what it would lose).
        .swipeActions(edge: .leading, allowsFullSwipe: true) {
            Button {
                Task { actionError = await pin(e, !e.pinned) }
            } label: {
                Label(e.pinned ? "Unpin" : "Pin", systemImage: e.pinned ? "pin.slash.fill" : "pin.fill")
            }
            .tint(Theme.violet)
            .accessibilityIdentifier("swipe.pin")
        }
        .swipeActions(edge: .trailing, allowsFullSwipe: true) {
            Button {
                Task { actionError = await archive(e, !e.archived) }
            } label: {
                Label(e.archived ? "Unarchive" : "Archive", systemImage: e.archived ? "tray.and.arrow.up.fill" : "archivebox.fill")
            }
            .tint(Color(white: 0.38))
            .accessibilityIdentifier("swipe.archive")
            if let a = About(e) {
                Button { about = a } label: { Label("More", systemImage: "ellipsis.circle.fill") }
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
            Label(e.pinned ? "Unpin" : "Pin", systemImage: e.pinned ? "pin.slash" : "pin")
        }
        Button {
            Task { actionError = await archive(e, !e.archived) }
        } label: {
            Label(e.archived ? "Unarchive" : "Archive", systemImage: e.archived ? "tray.and.arrow.up" : "archivebox")
        }
        if let a = About(e) {
            Button { about = a } label: { Label(a.sketch != nil ? "About the sketch" : "About the project", systemImage: "info.circle") }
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
            ToolbarItem(placement: .topBarTrailing) {
                Menu {
                    if let mac = store.mac { Text("Paired with \(mac.name)") }
                    if let l = store.limits, let f = l.fiveHour {
                        Text("5-hour limit: \(Int(f * 100))% used")
                        if let w = l.week { Text("Week: \(Int(w * 100))% used") }
                    }
                    Button(role: .destructive) { store.unpair() } label: { Label("Forget this Mac", systemImage: "xmark.circle") }
                } label: {
                    Image(systemName: "ellipsis.circle").foregroundStyle(Theme.muted)
                }
            }
    }

    /// New: a sketch (its own folder in ~/Sketches) or a project by name. The panel grows out of
    /// the button (the user asked, instead of the system menu dropping down).
    private var newButton: some View {
            NewButton(open: $newOpen, sketch: { path.append(.draft(DraftChatView.idea)) },
                      project: { newName = ""; naming = true })
            // As tall as the button: the open panel grows up out of it, over the list, and
            // the list's inset doesn't change.
            .frame(height: NewButton.height, alignment: .bottom)
            #if targetEnvironment(macCatalyst)
            .padding(.bottom, 24) // no home indicator's margin below it on the Mac
            #else
            .padding(.bottom, 8)
            #endif
    }

    private var empty: some View {
        VStack(spacing: 14) {
            Beacon(mode: .idle, size: 14)
            Text("No chats yet").font(.ui(20, .semibold)).foregroundStyle(Theme.text)
            Text("Start one in any project on \(store.mac?.name ?? "your Mac"). Claude works there in auto mode, and you follow along here.")
                .font(.ui(15)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
        }
        .frame(maxWidth: .infinity)
        .padding(.top, 100)
        .padding(.horizontal, 24)
    }
}

/// The New button, and the panel it opens: the capsule itself stretches up and out into a
/// card with the choices, its gradient giving way to the card's color, the label fading as the
/// rows come in; closing runs it back into the capsule. One view all along, so nothing jumps.
struct NewButton: View {
    @Binding var open: Bool
    let sketch: () -> Void
    let project: () -> Void
    @State private var closed = CGSize(width: 128, height: 52)

    static let height: CGFloat = 52
    static let opening = Animation.spring(response: 0.42, dampingFraction: 0.78)
    static let close = Animation.spring(response: 0.32, dampingFraction: 0.95)
    private static let panel = CGSize(width: 300, height: 154)

    var body: some View {
        let size = open ? Self.panel : closed
        let radius = open ? 26 : size.height / 2
        let shape = RoundedRectangle(cornerRadius: radius, style: .continuous)
        ZStack(alignment: .bottom) {
            shape.fill(Theme.raised)
            shape.fill(Theme.aurora).opacity(open ? 0 : 1)
            shape.strokeBorder(Color.white.opacity(open ? 0.08 : 0), lineWidth: 1)

            // The choices, coming in from where the button was.
            VStack(spacing: 0) {
                row("New sketch", note: "Research or try something out", icon: "scribble.variable", id: "new.sketch", sketch)
                Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 58)
                row("New project", note: "A new folder in your projects", icon: "folder.badge.plus", id: "new.project", project)
            }
            .padding(.vertical, 8)
            .frame(width: Self.panel.width, height: Self.panel.height)
            .opacity(open ? 1 : 0)
            .scaleEffect(open ? 1 : 0.6, anchor: .bottom)
            .allowsHitTesting(open)

            // The button's own label; its size is the closed capsule's.
            Button {
                Haptics.tap()
                withAnimation(Self.opening) { open = true }
            } label: {
                Label("New", systemImage: "plus")
                    .font(.ui(17, .semibold))
                    .foregroundStyle(Theme.ground)
                    .padding(.horizontal, 22)
                    .frame(height: Self.height)
                    .fixedSize()
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .onGeometryChange(for: CGSize.self) { $0.size } action: { closed = $0 }
            .opacity(open ? 0 : 1)
            .scaleEffect(open ? 0.7 : 1, anchor: .bottom)
            .allowsHitTesting(!open)
            .accessibilityIdentifier("list.new")
        }
        // Bottom-aligned: the rows block is the panel's size all along, and the button sits at
        // its bottom; centered, the label fell below the capsule's clip.
        .frame(width: size.width, height: size.height, alignment: .bottom)
        .clipShape(shape)
        .shadow(color: open ? .black.opacity(0.5) : Theme.violet.opacity(0.45), radius: open ? 24 : 18, y: open ? 10 : 6)
        #if targetEnvironment(macCatalyst)
        .onKeyPress(.escape) { guard open else { return .ignored }; withAnimation(Self.close) { open = false }; return .handled }
        #endif
    }

    private func row(_ title: String, note: String, icon: String, id: String, _ run: @escaping () -> Void) -> some View {
        Button {
            Haptics.tap()
            withAnimation(Self.close) { open = false }
            run()
        } label: {
            HStack(spacing: 14) {
                Image(systemName: icon)
                    .font(.ui(18, .semibold))
                    .foregroundStyle(Theme.accent)
                    .frame(width: 28)
                VStack(alignment: .leading, spacing: 2) {
                    Text(title).font(.ui(16, .semibold)).foregroundStyle(Theme.text)
                    Text(note).font(.ui(12.5)).foregroundStyle(Theme.muted).lineLimit(1)
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 16)
            .frame(maxHeight: .infinity)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier(id)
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
                    Text(project.modified?.short ?? "")
                        .font(.ui(13 * ChatRow.k).monospacedDigit())
                        .foregroundStyle(Theme.faint)
                }
                if let d = project.description, !d.isEmpty {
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

struct ChatRow: View {
    let chat: ChatSummary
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
                    if chat.idea == true {
                        Image(systemName: "scribble.variable")
                            .font(.ui(13 * Self.k))
                            .foregroundStyle(Theme.violet)
                            .accessibilityLabel("Sketch")
                    }
                    if chat.pinned == true { Self.pin }
                    Spacer(minLength: 8)
                    if let n = chat.background, n > 0 {
                        // Something still runs in the background (backend/background.go).
                        HStack(spacing: 3) {
                            Image(systemName: "timer")
                            if n > 1 { Text("\(n)") }
                        }
                            .font(.ui(12.5 * Self.k, .medium).monospacedDigit())
                            .foregroundStyle(Theme.accent.opacity(0.85))
                            .accessibilityLabel("\(n) in the background")
                    }
                    Text(chat.updated?.short ?? "")
                        .font(.ui(13 * Self.k).monospacedDigit())
                        .foregroundStyle(Theme.faint)
                }
                Text(subtitle)
                    .font(.ui(14.5 * Self.k))
                    .foregroundStyle(chat.waiting == true ? Theme.attention : unread ? Theme.text.opacity(0.85) : Theme.muted)
                    // Always two lines' room: a step's description often takes two, "Thinking…"
                    // one, and the row changing height as Claude works shook the list.
                    .lineLimit(2, reservesSpace: true)
                    .multilineTextAlignment(.leading) // a button's label centers it on the Mac
            }
        }
        .contentShape(Rectangle())
    }

    static var pin: some View {
        Image(systemName: "pin.fill")
            .font(.ui(11 * k))
            .foregroundStyle(Theme.faint)
            .rotationEffect(.degrees(45))
            .accessibilityLabel("Pinned")
    }

    /// A finished answer nobody has read yet: a steady mint light, the preview brighter.
    private var unread: Bool { chat.unread == true && !chat.busy && chat.waiting != true }

    private var subtitle: String {
        if chat.waiting == true { return "Waiting for your answer" }
        if chat.busy, let a = chat.activity, !a.isEmpty { return a }
        if chat.busy { return chat.status == "thinking" ? "Thinking…" : "Working…" }
        var p = (chat.preview ?? "").replacingOccurrences(of: "`", with: "").replacingOccurrences(of: "**", with: "")
        for m in ["- ", "* ", "• ", "# ", "## ", "### "] where p.hasPrefix(m) { p.removeFirst(m.count) }
        return p
    }
}

/// "All projects · N", "Archived · N": unfolds the rows below it.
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

    var body: some View {
        HStack(spacing: 6) {
            switch store.connection {
            case .online:
                Circle().fill(Theme.green).frame(width: 7, height: 7)
                Text(store.mac?.name ?? "").lineLimit(1)
            case .connecting:
                ProgressView().controlSize(.mini).tint(Theme.muted)
                Text("Connecting")
            case .offline:
                Circle().fill(Theme.red).frame(width: 7, height: 7)
                Text("Offline")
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

    var body: some View {
        Group {
            if let model { ChatView(chat: model) } else { Theme.ground }
        }
        .onAppear { if model == nil { model = store.chat(id) } }
        .onDisappear { store.close(id); model = nil }
    }
}

enum ProjectName {
    /// A folder name from what was typed: lowercase, spaces to hyphens, only ASCII letters,
    /// digits and "-_." (the Mac accepts no more).
    static func slug(_ s: String) -> String {
        s.lowercased().split(whereSeparator: { $0 == " " }).joined(separator: "-")
            .filter { $0.isASCII && ($0.isLetter || $0.isNumber || "-_.".contains($0)) }
    }

    static func valid(_ s: String) -> Bool { s.range(of: #"^[a-z0-9][a-z0-9._-]{0,63}$"#, options: .regularExpression) != nil }
}

/// A chat before its first message: say what you want, and it starts.
struct DraftChatView: View {
    @Environment(AppStore.self) private var store
    let project: String
    @Binding var path: [Route]
    @State private var model = ""
    @State private var sending = false
    @State private var error: String?
    @State private var about = false

    /// The draft's project for a new idea (ideas.go on the Mac): no project, its own folder.
    static let idea = "*idea"
    private var isIdea: Bool { project == Self.idea }
    private var create: Bool { project.hasPrefix("+") }
    private var name: String { isIdea ? "" : create ? String(project.dropFirst()) : project }
    private var info: Project? { store.projects.first { $0.name == name } }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Spacer()
            Beacon(mode: sending ? .working : .idle, size: 12)
            Text(isIdea ? "New sketch" : name)
                .font(.ui(30, .bold))
                .foregroundStyle(Theme.text)
            Text(isIdea ? "Something to research or try. It gets its own folder in ~/\u{2060}Sketches with a made-up name, like purple-unicorn, and can become a project later."
                 : create ? "A new folder in your projects. Tell Claude what to build in it."
                 : (info?.description ?? "What should Claude do here?"))
                .font(.ui(16))
                .foregroundStyle(Theme.muted)
            if let error { Text(error).font(.ui(14)).foregroundStyle(Theme.red).padding(.top, 6) }
            Spacer()
            Spacer()
        }
        .padding(.horizontal, 24)
        .frame(maxWidth: .infinity, alignment: .leading)
        .readable()
        .background(Theme.ground)
        .contentShape(Rectangle())
        .onTapGesture { hideKeyboard() }
        .safeAreaInset(edge: .bottom, spacing: 0) {
            Composer(project: name, busy: false, autofocus: true, onSend: { text, images, files in
                start(text, images, files)
            }, model: (model, Models.label((model, nil), list: store.models), { model = $0 }))
            .disabled(sending)
            .readable()
            #if targetEnvironment(macCatalyst)
            .padding(.bottom, 16) // no home indicator's margin below it on the Mac, as New
            #endif
        }
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .task { await store.loadCommands(project: name) }
        .toolbar {
            // A project that's there already: all about it (pin, rename, archive, delete).
            if info != nil {
                ToolbarItem(placement: .topBarTrailing) {
                    Button { about = true } label: { Image(systemName: "info.circle").foregroundStyle(Theme.muted) }
                        .accessibilityIdentifier("draft.about")
                }
            }
        }
        .sheet(isPresented: $about) {
            ProjectSheet(name: name) { route in
                about = false
                // Renamed, archived or deleted: back to the list; its chat: in place of the draft.
                guard route != .draft(name), !path.isEmpty else { return }
                path.removeLast()
                if let route { path.append(route) }
            }
        }
    }

    private func start(_ text: String, _ images: [Attachment], _ files: [FileAttachment]) {
        sending = true
        error = nil
        Task {
            do {
                var body: [String: Any] = ["project": name, "create": create, "idea": isIdea, "text": text, "client_id": UUID().uuidString,
                                           "images": images.map(\.json)]
                var refs: [[String: Any]] = []
                for f in files { refs.append(try await store.upload(f)) }
                body["files"] = refs
                if !model.isEmpty { body["model"] = model }
                let data = try await store.call("POST", "/api/chats", body: body, timeout: files.isEmpty ? 40 : 300)
                let s = try Coding.decoder.decode(ChatSummary.self, from: data)
                Haptics.send()
                var p = path
                p.removeLast()
                p.append(.chat(s.id))
                var t = Transaction()
                t.disablesAnimations = true
                withTransaction(t) { path = p }
            } catch {
                self.error = error.localizedDescription
                sending = false
            }
        }
    }
}

/// The Mac and the iPad: the chat list as a sidebar, the open chat (or a new one's draft) beside it.
struct WideSplit: View {
    @Environment(AppStore.self) private var store
    @Binding var route: Route?
    @State private var columns = NavigationSplitViewVisibility.all

    var body: some View {
        NavigationSplitView(columnVisibility: $columns) {
            // The list appends a route as on the phone; here it replaces the chat beside it.
            ChatListView(path: Binding(get: { route.map { [$0] } ?? [] }, set: { route = $0.last }),
                         selected: { if case .chat(let id) = route { id } else { nil } }())
                .navigationSplitViewColumnWidth(min: 340, ideal: 420, max: 560)
                .overlay(alignment: .trailing) {
                    Rectangle().fill(Color.white.opacity(0.1)).frame(width: 1).ignoresSafeArea()
                }
        } detail: {
            NavigationStack {
                switch route {
                case .chat(let id): ChatScreen(id: id).id(id)
                case .draft(let project):
                    DraftChatView(project: project, path: Binding(get: { route.map { [$0] } ?? [] }, set: { route = $0.last }))
                        .id("draft:" + project)
                case nil:
                    VStack(spacing: 14) {
                        Beacon(mode: .idle, size: 14)
                        Text("Pick a chat, or start a new one").font(.ui(16)).foregroundStyle(Theme.muted)
                    }
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .background(Theme.ground)
                }
            }
        }
        .navigationSplitViewStyle(.balanced)
        // The chat hides the bar the split view puts its "show the list" button in, so it
        // draws that button in its own header (ChatView).
        .environment(\.macSidebar, $columns)
        // A chat deleted from its session panel leaves the list: close it here too.
        .onChange(of: store.chats.map(\.id)) { _, ids in
            if case .chat(let id) = route, store.listLoaded, !ids.contains(id) { route = nil }
        }
    }
}
extension EnvironmentValues {
    @Entry var macSidebar: Binding<NavigationSplitViewVisibility>? = nil
}
