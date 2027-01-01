import SwiftUI

/// The chat's tasks by its composer: "3 tasks" opens the tasks' screen (backend/todos.go). New
/// ones come from the chat alone (the user, Dec 24). "+ Task" beside the count went on Dec 24, it opened the same. Was a tab of the box while "+ Task" turned the box
/// into a task (Dec 23); with that gone the tab no longer fit. Of a capsule over the box, a round
/// button in it by the microphone and a quiet line of words, the user picked the capsule.
struct TasksLine: View {
    /// None: the chat has no tasks (a topic).
    let todos: [Todo]?
    /// How many of this project's questions wait, and the way to them (the user, Dec 27: "a little button «questions»").
    var questions = 0
    var ask: () -> Void = {}
    /// To the project's files; nil: there are none to show (a topic, an older server).
    var files: (() -> Void)?
    let open: () -> Void

    private func words(_ t: [Todo]) -> String { t.isEmpty ? tr("Tasks", "Задачи") : tr(t.count == 1 ? "1 task" : "\(t.count) tasks", many(t.count, "задача", "задачи", "задач")) }

    var body: some View {
        if todos != nil || questions > 0 || files != nil {
            HStack(spacing: 8) {
                // At the box's other end: it isn't about work. With questions waiting it's its icon only: there's no room on a phone.
                if let files {
                    Button { Haptics.tap(); files() } label: {
                        // No ViewThatFits here (docs/chat-ui.md): since it came the app froze for good inside the chat's layout (hgm-gc4zcs).
                        pill {
                            folder
                            if questions == 0 { Text(tr("Files", "Файлы")).foregroundStyle(Theme.text.opacity(0.9)) }
                        }
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(tr("The project's files", "Файлы проекта"))
                    .accessibilityIdentifier("files.open")
                }
                Spacer(minLength: 0)
                if questions > 0 {
                    Button { Haptics.tap(); ask() } label: {
                        pill {
                            Image(systemName: "questionmark.bubble").foregroundStyle(Theme.attention)
                            Text(tr("Questions", "Вопросы")).foregroundStyle(Theme.text.opacity(0.9))
                            Text("\(questions)").font(.ui(14, .bold).monospacedDigit()).foregroundStyle(Theme.attention).contentTransition(.numericText())
                        }
                    }
                    .buttonStyle(.plain)
                    .transition(.opacity)
                    .accessibilityLabel(tr("Questions: \(questions)", "Вопросы: \(questions)"))
                    .accessibilityIdentifier("questions.open")
                    .layoutPriority(1)
                }
                if let todos { // without open ones it stays, as the way to the list and the finished ones
                    Button { Haptics.tap(); open() } label: {
                        pill {
                            icon(todos)
                            Text(words(todos)).foregroundStyle(Theme.text.opacity(0.9)).contentTransition(.numericText())
                        }
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(words(todos))
                    .accessibilityIdentifier("tasks.open")
                    .layoutPriority(1)
                }
            }
            .padding(.bottom, 8)
            .animation(.snappy(duration: 0.25), value: todos?.count)
            .animation(.snappy(duration: 0.25), value: questions)
            .geometryGroup()
        }
    }

    private var folder: some View { Image(systemName: "folder").foregroundStyle(Theme.violet) }

    /// Mint while one is being done.
    @ViewBuilder private func icon(_ t: [Todo]) -> some View {
        Image(systemName: "checklist").foregroundStyle(t.contains { $0.status == .needsYou } ? Theme.attention : t.contains { $0.status == .running } ? Theme.accent : Theme.violet)
    }

    /// Capsules of their own, over the box's right end.
    private func pill<V: View>(@ViewBuilder _ what: () -> V) -> some View {
        HStack(spacing: 7) { what() }
            .lineLimit(1)
            .padding(.leading, 14).padding(.trailing, 15)
            .font(.ui(14, .medium).monospacedDigit())
            .frame(height: 34)
            .background(Theme.surface, in: Capsule())
            .overlay(Capsule().strokeBorder(Theme.line))
            .contentShape(Capsule())
    }
}

extension ChatModel {
    /// What the capsule counts: the project's tasks, or everybody's in the chat over all the projects.
    var countedTodos: [Todo] { meta.isPlanning ? store?.allTasks.map(\.todo).filter { $0.status != .done } ?? [] : todos }
}

/// The project's tasks: change their text, put them in order (press and drag), start one, delete.
struct TaskList: View {
    let chat: ChatModel
    /// Only this task's page, without the list: Back has to lead to where it was tapped (`TaskOver`).
    var task: String?
    /// That task's session, with the page a tap on its header away (the running task in the main list).
    var session = false
    /// Takes an error that came once this screen was closed (an answer from the page closes it at once);
    /// false while it's open: it's shown here.
    var late: (String) -> Bool = { _ in false }
    /// The task whose page is open.
    @State private var shown: String?
    /// The page over the session this screen began with.
    @State private var onPage = false
    /// From the list: the task whose session, shared with others, is open.
    @State private var talk: String?
    @State private var cancelling: Boxed<Todo>?
    /// Beside the list it has the bar of the other pages there, not a heading and a cross of its own.
    @Environment(\.leavePage) private var beside
    /// The third column: a task opens beside it, over the chat.
    @Environment(\.isTasksColumn) private var column
    private var aside = Beside()
    @Leaving private var dismiss
    @State private var error: String?

    private func open(_ id: String, session: Bool = false) {
        if column { SidePages.shared.open(TaskOver(chat: chat, task: id, session: session), fresh: true) } else if session { talk = id } else { shown = id }
    }

    private var auto: AutoMode? { chat.meta.auto }
    private func canStart(_ t: Todo) -> Bool {
        t.status == .new && t.waits == nil && t.behind == nil && t.go != true && !t.answered
    }

    /// The ceiling for tasks is reached: why they stand, and till when.
    private func atCeiling(_ cap: Int, _ agent: String?, _ till: String) -> String {
        tr("Tasks have used the \(cap)% of the \(agent.map { $0 + " " } ?? "")limit you left them. They go on by themselves at \(till).",
           "Задачи дошли до вашего потолка: \(cap)% лимита\(agent.map { " " + $0 } ?? ""). Пойдут дальше сами: \(till).")
    }

    private var autoNote: String {
        if auto?.on == true, let p = auto?.pace, p.till == nil || (p.until ?? 0) / 1000 > Date().timeIntervalSince1970 { return p.words }
        if auto?.on == true, let u = auto?.until, u / 1000 > Date().timeIntervalSince1970 {
            let d = Date(timeIntervalSince1970: u / 1000)
            let day = Calendar.current.isDateInToday(d) ? "" : Language.shared.dates("dMMM").string(from: d) + ", ", at = day + TimeStamp.clock(d)
            if let cap = auto?.cap { return atCeiling(cap, nil, at) }
            if let left = auto?.spare {
                return tr("\(left)% of the agent's limit is left, kept for your chats. They go on by themselves at \(at).",
                          "Осталось \(left)% лимита агента, они для ваших чатов. Пойдут дальше сами: \(at).")
            }
            if auto?.jobs != nil { // else it may be another wait
                return tr("The agent's limit is used up. They go on by themselves at \(at).", "Лимит агента исчерпан. Пойдут дальше сами: \(at).")
            }
            return tr("Waiting until \(at), then they go on.", "Ждут до \(at), потом пойдут дальше.")
        }
        if auto?.on == true, let t = chat.todos.first(where: { $0.isLater && $0.laterTill != nil }), let till = t.laterTill { // it keeps its place, so no other is next
            guard let left = t.spare else { return tr("The agent's limit is used up. They go on by themselves at \(till).", "Лимит агента исчерпан. Пойдут дальше сами: \(till).") }
            if let cap = t.cap { return atCeiling(cap, t.agent, till) }
            return tr("\(left)% of the \(t.agent) limit is left, kept for your chats. Its tasks go on by themselves at \(till).",
                      "Осталось \(left)% лимита \(t.agent), они для ваших чатов. Его задачи пойдут дальше сами: \(till).")
        }
        if let b = auto?.behind { return tr("The next one waits for what runs in the chat: \(ServerText.show(b))", "Следующая ждёт того, что работает в чате: \(ServerText.show(b))") }
        if let h = auto?.held {
            return h.words + (h.for.isEmpty ? "" : tr(" To start one now, swipe it right.", " Чтобы начать задачу сейчас, смахните её вправо."))
        }
        if auto?.on == true {
            if (auto?.together ?? 1) > 1 { return tr("They start by themselves.", "Запускаются сами.") }
            return tr("They start by themselves, one after another.", "Запускаются сами, по одной.")
                + (auto?.jobs == nil ? "" : tr(" Those that change no files go beside them.", " Те, что не меняют файлы, идут рядом."))
        }
        if let w = auto?.why { return tr("Stopped: \(ServerText.show(w))", "Остановлены: \(ServerText.show(w))") }
        return tr("On hold. You start each one yourself.", "На паузе. Каждую запускаете вы.")
    }

    private var autoSwitch: some View {
        AutoSwitch(on: auto?.on == true, note: autoNote) { on in run { await chat.setAuto(on) } }
            .disabled(auto == nil && !chat.loaded) // not known yet, not off
            .padding(.vertical, 4).padding(.trailing, 2)
            .accessibilityIdentifier("tasks.auto")
    }

    /// A screen of its own on the phone (in a sheet, dragging a task to its place pulled the sheet
    /// down too), each task a page in it. No box to add one: that's done in the chat (the user, Dec 24).
    var body: some View {
        NavigationStack {
            if let task, session {
                TaskSessionView(chat: chat, id: task, alone: true, covered: onPage) { onPage = true }
                    .navigationDestination(isPresented: $onPage) { page(task, toSession: { onPage = false }).pushed(aside) }
            } else if let task {
                page(task)
            } else {
                list
                    .navigationDestination(item: $shown) { page($0).pushed(aside) }
                    .navigationDestination(item: $talk) { id in
                        TaskSessionView(chat: chat, id: id, covered: onPage) { onPage = true }
                            .navigationDestination(isPresented: $onPage) { page(id, toSession: { onPage = false }).pushed(aside) }
                            .pushed(aside)
                    }
                    .navigationTitle(tr("Tasks", "Задачи"))
                    .navigationBarTitleDisplayMode(.inline)
                    .modifier(ListBarBeside(on: beside != nil, column: column))
                    .onChange(of: SidePages.shared.column == chat.id, initial: true) { _, now in
                        guard now, beside != nil else { return }
                        SidePages.shared.listGoes(chat.id, task: (shown ?? talk).map { TaskOver(chat: chat, task: $0, session: shown == nil) })
                    }
            }
        }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
        .tint(Theme.accent)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
    }

    private func page(_ id: String, toSession: (() -> Void)? = nil) -> some View {
        TaskDetails(chat: chat, id: id, alone: task != nil && toSession == nil, toSession: toSession, canFollow: id != chat.todos.first { $0.status != .needsYou }?.id, canStart: chat.todos.first { $0.id == id }.map(canStart) ?? false,
                    toList: task == nil ? { (shown, talk, onPage) = (nil, nil, false) } : nil,
                    start: { run { await chat.startTodo(id) } }, run: run)
    }

    private var list: some View {
        List {
            let asksToSwipe = chat.todos.contains { canStart($0) && ($0.auto == false || auto?.on != true) }
            if beside == nil && !column || asksToSwipe { VStack(alignment: .leading, spacing: 6) { // empty, it was a row all the same
                if beside == nil, !column { HStack {
                    Text(tr("Tasks", "Задачи")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                    Spacer()
                    Button { dismiss() } label: {
                        Image(systemName: "xmark").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                            .frame(width: 38, height: 38).background(Theme.raised, in: Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(tr("Close", "Закрыть"))
                    .accessibilityIdentifier("tasks.close")
                } }
                if asksToSwipe {
                    Text(Self.howToStart)
                        .font(.ui(14)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            // A narrow window of the iPad has its own three buttons over the title.
            .padding(.top, beside == nil && !column && UIDevice.current.userInterfaceIdiom == .pad ? 32 : 8)
            .plainRow() }
            autoSwitch.plainRow()
            if auto?.atOnce != nil { AtOnce(chat: chat, open: { open($0) }).plainRow() }
            if let store = chat.store, store.schedules.contains(where: { $0.chat == chat.id }) { SchedulesRow(store: store, chat: chat.id).plainRow() }
            // All that wait for the chat's limit, and the chat with them.
            if let store = chat.store, chat.todos.contains(where: { $0.limit == true && $0.spare == nil && $0.chosen != true }), !store.moves(from: chat.meta.engine).isEmpty {
                VStack(alignment: .leading, spacing: 12) {
                    Text(tr("The \(chat.meta.agent) limit is used up. The chat and its tasks can go on with another agent, from where they are.", "Лимит \(chat.meta.agent) исчерпан. Чат и его задачи может продолжить другой агент, с того же места."))
                        .font(.ui(14)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
                    chat.continueOn(store)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .pageCard()
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("tasks.limit")
                .plainRow()
            }
            section(tr("Needs you", "Ждёт вас"), .needsYou)
            let works = Todo.works(chat.todos.filter { $0.standing == .running }, \.self)
            if !works.isEmpty {
                title(tr("In progress", "В работе"), .running, works.count).plainRow()
                ForEach(works, id: \.[0].id) { w in
                    if w.count == 1 { item(w[0]) } else {
                        SharedCard(tasks: w, later: w[0].isLater) { Haptics.tap(); open($0.id) } session: { Haptics.tap(); open(w[0].id, session: true) }
                            .openBeside(w.map(\.id), of: chat.id)
                            .plainRow()
                    }
                }
            }
            queue(Todo.Stage.waitingName, .waiting)
            queue(Todo.Stage.newName, .new)
            finished(Todo.Stage.reviewName, .review)
            finished(tr("Done", "Готово"), .done)
            finished(tr("Cancelled", "Отменены"), .cancelled)
        }
        .listStyle(.plain)
        .animation(.snappy, value: chat.todos)
        .animation(.snappy, value: chat.doneTodos)
        .cancelsTask($cancelling.unboxed()) { t, why in run { await chat.cancelTodo(t.id, why) } }
        .scrollContentBackground(.hidden)
        .padding(.top, beside == nil && !column ? 14 : 0)
        .ignoresSafeArea(.keyboard, edges: .bottom) // a page's keyboard, over it
        .pageGround()
        .overlay {
            if chat.todos.isEmpty && chat.doneTodos.isEmpty {
                if chat.loaded { empty } else if let store = chat.store { ChatComes(store: store).padding(.horizontal, 16) } else { ProgressView().tint(Theme.muted) }
            }
        }
    }

    private var empty: some View {
        VStack(spacing: 10) {
            Text(tr("No tasks", "Задач нет")).font(.ui(18, .semibold)).foregroundStyle(Theme.text)
            Text(whence).font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
        }
        .padding(32)
        .allowsHitTesting(false) // the Auto switch is under it
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("tasks.empty")
    }

    /// Where tasks come from: the chat files them (`tasksPart` on the Mac), and those of the chat over all projects go to theirs.
    private var whence: String {
        if chat.meta.isPlanning { return tr("From here, tasks go to the projects' own lists.", "Отсюда задачи уходят в списки самих проектов.") }
        switch chat.meta.engine {
        case .claude: return tr("Ask Claude for something in the chat, and it becomes a task here.", "Попросите о чём-нибудь Claude в чате, и здесь появится задача.")
        case .codex: return tr("Ask Codex for something in the chat, and it becomes a task here.", "Попросите о чём-нибудь Codex в чате, и здесь появится задача.")
        case .openCode: return tr("Ask OpenCode for something in the chat, and it becomes a task here.", "Попросите о чём-нибудь OpenCode в чате, и здесь появится задача.")
        case .antigravity: return tr("Ask Antigravity for something in the chat, and it becomes a task here.", "Попросите о чём-нибудь Antigravity в чате, и здесь появится задача.")
        }
    }

    /// Those the user can put in another order, each section within itself.
    @ViewBuilder private func queue(_ name: String, _ stage: Todo.Stage) -> some View {
        let list = chat.todos.filter { $0.standing == stage }
        if !list.isEmpty {
            title(name, stage, list.count).plainRow()
            // One that keeps its place in work isn't in the queue.
            ForEach(list.filter { $0.status != .new }) { item($0) }
            ForEach(list.filter { $0.status == .new }) { item($0) }
                .onMove { from, to in run { await chat.moveTodos(stage, from: from, to: to) } }
        }
    }

    @ViewBuilder private func section(_ name: String, _ status: Todo.Stage) -> some View {
        let list = chat.todos.filter { $0.standing == status }
        if !list.isEmpty {
            title(name, status, list.count).plainRow()
            ForEach(list) { item($0) }
        }
    }

    @ViewBuilder private func finished(_ name: String, _ status: Todo.Stage) -> some View {
        let list = chat.doneTodos.filter { $0.standing == status }
        if !list.isEmpty {
            title(name, status, list.count).plainRow()
            ForEach(list) { item($0) }
        }
    }

    private func title(_ name: String, _ s: Todo.Stage, _ n: Int) -> some View {
        Text("\(name) · \(n)").font(.ui(13.5, .medium).monospacedDigit())
            .foregroundStyle(s.color)
            .padding(.leading, 16).padding(.top, 8)
            .accessibilityIdentifier("tasks.section.\(name)")
    }

    private static var howToStart: String {
        #if targetEnvironment(macCatalyst)
        tr("To start one yourself, right-click it.", "Чтобы запустить самому, щёлкните правой кнопкой.")
        #else
        tr("To start one yourself, swipe it right.", "Чтобы запустить самому, смахните вправо.")
        #endif
    }

    private func item(_ t: Todo) -> some View {
        row(t)
            .plainRow()
            .swipeActions(edge: .leading) { begins(t) }
            .swipeActions(edge: .trailing) { ends(t) }
            #if targetEnvironment(macCatalyst)
            // A mouse can't swipe. Not on the iPad: a finger held there drags the task.
            .contextMenu { begins(t); cancels(t); Divider(); deletes(t) }
            #endif
    }

    @ViewBuilder private func begins(_ t: Todo) -> some View {
        if canStart(t) {
            Button(tr("Start", "Начать"), systemImage: "play.fill") { start(t) }.tint(Theme.violet)
        } else if t.status == .cancelled {
            Button(tr("Return to work", "Вернуть"), systemImage: "arrow.uturn.backward") { run { await chat.restoreTodo(t.id) } }.tint(Theme.violet)
        }
    }

    @ViewBuilder private func ends(_ t: Todo) -> some View { deletes(t); cancels(t) }

    @ViewBuilder private func deletes(_ t: Todo) -> some View {
        if t.running != true {
            Button(tr("Delete", "Удалить"), systemImage: "trash", role: .destructive) { run { await chat.deleteTodo(t.id) } }
        }
    }

    @ViewBuilder private func cancels(_ t: Todo) -> some View {
        if chat.store?.cancelsTasks == true, t.canCancel {
            Button(tr("Cancel", "Отменить"), systemImage: "xmark") { cancelling = Boxed(t) }.tint(Theme.faint)
        }
    }

    private func run(_ call: @escaping () async -> String?) {
        Task {
            guard let e = await call() else { return }
            // Offline it fails at once, with the screen still on its way out: the chat can't show it yet.
            try? await Task.sleep(for: .milliseconds(600))
            if !late(e) { error = e }
        }
    }

    /// It's done in a session of its own, so the list stays: the card shows how it goes.
    private func start(_ t: Todo) { run { await chat.startTodo(t.id) } }

    /// A tap opens it. Starting one alone is a swipe, or in its page's menu.
    private func row(_ t: Todo) -> some View {
        TaskCard(task: t, grip: t.status == .new, later: t.isLater)
            .openBeside([t.id], of: chat.id)
            .onTapGesture { Haptics.tap(); open(t.id) }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("task.row")
    }
}

/// Auto, the project's and a task's own. The name stays and the note under it says what happens now: with only
/// "Waits for you to start it" as the label, it read as if waiting had to be turned on (the user, Dec 23).
struct AutoSwitch: View {
    var title = tr("Auto-start", "Автозапуск")
    let on: Bool
    let note: String
    let set: (Bool) -> Void

    var body: some View {
        Toggle(isOn: Binding(get: { on }, set: set)) {
            VStack(alignment: .leading, spacing: 2) {
                Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Text(note).font(.ui(13)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
        .toggleStyle(.switch)
        .tint(Theme.accent.opacity(0.7))
    }
}

private extension View {
    func plainRow() -> some View {
        frame(maxWidth: .infinity, alignment: .leading).readable().listRowBackground(Color.clear)
            .listRowSeparator(.hidden)
            .listRowInsets(EdgeInsets(top: 5, leading: 18, bottom: 5, trailing: 18))
    }
}

/// A task opened from the list: its whole text and what can be done with it.
private struct TaskDetails: View {
    let chat: ChatModel
    let id: String
    /// Without the list under it: Back closes the screen.
    let alone: Bool
    /// Opened from the task's session: back to it, not another one over the page.
    let toSession: (() -> Void)?
    /// Not the first one: "continues the previous one" is for those that start by themselves.
    let canFollow: Bool
    let canStart: Bool
    /// Back to the project's list, if it's under this page; else a tap on the project's name opens it over the page.
    let toList: (() -> Void)?
    let start: () -> Void
    let run: (@escaping () async -> String?) -> Void
    @Leaving private var dismiss
    @State private var inSession = false
    /// What it changed, asked for as the page opens (TaskChangesPage.swift).
    @State private var changes: TaskChanges?
    @State private var inChanges = false
    /// The project's tasks, over the page.
    @State private var projectTasks: TaskOver?
    private var aside = Beside()
    /// Files are on their way: the page stays till they're there.
    @State private var sending = false
    /// The panel of who does it.
    @State private var choosing = false
    /// The panel of how it's done.
    @State private var ways = false
    /// The panel of taking its changes out of the project, or back.
    @State private var undoing = false
    @State private var inReview = false
    @State private var connecting: Engine?
    /// Why there's nothing to show.
    @State private var missing: String?
    @State private var question = QuestionPlace.seen
    /// Something was sent from here, and isn't on the page yet.
    @State private var said = false
    @State private var cancelling: Boxed<Todo>?
    /// As the computer tells them, whole.
    @State private var fetched: [Comment] = []

    /// What has come since they were fetched is in the task itself.
    private func comments(_ t: Todo) -> [Comment] {
        let own = t.ownComments
        return fetched.isEmpty ? own : fetched + own.dropFirst(fetched.count)
    }

    /// The report or the question that stands on top.
    private func above(_ t: Todo) -> String? {
        guard t.status == .needsYou || t.status == .done else { return nil }
        return comments(t).last { ["ask", "report", "failed"].contains($0.kind) }?.id
    }

    private var talks: Bool { chat.store?.talksOnTasks == true }

    init(chat: ChatModel, id: String, alone: Bool, toSession: (() -> Void)?, canFollow: Bool, canStart: Bool, toList: (() -> Void)?,
         start: @escaping () -> Void, run: @escaping (@escaping () async -> String?) -> Void) {
        self.chat = chat
        self.id = id
        self.alone = alone
        self.toSession = toSession
        self.canFollow = canFollow
        self.canStart = canStart
        self.toList = toList
        self.start = start
        self.run = run
    }

    /// As it is now: gone once it's done.
    private var todo: Todo? { chat.todo(id) }
    private var locked: Bool { todo?.running == true || apart }
    /// Not in the chat's lists and not finished: found by its key while the chat is still loading, or it
    /// left the list for the conversation long ago. Only to read.
    private var apart: Bool { todo?.done == nil && !chat.todos.contains { $0.id == id } }

    var body: some View {
        ScrollViewReader { scroll in page(scroll) }
    }

    /// In parts, each a view of its own to SwiftUI (Part.swift): the page as one took nearly all the stack an iPhone has. Something new here goes into one, or is one.
    private func page(_ scroll: ScrollViewProxy) -> some View {
        Part { titled(scroll) }
        .panel(isPresented: $ways, width: 560) { TaskWays(chat: chat, id: id, canFollow: canFollow) }
        .panel(isPresented: $undoing, width: 560) { UndoPanel(chat: chat, id: id) }
        .panel(isPresented: $inReview, width: 560) { ReviewPanel(chat: chat, id: id) }
        .cancelsTask($cancelling.unboxed()) { t, why in hideKeyboard(); run { await chat.cancelTodo(t.id, why) } }
        .navigationDestination(isPresented: $inSession) { TaskSessionView(chat: chat, id: id) { inSession = false }.pushed(aside) }
        .navigationDestination(isPresented: $inChanges) { if let changes { TaskChangesPage(changes: changes, task: todo, chat: chat).pushed(aside) } }
        .task(id: Committed(parts: todo?.work?.parts, online: chat.store?.connection == .online, shows: chat.store?.showsChanges == true)) {
            guard let store = chat.store, store.showsChanges, todo?.work?.parts?.isEmpty == false else { return }
            let c = changes ?? TaskChanges(chat: chat.id, task: id, store: store)
            changes = c
            await c.load()
            #if DEBUG
            if UserDefaults.standard.string(forKey: "demoChanges") != nil, c.count > 0 { inChanges = true } // -demoChanges *|<path>, for the Mac, where tests can't click
            if UserDefaults.standard.bool(forKey: "demoUndo") { undoing = true } // -demoUndo YES, there too
            #endif
        }
        .onChange(of: todo == nil) { _, gone in if gone { dismiss() } }
    }

    private func titled(_ scroll: ScrollViewProxy) -> some View {
        Part { withBox(scroll) }
        .pageGround()
        .navigationBarTitleDisplayMode(.inline)
        .toolbar { bar }
        .edgeBack(alone)
        .taskLinks(chat, current: id)
        .environment(\.siteTask, SiteTask(chat: chat.id, task: id))
        .taskOver($projectTasks)
    }

    private func withBox(_ scroll: ScrollViewProxy) -> some View {
        Part { words(scroll) }
        .safeAreaInset(edge: .bottom, spacing: 0) { Part { box(scroll) } }
        .ignoresSafeArea(.keyboard, edges: .bottom) // the box follows the keyboard itself
    }

    @ViewBuilder private func box(_ scroll: ScrollViewProxy) -> some View {
        if changeable {
            changeButton
        } else if todo?.status == .cancelled {
            restoreButton
        } else if let t = todo, writes {
            // The chat's own box, whole: to its agent, whatever the task's state.
            Composer(project: chat.meta.project, agent: chat.engine(ofTask: id), chatID: chat.id, busy: false, onSend: { answer($0, Enclosed(images: $1, files: $2, secrets: $3), talk: true) },
                     covered: inSession,
                     draftID: "task:" + id,
                     placeholderText: sending ? tr("Sending…", "Отправляется…") : talks ? tr("Write a comment", "Написать комментарий") : t.status == .done || t.failed == true ? tr("Something to add", "Что добавить")
                         : t.status == .needsYou ? tr("Your answer", "Ваш ответ") : tr("Tell \(t.agent)", "Сказать \(t.agent)"))
                .disabled(sending)
                .readable()
                // Over the page, not a part of the inset: it changed what's seen, and so hid and showed itself.
                .overlay(alignment: .top) {
                    if t.status == .needsYou, t.failed != true, question != .seen {
                        ToQuestion(place: question) { hideKeyboard(); withAnimation(.smooth(duration: 0.4)) { scroll.scrollTo("question", anchor: .center) } }
                            .transition(.opacity)
                    }
                }
                .animation(.snappy(duration: 0.2), value: question)
        }
    }

    private func words(_ scroll: ScrollViewProxy) -> some View {
        ScrollView {
            if let t = todo {
                VStack(alignment: .leading, spacing: 18) {
                    Part { head(t) }
                    Part { if t.continues != nil || t.follows == true { ContinuesRow(task: t) } }
                    Part { assignment(t) }
                    Part { place(t) }.id("place")
                    Part { if let store = chat.store, let m = t.model {
                        if t.limit == true || t.pace != nil, !apart { limited(t, store) }
                        // One that failed too: its limit or its money may be what's wrong. One being done goes over from where it is.
                        if t.status == .new || t.failed == true || t.running == true && store.moves != nil, !apart { doer(t, m, store) }
                    } }
                    Part { if let keys = t.with, !keys.isEmpty { TogetherTasks(chat: chat, keys: keys) } }
                    Part { if !t.isParked, !(t.status == .new && t.asker != nil) { LinkedTasks(task: t) } }
                    Part { TaskCommits(task: t) }
                    Part { CommentsFeed(comments: comments(t), chat: chat, task: t, above: above(t), answering: t.talking != nil ? Author(kind: "agent", engine: t.doer.tag) : nil, open: t.status == .needsYou) }
                }
                .animation(.snappy, value: Boxed(t))
                .padding(.horizontal, 22)
                .padding(.top, 12)
                .padding(.bottom, 20)
                .frame(maxWidth: .infinity, alignment: .leading)
                .readable()
            } else {
                // Opened over the list, its chat is still on the way: the card's head meanwhile.
                VStack(alignment: .leading, spacing: 18) {
                    Part { if let row { head(row) } }
                    if let missing {
                        Text(missing).font(.ui(15)).foregroundStyle(Theme.muted)
                            .accessibilityIdentifier("task.missing")
                    } else {
                        ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.top, 30)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 22)
                .padding(.top, 12)
                .readable()
            }
        }
        .environment(\.replyBox, writes ? boxKey : nil)
        .task(id: chat.loaded) { await find() }
        // Outside the fields and buttons (theirs come first), a tap puts the keyboard away.
        .simultaneousGesture(TapGesture().onEnded { hideKeyboard() }) // not .onTapGesture: the system's Paste on a card gets no touch under it
        .scrollDismissesKeyboard(.immediately)
        // What was just said comes to the top, with the answer under it.
        .onChange(of: todo.flatMap { t in comments(t).last { $0.isTalk }?.id }) { _, id in
            guard let id, said, let t = todo else { return } // else it has only now loaded: it opens from the top
            if comments(t).last(where: { $0.isTalk })?.by.kind != "user" { said = false }
            withAnimation(.smooth(duration: 0.4)) { scroll.scrollTo("comment-" + id, anchor: said ? .center : .top) }
        }
        .task(id: Seen(count: (todo?.events?.count ?? 0) + (todo?.thread?.count ?? 0), last: max(todo?.events?.last?.at ?? 0, todo?.thread?.last?.at ?? 0), online: chat.store?.connection == .online)) {
            guard let store = chat.store, store.inbox != nil, todo != nil, let c = try? await store.comments(chat: chat.id, todo: id) else { return }
            fetched = c
        }
    }

    private struct Committed: Equatable { let parts: [TaskWork.Part]?, online: Bool
        /// The server's version comes a moment after the connection.
        let shows: Bool
    }

    /// As all projects' list or the history has it: clipped.
    private var row: Todo? { chat.store?.allTasks.first { $0.todo.id == id }?.todo ?? chat.rows[id] }

    /// The chat has only its last finished tasks: an older one comes from the Mac by its key.
    private func find() async {
        guard chat.loaded, todo == nil, let store = chat.store else { return }
        guard let key = row?.key else { missing = tr("This task was deleted.", "Эту задачу удалили."); return }
        do {
            if let t = try await store.findTask(key) { chat.found[id] = t.todo } else { missing = tr("This task was deleted.", "Эту задачу удалили.") }
        } catch {
            if !Task.isCancelled { missing = tr("Couldn't open it: \(error.localizedDescription)", "Не удалось открыть: \(error.localizedDescription)") }
        }
    }

    private func later(_ t: Todo) -> Bool { t.isLater }

    /// The card's title and quiet line, larger; no colored edge (the user, hgm-r4ft4u): the state's badge has its color.
    private func head(_ t: Todo) -> some View {
        VStack(alignment: .leading, spacing: 7) {
            if let name = projectName { projectLine(name) }
            if let title = t.title {
                LinkedText(title, size: 21, weight: .semibold).foregroundStyle(Theme.text)
                    .fixedSize(horizontal: false, vertical: true)
            }
            TaskMeta(task: t, later: later(t), copies: true)
            // What's set in the ••• menu, or by the chat that filed it, is to be seen without opening the menu.
            if t.readonly == true {
                Label(Todo.readOnlyName, systemImage: "eye").font(.ui(13)).foregroundStyle(Theme.muted)
                    .accessibilityIdentifier("task.readonly")
            } else if t.alone == true, !apart, TaskWays.goesAlone(t, chat) {
                Label(Todo.aloneName, systemImage: "square.dashed").font(.ui(13)).foregroundStyle(Theme.muted)
                    .accessibilityIdentifier("task.alone")
            }
            if !t.runsLong { BackgroundNote(task: t) } // those have their place below, with the output
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .fixedSize(horizontal: false, vertical: true)
    }

    /// Always, wherever the page was opened from (the user, hgm-xxqya4: "which project does it belong to?"); not where there's only one project.
    private var projectName: String? {
        chat.meta.isPlanning ? nil : chat.store?.among(chat.meta.project)
    }

    /// As over the card's title, in the size it has on a question's page (EntryPage); a tap leads to the project's tasks.
    @ViewBuilder private func projectLine(_ name: String) -> some View {
        if SidePages.shared.column == chat.id { // they're beside it already
            Text(name).font(.ui(15, .semibold)).foregroundStyle(Theme.violet).lineLimit(1).accessibilityIdentifier("task.project")
        } else { projectButton(name) }
    }

    private func projectButton(_ name: String) -> some View {
        Button {
            Haptics.tap()
            hideKeyboard()
            if let toList { toList() } else { projectTasks = TaskOver(chat: chat) }
        } label: {
            HStack(spacing: 5) {
                Text(name).font(.ui(15, .semibold)).foregroundStyle(Theme.violet).lineLimit(1)
                Image(systemName: "chevron.right").font(.ui(10.5, .semibold)).foregroundStyle(Theme.faint)
            }
            .contentShape(Rectangle().inset(by: -8)) // a finger's height, nothing moves for it
        }
        .buttonStyle(.plain)
        .accessibilityHint(tr("Opens the project's tasks", "Открывает задачи проекта"))
        .accessibilityIdentifier("task.project")
    }

    private var heldNote: String {
        guard let h = chat.meta.auto?.held else { return "" }
        return h.words + (h.for.isEmpty || !canStart ? "" : tr(" You can start this one now from the ••• menu.", " Эту можно начать сейчас из меню •••."))
    }

    /// With the reason, where fewer go than the user set; not for one that goes beside them, nor for the one it's about.
    private var inTurn: String {
        let turn = tr("Starts by itself, in its turn.", "Начнётся сама, в свою очередь.")
        guard let a = chat.meta.auto, a.few?.task != id, chat.todos.first(where: { $0.id == id })?.readonly != true,
              let few = a.fewWords(chat.todos) else { return turn }
        return turn + " " + few.replacingOccurrences(of: "-", with: "\u{2011}") // the key in one piece
    }

    /// The task's own switch.
    private func auto(_ on: Bool) -> some View {
        AutoSwitch(on: on, note: !on ? tr("You start it yourself.", "Запускаете её вы.") : chat.meta.auto?.held != nil ? heldNote : chat.meta.auto?.on == true ? inTurn
                   : tr("Starts by itself once auto-start is on for the project.", "Начнётся сама, когда в проекте включат автозапуск.")) { v in run { await chat.setTodoAuto(id, v) } }
        .pageCard()
        .accessibilityIdentifier("task.auto")
    }

    /// Its agent's limit ran out: another can go on from the same place, with this task alone.
    @ViewBuilder private func limited(_ t: Todo, _ store: AppStore) -> some View {
        let others = store.taskMoves(from: t.doer)
        VStack(alignment: .leading, spacing: 12) {
            VStack(alignment: .leading, spacing: 2) {
                Text(t.pace != nil ? tr("The \(t.agent) limit is spread evenly", "Лимит \(t.agent) тратится равномерно") : t.cap.map { tr("Tasks have reached \($0)% of the \(t.agent) limit", "Задачи дошли до \($0)% лимита \(t.agent)") }
                     ?? t.spare.map { tr("\($0)% of the \(t.agent) limit is left", "Осталось \($0)% лимита \(t.agent)") } ?? tr("The \(t.agent) limit is used up", "Лимит \(t.agent) исчерпан")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Text(t.spare != nil || t.pace != nil ? spared(t, others: !others.isEmpty) : t.running == true ? tr("It goes on by itself once the limit is back. Or another agent goes on now: the steps, the files and the conversation stay.", "Продолжится сама, когда лимит обновится. Или сейчас продолжит другой агент: шаги, файлы и разговор сохранятся.")
                     : tr("It starts by itself once the limit is back. Or another agent does it now.", "Начнётся сама, когда лимит обновится. Или сейчас её сделает другой агент."))
                    .font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            }
            if t.spare != nil || t.pace != nil, t.go != true {
                Button { Haptics.tap(); run { await chat.startTodo(id) } } label: {
                    Text(t.running == true ? tr("Go on now", "Продолжить сейчас") : tr("Start now", "Начать сейчас")).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                        .padding(.horizontal, 14).padding(.vertical, 9)
                        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                        .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.accent.opacity(0.45))) // as those of ContinueOn below
                        .contentShape(.rect(cornerRadius: 18, style: .continuous))
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("task.spare.go")
            }
            ContinueOn(moves: others, question: { chat.question(for: t, to: ModelPick($0.model)) }) { m in run { await chat.setTodoModel(id, m.model.isEmpty ? "default" : m.model) } }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .pageCard()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.limit")
    }

    /// Paused by the app with a little of the limit left: why, and till when.
    private func spared(_ t: Todo, others: Bool) -> String {
        let till = t.pausedTill.map { " (\($0))" } ?? ""
        if let p = t.pace { return p.words + (others ? tr(" Or another agent does it now.", " Или сейчас её сделает другой агент.") : "") }
        if t.cap != nil {
            return (t.running == true
                ? tr("That's the ceiling you set, the rest is for your chats. The task is paused where it was, and goes on by itself once the limit is back\(till) or you raise the ceiling.",
                     "Это ваш потолок, остальное для чатов. Задача на паузе и продолжится сама с того же места, когда лимит обновится\(till) или вы поднимете потолок.")
                : tr("That's the ceiling you set, the rest is for your chats. The task starts by itself once the limit is back or you raise the ceiling.",
                     "Это ваш потолок, остальное для чатов. Задача начнётся сама, когда лимит обновится или вы поднимете потолок."))
                + (others ? tr(" Or another agent does it now.", " Или сейчас её сделает другой агент.") : "")
        }
        return (t.running == true
            ? tr("It's kept for your chats, so the task is paused where it was. It goes on by itself once the limit is back\(till).", "Они для ваших чатов, поэтому задача стоит на паузе. Продолжится сама с того же места, когда лимит обновится\(till).")
            : tr("It's kept for your chats. The task starts by itself once the limit is back.", "Они для ваших чатов. Задача начнётся сама, когда лимит обновится."))
            + (others ? tr(" Or another agent does it now.", " Или сейчас её сделает другой агент.") : "")
    }

    /// Who does it, until it starts: the chat's model, unless another is named, by a word in the chat or here. One that was begun
    /// goes over with its conversation.
    private func doer(_ t: Todo, _ model: String, _ store: AppStore) -> some View {
        let byChat = store.startsOn != nil // a server that knows "the chat's"
        let pick = ModelPick(model, t.effort ?? "")
        let name = store.models.named(pick)
        // Which agent, where the model's name doesn't tell, and whose limit.
        let who = switch t.doer {
        case .codex: tr("Codex, on your ChatGPT plan", "Codex, по вашей подписке ChatGPT")
        case .openCode: tr("OpenCode, on your Go subscription", "OpenCode, по вашей подписке Go")
        case .antigravity: tr("Antigravity, on your Google account", "Antigravity, по вашему аккаунту Google")
        case .claude: tr("on your Claude plan", "по вашей подписке Claude")
        }
        let from = !byChat ? "" : (t.chosen == true ? tr("Picked for this task", "Выбрано для этой задачи") : tr("As in the chat", "Как в чате")) + (t.doer == .claude ? ", " : ": ")
        let note = (byChat ? from + who : who.prefix(1).uppercased() + who.dropFirst()) + fullStop
            + (t.running == true ? tr(" Another would go on from the same place.", " Другой продолжит с того же места.") : "")
        let title = Text(tr("Who does it", "Кто делает")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
        let value = Text(name).font(.ui(15, .medium)).foregroundStyle(Theme.accent)
        let chevron = Image(systemName: "chevron.right").font(.ui(11, .medium)).foregroundStyle(Theme.faint).accessibilityHidden(true)
        return Button { Haptics.tap(); choosing = true } label: {
            VStack(alignment: .leading, spacing: 4) {
                // The model beside the title; one too long for that has a line of its own, whole.
                ViewThatFits(in: .horizontal) {
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        title
                        Spacer(minLength: 12)
                        value
                        chevron
                    }
                    .lineLimit(1)
                    VStack(alignment: .leading, spacing: 2) {
                        HStack(alignment: .firstTextBaseline, spacing: 8) {
                            title
                            Spacer(minLength: 12)
                            chevron
                        }
                        value.multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
                    }
                }
                Text(note)
                    .font(.ui(13)).foregroundStyle(Theme.muted).multilineTextAlignment(.leading)
                    .fixedSize(horizontal: false, vertical: true)
                if t.doer == .antigravity {
                    Text(Engine.googleKeeps)
                        .font(.ui(13)).foregroundStyle(Theme.muted).multilineTextAlignment(.leading)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .pageCard()
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .connects($connecting, chat.store)
        .panel(isPresented: $choosing, width: 580, closes: false) {
            ModelSheet(store: store, now: byChat && t.chosen != true ? nil : pick, asChat: byChat ? chat.meta.engine.name + " · " + store.models.named(chat.pick) : nil, startsAt: t.doer,
                       ask: { chat.question(for: t, to: $0) }) { p in
                run { await chat.setTodoModel(id, p.map { $0.model.isEmpty ? "default" : $0.model } ?? "chat", p?.effort ?? "") }
            }
        }
        .accessibilityIdentifier("task.model")
        .accessibilityValue(name)
    }

    /// What was asked for, always here and never in place of anything: whole until the agent has written something, then its beginning.
    @ViewBuilder private func assignment(_ t: Todo) -> some View {
        if !t.text.isEmpty || t.attached != nil {
            VStack(alignment: .leading, spacing: 8) {
                if let a = t.ownComments.first(where: { $0.event?.kind == "added" }) {
                    AuthorLine(by: fetched.first { $0.id == a.id }?.by ?? a.by, here: chat.meta.name, at: a.date, what: tr("Set by:", "Поставил:"))
                }
                if !t.text.isEmpty {
                    Folded(text: t.plainText, size: 16.5, spacing: 3, folds: t.hasWords, id: "task.text") {
                        if t.isMarkdown {
                            markdown(t.text)
                        } else {
                            LinkedText(t.text, size: 16.5).lineSpacing(3).foregroundStyle(Theme.text)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                    }
                    .accessibilityElement(children: .contain)
                    .accessibilityIdentifier("task.text")
                }
                if let a = t.attached { Text(a).font(.ui(13)).foregroundStyle(Theme.muted) }
            }
        }
    }

    /// The agent's place: how it stands, or what it says. Read from top to bottom, its question last, then what was said about it.
    @ViewBuilder private func place(_ t: Todo) -> some View {
        // Only what stands now; what was said before and since is in the comments.
        let now = t.status == .needsYou || t.status == .done ? t.lines.last { $0.reports } ?? TalkLine(at: 0, kind: t.status == .done ? "done" : t.failed == true ? "failed" : "asked") : nil
        let working = t.status == .running && !later(t) && !t.waitsForRun && t.background?.isEmpty != false
        VStack(alignment: .leading, spacing: 14) {
            Part { PlaceHeading(task: t, working: working) }
            Part { if t.work?.session == true { TaskChatRow(task: t, working: working) { if let toSession { toSession() } else { inSession = true } } } }
            Part { if let parts = t.work?.parts, !parts.isEmpty, let changes, changes.parts == nil || changes.count > 0 {
                ChangesRow(changes: changes, commits: parts.reduce(0) { $0 + $1.commits.count + ($1.more ?? 0) }) { inChanges = true }
            } }
            Part { if t.status == .done { UndoneCard(task: t, open: { hideKeyboard(); undoing = true }, drop: { run { await chat.dropUndo(id) } }) } }
            Part { ReviewCard(task: t, project: chat.meta.project) { hideKeyboard(); inReview = true } }
            Part { if t.status == .running { going(t) } }
            Part { if t.runsLong { LongRuns(task: t, chat: chat) } }
            Part { if let lines = t.things, !lines.isEmpty { ThingLines(lines: lines) } }
            Part { if let now { report(t, now) } }
            Part { if t.made?.isEmpty == false { MadeThings(task: t) } }
            Part { if t.status == .new { waiting(t) } }
            Part { if t.status == .cancelled { CancelledWords(task: t) } }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    /// One being done: the last step. All of them are in the history.
    @ViewBuilder private func going(_ t: Todo) -> some View {
        if let s = t.lastStep {
            VStack(alignment: .leading, spacing: 4) {
                LinkedText(MD.plain(s.text), size: 16).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
                Text(TimeStamp.clock(s.date)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint)
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("task.now")
        } else {
            Text(tr("It has begun; its first step will show here.", "Начал; первый сделанный шаг появится здесь.")).font(.ui(15)).foregroundStyle(Theme.muted)
                .fixedSize(horizontal: false, vertical: true)
        }
    }

    /// One that waits for its turn.
    @ViewBuilder private func waiting(_ t: Todo) -> some View {
        if t.isParked || t.asker != nil { LinkedTasks(task: t) }
        if t.isParked {
        } else if t.toMerge {
            LinkedText(t.mergeLine, size: 15).foregroundStyle(Theme.muted)
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityIdentifier("task.toMerge")
        } else if t.answered || t.go == true || t.goesOn || t.stands == "busy" {
            Text(t.standsLine).font(.ui(15)).foregroundStyle(Theme.muted)
                .fixedSize(horizontal: false, vertical: true)
        } else if !apart, let on = t.auto {
            if let l = t.lost {
                LinkedText(tr("It was to continue \(l.key), “\(l.name)”, which was cancelled, so it doesn't start by itself. Start it if it makes sense alone, or cancel it too.",
                              "Она должна была продолжить \(l.key) «\(l.name)», а ту отменили, поэтому сама она не начнётся. Запустите её, если она нужна и без той, или тоже отмените."), size: 15).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("task.lost")
            }
            auto(on)
        }
    }

    /// As answers in the chat look, the files it links and its pictures coming from the Mac.
    private func markdown(_ s: String) -> some View {
        MarkdownView(text: s)
            .taskFiles(chat, id, in: s)
            .accessibilityElement(children: .contain)
    }

    /// It waits, so its text can still be changed. Not in the chat over all projects, which knows nothing of tasks.
    private var changeable: Bool { todo.map(chat.changes) ?? false }
    /// There's a box to write to its agent.
    private var writes: Bool { todo.map(chat.writes) ?? false }

    /// Where the box is on the other pages. The text isn't changed by hand but by the project's chat (the user,
    /// Dec 24): this opens it with the task's number in its box, and they say there what to change.
    private var changeButton: some View {
        Button(action: change) {
            HStack(spacing: 8) {
                Image(systemName: "pencil").font(.ui(15, .semibold)).foregroundStyle(Theme.violet)
                Text(tr("Change", "Изменить")).font(.ui(16, .medium)).foregroundStyle(Theme.text)
            }
            .padding(.horizontal, 20).frame(height: 46)
            .background(Theme.raised, in: Capsule())
            .overlay(Capsule().strokeBorder(Theme.line))
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityHint(tr("Opens the project's chat, to say what to change", "Откроет чат проекта, чтобы сказать, что изменить"))
        .accessibilityIdentifier("task.change")
        .padding(.vertical, 10)
        .frame(maxWidth: .infinity)
    }

    /// A cancelled one is closed: nothing is said to its agent till it's wanted again.
    @ViewBuilder private var restoreButton: some View {
        if chat.store?.cancelsTasks == true {
            Button { run { await chat.restoreTodo(id) } } label: {
                HStack(spacing: 8) {
                    Image(systemName: "arrow.uturn.backward").font(.ui(15, .semibold)).foregroundStyle(Theme.violet)
                    Text(tr("Return to work", "Вернуть в работу")).font(.ui(16, .medium)).foregroundStyle(Theme.text)
                }
                .padding(.horizontal, 20).frame(height: 46)
                .background(Theme.raised, in: Capsule())
                .overlay(Capsule().strokeBorder(Theme.line))
                .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("task.restore")
            .padding(.vertical, 10)
            .frame(maxWidth: .infinity)
        }
    }

    private func change() {
        guard let key = todo?.key else { return }
        Haptics.tap()
        Push.shared.mention = (chat.id, key)
        Push.shared.opened = chat.id
    }

    @ToolbarContentBuilder private var bar: some ToolbarContent {
        if alone {
            ToolbarItem(placement: .topBarLeading) { CloseBack() }
        }
        if let t = todo { ToolbarItem(placement: .topBarTrailing) { Part { menu(t) } } }
    }

    /// It has to fit a small iPhone without scrolling (the user, Dec 29: "not all of it fits, there's a scroll"): each item in one line, no
    /// explanations and nothing the page has a button for. What needs a word of explanation is in `TaskWays`.
    private func menu(_ t: Todo) -> some View {
        Menu {
            if t.status == .new, !apart {
                if canStart {
                    Button(t.readonly != true && chat.todos.contains { $0.status == .running && $0.readonly != true } ? tr("Do it next", "Начать следом") : tr("Start now", "Начать сейчас"), systemImage: "play") { start() }
                    Divider()
                }
                if TaskWays.any(t, chat, canFollow) {
                    Button(tr("How to do it", "Как выполнять"), systemImage: "slider.horizontal.3") { hideKeyboard(); ways = true }
                }
            }
            if t.running == true, let room = t.room {
                Button(chat.stopTitle(t), systemImage: "stop.fill") { run { await chat.stopTodo(room: room) } }
            }
            if let k = t.key {
                Button(tr("Copy number", "Копировать номер"), systemImage: "number") { UIPasteboard.general.string = k; Haptics.done() }
            }
            if !t.text.isEmpty { // a selection ends at a block of code; this is all of it, as written
                Button(tr("Copy text", "Копировать текст"), systemImage: "doc.on.doc") { UIPasteboard.general.string = t.text; Haptics.done() }
            }
            if chat.store?.undoesTasks == true, t.canUndo {
                Divider()
                Button(Todo.undoName(back: t.isUndone), systemImage: t.isUndone ? "arrow.uturn.forward" : "arrow.uturn.backward") { hideKeyboard(); undoing = true }
            }
            if chat.store?.cancelsTasks == true, !apart, t.canCancel || !locked { Divider() }
            if chat.store?.cancelsTasks == true, !apart, t.canCancel {
                Button(tr("Cancel the task", "Отменить задачу"), systemImage: "xmark") { cancelling = Boxed(t) }
            }
            if !locked {
                if chat.store?.cancelsTasks != true || apart { Divider() }
                Button(tr("Delete", "Удалить"), systemImage: "trash", role: .destructive) {
                    dismiss()
                    run { await chat.deleteTodo(id) }
                }
            }
        } label: {
            Image(systemName: "ellipsis").font(.ui(16, .semibold)).foregroundStyle(Theme.text)
        }
        .accessibilityLabel(tr("More", "Ещё"))
        .accessibilityIdentifier("task.menu")
    }

    /// What the agent reported: the result, what broke, or what led to its question and the question itself with the ready
    /// answers. Not torn apart (the user, Dec 25: with the question on top "I read it and don't understand what it's about").
    @ViewBuilder private func report(_ t: Todo, _ l: TalkLine) -> some View {
        let out = chat.store?.setsUpAgents == true ? Engine(signedOut: t.signin, t.skipped) : nil
        let own = out.map { tr("\($0.signedOutWords). Once you sign in, the task goes on by itself.", "\($0.signedOutWords). После входа задача продолжится сама.") } ?? t.skippedWords ?? t.result
        let words = l.text.flatMap { $0.isEmpty ? nil : l.kind == "failed" ? ServerText.show($0) : $0 } ?? own ?? ""
        let asks = l.kind == "asked" && t.status == .needsYou ? t.questionWords.flatMap { words.hasSuffix($0) ? $0 : nil } : nil // answered, or another one was asked since: ordinary text
        VStack(alignment: .leading, spacing: 12) {
            if asks != nil, let e = chat.store?.inbox?.open.first(where: { $0.task == t.id }), let card = e.brief?.secret, card.asks {
                askedKey(e, card)
            } else if let asks {
                let rest = words.dropLast(asks.count).trimmingCharacters(in: .whitespacesAndNewlines)
                if !rest.isEmpty { MarkdownView(text: rest) }
                QuestionBlock(question: asks, replies: t.replies ?? [], entry: chat.store?.inbox?.open.first { $0.task == t.id }) { reply($0) }
                    .disabled(sending)
                    .id("question")
                    .onGeometryChange(for: QuestionPlace.self) { g in
                        guard let seen = g.bounds(of: .scrollView) else { return .seen }
                        return seen.maxY < min(60, g.size.height) ? .below : seen.minY > g.size.height - 30 ? .above : .seen
                    } action: { question = $0 }
                    .onDisappear { question = .seen }
                if t.thread == nil {
                    Text(how(t)).font(.ui(13.5)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                        .accessibilityIdentifier("task.how")
                }
            } else {
                MarkdownView(text: words)
                if t.failed == true { PayLink(at: t.pay) }
            }
            if t.status == .needsYou, let out, chat.store?.agent(out).state != .ready {
                Button { hideKeyboard(); connecting = out } label: { Text(tr("Sign in", "Войти")).frame(maxWidth: .infinity) }
                    .buttonStyle(AmberButton())
                    .accessibilityIdentifier("task.signin")
            } else if t.failed == true, !apart { goOnButton(t) }
        }
        .taskFiles(chat, id, in: words)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.words")
    }

    /// It waits for a key (SecretCards.swift).
    private func askedKey(_ e: InboxEntry, _ card: SecretOnCard) -> some View {
        VStack(alignment: .leading, spacing: 14) {
            if let why = e.brief?.happened { MarkdownView(text: why) }
            RichQuestion(text: e.asks)
            KeyForm(card: card, everywhere: e.project.isEmpty) { value, shared, id in
                await chat.store?.give(value, shared: shared, for: e.id, chat: e.chat, clientID: id)
            }
        }
        .id("question")
    }

    private func how(_ t: Todo) -> String {
        let ready = t.replies?.isEmpty == false
        if !talks { return ready ? tr("Tap an answer, or write your own below.", "Нажмите на ответ или напишите свой ниже.") : tr("Write your answer below.", "Напишите ответ ниже.") }
        return ready ? tr("Tap an answer, and the task goes on. To ask something first, write below.", "Нажмите на ответ, и задача пойдёт дальше. Чтобы сначала спросить, напишите ниже.")
            : tr("Write your answer below, or ask something first.", "Напишите ответ ниже или сначала спросите.")
    }

    /// Something broke, and nothing is asked: one tap takes the task up again, in its own session.
    private func goOnButton(_ t: Todo) -> some View {
        Button { hideKeyboard(); start() } label: {
            Label(tr("Continue", "Продолжить"), systemImage: "play.fill")
                .font(.ui(16, .semibold)).foregroundStyle(Theme.ground)
                .frame(maxWidth: .infinity).frame(height: 48)
                .background(Theme.aurora, in: Capsule())
                .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityHint(tr("\(t.agent) goes on from where it stopped", "\(t.agent) продолжит с того же места"))
        .accessibilityIdentifier("task.continue")
        .padding(.top, 4)
    }

    private var boxKey: String { Composer.draftKey(chat.store?.mac?.id, "task:" + id) }

    /// A ready answer. What's attached in the box goes with it, and the words there, which say what it is; the page
    /// closes, and it would be left behind. Words alone stay in the box, as in the chat.
    private func reply(_ s: String) {
        guard !Drafts.enclosed(boxKey).isEmpty else { return answer(s, Enclosed()) }
        let box = Drafts.take(boxKey)
        let words = box.text.trimmingCharacters(in: .whitespacesAndNewlines)
        answer(words.isEmpty ? s : s + "\n\n" + words, box.enclosed)
    }

    /// To the one being done at once; a ready answer sends the one that asked on, and its page closes; what's written is a talk, and
    /// the page stays for the answer.
    private func answer(_ words: String, _ with: Enclosed, talk: Bool = false) {
        let talk = talk && talks
        let closes = todo?.status != .running && !talk, key = boxKey
        said = true
        hideKeyboard()
        if with.files.isEmpty {
            if closes { dismiss() }
        } else {
            sending = true // a big one takes a while, and closed at once the page would look as if it was taken
        }
        run {
            let e = await Drafts.send(words, with, from: key) { await chat.answerTodo(id, words, with, talk: talk) }
            if sending {
                sending = false
                if e == nil, closes, !inSession { dismiss() }
            }
            if e != nil { said = false }
            return e
        }
    }
}

extension ChatModel {
    /// Not in the lists and not finished: only to read (`TaskDetails.apart`).
    private func isApart(_ t: Todo) -> Bool { t.done == nil && !todos.contains { $0.id == t.id } }

    /// The task waits, and its text can be changed.
    func changes(_ t: Todo) -> Bool { t.status == .new && !t.runsLong && t.running != true && !isApart(t) && t.key != nil && !meta.isPlanning }

    /// The task's page has a box to write to its agent.
    func writes(_ t: Todo) -> Bool {
        guard !changes(t), t.status != .cancelled, !isApart(t) else { return false }
        return (t.status != .new || store?.talksOnTasks == true && (t.thread != nil || t.runsLong)) && (t.running != true || t.room != nil)
    }
}

private struct Seen: Equatable { let count: Int, last: Double?, online: Bool }

/// Back on a screen with nothing under it: closes it. Beside the list a page that nothing there led to has a cross instead, and
/// the button that brings the hidden list back, as the chat's header has.
struct CloseBack: View {
    /// A list's, not a task's own: UI tests tell them apart.
    var list = false
    @Environment(\.leavePage) private var page
    @Environment(\.macSidebar) private var sidebar
    @Leaving private var dismiss

    var body: some View {
        let cross = page?.first == true
        HStack(spacing: 14) {
            if page != nil, let sidebar, sidebar.wrappedValue == .detailOnly {
                Button { withAnimation { sidebar.wrappedValue = .all } } label: {
                    Image(systemName: "sidebar.left").font(.ui(16, .medium)).foregroundStyle(Theme.text)
                }
                .keyboardShortcut("s", modifiers: [.command, .control])
                .accessibilityLabel(tr("Show the chat list", "Показать список чатов"))
            }
            Button { Haptics.tap(); hideKeyboard(); if let page { page.back() } else { dismiss() } } label: {
                Image(systemName: cross ? "xmark" : "chevron.backward").font(.ui(cross ? 15 : 16, .semibold)).foregroundStyle(Theme.text)
            }
            .keyboardShortcut(page == nil ? .cancelAction : nil) // beside the list: SidePagesView
            .accessibilityLabel(cross ? tr("Close", "Закрыть") : tr("Back", "Назад"))
            .accessibilityIdentifier(list ? "tasks.close" : "task.back")
        }
    }
}

/// The list's bar beside the chats; over the whole screen it has a heading of its own.
private struct ListBarBeside: ViewModifier {
    let on: Bool
    let column: Bool
    func body(content: Content) -> some View {
        if column { content.modifier(TasksColumnBar()) } else if on { content.toolbar { ToolbarItem(placement: .topBarLeading) { CloseBack(list: true) } } } else { content.toolbar(.hidden, for: .navigationBar) }
    }
}

/// The system's swipe back from the left edge, which a screen with nothing under it doesn't get. Its own edge: beside the list that isn't the window's.
private struct EdgeBack: ViewModifier {
    let on: Bool
    @Leaving private var dismiss

    func body(content: Content) -> some View {
        content.simultaneousGesture(DragGesture(minimumDistance: 15, coordinateSpace: .local).onEnded { g in
            if g.startLocation.x < 30, g.translation.width > 70, g.translation.width > abs(g.translation.height) * 1.5 { dismiss() }
        }, isEnabled: on)
    }
}

extension View {
    func edgeBack(_ on: Bool) -> some View { modifier(EdgeBack(on: on)) }
}
