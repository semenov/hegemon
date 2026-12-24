import SwiftUI

/// All about a project, chat or not (the user asked, Dec 8: projects without a chat had no
/// place but the picker): what it is, where it is, and what to do with it: pin, rename,
/// describe again, archive, move to the Trash. Opened from a row's menu and a draft's header.
/// A sketch's too (`sketch`, its chat's id; the user asked): its folder in ~/Sketches, Make it
/// a project instead of a description, and the chat's own calls for the rest.
struct ProjectSheet: View {
    let name: String
    var sketch: String? = nil
    /// Closes the panel, and opens what it asked for (the chat, the draft).
    let done: (Route?) -> Void
    @Environment(AppStore.self) private var store
    @State private var height: CGFloat = 420
    @State private var folder: FolderInfo?
    @State private var describing = false
    @State private var renaming = false
    @State private var promoting = false
    @State private var newName = ""
    @State private var confirmDelete = false
    @State private var error: String?

    private var project: Project? { sketch == nil ? store.projects.first { $0.name == name } : nil }
    private var sketchChat: ChatSummary? { sketch.flatMap { id in store.chats.first { $0.id == id } } }
    private var pinned: Bool { sketch != nil ? sketchChat?.pinned == true : project?.pinned == true }
    private var archived: Bool { sketch != nil ? sketchChat?.archived == true : project?.archived == true }
    /// Its chat, if it has one (a sketch always does).
    private var chatID: String? { sketch ?? project?.chat }

    var body: some View {
        let p = project
        VStack(alignment: .leading, spacing: 20) {
            VStack(alignment: .leading, spacing: 6) {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Text(name).font(.ui(22, .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    if sketch != nil {
                        Image(systemName: "scribble.variable").font(.ui(15)).foregroundStyle(Theme.violet)
                    }
                    if pinned { ChatRow.pin }
                    if archived {
                        Image(systemName: "archivebox").font(.ui(13)).foregroundStyle(Theme.faint)
                    }
                }
                Text(folderLine).font(.ui(13).monospacedDigit()).foregroundStyle(Theme.faint)
            }

            if sketch != nil {
                Text(tr("A sketch: no project yet. Make it one when it grows into one; the conversation goes along.", "Это набросок, ещё не проект. Когда дорастёт, сделайте его проектом: разговор перейдёт вместе с ним."))
                    .font(.ui(15)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
            } else {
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
                row(pinned ? tr("Unpin", "Открепить") : tr("Pin", "Закрепить"), icon: pinned ? "pin.slash" : "pin",
                    note: pinned ? tr("Back to Recent only while it's in use", "Останется наверху, только пока в работе") : tr("Stays at the top of Recent", "Всегда наверху списка")) {
                    let v = !pinned
                    Task {
                        let e = if let sketch { await store.pin(sketch, v) } else { await store.pinProject(name, v) }
                        if let e { error = e }
                    }
                }
                .accessibilityIdentifier("project.pin")
                Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 56)
                row(tr("Rename", "Переименовать"), icon: "pencil", note: chatID != nil ? tr("Its folder too; the conversation goes on", "Вместе с папкой; разговор продолжится") : tr("Its folder in your projects", "Папку среди ваших проектов")) {
                    newName = name
                    renaming = true
                }
                .accessibilityIdentifier("project.rename")
                if sketch != nil {
                    Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 56)
                    row(tr("Make it a project", "Сделать проектом"), icon: "folder.badge.plus", note: tr("Moves it from ~/Sketches to your projects", "Перенесёт из ~/Sketches к вашим проектам")) {
                        newName = name
                        promoting = true
                    }
                    .accessibilityIdentifier("project.promote")
                }
            }
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))

            HStack(spacing: 0) {
                let archived = archived
                Button {
                    Task {
                        let e = if let sketch { await store.archive(sketch, !archived) } else { await store.archiveProject(name, !archived) }
                        if let e { error = e } else if !archived { done(nil) }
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
                    Label(tr("Delete", "Удалить"), systemImage: "trash")
                        .font(.ui(14, .medium)).foregroundStyle(Theme.muted)
                        .frame(maxWidth: .infinity).frame(height: 36)
                }
                .buttonStyle(.plain)
                .disabled(folder == nil)
                .accessibilityIdentifier("project.delete")
                // On the button, not the panel: iOS 26 shows it as a popover pointing at what it's on.
                .confirmationDialog(tr("Delete \(name)?", "Удалить \(name)?"), isPresented: $confirmDelete, titleVisibility: .visible) {
                    Button(folder?.exists == true && folder?.deletable == true ? tr("Move to Trash", "В Корзину") : tr("Delete", "Удалить"), role: .destructive) {
                        Task {
                            let e = if let sketch { await store.delete(sketch) } else { await store.deleteProject(name) }
                            if let e { error = e } else { done(nil) }
                        }
                    }
                } message: {
                    Text(SessionSheet.deleteNote(folder, chat: chatID != nil))
                }
            }
        }
        .padding(.horizontal, 22)
        .padding(.top, 26)
        .padding(.bottom, 12)
        .macCloseButton()
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        .presentationDetents([.height(height)])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .task { folder = if let sketch { await store.folder(sketch) } else { await store.projectFolder(name) } }
        .alert(tr("Rename", "Переименовать"), isPresented: $renaming) {
            TextField("name", text: $newName)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
            Button(tr("Rename", "Переименовать")) {
                let to = ProjectName.slug(newName)
                Task {
                    let e = if let sketch { await store.renameChat(sketch, to: to) } else { await store.renameProject(name, to: to) }
                    if let e { error = e } else { done(nil) }
                }
            }
            .disabled(!ProjectName.valid(ProjectName.slug(newName)))
            Button(tr("Cancel", "Отмена"), role: .cancel) {}
        } message: {
            Text(tr("The folder " + (sketch != nil ? "in ~/Sketches" : "in your projects") + " gets the new name" + (chatID != nil ? ", and Claude goes on with the conversation there." : "."),
                    "Папка " + (sketch != nil ? "в ~/Sketches" : "среди ваших проектов") + " получит новое имя" + (chatID != nil ? ", и Claude продолжит разговор там." : ".")))
        }
        .alert(tr("Make it a project", "Сделать проектом"), isPresented: $promoting) {
            TextField("name", text: $newName)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
            Button(tr("Move", "Перенести")) {
                let to = ProjectName.slug(newName)
                Task { if let sketch, let e = await store.promoteChat(sketch, to: to) { error = e } else { done(nil) } }
            }
            .disabled(!ProjectName.valid(ProjectName.slug(newName)))
            Button(tr("Cancel", "Отмена"), role: .cancel) {}
        } message: {
            Text(tr("The folder moves from ~/Sketches to your projects under this name. The conversation goes on there.", "Папка перейдёт из ~/Sketches к вашим проектам под этим именем. Разговор продолжится там."))
        }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    /// ~/Dev/name · 12 MB · git, 2 uncommitted
    private var folderLine: String {
        guard let f = folder else { return "~/Dev/" + name }
        var parts = [f.path]
        if f.bytes > 0 { parts.append(ByteCountFormatter.string(fromByteCount: f.bytes, countStyle: .file)) }
        if f.git {
            var g = "git"
            if f.changed > 0 { g += tr(", \(f.changed) uncommitted", ", не закоммичено: \(f.changed)") }
            if f.noRemote == true { g += tr(", no remote", ", без удалённого репозитория") } else if f.unpushed > 0 { g += tr(", \(f.unpushed) unpushed", ", не отправлено: \(f.unpushed)") }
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
