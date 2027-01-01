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
                        if let n = p.more { Text(tr("\(n) earlier", "Раньше: \(n)")).font(.ui(12.5)).foregroundStyle(Theme.faint) }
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
        let what = p.branch == nil ? tr("Commits", "Коммиты") : task.branchWord
        let place = [p.repo, p.branch.map { tr("branch ", "ветка ") + $0 }].compactMap { $0 }.joined(separator: ", ")
        return Text(what).foregroundStyle(Theme.muted) + Text(place.isEmpty ? "" : " · " + place).foregroundStyle(Theme.faint)
    }
}

extension Todo {
    /// Of what's on its branch.
    var branchWord: String { status == .done || status == .cancelled ? tr("Not merged", "Не слито") : toMerge ? tr("To be merged", "Ждут слияния") : tr("Unfinished", "Не закончено") }
}

/// The other tasks its session did, or does: each has a page of its own, and a tap opens it.
struct TogetherTasks: View {
    let chat: ChatModel
    let keys: [String]
    @Environment(\.taskLinks) private var links

    var body: some View {
        VStack(alignment: .leading, spacing: 9) {
            Text(tr("Done together, in one chat", "Делаются вместе, в одном чате")).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
            VStack(spacing: 6) { ForEach(keys, id: \.self) { row($0) } }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.together")
    }

    private func row(_ key: String) -> some View {
        let t = (chat.todos + chat.doneTodos).first { $0.key == key }
        return Button { links?.tapped = key } label: {
            HStack(spacing: 10) {
                Image(systemName: t?.standing.icon ?? "circle").font(.ui(12.5, .semibold)).foregroundStyle(t?.standing.color ?? Theme.faint)
                    .frame(width: 18)
                    .accessibilityLabel(t?.stateName() ?? "") // the title needs the room
                if let t {
                    LinkedText(t.name, size: 15, links: false).foregroundStyle(Theme.text).lineLimit(1)
                } else {
                    TaskKey.label(key, size: 14)
                }
                Spacer(minLength: 6)
                Image(systemName: "chevron.right").font(.ui(11, .medium)).foregroundStyle(Theme.faint)
            }
            .frame(minHeight: 24)
            .pageCard()
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("task.together." + key)
    }
}

/// On the task's page, under its head: which task it goes on after, in that one's session, and what this means (the user, hgm-39quhh,
/// of a gray "continues" beside the state: "continues what?"). A tap opens that task. It stays once this one has begun.
struct ContinuesRow: View {
    let task: Todo
    @Environment(\.taskLinks) private var links

    var body: some View {
        if let c = task.continues, c.gone != true {
            Button { links?.tapped = c.key } label: { row(c).contentShape(Rectangle()) }
                .buttonStyle(.plain)
                .accessibilityElement(children: .combine)
                .accessibilityHint(tr("Opens that task", "Открывает ту задачу"))
                .accessibilityIdentifier("task.continues")
        } else {
            row(task.continues)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("task.continues")
        }
    }

    private func row(_ c: Todo.Continued?) -> some View {
        HStack(spacing: 10) {
            VStack(alignment: .leading, spacing: 4) {
                HStack(spacing: 6) {
                    Image(systemName: "arrow.turn.down.right").font(.ui(12, .semibold)).accessibilityHidden(true)
                    Text(c == nil ? tr("Continues an earlier task", "Продолжает более раннюю задачу") : tr("Continues", "Продолжает"))
                    Spacer(minLength: 8)
                    if let c { TaskKey.label(c.key, size: 12.75).fixedSize() }
                }
                .font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
                if let c {
                    LinkedText(c.name, size: 15.5, weight: .medium, links: false).foregroundStyle(Theme.text).lineLimit(2)
                }
                Text(note(c)).font(.ui(13)).foregroundStyle(Theme.muted)
            }
            .multilineTextAlignment(.leading)
            .fixedSize(horizontal: false, vertical: true)
            .frame(maxWidth: .infinity, alignment: .leading)
            if c != nil, c?.gone != true {
                Image(systemName: "chevron.right").font(.ui(11, .medium)).foregroundStyle(Theme.faint).accessibilityHidden(true)
            }
        }
        .pageCard()
    }

    private func note(_ c: Todo.Continued?) -> String {
        if c?.gone == true { return tr("That task was deleted. The agent remembers it all the same.", "Ту задачу удалили, но агент её помнит.") }
        return task.status == .new && task.ready != true
            ? tr("Begins after that one, in the same chat: the agent will know what was done there.", "Начнётся после неё, в том же чате: агент будет знать, что там сделано.")
            : tr("In the same chat: the agent knows what was done there.", "В том же чате: агент знает, что там сделано.")
    }
}

extension ChatModel {
    /// The tasks being done in this one's session now, itself among them.
    func together(_ t: Todo) -> Int {
        1 + t.mates(todos)
    }

    /// Stop is for the session, so for all that it does.
    func stopTitle(_ t: Todo) -> String {
        let n = together(t)
        return n > 1 ? tr("Stop all \(n)", "Остановить все \(n)") : tr("Stop", "Остановить")
    }
}

extension View {
    /// What can be pressed on a task's page, flat as the tasks' cards.
    func pageCard() -> some View {
        padding(.horizontal, 12).padding(.vertical, 10)
            .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
    }
}

/// A task's conversation as a chat, live while Claude is at it, only to read: its room (backend/rooms.go), or for a
/// task from before those its part of the project's chat (`ChatModel.conversation`). To write to it, the task's page.
struct TaskSessionView: View {
    let chat: ChatModel
    let id: String
    /// Without the task's page under it (opened from the main list): Back closes the screen.
    var alone = false
    /// The task's page is over it: the conversation stays open.
    var covered = false
    /// To the task's page: back to it, or over this.
    let toTask: () -> Void
    @Leaving private var dismiss
    @State private var talk: ChatModel?
    @State private var room: String?
    @State private var position = ScrollPosition(edge: .bottom)
    @State private var end = ChatEnd()
    private var led: Bool { end.moving || talk?.writing == true || talk?.state.works == true }
    @State private var follow = true
    @State private var window = ChatView.opening
    /// What's read above stays in place, as in the chat (`ChatView`): the first item laid out meanwhile, the offset and height
    /// before something changed above, and the latest geometry.
    @State private var top: String?
    @State private var keep: (offset: CGFloat, height: CGFloat)?
    @State private var geo = ScrollGeo()
    @State private var loadingEarlier = false
    private static let column = "session.column"

    /// From the main list the chat is still on the way: as all projects' list has it meanwhile.
    private var todo: Todo? { chat.todo(id) ?? chat.store?.allTasks.first { $0.todo.id == id }?.todo }

    /// The answer that isn't passed on yet.
    private func waiting(_ t: Todo) -> Item {
        var it = Item(id: "waiting", kind: "user", text: t.answer ?? "", state: "queued")
        it.files = t.enclosed?.files
        it.secrets = t.enclosed?.secrets.map { (0..<$0).map { "\($0)" } }
        return it
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                NoScrollToTop(end: end, taps: true).frame(width: 0, height: 0)
                if let talk, talk.loaded { items(talk) } else if talk?.partError == nil {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.top, 60)
                }
                if let t = todo, t.answered, t.running != true {
                    UserBubble(item: waiting(t), chat: chat)
                        .padding(.top, 26)
                    if let n = t.enclosed?.pictures, n > 0 {
                        Text(Attached(pictures: n).words ?? "").font(.ui(13)).foregroundStyle(Theme.muted)
                            .frame(maxWidth: .infinity, alignment: .trailing).padding(.top, 6)
                    }
                }
                if let e = talk?.partError {
                    Text(e).font(.ui(13)).foregroundStyle(Theme.red).padding(.top, 14)
                }
                Color.clear.frame(height: 8)
            }
            .padding(.horizontal, 16)
            .padding(.top, 12)
            .readable()
            .coordinateSpace(.named(Self.column))
        }
        .simultaneousGesture(TapGesture().onEnded { hideKeyboard() })
        .scrollPosition($position)
        .defaultScrollAnchor(.bottom)
        .defaultScrollAnchor(follow && led ? .top : .bottom, for: .sizeChanges)
        .repliesGo(to: replyBox, elsewhere: covered ? nil : toTask) // the box is on the task's page
        .onScrollPhaseChange { old, new, context in
            if new == .interacting { follow = false; end.stop() }
            if new == .idle, old == .interacting || old == .decelerating {
                let end = context.geometry.visibleRect.maxY >= context.geometry.contentSize.height - 100
                // Back at the end, what came meanwhile lets go of as much at the top.
                if end, let all = talk?.visible, firstShown(all) < all.count - window { keep = (geo.offset, geo.height) }
                follow = end
            }
        }
        .onScrollGeometryChange(for: CGPoint.self) { g in
            // scrollTo(y:) counts from under the bar, the offset from the screen's top
            CGPoint(x: g.contentOffset.y + g.contentInsets.top, y: g.contentSize.height)
        } action: { _, p in
            geo.at(p.x, of: p.y)
        }
        .onScrollGeometryChange(for: CGFloat.self) { $0.contentSize.height } action: { old, new in
            if let k = keep, new != k.height {
                keep = nil
                jump(to: k.offset + new - k.height)
                return
            }
            guard follow, talk?.loaded == true, new > old else { return }
            end.go()
        }
        .onChange(of: follow) { holdTop() }
        .onChange(of: window) { holdTop() }
        .staysAbove(follow && talk?.loaded == true, $position, led: led ? end : nil)
        .overlay(alignment: .topTrailing) { AloudPill() }
        .safeAreaInset(edge: .bottom, spacing: 0) {
            // One place to write to the agent, the task's page, where its answers are too (the user, Dec 25).
            if let t = todo, t.status != .cancelled { writeButton }
        }
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .background(Theme.ground)
        .taskLinks(chat)
        .environment(\.siteTask, SiteTask(chat: chat.id, task: id))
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
            } else {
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
            Text(todo?.name ?? tr("Task's chat", "Чат задачи")).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
            HStack(spacing: 4) {
                if let t = todo {
                    Image(systemName: t.standing.icon).font(.ui(9, .semibold)).accessibilityHidden(true)
                    Text(t.stateName(later: t.isLater)).font(.ui(11, .medium))
                    if chat.together(t) > 1 {
                        Text(tr("+\(chat.together(t) - 1) more", "+ ещё \(chat.together(t) - 1)")).font(.ui(11)).foregroundStyle(Theme.muted)
                            .accessibilityIdentifier("session.more")
                    }
                    if let k = t.key {
                        Text("·").font(.ui(11)).foregroundStyle(Theme.muted)
                        TaskKey.label(k, size: 11.5)
                    }
                } else {
                    Text(tr("Task's chat", "Чат задачи")).font(.ui(11)).foregroundStyle(Theme.muted)
                }
            }
            .foregroundStyle(todo?.standing.color ?? Theme.muted)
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

    private var writeButton: some View {
        Button(action: openTask) {
            HStack(spacing: 8) {
                Image(systemName: "bubble.left").font(.ui(15, .semibold)).foregroundStyle(Theme.violet)
                Text(tr("Write to \(todo?.agent ?? "")", "Написать \(todo?.agent ?? "")")).font(.ui(16, .medium)).foregroundStyle(Theme.text)
            }
            .padding(.horizontal, 20).frame(height: 46)
            .background(Theme.raised, in: Capsule())
            .overlay(Capsule().strokeBorder(Theme.line))
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityHint(tr("Opens the task's page", "Откроет страницу задачи"))
        .accessibilityIdentifier("session.write")
        .padding(.vertical, 10)
        .frame(maxWidth: .infinity)
    }

    private var replyBox: String? { todo.map(chat.writes) == true ? Composer.draftKey(chat.store?.mac?.id, "task:" + id) : nil }

    private func openTask() {
        Haptics.tap()
        hideKeyboard()
        toTask()
    }

    private var menu: some View {
        Menu {
            Button(tr("About the task", "О задаче"), systemImage: "info.circle", action: openTask)
            if todo?.running == true, talk?.state.busy == true || todo?.merge == "waits" {
                Button(todo.map(chat.stopTitle) ?? "", systemImage: "stop.fill") { talk?.interrupt() }
            }
            if let k = todo?.key {
                Button(tr("Copy number", "Копировать номер"), systemImage: "number") { UIPasteboard.general.string = k; Haptics.done() }
            }
        } label: {
            Image(systemName: "ellipsis").font(.ui(16, .semibold)).foregroundStyle(Theme.text)
        }
        .accessibilityLabel(tr("More", "Ещё"))
    }

    private func firstShown(_ all: [ItemBox]) -> Int {
        let n = max(0, all.count - window)
        return top.flatMap { t in all.firstIndex { $0.id == t } }.map { min($0, n) } ?? n
    }

    /// While you read above, a new item at the end doesn't take the first one laid out away.
    private func holdTop() {
        guard !follow, let all = talk?.visible, !all.isEmpty else { top = nil; return }
        top = all[firstShown(all)].id
    }

    private func jump(to y: CGFloat) {
        var t = Transaction()
        t.disablesAnimations = true
        withTransaction(t) { position.scrollTo(y: y) }
    }

    /// A page more above: of what's here, or, when all of that is shown, from the computer first. So all of it goes in at once,
    /// and what's on screen is moved back once.
    private func showEarlier(_ talk: ChatModel) {
        let all = talk.visible, first = firstShown(all)
        guard !loadingEarlier, !all.isEmpty else { return }
        let anchor = all[first].id
        follow = false
        Task { @MainActor in
            if first == 0 {
                loadingEarlier = true
                await talk.loadEarlier()
                loadingEarlier = false
            }
            let all = talk.visible
            guard let i = all.firstIndex(where: { $0.id == anchor }), i > 0 else { return } // nothing came
            keep = (geo.offset, geo.height)
            window = all.count - i + ChatView.page
        }
    }

    @ViewBuilder private func items(_ talk: ChatModel) -> some View {
        let all = talk.visible
        let list = Array(all[firstShown(all)...])
        if all.isEmpty, !talk.state.busy {
            Text(tr("The conversation isn't in the project's chat any more.", "В чате проекта этого разговора больше нет."))
                .font(.ui(15)).foregroundStyle(Theme.faint)
                .frame(maxWidth: .infinity).padding(.top, 60)
        }
        if all.count > list.count || talk.earlier > 0 {
            Button { showEarlier(talk) } label: {
                Text(tr("Show earlier", "Показать раньше")).font(.ui(14, .medium)).foregroundStyle(Theme.muted)
                    .padding(.horizontal, 16).padding(.vertical, 8)
                    .background(Theme.surface, in: Capsule())
            }
            .buttonStyle(.plain)
            .frame(maxWidth: .infinity)
            .padding(.bottom, 20)
        }
        let stamps = Array(TimeStamp.marks(all.map(\.item)).suffix(list.count))
        ForEach(Array(list.enumerated()), id: \.element.id) { i, box in
            ColumnRow {
                VStack(alignment: .leading, spacing: 0) {
                    if let day = stamps[i].day {
                        TimeStamp(date: day).padding(.top, i > 0 ? 12 : 0).padding(.bottom, 14)
                    }
                    if box.item.kind == "fresh" { again(box.item) } else {
                        ItemRow(box: box, chat: talk)
                            .environment(\.taskMarkdown, box.item.kind == "user" && todo?.isMarkdown == true ? todo?.text : nil)
                            .taskFiles(chat, id, in: todo?.text ?? "") // from the task's text; answers have their own
                    }
                }
            }
            .padding(.top, ChatView.spacing(before: box, prev: i > 0 ? list[i - 1] : nil))
            .onHeightChange(in: Self.column) { end, by in
                // A picture above came from the computer: what you read below it stays in place.
                guard !follow, keep == nil, let to = geo.grew(end, by: by) else { return }
                jump(to: to)
            }
        }
        if talk.state.busy { WorkingLine(state: talk.state).padding(.top, 14) }
        BackgroundLines(chat: talk)
    }

    /// Where the task was taken up again, other work between.
    private func again(_ it: Item) -> some View {
        HStack(spacing: 10) {
            Theme.line.frame(height: 1)
            Text(tr("Taken up again", "Снова в работе") + (it.ts.map { ", " + TimeStamp.clock($0) } ?? "")).font(.ui(12.5)).foregroundStyle(Theme.faint).fixedSize()
            Theme.line.frame(height: 1)
        }
        .padding(.top, 12)
    }
}
