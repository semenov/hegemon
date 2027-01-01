import SwiftUI

/// All about a project, chat or not (the user asked, Dec 8: projects without a chat had no
/// place but the picker): what it is, where it is, and what to do with it: pin, rename,
/// describe again, archive, move to the Trash. Opened from a row's menu and a draft's header.
struct ProjectSheet: View {
    let name: String
    /// Closes the panel, and opens what it asked for (the chat, the draft).
    let done: (Route?) -> Void
    @Environment(AppStore.self) private var store
    @State private var height: CGFloat = 420
    @State private var folder: FolderInfo?
    @State private var describing = false
    @State private var renaming = false
    @State private var newName = ""
    @State private var confirmDelete = false
    @State private var error: String?
    @State private var files: TaskOver?

    private var project: Project? { store.projects.first { $0.name == name } }
    private var pinned: Bool { project?.pinned == true }
    /// From outside the projects' folder.
    private var connected: Bool { project?.connected == true || folder?.connected == true }
    private var archived: Bool { project?.archived == true }
    /// Its chat, if it has one.
    private var chatID: String? { project?.chat }

    var body: some View {
        let p = project
        VStack(alignment: .leading, spacing: 20) {
            VStack(alignment: .leading, spacing: 6) {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Text(name).font(.ui(22, .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    if pinned { ChatRow.pin }
                    if archived {
                        Image(systemName: "archivebox").font(.ui(13)).foregroundStyle(Theme.faint)
                    }
                }
                .besideCross()
                Text(folderLine).font(.ui(13).monospacedDigit()).foregroundStyle(Theme.faint)
            }

            FolderTrouble(project: name, closed: folder?.closed)
            AroundCard(project: name)

            VStack(alignment: .leading, spacing: 10) {
                Text(p?.about.flatMap { $0.isEmpty ? nil : $0 } ?? tr("No description yet", "Описания пока нет"))
                    .font(.ui(16))
                    .foregroundStyle(p?.description?.isEmpty == false ? Theme.text : Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
                    .textSelection(.enabled)
                Button {
                    describing = true
                    Task {
                        if case .failure(let e) = await store.describeProject(name) { error = e.localizedDescription }
                        describing = false
                    }
                } label: {
                    HStack(spacing: 6) {
                        if describing { ProgressView().controlSize(.mini).tint(Theme.muted) }
                        else { Image(systemName: "sparkles") }
                        Text(describing ? tr("Reading the project…", "Читаю проект…") : tr("Describe again", "Описать заново"))
                    }
                    .font(.ui(13.5, .medium))
                    .foregroundStyle(Theme.violet)
                }
                .buttonStyle(.plain)
                .disabled(describing)
                .accessibilityIdentifier("project.describe")
            }

            Button {
                Haptics.tap()
                done(chatID.map { .chat($0) } ?? .draft(name))
            } label: {
                Text(chatID != nil ? tr("Open the chat", "Открыть чат") : tr("Start a chat", "Начать чат"))
                    .font(.ui(16, .semibold))
                    .foregroundStyle(Theme.ground)
                    .frame(maxWidth: .infinity)
                    .frame(height: 48)
                    .background(Theme.aurora, in: Capsule())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("project.open")

            VStack(spacing: 0) {
                if store.showsFiles {
                    row(tr("Files", "Файлы"), icon: "folder", note: tr("Its folders, code and what has changed", "Папки, код и что изменилось")) { files = TaskOver(store, files: name) }
                        .accessibilityIdentifier("project.files")
                    Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 56)
                }
                row(pinned ? tr("Unpin", "Открепить") : tr("Pin", "Закрепить"), icon: pinned ? "pin.slash" : "pin",
                    note: pinned ? tr("Back to Recent only while it's in use", "Останется наверху, только пока в работе") : tr("Stays at the top of Recent", "Всегда наверху списка")) {
                    let v = !pinned
                    Task {
                        if let e = await store.pinProject(name, v) { error = e }
                    }
                }
                .accessibilityIdentifier("project.pin")
                Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 56)
                row(tr("Rename", "Переименовать"), icon: "pencil", note: connected ? tr("Only in Lunokod, not the folder", "Только в Lunokod, не саму папку")
                    : chatID != nil ? tr("Its folder too; the conversation goes on", "Вместе с папкой; разговор продолжится") : tr("Its folder in your projects", "Папку среди ваших проектов")) {
                    newName = name
                    renaming = true
                }
                .accessibilityIdentifier("project.rename")
            }
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))

            HStack(spacing: 0) {
                let archived = archived
                Button {
                    Task {
                        if let e = await store.archiveProject(name, !archived) { error = e } else if !archived { done(nil) }
                    }
                } label: {
                    Label(archived ? tr("Unarchive", "Вернуть из архива") : tr("Archive", "В архив"), systemImage: archived ? "tray.and.arrow.up" : "archivebox")
                        .font(.ui(14, .medium)).foregroundStyle(Theme.muted)
                        .frame(maxWidth: .infinity).frame(height: 36)
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("project.archive")
                Rectangle().fill(Theme.line).frame(width: 1, height: 18)
                Button { confirmDelete = true } label: {
                    Label(connected ? tr("Remove", "Убрать") : tr("Delete", "Удалить"), systemImage: connected ? "minus.circle" : "trash")
                        .font(.ui(14, .medium)).foregroundStyle(Theme.muted)
                        .frame(maxWidth: .infinity).frame(height: 36)
                }
                .buttonStyle(.plain)
                .disabled(folder == nil)
                .accessibilityIdentifier("project.delete")
                .asks(SessionSheet.deleteTitle(folder, name), $confirmDelete, yes: SessionSheet.deleteWord(folder), note: SessionSheet.deleteNote(folder, chat: chatID != nil)) {
                    Task {
                        if let e = await store.deleteProject(name) { error = e } else { done(nil) }
                    }
                }
            }
        }
        .padding(.horizontal, 22)
        .padding(.top, 26)
        .padding(.bottom, 12)
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        .panelLook([.height(height)])
        .asksRepos(name)
        .taskOver($files)
        .task(id: project?.path) { folder = await store.projectFolder(name) } // anew once it's found elsewhere
        .alert(tr("Rename", "Переименовать"), isPresented: $renaming) {
            TextField("name", text: $newName)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
            Button(tr("Rename", "Переименовать")) {
                let to = connected ? ProjectName.free(newName) : ProjectName.slug(newName)
                Task {
                    if let e = await store.renameProject(name, to: to) { error = e } else { done(nil) }
                }
            }
            .disabled(!(connected ? ProjectName.validFree(newName) : ProjectName.valid(ProjectName.slug(newName))))
            Button(tr("Cancel", "Отмена"), role: .cancel) {}
        } message: {
            Text(connected ? tr("Only the name in Lunokod changes. The folder keeps its own and stays where it is.", "Поменяется только имя в Lunokod. Папка останется со своим именем и на своём месте.")
                 : chatID != nil ? tr("The folder in your projects gets the new name, and the conversation goes on there.", "Папка среди ваших проектов получит новое имя, и разговор продолжится там.")
                 : tr("The folder in your projects gets the new name.", "Папка среди ваших проектов получит новое имя."))
        }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    /// ~/Dev/name · 12 MB · git, 2 uncommitted
    private var folderLine: String {
        guard let f = folder else { return project?.path ?? " " }
        var parts = [f.path]
        if f.bytes > 0 { parts.append(ByteCountFormatter.string(fromByteCount: f.bytes, countStyle: .file)) }
        if f.git {
            var g = "git"
            if f.changed > 0 { g += tr(", \(f.changed) uncommitted", ", не закоммичено: \(f.changed)") }
            if f.noRemote == true { g += tr(", no copy on a server", ", без копии на сервере") } else if f.unpushed > 0 { g += tr(", \(f.unpushed) unpushed", ", не отправлено: \(f.unpushed)") }
            parts.append(g)
        }
        return parts.joined(separator: " · ")
    }

    private func row(_ title: String, icon: String, note: String, _ run: @escaping () -> Void) -> some View {
        Button {
            Haptics.tap()
            run()
        } label: {
            HStack(spacing: 14) {
                Image(systemName: icon).font(.ui(16, .semibold)).foregroundStyle(Theme.text).frame(width: 26)
                VStack(alignment: .leading, spacing: 2) {
                    Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Text(note).font(.ui(12.5)).foregroundStyle(Theme.muted)
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 12)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }
}
