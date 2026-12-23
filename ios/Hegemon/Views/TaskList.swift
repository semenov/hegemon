import SwiftUI

/// The composer box's tab, always there at its right end: how many tasks wait (opens the list) and
/// "+ Task" (backend/todos.go). One shape with the box; as two capsules at the screen's two ends,
/// there only while Claude worked, it looked scattered and was missed while reading an answer (the
/// user, Dec 23). "+ Task" comes before the text: they want to know it's a task before dictating
/// it. On, the whole tab is violet, as the box's outline. The box is drawn right after this, over it.
struct TasksLine: View {
    let todos: [Todo]
    /// Finished ones: the list opens from here also with only those in it.
    var done = 0
    /// Auto mode is on (backend/auto.go): a double play sign, as Start is a single one (a moon said nothing of "auto" to the user).
    var auto = false
    /// When a task was last added from here: it lights up, to show where the message went.
    var added: Date?
    @Binding var asTask: Bool
    /// "+ Task" opens the tasks (their own box adds one); without it, it turns the chat's box to a task.
    var add: (() -> Void)?
    let open: () -> Void
    @State private var lit = false

    private static let height: CGFloat = 36

    var body: some View {
        HStack(spacing: 0) {
            if !todos.isEmpty || done > 0 {
                count
                Rectangle().fill(asTask ? Theme.ground.opacity(0.25) : Theme.line)
                    .frame(width: 1, height: 16)
            }
            toggle
        }
        .font(.ui(14, .medium).monospacedDigit())
        .frame(height: Self.height)
        .background {
            let tab = TabShape()
            ZStack {
                tab.fill(Theme.surface)
                tab.fill(Theme.violet).opacity(asTask ? 1 : lit ? 0.45 : 0)
                tab.stroke(asTask || lit ? Theme.violet : Theme.line, lineWidth: 1)
            }
        }
        .animation(.snappy(duration: 0.2), value: asTask)
        .animation(.snappy(duration: 0.25), value: todos.count)
        .frame(maxWidth: .infinity, alignment: .trailing)
        // Those are only the tab's own: it turns off as the keyboard closes, and without this it
        // took its place on that animation, ahead of the composer.
        .geometryGroup()
        .task(id: added) {
            guard let added, Date().timeIntervalSince(added) < 2 else { return }
            withAnimation(.easeOut(duration: 0.15)) { lit = true }
            // Off in an update of its own: both in one came to nothing.
            try? await Task.sleep(for: .milliseconds(700))
            withAnimation(.easeInOut(duration: 0.7)) { lit = false }
        }
    }

    private var count: some View {
        Button {
            Haptics.tap()
            open()
        } label: {
            HStack(spacing: 6) {
                if todos.contains(where: { $0.starting == true }) {
                    ProgressView().controlSize(.mini).tint(asTask ? Theme.ground : Theme.accent)
                } else {
                    Image(systemName: auto ? "forward.fill" : "checklist")
                        .foregroundStyle(asTask ? Theme.ground : todos.contains { $0.status == .needsYou } ? Theme.attention : auto ? Theme.accent : Theme.violet)
                }
                if !todos.isEmpty {
                Text("\(todos.count)")
                    .foregroundStyle(asTask ? Theme.ground : Theme.text.opacity(0.9))
                    .contentTransition(.numericText())
                }
            }
            .padding(.leading, 16).padding(.trailing, 13)
            .frame(height: Self.height)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .transition(.opacity)
        .accessibilityLabel("\(auto ? "Auto" : "Tasks") · \(todos.count)")
        .accessibilityIdentifier("tasks.open")
    }

    private var toggle: some View {
        Button {
            Haptics.tap()
            if let add { add() } else { asTask.toggle() }
        } label: {
            HStack(spacing: 6) {
                Image(systemName: "plus")
                    .rotationEffect(.degrees(asTask ? 45 : 0)) // a cross: tap again to turn it off
                Text("Task")
            }
            .foregroundStyle(asTask ? Theme.ground : Theme.text.opacity(0.9))
            .padding(.leading, todos.isEmpty && done == 0 ? 16 : 13).padding(.trailing, 17)
            .frame(height: Self.height)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("tasks.new")
        .accessibilityLabel("New task")
        .accessibilityAddTraits(asTask ? .isSelected : [])
    }
}

/// The tab: it goes on down behind the composer's box, which covers the rest and, by its own round
/// corner, cuts the tab's right edge; on the left it flares into the box's outline.
private struct TabShape: Shape {
    /// Down to where the box's round corner ends. One row of it is only twice that high: further
    /// down, the tab stuck out at the lower corner.
    private let behind: CGFloat = 28

    func path(in rect: CGRect) -> Path {
        // Its line is drawn half outside, the box's inside: this puts one over the other.
        let r = CGRect(x: rect.minX + 0.5, y: rect.minY + 0.5, width: rect.width - 1, height: rect.height - 0.5)
        let top: CGFloat = 16, flare: CGFloat = 12
        let bottom = r.maxY + behind
        var p = Path()
        p.move(to: CGPoint(x: r.minX, y: bottom))
        p.addLine(to: CGPoint(x: r.minX, y: r.maxY + 1))
        p.addLine(to: CGPoint(x: r.minX - flare, y: r.maxY + 1))
        p.addLine(to: CGPoint(x: r.minX - flare, y: r.maxY))
        p.addQuadCurve(to: CGPoint(x: r.minX, y: r.maxY - flare), control: CGPoint(x: r.minX, y: r.maxY))
        p.addArc(tangent1End: CGPoint(x: r.minX, y: r.minY), tangent2End: CGPoint(x: r.midX, y: r.minY), radius: top)
        p.addArc(tangent1End: CGPoint(x: r.maxX, y: r.minY), tangent2End: CGPoint(x: r.maxX, y: r.maxY), radius: top)
        p.addLine(to: CGPoint(x: r.maxX, y: bottom))
        p.closeSubpath()
        return p
    }
}

/// The chat's tasks: start one, change its text, put them in order (press and drag), delete.
struct TaskList: View {
    let chat: ChatModel
    /// The task to open at once.
    var open: String?
    /// A task began: back to the chat.
    let started: () -> Void
    /// The task whose page is open.
    @State private var shown: String?
    @Environment(\.dismiss) private var dismiss
    @State private var error: String?

    private var busy: Bool { chat.state.busy }
    private var auto: AutoMode? { chat.meta.auto }
    private var openRouter: Bool { ModelInfo.isOpenRouter(chat.meta.model ?? "") }
    /// Not while Claude works, nor between auto mode's tries at a task.
    private var canStart: Bool { !busy && auto?.now == nil }

    private var autoNote: String {
        if let a = auto {
            if let u = a.until, a.active {
                return "Waiting until \(TimeStamp.clock(Date(timeIntervalSince1970: u / 1000))), then it goes on."
            }
            if a.now != nil { return a.on ? "Doing them one after another. One that needs you waits, the rest go on." : "Stops after this task." }
            if a.on { return "Begins when Claude is done." }
            if let w = a.why { return "Off: \(w)." }
        }
        return "All of them one after another, with no questions."
    }

    private var autoSwitch: some View {
        Toggle(isOn: Binding(get: { auto?.on == true }, set: { on in run { await chat.setAuto(on) } })) {
            HStack(spacing: 12) {
                Image(systemName: auto?.active == true ? "forward.fill" : "forward")
                    .font(.ui(17)).foregroundStyle(auto?.active == true ? Theme.accent : Theme.muted)
                    .frame(width: 24)
                VStack(alignment: .leading, spacing: 2) {
                    Text("Auto").font(.ui(16, .semibold)).foregroundStyle(Theme.text)
                    Text(autoNote).font(.ui(13)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
        }
        .toggleStyle(.switch)
        .tint(Theme.accent.opacity(0.7))
        .disabled(chat.todos.isEmpty && auto?.on != true)
        .padding(14)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        .accessibilityIdentifier("tasks.auto")
    }

    /// A screen of its own on the phone (in a sheet, dragging a task to its place pulled the sheet
    /// down too), each task a page in it; the box at the bottom adds one, with the microphone.
    var body: some View {
        NavigationStack {
            list
                .navigationDestination(item: $shown) { id in
                    TaskDetails(chat: chat, id: id, canFollow: !openRouter && id != chat.todos.first { $0.status != .needsYou }?.id, canStart: canStart,
                                start: { here in
                                    shown = nil
                                    if let t = chat.todos.first(where: { $0.id == id }) { start(t, here: here) }
                                }, run: run)
                }
                .toolbar(.hidden, for: .navigationBar)
        }
        .tint(Theme.accent)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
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
                Text(busy ? "Claude is working. You can start a task when it's done."
                     : "Claude goes on in this conversation if the task continues it, or starts a new session.")
                    .font(.ui(14)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .padding(.top, 8)
            .plainRow()
            if !openRouter { autoSwitch.plainRow() }
            section("Needs you", .needsYou)
            section("In progress", .running)
            let next = chat.todos.filter { $0.status == .new }
            if !next.isEmpty {
                title("Next", next.count).plainRow()
                ForEach(next) { item($0) }
                    .onMove { from, to in run { await chat.moveTodos(from: from, to: to) } }
            }
            if !chat.doneTodos.isEmpty {
                title("Done", chat.doneTodos.count).plainRow()
                ForEach(chat.doneTodos) { item($0) }
            }
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        .scrollDismissesKeyboard(.interactively)
        .macCloseButton()
        .padding(.top, 14)
        .safeAreaInset(edge: .bottom, spacing: 0) {
            Composer(project: chat.meta.project, chatID: chat.id, busy: false, onSend: { _, _, _, _ in },
                     covered: shown != nil, asTask: .constant(true),
                     onTask: { text, images, files, secrets in await chat.addTodo(text, images: images, files: files, secrets: secrets) },
                     draftID: "tasks:" + chat.id)
                .readable()
        }
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .background(Theme.surface)
        .overlay {
            if chat.todos.isEmpty && chat.doneTodos.isEmpty {
                Text("No tasks").font(.ui(15)).foregroundStyle(Theme.faint)
            }
        }
.onAppear {
            if let open, (chat.todos + chat.doneTodos).contains(where: { $0.id == open }) { shown = open }
        }
        .alert("Couldn't do that", isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    @ViewBuilder private func section(_ name: String, _ status: Todo.Status) -> some View {
        let list = chat.todos.filter { $0.status == status }
        if !list.isEmpty {
            title(name, list.count).plainRow()
            ForEach(list) { item($0) }
        }
    }

    private func title(_ name: String, _ n: Int) -> some View {
        Text("\(name) · \(n)").font(.ui(13.5, .medium).monospacedDigit())
            .foregroundStyle(name == "Needs you" ? Theme.attention : Theme.muted)
            .padding(.leading, 16).padding(.top, 8)
            .accessibilityIdentifier("tasks.section.\(name)")
    }

    private func item(_ t: Todo) -> some View {
        row(t)
            .plainRow()
            .swipeActions(edge: .trailing) {
                if t.running != true {
                    Button("Delete", systemImage: "trash", role: .destructive) { run { await chat.deleteTodo(t.id) } }
                }
            }
    }

    private func run(_ call: @escaping () async -> String?) {
        Task { if let e = await call() { error = e } }
    }

    /// `here` nil: Claude decides (the user, Dec 23: "I don't want to think about it").
    private func start(_ t: Todo, here: Bool? = nil) {
        Task {
            if let e = await chat.startTodo(t.id, here: here) { error = e } else { started() }
        }
    }

    /// As a track in a playlist: a tap opens it, the round button at the right plays it. Not a tap
    /// to start: a task started by accident is work already under way.
    private func row(_ t: Todo) -> some View {
        HStack(spacing: 12) {
            if t.status == .new {
                // Press and hold, then drag: the list's own move. Nothing showed it could be done.
                Image(systemName: "line.3.horizontal").font(.ui(15, .medium)).foregroundStyle(Theme.faint)
                    .padding(.leading, -4)
                    .accessibilityHidden(true)
            }
            VStack(alignment: .leading, spacing: 4) {
                if let title = t.title {
                    Text(title).font(.ui(16, .semibold)).foregroundStyle(Theme.text).lineLimit(2)
                        .accessibilityIdentifier("task.title")
                }
                if !t.text.isEmpty, t.title == nil || t.status == .new {
                    Text(t.text).font(.ui(t.title == nil ? 16 : 14))
                        .foregroundStyle(t.title == nil ? Theme.text : Theme.muted)
                        .lineLimit(t.title == nil ? 3 : 2)
                }
                if let why = t.skipped {
                    Text(t.failed == true ? "Not done: \(why)" : MD.plain(QuickReplies.question(why)?.question ?? why)).font(.ui(13.5)).foregroundStyle(Theme.attention).lineLimit(3)
                        .accessibilityIdentifier("task.skipped")
                }
                if let r = t.result, !r.isEmpty {
                    Text(MD.plain(r)).font(.ui(13.5)).foregroundStyle(Theme.muted).lineLimit(2)
                } else if t.running == true, let s = t.steps?.last {
                    Text(s.text).font(.ui(13.5)).foregroundStyle(Theme.muted).lineLimit(2)
                }
                status(t)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            if let b = t.thumb, let d = Data(base64Encoded: b), let img = UIImage(data: d) {
                Image(uiImage: img).resizable().scaledToFill()
                    .frame(width: 44, height: 44)
                    .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
            }
            if t.status == .new || t.status == .running { play(t) }
        }
        .padding(.leading, 16).padding(.trailing, 12).padding(.vertical, 12)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        .contentShape(Rectangle())
        .onTapGesture { Haptics.tap(); shown = t.id }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.row")
    }

    /// The row's last line: what's going on with it, or when it was added.
    private func status(_ t: Todo) -> some View {
        HStack(spacing: 5) {
            if t.running == true {
                Text(auto?.until == nil ? "Claude is on it" : "It goes on later").foregroundStyle(Theme.accent)
            } else if t.starting == true {
                Text("Starts in a new session").foregroundStyle(Theme.accent)
            } else if let d = t.done {
                Image(systemName: "checkmark").foregroundStyle(Theme.accent)
                Text(Date(timeIntervalSince1970: d / 1000).short).foregroundStyle(Theme.faint)
            } else if t.answer != nil {
                Text("Answered: it's next").foregroundStyle(Theme.accent)
            } else if t.waits != nil {
                Text("Waits for the one it continues").foregroundStyle(Theme.violet)
            } else {
                if t.by == "claude" {
                    Text("Found by Claude").foregroundStyle(Theme.violet)
                    Text("·").foregroundStyle(Theme.faint)
                }
                if t.follows == true {
                    Image(systemName: "arrow.turn.down.right").foregroundStyle(Theme.violet)
                    Text("Continues the previous one").foregroundStyle(Theme.violet)
                    Text("·").foregroundStyle(Theme.faint)
                }
                Text([t.date.map(\.short), t.attached].compactMap { $0 }.joined(separator: " · "))
                    .foregroundStyle(Theme.faint).truncationMode(.middle)
            }
        }
        .font(.ui(12.5)).lineLimit(1)
    }

    @ViewBuilder private func play(_ t: Todo) -> some View {
        if t.running == true || t.starting == true {
            ProgressView().tint(Theme.accent).frame(width: 40, height: 40)
        } else {
            Button { start(t) } label: {
                Image(systemName: "play.fill")
                    .font(.ui(14)).foregroundStyle(canStart ? Theme.accent : Theme.faint)
                    .offset(x: 1) // the triangle's weight is on its left
                    .frame(width: 40, height: 40)
                    .background(canStart ? Theme.accent.opacity(0.13) : Theme.ground.opacity(0.5), in: Circle())
                    .contentShape(Circle().inset(by: -6))
            }
            .buttonStyle(.plain)
            .disabled(!canStart)
            .accessibilityLabel("Start")
            .accessibilityIdentifier("task.start")
        }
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
    /// Not the first one, nor in an OpenRouter chat: "continues the previous one" is for auto mode.
    let canFollow: Bool
    let canStart: Bool
    let start: (Bool?) -> Void
    let run: (@escaping () async -> String?) -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var text: String
    @FocusState private var focused: Bool

    init(chat: ChatModel, id: String, canFollow: Bool, canStart: Bool,
         start: @escaping (Bool?) -> Void, run: @escaping (@escaping () async -> String?) -> Void) {
        self.chat = chat
        self.id = id
        self.canFollow = canFollow
        self.canStart = canStart
        self.start = start
        self.run = run
        _text = State(initialValue: (chat.todos + chat.doneTodos).first { $0.id == id }?.text ?? "")
    }

    /// As it is now: gone once it's done.
    private var todo: Todo? { (chat.todos + chat.doneTodos).first { $0.id == id } }
    private var trimmed: String { text.trimmingCharacters(in: .whitespacesAndNewlines) }
    private var changed: Bool { todo.map { trimmed != $0.text } ?? false }
    private var locked: Bool { todo?.running == true || todo?.starting == true }

    var body: some View {
        ScrollView {
            if let t = todo {
                VStack(alignment: .leading, spacing: 16) {
                    Text(t.title ?? (t.status == .needsYou ? "Needs you" : t.status == .done ? "Done" : "Task")).font(.ui(20, .semibold)).foregroundStyle(Theme.text)
                        .fixedSize(horizontal: false, vertical: true)
                    if t.status == .needsYou || t.status == .done {
                        worked(t)
                    } else {
                    TextField("What to do", text: $text, axis: .vertical)
                        .font(.ui(16.5)).foregroundStyle(Theme.text).tint(Theme.accent)
                        .focused($focused)
                        .disabled(locked)
                        .padding(14)
                        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                        .accessibilityIdentifier("task.text")
                    if let a = t.attached { Text(a).font(.ui(13)).foregroundStyle(Theme.muted) }
                    if let a = t.answer { said("Your answer", a) }
                    if locked {
                        Text("Claude is on it").font(.ui(15)).foregroundStyle(Theme.accent)
                    } else {
                        main(t)
                        if !changed { more(t) }
                    }
                    steps(t)
                    }
                }
                .padding(.horizontal, 22)
                .padding(.top, 28)
                .padding(.bottom, 20)
            }
        }
        .scrollBounceBehavior(.basedOnSize)
        .scrollDismissesKeyboard(.interactively)
        .safeAreaInset(edge: .bottom, spacing: 0) {
            // The same box as the chat's, with the microphone: an answer, or more to the task.
            if let t = todo, !locked {
                Composer(project: chat.meta.project, chatID: chat.id, busy: false, onSend: { s, _, _, _ in add(s, to: t) },
                         draftID: "task:" + id,
                         placeholderText: t.status == .new ? "Add to the task" : t.status == .done ? "Something to add" : "Your answer",
                         attachable: false)
                    .readable()
            }
        }
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .background(Theme.surface)
        .navigationBarTitleDisplayMode(.inline)
        .onChange(of: todo == nil) { _, gone in if gone { dismiss() } }
        // Added to from the box, or changed on another device: what's shown follows, unless it's being edited.
        .onChange(of: todo?.text) { _, new in if let new, !focused { text = new } }
    }

    /// One that needs the user, or is done: what Claude says, and the field to answer or add.
    @ViewBuilder private func worked(_ t: Todo) -> some View {
        let words = t.skipped ?? t.result ?? ""
        let parts = QuickReplies.question(words)
        VStack(alignment: .leading, spacing: 12) {
            if t.status == .done || t.failed == true || parts == nil {
                MarkdownView(text: words)
            } else if let p = parts {
                if !p.rest.isEmpty { MarkdownView(text: p.rest) }
                QuestionBlock(question: p.question, replies: t.replies ?? []) { send($0) }
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.words")
        steps(t)
        if !t.text.isEmpty { said(t.talk == true ? "You wrote" : "The task", t.text) }
        if let a = t.attached { Text(a).font(.ui(13)).foregroundStyle(Theme.muted) }
        Button {
            dismiss()
            run { await chat.deleteTodo(id) }
        } label: { line("Delete", "trash", Theme.red) }
            .buttonStyle(.plain)
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
            .accessibilityIdentifier("task.delete")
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
            send(words)
        }
    }

    private func said(_ title: String, _ s: String) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(title).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
            Text(s).font(.ui(15)).foregroundStyle(Theme.text).textSelection(.enabled)
                .fixedSize(horizontal: false, vertical: true)
        }
    }

    /// What Claude did, as it logged it.
    @ViewBuilder private func steps(_ t: Todo) -> some View {
        if let list = t.steps, !list.isEmpty {
            VStack(alignment: .leading, spacing: 8) {
                Text("Steps").font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
                ForEach(Array(list.enumerated()), id: \.offset) { _, s in
                    HStack(alignment: .firstTextBaseline, spacing: 10) {
                        Text(TimeStamp.clock(s.date)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint)
                        Text(s.text).font(.ui(14.5)).foregroundStyle(Theme.text)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                }
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("task.steps")
        }
    }

    /// Start, or Save once the text is changed.
    private func main(_ t: Todo) -> some View {
        let off = changed ? trimmed.isEmpty && t.attached == nil : !canStart
        return Button {
            if changed {
                focused = false
                let new = trimmed
                run { await chat.editTodo(id, text: new) }
            } else { start(nil) }
        } label: {
            Label(changed ? "Save" : canStart ? "Start" : "Claude is working", systemImage: changed ? "checkmark" : "play.fill")
                .font(.ui(16, .semibold)).foregroundStyle(off ? Theme.muted : Theme.ground)
                .frame(maxWidth: .infinity).frame(height: 48)
                .background(off ? AnyShapeStyle(Theme.raised) : AnyShapeStyle(Theme.aurora), in: Capsule())
        }
        .buttonStyle(.plain)
        .disabled(off)
        .accessibilityIdentifier(changed ? "task.save" : "task.begin")
    }

    private func more(_ t: Todo) -> some View {
        VStack(spacing: 0) {
            if canFollow || t.follows == true {
                Toggle(isOn: Binding(get: { t.follows == true }, set: { on in run { await chat.setTodoFollows(id, on) } })) {
                    line("Continues the previous one", "arrow.turn.down.right", Theme.text)
                }
                .tint(Theme.accent.opacity(0.7))
                .padding(.trailing, 14)
                .accessibilityIdentifier("task.follows")
                divider
            }
            if canStart {
                Button { start(true) } label: { line("Start in this conversation", "text.bubble", Theme.text) }
                divider
                Button { start(false) } label: { line("Start in a new session", "sparkles", Theme.text) }
                divider
            }
            Button {
                dismiss()
                run { await chat.deleteTodo(id) }
            } label: { line("Delete", "trash", Theme.red) }
                .accessibilityIdentifier("task.delete")
        }
        .buttonStyle(.plain)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
    }

    private var divider: some View {
        Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 50)
    }

    private func line(_ title: String, _ icon: String, _ color: Color) -> some View {
        HStack(spacing: 12) {
            Image(systemName: icon).font(.ui(15)).frame(width: 24)
            Text(title).font(.ui(15.5)).padding(.vertical, 6)
            Spacer(minLength: 0)
        }
        .foregroundStyle(color)
        .padding(.horizontal, 14)
        .frame(minHeight: 48)
        .contentShape(Rectangle())
    }
}

extension View {
    /// The tasks: full screen on the phone, a sheet on the Mac (its window is the screen there).
    @ViewBuilder func taskScreen<C: View>(isPresented: Binding<Bool>, onDismiss: @escaping () -> Void,
                                          @ViewBuilder content: @escaping () -> C) -> some View {
        #if targetEnvironment(macCatalyst)
        sheet(isPresented: isPresented, onDismiss: onDismiss, content: content)
        #else
        fullScreenCover(isPresented: isPresented, onDismiss: onDismiss, content: content)
        #endif
    }
}
