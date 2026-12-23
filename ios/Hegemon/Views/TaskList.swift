import SwiftUI

/// "Tasks · 3" above the composer, while the chat has any (backend/todos.go; the user asked,
/// Dec 23: something else to do comes up while Claude works, and as a message it lands in the
/// middle of that work).
struct TasksLine: View {
    let todos: [Todo]
    /// When a task was last added from here: it lights up, to show where the message went.
    var added: Date?
    let open: () -> Void
    @State private var lit = false

    var body: some View {
        HStack {
            Button {
                Haptics.tap()
                open()
            } label: {
                HStack(spacing: 7) {
                    if todos.contains(where: { $0.starting == true }) {
                        ProgressView().controlSize(.mini).tint(Theme.accent)
                    } else {
                        Image(systemName: "checklist").foregroundStyle(Theme.violet)
                    }
                    Text("Tasks · \(todos.count)")
                        .foregroundStyle(Theme.text.opacity(0.9))
                        .contentTransition(.numericText())
                }
                .font(.ui(13.5, .medium).monospacedDigit())
                .padding(.horizontal, 14)
                .frame(height: 34)
                .background(Theme.violet.opacity(lit ? 0.45 : 0), in: Capsule())
                .background(Theme.surface, in: Capsule())
                .overlay(Capsule().strokeBorder(lit ? Theme.violet : Theme.line))
                .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("tasks.open")
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 12)
        .padding(.top, 6)
        // `initial`: the first task brings the line itself.
        .onChange(of: added, initial: true) {
            guard let added, Date().timeIntervalSince(added) < 2 else { return }
            withAnimation(.easeOut(duration: 0.15)) { lit = true }
            withAnimation(.easeInOut(duration: 0.7).delay(0.5)) { lit = false }
        }
    }
}

/// The chat's tasks: start one, change its text, put them in order (press and drag), delete.
struct TaskList: View {
    let chat: ChatModel
    /// A task began: back to the chat.
    let started: () -> Void
    @State private var editing: Todo?
    @State private var error: String?

    private var busy: Bool { chat.state.busy }

    var body: some View {
        List {
            VStack(alignment: .leading, spacing: 6) {
                Text("Tasks").font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                Text(busy ? "Claude is working. You can start a task when it's done."
                     : "Start opens a new session. Claude first saves what matters from this one to the project's notes.")
                    .font(.ui(14)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .padding(.top, 8)
            .plainRow()
            ForEach(chat.todos) { t in
                row(t)
                    .plainRow()
                    .swipeActions(edge: .trailing) {
                        Button("Delete", systemImage: "trash", role: .destructive) { run { await chat.deleteTodo(t.id) } }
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
                    if !t.text.isEmpty {
                        Text(t.text).font(.ui(16)).foregroundStyle(Theme.text).lineLimit(6)
                    }
                    Text([t.date.map(\.short), t.attached].compactMap { $0 }.joined(separator: " · "))
                        .font(.ui(12.5)).foregroundStyle(Theme.faint).lineLimit(1).truncationMode(.middle)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                if let b = t.thumb, let d = Data(base64Encoded: b), let img = UIImage(data: d) {
                    Image(uiImage: img).resizable().scaledToFill()
                        .frame(width: 52, height: 52)
                        .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
                }
            }
            HStack(spacing: 8) {
                if t.starting == true {
                    ProgressView().controlSize(.small).tint(Theme.accent)
                    Text("Saving the notes, then it starts").font(.ui(13.5)).foregroundStyle(Theme.muted)
                } else {
                    Button { start(t, here: false) } label: {
                        Label("Start", systemImage: "play.fill")
                            .font(.ui(14, .semibold))
                            .foregroundStyle(busy ? Theme.faint : Theme.accent)
                            .padding(.horizontal, 16)
                            .frame(height: 36)
                            .background(Theme.ground, in: Capsule())
                    }
                    .buttonStyle(.plain)
                    .disabled(busy)
                    .accessibilityIdentifier("task.start")
                    Spacer(minLength: 0)
                    Menu {
                        Button("Start in this conversation", systemImage: "text.bubble") { start(t, here: true) }.disabled(busy)
                        Button("Edit", systemImage: "pencil") { editing = t }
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
