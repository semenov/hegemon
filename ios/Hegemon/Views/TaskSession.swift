import SwiftUI

/// A task's commits on its page, by repository; what's left on a branch apart (of two mockups,
/// `tools/task-page-drafts`, the user picked sections over lines in the history).
struct TaskCommits: View {
    let task: Todo

    var body: some View {
        if let parts = task.work?.parts, !parts.isEmpty {
            VStack(alignment: .leading, spacing: 16) {
                ForEach(Array(parts.enumerated()), id: \.offset) { _, p in
                    VStack(alignment: .leading, spacing: 9) {
                        title(p).font(.ui(13.5, .medium))
                        if let n = p.more { Text("\(n) earlier").font(.ui(12.5)).foregroundStyle(Theme.faint) }
                        ForEach(Array(p.commits.enumerated()), id: \.offset) { _, c in
                            HStack(alignment: .firstTextBaseline, spacing: 10) {
                                Text(c.hash).font(.code(11.5)).foregroundStyle(Theme.faint).fixedSize()
                                Text(c.subject).font(.ui(14.5)).foregroundStyle(Theme.text).lineLimit(3)
                                    .fixedSize(horizontal: false, vertical: true)
                            }
                            .textSelection(.enabled)
                        }
                    }
                }
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("task.commits")
        }
    }

    private func title(_ p: TaskWork.Part) -> Text {
        let what = p.branch == nil ? "Commits" : task.status == .done ? "Not merged" : "Unfinished"
        let place = [p.repo, p.branch.map { "branch " + $0 }].compactMap { $0 }.joined(separator: ", ")
        return Text(what).foregroundStyle(Theme.muted) + Text(place.isEmpty ? "" : " · " + place).foregroundStyle(Theme.faint)
    }
}

/// Opens the task's conversation.
struct SessionRow: View {
    let spent: Double?
    let open: () -> Void

    var body: some View {
        Button {
            Haptics.tap()
            hideKeyboard()
            open()
        } label: {
            HStack(spacing: 9) {
                Text("Session").font(.ui(15)).foregroundStyle(Theme.text)
                Spacer()
                if let spent, spent > 0 { Text(Self.time(spent)).font(.ui(13)).foregroundStyle(Theme.faint) }
                Image(systemName: "chevron.right").font(.ui(12, .medium)).foregroundStyle(Theme.faint)
            }
            .padding(.vertical, 13)
            .overlay(alignment: .top) { Theme.line.frame(height: 1) }
            .overlay(alignment: .bottom) { Theme.line.frame(height: 1) }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("task.session")
    }

    static func time(_ ms: Double) -> String {
        let m = max(1, Int((ms / 60000).rounded()))
        return m < 60 ? "\(m) min" : m % 60 == 0 ? "\(m / 60) h" : "\(m / 60) h \(m % 60) min"
    }
}

/// A task's conversation as a chat, live while Claude is at it: its room (backend/rooms.go), or for a
/// task from before those its part of the project's chat (`ChatModel.conversation`). What's written here
/// goes into the work under way, or takes the task up again in its turn.
struct TaskSessionView: View {
    let chat: ChatModel
    let id: String
    /// Without the task's page under it (opened from the main list): Back closes the screen.
    var alone = false
    /// The task's page is over it: the conversation stays open.
    var covered = false
    /// To the task's page: back to it, or over this.
    let toTask: () -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var talk: ChatModel?
    @State private var room: String?
    @State private var position = ScrollPosition(edge: .bottom)
    @State private var follow = true
    @State private var window = ChatView.page

    /// From the main list the chat is still on the way: as all projects' list has it meanwhile.
    private var todo: Todo? { chat.todo(id) ?? chat.store?.allTasks.first { $0.todo.id == id }?.todo }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                if let talk, talk.loaded { items(talk) } else if talk?.partError == nil {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.top, 60)
                }
                if let a = todo?.answer, todo?.running != true {
                    UserBubble(item: Item(id: "waiting", kind: "user", text: a, state: "queued"), chat: chat)
                        .padding(.top, 26)
                }
                if let e = talk?.partError {
                    Text(e).font(.ui(13)).foregroundStyle(Theme.red).padding(.top, 14)
                }
                Color.clear.frame(height: 8)
            }
            .padding(.horizontal, 16)
            .padding(.top, 12)
            .readable()
        }
        .simultaneousGesture(TapGesture().onEnded { hideKeyboard() })
        .scrollPosition($position)
        .defaultScrollAnchor(.bottom)
        .scrollDismissesKeyboard(.immediately)
        .onScrollPhaseChange { old, new, context in
            if new == .interacting { follow = false }
            if new == .idle, old == .interacting || old == .decelerating {
                follow = context.geometry.visibleRect.maxY >= context.geometry.contentSize.height - 100
            }
        }
        .onScrollGeometryChange(for: CGFloat.self) { $0.contentSize.height } action: { old, new in
            guard follow, talk?.loaded == true, new > old else { return }
            withAnimation(.spring(response: 0.7, dampingFraction: 1)) { position.scrollTo(edge: .bottom) }
        }
        .safeAreaInset(edge: .bottom, spacing: 0) {
            if let t = todo, room != nil || t.running != true && t.starting != true {
                Composer(project: chat.meta.project, chatID: chat.id, busy: room != nil && talk?.state.busy == true, onSend: { s, _, _, _ in
                    follow = true
                    if room != nil, t.running != true { // shown as waiting until its turn comes
                        Task { talk?.partError = await chat.answerTodo(id, s) }
                    } else {
                        talk?.send(s, images: [])
                    }
                }, onStop: { talk?.interrupt() }, covered: covered, draftID: "session:" + id, placeholderText: "Write in this session", attachable: false)
                    .readable()
            }
        }
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .background(Theme.ground)
        .taskLinks(chat)
        .edgeBack(alone)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            if alone { ToolbarItem(placement: .topBarLeading) { CloseBack() } }
            ToolbarItem(placement: .principal) { header }
            ToolbarItem(placement: .topBarTrailing) { menu }
        }
        .task {
            guard talk == nil else { return }
            if let r = todo?.room {
                room = r
                talk = chat.openRoom(r)
            } else if todo?.starting != true { // about to get its room: below
                talk = chat.conversation(of: id)
                await talk?.loadConversation()
            }
        }
        // Taken up again, a task from before rooms gets one.
        .onChange(of: todo?.room) { _, r in
            if let r, room == nil { room = r; talk = chat.openRoom(r) }
        }
        .onChange(of: todo == nil) { _, gone in if gone, alone { dismiss() } } // deleted
        .onDisappear { if let room, !covered { chat.closeRoom(room) } }
    }

    /// What this is the session of: the task's title, its state and number, as the chat's bar has the
    /// project's name. A tap opens the task's page, as the name opens the project's panel.
    private var header: some View {
        let label = VStack(spacing: 1) {
            Text(todo?.title ?? todo?.text ?? "Session").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
            HStack(spacing: 4) {
                if let t = todo {
                    Image(systemName: t.status.icon).font(.ui(9, .semibold)).accessibilityHidden(true)
                    Text(t.stateName(later: t.running == true && chat.meta.auto?.until != nil)).font(.ui(11, .medium))
                    if let k = t.key {
                        Text("·").font(.ui(11)).foregroundStyle(Theme.muted)
                        TaskKey.label(k, size: 11.5)
                    }
                } else {
                    Text("Session").font(.ui(11)).foregroundStyle(Theme.muted)
                }
            }
            .foregroundStyle(todo?.status.color ?? Theme.muted)
        }
        .lineLimit(1)
        .padding(.horizontal, 16)
        .padding(.vertical, 5)
        .contentShape(Capsule())
        .titleGlass()
        .accessibilityElement(children: .combine)
        #if targetEnvironment(macCatalyst)
        // The Mac's bar draws a button of its own there; the menu has the same line.
        return label.onTapGesture(perform: openTask).accessibilityAddTraits(.isButton).accessibilityIdentifier("session.title")
        #else
        return Button(action: openTask) { label }.buttonStyle(.plain).accessibilityIdentifier("session.title")
        #endif
    }

    private func openTask() {
        Haptics.tap()
        hideKeyboard()
        toTask()
    }

    private var menu: some View {
        Menu {
            Button("About the task", systemImage: "info.circle", action: openTask)
            if todo?.running == true, talk?.state.busy == true {
                Button("Stop Claude", systemImage: "stop.fill") { talk?.interrupt() }
            }
            if let k = todo?.key {
                Button("Copy \(k)", systemImage: "doc.on.doc") { UIPasteboard.general.string = k; Haptics.done() }
            }
        } label: {
            Image(systemName: "ellipsis").font(.ui(16, .semibold)).foregroundStyle(Theme.text)
        }
        .accessibilityLabel("More")
    }

    @ViewBuilder private func items(_ talk: ChatModel) -> some View {
        let all = talk.visible
        let list = Array(all.suffix(window))
        if all.isEmpty, !talk.state.busy {
            Text("The conversation isn't in the project's chat any more.")
                .font(.ui(15)).foregroundStyle(Theme.faint)
                .frame(maxWidth: .infinity).padding(.top, 60)
        }
        if all.count > list.count || talk.earlier > 0 {
            Button {
                follow = false
                window += ChatView.page
                if all.count <= window { Task { await talk.loadEarlier() } }
            } label: {
                Text("Show earlier").font(.ui(14, .medium)).foregroundStyle(Theme.muted)
                    .padding(.horizontal, 16).padding(.vertical, 8)
                    .background(Theme.surface, in: Capsule())
            }
            .buttonStyle(.plain)
            .frame(maxWidth: .infinity)
            .padding(.bottom, 20)
        }
        let stamps = Array(TimeStamp.marks(all.map(\.item)).suffix(list.count))
        ForEach(Array(list.enumerated()), id: \.element.id) { i, box in
            VStack(alignment: .leading, spacing: 0) {
                if let day = stamps[i].day {
                    TimeStamp(date: day).padding(.top, i > 0 ? 12 : 0).padding(.bottom, 14)
                }
                if box.item.kind == "fresh" { again(box.item) } else { ItemRow(box: box, chat: talk) }
            }
            .padding(.top, ChatView.spacing(before: box, prev: i > 0 ? list[i - 1] : nil))
        }
        if talk.state.busy { WorkingLine(state: talk.state).padding(.top, 14) }
        BackgroundLines(chat: talk)
    }

    /// Where the task was taken up again, other work between.
    private func again(_ it: Item) -> some View {
        HStack(spacing: 10) {
            Theme.line.frame(height: 1)
            Text("Taken up again" + (it.ts.map { ", " + TimeStamp.clock($0) } ?? "")).font(.ui(12.5)).foregroundStyle(Theme.faint).fixedSize()
            Theme.line.frame(height: 1)
        }
        .padding(.top, 12)
    }
}
