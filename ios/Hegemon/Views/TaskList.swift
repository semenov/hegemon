import SwiftUI

/// Above the composer: "Tasks · 3" while the chat has any, and "+ Task" while Claude works
/// (backend/todos.go; the user asked, Dec 23: something else to do comes up then, and as a message
/// it lands in the middle of that work). "+ Task" comes before the text: they want to know it's a
/// task before dictating it. Turned on, that button is a tab of the composer's box (`TabShape`), so
/// it's plain that what's written there is a task: the box is drawn right after this, over it.
struct TasksLine: View {
    let todos: [Todo]
    let busy: Bool
    /// Auto mode is on (backend/auto.go): "Auto · 3", with a moon.
    var auto = false
    /// When a task was last added from here: it lights up, to show where the message went.
    var added: Date?
    @Binding var asTask: Bool
    let open: () -> Void
    @State private var lit = false

    /// Between the line and the box.
    private static let gap: CGFloat = 8

    /// Stays while it's on, Claude done or not: it's the way to turn it off.
    private var shown: Bool { busy || asTask || !todos.isEmpty }

    var body: some View {
        VStack(spacing: 0) {
            if shown {
                HStack(spacing: 8) {
                    if !todos.isEmpty {
                        count.transition(.opacity.combined(with: .scale(scale: 0.9, anchor: .leading)))
                    }
                    Spacer(minLength: 0)
                    toggle
                }
                .padding(.bottom, Self.gap)
                .transition(.opacity)
            }
        }
        // Only the line's own: around the composer it would take that off the keyboard's curve.
        .animation(.snappy(duration: 0.25), value: shown)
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
            HStack(spacing: 7) {
                if todos.contains(where: { $0.starting == true }) {
                    ProgressView().controlSize(.mini).tint(Theme.accent)
                } else {
                    Image(systemName: auto ? "moon.fill" : "checklist").foregroundStyle(auto ? Theme.accent : Theme.violet)
                }
                Text("\(auto ? "Auto" : "Tasks") · \(todos.count)")
                    .foregroundStyle(Theme.text.opacity(0.9))
                    .contentTransition(.numericText())
            }
            .chip(fill: Theme.violet.opacity(lit ? 0.45 : 0), line: lit ? Theme.violet : Theme.line)
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("tasks.open")
    }

    private var toggle: some View {
        Button {
            Haptics.tap()
            asTask.toggle()
        } label: {
            HStack(spacing: 6) {
                Image(systemName: "plus")
                    .rotationEffect(.degrees(asTask ? 45 : 0)) // a cross: tap again to turn it off
                Text("Task")
            }
            .foregroundStyle(asTask ? Theme.ground : Theme.text.opacity(0.9))
            .chipLabel()
            .background {
                let tab = TabShape(gap: Self.gap, joined: asTask ? 1 : 0)
                ZStack {
                    tab.fill(Theme.surface)
                    tab.fill(Theme.violet).opacity(asTask ? 1 : 0)
                    Capsule().strokeBorder(Theme.line).opacity(asTask ? 0 : 1)
                }
            }
            .contentShape(Capsule())
            .animation(.snappy(duration: 0.2), value: asTask)
            // That's for its colors: it turns off as the keyboard closes, and without this the
            // chip took its place on that animation, ahead of the composer.
            .geometryGroup()
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("tasks.new")
        .accessibilityLabel("New task")
        .accessibilityAddTraits(asTask ? .isSelected : [])
    }
}

private extension View {
    func chip(fill: Color, line: Color) -> some View {
        chipLabel()
            .background(fill, in: Capsule())
            .background(Theme.surface, in: Capsule())
            .overlay(Capsule().strokeBorder(line))
            .contentShape(Capsule())
    }

    func chipLabel() -> some View {
        font(.ui(13.5, .medium).monospacedDigit())
            .padding(.horizontal, 14)
            .frame(height: 34)
    }
}

/// "+ Task": a capsule when off (`joined` 0); on (1), a tab that grows out of the composer's box at
/// its right end. It goes on down behind the box, which covers the rest and, by its own round
/// corner, cuts the tab's edge; on the left it flares into the box's outline.
private struct TabShape: Shape {
    let gap: CGFloat
    var joined: CGFloat
    /// Down to where the box's round corner ends. One row of it is only twice that high: further
    /// down, the tab stuck out at the lower corner.
    private let behind: CGFloat = 28

    var animatableData: CGFloat {
        get { joined }
        set { joined = newValue }
    }

    func path(in r: CGRect) -> Path {
        let p = min(max(joined, 0), 1) // the spring goes past both ends
        let box = r.maxY + gap // the box's top edge
        let bottom = r.maxY + (gap + behind) * p
        let top = r.height / 2 - 3 * p, low = r.height / 2 * (1 - p)
        var path = Path()
        path.addRoundedRect(in: CGRect(x: r.minX, y: r.minY, width: r.width, height: bottom - r.minY),
                            cornerRadii: .init(topLeading: top, bottomLeading: low, bottomTrailing: low, topTrailing: top))
        // Once the tab has reached the box.
        let flare = 12 * max(0, (p - 0.6) / 0.4)
        if flare > 0 {
            var f = Path()
            f.move(to: CGPoint(x: r.minX - flare, y: box + 1))
            f.addLine(to: CGPoint(x: r.minX - flare, y: box))
            f.addQuadCurve(to: CGPoint(x: r.minX, y: box - flare), control: CGPoint(x: r.minX, y: box))
            f.addLine(to: CGPoint(x: r.minX + 1, y: box - flare))
            f.addLine(to: CGPoint(x: r.minX + 1, y: box + 1))
            f.closeSubpath()
            path = path.union(f)
        }
        return path
    }
}

/// The chat's tasks: start one, change its text, put them in order (press and drag), delete.
struct TaskList: View {
    let chat: ChatModel
    /// A task began: back to the chat.
    let started: () -> Void
    @State private var editing: Todo?
    /// Tasks shown with their whole text: under a title there are two lines of it.
    @State private var unfolded: Set<String> = []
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
            if a.now != nil { return a.on ? "Doing them one after another. What needs you is skipped." : "Stops after this task." }
            if a.on { return "Begins when Claude is done." }
            if let w = a.why { return "Off: \(w)." }
        }
        return "All of them one after another, with no questions. For the night."
    }

    private var autoSwitch: some View {
        Toggle(isOn: Binding(get: { auto?.on == true }, set: { on in run { await chat.setAuto(on) } })) {
            HStack(spacing: 12) {
                Image(systemName: auto?.active == true ? "moon.fill" : "moon")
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

    var body: some View {
        List {
            VStack(alignment: .leading, spacing: 6) {
                Text("Tasks").font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                Text(busy ? "Claude is working. You can start a task when it's done."
                     : "Start one in a new session, or go on with it in this conversation.")
                    .font(.ui(14)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .padding(.top, 8)
            .plainRow()
            if !openRouter { autoSwitch.plainRow() }
            ForEach(chat.todos) { t in
                row(t)
                    .plainRow()
                    .swipeActions(edge: .trailing) {
                        if t.running != true {
                            Button("Delete", systemImage: "trash", role: .destructive) { run { await chat.deleteTodo(t.id) } }
                        }
                    }
            }
            .onMove { from, to in run { await chat.moveTodos(from: from, to: to) } }
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        .macCloseButton()
        .padding(.top, 14)
        .presentationDetents([.medium, .large])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .overlay {
            if chat.todos.isEmpty {
                Text("No tasks").font(.ui(15)).foregroundStyle(Theme.faint)
            }
        }
        .sheet(item: $editing) { t in
            TaskEditor(text: t.text, attached: t.attached) { new in
                editing = nil
                run { await chat.editTodo(t.id, text: new) }
            }
        }
        .alert("Couldn't do that", isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    private func run(_ call: @escaping () async -> String?) {
        Task { if let e = await call() { error = e } }
    }

    private func start(_ t: Todo, here: Bool) {
        Task {
            if let e = await chat.startTodo(t.id, here: here) { error = e } else { started() }
        }
    }

    private func row(_ t: Todo) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(alignment: .top, spacing: 12) {
                VStack(alignment: .leading, spacing: 4) {
                    let whole = unfolded.contains(t.id)
                    if let title = t.title {
                        Text(title).font(.ui(16, .semibold)).foregroundStyle(Theme.text)
                            .fixedSize(horizontal: false, vertical: true)
                            .accessibilityIdentifier("task.title")
                        Text(t.text).font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(whole ? nil : 2)
                    } else if !t.text.isEmpty {
                        Text(t.text).font(.ui(16)).foregroundStyle(Theme.text).lineLimit(whole ? nil : 6)
                    }
                    if t.follows == true {
                        Label("Continues the previous one", systemImage: "arrow.turn.down.right")
                            .font(.ui(13)).foregroundStyle(Theme.violet)
                    }
                    if let why = t.skipped {
                        Text("Not done: \(why)").font(.ui(14)).foregroundStyle(Theme.attention)
                            .fixedSize(horizontal: false, vertical: true)
                            .accessibilityIdentifier("task.skipped")
                    }
                    Text([t.date.map(\.short), t.attached].compactMap { $0 }.joined(separator: " · "))
                        .font(.ui(12.5)).foregroundStyle(Theme.faint).lineLimit(1).truncationMode(.middle)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .contentShape(Rectangle())
                .onTapGesture {
                    withAnimation(.snappy(duration: 0.25)) { unfolded.formSymmetricDifference([t.id]) }
                }
                if let b = t.thumb, let d = Data(base64Encoded: b), let img = UIImage(data: d) {
                    Image(uiImage: img).resizable().scaledToFill()
                        .frame(width: 52, height: 52)
                        .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
                }
            }
            HStack(spacing: 8) {
                if t.running == true {
                    ProgressView().controlSize(.small).tint(Theme.accent)
                    Text(auto?.until == nil ? "Claude is on it" : "It goes on later").font(.ui(13.5)).foregroundStyle(Theme.muted)
                } else if t.starting == true {
                    ProgressView().controlSize(.small).tint(Theme.accent)
                    Text("Saving the notes, then it starts").font(.ui(13.5)).foregroundStyle(Theme.muted)
                } else {
                    // The user chooses each time (they asked, Dec 23): a task is often a follow-up, and
                    // a new session knows nothing of what it's about.
                    Menu {
                        Button { start(t, here: true) } label: {
                            Text("Continue here")
                            Text("Claude remembers this conversation")
                            Image(systemName: "text.bubble")
                        }
                        Button { start(t, here: false) } label: {
                            Text("New session")
                            Text("Claude saves its notes and starts fresh")
                            Image(systemName: "sparkles")
                        }
                    } label: {
                        Label("Start", systemImage: "play.fill")
                            .font(.ui(14, .semibold))
                            .foregroundStyle(canStart ? Theme.accent : Theme.faint)
                            .padding(.horizontal, 16)
                            .frame(height: 36)
                            .background(Theme.ground, in: Capsule())
                    }
                    .menuOrder(.fixed)
                    .buttonStyle(.plain)
                    .disabled(!canStart)
                    .accessibilityIdentifier("task.start")
                    Spacer(minLength: 0)
                    Menu {
                        Button("Edit", systemImage: "pencil") { editing = t }
                        if !openRouter, t.id != chat.todos.first?.id || t.follows == true {
                            // Auto mode does it in the same session as the one above it.
                            Toggle("Continues the previous one", systemImage: "arrow.turn.down.right", isOn: Binding(
                                get: { t.follows == true }, set: { on in run { await chat.setTodoFollows(t.id, on) } }))
                        }
                        Button("Delete", systemImage: "trash", role: .destructive) { run { await chat.deleteTodo(t.id) } }
                    } label: {
                        Image(systemName: "ellipsis")
                            .font(.ui(16, .semibold)).foregroundStyle(Theme.muted)
                            .frame(width: 44, height: 36)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("task.more")
                }
            }
        }
        .padding(14)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.row")
    }
}

private extension View {
    func plainRow() -> some View {
        listRowBackground(Color.clear)
            .listRowSeparator(.hidden)
            .listRowInsets(EdgeInsets(top: 5, leading: 18, bottom: 5, trailing: 18))
    }
}

private struct TaskEditor: View {
    @State var text: String
    let attached: String?
    let save: (String) -> Void
    @FocusState private var focused: Bool

    private var trimmed: String { text.trimmingCharacters(in: .whitespacesAndNewlines) }

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            Text("Edit the task").font(.ui(20, .semibold)).foregroundStyle(Theme.text)
            TextField("What to do", text: $text, axis: .vertical)
                .font(.ui(16.5)).foregroundStyle(Theme.text).tint(Theme.accent)
                .lineLimit(3...12)
                .focused($focused)
                .padding(14)
                .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                .accessibilityIdentifier("task.text")
            if let attached { Text(attached).font(.ui(13)).foregroundStyle(Theme.muted) }
            Button { save(trimmed) } label: {
                Text("Save")
                    .font(.ui(16, .semibold)).foregroundStyle(Theme.ground)
                    .frame(maxWidth: .infinity).frame(height: 48)
                    .background(Theme.aurora, in: Capsule())
            }
            .buttonStyle(.plain)
            .disabled(trimmed.isEmpty && attached == nil)
            .accessibilityIdentifier("task.save")
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 22)
        .padding(.top, 26)
        .macCloseButton()
        .presentationDetents([.medium, .large])
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .onAppear { focused = true }
    }
}
