import SwiftUI

/// Of a project connected with `hegemon add` (docs/places.md): "The folder isn't there", and what to do, or why it's closed. Nothing while all is well with it.
struct FolderTrouble: View {
    let project: String
    var closed: String?
    @Environment(AppStore.self) private var store

    var body: some View {
        let p = store.projects.first { $0.name == project }
        if let p, let folder = p.folder {
            VStack(alignment: .leading, spacing: 8) {
                Text(folder == "gone" ? tr("The folder isn't there", "Папка не найдена") : tr("macOS doesn't let hegemon into the folder", "macOS не пускает hegemon в папку"))
                    .font(.ui(16, .semibold)).foregroundStyle(Theme.text)
                Text(folder == "gone" ? tr("It was at \(p.path ?? ""). If it was moved, say where to in a terminal on that computer, and the chat and the tasks go on there:", "Она лежала в \(p.path ?? ""). Если её перенесли, скажите в терминале на том компьютере, куда, и чат с задачами продолжатся там:")
                     : closed.map(ServerText.show) ?? tr("Allow it on the computer: System Settings, Privacy & Security, Files and Folders.", "Разрешите это на компьютере: Системные настройки, «Конфиденциальность и безопасность», «Файлы и папки»."))
                    .font(.ui(14)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                if folder == "gone" {
                    Text(verbatim: "hegemon add <\(tr("the new place", "новое место"))> --as \"\(project)\"").font(.code(13)).foregroundStyle(Theme.text)
                        .textSelection(.enabled).fixedSize(horizontal: false, vertical: true)
                }
            }
            .padding(16).frame(maxWidth: .infinity, alignment: .leading)
            .overlay { RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.attention.opacity(0.5), lineWidth: 1) }
            .task { // until it's mended at the computer
                while !Task.isCancelled {
                    try? await Task.sleep(for: .seconds(4))
                    await store.loadProjects()
                }
            }
        }
    }
}
