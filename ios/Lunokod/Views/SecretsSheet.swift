import SwiftUI

/// The secrets on the computer: for all projects and for this one; from the settings, for all and then by project. A tap shows a value, by Face ID.
struct SecretsSheet: View {
    /// A chat's project or topic; nil: from the settings or the chat over all projects.
    var project: String?
    var topic = false
    @Environment(AppStore.self) private var store
    @Environment(\.scenePhase) private var phase
    @State private var rows: [SecretRow]?
    @State private var failed: String?
    @State private var error: String?
    @State private var lock = SecretLock()
    /// The one that's open, and what's in it.
    @State private var shown: (id: String, value: String)?
    @State private var busy: String?
    @State private var copied: String?
    @State private var adding = false
    @State private var renaming: SecretRow?
    @State private var removing: SecretRow?
    @State private var name = ""

    static var title: String { tr("Secrets", "Секреты") }

    private struct Group: Identifiable { var id: String; var title: String; var rows: [SecretRow] }

    private var groups: [Group] {
        let all = rows ?? []
        let shared = Group(id: "*", title: tr("For all projects", "Для всех проектов"), rows: all.filter { $0.shared == true })
        if let project {
            return [Group(id: project, title: topic ? tr("This topic", "Эта тема") : tr("This project", "Этот проект"),
                          rows: all.filter { $0.shared != true && $0.project == project }), shared]
        }
        let own = Dictionary(grouping: all.filter { $0.shared != true }) { $0.project ?? "/" + ($0.title ?? "") }
        return [shared] + own.map { Group(id: $0.key, title: $0.value[0].title ?? $0.key, rows: $0.value) }
            .sorted { $0.title.localizedStandardCompare($1.title) == .orderedAscending }
    }

    var body: some View {
        Panel(title: Self.title) {
            Text(tr("Agents use them by name and don't see what's in them. They're kept on \(store.mac?.name ?? "").",
                    "Агенты пользуются ими по названию и не видят, что внутри. Хранятся они на \(store.mac?.name ?? "")."))
                .font(.ui(15)).foregroundStyle(Theme.muted)
                .fixedSize(horizontal: false, vertical: true)
            if rows != nil {
                ForEach(groups) { section($0) }
                Button { Haptics.tap(); adding = true } label: {
                    Label(tr("Add a secret", "Добавить секрет"), systemImage: "plus").frame(maxWidth: .infinity)
                }
                .buttonStyle(AmberButton())
                .accessibilityIdentifier("secrets.add")
                .panel(isPresented: $adding, width: 580, onDismiss: { Task { await load() } }) {
                    NewSecretSheet(project: project).environment(store)
                }
            } else if let failed {
                Text(failed).font(.ui(15)).foregroundStyle(Theme.muted)
            } else {
                ProgressView().tint(Theme.accent).frame(maxWidth: .infinity)
            }
        }
        .task { await load() }
        .onChange(of: phase) {
            if phase != .active { shown = nil } // not in the picture iOS keeps of the app, either
            if phase == .background { lock.close() }
        }
        .alert(tr("Rename", "Переименовать"), isPresented: Binding(get: { renaming != nil }, set: { if !$0 { renaming = nil } }), presenting: renaming) { s in
            TextField("TELEGRAM_BOT_TOKEN", text: $name).textInputAutocapitalization(.characters).autocorrectionDisabled()
            Button(tr("Cancel", "Отмена"), role: .cancel) {}
            Button(tr("Save", "Сохранить")) { change("PATCH", s, ["name": SecretName.of(name)]) }
                .disabled(SecretName.of(name).isEmpty)
        } message: { s in
            Text(s.name == nil ? "" : tr("Scripts that use the old name won't find it any more.", "Скрипты, где стоит прежнее название, перестанут его находить."))
        }
        .asks($removing, title: { tr("Delete \($0.name ?? tr("the secret", "секрет"))?", "Удалить \($0.name ?? tr("the secret", "секрет"))?") }, yes: tr("Delete", "Удалить"),
              note: { $0.shared == true ? tr("Agents in all projects will lose it. It can't be brought back.", "Агенты потеряют его во всех проектах. Вернуть его нельзя.")
                  : tr("The project's agents will lose it. It can't be brought back.", "Агенты проекта его потеряют. Вернуть его нельзя.") }) { change("DELETE", $0, nil) }
        .alert(tr("It didn't work", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    private func section(_ g: Group) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(g.title).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted).padding(.leading, 16)
            VStack(spacing: 0) {
                if g.rows.isEmpty {
                    Text(tr("None yet", "Пока нет")).font(.ui(15)).foregroundStyle(Theme.muted)
                        .frame(maxWidth: .infinity, minHeight: 50, alignment: .leading).padding(.horizontal, 16)
                }
                ForEach(g.rows) { s in
                    if s.id != g.rows.first?.id { Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 56) }
                    row(s)
                }
            }
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        }
    }

    private func row(_ s: SecretRow) -> some View {
        let open = shown?.id == s.id
        return VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 12) {
                Button { Haptics.tap(); if open { withAnimation(.snappy) { shown = nil } } else { show(s) } } label: {
                    HStack(spacing: 12) {
                        Image(systemName: "key").font(.ui(16, .semibold)).foregroundStyle(Theme.accent).frame(width: 28)
                        VStack(alignment: .leading, spacing: 2) {
                            if let n = s.name {
                                Text(n).font(.code(13.5)).foregroundStyle(Theme.text).lineLimit(2)
                            } else {
                                Text(tr("No name yet", "Пока без названия")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                            }
                            Text(copied == s.id ? tr("Copied for a minute", "Скопирован на минуту") : added(s))
                                .font(.ui(13)).foregroundStyle(copied == s.id ? Theme.green : Theme.muted)
                        }
                        .multilineTextAlignment(.leading)
                        Spacer(minLength: 8)
                        if busy == s.id { ProgressView().tint(Theme.accent) }
                    }
                    .frame(minHeight: 52)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("secrets.row." + (s.name ?? s.id))
                .accessibilityHint(open ? tr("Hide", "Скрыть") : tr("Show", "Показать"))
                more(s, open)
            }
            .padding(.leading, 16).padding(.trailing, 6).padding(.vertical, 4)
            if open, let v = shown?.value {
                VStack(alignment: .leading, spacing: 10) {
                    Text(verbatim: v).font(.code(13)).foregroundStyle(Theme.codeText)
                        .lineLimit(12)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .padding(12)
                        .background(Theme.codeBg, in: .rect(cornerRadius: 12, style: .continuous))
                        .accessibilityIdentifier("secrets.value")
                    Button { copy(s) } label: {
                        Label(tr("Copy", "Копировать"), systemImage: "doc.on.doc").font(.ui(14.5, .medium)).foregroundStyle(Theme.accent)
                            .frame(minHeight: 40).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("secrets.copy")
                }
                .padding(.horizontal, 16).padding(.bottom, 8)
            }
        }
    }

    private func more(_ s: SecretRow, _ open: Bool) -> some View {
        Menu {
            if !open { Button(tr("Show", "Показать"), systemImage: "eye") { show(s) } }
            Button(tr("Copy", "Копировать"), systemImage: "doc.on.doc") { copy(s) }
            Button(tr("Rename", "Переименовать"), systemImage: "pencil") { name = s.name ?? ""; renaming = s }
            if s.shared != true {
                Button(tr("For all projects", "Для всех проектов"), systemImage: "square.stack.3d.up") { change("PATCH", s, ["project": ""]) }
            } else if let project {
                Button(topic ? tr("Only for this topic", "Только для этой темы") : tr("Only for this project", "Только для этого проекта"), systemImage: "folder") { change("PATCH", s, ["project": project]) }
            } else {
                Menu(tr("Only for one project", "Только для одного проекта"), systemImage: "folder") {
                    ForEach(store.projects.filter { $0.archived != true }) { p in
                        Button(p.name) { change("PATCH", s, ["project": p.name]) }
                    }
                }
            }
            Button(tr("Delete", "Удалить"), systemImage: "trash", role: .destructive) { removing = s }
        } label: {
            Image(systemName: "ellipsis").font(.ui(16, .semibold)).foregroundStyle(Theme.muted)
                .frame(width: 44, height: 44).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(tr("More for \(s.name ?? s.id)", "Ещё для \(s.name ?? s.id)"))
        .accessibilityIdentifier("secrets.more." + (s.name ?? s.id))
    }

    private func added(_ s: SecretRow) -> String {
        let day = Language.shared.dates("dMMMM").string(from: Date(timeIntervalSince1970: s.created / 1000))
        return tr("added \(day)", "добавлено \(day)")
    }

    private func load() async {
        do {
            let l = try await store.secrets()
            if l != rows { withAnimation(rows == nil ? nil : .snappy) { rows = l } }
        } catch {
            if rows == nil { failed = error.localizedDescription }
        }
    }

    /// Its value, once the owner has shown they're here.
    private func value(_ s: SecretRow) async -> String? {
        if let shown, shown.id == s.id { return shown.value }
        guard busy == nil, await lock.opens() else { return nil }
        busy = s.id
        defer { busy = nil }
        do { return try await store.secretValue(s.id) } catch { self.error = error.localizedDescription; return nil }
    }

    private func show(_ s: SecretRow) {
        Task {
            guard let v = await value(s), phase != .background else { return }
            withAnimation(.snappy) { shown = (s.id, v) }
        }
    }

    private func copy(_ s: SecretRow) {
        Task {
            guard let v = await value(s) else { return }
            SecretClipboard.copy(v)
            Haptics.done()
            withAnimation { copied = s.id }
            try? await Task.sleep(for: .seconds(SecretClipboard.stays))
            if copied == s.id { withAnimation { copied = nil } }
        }
    }

    private func change(_ method: String, _ s: SecretRow, _ body: [String: Any]?) {
        Haptics.tap()
        Task {
            do { try await store.call(method, "/api/secrets/" + s.id, body: body) } catch { self.error = error.localizedDescription }
            await load()
        }
    }
}

/// A new one, without a message: with a name, since there's nobody to give it one.
private struct NewSecretSheet: View {
    let project: String?
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @State private var value = ""
    @State private var name = ""
    @State private var shared = false
    @State private var busy = false
    @State private var error: String?
    @State private var height: CGFloat = 380
    @FocusState private var naming: Bool

    private var trimmed: String { value.trimmingCharacters(in: .whitespacesAndNewlines) }
    private var called: String { SecretName.of(name) }

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            Text(tr("New secret", "Новый секрет")).font(.ui(20, .semibold)).foregroundStyle(Theme.text).besideCross()
            SecretField(value: $value) { naming = true }
            VStack(alignment: .leading, spacing: 8) {
                TextField(tr("What it is: Telegram bot token", "Что это: токен бота Телеграма"), text: $name)
                    .font(.ui(16)).foregroundStyle(Theme.text).tint(Theme.accent)
                    .autocorrectionDisabled()
                    .focused($naming)
                    .submitLabel(.done)
                    .onSubmit(add)
                    .padding(.horizontal, 16).frame(height: 54)
                    .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
                    .accessibilityIdentifier("newSecret.name")
                if !called.isEmpty {
                    Text(tr("Agents will know it as \(called)", "Агенты будут знать его как \(called)"))
                        .font(.ui(13)).foregroundStyle(Theme.muted).padding(.leading, 16)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            if project != nil { SharedSwitch(on: $shared) }
            if let error {
                Text(error).font(.ui(14)).foregroundStyle(Theme.attention).fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("newSecret.error")
            }
            Button(action: add) {
                Text(tr("Add", "Добавить")).opacity(busy ? 0 : 1).overlay { if busy { ProgressView().tint(Theme.text) } }.frame(maxWidth: .infinity)
            }
            .buttonStyle(AmberButton())
            .disabled(trimmed.isEmpty || called.isEmpty || busy)
            .accessibilityIdentifier("newSecret.add")
        }
        .padding(.horizontal, 22).padding(.top, 26).padding(.bottom, 12)
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        .panelLook([.height(height)])
    }

    private func add() {
        guard !trimmed.isEmpty, !called.isEmpty, !busy else { return }
        Haptics.tap()
        busy = true
        error = nil
        Task {
            do {
                try await store.addSecret(trimmed, name: called, project: shared ? "" : project ?? "")
                Haptics.done()
                // A secure field that goes away with something typed in it, and iOS offers to keep that in Passwords, over the list.
                value = ""
                try? await Task.sleep(for: .milliseconds(60))
                dismiss()
            } catch {
                self.error = error.localizedDescription
            }
            busy = false
        }
    }
}
