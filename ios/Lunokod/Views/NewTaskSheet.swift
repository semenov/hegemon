import SwiftUI

/// A new task from the screen of all tasks: which project, and the words, typed or dictated. The keyboard stays down on the phone: the projects are
/// in sight then, and the microphone is large.
struct NewTaskSheet: View {
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @State private var project: String?
    /// As they were on opening: the rows don't change places under a finger.
    @State private var order: [String] = []
    @State private var query = ""
    @State private var sending = false
    @State private var error: String?
    @FocusState private var searching: Bool

    private var lastKey: String { "newTaskProject." + (store.mac?.id ?? "") }
    private var key: String { Composer.draftKey(store.mac?.id, Self.draft) }
    private static let draft = "newtask"

    /// The names shown: a connected folder's may have any letters.
    private var names: [String] {
        let q = query.trimmingCharacters(in: .whitespaces)
        return q.isEmpty ? order : order.filter { $0.localizedCaseInsensitiveContains(q) }
    }

    var body: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 0) {
                Text(tr("New task", "Новая задача")).font(.ui(22, .semibold)).foregroundStyle(Theme.text).besideCross()
                    .padding(.bottom, 6)
                Text(tr("Say it as in the project's chat: its agent writes the task up and starts it.", "Скажите, как в чате проекта: агент сам оформит задачу и начнёт."))
                    .font(.ui(15)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                if let error {
                    Text(error).font(.ui(14)).foregroundStyle(Theme.red).padding(.top, 12).fixedSize(horizontal: false, vertical: true)
                        .accessibilityIdentifier("newtask.error")
                }
                if order.count > 1 { projects }
            }
            .padding(.horizontal, 20).padding(.top, 28).padding(.bottom, 16)
        }
        .scrollDismissesKeyboard(.immediately)
        .disabled(sending)
        .safeAreaInset(edge: .bottom, spacing: 0) {
            if let project {
                Composer(project: project, agent: store.engine(in: project), busy: false, onSend: { send($0, Enclosed(images: $1, files: $2, secrets: $3)) },
                         draftID: Self.draft, placeholderText: tr("Task for \(project)", "Задача для \(project)"))
                    .disabled(sending)
                    .overlay(alignment: .top) { if sending { ProgressView().tint(Theme.accent).offset(y: -14) } }
                    #if targetEnvironment(macCatalyst)
                    .padding(.bottom, 8)
                    #endif
            }
        }
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .panelLook(ground: Theme.ground)
        .onAppear {
            order = store.taskPlaces.compactMap(\.project)
            let last = UserDefaults.standard.string(forKey: lastKey)
            project = order.first { $0 == last } ?? order.first
            // The one it's for is in sight at once.
            if let project, let i = order.firstIndex(of: project) { order.insert(order.remove(at: i), at: 0) }
            if Drafts.text(key) != nil || !Drafts.enclosed(key).isEmpty { error = Drafts.trouble[key] } // it was closed before it failed
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("newtask")
    }

    @ViewBuilder private var projects: some View {
        Text(tr("Project", "Проект")).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted).padding(.top, 22).padding(.bottom, 4)
        if order.count > 8 {
            SearchField(query: $query, hint: tr("Find a project", "Найти проект"), id: "newtask", typing: $searching)
                .padding(.horizontal, -16)
        }
        ForEach(names, id: \.self) { n in
            row(n)
            Rectangle().fill(Theme.line).frame(height: 1)
        }
        if names.isEmpty { Text(tr("Nothing found", "Ничего не нашлось")).font(.ui(15)).foregroundStyle(Theme.muted).padding(.vertical, 14) }
    }

    private func row(_ name: String) -> some View {
        let on = name == project
        return Button {
            Haptics.tap()
            searching = false
            project = name
        } label: {
            HStack(spacing: 12) {
                Text(name).font(.ui(16.5, on ? .semibold : .regular)).foregroundStyle(on ? Theme.violet : Theme.text).lineLimit(1)
                Spacer(minLength: 8)
                if on { Image(systemName: "checkmark").font(.ui(15, .semibold)).foregroundStyle(Theme.accent) }
            }
            .frame(minHeight: 48).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("newtask.project." + name)
    }

    /// Stays until the computer has it: what it says is wrong is shown over the words, which are back in the box.
    private func send(_ text: String, _ with: Enclosed) {
        guard let project, !sending else { return }
        sending = true
        error = nil
        let store = store, key = key, tried = key + "|" + project // another project's is another message
        let id = Drafts.clientID(text, with, for: tried)
        UserDefaults.standard.set(project, forKey: lastKey)
        Haptics.send()
        Task {
            error = await Drafts.send(text, with, from: key) {
                do { try await store.newTask(text, with, project: project, clientID: id); return nil } catch { return error.localizedDescription }
            }
            sending = false
            guard error == nil else { return }
            Drafts.made(tried)
            dismiss()
        }
    }
}

/// Over the tasks: one that was sent and isn't among them yet. A tap leads to the project's chat.
struct AskedTaskRow: View {
    let asked: AskedTask
    @Environment(AppStore.self) private var store

    var body: some View {
        HStack(spacing: 0) {
            Button {
                if asked.state == .answered { drop() }
                ProjectLink.open(asked.project)
            } label: {
                HStack(alignment: .firstTextBaseline, spacing: 12) {
                    Beacon(mode: asked.state == .answered ? .idle : .working, size: 9)
                    VStack(alignment: .leading, spacing: 3) {
                        if !asked.text.isEmpty { Text(asked.text).font(.ui(15.5)).foregroundStyle(Theme.text).lineLimit(2) }
                        (Text(asked.project).foregroundStyle(Theme.violet) + Text(" · " + words).foregroundStyle(Theme.muted)).font(.ui(13.5))
                    }
                    .multilineTextAlignment(.leading)
                    Spacer(minLength: 0)
                }
                .padding(.leading, 16).padding(.vertical, 12).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("all.asked")
            if asked.state == .answered {
                Button { Haptics.tap(); drop() } label: {
                    Image(systemName: "xmark").font(.ui(13, .semibold)).foregroundStyle(Theme.muted).frame(width: 44, height: 44).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(tr("Remove", "Убрать"))
                .accessibilityIdentifier("all.asked.drop")
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
    }

    private var words: String {
        switch asked.state {
        case .sent: tr("given to the agent", "передано агенту")
        case .writing: tr("the agent is writing the task up", "агент оформляет задачу")
        case .answered: tr("the agent answered in the chat", "агент ответил в чате")
        }
    }

    private func drop() { withAnimation(.snappy) { store.askedTasks.removeAll { $0.id == asked.id } } }
}
