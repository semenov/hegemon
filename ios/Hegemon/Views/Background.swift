import SwiftUI

/// What Claude left running in the background (backend/background.go, background_live.go): a command or
/// an agent that goes on after its turn. The user asked, Dec 23, for a better place for it.

/// How long since then: "45s", "12m 3s", "3h 12m".
private func clock(_ ms: Double) -> String {
    let s = max(0, Int(Date().timeIntervalSince1970 - ms / 1000))
    return tr(s < 60 ? "\(s)s" : s < 3600 ? "\(s / 60)m \(s % 60)s" : "\(s / 3600)h \(s / 60 % 60)m",
              s < 60 ? "\(s) с" : s < 3600 ? "\(s / 60) мин \(s % 60) с" : "\(s / 3600) ч \(s / 60 % 60) мин")
}

/// At the end of a conversation, where "Working…" is while a turn runs: the turn is over, the work isn't.
/// A line each, with the last thing it wrote; a tap opens them with their output.
struct BackgroundLines: View {
    let chat: ChatModel
    @State private var open = false

    var body: some View {
        let tasks = chat.state.background ?? []
        VStack(spacing: 0) {
            if !tasks.isEmpty {
                Button {
                    Haptics.tap()
                    hideKeyboard()
                    open = true
                } label: {
                    VStack(alignment: .leading, spacing: 12) {
                        ForEach(tasks) { line($0) }
                    }
                    .padding(.horizontal, 14).padding(.vertical, 11)
                    .background(Theme.surface, in: .rect(cornerRadius: 16, style: .continuous))
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .padding(.top, 16)
                .transition(.opacity)
                .accessibilityIdentifier("bg.lines")
            }
        }
        .animation(.snappy(duration: 0.28), value: tasks.map(\.id))
        .sheet(isPresented: $open) { BackgroundSheet(chat: chat) }
    }

    private func line(_ t: BgTask) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            Image(systemName: t.type == "agent" ? "person.2" : "timer")
                .font(.ui(13, .semibold)).foregroundStyle(Theme.accent).frame(width: 20)
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Text(t.name).font(.ui(14.5, .medium)).foregroundStyle(Theme.text).lineLimit(1)
                    Spacer(minLength: 4)
                    if let start = t.start {
                        TimelineView(.periodic(from: .now, by: 1)) { _ in
                            Text(clock(start)).font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
                        }
                        .fixedSize()
                    }
                }
                // Always there, or the chat's end would move with the first output.
                Text(t.last?.isEmpty == false ? t.last! : t.type == "agent" ? tr("Started", "Запущен") : tr("No output yet", "Вывода пока нет"))
                    .font(t.type == "agent" ? .ui(12.5) : .code(11.5)).foregroundStyle(Theme.muted)
                    .lineLimit(1).truncationMode(.tail)
            }
        }
    }
}

/// Each with its output as it's written.
struct BackgroundSheet: View {
    let chat: ChatModel
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        let tasks = chat.state.background ?? []
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                Text(tr("In the background", "В фоне")).font(.ui(20, .semibold)).foregroundStyle(Theme.text)
                ForEach(tasks) { t in
                    VStack(alignment: .leading, spacing: 10) {
                        BackgroundTasks(tasks: [t], chat: chat, title: false)
                        // As many lines as fit the half-height sheet: the newest are the last.
                        if t.type != "agent" { LiveOutput(task: t.task, chat: chat, limit: 13) }
                    }
                }
            }
            .padding(.horizontal, 20).padding(.top, 26).padding(.bottom, 24)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .presentationDetents([.medium, .large])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .onChange(of: tasks.isEmpty) { _, none in if none { dismiss() } } // the end is in the chat
    }
}

/// The end of what a running command has written, read again every two seconds while it's on the screen.
struct LiveOutput: View {
    let task: String
    let chat: ChatModel
    var limit = 20
    @State private var text = ""
    /// A server from before Dec 24 can't say.
    @State private var unknown = false

    private struct Answer: Decodable { var output: String }

    var body: some View {
        Group {
            if text.isEmpty {
                Text(unknown ? tr("Runs in the background; its output comes here when it ends.", "Работает в фоне; вывод появится здесь, когда закончится.") : tr("No output yet", "Вывода пока нет"))
                    .font(.ui(13.5)).foregroundStyle(Theme.faint)
            } else {
                OutputBox(text: text, color: Theme.text.opacity(0.85), limit: limit, tail: true)
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("bg.output")
        .task(id: task) {
            while !Task.isCancelled {
                do {
                    let data = try await chat.backgroundOutput(task)
                    let now = try JSONDecoder().decode(Answer.self, from: data).output
                    if now != text { text = now }
                } catch is AppStore.StoreError {
                    unknown = true
                    return
                } catch {} // offline for a moment
                try? await Task.sleep(for: .seconds(2))
            }
        }
    }
}

/// What runs, how long, and a Stop (the user's own; Claude hears of it as of any end): in the session
/// panel, and over the output in the sheet.
struct BackgroundTasks: View {
    let tasks: [BgTask]
    let chat: ChatModel
    var title = true
    @State private var stopping: Set<String> = []

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if title { Text(tr("In the background", "В фоне")).font(.ui(13, .medium)).foregroundStyle(Theme.muted) }
            VStack(spacing: 0) {
                ForEach(Array(tasks.enumerated()), id: \.element.id) { i, t in
                    if i > 0 { Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 50) }
                    HStack(spacing: 12) {
                        Image(systemName: t.type == "agent" ? "person.2" : "terminal")
                            .font(.ui(14, .semibold)).foregroundStyle(Theme.accent)
                            .frame(width: 24)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(t.name)
                                .font(.ui(15, .medium)).foregroundStyle(Theme.text)
                                .lineLimit(2)
                            if let start = t.start {
                                TimelineView(.periodic(from: .now, by: 1)) { _ in
                                    Text(state(t, start))
                                        .font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint)
                                }
                            }
                        }
                        Spacer(minLength: 8)
                        Button {
                            stopping.insert(t.task)
                            chat.stopTask(t.task)
                        } label: {
                            Group {
                                if stopping.contains(t.task) {
                                    ProgressView().controlSize(.mini).tint(Theme.muted)
                                } else {
                                    Text(tr("Stop", "Стоп")).font(.ui(14, .medium)).foregroundStyle(Theme.red)
                                }
                            }
                            .frame(width: 58, height: 30)
                            .background(Theme.surface, in: .capsule)
                        }
                        .buttonStyle(.plain)
                        .disabled(stopping.contains(t.task))
                        .accessibilityIdentifier("bg.stop")
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 11)
                }
            }
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        }
    }

    /// "Command · 12m 3s · quiet for 8m": one that says nothing for long may hang.
    private func state(_ t: BgTask, _ start: Double) -> String {
        var s = (t.type == "agent" ? tr("Agent", "Агент") : tr("Command", "Команда")) + " · " + clock(start)
        if let w = t.wrote, Date().timeIntervalSince1970 * 1000 - w > 120_000 { s += tr(" · quiet for ", " · молчит ") + clock(w) }
        return s
    }
}

/// On a task's page: the commands it has handed over, each with a Stop, what the task does then, and its output as it's written.
struct LongRuns: View {
    let task: Todo
    let chat: ChatModel

    var body: some View {
        let runs = task.long ?? []
        VStack(alignment: .leading, spacing: 14) {
            ForEach(runs) { r in
                VStack(alignment: .leading, spacing: 10) {
                    BackgroundTasks(tasks: [r], chat: chat, title: false)
                    LiveOutput(task: r.task, chat: chat, limit: 8)
                    if let then = r.then, !then.isEmpty {
                        LinkedText(tr("Then: \(MD.plain(then))", "Потом: \(MD.plain(then))"), size: 15).foregroundStyle(Theme.muted)
                            .fixedSize(horizontal: false, vertical: true)
                            .accessibilityIdentifier("long.then")
                    }
                }
            }
            if task.waitsForRun {
                Text(note).font(.ui(13.5)).foregroundStyle(Theme.faint)
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("long.note")
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.long")
    }

    private var note: String {
        switch task.keeps {
        case "folder": tr("It uses the project's own folder, so other tasks that change files wait too.", "Она работает прямо в папке проекта, поэтому другие задачи, которые меняют файлы, тоже ждут.")
        case "copies": tr("Too many copies of the project are kept by waiting tasks, so the next one waits too.", "Копий проекта у ждущих задач уже много, поэтому следующая тоже ждёт.")
        case "disk": tr("The disk is nearly full, so there's no copy of the project for the next task, and it waits too.", "На диске почти нет места на ещё одну копию проекта, поэтому следующая задача тоже ждёт.")
        default: tr("\(task.agent) has started a long process and waits for its end, then goes on with the task by itself. Other tasks go on meanwhile.", "\(task.agent) ждёт, когда закончится долгий процесс, и потом сам продолжит задачу. Другие задачи тем временем идут.")
        }
    }
}

/// On a task's card and page: Claude's turn may be over, and this still runs. Of a long command also the last line it wrote.
struct BackgroundNote: View {
    let task: Todo

    var body: some View {
        if let runs = task.long, let first = runs.first, task.status == .new || task.status == .running {
            VStack(alignment: .leading, spacing: 3) {
                line(first, of: runs.count)
                if task.waitsInLine == nil, let last = first.last, !last.isEmpty { // in line it only says that it waits: LineNote
                    Text(last).font(.code(12)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.tail)
                        .padding(.leading, 20)
                        .accessibilityIdentifier("task.lastLine")
                }
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("task.longNote")
        } else if task.status == .running, let all = task.background, let first = all.first {
            line(first, of: all.count).accessibilityIdentifier("task.background")
        }
    }

    private func line(_ first: BgTask, of n: Int) -> some View {
        HStack(spacing: 6) {
            Image(systemName: "timer").font(.ui(12, .semibold)).foregroundStyle(Theme.accent)
            Text(first.name + (n > 1 ? tr(" and \(n - 1) more", " и ещё \(n - 1)") : "")).lineLimit(1)
            if let start = first.start {
                TimelineView(.periodic(from: .now, by: 1)) { _ in
                    Text(clock(start)).monospacedDigit().foregroundStyle(Theme.faint)
                }
                .fixedSize()
            }
        }
        .font(.ui(13)).foregroundStyle(Theme.muted)
        .accessibilityElement(children: .combine)
    }
}
