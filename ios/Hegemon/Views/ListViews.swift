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

    var body: some View {
        Group {
            if store.mac == nil {
                PairView(link: pairLink)
            } else {
                #if targetEnvironment(macCatalyst)
                MacSplit(route: Binding(get: { path.last }, set: { path = $0.map { [$0] } ?? [] }))
                #else
                NavigationStack(path: $path) {
                    ChatListView(path: $path)
                        .navigationDestination(for: Route.self) { r in
                            switch r {
                            case .chat(let id): ChatScreen(id: id)
                            case .draft(let project): DraftChatView(project: project, path: $path)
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

struct ChatListView: View {
    @Environment(AppStore.self) private var store
    @Binding var path: [Route]
    /// The chat open beside the list (the Mac's split view), drawn as selected.
    var selected: String? = nil
    @State private var newChat = false
    @State private var showArchived = false
    #if targetEnvironment(macCatalyst)
    private let background = Theme.sidebar
    #else
    private let background = Theme.ground
    #endif

    var body: some View {
        List {
            ConnectionBadge()
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
                .listRowInsets(EdgeInsets(top: 0, leading: 20, bottom: 6, trailing: 16))
            if !store.listLoaded && store.chats.isEmpty {
                HStack { Spacer(); ProgressView().tint(Theme.muted); Spacer() }
                    .listRowBackground(Color.clear).padding(.top, 80)
            } else if store.chats.isEmpty {
                empty.listRowBackground(Color.clear)
            }
            // One list by recency (the user asked): each row is a folder with its one chat, an
            // idea marked with a lightbulb rather than kept in a section of its own. Archived
            // ones fold into one row at the end, opened in place.
            ForEach(store.chats.filter { $0.archived != true }) { c in row(c) }
            let archived = store.chats.filter { $0.archived == true }
            if !archived.isEmpty {
                ArchivedRow(count: archived.count, open: showArchived) {
                    withAnimation(.snappy) { showArchived.toggle() }
                }
                .listRowBackground(background)
                .listRowSeparator(.hidden)
                .listRowInsets(EdgeInsets(top: 18, leading: 16, bottom: 10, trailing: 16))
                if showArchived {
                    ForEach(archived) { c in row(c) }
                }
            }
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        .background(background)
        .navigationTitle("Hegemon")
        .toolbar { toolbar }
        .safeAreaInset(edge: .bottom) { newButton }
        #if DEBUG
        .task { if UserDefaults.standard.bool(forKey: "demoNewChat") { newChat = true } } // -demoNewChat YES: the picker
        #endif
        .sheet(isPresented: $newChat) {
            ProjectPicker { project in
                newChat = false
                // One chat per project: a project that has one opens it. An idea is always new.
                if let c = store.chats.first(where: { $0.project == project && $0.idea != true }) {
                    path.append(.chat(c.id))
                } else {
                    path.append(.draft(project))
                }
            }
            .presentationDetents([.large])
            .presentationBackground(Theme.ground)
        }
    }

    private func row(_ c: ChatSummary) -> some View {
                Button {
                    path.append(.chat(c.id))
                } label: {
                    ChatRow(chat: c)
                }
                .listRowBackground(c.id == selected ? Theme.raised : background)
                .listRowSeparatorTint(Theme.line)
                .listRowInsets(EdgeInsets(top: 12, leading: 16, bottom: 12, trailing: 16))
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

    private var newButton: some View {
            Button {
                Haptics.tap()
                newChat = true
            } label: {
                Label("New", systemImage: "plus")
                    .font(.ui(17, .semibold))
                    .foregroundStyle(Theme.ground)
                    .padding(.horizontal, 22)
                    .padding(.vertical, 14)
                    .background(Theme.aurora, in: Capsule())
                    .shadow(color: Theme.violet.opacity(0.45), radius: 18, y: 6)
            }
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
            Beacon(mode: Beacon.mode(status: chat.status, waiting: chat.waiting == true), size: 8 * Self.k)
                .alignmentGuide(.firstTextBaseline) { d in d[VerticalAlignment.center] + Fonts.ui(16.5 * Self.k, .semibold).xHeight / 2 }
            VStack(alignment: .leading, spacing: 4) {
                HStack(alignment: .firstTextBaseline) {
                    Text(chat.name)
                        .font(.ui(16.5 * Self.k, .semibold))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                    if chat.idea == true {
                        Image(systemName: "lightbulb")
                            .font(.ui(13 * Self.k))
                            .foregroundStyle(Theme.violet)
                            .accessibilityLabel("Idea")
                    }
                    Spacer(minLength: 8)
                    Text(chat.updated?.short ?? "")
                        .font(.ui(13 * Self.k).monospacedDigit())
                        .foregroundStyle(Theme.faint)
                }
                Text(subtitle)
                    .font(.ui(14.5 * Self.k))
                    .foregroundStyle(chat.waiting == true ? Theme.attention : Theme.muted)
                    .lineLimit(2)
                    .multilineTextAlignment(.leading) // a button's label centers it on the Mac
            }
        }
        .contentShape(Rectangle())
    }

    private var subtitle: String {
        if chat.waiting == true { return "Waiting for your answer" }
        if chat.busy, let a = chat.activity, !a.isEmpty { return a }
        if chat.busy { return chat.status == "thinking" ? "Thinking…" : "Working…" }
        var p = (chat.preview ?? "").replacingOccurrences(of: "`", with: "").replacingOccurrences(of: "**", with: "")
        for m in ["- ", "* ", "• ", "# ", "## ", "### "] where p.hasPrefix(m) { p.removeFirst(m.count) }
        return p
    }
}

/// "Archived · N" at the end of the list: unfolds the archived chats below it.
struct ArchivedRow: View {
    let count: Int
    let open: Bool
    let toggle: () -> Void

    var body: some View {
        Button(action: toggle) {
            HStack(spacing: 8) {
                Image(systemName: "archivebox").font(.ui(13 * ChatRow.k))
                Text("Archived · \(count)").font(.ui(14 * ChatRow.k, .medium))
                Image(systemName: "chevron.down").font(.ui(11 * ChatRow.k, .semibold))
                    .rotationEffect(.degrees(open ? 180 : 0))
                Spacer()
            }
            .foregroundStyle(Theme.faint)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("list.archived")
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

struct ProjectPicker: View {
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    let onPick: (String) -> Void
    @State private var query = ""
    @State private var creating = false
    @State private var newName = ""

    var body: some View {
        NavigationStack {
            List {
                // Its own card above the projects: with its icon, inside their card it looked crooked.
                if query.isEmpty { Section {
                    Button { onPick(DraftChatView.idea) } label: {
                        HStack(spacing: 12) {
                            Image(systemName: "lightbulb").font(.ui(18)).foregroundStyle(Theme.accent).frame(width: 24)
                            VStack(alignment: .leading, spacing: 3) {
                                Text("New idea").font(.ui(16, .semibold)).foregroundStyle(Theme.text)
                                Text("No project yet: research something or try it out")
                                    .font(.ui(13.5)).foregroundStyle(Theme.muted).lineLimit(2)
                            }
                        }
                        .padding(.vertical, 3)
                    }
                    .listRowBackground(Theme.surface)
                    .accessibilityIdentifier("picker.idea")
                } }
                Section {
                if !query.isEmpty, !filtered.contains(where: { $0.name.lowercased() == query.lowercased() }), Self.valid(slug) {
                    Button { onPick("+" + slug) } label: {
                        Label("New project \u{201C}\(slug)\u{201D}", systemImage: "folder.badge.plus").foregroundStyle(Theme.accent)
                    }
                    .listRowBackground(Theme.surface)
                }
                ForEach(filtered) { p in
                    Button { onPick(p.name) } label: {
                        VStack(alignment: .leading, spacing: 3) {
                            HStack {
                                Text(p.name).font(.ui(16, .semibold)).foregroundStyle(Theme.text)
                                if p.archived == true {
                                    Image(systemName: "archivebox").font(.ui(12)).foregroundStyle(Theme.faint)
                                        .accessibilityLabel("Archived")
                                }
                                Spacer(minLength: 8)
                                // A project with a chat continues it: when it last spoke.
                                if let t = p.lastChat, (p.chats ?? 0) > 0 {
                                    Text(t.short).font(.ui(13).monospacedDigit()).foregroundStyle(Theme.faint)
                                }
                            }
                            if let d = p.description, !d.isEmpty {
                                Text(d).font(.ui(13.5)).foregroundStyle(Theme.muted).lineLimit(2)
                            }
                        }
                        .padding(.vertical, 3)
                    }
                    .listRowBackground(Theme.surface)
                }
                }
            }
            .listSectionSpacing(16)
            .scrollContentBackground(.hidden)
            .background(Theme.ground)
            .overlay { if store.projects.isEmpty { ProgressView().tint(Theme.muted) } }
            .searchable(text: $query, placement: .navigationBarDrawer(displayMode: .always), prompt: "Find or name a project")
            .navigationTitle("Choose a project")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar { ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } } }
            .task { await store.loadProjects() }
        }
    }

    private var filtered: [Project] {
        guard !query.isEmpty else { return store.projects }
        let q = query.lowercased()
        return store.projects.filter { $0.name.lowercased().contains(q) || ($0.description ?? "").lowercased().contains(q) }
    }

    private var slug: String { Self.slugify(query) }

    /// A folder name from what was typed: lowercase, spaces to hyphens, only ASCII letters,
    /// digits and "-_." (the Mac accepts no more).
    static func slugify(_ s: String) -> String {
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
            Text(isIdea ? "New idea" : name)
                .font(.ui(30, .bold))
                .foregroundStyle(Theme.text)
            Text(isIdea ? "What's on your mind? It gets its own folder in ~/Ideas with a made-up name, like purple-unicorn, and can become a project later."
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

#if targetEnvironment(macCatalyst)
/// The Mac: the chat list as a sidebar, the open chat (or a new one's draft) beside it.
struct MacSplit: View {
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
#endif
