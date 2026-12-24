import PhotosUI
import UniformTypeIdentifiers
import SwiftUI

struct ChatView: View {
    @Environment(AppStore.self) private var store
    let chat: ChatModel
    @State private var atBottom = true
    /// Keep the end of the chat in view as it grows. Off once you scroll up to read; on again
    /// when you come back to the bottom, tap the arrow or send.
    @State private var follow = true
    @State private var position = ScrollPosition(edge: .bottom)
    /// The open session panel, and which part (the phone's name and ring open different ones;
    /// as a separate state the sheet read a stale part on the first tap, the user saw it).
    @State private var panel: SessionSheet.Part?
    @Environment(\.dismiss) private var dismiss
    #if targetEnvironment(macCatalyst)
    @Environment(\.macSidebar) private var macSidebar
    #endif
    @State private var resetError: String?
    @State private var actionError: ActionError?
    @State private var renameError: String?
    /// The tasks' screen or one's page, when it's open.
    @State private var tasks: TaskOver?
    #if DEBUG
    private static var demoAdded = false
    #endif
    /// How many of the latest items are laid out. The chat is one plain VStack (a lazy one
    /// can't land exactly on the end), so a long chat would redraw all of it on every frame.
    @State private var window = ChatView.page
    /// The history from before the last compact or new session, folded until asked for.
    @State private var showEarlier = false
    @State private var loadingEarlier = false
    /// No insert animation while the earlier part goes in.
    @State private var quiet = false
    /// The scroll offset and content height before the earlier part went in, to stay in place.
    @State private var keep: (offset: CGFloat, height: CGFloat)?
    /// The latest scroll geometry, read without redrawing on every scroll.
    @State private var geo = ScrollGeo()
    static let page = 120

    /// Claude knows nothing from before these but a summary: the chat folds what's above.
    static func cuts(_ it: Item) -> Bool { it.kind == "compact" || it.kind == "fresh" }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                NoScrollToTop().frame(width: 0, height: 0)
                let all = chat.visible
                // After a compact Claude works from its summary, after Start fresh from nothing:
                // the chat starts there, what came before is one row until it's asked for (the
                // user asked).
                let cut = showEarlier ? nil : all.lastIndex { Self.cuts($0.item) }
                let from = cut.map { Array(all[$0...]) } ?? all
                let first = max(0, from.count - window)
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
                        .padding(.top, Self.spacing(before: box, prev: i > 0 ? items[i - 1] : nil))
                        .transition(.asymmetric(insertion: .opacity.combined(with: .offset(y: 10)), removal: .opacity))
                }
                if chat.state.busy {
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
            .animation(.snappy(duration: 0.28), value: chat.state.busy)
            .animation(chat.loaded && !quiet ? .smooth(duration: 0.35) : nil, value: chat.boxes.count)
        }
        .simultaneousGesture(TapGesture().onEnded { hideKeyboard() })
        .scrollPosition($position)
        .defaultScrollAnchor(.bottom)
        .scrollDismissesKeyboard(.immediately)
        .onScrollGeometryChange(for: Bool.self) { g in
            g.visibleRect.maxY >= g.contentSize.height - 100
        } action: { _, near in
            atBottom = near
        }
        .onScrollPhaseChange { old, new in
            #if DEBUG
            Log.probe("scroll: \(old) → \(new), offset \(Int(geo.offset)) of \(Int(geo.height))")
            #endif
            // Only your own scrolling decides; the app's animated scrolls don't count.
            if new == .interacting { follow = false }
            if new == .idle && (old == .interacting || old == .decelerating) { follow = atBottom }
        }
        .onScrollGeometryChange(for: CGPoint.self) { g in
            // scrollTo(y:) counts from under the bar, the offset from the screen's top
            CGPoint(x: g.contentOffset.y + g.contentInsets.top, y: g.contentSize.height)
        } action: { _, p in
            geo.offset = p.x
            geo.height = p.y
        }
        .onScrollGeometryChange(for: CGFloat.self) { g in g.contentSize.height } action: { old, new in
            if let k = keep, new != k.height {
                keep = nil
                var t = Transaction()
                t.disablesAnimations = true
                withTransaction(t) { position.scrollTo(y: k.offset + new - k.height) }
                return
            }
            guard follow, chat.loaded, new > old else { return }
            // A spring picks up from the current motion, so line after line reads as one glide.
            withAnimation(.spring(response: 0.7, dampingFraction: 1)) { position.scrollTo(edge: .bottom) }
        }
        .staysAbove(follow && chat.loaded, $position)
        #if DEBUG
        .task(id: chat.loaded) {
            // -demoTasks "<text>|<text>": adds these, once a launch (UI tests; in the app only Claude adds them).
            guard chat.loaded, !Self.demoAdded, let list = UserDefaults.standard.string(forKey: "demoTasks") else { return }
            Self.demoAdded = true
            for t in list.split(separator: "|") {
                if let e = await chat.addTodo(String(t)) { print("demoTasks: \(e)") }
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
            window = ChatView.page
        }
        .onChange(of: chat.loaded) {
            // After the snapshot is laid out, land on its end.
            Task { @MainActor in
                position.scrollTo(edge: .bottom)
                try? await Task.sleep(for: .milliseconds(80))
                position.scrollTo(edge: .bottom)
            }
        }
        .overlay(alignment: .bottomTrailing) {
            if !atBottom {
                Button {
                    Haptics.tap()
                    follow = true
                    withAnimation(.snappy) { position.scrollTo(edge: .bottom) }
                } label: {
                    Image(systemName: "arrow.down")
                        .font(.ui(15, .semibold))
                        .foregroundStyle(Theme.text)
                        .frame(width: 38, height: 38)
                        .background(.ultraThinMaterial, in: Circle())
                        .overlay(Circle().strokeBorder(Theme.line))
                }
                .padding(16)
                .transition(.scale.combined(with: .opacity))
            }
        }
        .animation(.snappy, value: atBottom)
        .safeAreaInset(edge: .bottom, spacing: 0) {
            Composer(project: chat.meta.project, chatID: chat.id, busy: chat.state.busy, onSend: { text, images, files, secrets in
                follow = true
                withAnimation(.smooth(duration: 0.3)) { position.scrollTo(edge: .bottom) }
                chat.send(text, images: images, files: files, secrets: secrets)
            }, onStop: chat.interrupt,
            covered: tasks != nil,
            tasksLine: TasksLine(todos: chat.todos) { hideKeyboard(); tasks = TaskOver(chat: chat) },
            model: (chat.meta.model ?? "", Models.label((chat.meta.model, chat.meta.modelId), list: store.models), { chat.setModel($0) }))
            .readable()
            #if targetEnvironment(macCatalyst)
            .padding(.bottom, 16) // no home indicator's margin below it on the Mac, as New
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
            // capsule in the middle, the limit's ring or the balance on the right.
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
        .onChange(of: chat.tappedTask) { _, id in
            guard let id else { return }
            chat.tappedTask = nil
            hideKeyboard()
            tasks = TaskOver(chat: chat, task: id)
        }
        .taskLinks(chat)
        .taskOver($tasks)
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
    }

    private var openCode: Bool { ModelInfo.isOpenCode(chat.meta.model ?? "") }

    /// The name in a glass capsule with a second line, as Telegram's (the user asked): what the agent
    /// is doing, or the context's size in its level's color. A tap opens the session. The phone's
    /// bar and the Mac's header both (the user asked the Mac to look as the phone does).
    private var titleButton: some View {
        let state = chat.state
        return Button {
            Haptics.tap()
            panel = .session
        } label: {
            VStack(spacing: 1) {
                Text(chat.meta.name)
                    .font(.ui(15, .semibold))
                    .foregroundStyle(Theme.text)
                let bg = state.background?.count ?? 0
                HStack(spacing: 5) {
                    Text(state.status == "waiting" ? tr("Waiting for you", "Ждёт вас")
                         : state.status == "thinking" ? tr("Thinking…", "Думает…")
                         : state.busy ? tr("Working…", "Работает…")
                         : chat.meta.contextTokens.map { tr("\(($0 + 500) / 1000)k context", "\(($0 + 500) / 1000)k контекста") } ?? tr("New context", "Новый контекст"))
                        .foregroundStyle(state.status == "waiting" ? Theme.attention : state.busy ? Theme.accent
                                         : chat.meta.contextTokens.map { ContextLevel(tokens: $0).color } ?? Theme.muted)
                    // What runs in the background, beside the context (the user wanted to keep
                    // seeing it): the list row's timer, with the count.
                    if bg > 0 {
                        HStack(spacing: 2) {
                            Image(systemName: "timer")
                            Text("\(bg)")
                        }
                        .foregroundStyle(Theme.accent)
                        .accessibilityElement(children: .ignore)
                        .accessibilityLabel(tr("\(bg) in background", "\(bg) в фоне"))
                    }
                }
                    .font(.ui(11).monospacedDigit())
                    .contentTransition(.opacity)
                    .animation(.smooth, value: state.status)
                    .animation(.smooth, value: bg)
            }
            .lineLimit(1)
            .padding(.horizontal, 16)
            .padding(.vertical, 5)
            .titleGlass()
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("chat.title")
    }

    /// The 5-hour limit's ring (Claude's, Codex's, OpenCode Go's), or the OpenRouter balance; it opens the usage panel.
    private var menu: some View {
        Button {
            Haptics.tap()
            panel = .limits
        } label: {
            // The context is under the name now; the button is the 5-hour limit (the user asked),
            // or what is left on OpenRouter in OpenCode's chats.
            if openCode, !chat.meta.onGo {
                BalanceCoin(balance: store.balance).titleGlass()
            } else {
                TimelineView(.everyMinute) { t in // a window that resets meanwhile
                    if chat.meta.onGo {
                        LimitRing(fiveHour: store.goLimits?.goRing(at: t.date), whose: tr("OpenCode Go limit ", "Лимит OpenCode Go "))
                    } else if chat.meta.engine == .codex {
                        LimitRing(fiveHour: store.codexLimits?.windows.first?.current(at: t.date), whose: tr("Codex limit ", "Лимит Codex "))
                    } else {
                        LimitRing(fiveHour: store.limits?.current(at: t.date).fiveHour)
                    }
                }
                    .frame(width: 44, height: 44)
                    .circleGlass()
            }
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("chat.menu")
        .sessionSheet(self)
    }

    fileprivate func sessionPanel<V: View>(_ v: V) -> some View {
        v
        .alert(actionError?.title ?? "", isPresented: Binding(get: { actionError != nil }, set: { if !$0 { actionError = nil } })) {
            Button("OK") {}
        } message: {
            Text(actionError?.message ?? "")
        }
        .sheet(item: $panel) { part in
            SessionSheet(chat: chat, limits: store.limits, balance: store.balance, part: part) { action in
                panel = nil
                switch action {
                case .compact: chat.compact()
                case .reset: Task { resetError = await chat.reset() }
                case .rename(let name): Task { renameError = await chat.rename(to: name) }
                case .delete:
                    Task {
                        if let e = await store.delete(chat.id) { actionError = ActionError(title: tr("Couldn't delete", "Не удалось удалить"), message: e) } else { dismiss() }
                    }
                case .pin(let pinned):
                    Task {
                        if let e = await store.pin(chat.id, pinned) { actionError = ActionError(title: pinned ? tr("Couldn't pin", "Не удалось закрепить") : tr("Couldn't unpin", "Не удалось открепить"), message: e) }
                    }
                case .archive(let archived):
                    Task {
                        if let e = await store.archive(chat.id, archived) {
                            actionError = ActionError(title: archived ? tr("Couldn't archive", "Не удалось убрать в архив") : tr("Couldn't unarchive", "Не удалось вернуть из архива"), message: e)
                        } else if archived {
                            dismiss() // it's out of the list now: back there
                        }
                    }
                }
            }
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

struct ItemRow: View {
    let box: ItemBox
    let chat: ChatModel

    var body: some View {
        switch box.item.kind {
        case "user": UserBubble(item: box.item, chat: chat)
        case "text":
            // An answer ending with quick replies: its question set apart, the replies under it,
            // until the next message: then it's ordinary text.
            let split = QuickReplies.split(box.visibleText)
            let streaming = box.item.state == "streaming" || box.revealing
            if box.item.parent == nil, split.found, !chat.isLastWord(box) {
                prose(split.text, streaming: streaming)
            } else if box.item.parent == nil, split.found, let q = QuickReplies.question(split.text) {
                VStack(alignment: .leading, spacing: 14) {
                    if !q.rest.isEmpty { prose(q.rest, streaming: streaming) }
                    QuestionBlock(question: q.question, replies: chat.repliesLive(box) ? split.replies : []) { [chat] in
                        chat.send($0, images: [])
                    }
                }
            } else if box.item.parent == nil, chat.repliesLive(box), !split.replies.isEmpty {
                // Replies after an answer that doesn't end with its question: the buttons alone.
                VStack(alignment: .leading, spacing: 14) {
                    prose(split.text, streaming: streaming)
                    QuickReplies(replies: split.replies) { [chat] in chat.send($0, images: []) }
                }
            } else {
                prose(streaming ? QuickReplies.withoutBareBullet(box.visibleText) : box.visibleText, streaming: streaming)
            }
        case "thinking":
            ThinkingRow(run: chat.thinkingRun(box))
        case "tool": ToolCard(box: box, chat: chat)
            .environment(\.openMacFile) { [id = box.item.id, chat] src in MacFiles.open(chat: chat, item: id, src: src) }
        case "ask": AskCard(item: box.item, chat: chat)
        case "notice": NoticeRow(item: box.item)
        case "compact": CompactCard(item: box.item, agent: chat.meta.agent)
        case "fresh": FreshRow(item: box.item)
        case "task": ChatTaskCard(item: box.item, chat: chat)
        case "turn" where box.item.state == "quiet": EmptyView() // a turn that said nothing (backend onResult)
        case "turn": TurnFooter(item: box.item, copy: { [chat] in chat.answerMarkdown(endingAt: box) })
        default: EmptyView()
        }
    }

    private func prose(_ text: String, streaming: Bool) -> some View {
        MarkdownView(text: text, streaming: streaming, fade: box.fade)
            .environment(\.loadPicture) { [id = box.item.id, chat] src in try await chat.answerPicture(item: id, src: src) }
            .environment(\.openMacFile) { [id = box.item.id, chat] src in MacFiles.open(chat: chat, item: id, src: src) }
    }
}

struct UserBubble: View {
    let item: Item
    let chat: ChatModel
    /// The picture open full screen, if any; the zoom goes back to the one shown last.
    @State private var viewing = false
    @State private var page = 0
    @Namespace private var ns

    private var thumbs: [UIImage] {
        (item.images ?? []).compactMap { Data(base64Encoded: $0).flatMap(UIImage.init(data:)) }
    }

    var body: some View {
        HStack {
            Spacer(minLength: 48)
            VStack(alignment: .trailing, spacing: 6) {
                if let from = item.from, chat.task == nil { // in a task's own conversation it says nothing new
                    Label(ServerText.show(from), systemImage: "arrow.turn.down.right")
                        .font(.ui(12.5, .medium)).foregroundStyle(Theme.violet)
                        .accessibilityIdentifier("message.from")
                }
                let thumbs = thumbs
                if !thumbs.isEmpty {
                    HStack(spacing: 6) {
                        ForEach(thumbs.indices, id: \.self) { n in
                            Button {
                                Haptics.tap()
                                page = n
                                viewing = true
                            } label: {
                                Image(uiImage: thumbs[n]).resizable().scaledToFill()
                                    .frame(width: 88, height: 88)
                                    .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
                            }
                            .buttonStyle(.plain)
                            .matchedTransitionSource(id: n, in: ns) {
                                $0.clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
                            }
                        }
                    }
                    .fullScreenCover(isPresented: $viewing) {
                        ImageViewer(thumbs: thumbs, page: $page) { n in await chat.fullImage(item: item.id, n: n) }
                            .navigationTransition(.zoom(sourceID: page, in: ns))
                    }
                    #if DEBUG
                    .task {
                        // -demoViewer: open the first message's picture full screen.
                        guard UserDefaults.standard.bool(forKey: "demoViewer") else { return }
                        try? await Task.sleep(for: .seconds(1.5))
                        viewing = true
                    }
                    #endif
                }
                ForEach(item.files ?? [], id: \.self) { f in
                    HStack(spacing: 10) {
                        Image(systemName: "doc.fill").font(.ui(17)).foregroundStyle(Theme.violet)
                        VStack(alignment: .leading, spacing: 1) {
                            Text(f.name).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                                .lineLimit(1).truncationMode(.middle)
                            Text(f.sizeText).font(.ui(12)).foregroundStyle(Theme.muted)
                        }
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 10)
                    .background(Theme.userBubble, in: .rect(cornerRadius: 20, style: .continuous))
                }
                ForEach(item.secrets ?? [], id: \.self) { _ in
                    HStack(spacing: 10) {
                        Image(systemName: "key.fill").font(.ui(17)).foregroundStyle(Theme.accent)
                        VStack(alignment: .leading, spacing: 1) {
                            Text(tr("Secret", "Секрет")).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                            Text(tr("Hidden from \(chat.meta.agent)", "Скрыт от \(chat.meta.agent)")).font(.ui(12)).foregroundStyle(Theme.muted)
                        }
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 10)
                    .background(Theme.userBubble, in: .rect(cornerRadius: 20, style: .continuous))
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("message.secret")
                }
                if let t = item.text, !t.isEmpty {
                    SelectableText(text: item.from == nil ? t : ServerText.message(t), size: 16.5, spacing: 3)
                        .padding(.horizontal, 14)
                        .padding(.vertical, 10)
                        .background(Theme.userBubble, in: .rect(cornerRadius: 20, style: .continuous))
                }
                switch item.state {
                case "sending", "queued":
                    Text(item.state == "queued" ? tr("Queued, \(chat.meta.agent) will read it next", "В очереди, \(chat.meta.agent) прочтёт следующим") : tr("Sending…", "Отправляется…"))
                        .font(.ui(12)).foregroundStyle(Theme.faint)
                case "failed":
                    Label(item.error.map(ServerText.show) ?? tr("Not sent", "Не отправлено"), systemImage: "exclamationmark.circle")
                        .font(.ui(12)).foregroundStyle(Theme.red)
                default:
                    if let ts = item.ts {
                        Text(TimeStamp.clock(ts)).font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
                    }
                }
            }
        }
        .opacity(item.state == "sending" ? 0.75 : 1)
    }
}

/// What Claude thought, in its own words: they say where the work is, so the row shows their start and
/// a tap the rest. Without words only a long pause is worth a row, "Thought for 24s": "Thought for
/// 1.1s" between all the steps said nothing (the user, Dec 24).
struct ThinkingRow: View {
    /// Thinking blocks that came one after another, shown as one.
    let run: [ItemBox]
    @State private var open = false
    /// The words don't fit in the closed row.
    @State private var more = false

    private static let lines = 3
    /// A pause without words shorter than this has no row.
    private static let pause = 10_000

    static func duration(_ run: [ItemBox]) -> Int { run.reduce(0) { $0 + ($1.item.durationMs ?? 0) } }

    /// While it streams without words, the status line below already says "Thinking".
    static func shows(_ run: [ItemBox]) -> Bool {
        run.contains { !($0.item.text ?? "").isEmpty }
            || run.last?.item.state != "streaming" && duration(run) >= pause
    }

    private func joined(_ part: (ItemBox) -> String) -> String {
        run.map { part($0).trimmingCharacters(in: .whitespacesAndNewlines) }.filter { !$0.isEmpty }.joined(separator: "\n\n")
    }

    var body: some View {
        let streaming = run.last?.item.state == "streaming"
        // A quiet line, not an answer: the marks of code and bold only get in the way.
        let text = joined { streaming ? $0.visibleText : $0.item.text ?? "" }
            .replacingOccurrences(of: "`", with: "").replacingOccurrences(of: "**", with: "")
        if text.isEmpty {
            if !streaming {
                HStack(spacing: 8) {
                    icon
                    Text(tr("Thought for ", "Думал ") + formatDuration(Self.duration(run))).font(.ui(14, .medium))
                }
                .foregroundStyle(Theme.muted)
            }
        } else {
            Button {
                guard more || open else { return }
                Haptics.tap()
                withAnimation(.spring(response: 0.35, dampingFraction: 0.86)) { open.toggle() }
            } label: {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    icon
                    words(text)
                        .lineLimit(open ? nil : Self.lines)
                        .background {
                            // The same words unlimited, to know whether a tap has anything to open.
                            ViewThatFits(in: .vertical) {
                                words(text).hidden().onAppear { more = false }
                                Color.clear.onAppear { more = true }
                            }
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                    if more || open {
                        Image(systemName: "chevron.right").font(.ui(10, .semibold))
                            .rotationEffect(.degrees(open ? 90 : 0))
                    }
                }
                .foregroundStyle(Theme.muted)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("thinking")
        }
    }

    private var icon: some View { Image(systemName: "sparkle").font(.ui(12)) }

    private func words(_ text: String) -> some View {
        Text(text).font(.ui(14.5)).lineSpacing(3).multilineTextAlignment(.leading)
    }
}

struct NoticeRow: View {
    let item: Item

    var body: some View {
        if let chat = item.chat {
            // A task moved to another project's chat: a tap opens it.
            Button {
                Haptics.tap()
                Push.shared.opened = chat
            } label: {
                HStack(spacing: 8) {
                    Image(systemName: "arrow.turn.up.right").font(.ui(12))
                    Text(ServerText.show(item.text ?? "")).font(.ui(14, .medium)).lineLimit(1).truncationMode(.middle)
                    Image(systemName: "chevron.right").font(.ui(10, .semibold)).foregroundStyle(Theme.muted)
                }
                .foregroundStyle(Theme.violet)
                .padding(.horizontal, 14)
                .padding(.vertical, 9)
                .background(Theme.surface, in: .capsule)
                .contentShape(.capsule)
            }
            .buttonStyle(.plain)
            .frame(maxWidth: .infinity)
            .accessibilityIdentifier("notice.chat")
        } else {
            notice
        }
    }

    private var notice: some View {
        let error = item.state == "error"
        return HStack(alignment: .firstTextBaseline, spacing: 8) {
            Image(systemName: error ? "exclamationmark.triangle" : "info.circle").font(.ui(12))
            SelectableText(text: ServerText.show(item.text ?? ""), size: 13.5, color: error ? Theme.red : Theme.muted)
        }
        .foregroundStyle(error ? Theme.red : Theme.muted)
        .frame(maxWidth: .infinity, alignment: error ? .leading : .center)
    }
}

/// Where a new Claude session began (Start fresh, /clear): Claude remembers nothing above it.
struct FreshRow: View {
    let item: Item
    /// The task whose own session went on here, before tasks had conversations of their own.
    private var task: String? {
        item.text.flatMap { $0.hasPrefix("Back to the task: ") ? String($0.dropFirst(18)) : nil }
    }

    var body: some View {
        VStack(spacing: 4) {
            HStack(spacing: 10) {
                Rectangle().fill(Theme.violet.opacity(0.35)).frame(height: 1)
                HStack(spacing: 6) {
                    Image(systemName: task == nil ? "sparkles" : "arrow.uturn.backward").font(.ui(12)).foregroundStyle(Theme.violet)
                    Text(task == nil ? tr("New session", "Новая сессия") : tr("Back to a task", "Назад к задаче")).font(.ui(13.5, .semibold)).foregroundStyle(Theme.text)
                }
                .fixedSize()
                Rectangle().fill(Theme.violet.opacity(0.35)).frame(height: 1)
            }
            Text(task ?? tr("It starts fresh, it remembers nothing above", "Начинает заново и не помнит того, что выше")).lineLimit(2).multilineTextAlignment(.center)
                .font(.ui(12)).foregroundStyle(Theme.faint)
            // What the session above cost: the count starts over here (the user asked).
            if let turns = item.turns, turns > 0 {
                // Codex doesn't say what its answers would cost.
                Text(tr("The session above: ", "Сессия выше: ") + (item.costUsd.map { $0 > 0 ? SessionCost.money($0) + " · " : "" } ?? "") + SessionCost.answers(turns))
                    .font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
            }
        }
        .accessibilityIdentifier("chat.fresh")
    }
}

/// The OpenRouter balance in the panel: what's left, large, how long it lasts, and the spending of
/// the day, week and month side by side (the user asked: a bar suited it no better than the tank).
struct BalanceSummary: View {
    let balance: Balance

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            VStack(alignment: .leading, spacing: 4) {
                Text(tr("OpenRouter balance", "Баланс OpenRouter")).font(.ui(13, .medium)).foregroundStyle(Theme.muted)
                Text(BalanceCoin.dollars(balance.left))
                    .font(.ui(34, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
                    .contentTransition(.numericText())
                Text(balance.runwayDays == nil ? tr("Nothing spent lately", "Трат в последнее время нет") : tr("Lasts \(balance.runwayText) at this week's pace", "Хватит при темпе этой недели: \(balance.runwayText)"))
                    .font(.ui(13)).foregroundStyle(balance.runwayColor)
            }
            HStack(spacing: 0) {
                spent(tr("Today", "Сегодня"), balance.today)
                Rectangle().fill(Theme.line).frame(width: 1, height: 34)
                spent(tr("This week", "Эта неделя"), balance.week)
                Rectangle().fill(Theme.line).frame(width: 1, height: 34)
                spent(tr("This month", "Этот месяц"), balance.month)
            }
            .padding(.vertical, 12)
            .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
        }
        .accessibilityIdentifier("balance.summary")
    }

    private func spent(_ title: String, _ v: Double) -> some View {
        VStack(spacing: 3) {
            Text(BalanceCoin.dollars(v)).font(.ui(17, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
            Text(title).font(.ui(12)).foregroundStyle(Theme.muted)
        }
        .frame(maxWidth: .infinity)
    }
}

/// What the current session has cost, in the session panel: since the last Start fresh, through
/// compacts (the user asked). Claude's is at API prices (the subscription pays), OpenCode's real.
struct SessionCost: View {
    let meta: ChatMeta

    static func money(_ v: Double) -> String {
        v >= 0.01 || v == 0 ? String(format: "$%.2f", v) : String(format: "$%.4f", v)
    }

    static func answers(_ n: Int) -> String { tr(n == 1 ? "1 answer" : "\(n) answers", many(n, "ответ", "ответа", "ответов")) }

    var body: some View {
        let openCode = meta.engine == .openCode
        VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline) {
                Text(tr("This session", "Эта сессия")).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                Spacer()
                if meta.engine != .codex, !meta.onGo { // they name no price
                    Text((openCode ? "" : "≈ ") + Self.money(meta.sessionCost ?? 0))
                        .font(.ui(15, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
                }
            }
            Text(note(openCode: openCode)).font(.ui(12.5)).foregroundStyle(Theme.faint)
                .fixedSize(horizontal: false, vertical: true)
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("session.cost")
    }

    /// On the subscription; money goes only to the check of its commands, and to OpenRouter's models used before.
    private var go: String {
        let paid = meta.sessionCost ?? 0
        return tr("your OpenCode Go plan covers it", "входит в подписку OpenCode Go")
            + (paid >= 0.00005 ? tr(", and \(Self.money(paid)) was paid on OpenRouter", ", ещё \(Self.money(paid)) оплачено в OpenRouter") : "")
    }

    private func note(openCode: Bool) -> String {
        var parts = [Self.answers(meta.sessionTurns ?? 0)]
        if let s = meta.sessionSince {
            let d = Date(timeIntervalSince1970: s)
            let cal = Calendar.current
            let day = cal.isDateInToday(d) ? "" : (cal.isDateInYesterday(d) ? tr("yesterday", "вчера") : TimeStamp.day(d)) + ", "
            parts.append(tr("since ", "начало: ") + (Language.shared.russian ? day.lowercasedFirst : day) + TimeStamp.clock(d))
        }
        parts.append(meta.engine == .codex ? tr("your ChatGPT plan covers it", "входит в ваш план ChatGPT") : meta.onGo ? go : openCode ? tr("paid on OpenRouter", "оплачено в OpenRouter") : tr("at API prices, your plan covers it", "по ценам API, входит в вашу подписку"))
        return parts.joined(separator: " · ")
    }
}

/// What went wrong with an action from the session panel, for an alert.
struct ActionError: Equatable {
    var title: String
    var message: String
}

final class ScrollGeo {
    var offset: CGFloat = 0
    var height: CGFloat = 0
}

/// The conversation above the last compact, folded: one row that unfolds it.
struct EarlierRow: View {
    let count: Int
    var loading = false
    let open: () -> Void

    var body: some View {
        Button(action: open) {
            HStack(spacing: 8) {
                if loading {
                    ProgressView().controlSize(.mini).tint(Theme.muted)
                } else {
                    Image(systemName: "chevron.up").font(.ui(12, .semibold))
                }
                Text(tr("Earlier conversation · \(count) messages", "Разговор раньше · " + many(count, "сообщение", "сообщения", "сообщений")))
                    .font(.ui(14, .medium))
            }
            .foregroundStyle(Theme.muted)
            .padding(.horizontal, 16).padding(.vertical, 8)
            .background(Theme.surface, in: Capsule())
        }
        .buttonStyle(.plain)
        .frame(maxWidth: .infinity)
    }
}

/// Where Claude compacted the conversation: its summary, which is what it remembers of what
/// came before. A few lines of it, all on a tap.
struct CompactCard: View {
    let item: Item
    var agent = "Claude"
    @State private var open = false

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Image(systemName: "rectangle.compress.vertical").font(.ui(13)).foregroundStyle(Theme.violet)
                    Text(tr("What \(agent) remembers", "Что помнит \(agent)")).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                }
                if let t = item.text, let r = t.range(of: ": ") {
                    Text(tr("Compacted \(t[r.upperBound...])", "Сжат: " + t[r.upperBound...].replacingOccurrences(of: "tokens", with: "токенов"))).font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
                }
            }
            if let summary = item.summary, !summary.isEmpty {
                if open {
                    MarkdownView(text: summary)
                } else {
                    Text(Self.preview(summary))
                        .font(.ui(14)).foregroundStyle(Theme.muted)
                        .lineLimit(3)
                }
                Button {
                    withAnimation(.snappy) { open.toggle() }
                } label: {
                    Text(open ? tr("Hide", "Скрыть") : tr("Show the summary", "Показать пересказ"))
                        .font(.ui(13.5, .medium)).foregroundStyle(Theme.violet)
                }
                .buttonStyle(.plain)
            } else {
                Text(tr("\(agent) compacted the conversation; its summary isn't on the Mac.", "\(agent) сжал разговор; пересказа на Маке нет."))
                    .font(.ui(14)).foregroundStyle(Theme.muted)
            }
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.surface, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).stroke(Theme.violet.opacity(0.35), lineWidth: 1))
    }

    /// The summary as plain words: no list numbers or markup, for a few lines of preview.
    static func preview(_ s: String) -> String {
        s.split(separator: "\n").map {
            $0.trimmingCharacters(in: .whitespaces)
                .replacingOccurrences(of: "**", with: "").replacingOccurrences(of: "`", with: "")
                .replacing(/^(\d+\.|-)\s*/, with: "")
        }
        .filter { !$0.isEmpty }.joined(separator: " ")
    }
}

struct TurnFooter: View {
    let item: Item
    /// The answer's text as Markdown, read when the copy button is pressed.
    let copy: () -> String
    @State private var copied = false

    var body: some View {
        if let e = item.error, !e.isEmpty {
            VStack(alignment: .leading, spacing: 4) {
                Label(ServerText.show(e), systemImage: "exclamationmark.triangle").font(.ui(13)).foregroundStyle(Theme.red)
                if let until = item.until { // OpenCode Go's limit
                    TimelineView(.everyMinute) { t in
                        Text(Self.back(Date(timeIntervalSince1970: until), now: t.date))
                            .font(.ui(13)).foregroundStyle(Theme.muted)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                }
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("turn.error")
        } else if let ms = item.durationMs, ms > 0 {
            // When the answer finished, then how long it took and what it cost, and a button that
            // copies the whole answer (a selection can't span its code blocks and quotes).
            let parts = [item.ts.map(TimeStamp.clock), formatDuration(ms),
                         item.costUsd.flatMap { $0 >= 0.01 ? String(format: "$%.2f", $0) : $0 >= 0.00005 ? String(format: "$%.4f", $0) : nil }]
            HStack(spacing: 10) {
                Text(parts.compactMap { $0 }.joined(separator: " · "))
                    .font(.ui(12).monospacedDigit())
                    .foregroundStyle(Theme.faint)
                Button(action: copyAnswer) {
                    Image(systemName: copied ? "checkmark" : "doc.on.doc")
                        .font(.ui(12, .medium))
                        .foregroundStyle(copied ? Theme.accent : Theme.faint)
                        .contentTransition(.symbolEffect(.replace))
                        .frame(width: 32, height: 28)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(tr("Copy answer", "Скопировать ответ"))
                .padding(.vertical, -6)
            }
        }
    }

    /// When the limit is back, and what works until then.
    static func back(_ d: Date, now: Date) -> String {
        guard d > now else { return tr("It has reset: send the message again", "Лимит уже обновился: отправьте сообщение ещё раз") }
        let when = d.timeIntervalSince(now) < 86400 ? tr("Resets at ", "Обновится в ") + TimeStamp.clock(d) + SessionSheet.inTime(d)
            : tr("Resets ", "Обновится: ") + SessionSheet.day(d, now: now)
        return when + tr(". Until then a model from OpenRouter can go on here", ". До тех пор здесь может продолжить модель с OpenRouter")
    }

    private func copyAnswer() {
        let text = copy()
        guard !text.isEmpty else { return }
        // Markdown as it came: code keeps its fences, so it pastes whole into another chat.
        UIPasteboard.general.string = text
        Haptics.tap()
        withAnimation { copied = true }
        Task {
            try? await Task.sleep(for: .seconds(1.5))
            withAnimation { copied = false }
        }
    }
}

/// The light at the end of the conversation while Claude works.
struct WorkingLine: View {
    let state: ChatState

    var body: some View {
        HStack(spacing: 10) {
            Beacon(mode: state.status == "waiting" ? .waiting : .working, size: 8)
            Text(label)
                .font(.ui(14, .medium))
                .foregroundStyle(Theme.muted)
                .lineLimit(1)
                .contentTransition(.opacity)
                .animation(.easeInOut(duration: 0.2), value: label)
            Spacer()
            if let start = state.turnStart {
                TimelineView(.periodic(from: .now, by: 1)) { ctx in
                    Text(formatDuration(Int(ctx.date.timeIntervalSince(start) * 1000) / 1000 * 1000))
                        .font(.ui(12).monospacedDigit())
                        .foregroundStyle(Theme.faint)
                }
            }
        }
    }

    private var label: String {
        if let a = state.words { return a }
        switch state.status {
        case "starting": return tr("Starting Claude", "Запускаю Claude")
        case "thinking": return tr("Thinking", "Думает")
        case "writing": return tr("Writing", "Пишет")
        case "waiting": return tr("Waiting for you", "Ждёт вас")
        default: return tr("Working", "Работает")
        }
    }
}

// MARK: - Questions and permissions

struct AskCard: View {
    @Environment(AppStore.self) private var store
    let item: Item
    let chat: ChatModel
    @State private var picked: [String: Set<String>] = [:]
    @State private var other: [String: String] = [:]

    var body: some View {
        let pending = item.state == "pending"
        VStack(alignment: .leading, spacing: 14) {
            if item.tool == "AskUserQuestion" {
                ForEach(Array((item.input?["questions"]?.array ?? []).enumerated()), id: \.offset) { _, q in
                    question(q, pending: pending)
                }
                if pending && multi {
                    Button { submit() } label: {
                        Text(tr("Send answers", "Отправить ответы")).frame(maxWidth: .infinity)
                    }
                    .buttonStyle(AmberButton())
                    .disabled(!complete)
                }
            } else {
                permission(pending: pending)
            }
            if !pending { outcome.font(.ui(15, .medium)) }
        }
        .padding(14)
        .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous)
            .strokeBorder(pending ? Theme.attention.opacity(0.6) : Theme.line, lineWidth: pending ? 1.5 : 1))
        .animation(.snappy, value: item.state)
    }

    private var questions: [JSONValue] { item.input?["questions"]?.array ?? [] }
    private var multi: Bool { questions.count > 1 || questions.contains { $0["multiSelect"]?.bool == true } }
    private var complete: Bool {
        questions.allSatisfy { q in
            let k = q["question"]?.string ?? ""
            return !(picked[k] ?? []).isEmpty || !(other[k] ?? "").isEmpty
        }
    }

    @ViewBuilder
    private func question(_ q: JSONValue, pending: Bool) -> some View {
        let key = q["question"]?.string ?? ""
        let isMulti = q["multiSelect"]?.bool == true
        VStack(alignment: .leading, spacing: 10) {
            Text(key).font(.ui(17, .semibold)).foregroundStyle(Theme.text)
            if pending {
                ForEach(Array(q["options"]?.array.enumerated() ?? [].enumerated()), id: \.offset) { _, o in
                    let label = o["label"]?.string ?? ""
                    let on = picked[key]?.contains(label) == true
                    Button {
                        Haptics.tap()
                        if isMulti {
                            var s = picked[key] ?? []
                            if on { s.remove(label) } else { s.insert(label) }
                            picked[key] = s
                        } else {
                            picked[key] = [label]
                            other[key] = nil
                            if !multi { submit() }
                        }
                    } label: {
                        HStack(alignment: .top, spacing: 10) {
                            if isMulti {
                                Image(systemName: on ? "checkmark.square.fill" : "square")
                                    .foregroundStyle(on ? Theme.accent : Theme.faint)
                            }
                            VStack(alignment: .leading, spacing: 2) {
                                Text(label).font(.ui(16, .medium)).foregroundStyle(Theme.text)
                                if let d = o["description"]?.string, !d.isEmpty {
                                    Text(d).font(.ui(13.5)).foregroundStyle(Theme.muted)
                                }
                            }
                            Spacer(minLength: 0)
                        }
                        .padding(12)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(on ? Theme.accent.opacity(0.14) : Theme.raised, in: .rect(cornerRadius: 12, style: .continuous))
                        .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).strokeBorder(on ? Theme.accent.opacity(0.6) : .clear))
                    }
                    .buttonStyle(.plain)
                }
                HStack {
                    TextField(tr("Something else…", "Другое…"), text: Binding(get: { other[key] ?? "" }, set: { other[key] = $0; if !$0.isEmpty { picked[key] = nil } }))
                        .font(.ui(15))
                        .padding(10)
                        .background(Theme.raised, in: .rect(cornerRadius: 12, style: .continuous))
                        .onSubmit { if !multi { submit() } }
                    if !multi, !(other[key] ?? "").isEmpty {
                        Button { submit() } label: { Image(systemName: "arrow.up").font(.ui(14, .bold)) }
                            .buttonStyle(AmberCircle())
                    }
                }
            }
        }
    }

    private func submit() {
        var answers: [String: String] = [:]
        for q in questions {
            let k = q["question"]?.string ?? ""
            if let o = other[k], !o.isEmpty { answers[k] = o }
            else { answers[k] = (picked[k] ?? []).sorted().joined(separator: ", ") }
        }
        hideKeyboard()
        chat.answer(item, allow: true, answers: answers)
    }

    @ViewBuilder
    private func permission(pending: Bool) -> some View {
        let info = ToolInfo(Item(id: item.id, kind: "ask", tool: item.tool, input: item.input))
        // An OpenCode chat's question comes from our gate (gate.go), with its reason in text.
        // Codex's has its own reason.
        let engine = chat.meta.engine
        let who = engine == .openCode ? Models.label((chat.meta.model, chat.meta.modelId), list: store.models) : engine.agent
        VStack(alignment: .leading, spacing: 10) {
            Text(who + tr(" wants to: ", " просит разрешения: ") + info.title.lowercasedFirst)
                .font(.ui(16, .semibold)).foregroundStyle(Theme.text)
            if let d = info.detail ?? (engine == .claude ? item.text : nil), !d.isEmpty {
                OutputBox(text: d, color: Theme.codeText, limit: 10)
            }
            if engine != .claude, let why = item.text, !why.isEmpty {
                Label(ServerText.show(why), systemImage: "shield.lefthalf.filled")
                    .font(.ui(14)).foregroundStyle(Theme.muted)
            }
            if pending {
                HStack(spacing: 10) {
                    Button { chat.answer(item, allow: false) } label: { Text(tr("Don't allow", "Не разрешать")).frame(maxWidth: .infinity) }
                        .buttonStyle(QuietButton())
                    Button { chat.answer(item, allow: true) } label: { Text(tr("Allow", "Разрешить")).frame(maxWidth: .infinity) }
                        .buttonStyle(AmberButton())
                }
            }
        }
    }

    @ViewBuilder private var outcome: some View {
        switch item.state {
        case "answered": Label(item.answer ?? tr("Answered", "Есть ответ"), systemImage: "checkmark.circle.fill").foregroundStyle(Theme.green)
        case "allowed": Label(tr("Allowed", "Разрешено"), systemImage: "checkmark.circle.fill").foregroundStyle(Theme.green)
        case "denied": Label(tr("Not allowed", "Не разрешено"), systemImage: "hand.raised.fill").foregroundStyle(Theme.red)
        default: Label(tr("No longer needed", "Уже не нужно"), systemImage: "minus.circle").foregroundStyle(Theme.muted)
        }
    }
}

extension String {
    var lowercasedFirst: String { prefix(1).lowercased() + dropFirst() }
}

struct AmberButton: ButtonStyle {
    @Environment(\.isEnabled) private var enabled
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(.ui(16, .semibold))
            .foregroundStyle(Theme.ground)
            .padding(.vertical, 12)
            .background(Theme.aurora.opacity(enabled ? 1 : 0.35), in: .rect(cornerRadius: 12, style: .continuous))
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
            .animation(.snappy(duration: 0.15), value: configuration.isPressed)
    }
}

struct QuietButton: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(.ui(16, .semibold))
            .foregroundStyle(Theme.text)
            .padding(.vertical, 12)
            .background(Theme.raised, in: .rect(cornerRadius: 12, style: .continuous))
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
            .animation(.snappy(duration: 0.15), value: configuration.isPressed)
    }
}

struct AmberCircle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .foregroundStyle(Theme.ground)
            .frame(width: 34, height: 34)
            .background(Theme.aurora, in: Circle())
            .scaleEffect(configuration.isPressed ? 0.9 : 1)
            .animation(.snappy(duration: 0.15), value: configuration.isPressed)
    }
}

// MARK: - Composer

/// Text typed in a composer and not sent, per chat (a new chat's per project), so it's there
/// again when the chat opens (the user asked, Dec 11). Kept on the device, across launches.
enum Drafts {
    private static let key = "composerDrafts"

    static func text(_ id: String) -> String? {
        (UserDefaults.standard.dictionary(forKey: key) as? [String: String])?[id]
    }

    static func keep(_ text: String, for id: String) {
        var all = UserDefaults.standard.dictionary(forKey: key) as? [String: String] ?? [:]
        let t = text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ? nil : text
        guard all[id] != t else { return }
        all[id] = t
        UserDefaults.standard.set(all, forKey: key)
    }
}

extension View {
    /// The end of the conversation stays above the composer as it grows. The scroll holds its bottom by
    /// itself once there's something to scroll; a conversation that fitted the screen it leaves
    /// under the box.
    func staysAbove(_ follow: Bool, _ position: Binding<ScrollPosition>) -> some View {
        onScrollGeometryChange(for: CGPoint.self) { g in
            // The box's height, and how much of the end is under it (`visibleRect` reaches under it too).
            CGPoint(x: g.contentInsets.bottom, y: g.contentSize.height - g.visibleRect.maxY + g.contentInsets.bottom)
        } action: { old, new in
            guard follow, new.x > old.x, new.y > 2 else { return }
            // At once: the box is what's moving, frame by frame; from here the scroll holds on by itself.
            var t = Transaction()
            t.disablesAnimations = true
            withTransaction(t) { position.wrappedValue.scrollTo(edge: .bottom) }
        }
    }
}

struct Composer: View {
    @Environment(AppStore.self) private var store
    let project: String
    /// The open chat (none in a draft): dictation takes its words as a hint.
    var chatID: String? = nil
    let busy: Bool
    var autofocus = false
    let onSend: (String, [Attachment], [FileAttachment], [SecretAttachment]) -> Void
    var onStop: () -> Void = {}
    /// A sheet of the chat with a field of its own is up.
    var covered = false
    /// The chat's tasks, a capsule over the box.
    var tasksLine: TasksLine? = nil
    /// Where the unsent text is kept, when it isn't the chat's own (a task's page).
    var draftID: String? = nil
    var placeholderText: String? = nil
    /// The plus, for pictures and files: not where only text goes.
    var attachable = true

    @State private var text = ""
    /// Where the unsent text is kept (`Drafts`).
    private var draftKey: String { draftID ?? chatID ?? "new:" + project }
    /// For UI tests: a task's boxes apart from the chat's (".task", ".session").
    private var idSuffix: String { draftID.map { "." + $0.prefix { $0 != ":" } } ?? "" }
    @State private var dictation = Dictation()
    /// Where the dictated words go: the cursor when the microphone was tapped.
    @State private var splice = Splice("")
    /// Send pressed while dictating: send once the final text is in.
    @State private var sendAfterDictation = false
    /// The field had the focus when dictation began: it gets it back after, unless the words were sent.
    @State private var refocus = false
    @Environment(\.scenePhase) private var scenePhase
    @State private var images: [Attachment] = []
    @State private var files: [FileAttachment] = []
    @State private var secrets: [SecretAttachment] = []
    @State private var addingSecret = false
    @State private var importing = false
    @State private var fileError: String?
    /// A model of the other engine, picked in a chat: asked before switching.
    @State private var switchTo: ModelInfo?
    @State private var picks: [PhotosPickerItem] = []
    @FocusState private var focused: Bool
    /// `focused` for the Send button: goes off together with the keyboard, on its curve.
    @State private var focusShown = false
    @Namespace private var ns
    /// The model picker in the button row: current id, its label, and what to do on a change.
    var model: (id: String, label: String, set: (String) -> Void)? = nil

    /// The keyboard is up for this field. Changed in the same animation as `keyboard`, so the
    /// box's height and position move as one.
    @State private var typing = false
    /// What's in the field was dictated: the box stays open to read it, keyboard or not, until
    /// it's sent or the field is empty (the user asked).
    @State private var spoken = false
    /// Two rows, as high as the text.
    private var expanded: Bool { typing || spoken }
    /// How far the keyboard reaches above the home indicator. The composer lifts itself by
    /// this (its screen ignores the keyboard), so it and the chat above move on our curves:
    /// the keyboard's own ease-out going up, the same curve reversed coming down.
    @State private var keyboard: CGFloat = 0

    /// The photo picker hangs off the whole composer, not the plus button: the button moves
    /// between the two rows when the keyboard goes down, which happens as the picker opens,
    /// and a picker owned by it would be torn away mid-presentation.
    @State private var picking = false
    @State private var attaching = false
    @State private var shooting = false
    /// What the attach panel asked for, done once it has gone (one sheet at a time).
    @State private var afterAttach: AttachSheet.Action?
    private var room: Int { max(0, 4 - images.count) }

    /// A picture in the composer: a 64 pt square on the phone; on the Mac, which draws the app
    /// at 77%, 64 pt was too small to see what was picked (the user said), so it's 132 pt
    /// high and keeps its shape (a little cropped past 2:1).
    private func thumbSize(_ img: UIImage) -> CGSize {
        #if targetEnvironment(macCatalyst)
        let h: CGFloat = 132
        let aspect = img.size.height > 0 ? img.size.width / img.size.height : 1
        return CGSize(width: (h * min(max(aspect, 0.5), 2)).rounded(), height: h)
        #else
        return CGSize(width: 64, height: 64)
        #endif
    }

    /// Opens the attach panel (latest photos, camera, library, files). The panel and the
    /// pickers hang off the whole composer (see `picking`). On the Mac: the file picker right
    /// away (the user asked; pictures from it go in as pictures, see `addFiles`).
    private var plusButton: some View {
        Button {
            Haptics.tap()
            #if targetEnvironment(macCatalyst)
            importing = true
            #else
            attaching = true
            #endif
        } label: {
            Image(systemName: "plus")
                .font(.ui(small ? 17 : 20, .semibold))
                .foregroundStyle(Theme.muted)
                .frame(width: side, height: side)
                .background(Theme.raised, in: Circle())
        }
        .accessibilityIdentifier("composer.plus")
        #if targetEnvironment(macCatalyst)
        // The plus opens the file picker right away here: a secret is on its right click.
        .contextMenu {
            Button(tr("Files…", "Файлы…"), systemImage: "doc") { importing = true }
            Button(tr("Secret…", "Секрет…"), systemImage: "key") { addingSecret = true }
        }
        #endif
    }

    private func secretChip(_ s: SecretAttachment) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Image(systemName: "key.fill").font(.ui(13)).foregroundStyle(Theme.accent).frame(height: 18) // a tall symbol
            Spacer(minLength: 0)
            Text(tr("Secret", "Секрет")).font(.ui(12.5, .medium)).foregroundStyle(Theme.text)
            // Enough to notice that the wrong thing was pasted.
            Text(tr(s.value.count == 1 ? "1 character" : "\(s.value.count) characters", many(s.value.count, "символ", "символа", "символов"))).font(.ui(11)).foregroundStyle(Theme.muted)
        }
        .padding(8)
        .frame(width: 120, height: 64, alignment: .topLeading)
        .background(Theme.raised, in: RoundedRectangle(cornerRadius: 18, style: .continuous))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("composer.secret")
    }

    private func fileChip(_ f: FileAttachment) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Image(systemName: "doc.fill").font(.ui(16)).foregroundStyle(Theme.violet)
            Spacer(minLength: 0)
            Text(f.name).font(.ui(12.5, .medium)).foregroundStyle(Theme.text)
                .lineLimit(2).truncationMode(.middle)
            Text(f.ref.sizeText).font(.ui(11)).foregroundStyle(Theme.muted)
        }
        .padding(8)
        .frame(width: 120, height: 64, alignment: .topLeading)
        .background(Theme.raised, in: RoundedRectangle(cornerRadius: 18, style: .continuous))
    }

    /// A model's line under its name: OpenCode's prices only, "$0.02 in · $0.20 out" per
    /// million; for Claude only what Default is ("Opus 5.5"), the rest go by name (the user
    /// found the descriptions too long).
    static func note(_ x: ModelInfo) -> String? {
        if x.openCode {
            guard let d = x.description else { return nil }
            let prices = d.matches(of: /\$[0-9.]+/).map { String(d[$0.range]) }
            return prices.count == 2 ? tr("\(prices[0]) in · \(prices[1]) out", "\(prices[0]) вход · \(prices[1]) выход") : d
        }
        guard x.value == "default", let d = x.description else { return nil }
        return d.components(separatedBy: " · ").first
    }

    private func modelPill(_ m: (id: String, label: String, set: (String) -> Void)) -> some View {
        // The Mac's list; older Claude models are left out. The default is
        // no model ("" for the Mac).
        let list = store.models.isEmpty ? Models.fallback : store.models
        let chosen = m.id.isEmpty ? "default" : m.id
        func item(_ x: ModelInfo) -> some View {
            // A toggle: the menu puts its check in its own column (an image pushed the text over).
            Toggle(isOn: Binding(get: { x.value == chosen }, set: { _ in m.set(x.value == "default" ? "" : x.value) })) {
                Text(x.value == "default" ? tr("Default", "По умолчанию") : x.displayName) // "(recommended)" wrapped
                if let d = Self.note(x) { Text(d) }
            }
        }
        // Each engine has models of its own: Claude Code Claude's, Codex OpenAI's, OpenCode
        // those of its Go subscription and of OpenRouter. A new chat offers them all; a chat its own engine's, and the others' in
        // submenus: picking one is confirmed, since it starts a session there that gets the
        // conversation so far (backend/handoff.go).
        // Claude's current models only, without "More models" (the user asked, Dec 11).
        let models = { (e: Engine) in list.filter { $0.on == e && $0.overflow != true } }
        let now = Engine(chosen)
        // OpenCode's are in two parts, by who pays: the Go subscription, and the OpenRouter balance.
        @ViewBuilder func byPayer<V: View>(_ e: Engine, @ViewBuilder _ row: @escaping (ModelInfo) -> V) -> some View {
            let all = models(e), go = all.filter { ModelInfo.isGo($0.value) }
            if go.isEmpty {
                ForEach(all) { row($0) }
            } else {
                Section(tr("Go subscription", "Подписка Go")) { ForEach(go) { row($0) } }
                Section(tr("OpenRouter, from the balance", "OpenRouter, с баланса")) { ForEach(all.filter { !go.contains($0) }) { row($0) } }
            }
        }
        let offered = Engine.allCases.filter { !models($0).isEmpty }
        return Menu {
            if chatID == nil {
                // A new chat: first the engine, then its model (the user asked for two items).
                ForEach(offered) { e in
                    Menu(e.name) { byPayer(e) { item($0) } }
                }
            } else {
                byPayer(now) { item($0) }
                ForEach(offered.filter { $0 != now }) { e in
                    Menu(busy ? e.name + tr(" · once it stops", " · когда остановится") : e.name) {
                        byPayer(e) { x in Button { switchTo = x } label: {
                            Text(x.value == "default" ? tr("Default", "По умолчанию") : x.displayName)
                            if x.openCode, let d = Self.note(x) { Text(d) }
                        } }
                    }
                    .disabled(busy)
                }
            }
        } label: {
            Text(m.label)
                .font(.ui(15, .medium))
                .foregroundStyle(Theme.text.opacity(0.9))
                .padding(.horizontal, 14)
                .frame(height: 36)
                .background(Theme.raised, in: Capsule())
        }
        .menuOrder(.fixed) // as Claude Code lists them; opening upward, iOS would turn them around
    }

    var body: some View {
        VStack(spacing: 8) {
            if !suggestions.isEmpty {
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        ForEach(suggestions) { c in
                            Button {
                                Haptics.tap()
                                text = "/" + c.name + " "
                            } label: {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text("/" + c.name).font(.code(15, .semibold)).foregroundStyle(Theme.accent)
                                    if let d = c.description, !d.isEmpty {
                                        Text(d).font(.ui(13)).foregroundStyle(Theme.muted).lineLimit(1)
                                    }
                                }
                                .padding(.horizontal, 14).padding(.vertical, 8)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                        }
                    }
                }
                .frame(maxHeight: 220)
                .background(Theme.surface, in: .rect(cornerRadius: 16, style: .continuous))
                .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).strokeBorder(Theme.line))
                .transition(.move(edge: .bottom).combined(with: .opacity))
            }
            VStack(spacing: 0) {
            tasksLine
            // One text field in a fixed place, so focus survives the switch: with the keyboard
            // up the buttons move to a row of their own under the text.
            VStack(alignment: .leading, spacing: 0) {
                // Attached pictures and files sit in the box, above the text.
                if !images.isEmpty || !files.isEmpty || !secrets.isEmpty {
                    ScrollView(.horizontal, showsIndicators: false) {
                        HStack(spacing: 6) {
                            ForEach(secrets) { s in
                                secretChip(s)
                                    .overlay(alignment: .topTrailing) {
                                        Button { withAnimation(.snappy) { secrets.removeAll { $0.id == s.id } } } label: {
                                            Image(systemName: "xmark.circle.fill")
                                                .font(.ui(17))
                                                .symbolRenderingMode(.palette)
                                                .foregroundStyle(.white, .black.opacity(0.6))
                                                .padding(4)
                                        }
                                    }
                                    .transition(.scale(scale: 0.8).combined(with: .opacity))
                            }
                            ForEach(files) { f in
                                fileChip(f)
                                    .overlay(alignment: .topTrailing) {
                                        Button { withAnimation(.snappy) { files.removeAll { $0.id == f.id } } } label: {
                                            Image(systemName: "xmark.circle.fill")
                                                .font(.ui(17))
                                                .symbolRenderingMode(.palette)
                                                .foregroundStyle(.white, .black.opacity(0.6))
                                                .padding(4)
                                        }
                                    }
                                    .transition(.scale(scale: 0.8).combined(with: .opacity))
                            }
                            ForEach(images) { a in
                                Image(uiImage: a.preview).resizable().scaledToFill()
                                    .frame(width: thumbSize(a.preview).width, height: thumbSize(a.preview).height)
                                    // Concentric with the box: its radius less the 6 pt margin.
                                    .clipShape(RoundedRectangle(cornerRadius: 18, style: .continuous))
                                    .accessibilityIdentifier("composer.image")
                                    .overlay(alignment: .topTrailing) {
                                        Button { withAnimation(.snappy) { images.removeAll { $0.id == a.id } } } label: {
                                            Image(systemName: "xmark.circle.fill")
                                                .font(.ui(17))
                                                .symbolRenderingMode(.palette)
                                                .foregroundStyle(.white, .black.opacity(0.6))
                                                .padding(4)
                                        }
                                    }
                                    .transition(.scale(scale: 0.8).combined(with: .opacity))
                            }
                        }
                    }
                    .scrollClipDisabled()
                    .padding(.bottom, 6)
                    .transition(.opacity)
                }
                // Dictating, the box shows the words being heard instead of the field.
                if dictation.active {
                    DictationText(dictation: dictation, splice: splice)
                        .padding(.horizontal, 10).padding(.top, 6)
                        // One text goes before the other comes: together they were a tangle.
                        .transition(.asymmetric(insertion: .opacity.animation(.easeOut(duration: 0.2).delay(0.1)),
                                                removal: .opacity.animation(.easeOut(duration: 0.1))))
                }
                HStack(alignment: .bottom, spacing: 8) {
                    if !rows && attachable {
                        plusButton.matchedGeometryEffect(id: "plus", in: ns)
                    }
                    TextField(placeholder, text: $text, axis: .vertical)
                        .font(.ui(17))
                        .foregroundStyle(Theme.text)
                        .lineLimit(expanded ? 1...10 : 1...3)
                        .focused($focused)
                        #if targetEnvironment(macCatalyst)
                        // Return sends, Shift- or Option-Return starts a new line. The text view
                        // takes Return before any key command or onKeyPress, so the new line is
                        // caught once it's in: one "\n" more, typed without those keys (MacKeys).
                        .onChange(of: text) { old, new in
                            guard new.count == old.count + 1, !MacKeys.newlineHeld else { return }
                            let i = zip(old, new).prefix { $0 == $1 }.count
                            let at = new.index(new.startIndex, offsetBy: i)
                            guard new[at] == "\n" else { return }
                            var t = new
                            t.remove(at: at)
                            text = t
                            send()
                        }
                        #endif
                        // Collapsed, one line is exactly as tall as the buttons beside it, so
                        // the box's margin is the same above, below and around them.
                        .padding(.vertical, expanded ? 8 : max(2, (side - Fonts.ui(17).lineHeight) / 2))
                        .padding(.leading, expanded ? 8 : 0)
                        .tint(Theme.accent)
                        .disabled(dictation.active) // what's dictated goes into its text (`splice`)
                        // Folded, not removed: it's the same field after.
                        .opacity(dictation.active ? 0 : 1)
                        .animation(dictation.active ? .easeOut(duration: 0.1) : .easeOut(duration: 0.2).delay(0.12), value: dictation.active)
                        .frame(height: dictation.active ? 0 : nil, alignment: .top)
                        .clipped()
                        .accessibilityHidden(dictation.active)
                        .accessibilityIdentifier("composer.field" + idSuffix)
                    if !rows {
                        micButton.matchedGeometryEffect(id: "mic", in: ns)
                        if showSend { sendButton.matchedGeometryEffect(id: "send", in: ns) }
                    }
                }
                // Always in the box, folded to nothing when collapsed: a view that is removed
                // fades where it was, while one that stays moves with the box.
                HStack(spacing: 8) {
                    if dictation.active {
                        discardButton
                        DictationStatus(dictation: dictation).padding(.leading, 4)
                    } else if expanded && attachable {
                        plusButton.matchedGeometryEffect(id: "plus", in: ns)
                    }
                    if let model, !dictation.active {
                        modelPill(model)
                            .opacity(expanded ? 1 : 0)
                            .scaleEffect(expanded ? 1 : 0.9, anchor: .leading)
                            .allowsHitTesting(expanded)
                    }
                    Spacer(minLength: 0)
                    if rows {
                        micButton.matchedGeometryEffect(id: "mic", in: ns)
                        sendButton.matchedGeometryEffect(id: "send", in: ns)
                    }
                }
                .frame(height: rows ? nil : 0, alignment: .top)
                .padding(.top, rows ? 8 : 0)
            }
            .padding(6)
            .background(Theme.surface, in: .rect(cornerRadius: small ? 26 : 28, style: .continuous))
            .clipShape(.rect(cornerRadius: small ? 26 : 28, style: .continuous))
            .overlay { outline }
            .shadow(color: dictation.active ? Theme.violet.opacity(0.18) : .clear, radius: 18, y: 4)
            }
        }
        .padding(.horizontal, 12)
        .padding(.top, 8)
        .padding(.bottom, 8)
        .padding(.bottom, keyboard)
        .background(
            LinearGradient(colors: [Theme.ground.opacity(0), Theme.ground, Theme.ground], startPoint: .top, endPoint: .bottom)
                .ignoresSafeArea()
        )
        .animation(.snappy(duration: 0.25), value: suggestions.map(\.name))
        .animation(.snappy(duration: 0.25), value: canSend)
        // Not on `showSend`: it changes with the keyboard too, and an animation on it took the whole
        // composer off the keyboard's curve (it fell at once, the Tasks line above it hung behind).
        .animation(.snappy(duration: 0.25), value: busy)
        .animation(.smooth(duration: 0.35), value: dictation.active)
        .sheet(isPresented: $attaching, onDismiss: {
            switch afterAttach {
            case .library: picking = true
            case .files: importing = true
            case .camera: shooting = true
            case .secret: addingSecret = true
            case .add, nil: break
            }
            afterAttach = nil
        }) {
            AttachSheet(room: room) { a in
                if case .add(let imgs) = a {
                    let added = imgs.compactMap { Attachment(image: $0) }
                    withAnimation(.snappy) { images += added.prefix(room) }
                } else {
                    afterAttach = a
                }
                attaching = false
            }
        }
        .sheet(isPresented: $addingSecret) {
            SecretSheet { v in
                addingSecret = false
                withAnimation(.snappy) { secrets.append(SecretAttachment(value: v)) }
            }
        }
        .fullScreenCover(isPresented: $shooting) {
            CameraPicker { img in
                shooting = false
                if let img, let a = Attachment(image: img), room > 0 { withAnimation(.snappy) { images.append(a) } }
            }
            .ignoresSafeArea()
        }
        .photosPicker(isPresented: $picking, selection: $picks, maxSelectionCount: max(1, room), matching: .images)
        .fileImporter(isPresented: $importing, allowedContentTypes: [.item], allowsMultipleSelection: true) { result in
            guard case .success(let urls) = result else { return }
            addFiles(urls)
        }
        .alert(tr("Can't attach", "Нельзя прикрепить"), isPresented: Binding(get: { fileError != nil }, set: { if !$0 { fileError = nil } })) {
            Button("OK", role: .cancel) {}
        } message: { Text(fileError ?? "") }
        .confirmationDialog(switchTitle,
                            isPresented: Binding(get: { switchTo != nil }, set: { if !$0 { switchTo = nil } }),
                            titleVisibility: .visible) {
            Button(tr("Switch", "Переключить")) {
                if let x = switchTo { model?.set(x.value == "default" ? "" : x.value) }
                switchTo = nil
            }
            Button(tr("Cancel", "Отмена"), role: .cancel) { switchTo = nil }
        } message: {
            Text(switchTo?.on == .codex
                 ? tr("Codex starts its own session, in the same folder. This conversation goes to it with your next message; it uses your ChatGPT plan.", "Codex начнёт свою сессию в той же папке. Этот разговор перейдёт к нему со следующим сообщением; расходуются лимиты вашего плана ChatGPT.")
                 : ModelInfo.isGo(switchTo?.value ?? "")
                 ? tr("OpenCode starts its own session, in the same folder. This conversation goes to it with your next message; it uses your OpenCode Go plan.", "OpenCode начнёт свою сессию в той же папке. Этот разговор перейдёт к нему со следующим сообщением; расходуются лимиты подписки OpenCode Go.")
                 : switchTo?.openCode == true
                 ? tr("OpenCode starts its own session, in the same folder. This conversation goes to it with your next message; it's paid from your OpenRouter balance.", "OpenCode начнёт свою сессию в той же папке. Этот разговор перейдёт к нему со следующим сообщением; оплачивается с баланса OpenRouter.")
                 : tr("Claude starts its own session, in the same folder. This conversation goes to it with your next message.", "Claude начнёт свою сессию в той же папке. Этот разговор перейдёт к нему со следующим сообщением."))
        }
        .onChange(of: picks) { load() }
        .onChange(of: dictation.phase) {
            if dictation.phase == .idle, sendAfterDictation {
                sendAfterDictation = false
                if dictation.error == nil { send() } // cut short by an error: look at it first
            }
            if dictation.phase == .idle, refocus {
                refocus = false
                if !covered { focused = true }
            }
        }
        .onChange(of: scenePhase) { if scenePhase == .background { dictation.finish() } }
        // What's heard is kept with the unsent text, in case the app goes before Stop.
        .onChange(of: dictation.heard) { if dictation.active { Drafts.keep(with(dictation.heard), for: draftKey) } }
        .onDisappear {
            guard dictation.active else { return }
            refocus = false
            text = with(dictation.heard)
            dictation.cancel()
            Drafts.keep(text, for: draftKey)
        }
        .alert(tr("Dictation", "Диктовка"), isPresented: Binding(get: { dictation.error != nil }, set: { if !$0 { dictation.error = nil } })) {
            Button("OK", role: .cancel) { sendAfterDictation = false }
        } message: { Text(dictation.error ?? "") }
        .onAppear {
            if text.isEmpty, let d = Drafts.text(draftKey) { text = d } // what was typed before leaving
            if autofocus { focused = true }
        }
        .onChange(of: Push.shared.mention?.key, initial: true) { mention() }
        .onChange(of: text) {
            Drafts.keep(text, for: draftKey)
            if text.isEmpty { spoken = false }
        }
        .onReceive(NotificationCenter.default.publisher(for: PasteImages.note)) { n in
            // Pictures pasted into this composer's field (the focused one: a draft and a chat
            // can both be alive in the stack).
            guard focused, let imgs = n.userInfo?["images"] as? [UIImage] else { return }
            guard room > 0 else { fileError = tr("Up to 4 pictures in a message.", "В сообщении до 4 картинок."); return }
            let added = imgs.prefix(room).compactMap { Attachment(image: $0) }
            Haptics.tap()
            withAnimation(.snappy) { images += added }
            if imgs.count > added.count { fileError = Self.someAdded(added.count, imgs.count) }
        }
        #if DEBUG
        .task {
            // -demoDictate <seconds>: tap the mic after 3 s, stop after that many seconds.
            let secs = UserDefaults.standard.double(forKey: "demoDictate")
            guard secs > 0 else { return }
            try? await Task.sleep(for: .seconds(3))
            if dictation.phase == .idle { dictate() }
            try? await Task.sleep(for: .seconds(secs))
            dictation.finish()
        }
        .task {
            // -demoKeyboard: open the keyboard, then close it, to check the motion on video.
            guard UserDefaults.standard.bool(forKey: "demoKeyboard") else { return }
            try? await Task.sleep(for: .seconds(2.5)); focused = true
            try? await Task.sleep(for: .seconds(2.5)); hideKeyboard()
        }
        .task {
            // -demoPicker: open the keyboard, tap the plus, then close the panel, for video.
            guard UserDefaults.standard.bool(forKey: "demoPicker") else { return }
            try? await Task.sleep(for: .seconds(2)); focused = true
            try? await Task.sleep(for: .seconds(2)); attaching = true
            try? await Task.sleep(for: .seconds(3)); attaching = false
        }
        .task {
            // -demoAttach: two generated pictures in the composer, to check the layout.
            guard UserDefaults.standard.bool(forKey: "demoAttach") else { return }
            try? await Task.sleep(for: .seconds(1))
            let colors: [(UIColor, UIColor)] = [(.systemPink, .systemPurple), (.systemTeal, .systemBlue)]
            images = colors.compactMap { c in
                let img = UIGraphicsImageRenderer(size: CGSize(width: 400, height: 300)).image { ctx in
                    c.0.setFill(); ctx.fill(CGRect(x: 0, y: 0, width: 400, height: 300))
                    c.1.setFill(); ctx.cgContext.fillEllipse(in: CGRect(x: 120, y: 60, width: 180, height: 180))
                }
                return Attachment(image: img)
            }
            // -demoSend: and send them, with no text.
            // -demoFile: and a text file.
            if UserDefaults.standard.bool(forKey: "demoFile") {
                let note = "Notes from the simulator.\nThe secret word is: harbour-7\n"
                files = [FileAttachment(name: "simulator notes.txt", data: Data(note.utf8))]
            }
            if UserDefaults.standard.bool(forKey: "demoSend") {
                try? await Task.sleep(for: .seconds(1.5))
                onSend(UserDefaults.standard.string(forKey: "demoText") ?? "", images, files, secrets)
                images = []
                files = []
            }
        }
        #endif
        .onReceive(NotificationCenter.default.publisher(for: UIResponder.keyboardWillChangeFrameNotification)) { n in
            guard let end = n.userInfo?[UIResponder.keyboardFrameEndUserInfoKey] as? CGRect else { return }
            let window = UIApplication.shared.connectedScenes.compactMap { ($0 as? UIWindowScene)?.keyWindow }.first
            let screen = window?.bounds.height ?? end.maxY
            // The secret sheet's keyboard, or the task editor's, isn't ours to rise with.
            let h = addingSecret || covered ? 0 : max(0, screen - end.minY - (window?.safeAreaInsets.bottom ?? 0))
            // Next turn of the run loop: inside the keyboard's animation block UIKit would take
            // the change over and move it on the keyboard's curve instead of ours.
            DispatchQueue.main.async {
                #if DEBUG
                Log.probe("composer keyboard \(Int(keyboard)) → \(Int(h)) (frame \(Int(end.minY))..\(Int(end.maxY)), screen \(Int(screen)))")
                #endif
                guard abs(h - keyboard) > 0.5 else { return }
                withAnimation(h > keyboard ? .keyboardOpen : .keyboardClose) {
                    keyboard = h
                    typing = h > 0 && focused
                    focusShown = focused
                }
            }
        }
        .onChange(of: focused) { _, f in
            #if DEBUG
            Log.probe("composer focused \(f)")
            #endif
            // Focus moving while the keyboard stays up (the keyboard's own changes are above).
            DispatchQueue.main.async {
                if f || keyboard == 0 { withAnimation(.snappy(duration: 0.25)) { focusShown = f } }
                guard keyboard > 0, typing != f else { return }
                withAnimation(.keyboardOpen) { typing = f }
            }
        }
    }

    /// The round buttons: larger while the keyboard is down (the user asked).
    private var side: CGFloat { small ? 36 : 44 }
    private var small: Bool { typing && !dictation.active }

    /// The buttons in a row of their own: typing, or dictating.
    private var rows: Bool { expanded || dictation.active }

    /// In the plus's place while dictating: drops what was said.
    private var discardButton: some View {
        Button {
            Haptics.tap()
            dropDictation()
        } label: {
            Image(systemName: "xmark")
                .font(.ui(17, .semibold))
                .foregroundStyle(Theme.muted)
                .frame(width: side, height: side)
                .background(Theme.raised, in: Circle())
        }
        .buttonStyle(.plain)
        .transition(.opacity)
        .accessibilityIdentifier("dictation.discard")
        .accessibilityLabel(tr("Discard dictation", "Отменить диктовку"))
    }

    /// Resting with nothing to send, the composer has the mic alone at its right edge, easier to
    /// hit (the user asked); Send (or Stop, while Claude works) comes in and moves it left.
    private var showSend: Bool { expanded || focusShown || busy || canSend || dictation.active }

    /// At rest the mic is the main button and has its colors (the user asked); with something to
    /// send, Send has them.
    private var micBright: Bool { !expanded && !canSend }

    private var canSend: Bool { dictation.phase == .recording || !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || !images.isEmpty || !files.isEmpty || !secrets.isEmpty }

    private func addFiles(_ urls: [URL]) {
        var added: [FileAttachment] = []
        var pictures: [Attachment] = []
        var tooBig: [String] = []
        for url in urls {
            let scoped = url.startAccessingSecurityScopedResource()
            defer { if scoped { url.stopAccessingSecurityScopedResource() } }
            #if targetEnvironment(macCatalyst)
            // The Mac has no photo panel: pictures picked as files are sent as pictures.
            if (UTType(filenameExtension: url.pathExtension)?.conforms(to: .image) ?? false),
               images.count + pictures.count < 4,
               let img = UIImage(contentsOfFile: url.path), let a = Attachment(image: img) {
                pictures.append(a)
                continue
            }
            #endif
            let size = (try? url.resourceValues(forKeys: [.fileSizeKey]))?.fileSize ?? 0
            if size > FileAttachment.maxSize { tooBig.append(url.lastPathComponent); continue }
            if let data = try? Data(contentsOf: url) {
                added.append(FileAttachment(name: url.lastPathComponent, data: data))
            }
        }
        withAnimation(.snappy) { files += added; images += pictures }
        if !tooBig.isEmpty {
            fileError = tr("Files up to \(FileAttachment.maxSize >> 20) MB: ", "Файлы до \(FileAttachment.maxSize >> 20) МБ: ") + tooBig.joined(separator: ", ")
        }
    }

    private func send() {
        if dictation.active {
            sendAfterDictation = true
            dictation.finish()
            return
        }
        let t = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard canSend else { return }
        onSend(t, images, files, secrets)
        clear()
    }

    private var placeholder: String {
        if let placeholderText { return placeholderText }
        if busy { return tr("Queue a message", "Сообщение в очередь") }
        return ModelInfo.isOpenCode(model?.id ?? "") ? tr("Message ", "Сообщение ") + (model?.label ?? "") : tr("Message ", "Сообщение ") + Engine(model?.id ?? "").agent
    }

    /// The box's edge, the same everywhere, on the tasks' screen too.
    private var outline: some View {
        RoundedRectangle(cornerRadius: small ? 26 : 28, style: .continuous)
            .strokeBorder(dictation.active ? AnyShapeStyle(Theme.aurora.opacity(0.5)) : AnyShapeStyle(Theme.line))
            .allowsHitTesting(false)
    }

    /// Change on a task's page brought the user here: its number goes into the box, after what's typed there
    /// already, and they say what to change.
    private func mention() {
        guard draftID == nil, let m = Push.shared.mention, m.chat == chatID else { return }
        // Not in the middle of the screens' update; a page over the chat has to go first, or the field gets no focus.
        Task {
            guard Push.shared.mention?.key == m.key else { return }
            Push.shared.mention = nil
            let was = text.isEmpty ? Drafts.text(draftKey) ?? "" : text
            if !was.contains(m.key) {
                let typed = was.trimmingCharacters(in: .whitespacesAndNewlines)
                text = (typed.isEmpty ? "" : typed + "\n\n") + m.key + ": "
            }
            for _ in 0..<20 where UIApplication.shared.connectedScenes.contains(where: { ($0 as? UIWindowScene)?.keyWindow?.rootViewController?.presentedViewController != nil }) {
                try? await Task.sleep(for: .milliseconds(100))
            }
            focused = true
        }
    }

    private func dropDictation() {
        sendAfterDictation = false
        dictation.cancel()
        Drafts.keep(text, for: draftKey)
    }

    private func clear() {
        #if !targetEnvironment(macCatalyst)
        focused = false // on the Mac the field stays ready for the next message
        refocus = false
        #endif
        text = ""
        spoken = false // here, not left to the text's onChange: one motion with the text going
        withAnimation(.snappy) { images = []; files = []; secrets = [] }
        picks = []
    }

    private func dictate() {
        splice = Splice(text, at: focused ? FieldCursor.range(in: text) : nil)
        #if !targetEnvironment(macCatalyst)
        // Given up here, not left to `disabled`: a field disabled with the focus takes it back by
        // itself once enabled, after the message went, and the keyboard came up again.
        refocus = focused
        focused = false
        #endif
        dictation.start(store: store, chat: chatID) { said in
            text = with(said)
            // Sent right away, the box has nothing to stay open for.
            if !said.isEmpty, !sendAfterDictation || dictation.error != nil { spoken = true }
        }
    }

    /// The field's text with what was dictated in its place. Nothing heard changes nothing: what
    /// was selected stays.
    private func with(_ said: String) -> String {
        said.isEmpty ? text : splice.text(splice.fit(said, isWord: FieldCursor.isWord))
    }

    /// Dictation: tap to talk, the text grows in the box (`DictationText`) as the Mac's
    /// Whisper hears it; tap again to stop, which puts it into the field (or send, which stops first). Mint while it listens, the ring follows
    /// the voice.
    private var micButton: some View {
        Button {
            switch dictation.phase {
            case .idle:
                dictate()
            case .recording: dictation.finish()
            case .starting: dictation.cancel()
            case .finishing: break
            }
        } label: {
            ZStack {
                if dictation.phase == .recording {
                    VoiceRing(dictation: dictation)
                    Circle().fill(Theme.accent)
                    RoundedRectangle(cornerRadius: 3).fill(Theme.ground).frame(width: small ? 12 : 15, height: small ? 12 : 15)
                } else if dictation.phase == .idle {
                    Circle().fill(micBright ? AnyShapeStyle(Theme.aurora) : AnyShapeStyle(Theme.raised))
                        .shadow(color: micBright ? Theme.violet.opacity(0.45) : .clear, radius: 10, y: 2)
                    Image(systemName: "mic.fill").font(.ui(small ? 16 : 20, .semibold))
                        .foregroundStyle(micBright ? Theme.ground : Theme.muted)
                } else {
                    Circle().fill(Theme.raised)
                    ProgressView().controlSize(.small).tint(Theme.accent)
                }
            }
            .frame(width: side, height: side)
        }
        .accessibilityIdentifier("composer.mic" + idSuffix)
        .accessibilityLabel(dictation.phase == .recording ? tr("Stop dictation", "Закончить диктовку") : tr("Dictate", "Диктовать"))
    }

    @ViewBuilder private var sendButton: some View {
        if busy && !canSend {
            Button(action: onStop) {
                Image(systemName: "stop.fill").font(.ui(small ? 13 : 15, .bold))
                    .foregroundStyle(Theme.text)
                    .frame(width: side, height: side)
                    .background(Theme.raised, in: Circle())
                    .overlay(Circle().strokeBorder(Theme.accent.opacity(0.5)))
            }
            .transition(.scale.combined(with: .opacity))
        } else {
            Button(action: send) { sendFace }
            .disabled(!canSend)
            .accessibilityLabel(tr("Send", "Отправить"))
            .accessibilityIdentifier("composer.send" + idSuffix)
            .transition(.scale.combined(with: .opacity))
        }
    }

    private var sendFace: some View {
        Image(systemName: "arrow.up").font(.ui(small ? 16 : 19, .bold))
            .foregroundStyle(canSend ? Theme.ground : Theme.faint)
            .frame(width: side, height: side)
            .background {
                Circle().fill(canSend ? AnyShapeStyle(Theme.aurora) : AnyShapeStyle(Theme.raised))
            }
            .shadow(color: canSend ? Theme.violet.opacity(0.45) : .clear, radius: 10, y: 2)
    }

    // Apart from the body: the compiler gives up on it otherwise.
    private var switchTitle: String {
        guard let x = switchTo else { return "" }
        return tr("Switch to ", "Переключить на ") + (x.value == "default" ? "Claude" : x.displayName) + "?"
    }
    private static func someAdded(_ n: Int, _ of: Int) -> String {
        tr("Up to 4 pictures in a message: \(n) of \(of) added.", "В сообщении до 4 картинок: добавлено \(n) из \(of).")
    }

    private var suggestions: [SlashCommand] {
        guard !dictation.active, text.hasPrefix("/"), !text.contains(" ") else { return [] }
        let q = text.dropFirst().lowercased()
        let all = store.commands[project] ?? store.commands.values.first ?? []
        return Array(all.filter { q.isEmpty || $0.name.lowercased().contains(q) }
            .sorted { ($0.name.lowercased().hasPrefix(q) ? 0 : 1, $0.name) < ($1.name.lowercased().hasPrefix(q) ? 0 : 1, $1.name) }
            .prefix(30))
    }

    private func load() {
        let items = picks
        Task {
            var out: [Attachment] = []
            for p in items {
                if let d = try? await p.loadTransferable(type: Data.self), let ui = UIImage(data: d), let a = Attachment(image: ui) {
                    out.append(a)
                }
            }
            guard !out.isEmpty else { return }
            withAnimation(.snappy) { images += out.prefix(room) }
            picks = []
        }
    }
}

/// Tapping outside the text field puts the keyboard away.
@MainActor func hideKeyboard(_ file: String = #fileID, _ line: Int = #line) {
    #if DEBUG
    Log.probe("hideKeyboard from \(file):\(line)")
    #endif
    UIApplication.shared.sendAction(#selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
}

extension Animation {
    /// Fitted to the keyboard sliding up on an iPhone (recorded frame by frame).
    static let keyboardOpen = Animation.timingCurve(0.25, 1, 0.2, 1, duration: 0.5)
    /// The same curve reversed in time.
    static let keyboardClose = Animation.timingCurve(0.8, 0, 0.75, 0, duration: 0.5)
}

/// Every message has its time under it; a quiet label names the day above the first message
/// of each day, as messengers do.
struct TimeStamp: View {
    let date: Date

    /// A step of an answer that ends a minute or more after the last time shown gets its own.
    static let stepGap: TimeInterval = 60

    /// For each item: the day label above it, and the time under a step that ended a minute or
    /// more after the last time on screen (the answer's last step has the footer instead).
    static func marks(_ items: [Item]) -> [(day: Date?, step: Date?)] {
        var last: Date?   // the last item's time, for days
        var shown: Date?  // the last time on screen: a message, an answer's footer, a step
        return items.indices.map { i in
            let it = items[i]
            guard let ts = it.ts else { return (nil, nil) }
            defer { last = ts }
            var day: Date? = ts
            if let last, Calendar.current.isDate(ts, inSameDayAs: last) { day = nil }
            var step: Date?
            switch it.kind {
            case "user", "turn":
                shown = ts
            default:
                let end = ts.addingTimeInterval(Double(it.durationMs ?? 0) / 1000)
                let last = i + 1 == items.count || items[i + 1].kind == "turn" || items[i + 1].kind == "user"
                if !last, it.state != "running", it.state != "streaming",
                   let s = shown, end.timeIntervalSince(s) >= stepGap {
                    step = end
                    shown = end
                }
            }
            return (day, step)
        }
    }

    var body: some View {
        Text(Self.day(date))
            .font(.ui(12.5, .medium))
            .foregroundStyle(Theme.faint)
            .frame(maxWidth: .infinity)
            .accessibilityIdentifier("chat.timestamp")
    }

    /// "Wednesday", "Wed, 3 December": a label of its own, so with a capital in Russian too.
    private static func label(_ template: String, _ d: Date) -> String {
        let t = Language.shared.dates(template).string(from: d)
        return t.prefix(1).uppercased() + t.dropFirst()
    }

    static func clock(_ d: Date) -> String { Language.shared.dates("jmm").string(from: d) }

    static func day(_ d: Date, now: Date = .now) -> String {
        let cal = Calendar.current
        if cal.isDateInToday(d) { return tr("Today", "Сегодня") }
        if cal.isDateInYesterday(d) { return tr("Yesterday", "Вчера") }
        if let days = cal.dateComponents([.day], from: cal.startOfDay(for: d), to: cal.startOfDay(for: now)).day, days < 7 {
            return label("EEEE", d)
        }
        return cal.isDate(d, equalTo: now, toGranularity: .year) ? label("EEEdMMMM", d) : label("dMMMMy", d)
    }
}

/// The chat menu's button: three dots in a ring that fills as the context does. Violet, pink
/// when it is nearly full.
/// How heavy the context is, by its size in tokens rather than its share of the window: every
/// step of an answer reads the whole context again (from the cache, at a twentieth of the
/// input price on Opus 5.5), so a step at 400k uses about eight times as much of the limits as
/// one at 50k, whatever the window. A long context also makes Claude less sharp.
enum ContextLevel: Int, Comparable {
    case light, medium, heavy, huge

    init(tokens: Int) {
        switch tokens {
        case ..<100_000: self = .light
        case ..<250_000: self = .medium
        case ..<500_000: self = .heavy
        default: self = .huge
        }
    }

    static func < (a: Self, b: Self) -> Bool { a.rawValue < b.rawValue }

    var color: Color {
        switch self {
        case .light: Theme.green
        case .medium: Theme.link
        case .heavy: Theme.yellow
        case .huge: Theme.red
        }
    }

    var note: String {
        switch self {
        case .light: tr("Light: each step is cheap", "Лёгкий: каждый шаг стоит мало")
        case .medium: tr("Medium: each step reads it all again, so costs more of your limits", "Средний: каждый шаг перечитывает всё заново и тратит больше лимита")
        case .heavy: tr("Heavy: steps eat into your limits fast. Compact soon", "Тяжёлый: шаги быстро съедают лимит. Скоро пора сжать")
        case .huge: tr("Very heavy: each step costs several times more. Compact or start fresh", "Очень тяжёлый: каждый шаг стоит в разы больше. Сожмите или начните заново")
        }
    }
}

/// The 5-hour limit as a ring with its percent inside: the session panel's round button.
struct LimitRing: View {
    let fiveHour: Double?
    /// Smaller over the list, where the bar's glass clips a 44-pt one.
    var size: CGFloat = 44
    /// Whose it is, for VoiceOver, when it isn't Claude's.
    var whose: String?

    /// Mint, yellow from 50%, pink from 80%.
    static func limitColor(_ f: Double) -> Color {
        f >= 0.8 ? Theme.attention : f >= 0.5 ? Theme.yellow : Theme.accent
    }

    private var small: Bool { size < 44 }

    var body: some View {
        let color = LimitRing.limitColor(fiveHour ?? 0)
        ZStack {
            Circle().inset(by: 1.5).stroke(Theme.text.opacity(0.14), lineWidth: 2.5)
            Circle().inset(by: 1.5)
                .trim(from: 0, to: min(1, max(fiveHour ?? 0, 0.03)))
                .stroke(color, style: StrokeStyle(lineWidth: 2.5, lineCap: .round))
                .rotationEffect(.degrees(-90))
                .opacity(fiveHour == nil ? 0 : 1)
                .shadow(color: color.opacity(0.6), radius: 3)
            // JetBrains Mono, the percent sign smaller (in Exo 2 it looked crooked, the user said).
            Group {
                if let f = fiveHour {
                    Text("\(Int((f * 100).rounded()))") + Text("%").font(.code(small ? 6.5 : 8, .semibold))
                } else {
                    Text("—")
                }
            }
                .font(.code(small ? 9.5 : 11, .semibold))
                .foregroundStyle(fiveHour == nil ? Theme.muted : Theme.text)
                .contentTransition(.numericText())
                .minimumScaleFactor(0.7)
                .lineLimit(1)
                .padding(.horizontal, small ? 5 : 4)
        }
        .frame(width: size, height: size) // the ring along the button's edge (the user asked)
        .animation(.smooth(duration: 0.5), value: fiveHour)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel((whose ?? tr("5-hour limit ", "5-часовой лимит ")) + (fiveHour.map(ChatView.percent) ?? tr("unknown", "неизвестен")))
    }
}

/// The OpenRouter balance: a coin and the dollars left, in a capsule (the user picked it from four
/// drafts, after a tank filled against the credits ever bought, which meant nothing). The coin's
/// color says how long the money lasts at this week's pace: mint two weeks or more, yellow less,
/// pink under three days. The button of OpenCode chats, where Claude's show the 5-hour ring.
struct BalanceCoin: View {
    let balance: Balance?

    static func dollars(_ v: Double) -> String {
        v >= 0.01 || v == 0 ? String(format: "$%.2f", v) : String(format: "$%.4f", v)
    }

    var body: some View {
        let color = balance?.runwayColor ?? Theme.muted
        HStack(spacing: 5) {
            ZStack {
                Circle().fill(color.opacity(0.18))
                Circle().strokeBorder(color, lineWidth: 1.5)
                Text("$").font(.code(9, .bold)).foregroundStyle(color)
            }
            .frame(width: 16, height: 16)
            Text(balance.map { String(format: "%.2f", $0.left) } ?? "—")
                .font(.code(12, .semibold))
                .foregroundStyle(balance == nil ? Theme.muted : Theme.text)
                .contentTransition(.numericText())
        }
        .padding(.horizontal, 12)
        .frame(height: 44)
        .animation(.smooth(duration: 0.5), value: balance?.left)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(tr("OpenRouter balance ", "Баланс OpenRouter ") + (balance.map { Self.dollars($0.left) } ?? tr("unknown", "неизвестен")))
    }
}

/// The chat's session at a glance: how full the context is, the subscription's limits, and
/// what to do when the context fills up.
struct SessionSheet: View {
    enum Action { case compact, reset, delete, archive(Bool), pin(Bool), rename(String) }
    /// On the phone the name opens the session, the limit ring the limits; the Mac's pill both.
    enum Part: Identifiable { case all, session, limits; var id: Self { self } }

    let chat: ChatModel
    let limits: Limits?
    var balance: Balance? = nil
    var part = Part.all
    /// Paid from the OpenRouter balance: the panel is about money, not limits.
    private var paid: Bool { chat.meta.engine == .openCode && !chat.meta.onGo }
    let act: (Action) -> Void
    @Environment(AppStore.self) private var store
    @State private var height: CGFloat = 420
    @State private var confirmReset = false
    @State private var confirmDelete = false
    /// The folder deleting would move to the Trash, asked from the Mac before confirming.
    @State private var folder: FolderInfo?
    @State private var askingFolder = false
    @State private var renaming = false
    @State private var projectName = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 22) {
            // Named after the chat it opens from; no model here (the user asked).
            VStack(alignment: .leading, spacing: 6) {
                Text(part != .limits ? chat.meta.name : chat.meta.onGo ? tr("OpenCode Go usage", "Лимиты OpenCode Go") : chat.meta.engine == .codex ? tr("Codex usage", "Лимиты Codex") : tr("Usage", "Лимиты"))
                    .font(.ui(20, .semibold)).foregroundStyle(Theme.text)
                    .lineLimit(1)
                // What the project is (describe.go), as the list shows it.
                if part != .limits, chat.meta.isPlanning {
                    Text(ChatMeta.planningAbout).font(.ui(14)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                } else if part != .limits,
                   let d = store.projects.first(where: { $0.name == chat.meta.project })?.about, !d.isEmpty {
                    Text(d).font(.ui(14)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }

            if part != .limits, let tasks = chat.state.background, !tasks.isEmpty {
                BackgroundTasks(tasks: tasks, chat: chat)
            }

            VStack(spacing: 18) {
                if part != .limits {
                    Meter(title: tr("Context", "Контекст"), value: contextValue, fraction: chat.meta.contextUsed,
                          note: chat.meta.contextTokens.map { ContextLevel(tokens: $0).note } ?? tr("Known after \(chat.meta.agent)'s next answer", "Станет известно после следующего ответа \(chat.meta.agent)"),
                          tint: ContextLevel(tokens: chat.meta.contextTokens ?? 0).color, warns: false,
                          marks: chat.meta.contextWindow.map { w in [100_000, 250_000, 500_000].map { Double($0) / Double(w) } } ?? [])
                    SessionCost(meta: chat.meta)
                }
                if part != .session, paid, let b = balance {
                    BalanceSummary(balance: b)
                }
                if part != .session, !paid {
                    if chat.meta.onGo { CodexMeters(limits: store.goLimits, go: true) }
                    else if chat.meta.engine == .codex { CodexMeters(limits: store.codexLimits) } else { LimitMeters(limits: limits) }
                }
            }

            if part == .limits, paid {
                if balance == nil {
                    Text(tr("The Mac hasn't heard from OpenRouter yet", "Мак ещё не получил ответа от OpenRouter")).font(.ui(14)).foregroundStyle(Theme.muted)
                }
                Link(destination: URL(string: "https://openrouter.ai/settings/credits")!) {
                    Label(tr("Add credits on OpenRouter", "Пополнить OpenRouter"), systemImage: "plus.circle")
                        .font(.ui(15, .medium))
                        .foregroundStyle(Theme.link)
                }
                .accessibilityIdentifier("balance.topup")
            }

            if part != .limits {
                // What to do with the conversation: rows that say what each does (instead of a
                // paragraph under buttons).
                VStack(spacing: 0) {
                    row(tr("Compact", "Сжать"), icon: "arrow.down.right.and.arrow.up.left", color: Theme.text,
                        note: chat.state.busy ? tr("Sums up the conversation once \(chat.meta.agent) is done", "Перескажет разговор, когда \(chat.meta.agent) закончит") : tr("Sums up the conversation so far", "Перескажет разговор до этого места")) {
                        act(.compact)
                    }
                    .accessibilityIdentifier("session.compact")
                    divider
                    row(tr("Start fresh", "Начать заново"), icon: "arrow.counterclockwise", color: Theme.red,
                        note: chat.state.busy ? tr("Once \(chat.meta.agent) stops", "Когда \(chat.meta.agent) остановится") : tr("A new session; the history stays here", "Новая сессия; история останется здесь")) {
                        confirmReset = true
                    }
                    .disabled(chat.state.busy)
                    .opacity(chat.state.busy ? 0.4 : 1)
                    .accessibilityIdentifier("session.reset")
                    // On the button, not the panel: iOS 26 shows it as a popover pointing at what it's on.
                    .confirmationDialog(tr("Start a new session?", "Начать новую сессию?"), isPresented: $confirmReset, titleVisibility: .visible) {
                        Button(tr("Start fresh", "Начать заново"), role: .destructive) { act(.reset) }
                    } message: {
                        Text(tr("\(chat.meta.agent) forgets this conversation. The history stays here, and the old session stays on the Mac.", "\(chat.meta.agent) забудет этот разговор. История останется здесь, а старая сессия на Маке."))
                    }
                    if !chat.meta.project.isEmpty {
                        divider
                        row(tr("Rename", "Переименовать"), icon: "pencil", color: Theme.text,
                            note: chat.state.busy ? tr("Once \(chat.meta.agent) stops", "Когда \(chat.meta.agent) остановится") : tr("Its folder too; the conversation goes on", "Вместе с папкой; разговор продолжится")) {
                            projectName = chat.meta.project
                            renaming = true
                        }
                        .disabled(chat.state.busy)
                        .opacity(chat.state.busy ? 0.4 : 1)
                        .accessibilityIdentifier("session.rename")
                    }
                }
                .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))

                // Archive hides it under "Archived" at the end of the list (a message brings it
                // back); Delete moves its folder to the Mac's Trash too (the user asked).
                if !chat.meta.isPlanning { // that one always stays
                    HStack(spacing: 0) {
                        let pinned = chat.meta.pinned == true
                        Button {
                            act(.pin(!pinned))
                        } label: {
                            Label(pinned ? tr("Unpin", "Открепить") : tr("Pin", "Закрепить"), systemImage: pinned ? "pin.slash" : "pin")
                                .font(.ui(14, .medium))
                                .foregroundStyle(Theme.muted)
                                .frame(maxWidth: .infinity)
                                .frame(height: 36)
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("session.pin")
                        Rectangle().fill(Theme.line).frame(width: 1, height: 18)
                        let archived = chat.meta.archived == true
                        Button {
                            act(.archive(!archived))
                        } label: {
                            Label(archived ? tr("Unarchive", "Вернуть из архива") : tr("Archive", "В архив"), systemImage: archived ? "tray.and.arrow.up" : "archivebox")
                                .font(.ui(14, .medium))
                                .foregroundStyle(Theme.muted)
                                .frame(maxWidth: .infinity)
                                .frame(height: 36)
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("session.archive")
                        Rectangle().fill(Theme.line).frame(width: 1, height: 18)
                        Button {
                            askingFolder = true
                            Task {
                                folder = await store.folder(chat.id)
                                askingFolder = false
                                confirmDelete = true
                            }
                        } label: {
                            HStack(spacing: 6) {
                                if askingFolder { ProgressView().controlSize(.mini).tint(Theme.muted) }
                                Label(tr("Delete", "Удалить"), systemImage: "trash")
                            }
                            .font(.ui(14, .medium))
                            .foregroundStyle(Theme.muted)
                            .frame(maxWidth: .infinity)
                            .frame(height: 36)
                        }
                        .buttonStyle(.plain)
                        .disabled(askingFolder || chat.state.busy)
                        .opacity(chat.state.busy ? 0.4 : 1)
                        .accessibilityIdentifier("session.delete")
                        .confirmationDialog(tr("Delete \(chat.meta.name)?", "Удалить \(chat.meta.name)?"), isPresented: $confirmDelete, titleVisibility: .visible) {
                            Button(folder?.exists == true && folder?.deletable == true ? tr("Move to Trash", "В Корзину") : tr("Delete", "Удалить"), role: .destructive) { act(.delete) }
                        } message: {
                            Text(Self.deleteNote(folder, chat: true))
                        }
                    }
                }
            }
        }
        .padding(.horizontal, 22)
        .padding(.top, 26)
        .padding(.bottom, 12)
        .macCloseButton()
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        .presentationDetents([.height(height)])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .alert(tr("Rename", "Переименовать"), isPresented: $renaming) {
            TextField("name", text: $projectName)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
            Button(tr("Rename", "Переименовать")) { act(.rename(ProjectName.slug(projectName))) }
                .disabled(!ProjectName.valid(ProjectName.slug(projectName)))
            Button(tr("Cancel", "Отмена"), role: .cancel) {}
        } message: {
            Text(tr("The folder in your projects gets the new name, and \(chat.meta.agent) goes on with the conversation there.",
                    "Папка среди ваших проектов получит новое имя, и \(chat.meta.agent) продолжит разговор там."))
        }
    }

    /// What deleting does, from what the Mac says about the folder: where it goes, how big it
    /// is, and what only exists there (changes git hasn't committed or pushed).
    static func deleteNote(_ f: FolderInfo?, chat: Bool) -> String {
        let leaves = chat ? tr("The chat leaves the list.", "Чат уйдёт из списка.") : tr("The project leaves the list.", "Проект уйдёт из списка.")
        guard let f else { return leaves + tr(" Couldn't ask the Mac about its folder, so it stays.", " Узнать у Мака о папке не удалось, поэтому она останется.") }
        guard f.exists else { return leaves + tr(" Its folder, \(f.path), is gone already.", " Его папки \(f.path) уже нет.") }
        guard f.deletable else { return leaves + tr(" Its folder, \(f.path), isn't its own and stays.", " Папка \(f.path) не только его, поэтому останется.") }
        var s = "\(f.path)"
        if f.bytes > 0 { s += " (" + Int64(f.bytes).formatted(.byteCount(style: .file).locale(Language.shared.locale)) + ")" }
        s += tr(" goes to the Mac's Trash, where Put Back restores it until the Trash is emptied. ", " отправится в Корзину Мака: пока её не очистили, папку вернёт «Возвратить на место». ") + leaves
        var lost: [String] = []
        if f.changed > 0 { lost.append(tr("\(f.changed) uncommitted " + (f.changed == 1 ? "change" : "changes"), many(f.changed, "незакоммиченное изменение", "незакоммиченных изменения", "незакоммиченных изменений"))) }
        if f.noRemote == true { lost.append(tr("no remote: its whole history is only here", "нет удалённого репозитория: вся история только здесь")) }
        else if f.unpushed > 0 { lost.append(tr("\(f.unpushed) " + (f.unpushed == 1 ? "commit" : "commits") + " not pushed anywhere", many(f.unpushed, "коммит", "коммита", "коммитов") + ", которых больше нигде нет")) }
        if !lost.isEmpty { s += tr("\n\nThe git repo has ", "\n\nВ репозитории git: ") + lost.joined(separator: ", ") + "." }
        return s
    }

    private var contextValue: String {
        guard let t = chat.meta.contextTokens, t > 0 else { return "—" }
        guard let w = chat.meta.contextWindow, w > 0 else { return ChatView.tokens(t) + tr(" tokens", " токенов") }
        return ChatView.tokens(t) + tr(" of ", " из ") + ChatView.tokens(w)
    }

    private var divider: some View {
        Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 56)
    }

    private func row(_ title: String, icon: String, color: Color, note: String, _ run: @escaping () -> Void) -> some View {
        Button {
            Haptics.tap()
            run()
        } label: {
            HStack(spacing: 14) {
                Image(systemName: icon)
                    .font(.ui(16, .semibold))
                    .foregroundStyle(color)
                    .frame(width: 26)
                VStack(alignment: .leading, spacing: 2) {
                    Text(title).font(.ui(15.5, .semibold)).foregroundStyle(color)
                    Text(note).font(.ui(12.5)).foregroundStyle(Theme.muted)
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 12)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    /// "Monday at 03:00"; a date when it's further than that weekday.
    static func day(_ d: Date, now: Date) -> String {
        Language.shared.dates(d.timeIntervalSince(now) < 6 * 86400 ? "EEEEjmm" : "dMMMMjmm").string(from: d)
    }

    static func inTime(_ d: Date) -> String {
        let m = Int(d.timeIntervalSinceNow / 60)
        guard m > 0 else { return "" }
        return m < 60 ? tr(" · in \(m) min", " · через \(m) мин") : tr(" · in \(m / 60) h \(m % 60) min", " · через \(m / 60) ч \(m % 60) мин")
    }

}

/// Claude's 5-hour and weekly limits, how much is used and when they reset: in a chat's panel and
/// in the list's. A window that has reset since shows no number until Claude's next answer.
struct LimitMeters: View {
    let limits: Limits?

    var body: some View {
        TimelineView(.everyMinute) { t in
            let l = limits?.current(at: t.date)
            VStack(alignment: .leading, spacing: 18) {
                if let l, let f = l.fiveHour {
                    Meter(title: tr("Current session", "Текущая сессия"), value: ChatView.percent(f) + tr(" used", " занято"), fraction: f,
                          note: l.fiveHourResets.map { tr("Resets at ", "Обновится в ") + TimeStamp.clock($0) + SessionSheet.inTime($0) }, tint: LimitRing.limitColor(f))
                } else {
                    Meter(title: tr("Current session", "Текущая сессия"), value: "—", fraction: nil,
                          note: (limits?.fiveHour == nil ? "" : tr("It has reset. ", "Уже обновилась. ")) + tr("Known after Claude's next answer", "Станет известно после следующего ответа Claude"), tint: Theme.accent)
                }
                if let l, let w = l.week {
                    Meter(title: tr("This week", "Эта неделя"), value: ChatView.percent(w) + tr(" used", " занято"), fraction: w,
                          note: l.weekResets.map { tr("Resets ", "Обновится: ") + Language.shared.dates("EEEEjmm").string(from: $0) }, tint: Theme.accent)
                }
            }
        }
    }
}

/// Codex's limits, as Claude's above; the windows are what the plan has. OpenCode Go's too.
struct CodexMeters: View {
    let limits: CodexLimits?
    var go = false

    private var who: String { go ? "OpenCode Go" : "Codex" }
    /// Go's longest is the billing month, Codex's a plain number of days.
    private func name(_ w: CodexLimits.Window) -> String {
        go && (w.minutes ?? 0) > 7 * 24 * 60 ? tr("This month", "Этот месяц") : w.name
    }

    var body: some View {
        TimelineView(.everyMinute) { t in
            VStack(alignment: .leading, spacing: 18) {
                ForEach(Array((limits?.windows ?? []).enumerated()), id: \.offset) { _, w in
                    if let f = w.current(at: t.date) {
                        Meter(title: name(w), value: ChatView.percent(f) + tr(" used", " занято"), fraction: f,
                              note: w.resetsAt.map { w.short ? tr("Resets at ", "Обновится в ") + TimeStamp.clock($0) + SessionSheet.inTime($0)
                                  // A free plan's window is 30 days: a weekday alone would be the wrong week's.
                                  : tr("Resets ", "Обновится: ") + SessionSheet.day($0, now: t.date) },
                              tint: w.short ? LimitRing.limitColor(f) : Theme.accent)
                    } else {
                        Meter(title: name(w), value: "—", fraction: nil,
                              note: tr("It has reset. Known after \(who)'s next answer", "Уже обновилась. Станет известно после следующего ответа \(who)"), tint: Theme.accent)
                    }
                }
                if limits?.windows.isEmpty != false {
                    Meter(title: tr("Current session", "Текущая сессия"), value: "—", fraction: nil,
                          note: tr("Known after \(who)'s next answer", "Станет известно после следующего ответа \(who)"), tint: Theme.accent)
                }
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier(go ? "go.limits" : "codex.limits")
    }
}

/// The limits from the list's ring: the same as a chat's ring opens, and Codex's and OpenCode Go's once they're known.
struct UsageSheet: View {
    @Environment(AppStore.self) private var store
    @State private var height: CGFloat = 220

    var body: some View {
        VStack(alignment: .leading, spacing: 22) {
            Text(tr("Usage", "Лимиты")).font(.ui(20, .semibold)).foregroundStyle(Theme.text)
            if store.codexLimits == nil, store.goLimits == nil {
                LimitMeters(limits: store.limits)
            } else {
                Text("Claude").font(.ui(15, .semibold)).foregroundStyle(Theme.muted)
                LimitMeters(limits: store.limits)
                if store.codexLimits != nil {
                    Text("Codex").font(.ui(15, .semibold)).foregroundStyle(Theme.muted)
                    CodexMeters(limits: store.codexLimits)
                }
                if store.goLimits != nil {
                    Text("OpenCode Go").font(.ui(15, .semibold)).foregroundStyle(Theme.muted)
                    CodexMeters(limits: store.goLimits, go: true)
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 22)
        .padding(.top, 26)
        .padding(.bottom, 12)
        .macCloseButton()
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        .presentationDetents([.height(height)])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
    }
}

/// A labelled bar: what, how much, and a line under it.
struct Meter: View {
    let title: String
    let value: String
    let fraction: Double?
    let note: String?
    let tint: Color
    /// Pink above 80% (the limits); the context has its own colors.
    var warns = true
    /// Thin ticks on the bar where the colors change.
    var marks: [Double] = []

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline) {
                Text(title).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                Spacer()
                Text(value).font(.ui(14).monospacedDigit()).foregroundStyle(Theme.muted)
            }
            GeometryReader { g in
                let f = min(1, max(0, fraction ?? 0))
                ZStack(alignment: .leading) {
                    Capsule().fill(Theme.raised)
                    Capsule().fill(warns && f > 0.8 ? Theme.attention : tint)
                        .frame(width: f > 0 ? max(6, g.size.width * f) : 0)
                    ForEach(marks.filter { $0 > 0 && $0 < 1 }, id: \.self) { m in
                        Rectangle().fill(Theme.surface).frame(width: 2)
                            .offset(x: g.size.width * m - 1)
                    }
                }
            }
            .frame(height: 6)
            if let note {
                Text(note).font(.ui(12.5)).foregroundStyle(Theme.faint)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
    }
}

#if targetEnvironment(macCatalyst)
import GameController

enum MacKeys {
    /// Shift or Option is held on the keyboard: Return makes a new line instead of sending. Read
    /// from the hardware, since the text view takes the Return press before the app sees it
    /// (UI tests' synthetic Shift doesn't show here).
    static var newlineHeld: Bool {
        guard let k = GCKeyboard.coalesced?.keyboardInput else { return false }
        let codes: [GCKeyCode] = [.leftShift, .rightShift, .leftAlt, .rightAlt]
        return codes.contains { k.button(forKeyCode: $0)?.isPressed == true }
    }
}
#endif

extension View {
    /// On the Mac and the iPad a chat is a centered column of reading width, not the whole
    /// window; the phone is narrower than that anyway.
    func readable(_ width: CGFloat = 820) -> some View {
        frame(maxWidth: width).frame(maxWidth: .infinity)
    }
}

private extension View {
    func sessionSheet(_ chat: ChatView) -> some View { chat.sessionPanel(self) }
}

extension View {
    /// Mac sheets don't close with a swipe: a close button at the top right, and Escape.
    @ViewBuilder func macCloseButton() -> some View {
        #if targetEnvironment(macCatalyst)
        modifier(MacClose())
        #else
        self
        #endif
    }
}

#if targetEnvironment(macCatalyst)
private struct MacClose: ViewModifier {
    @Environment(\.dismiss) private var dismiss

    func body(content: Content) -> some View {
        content.safeAreaInset(edge: .top, spacing: 0) {
            HStack {
                Spacer()
                Button { dismiss() } label: {
                    Image(systemName: "xmark")
                        .font(.ui(13, .bold))
                        .foregroundStyle(Theme.muted)
                        .frame(width: 30, height: 30)
                        .background(Theme.raised, in: Circle())
                }
                .buttonStyle(.plain)
                .keyboardShortcut(.cancelAction)
                .accessibilityIdentifier("sheet.close")
            }
            .padding(.top, 12)
            .padding(.trailing, 14)
        }
    }
}
#endif

#if targetEnvironment(macCatalyst)
extension View {
    func macHeader<H: View>(@ViewBuilder _ header: () -> H) -> some View {
        VStack(spacing: 0) {
            header()
            self
        }
    }
}
#endif

/// Turns off the status bar tap that scrolls the chat to its first message (the user: never
/// wanted, and touched by accident). SwiftUI has no modifier for it: this finds the UIScrollView
/// it sits in.
struct NoScrollToTop: UIViewRepresentable {
    func makeUIView(context: Context) -> Probe { Probe() }
    func updateUIView(_ view: Probe, context: Context) {}

    final class Probe: UIView {
        override func didMoveToWindow() {
            super.didMoveToWindow()
            var v = superview
            while let s = v, !(s is UIScrollView) { v = s.superview }
            (v as? UIScrollView)?.scrollsToTop = false
        }
    }
}

extension View {
    /// Liquid glass in a capsule where the system has it (iOS 26), else a raised one.
    @ViewBuilder func titleGlass() -> some View {
        if #available(iOS 26, *) {
            glassEffect(.regular, in: .capsule)
        } else {
            background(Theme.raised.opacity(0.9), in: Capsule())
        }
    }
}

extension View {
    /// The iPad's status bar is short (24 pt, the phone's 62), and the bar's 44-pt items sat
    /// right under the battery (the user saw the ring crowd it): a little lower there.
    func padBarDrop() -> some View {
        offset(y: UIDevice.current.userInterfaceIdiom == .pad ? 6 : 0)
    }

    @ViewBuilder func circleGlass() -> some View {
        if #available(iOS 26, *) {
            glassEffect(.regular.interactive(), in: .circle)
        } else {
            background(Theme.raised.opacity(0.9), in: Circle())
        }
    }
}

extension ToolbarContent {
    /// Without the bar's shared glass behind it (iOS 26), for an item that draws its own.
    @ToolbarContentBuilder func ownGlass() -> some ToolbarContent {
        if #available(iOS 26, *) {
            sharedBackgroundVisibility(.hidden)
        } else {
            self
        }
    }
}
