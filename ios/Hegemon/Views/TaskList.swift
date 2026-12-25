import SwiftUI

/// The chat's tasks by its composer: "3 tasks" opens the tasks' screen (backend/todos.go). New
/// ones come from the chat alone (the user, Dec 24). "+ Task" beside the count went on Dec 24, it opened the same. Was a tab of the box while "+ Task" turned the box
/// into a task (Dec 23); with that gone the tab no longer fit. Of a capsule over the box, a round
/// button in it by the microphone and a quiet line of words, the user picked the capsule.
struct TasksLine: View {
    let todos: [Todo]
    let open: () -> Void

    /// Without open ones it stays, as the way to the list and the finished ones.
    private var words: String { todos.isEmpty ? tr("Tasks", "Задачи") : tr(todos.count == 1 ? "1 task" : "\(todos.count) tasks", many(todos.count, "задача", "задачи", "задач")) }
    private var needsYou: Bool { todos.contains { $0.status == .needsYou } }
    /// Mint while one is being done.
    private var iconColor: Color { needsYou ? Theme.attention : todos.contains { $0.status == .running } ? Theme.accent : Theme.violet }

    var body: some View {
        Button {
            Haptics.tap()
            open()
        } label: { pill }
        .buttonStyle(.plain)
        .animation(.snappy(duration: 0.25), value: todos.count)
        .accessibilityLabel(words)
        .accessibilityIdentifier("tasks.open")
        .geometryGroup()
    }

    @ViewBuilder private var icon: some View {
        if todos.contains(where: { $0.starting == true }) {
            ProgressView().controlSize(.mini).tint(Theme.accent)
        } else {
            Image(systemName: "checklist").foregroundStyle(iconColor)
        }
    }

    /// A capsule of its own, over the box's right end.
    private var pill: some View {
        HStack(spacing: 7) {
            icon
            Text(words).foregroundStyle(Theme.text.opacity(0.9)).contentTransition(.numericText())
        }
        .padding(.leading, 14).padding(.trailing, 15)
        .font(.ui(14, .medium).monospacedDigit())
        .frame(height: 34)
        .background(Theme.surface, in: Capsule())
        .overlay(Capsule().strokeBorder(Theme.line))
        .contentShape(Capsule())
        .frame(maxWidth: .infinity, alignment: .trailing)
        .padding(.bottom, 8)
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
    @Environment(\.dismiss) private var dismiss
    @State private var error: String?

    private var busy: Bool { chat.state.busy }
    private var auto: AutoMode? { chat.meta.auto }
    /// A server from before Dec 24 starts one only while Claude is idle; now it's simply the next.
    private func canStart(_ t: Todo) -> Bool {
        t.status == .new && t.waits == nil && (t.auto != nil ? t.go != true && !t.answered : !busy && auto?.now == nil)
    }

    private var autoNote: String {
        if auto?.on == true, let u = auto?.until, u / 1000 > Date().timeIntervalSince1970 {
            let d = Date(timeIntervalSince1970: u / 1000)
            let day = Calendar.current.isDateInToday(d) ? "" : Language.shared.dates("dMMM").string(from: d) + ", "
            if auto?.jobs != nil { // else it may be another wait
                return tr("The agent's limit is used up. They go on by themselves at \(day)\(TimeStamp.clock(d)).", "Лимит агента исчерпан. Пойдут дальше сами: \(day)\(TimeStamp.clock(d)).")
            }
            return tr("Waiting until \(day)\(TimeStamp.clock(d)), then they go on.", "Ждут до \(day)\(TimeStamp.clock(d)), потом пойдут дальше.")
        }
        if let b = auto?.behind { return tr("The next one waits for what runs in the chat: \(b)", "Следующая ждёт того, что работает в чате: \(ServerText.russian(b))") }
        if let h = auto?.held {
            return h.words + (h.for.isEmpty ? "" : tr(" To start one now, swipe it right.", " Чтобы начать задачу сейчас, смахните её вправо."))
        }
        if auto?.on == true {
            if (auto?.together ?? 1) > 1 { return tr("They start by themselves.", "Запускаются сами.") }
            return tr("They start by themselves, one after another.", "Запускаются сами, по одной.")
                + (auto?.jobs == nil ? "" : tr(" Those that change no files go beside them.", " Те, что не меняют файлы, идут рядом."))
        }
        if let w = auto?.why { return tr("Stopped: \(w)", "Остановлены: \(ServerText.russian(w))") }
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
                    .navigationDestination(isPresented: $onPage) { page(task, toSession: { onPage = false }) }
            } else if let task {
                page(task)
            } else {
                list
                    .navigationDestination(item: $shown) { page($0) }
                    .navigationDestination(item: $talk) { id in
                        TaskSessionView(chat: chat, id: id, covered: onPage) { onPage = true }
                            .navigationDestination(isPresented: $onPage) { page(id, toSession: { onPage = false }) }
                    }
                    .toolbar(.hidden, for: .navigationBar)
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
                    start: { run { await chat.startTodo(id) } }, run: run)
    }

    private var list: some View {
        List {
            VStack(alignment: .leading, spacing: 6) {
                HStack {
                    Text(tr("Tasks", "Задачи")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                    Spacer()
                    #if !targetEnvironment(macCatalyst)
                    Button { dismiss() } label: {
                        Image(systemName: "xmark").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                            .frame(width: 38, height: 38).background(Theme.raised, in: Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(tr("Close", "Закрыть"))
                    .accessibilityIdentifier("tasks.close")
                    #endif
                }
                if chat.todos.contains(where: { canStart($0) && ($0.auto == false || auto?.on != true) }) {
                    Text(tr("To start one yourself, swipe it right.", "Чтобы запустить самому, смахните вправо."))
                        .font(.ui(14)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            .padding(.top, 8)
            .plainRow()
            autoSwitch.plainRow()
            if auto?.two != nil { AtOnce(chat: chat, run: run, open: { shown = $0 }).plainRow() }
            // All that wait for the chat's limit, and the chat with them.
            if let store = chat.store, chat.todos.contains(where: { $0.limit == true && $0.chosen != true }), !store.moves(from: chat.meta.engine).isEmpty {
                VStack(alignment: .leading, spacing: 12) {
                    Text(tr("The \(chat.meta.agent) limit is used up. The chat and its tasks can go on with another agent, from where they are.", "Лимит \(chat.meta.agent) исчерпан. Чат и его задачи может продолжить другой агент, с того же места."))
                        .font(.ui(14)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
                    ContinueOn(moves: store.moves(from: chat.meta.engine), from: chat.side, lines: chat.switchLines) { chat.setModel(ModelPick($0.model)) }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .pageCard()
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("tasks.limit")
                .plainRow()
            }
            section(tr("Needs you", "Ждёт вас"), .needsYou)
            let works = Todo.works(chat.todos.filter { $0.status == .running }, \.self)
            if !works.isEmpty {
                title(tr("In progress", "В работе"), .running, works.count).plainRow()
                ForEach(works, id: \.[0].id) { w in
                    if w.count == 1 { item(w[0]) } else {
                        SharedCard(tasks: w, later: w[0].isLater(auto)) { Haptics.tap(); shown = $0.id } session: { Haptics.tap(); talk = w[0].id }
                            .plainRow()
                    }
                }
            }
            let next = chat.todos.filter { $0.status == .new }
            if !next.isEmpty {
                title(tr("Open", "Открыты"), .new, next.count).plainRow()
                ForEach(next) { item($0) }
                    .onMove { from, to in run { await chat.moveTodos(from: from, to: to) } }
            }
            if !chat.doneTodos.isEmpty {
                title(tr("Done", "Готово"), .done, chat.doneTodos.count).plainRow()
                ForEach(chat.doneTodos) { item($0) }
            }
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        .macCloseButton()
        .padding(.top, 14)
        .ignoresSafeArea(.keyboard, edges: .bottom) // a page's keyboard, over it
        .background(Theme.surface)
        .overlay {
            if chat.todos.isEmpty && chat.doneTodos.isEmpty {
                if chat.loaded { empty } else { ProgressView().tint(Theme.muted) }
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

    @ViewBuilder private func section(_ name: String, _ status: Todo.Status) -> some View {
        let list = chat.todos.filter { $0.status == status }
        if !list.isEmpty {
            title(name, status, list.count).plainRow()
            ForEach(list) { item($0) }
        }
    }

    private func title(_ name: String, _ s: Todo.Status, _ n: Int) -> some View {
        Text("\(name) · \(n)").font(.ui(13.5, .medium).monospacedDigit())
            .foregroundStyle(s.color)
            .padding(.leading, 16).padding(.top, 8)
            .accessibilityIdentifier("tasks.section.\(name)")
    }

    private func item(_ t: Todo) -> some View {
        row(t)
            .plainRow()
            .swipeActions(edge: .leading) {
                if canStart(t) {
                    Button(tr("Start", "Начать"), systemImage: "play.fill") { start(t) }.tint(Theme.violet)
                }
            }
            .swipeActions(edge: .trailing) {
                if t.running != true {
                    Button(tr("Delete", "Удалить"), systemImage: "trash", role: .destructive) { run { await chat.deleteTodo(t.id) } }
                }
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
        TaskCard(task: t, grip: t.status == .new, later: t.isLater(auto))
            .onTapGesture { Haptics.tap(); shown = t.id }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("task.row")
    }
}

/// Auto, the project's and a task's own. The name stays and the note under it says what happens now: with only
/// "Waits for you to start it" as the label, it read as if waiting had to be turned on (the user, Dec 23).
private struct AutoSwitch: View {
    var title = tr("Auto", "Авто")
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
        listRowBackground(Color.clear)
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
    let start: () -> Void
    let run: (@escaping () async -> String?) -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var inSession = false
    /// Files are on their way: the page stays till they're there.
    @State private var sending = false
    /// The panel of who does it.
    @State private var choosing = false
    @State private var connecting: Engine?
    /// Why there's nothing to show.
    @State private var missing: String?

    init(chat: ChatModel, id: String, alone: Bool, toSession: (() -> Void)?, canFollow: Bool, canStart: Bool,
         start: @escaping () -> Void, run: @escaping (@escaping () async -> String?) -> Void) {
        self.chat = chat
        self.id = id
        self.alone = alone
        self.toSession = toSession
        self.canFollow = canFollow
        self.canStart = canStart
        self.start = start
        self.run = run
    }

    /// As it is now: gone once it's done.
    private var todo: Todo? { chat.todo(id) }
    private var locked: Bool { todo?.running == true || todo?.starting == true || apart }
    /// Not in the chat's lists and not finished: found by its key while the chat is still loading, or it
    /// left the list for the conversation long ago. Only to read.
    private var apart: Bool { todo?.status != .done && !chat.todos.contains { $0.id == id } }

    var body: some View {
        ScrollView {
            if let t = todo {
                VStack(alignment: .leading, spacing: 18) {
                    head(t)
                    if t.work?.session == true {
                        SessionRow(task: t, later: later(t)) { if let toSession { toSession() } else { inSession = true } }
                    }
                    if let keys = t.with, !keys.isEmpty { TogetherTasks(chat: chat, keys: keys) }
                    LinkedTasks(task: t)
                    if t.status == .needsYou || t.status == .done { worked(t) } else { words(t) }
                    if t.status == .new, !t.isParked, !apart, let on = t.auto, t.go != true, !t.answered { auto(on) }
                    if let store = chat.store, let m = t.model {
                        if t.limit == true, !apart { limited(t, store) }
                        // One that failed too: its limit or its money may be what's wrong. One being done goes over from where it is.
                        if t.status == .new || t.failed == true || t.running == true && store.moves != nil, !apart, t.starting != true { doer(t, m, store) }
                    }
                    if t.status == .new, !apart, let on = t.readonly { readOnly(on, auto: t.auto != false, who: t.agent) }
                    if t.status == .new, !apart, t.readonly != true, (chat.meta.auto?.together ?? 1) > 1, let on = t.alone { goesAlone(on) }
                    TaskCommits(task: t)
                    TaskHistory(task: t)
                }
                .padding(.horizontal, 22)
                .padding(.top, 12)
                .padding(.bottom, 20)
            } else {
                // Opened over the list, its chat is still on the way: the card's head meanwhile.
                VStack(alignment: .leading, spacing: 18) {
                    if let row { head(row) }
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
            }
        }
        .task(id: chat.loaded) { await find() }
        // Outside the fields and buttons (theirs come first), a tap puts the keyboard away.
        .onTapGesture { hideKeyboard() }
        .scrollDismissesKeyboard(.immediately)
        .safeAreaInset(edge: .bottom, spacing: 0) {
            if changeable {
                changeButton
            } else if let t = todo, !apart, t.status != .new, !locked || t.room != nil {
                // The chat's own box, whole: an answer, or more to the task.
                Composer(project: chat.meta.project, chatID: chat.id, busy: false, onSend: { answer($0, Enclosed(images: $1, files: $2, secrets: $3)) },
                         covered: inSession,
                         draftID: "task:" + id,
                         placeholderText: sending ? tr("Sending…", "Отправляется…") : t.status == .done ? tr("Something to add", "Что добавить") : t.status == .running ? tr("Tell \(t.agent)", "Сказать \(t.agent)") : tr("Your answer", "Ваш ответ"))
                    .disabled(sending)
                    .readable()
            }
        }
        .ignoresSafeArea(.keyboard, edges: .bottom) // the box follows the keyboard itself
        .background(Theme.surface)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar { bar }
        .edgeBack(alone)
        .taskLinks(chat, current: id)
        .navigationDestination(isPresented: $inSession) { TaskSessionView(chat: chat, id: id) { inSession = false } }
        .onChange(of: todo == nil) { _, gone in if gone { dismiss() } }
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

    private func later(_ t: Todo) -> Bool { t.isLater(chat.meta.auto) }

    /// The card's title and quiet line, larger, with its edge.
    private func head(_ t: Todo) -> some View {
        HStack(alignment: .top, spacing: 13) {
            Capsule().fill(t.edge).frame(width: 4)
            VStack(alignment: .leading, spacing: 7) {
                if let title = t.title {
                    LinkedText(title, size: 21, weight: .semibold).foregroundStyle(Theme.text)
                        .fixedSize(horizontal: false, vertical: true)
                }
                TaskMeta(task: t, later: later(t), copies: true)
                if t.readonly == true, t.status != .new { // a new one has the switch
                    Label(Todo.readOnlyName, systemImage: "eye").font(.ui(13)).foregroundStyle(Theme.muted)
                        .accessibilityIdentifier("task.readonly")
                }
                BackgroundNote(task: t)
            }
        }
        .fixedSize(horizontal: false, vertical: true)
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
                   : tr("Starts by itself once Auto is on for the project.", "Начнётся сама, когда в проекте включено «Авто».")) { v in run { await chat.setTodoAuto(id, v) } }
        .pageCard()
        .accessibilityIdentifier("task.auto")
    }

    /// Claude marks it when it adds the task; the user can change that until it starts.
    private func readOnly(_ on: Bool, auto: Bool, who: String) -> some View {
        AutoSwitch(title: Todo.readOnlyName, on: on,
                   note: !on ? tr("It may change the project, so it takes its turn.", "Может менять проект, поэтому идёт в свою очередь.") : auto ? tr("Goes beside the others, without waiting. \(who) can't write in the project.", "Идёт рядом с другими, не дожидаясь. Писать в проект \(who) не может.")
                   : tr("Goes beside the others once you start it. \(who) can't write in the project.", "Пойдёт рядом с другими, когда запустите. Писать в проект \(who) не может.")) { v in run { await chat.setTodoReadOnly(id, v) } }
        .pageCard()
        .accessibilityIdentifier("task.readonly")
    }

    /// Its agent's limit ran out: another can go on from the same place, with this task alone.
    @ViewBuilder private func limited(_ t: Todo, _ store: AppStore) -> some View {
        let others = store.moves(from: t.engine)
        VStack(alignment: .leading, spacing: 12) {
            VStack(alignment: .leading, spacing: 2) {
                Text(tr("The \(t.agent) limit is used up", "Лимит \(t.agent) исчерпан")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Text(t.running == true ? tr("It goes on by itself once the limit is back. Or another agent goes on now: the steps, the files and the conversation stay.", "Продолжится сама, когда лимит обновится. Или сейчас продолжит другой агент: шаги, файлы и разговор сохранятся.")
                     : tr("It starts by itself once the limit is back. Or another agent does it now.", "Начнётся сама, когда лимит обновится. Или сейчас её сделает другой агент."))
                    .font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            }
            ContinueOn(moves: others, from: .init(agent: t.engine.name, model: t.engine == .claude ? "Claude" : Models.label((t.model, nil), list: store.models)),
                       lines: t.running == true ? [.init(icon: "text.bubble", text: tr("It gets the steps, the files and the conversation of this task.", "Он получит шаги, файлы и разговор этой задачи."))] : []) { m in run { await chat.setTodoModel(id, m.model.isEmpty ? "default" : m.model) } }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .pageCard()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.limit")
    }

    /// Who does it, until it starts: the chat's model, unless another is named, by a word in the chat or here. One that was begun
    /// goes over with its conversation. OpenRouter's models are here too, marked: the user agreed to the money where they
    /// pick such a model themselves (Dec 24).
    private func doer(_ t: Todo, _ model: String, _ store: AppStore) -> some View {
        let byChat = store.startsOn != nil // a server that knows "the chat's"
        let pick = ModelPick(model, t.effort ?? "")
        let name = store.models.named(pick)
        // Which agent, where the model's name doesn't tell, and whose limit or money.
        let who = switch t.engine {
        case .codex: tr("Codex, on your ChatGPT plan", "Codex, по вашему плану ChatGPT")
        case .openCode where t.isPaid: tr("paid from OpenRouter", "за деньги с OpenRouter") + (store.balance.map { tr(", \(BalanceCoin.dollars($0.left)) left", ", там \(BalanceCoin.dollars($0.left))") } ?? "")
        case .openCode: tr("OpenCode, on your Go subscription", "OpenCode, по вашей подписке Go")
        case .antigravity: tr("Antigravity, on your Google account", "Antigravity, по вашему аккаунту Google")
        case .claude: tr("on your Claude plan", "по вашему плану Claude")
        }
        let from = !byChat ? "" : (t.chosen == true ? tr("Picked for this task", "Выбрано для этой задачи") : tr("As in the chat", "Как в чате")) + (t.engine == .claude || t.isPaid ? ", " : ": ")
        let note = (byChat ? from + who : who.prefix(1).uppercased() + who.dropFirst()) + "."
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
                if t.engine == .antigravity {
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
        .sheet(isPresented: $choosing) {
            ModelSheet(store: store, now: byChat && t.chosen != true ? nil : pick, asChat: byChat ? chat.meta.engine.name + " · " + store.models.named(chat.pick) : nil, startsAt: t.engine) { p in
                run { await chat.setTodoModel(id, p.map { $0.model.isEmpty ? "default" : $0.model } ?? "chat", p?.effort ?? "") }
            }
        }
        .accessibilityIdentifier("task.model")
        .accessibilityValue(name)
    }

    /// Where two go at once. Claude marks it too.
    private func goesAlone(_ on: Bool) -> some View {
        AutoSwitch(title: tr("Goes alone", "Идёт одна"), on: on,
                   note: on ? tr("Waits for the others to end; none that changes files starts beside it.", "Ждёт, пока закончатся другие; рядом не начнётся ни одна, что меняет файлы.")
                       : tr("Another may go beside it. For work all over the project, better alone.", "Рядом может идти другая. Для работы по всему проекту лучше одна.")) { v in run { await chat.setTodoAlone(id, v) } }
        .pageCard()
        .accessibilityIdentifier("task.alone")
    }

    /// One not done yet: its text.
    @ViewBuilder private func words(_ t: Todo) -> some View {
        if !t.text.isEmpty {
            Group {
                if t.isMarkdown {
                    markdown(t.text)
                } else {
                    LinkedText(t.text, size: 16.5).lineSpacing(3).foregroundStyle(Theme.text)
                        .fixedSize(horizontal: false, vertical: true)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
            .accessibilityIdentifier("task.text")
        }
        if let a = t.attached { Text(a).font(.ui(13)).foregroundStyle(Theme.muted) }
        if t.answered {
            said(tr("Your answer", "Ваш ответ"), t.answer ?? "")
            if let a = t.enclosed?.words { Text(a).font(.ui(13)).foregroundStyle(Theme.muted).accessibilityIdentifier("task.answerWith") }
        }
    }

    /// As answers in the chat look, the files it links and its pictures coming from the Mac.
    private func markdown(_ s: String) -> some View {
        MarkdownView(text: s)
            .taskFiles(chat, id, in: s)
            .accessibilityElement(children: .contain)
    }

    /// It waits, so its text can still be changed. Not in the chat over all projects, which knows nothing of tasks.
    private var changeable: Bool { todo?.status == .new && !locked && todo?.key != nil && !chat.meta.isPlanning }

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
        if let t = todo { ToolbarItem(placement: .topBarTrailing) { menu(t) } }
    }

    private func menu(_ t: Todo) -> some View {
        Menu {
            if t.status == .new, !apart {
                if canStart {
                    Button(t.readonly != true && chat.todos.contains { $0.status == .running && $0.readonly != true } ? tr("Do it next", "Сделать следующей") : tr("Start now", "Начать сейчас"), systemImage: "play") { start() }
                    Divider()
                }
                if canFollow || t.follows == true {
                    Toggle(tr("Continues the previous one", "Продолжает предыдущую"), systemImage: "arrow.turn.down.right",
                           isOn: Binding(get: { t.follows == true }, set: { on in run { await chat.setTodoFollows(id, on) } }))
                }
                if changeable { Button(tr("Change", "Изменить"), systemImage: "pencil") { change() } }
            }
            if t.running == true, let room = t.room {
                Button(chat.stopTitle(t), systemImage: "stop.fill") { run { await chat.stopTodo(room: room) } }
            }
            if let k = t.key {
                Button(tr("Copy \(k)", "Скопировать номер"), systemImage: "doc.on.doc") { UIPasteboard.general.string = k; Haptics.done() }
            }
            if !t.text.isEmpty { // a selection ends at a block of code; this is all of it, as written
                Button(tr("Copy the text", "Скопировать текст"), systemImage: "doc.on.doc") { UIPasteboard.general.string = t.text; Haptics.done() }
            }
            if !locked {
                Divider()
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

    /// One that needs the user, or is done: what Claude says, and the field to answer or add.
    @ViewBuilder private func worked(_ t: Todo) -> some View {
        let out = chat.store?.setsUpAgents == true ? Engine(signedOut: t.skipped) : nil
        let words = out.map { tr("\($0.signedOutWords). Once you sign in, the task goes on by itself.", "\($0.signedOutWords). После входа задача продолжится сама.") } ?? t.skippedWords ?? t.result ?? ""
        let parts = QuickReplies.question(words)
        VStack(alignment: .leading, spacing: 12) {
            if t.status == .done || t.failed == true || parts == nil {
                MarkdownView(text: words)
                if let out, chat.store?.agent(out).state != .ready {
                    Button { hideKeyboard(); connecting = out } label: { Text(tr("Sign in", "Войти")).frame(maxWidth: .infinity) }
                        .buttonStyle(AmberButton())
                        .accessibilityIdentifier("task.signin")
                } else if t.failed == true, !apart { goOnButton(t) }
            } else if let p = parts {
                // The question first, what led to it under it: at the end of a long report nobody saw it (the user, Dec 24).
                QuestionBlock(question: p.question, replies: t.replies ?? []) { reply($0) }
                    .disabled(sending)
                Text(t.replies?.isEmpty == false ? tr("Tap an answer, or write your own below.", "Нажмите на ответ или напишите свой ниже.") : tr("Write your answer below.", "Напишите ответ ниже."))
                    .font(.ui(13.5)).foregroundStyle(Theme.muted)
                    .accessibilityIdentifier("task.how")
                if !p.rest.isEmpty { MarkdownView(text: p.rest).padding(.top, 8) }
            }
        }
        .taskFiles(chat, id, in: words)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.words")
        if !t.text.isEmpty { said(t.talk == true ? tr("You wrote", "Вы написали") : tr("The task", "Задача"), t.text, markdown: t.isMarkdown) }
        if let a = t.attached { Text(a).font(.ui(13)).foregroundStyle(Theme.muted) }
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

    /// To the one being done at once; one that needs the user or is done goes on with it, and its page closes.
    private func answer(_ words: String, _ with: Enclosed) {
        let closes = todo?.status != .running, key = boxKey
        hideKeyboard()
        if with.files.isEmpty {
            if closes { dismiss() }
        } else {
            sending = true // a big one takes a while, and closed at once the page would look as if it was taken
        }
        run {
            let e = await Drafts.send(words, with, from: key) { await chat.answerTodo(id, words, with) }
            if sending {
                sending = false
                if e == nil, closes, !inSession { dismiss() }
            }
            return e
        }
    }

    private func said(_ title: String, _ s: String, markdown: Bool = false) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(title).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
            if markdown {
                self.markdown(s)
            } else {
                SelectableText(text: s, size: 15)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
    }

}

/// Back on a screen with nothing under it: closes it.
struct CloseBack: View {
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        Button { Haptics.tap(); hideKeyboard(); dismiss() } label: {
            Image(systemName: "chevron.backward").font(.ui(16, .semibold)).foregroundStyle(Theme.text)
        }
        .keyboardShortcut(.cancelAction)
        .accessibilityLabel(tr("Back", "Назад"))
        .accessibilityIdentifier("task.back")
    }
}

/// The system's swipe back from the left edge, which a screen with nothing under it doesn't get.
private struct EdgeBack: ViewModifier {
    let on: Bool
    @Environment(\.dismiss) private var dismiss

    func body(content: Content) -> some View {
        content.simultaneousGesture(DragGesture(minimumDistance: 15, coordinateSpace: .global).onEnded { g in
            if g.startLocation.x < 30, g.translation.width > 70, g.translation.width > abs(g.translation.height) * 1.5 { dismiss() }
        }, isEnabled: on)
    }
}

extension View {
    func edgeBack(_ on: Bool) -> some View { modifier(EdgeBack(on: on)) }

    /// The tasks: full screen on the phone, a sheet on the Mac (its window is the screen there).
    @ViewBuilder func taskScreen<T: Identifiable, C: View>(item: Binding<T?>, @ViewBuilder content: @escaping (T) -> C) -> some View {
        #if targetEnvironment(macCatalyst)
        sheet(item: item, content: content)
        #else
        fullScreenCover(item: item, content: content)
        #endif
    }
}
