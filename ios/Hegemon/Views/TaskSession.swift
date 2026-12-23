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

/// A task's conversation as a chat: its part of the project's chat, live while Claude is at it
/// (`ChatModel.conversation`). What's written here goes on in the task's own session, in its turn.
struct TaskSessionView: View {
    let chat: ChatModel
    let id: String
    @State private var talk: ChatModel?
    @State private var position = ScrollPosition(edge: .bottom)
    @State private var follow = true
    @State private var window = ChatView.page

    private var todo: Todo? { (chat.todos + chat.doneTodos).first { $0.id == id } }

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
            if let t = todo, t.running != true, t.starting != true {
                Composer(project: chat.meta.project, chatID: chat.id, busy: false, onSend: { s, _, _, _ in
                    follow = true
                    talk?.send(s, images: [])
                }, draftID: "session:" + id, placeholderText: "Write in this session", attachable: false)
                    .readable()
            }
        }
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .background(Theme.ground)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .principal) {
                VStack(spacing: 1) {
                    Text(todo?.title ?? todo?.text ?? "Session").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                    Text(["Session", todo?.key].compactMap { $0 }.joined(separator: " · "))
                        .font(.ui(11)).foregroundStyle(Theme.muted)
                }
                .lineLimit(1)
                .padding(.horizontal, 16)
                .padding(.vertical, 5)
                .titleGlass()
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("session.title")
            }
            ToolbarItem(placement: .topBarTrailing) { menu }
        }
        .task {
            guard talk == nil else { return }
            talk = chat.conversation(of: id)
            await talk?.loadConversation()
        }
    }

    private var menu: some View {
        Menu {
            if todo?.running == true, chat.state.busy {
                Button("Stop Claude", systemImage: "stop.fill") { chat.interrupt() }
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
