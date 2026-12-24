import SwiftUI

/// The chat's tasks by its composer: "3 tasks" opens the tasks' screen (backend/todos.go). New
/// ones come from the chat alone (the user, Dec 24). "+ Task" beside the count went on Dec 24, it opened the same. Was a tab of the box while "+ Task" turned the box
/// into a task (Dec 23); with that gone the tab no longer fit. Of a capsule over the box, a round
/// button in it by the microphone and a quiet line of words, the user picked the capsule.
struct TasksLine: View {
    let todos: [Todo]
    let open: () -> Void

    /// Without open ones it stays, as the way to the list and the finished ones.
    private var words: String { todos.isEmpty ? "Tasks" : todos.count == 1 ? "1 task" : "\(todos.count) tasks" }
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
    @Environment(\.dismiss) private var dismiss
    @State private var error: String?

    private var busy: Bool { chat.state.busy }
    private var auto: AutoMode? { chat.meta.auto }
    private var openRouter: Bool { ModelInfo.isOpenRouter(chat.meta.model ?? "") }
    /// A server from before Dec 24 starts one only while Claude is idle; now it's simply the next.
    private func canStart(_ t: Todo) -> Bool {
        t.status == .new && t.waits == nil && (t.auto != nil ? t.go != true && t.answer == nil : !busy && auto?.now == nil)
    }

    private var autoNote: String {
        if let u = auto?.until, u / 1000 > Date().timeIntervalSince1970 {
            let d = Date(timeIntervalSince1970: u / 1000)
            let day = Calendar.current.isDateInToday(d) ? "" : d.formatted(.dateTime.day().month(.abbreviated)) + ", "
            return "Waiting until \(day)\(TimeStamp.clock(d)), then they go on."
        }
        if let b = auto?.behind { return "The next one waits for what runs in the chat: \(b)" }
        if auto?.on == true {
            if auto?.two == true { return "They start by themselves." }
            return "They start by themselves, one after another." + (auto?.jobs == nil ? "" : " Those that change no files go beside them.")
        }
        if let w = auto?.why { return "Stopped: \(w)" }
        return "On hold. You start each one yourself."
    }

    private var autoSwitch: some View {
        AutoSwitch(on: auto?.on == true, note: autoNote) { on in run { await chat.setAuto(on) } }
            .disabled(auto == nil && !chat.loaded) // not known yet, not off
            .padding(.vertical, 4).padding(.trailing, 2)
            .accessibilityIdentifier("tasks.auto")
    }

    /// Off by default, for each project.
    private func twoSwitch(_ on: Bool) -> some View {
        AutoSwitch(title: "Two at once", on: on,
                   note: on ? "Each in a copy of the project, merged one at a time. Those that change no files go beside them."
                       : "Tasks that change files go one after another. On, two go at once, each in a copy of the project.") { v in run { await chat.setTwo(v) } }
            .padding(.vertical, 4).padding(.trailing, 2)
            .accessibilityIdentifier("tasks.two")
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
                    .toolbar(.hidden, for: .navigationBar)
            }
        }
        .alert("Couldn't do that", isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
        .tint(Theme.accent)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
    }

    private func page(_ id: String, toSession: (() -> Void)? = nil) -> some View {
        TaskDetails(chat: chat, id: id, alone: task != nil && toSession == nil, toSession: toSession, canFollow: !openRouter && id != chat.todos.first { $0.status != .needsYou }?.id, canStart: chat.todos.first { $0.id == id }.map(canStart) ?? false,
                    start: { run { await chat.startTodo(id) } }, run: run)
    }

    private var list: some View {
        List {
            VStack(alignment: .leading, spacing: 6) {
                HStack {
                    Text("Tasks").font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                    Spacer()
                    #if !targetEnvironment(macCatalyst)
                    Button { dismiss() } label: {
                        Image(systemName: "xmark").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                            .frame(width: 38, height: 38).background(Theme.raised, in: Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("Close")
                    .accessibilityIdentifier("tasks.close")
                    #endif
                }
                if chat.todos.contains(where: { canStart($0) && ($0.auto == false || auto?.on != true) }) {
                    Text("To start one yourself, swipe it right.")
                        .font(.ui(14)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            .padding(.top, 8)
            .plainRow()
            if !openRouter { autoSwitch.plainRow() }
            if !openRouter, chat.meta.idea != true, let two = auto?.two { twoSwitch(two).plainRow() }
            section("Needs you", .needsYou)
            section("In progress", .running)
            let next = chat.todos.filter { $0.status == .new }
            if !next.isEmpty {
                title("Open", .new, next.count).plainRow()
                ForEach(next) { item($0) }
                    .onMove { from, to in run { await chat.moveTodos(from: from, to: to) } }
            }
            if !chat.doneTodos.isEmpty {
                title("Done", .done, chat.doneTodos.count).plainRow()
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
            Text("No tasks").font(.ui(18, .semibold)).foregroundStyle(Theme.text)
            Text(whence).font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
        }
        .padding(32)
        .allowsHitTesting(false) // the Auto switch is under it
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("tasks.empty")
    }

    /// Where tasks come from: only Claude files them (`ownPrompt` on the Mac), and Planning's go to the projects.
    private var whence: String {
        if chat.meta.isPlanning { return "From Planning, tasks go to the projects' own lists." }
        if openRouter { return "Only Claude makes tasks. Switch this chat to a Claude model and ask for one." }
        return "Ask Claude for something in the chat, and it becomes a task here."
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
                    Button("Start", systemImage: "play.fill") { start(t) }.tint(Theme.violet)
                }
            }
            .swipeActions(edge: .trailing) {
                if t.running != true {
                    Button("Delete", systemImage: "trash", role: .destructive) { run { await chat.deleteTodo(t.id) } }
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
    var title = "Auto"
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

/// A task opened from the list: its whole text, to read or change, and what can be done with it.
private struct TaskDetails: View {
    let chat: ChatModel
    let id: String
    /// Without the list under it: Back closes the screen.
    let alone: Bool
    /// Opened from the task's session: back to it, not another one over the page.
    let toSession: (() -> Void)?
    /// Not the first one, nor in an OpenRouter chat: "continues the previous one" is for those that start by themselves.
    let canFollow: Bool
    let canStart: Bool
    let start: () -> Void
    let run: (@escaping () async -> String?) -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var text: String
    /// The text is a field only while it's being changed (the user, Dec 23: first just text).
    @State private var editing = false
    @FocusState private var focused: Bool
    @State private var inSession = false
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
        _text = State(initialValue: chat.todo(id)?.text ?? "")
    }

    /// As it is now: gone once it's done.
    private var todo: Todo? { chat.todo(id) }
    private var trimmed: String { text.trimmingCharacters(in: .whitespacesAndNewlines) }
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
                    if t.status == .needsYou || t.status == .done { worked(t) } else { words(t) }
                    if !editing {
                        if t.status == .new, !apart, let on = t.auto, t.go != true, t.answer == nil { auto(on) }
                        if t.status == .new, !apart, let on = t.readonly { readOnly(on, auto: t.auto != false) }
                        if t.status == .new, !apart, t.readonly != true, chat.meta.auto?.two == true, let on = t.alone { goesAlone(on) }
                        TaskCommits(task: t)
                        TaskHistory(task: t)
                    }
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
            // The same box as the chat's, with the microphone: an answer, or more to the task.
            if let t = todo, !apart, !locked || t.room != nil, !editing {
                Composer(project: chat.meta.project, chatID: chat.id, busy: false, onSend: { s, _, _, _ in add(s, to: t) },
                         covered: inSession,
                         draftID: "task:" + id,
                         placeholderText: t.status == .new ? "Add to the task" : t.status == .done ? "Something to add" : t.status == .running ? "Tell Claude" : "Your answer",
                         attachable: false,
                         // Into the task's text, not to Claude: a plus, not Send (the user, Dec 23).
                         sendAs: t.status == .new ? ("plus", "Add to the task") : nil)
                    .readable()
            }
        }
        // The box follows the keyboard itself; a text being changed is kept over it by the system.
        .ignoresSafeArea(editing ? [] : .keyboard, edges: .bottom)
        .background(Theme.surface)
        .navigationBarTitleDisplayMode(.inline)
        .navigationBarBackButtonHidden(editing)
        .toolbar { bar }
        .edgeBack(alone && !editing)
        .taskLinks(chat, current: id)
        .navigationDestination(isPresented: $inSession) { TaskSessionView(chat: chat, id: id) { inSession = false } }
        .onChange(of: locked) { _, now in if now { editing = false } }
        .onChange(of: todo == nil) { _, gone in if gone { dismiss() } }
        // Added to from the box, or changed on another device: what's shown follows, unless it's being edited.
        .onChange(of: todo?.text) { _, new in if let new, !editing { text = new } }
    }

    /// As all projects' list has it: clipped.
    private var row: Todo? { chat.store?.allTasks.first { $0.todo.id == id }?.todo }

    /// The chat has only its last finished tasks: an older one comes from the Mac by its key.
    private func find() async {
        guard chat.loaded, todo == nil, let store = chat.store else { return }
        guard let key = row?.key else { missing = "This task was deleted."; return }
        do {
            if let t = try await store.findTask(key) { chat.found[id] = t.todo } else { missing = "This task was deleted." }
        } catch {
            if !Task.isCancelled { missing = "Couldn't open it: \(error.localizedDescription)" }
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

    /// The task's own switch.
    private func auto(_ on: Bool) -> some View {
        AutoSwitch(on: on, note: !on ? "You start it yourself." : chat.meta.auto?.on == true ? "Starts by itself, in its turn."
                   : "Starts by itself once Auto is on for the project.") { v in run { await chat.setTodoAuto(id, v) } }
        .pageCard()
        .accessibilityIdentifier("task.auto")
    }

    /// Claude marks it when it adds the task; the user can change that until it starts.
    private func readOnly(_ on: Bool, auto: Bool) -> some View {
        AutoSwitch(title: Todo.readOnlyName, on: on,
                   note: !on ? "It may change the project, so it takes its turn." : auto ? "Goes beside the others, without waiting. Claude can't write in the project."
                   : "Goes beside the others once you start it. Claude can't write in the project.") { v in run { await chat.setTodoReadOnly(id, v) } }
        .pageCard()
        .accessibilityIdentifier("task.readonly")
    }

    /// Where two go at once. Claude marks it too.
    private func goesAlone(_ on: Bool) -> some View {
        AutoSwitch(title: "Goes alone", on: on,
                   note: on ? "Waits for the others to end; none that changes files starts beside it."
                       : "Another may go beside it. For work all over the project, better alone.") { v in run { await chat.setTodoAlone(id, v) } }
        .pageCard()
        .accessibilityIdentifier("task.alone")
    }

    /// One not done yet: its text, a field once it's tapped.
    @ViewBuilder private func words(_ t: Todo) -> some View {
        if editing {
            TextField("What to do", text: $text, axis: .vertical)
                .font(.ui(16.5)).foregroundStyle(Theme.text).tint(Theme.accent)
                .focused($focused)
                .padding(14)
                .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.violet.opacity(0.7)))
                .accessibilityIdentifier("task.edit")
                .onAppear { focused = true }
        } else if !t.text.isEmpty {
            LinkedText(t.text, size: 16.5).lineSpacing(3).foregroundStyle(Theme.text)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
                .contentShape(Rectangle())
                .onTapGesture { edit() }
                .accessibilityIdentifier("task.text")
        }
        if let a = t.attached { Text(a).font(.ui(13)).foregroundStyle(Theme.muted) }
        if let a = t.answer { said("Your answer", a) }
    }

    private func edit() {
        guard !locked, let t = todo, t.status == .new else { return }
        text = t.text
        editing = true
    }

    /// Cancel and Save while the text is changed; else what can be done with the task.
    @ToolbarContentBuilder private var bar: some ToolbarContent {
        if editing {
            ToolbarItem(placement: .topBarLeading) {
                Button("Cancel") { focused = false; editing = false }
                    .font(.ui(16)).tint(Theme.muted).accessibilityIdentifier("task.cancel")
            }
            ToolbarItem(placement: .topBarTrailing) {
                Button("Save") {
                    let new = trimmed, was = todo?.text
                    focused = false
                    editing = false
                    if new != was { run { await chat.editTodo(id, text: new) } }
                }
                .font(.ui(16, .semibold)).tint(Theme.accent)
                .disabled(trimmed.isEmpty && todo?.attached == nil)
                .accessibilityIdentifier("task.save")
            }
        } else {
            if alone {
                ToolbarItem(placement: .topBarLeading) { CloseBack() }
            }
            if let t = todo { ToolbarItem(placement: .topBarTrailing) { menu(t) } }
        }
    }

    private func menu(_ t: Todo) -> some View {
        Menu {
            if t.status == .new, !apart {
                if canStart {
                    Button(t.readonly != true && chat.todos.contains { $0.status == .running && $0.readonly != true } ? "Do it next" : "Start now", systemImage: "play") { start() }
                    Divider()
                }
                if canFollow || t.follows == true {
                    Toggle("Continues the previous one", systemImage: "arrow.turn.down.right",
                           isOn: Binding(get: { t.follows == true }, set: { on in run { await chat.setTodoFollows(id, on) } }))
                }
                Button("Edit", systemImage: "pencil") { edit() }
            }
            if t.running == true, let room = t.room {
                Button("Stop Claude", systemImage: "stop.fill") { run { await chat.stopTodo(room: room) } }
            }
            if let k = t.key {
                Button("Copy \(k)", systemImage: "doc.on.doc") { UIPasteboard.general.string = k; Haptics.done() }
            }
            if !locked {
                Divider()
                Button("Delete", systemImage: "trash", role: .destructive) {
                    dismiss()
                    run { await chat.deleteTodo(id) }
                }
            }
        } label: {
            Image(systemName: "ellipsis").font(.ui(16, .semibold)).foregroundStyle(Theme.text)
        }
        .accessibilityLabel("More")
        .accessibilityIdentifier("task.menu")
    }

    /// One that needs the user, or is done: what Claude says, and the field to answer or add.
    @ViewBuilder private func worked(_ t: Todo) -> some View {
        let words = t.skipped ?? t.result ?? ""
        let parts = QuickReplies.question(words)
        VStack(alignment: .leading, spacing: 12) {
            if t.status == .done || t.failed == true || parts == nil {
                MarkdownView(text: words)
            } else if let p = parts {
                // The question first, what led to it under it: at the end of a long report nobody saw it (the user, Dec 24).
                QuestionBlock(question: p.question, replies: t.replies ?? []) { send($0) }
                Text(t.replies?.isEmpty == false ? "Tap an answer, or write your own below." : "Write your answer below.")
                    .font(.ui(13.5)).foregroundStyle(Theme.muted)
                    .accessibilityIdentifier("task.how")
                if !p.rest.isEmpty { MarkdownView(text: p.rest).padding(.top, 8) }
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.words")
        if !t.text.isEmpty { said(t.talk == true ? "You wrote" : "The task", t.text) }
        if let a = t.attached { Text(a).font(.ui(13)).foregroundStyle(Theme.muted) }
    }

    private func send(_ s: String) {
        focused = false
        dismiss()
        let words = s.trimmingCharacters(in: .whitespacesAndNewlines)
        run { await chat.answerTodo(id, words) }
    }

    /// From the box: a new task gets it at the end of its text; one that needs the user or is
    /// done goes on with it as the answer.
    private func add(_ s: String, to t: Todo) {
        let words = s.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !words.isEmpty else { return }
        if t.status == .new {
            let all = t.text.isEmpty ? words : t.text + "\n\n" + words
            Haptics.done()
            run { await chat.editTodo(id, text: all) }
        } else {
            if t.status == .running { focused = false; run { await chat.answerTodo(id, words) } } else { send(words) }
        }
    }

    private func said(_ title: String, _ s: String) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(title).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
            SelectableText(text: s, size: 15)
                .fixedSize(horizontal: false, vertical: true)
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
        .accessibilityLabel("Back")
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
