import SwiftUI

/// The phone's stack, and a narrow iPad window's: the list, and over it what's opened. Where the iPhone is wide, an unfolded iPhone Duo, the
/// list stands beside it. It's the same stack folded and unfolded: made anew, as by a switch to `WideSplit`, the chat lost in the middle of
/// work what was attached, its place, an open panel and the keyboard. docs/duo.md.
struct PhoneStack: View {
    @Environment(AppStore.self) private var store
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Binding var path: [Route]
    @State private var size = CGSize.zero
    /// Where the fold begins while the phone is half open like a book.
    @State private var fold: CGFloat?
    /// The list has stood beside: from then on it's only hidden, since a panel opened from it goes with it.
    @State private var unfolded = false

    /// The narrowest window with room for both: an iPhone Duo upright is 669, lying 951.
    static func lies(_ width: CGFloat) -> Bool { width >= 800 }
    /// The list's width, never so much that the chat is narrower than on a phone; half open, the two parts meet at the fold.
    static func list(in width: CGFloat, fold: CGFloat?) -> CGFloat {
        if let fold, fold >= 360, width - fold >= 360 { return fold }
        return 384
    }

    private var wide: Bool { UIDevice.current.userInterfaceIdiom == .phone && sizeClass == .regular && Self.lies(size.width) }
    private var list: CGFloat { wide ? Self.list(in: size.width, fold: fold) : 0 }
    private var open: String? { if case .chat(let id) = path.last { id } else { nil } }

    var body: some View {
        stack
            .padding(.leading, list)
            .overlay(alignment: .leading) { if unfolded { beside } }
            .overlay { SidePagesView().padding(.leading, list).ignoresSafeArea(.keyboard) }
            .background {
                Color.clear.ignoresSafeArea()
                    .onGeometryChange(for: CGSize.self) { $0.size } action: { size = $0 }
                    .onGeometryChange(for: CGFloat?.self) { Self.fold($0) } action: { fold = $0 }
            }
            .background(Theme.ground.ignoresSafeArea())
            .onChange(of: wide, initial: true) { was, now in
                if now { unfolded = true; SidePages.shared.appeared() } else if was { SidePages.shared.folded() }
            }
            .onDisappear { if wide { SidePages.shared.gone() } }
            .onChange(of: path) { SidePages.shared.closeAll() }
            // One deleted in the list beside it.
            .onChange(of: wide ? (store.chats + (store.topics ?? [])).map(\.id) : []) {
                if wide, let open, store.listLoaded, store.row(open) == nil { path = [] }
            }
    }

    private static func fold(_ g: GeometryProxy) -> CGFloat? {
        guard #available(iOS 27.1, *), let f = g.reservedRegions(kind: .division).first(where: \.isActive)?.frame, f.height > f.width else { return nil }
        return f.midX
    }

    private var beside: some View {
        NavigationStack {
            ChatListView(path: Binding(get: { path }, set: { SidePages.shared.closeAll(); path = $0.suffix(1) }), selected: open)
                .environment(\.isList, true)
        }
        .frame(width: wide ? list : 384)
        .overlay(alignment: .trailing) { Rectangle().fill(Color.white.opacity(0.1)).frame(width: 1).ignoresSafeArea() }
        .opacity(wide ? 1 : 0)
        .allowsHitTesting(wide)
        .accessibilityHidden(!wide)
    }

    private var stack: some View {
        NavigationStack(path: $path) {
            // Stays under what covers it, with the panel that may be open over it.
            ChatListView(path: $path)
                .overlay { if wide { NothingOpen() } }
                .toolbar(wide ? .hidden : .automatic, for: .navigationBar)
                .accessibilityHidden(wide)
                .navigationDestination(for: Route.self) { r in
                    screen(r)
                        .navigationBarBackButtonHidden(wide && path.count < 2) // the list is beside it
                        .environment(\.coveredByPage, !SidePages.shared.pages.isEmpty)
                        .environment(\.isBesideList, wide)
                }
        }
    }

    @ViewBuilder private func screen(_ r: Route) -> some View {
        switch r {
        // .id: a push or a link goes from one chat straight to another, and the
        // screen kept the first one's model.
        case .chat(let id): ChatScreen(id: id).id(id)
        case .draft(let project): DraftChatView(project: project, path: $path).id("draft:" + project)
        case .topic(let a): DraftChatView(project: DraftChatView.topic, aside: a, path: $path).id(a)
        case .tasks(let from): AllTasksView(from: from)
        case .history: DoneHistory()
        case .usage: UsageScreen()
        case .feed: FeedView { path.append($0) }
        case .inbox: InboxView()
        }
    }
}

/// Beside the list, before anything is opened.
struct NothingOpen: View {
    @Environment(AppStore.self) private var store

    var body: some View {
        Text(store.onTopics ? tr("Pick a topic, or start a new one", "Выберите тему или начните новую") : store.few?.total == 0 ? tr("Begin with your first project", "Начните с первого проекта") : store.few?.only != nil ? tr("Open the project, or start a new one", "Откройте проект или начните новый")
             : tr("Pick a chat, or start a new one", "Выберите чат или начните новый")).font(.ui(16)).foregroundStyle(Theme.muted)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Theme.ground)
    }
}
