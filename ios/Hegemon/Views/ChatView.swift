import SwiftUI

struct ChatView: View {
    @Environment(AppStore.self) var store
    let chat: ChatModel
    @State private var atBottom = true
    /// Keep the end of the chat in view as it grows. Off once you scroll up to read; on again
    /// when you come back to the bottom, tap the arrow or send.
    @State private var follow = true
    @State private var position = ScrollPosition(edge: .bottom)
    /// Takes the chat along as an answer grows (ChatScroll.swift).
    @State private var end = ChatEnd()
    private var led: Bool { end.moving || chat.writing || chat.state.works }
    /// The open session panel, and which part (the phone's name and ring open different ones;
    /// as a separate state the sheet read a stale part on the first tap, the user saw it).
    @State var panel: SessionSheet.Part?
    @Environment(\.dismiss) var dismiss
    #if targetEnvironment(macCatalyst)
    @Environment(\.macSidebar) private var macSidebar
    #endif
    @State var resetError: String?
    @State var actionError: ActionError?
    @State var renameError: String?
    /// The tasks' screen or one's page, when it's open.
    @State var tasks: TaskOver?
    /// The agent being signed in to over the chat, and the list of them all (AgentSetup.swift).
    @State private var connecting: Engine?
    @State private var picking = false
    @State private var agents = false
    #if DEBUG
    private static var demoAdded = false
    #endif
    /// How many of the latest items are laid out. The chat is one plain VStack (a lazy one
    /// can't land exactly on the end), so a long chat would redraw all of it on every frame.
    @State private var window = ChatView.opening
    /// The first item laid out while you read above: a new one at the end mustn't take it away, or everything under it jumps up.
    @State private var top: String?
    /// The history from before the last compact or new session, folded until asked for.
    @State private var showEarlier = false
    @State private var loadingEarlier = false
    /// No insert animation while the earlier part goes in.
    @State private var quiet = false
    /// The scroll offset and content height before the earlier part went in, to stay in place.
    @State private var keep: (offset: CGFloat, height: CGFloat)?
    /// Something came below while you read (ChatHold.swift): the arrow is there however little it is, with a mark if it's a message or a card.
    @State private var more = false
    @State private var fresh = false
    /// The last row before it came: once it's the last again, the arrow has nothing to say.
    @State private var before: String?
    /// The row the chat goes to, and the one shown by its light.
    @State private var aim: String?
    @State private var lit: String?
    /// The latest scroll geometry, read without redrawing on every scroll.
    private var geo: ScrollGeo { chat.place }
    /// "Show earlier" lays out as many more.
    static let page = 120
    /// What a chat opens with, some ten screens. Each row laid out holds up the opening by some 10 ms, and all of them each change after it (docs/speed.md).
    static let opening = 60
    /// The coordinate space of the rows: 0 is where the scroll's offset is 0.
    static let column = "chat.column"

    /// The agent knows nothing from before these but a summary: the chat folds what's above. Not where the app compacted
    /// it by itself: nobody asked for it, and the last question may be right there.
    static func cuts(_ it: Item) -> Bool { it.kind == "compact" && it.auto != true || it.kind == "fresh" }

    private func firstShown(_ from: [ItemBox]) -> Int {
        // While the place is kept, new rows don't push the first ones out.
        let end = chat.hold?.last.flatMap { l in from.lastIndex { $0.id == l } }.map { $0 + 1 } ?? from.count
        let n = max(0, end - window)
        guard let top, let i = from.firstIndex(where: { $0.id == top }) else { return n }
        return min(i, n)
    }

    /// What isn't folded above the last compact or new session.
    private func shownPart(_ all: [ItemBox]) -> [ItemBox] {
        showEarlier ? all : all.lastIndex { Self.cuts($0.item) }.map { Array(all[$0...]) } ?? all
    }

    /// Holds what's laid out now as the first, until the chat follows its end again.
    private func holdTop() {
        guard !follow else { top = nil; return }
        let from = shownPart(chat.visible)
        top = from.isEmpty ? nil : from[firstShown(from)].id
    }

    /// A moment after something came by itself: is it below, out of sight? Then you read on, and the arrow says so. Else all is as it was.
    private func settle() async {
        guard let h = chat.hold else { return }
        try? await Task.sleep(for: .milliseconds(450))
        guard !Task.isCancelled, chat.hold == h else { return }
        let last = chat.visible.last
        if more, last?.id == before {
            (more, fresh, follow) = (false, false, atBottom)
        } else if geo.below > h.below + 2 {
            if follow { // before it's let go: the rows laid out stay the same
                let from = shownPart(chat.visible)
                top = from.isEmpty ? nil : from[firstShown(from)].id
                follow = false
            }
            if !more { before = h.last }
            more = true
            if let last, last.id != h.last, last.item.kind != "turn" || last.item.state != "quiet" { fresh = true }
        }
        chat.hold = nil
    }

    private func jump(to y: CGFloat) {
        var t = Transaction()
        t.disablesAnimations = true
        withTransaction(t) { position.scrollTo(y: y) }
    }

    /// To a message asked for from outside, however long ago it was.
    private func goTo() {
        guard chat.loaded, let g = Push.shared.goTo, g.chat == chat.id else { return }
        Push.shared.goTo = nil
        Task { @MainActor in
            try? await Task.sleep(for: .milliseconds(250)) // the chat has landed on its end, the page over it is gone
            quiet = true
            defer { quiet = false }
            for _ in 0..<40 where chat.index[g.item] == nil && chat.earlier > 0 { await chat.loadEarlier() }
            guard let i = chat.index[g.item] else { return }
            // What's folded into another row has that one's place.
            let all = chat.visible, before = Set(chat.boxes[...i].map(\.id))
            guard let row = all.last(where: { $0.id == g.item }) ?? all.last(where: { before.contains($0.id) }), let at = all.firstIndex(where: { $0 === row }) else { return }
            chat.hold = nil
            follow = false
            showEarlier = true
            window = max(window, all.count - at + 20)
            top = nil
            aim = row.id
            withAnimation(.easeIn(duration: 0.2)) { lit = row.id }
            try? await Task.sleep(for: .milliseconds(700)) // pictures and cards above find their height
            aim = nil
            try? await Task.sleep(for: .seconds(1.2))
            withAnimation(.easeOut(duration: 0.6)) { lit = nil }
        }
    }

    /// A topic has no tasks, only questions.
    private var tasksLine: TasksLine? {
        let waiting = chat.loaded ? store.waiting(in: chat.meta.isPlanning ? nil : chat.id) : []
        var line = TasksLine(todos: chat.meta.isTopic ? nil : chat.countedTodos, questions: waiting.count) {
            hideKeyboard()
            // The only one itself; of several, which.
            if waiting.count == 1 { tasks = TaskOver(store, waiting[0]) } else { tasks = TaskOver(chat: chat); tasks?.questions = true }
        } open: {
            hideKeyboard()
            // Where there's room beside the chat, they come and go there.
            if SidePages.shared.columnRoom == chat.id { SidePages.shared.columnAway.toggle() } else { tasks = TaskOver(chat: chat) }
        }
        if store.showsFiles, !chat.meta.isTopic, !chat.meta.isPlanning, !chat.meta.project.isEmpty {
            line.files = { hideKeyboard(); tasks = TaskOver(store, files: chat.meta.project) }
        }
        return line
    }

    /// The card about an agent that can't work stands in place of the box.
    private var noAgent: Bool {
        guard let store = chat.store, !chat.state.works, chat.loaded else { return false }
        return store.cannotWork(chat.meta.engine) || connecting == chat.meta.engine && store.agent(chat.meta.engine).state != .ready
    }

    private var replyBox: String? { noAgent ? nil : Composer.draftKey(chat.store?.mac?.id, chat.id) }

    var body: some View {
        #if DEBUG
        let _ = Frames.note("chat")
        let _ = HangWatch.at("chat of \(chat.boxes.count) rows, follow \(follow), led \(led), held \(chat.hold != nil), works \(chat.state.works), over it \(tasks != nil)")
        #endif
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                NoScrollToTop(end: end).frame(width: 0, height: 0)
                let all = chat.visible
                // After a compact Claude works from its summary, after Start fresh from nothing:
                // the chat starts there, what came before is one row until it's asked for (the
                // user asked).
                let cut = showEarlier ? nil : all.lastIndex { Self.cuts($0.item) }
                let from = cut.map { Array(all[$0...]) } ?? all
                let first = firstShown(from)
                let items = Array(from[first...])
                let stamps = Array(TimeStamp.marks(from.map(\.item))[first...])
                let folded = cut.map { all[..<$0].filter { $0.item.kind == "user" || $0.item.kind == "text" }.count } ?? 0
                if first == 0 && folded + chat.earlier > 0 {
                    EarlierRow(count: folded + chat.earlier, loading: loadingEarlier) {
                        guard let anchor = items.first?.id, !loadingEarlier else { return }
                        Task { @MainActor in
                            quiet = true
                            if folded == 0 {
                                loadingEarlier = true
                                await chat.loadEarlier()
                                loadingEarlier = false
                            }
                            // The earlier part goes in above at once, without animation, and the
                            // scroll moves down by what it added, so what's on screen stays where
                            // it is (the user saw it jerk and jump to the card when it scrolled there).
                            keep = (geo.offset, geo.height)
                            showEarlier = true
                            let all = chat.visible
                            window = all.count - (all.firstIndex { $0.id == anchor } ?? 0) + ChatView.page
                            try? await Task.sleep(for: .milliseconds(300))
                            quiet = false
                        }
                    }
                    .padding(.bottom, 20)
                }
                if first > 0 {
                    Button {
                        // Stay on what you were reading as the earlier part appears above it.
                        quiet = true
                        keep = (geo.offset, geo.height)
                        window += ChatView.page
                        Task { @MainActor in
                            try? await Task.sleep(for: .milliseconds(300))
                            quiet = false
                        }
                    } label: {
                        Text(tr("Show earlier", "Показать раньше"))
                            .font(.ui(14, .medium))
                            .foregroundStyle(Theme.muted)
                            .padding(.horizontal, 16).padding(.vertical, 8)
                            .background(Theme.surface, in: Capsule())
                    }
                    .buttonStyle(.plain)
                    .frame(maxWidth: .infinity)
                    .padding(.bottom, 20)
                }
                ForEach(Array(items.enumerated()), id: \.element.id) { i, box in
                    ColumnRow {
                        VStack(alignment: .leading, spacing: 0) {
                            if let date = stamps[i].day {
                                TimeStamp(date: date)
                                    .padding(.top, i > 0 ? 12 : 0)
                                    .padding(.bottom, 14)
                            }
                            ItemRow(box: box, chat: chat)
                            if let date = stamps[i].step {
                                Text(TimeStamp.clock(date))
                                    .font(.ui(12).monospacedDigit())
                                    .foregroundStyle(Theme.faint)
                                    .padding(.top, 6)
                            }
                        }
                    }
                        .background { if box.id == aim { Aim { jump(to: max(0, $0 - 60)) } } }
                        .background { if box.id == lit { RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.violet.opacity(0.13)).padding(-8).transition(.opacity) } }
                        .padding(.top, Self.spacing(before: box, prev: i > 0 ? items[i - 1] : nil))
                        .onHeightChange(in: Self.column) { end, by in
                            // A picture above came from the Mac: what you read below it stays in place.
                            guard !follow || chat.hold != nil, keep == nil, let to = geo.grew(end, by: by, atEnd: follow) else { return }
                            jump(to: to)
                        }
                        .transition(.asymmetric(insertion: .opacity.combined(with: .offset(y: 10)), removal: .opacity))
                }
                if chat.state.works {
                    WorkingLine(state: chat.state)
                        .padding(.top, 14)
                        .transition(.opacity)
                }
                BackgroundLines(chat: chat)
                if !chat.loaded {
                    HStack { Spacer(); ProgressView().tint(Theme.muted); Spacer() }.padding(.top, 60)
                }
                Color.clear.frame(height: 8).id("bottom")
            }
            .padding(.horizontal, 16)
            .padding(.top, 12)
            .readable()
            .animation(.snappy(duration: 0.28), value: chat.state.works)
            .animation(chat.loaded && !quiet ? .smooth(duration: 0.35) : nil, value: chat.boxes.count)
            .geometryGroup() // where the column is isn't animated with what comes into it
            .padding(.top, chat.pad.lead)
            .coordinateSpace(.named(Self.column))
        }
        .simultaneousGesture(TapGesture().onEnded {
            #if targetEnvironment(macCatalyst)
            BoxFocus.clicked(chat.id)
            #else
            hideKeyboard()
            #endif
        })
        .scrollPosition($position)
        .defaultScrollAnchor(.bottom)
        .modifier(KeepsPlace(chat: chat, follow: follow, led: led, settle: settle) { (more, fresh) = (false, false) })
        .repliesGo(to: replyBox) // and a scroll puts the keyboard away
        .onScrollGeometryChange(for: Bool.self) { g in
            g.visibleRect.maxY >= g.contentSize.height - 100
        } action: { _, near in
            atBottom = near
        }
        .onScrollPhaseChange { old, new in
            #if DEBUG
            Log.probe("scroll: \(old) → \(new), offset \(Int(geo.offset)) of \(Int(geo.height))")
            if new == .idle { Frames.shared.stop() } else { Frames.shared.start() }
            #endif
            // Only your own scrolling decides; the app's animated scrolls don't count.
            if new == .interacting { follow = false; end.stop() }
            if new == .idle && (old == .interacting || old == .decelerating) {
                // Back at the end: what came meanwhile lets go of as much at the top, what's on screen stays.
                if atBottom, let top {
                    let from = shownPart(chat.visible)
                    if let i = from.firstIndex(where: { $0.id == top }), i < from.count - window { keep = (geo.offset, geo.height) }
                }
                follow = atBottom
            }
        }
        .onScrollGeometryChange(for: CGPoint.self) { g in
            // scrollTo(y:) counts from under the bar, the offset from the screen's top
            CGPoint(x: g.contentOffset.y + g.contentInsets.top, y: g.contentSize.height)
        } action: { _, p in
            geo.at(p.x, of: p.y)
        }
        .onScrollGeometryChange(for: CGFloat.self) { g in g.contentSize.height } action: { old, new in
            if let k = keep, new != k.height {
                keep = nil
                jump(to: k.offset + new - k.height)
                return
            }
            guard follow, chat.hold == nil, chat.loaded, new > old else { return }
            end.go()
        }
        .onChange(of: follow) { holdTop() }
        // A chat that didn't fill the screen has its room above now: its rows are where they were at the scroll's very top.
        .onChange(of: chat.pad.lead) { was, now in if now > was { jump(to: 0) } }
        .onChange(of: window) { holdTop() }
        .staysAbove(follow && chat.loaded && chat.hold == nil, $position, led: led ? end : nil)
        #if DEBUG
        .task(id: chat.loaded) {
            // -demoTasks "<text>|<text>": adds these, once a launch (UI tests; in the app only Claude adds them).
            guard chat.loaded, !Self.demoAdded, let list = UserDefaults.standard.string(forKey: "demoTasks") else { return }
            Self.demoAdded = true
            for t in list.split(separator: "|") {
                if let e = await chat.addTodo(String(t)) { print("demoTasks: \(e)") }
            }
        }
        .task(id: chat.loaded) {
            // -demoEarlier <n>: as many taps on "Show earlier", 2 s apart, how long each took in the log (tools/speed-app.py).
            guard chat.loaded, case let n = UserDefaults.standard.integer(forKey: "demoEarlier"), n > 0 else { return }
            for _ in 0..<n {
                try? await Task.sleep(for: .seconds(2))
                guard !Task.isCancelled else { return }
                let began = CACurrentMediaTime(), from = shownPart(chat.visible)
                quiet = true
                if firstShown(from) == 0 { await chat.loadEarlier(); showEarlier = true }
                keep = (geo.offset, geo.height)
                window += ChatView.page
                Marks.shown("earlier", from: began)
                try? await Task.sleep(for: .milliseconds(300))
                quiet = false
            }
        }
        .onChange(of: chat.loaded) {
            // -demoCopy: print what copying the last answer would put on the clipboard.
            guard UserDefaults.standard.bool(forKey: "demoCopy"),
                  let t = chat.boxes.last(where: { $0.item.kind == "text" })?.item.text else { return }
            let r = Clipboard.render(Prose.build(MD.parse(t).filter { if case .code = $0 { return false }; if case .table = $0 { return false }; if case .quote = $0 { return false }; return true }))
            print("PLAIN<<\(r.plain)>>\nHTML<<\(r.html)>>")
        }
        #endif
        .onChange(of: chat.boxes.last(where: { Self.cuts($0.item) })?.id) {
            // A new compact or session while the history was open folds it again.
            showEarlier = false
            window = ChatView.opening
        }
        .onChange(of: chat.loaded) {
            // After the snapshot is laid out, land on its end.
            Task { @MainActor in
                position.scrollTo(edge: .bottom)
                try? await Task.sleep(for: .milliseconds(80))
                position.scrollTo(edge: .bottom)
            }
        }
        .overlay(alignment: .topTrailing) { AloudPill() }
        .overlay(alignment: .bottomTrailing) {
            ZStack { // the animation is the arrow's alone: on the chat it took the rows along
            if !atBottom || more {
                Button {
                    Haptics.tap()
                    chat.hold = nil
                    follow = true
                    withAnimation(.snappy) { position.scrollTo(edge: .bottom) }
                } label: {
                    DownArrow(mark: fresh)
                }
                .buttonStyle(.plain)
                .accessibilityLabel(fresh ? tr("New messages below", "Новое внизу") : tr("To the end", "В конец"))
                .accessibilityIdentifier("chat.down")
                .padding(16)
                .transition(.scale.combined(with: .opacity))
            }
            }
            .animation(.snappy, value: [atBottom, more, fresh])
        }
        .safeAreaInset(edge: .bottom, spacing: 0) {
            Group {
                if let store = chat.store, noAgent {
                    NoAgentCard(engine: chat.meta.engine, resumes: chat.brokeOffSignedOut, tasksLine: tasksLine,
                                others: chat.continueOn(store),
                                connecting: $connecting, picking: $picking, agents: $agents)
                } else {
                    Composer(project: chat.meta.project, agent: chat.hears, chatID: chat.id, busy: chat.state.works, onSend: { text, images, files, secrets in
                        follow = true
                        withAnimation(.smooth(duration: 0.3)) { position.scrollTo(edge: .bottom) }
                        chat.send(text, images: images, files: files, secrets: secrets)
                    }, onStop: chat.interrupt, stopping: chat.stopping,
                    covered: tasks != nil,
                    tasksLine: tasksLine,
                    model: ComposerModel(pick: chat.pick, label: chat.comingModel.map { Models.label(($0.model, nil), list: store.models) } ?? Models.label((chat.meta.model, chat.meta.modelId), list: store.models),
                                         coming: chat.comingModel != nil) { chat.setModel($0) })
                }
            }
            .readable()
            #if targetEnvironment(macCatalyst)
            .padding(.bottom, 16) // no home indicator's margin below it on the Mac, as New
            .background(alignment: .bottom) { Theme.ground.frame(height: 16) } // the chat showed there, under the field
            #endif
        }
        // The composer follows the keyboard itself (see Composer.keyboard), not the system.
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .background(Theme.ground)
        .navigationBarTitleDisplayMode(.inline)
        #if targetEnvironment(macCatalyst)
        // The Mac's bar turns custom items into system ones (the pill lost its gauges and its
        // clicks), so the chat draws its own header there.
        .toolbar(.hidden, for: .navigationBar)
        // Above the scroll view, not over it: over it, the scroll view takes the clicks.
        .macHeader {
            // As the phone's bar (the user asked): the list button where Back is, the name's
            // capsule in the middle, the limit's ring on the right.
            ZStack {
                titleButton
                HStack {
                    if let sidebar = macSidebar, sidebar.wrappedValue == .detailOnly {
                        Button {
                            withAnimation { sidebar.wrappedValue = .all }
                        } label: {
                            Image(systemName: "sidebar.left")
                                .font(.ui(16, .medium))
                                .foregroundStyle(Theme.text)
                                .frame(width: 44, height: 44)
                                .circleGlass()
                        }
                        .buttonStyle(.plain)
                        .keyboardShortcut("s", modifiers: [.command, .control])
                        .accessibilityLabel(tr("Show the chat list", "Показать список чатов"))
                    }
                    Spacer()
                    menu
                }
            }
            .padding(.horizontal, 14)
            .frame(height: 64)
            .background(Theme.ground)
        }
        #else
        .toolbar {
            ToolbarItem(placement: .principal) { titleButton.padBarDrop() }
            // Its own glass circle: the bar's shared glass pads it into an oval (the user saw it).
            ToolbarItem(placement: .topBarTrailing) { menu.padBarDrop() }.ownGlass()
        }
        #endif
        .takesDrops(chat.id)
        .modifier(OverChat(chat: chat, tasks: $tasks))
        .modifier(ChatCalls(chat: chat, goTo: goTo) {
            follow = true
            withAnimation(.smooth(duration: 0.3)) { position.scrollTo(edge: .bottom) }
        })
        .alert(tr("Couldn't rename", "Не удалось переименовать"), isPresented: Binding(get: { renameError != nil }, set: { if !$0 { renameError = nil } })) {
            Button("OK", role: .cancel) {}
        } message: {
            Text(renameError ?? "")
        }
        .alert(tr("Couldn't start fresh", "Не удалось начать заново"), isPresented: Binding(get: { resetError != nil }, set: { if !$0 { resetError = nil } })) {
            Button("OK") {}
        } message: {
            Text(resetError ?? "")
        }
        .task { await store.loadCommands(project: chat.meta.project) }
        .connects($connecting, chat.store)
        .panel(isPresented: $picking) { PickSubscriptionSheet().environment(store) }
        .panel(isPresented: $agents, height: 720) { UsageSheet().environment(store) }
        // Signed in, here or in a terminal: what broke off for want of it goes on, as the card has said.
        .onChange(of: store.agents) {
            guard store.setsUpAgents, store.agents != nil, chat.brokeOffSignedOut, store.agent(chat.meta.engine).state == .ready else { return }
            chat.goOn()
        }
    }

    static func tokens(_ n: Int) -> String {
        n >= 1_000_000 ? String(format: n % 1_000_000 == 0 ? "%.0fM" : "%.1fM", Double(n) / 1e6)
            : n >= 1000 ? "\(n / 1000)k" : "\(n)"
    }

    static func percent(_ f: Double) -> String { "\(Int((f * 100).rounded()))%" }

    /// Tight between steps of one answer, airy between turns.
    static func spacing(before b: ItemBox, prev: ItemBox?) -> CGFloat {
        guard let prev else { return 0 }
        let k = b.item.kind, pk = prev.item.kind
        if k == "user" { return 26 }
        if k == "turn" { return 8 }
        if k == "tool" && pk == "tool" { return 6 }
        if pk == "user" { return 18 }
        return 14
    }
}

/// Tells where its row stands in the chat's column.
private struct Aim: View {
    let at: (CGFloat) -> Void
    var body: some View {
        Color.clear.onGeometryChange(for: CGFloat.self) { $0.frame(in: .named(ChatView.column)).minY } action: { at($0) }
    }
}

/// What opens over the chat: a task, a line of the inbox, tapped in the feed.
private struct OverChat: ViewModifier {
    let chat: ChatModel
    @Binding var tasks: TaskOver?

    func body(content: Content) -> some View {
        content
            .onChange(of: chat.tappedTask) { _, id in
                guard let id else { return }
                chat.tappedTask = nil
                hideKeyboard()
                tasks = TaskOver(chat: chat, task: id)
            }
            .onChange(of: chat.tappedEntry) { _, id in
                guard let id else { return }
                chat.tappedEntry = nil
                hideKeyboard()
                var o = TaskOver(chat: chat)
                o.entry = id
                tasks = o
            }
            .taskLinks(chat)
            .taskOver($tasks)
    }
}

/// What sends the chat to a place.
private struct ChatCalls: ViewModifier {
    let chat: ChatModel
    /// From the inbox, to where it was asked.
    let goTo: () -> Void
    let toEnd: () -> Void

    func body(content: Content) -> some View {
        content
            .onChange(of: Push.shared.goTo?.item, initial: true) { goTo() }
            .onChange(of: chat.loaded) { goTo() }
            // Your answer by a card's button is a message of yours: the chat goes to its end, as with one from the field.
            .onChange(of: chat.answeredHere.count) { was, now in
                if now > was, chat.boxes.last?.item.state == "sending" { toEnd() }
            }
            // So is a switch to another agent: what went over with it is said there, and nowhere else (SwitchSheet.swift).
            .onChange(of: chat.switchesTold) { toEnd() }
    }
}
