import SwiftUI

/// The settings (the user asked, Dec 23): what Claude asks about and what it does by itself, new
/// chats, notifications, the Mac. Kept on the Mac (settings.go), the same for every device, and in
/// effect from the next message. Opened by the gear over the list, in place of the "…" menu, whose
/// lines are at the end here.
struct SettingsSheet: View {
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @State private var error: String?
    @State private var confirmForget = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 26) {
                Text("Settings").font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                if let s = store.settings {
                    conversations(s)
                    newChats(s)
                    notifications(s)
                } else {
                    Text(store.connection == .online && store.listLoaded
                         ? "The server on your Mac is from before the settings. They show up here once it restarts."
                         : "The settings are kept on your Mac. They show up here once it's connected.")
                        .font(.ui(15)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                        .accessibilityIdentifier("settings.none")
                }
                mac
            }
            .padding(.horizontal, 22)
            .padding(.top, 28)
            .padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .macCloseButton()
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .alert("Couldn't save it", isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    // MARK: Sections

    private func conversations(_ s: ServerSettings) -> some View {
        section("Conversations") {
            if s.language != nil {
                choice("Claude's language", id: "language", \.language, .language, [
                    Option("user", "The one I write in", "Claude answers in the language of your messages, in chats and tasks."),
                    Option("russian", "Always Russian", "Whatever language you write in, in chats and tasks."),
                    Option("english", "Always English", "Whatever language you write in, in chats and tasks."),
                    Option("claude", "As in Claude Code", "What's set for Claude Code on your Mac, the same as in the terminal."),
                ])
                divider
            }
            choice("A new task in a long chat", id: "newTask", \.newTask, .newTask, [
                Option("ask", "Ask me", "Claude offers a new session, and you pick: start fresh or continue here."),
                Option("fresh", "Start fresh", "Claude saves its notes and starts a new session by itself, without asking."),
                Option("stay", "Stay here", "Claude goes on in the same conversation and doesn't ask."),
            ])
            if s.newTask != "stay" {
                divider
                choice("A chat is long from", id: "longFrom", \.longFrom, .longFrom,
                       lengths(s.longFrom).map { Option($0, "\($0 / 1000)k tokens", "The size of the conversation, the number under the chat's name.") })
            }
            divider
            choice("Work for another project", id: "otherProject", \.otherProject, .otherProject, [
                Option("ask", "Ask me", "Claude offers to move it to that project's chat before starting."),
                Option("here", "Do it here", "Claude does it in the chat where you asked."),
            ])
            if let on = s.workTasks {
                divider
                Toggle(isOn: Binding(get: { on }, set: { save(\.workTasks, .workTasks, $0) })) {
                    texts("Work becomes tasks", "What you ask for in a project's chat is done as a task, in a session of its own. Off: right in the chat.")
                }
                .tint(Theme.accent.opacity(0.7))
                .padding(.horizontal, 16).padding(.vertical, 12)
                .accessibilityIdentifier("settings.workTasks")
            }
            divider
            toggle("Quick replies", "Buttons with possible answers under Claude's questions.", id: "quickReplies", \.quickReplies, .quickReplies)
        }
    }

    private func newChats(_ s: ServerSettings) -> some View {
        let all = (store.models.isEmpty ? Models.fallback : store.models).filter { !$0.openRouter }
        var options = all.filter { $0.overflow != true }.map { m in
            m.value == "default"
                ? Option("", "Default", "Claude Code's own choice" + (Composer.note(m).map { ", now \($0)." } ?? "."))
                : Option(m.value, m.displayName, "Every new chat starts with it. Each chat's own is in its composer.")
        }
        if !options.contains(where: { $0.value == s.model }) {
            options.append(Option(s.model, s.model.isEmpty ? "Default" : Models.label((s.model, nil), list: all), "Every new chat starts with it."))
        }
        return section("New chats") { choice("Model", id: "model", \.model, .model, options) }
    }

    private func notifications(_ s: ServerSettings) -> some View {
        section("Notifications") {
            toggle("Claude needs you", "It asks something, or stopped unexpectedly.", id: "pushWaiting", \.pushWaiting, .pushWaiting)
            divider
            toggle("Answers", "Claude is done.", id: "pushAnswers", \.pushAnswers, .pushAnswers)
            divider
            toggle("A task is done", "Without a sound, with what came of it.", id: "pushTaskDone", \.pushTaskDone, .pushTaskDone)
            divider
            toggle("A task needs you", "With its question. The other tasks go on meanwhile.", id: "pushTaskBlocked", \.pushTaskBlocked, .pushTaskBlocked)
            divider
            toggle("The tasks stopped", "None of them can go on, and why.", id: "pushTaskStop", \.pushTaskStop, .pushTaskStop)
            if s.pushAnswers || s.pushWaiting || s.pushTaskDone || s.pushTaskBlocked || s.pushTaskStop {
                divider
                toggle("Show the text", "Off: only the chat's name on the lock screen.", id: "pushText", \.pushText, .pushText)
            }
        }
    }

    private var mac: some View {
        section("Mac") {
            HStack(spacing: 12) {
                Text(store.mac?.name ?? "").font(.ui(15.5, .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 8)
                Text(store.connection == .online ? "Connected" : store.connection == .connecting ? "Connecting" : "Offline")
                    .font(.ui(14)).foregroundStyle(store.connection == .online ? Theme.green : Theme.muted)
            }
            .padding(.horizontal, 16).frame(minHeight: 50)
            if let l = store.limits?.current(), let f = l.fiveHour {
                divider
                HStack(spacing: 12) {
                    Text("Claude's limits").font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Spacer(minLength: 8)
                    Text("5 hours \(Int(f * 100))%" + (l.week.map { " · week \(Int($0 * 100))%" } ?? ""))
                        .font(.ui(14).monospacedDigit()).foregroundStyle(Theme.muted)
                }
                .padding(.horizontal, 16).frame(minHeight: 50)
            }
            divider
            Button { confirmForget = true } label: {
                Text("Forget this Mac").font(.ui(15.5, .semibold)).foregroundStyle(Theme.red)
                    .frame(maxWidth: .infinity, minHeight: 50, alignment: .leading)
                    .padding(.horizontal, 16)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("settings.forget")
            .confirmationDialog("Forget this Mac?", isPresented: $confirmForget, titleVisibility: .visible) {
                Button("Forget", role: .destructive) {
                    dismiss()
                    store.unpair()
                }
            } message: {
                Text("The chats stay on the Mac. To see them here again, pair with a new link from `hegemon pair`.")
            }
        }
    }

    // MARK: Rows

    private struct Option<V: Hashable>: Identifiable {
        let value: V, name: String, note: String
        var id: V { value }
        init(_ value: V, _ name: String, _ note: String) { self.value = value; self.name = name; self.note = note }
    }

    private func lengths(_ now: Int) -> [Int] {
        let usual = [50_000, 100_000, 150_000, 200_000, 300_000, 500_000]
        return usual.contains(now) ? usual : (usual + [now]).sorted()
    }

    private func section(_ title: String, @ViewBuilder _ rows: () -> some View) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(title).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted).padding(.leading, 16)
            VStack(spacing: 0) { rows() }
                .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        }
    }

    private var divider: some View {
        Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 16)
    }

    private func texts(_ title: String, _ note: String) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
            Text(note).font(.ui(13)).foregroundStyle(Theme.muted)
        }
        .multilineTextAlignment(.leading)
        .fixedSize(horizontal: false, vertical: true)
    }

    /// The setting, what the chosen value means under it, and the value, which opens the others.
    private func choice<V: Hashable>(_ title: String, id: String, _ key: WritableKeyPath<ServerSettings, V>,
                                     _ name: ServerSettings.CodingKeys, _ options: [Option<V>]) -> some View {
        let now = store.settings?[keyPath: key]
        let chosen = options.first { $0.value == now }
        return Menu {
            ForEach(options) { o in
                Toggle(o.name, isOn: Binding(get: { o.value == now }, set: { _ in save(key, name, o.value) }))
            }
        } label: {
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Spacer(minLength: 8)
                    HStack(spacing: 5) {
                        Text(chosen?.name ?? "")
                        Image(systemName: "chevron.up.chevron.down").font(.ui(10.5, .semibold))
                    }
                    .font(.ui(14.5, .medium)).foregroundStyle(Theme.accent)
                    .fixedSize()
                }
                Text(chosen?.note ?? "").font(.ui(13)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .multilineTextAlignment(.leading)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 16).padding(.vertical, 12)
            .contentShape(Rectangle())
        }
        .menuOrder(.fixed)
        .buttonStyle(.plain)
        .accessibilityLabel(title)
        .accessibilityValue(chosen?.name ?? "")
        .accessibilityIdentifier("settings." + id)
    }

    private func toggle(_ title: String, _ note: String, id: String, _ key: WritableKeyPath<ServerSettings, Bool>,
                        _ name: ServerSettings.CodingKeys) -> some View {
        Toggle(isOn: Binding(get: { store.settings?[keyPath: key] ?? true }, set: { save(key, name, $0) })) {
            texts(title, note)
        }
        .tint(Theme.accent.opacity(0.7))
        .padding(.horizontal, 16).padding(.vertical, 12)
        .accessibilityIdentifier("settings." + id)
    }

    private func save<V: Equatable>(_ key: WritableKeyPath<ServerSettings, V>, _ name: ServerSettings.CodingKeys, _ value: V) {
        Haptics.tap()
        Task { if let e = await store.set(key, name, value) { error = e } }
    }
}
