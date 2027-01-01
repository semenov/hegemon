import SwiftUI

/// A deleted chat that can come back (backend/deleted.go).
struct DeletedChat: Decodable, Identifiable, Equatable {
    var id: String
    var name: String
    var topic: Bool?
    var at: Double // unix ms
    var tasks: Int?
    /// "trash", "there", or "gone": then it begins with an empty one.
    var folder: String?

    var note: String {
        let day = Language.shared.dates("dMMMM").string(from: Date(timeIntervalSince1970: at / 1000))
        var parts = [topic == true ? tr("Topic, deleted \(day)", "Тема, удалена \(day)") : tr("Deleted \(day)", "Удалён \(day)")]
        if let n = tasks, n > 0 { parts.append(tr(n == 1 ? "1 task" : "\(n) tasks", many(n, "задача", "задачи", "задач"))) }
        if folder == "gone" { parts.append(tr("the files are gone, the folder will be empty", "файлов уже нет, папка будет пустой")) }
        return parts.joined(separator: " · ")
    }
}

extension AppStore {
    func deletedChats() async throws -> [DeletedChat] {
        try Coding.decoder.rows(DeletedChat.self, from: try await call("GET", "/api/deleted"))
    }

    /// nil, or what went wrong.
    func restoreDeleted(_ id: String) async -> String? {
        do {
            _ = try await call("POST", "/api/deleted/\(id)/restore", timeout: 60)
            await loadProjects()
            Haptics.done()
            return nil
        } catch {
            return error.localizedDescription
        }
    }
}

/// The settings' "Deleted chats": rarely needed, so it's there only when there's something to restore.
struct DeletedChatsSheet: View {
    @Environment(AppStore.self) private var store
    @State private var rows: [DeletedChat]?
    @State private var back: Set<String> = []
    @State private var busy: String?
    @State private var error: String?
    @State private var failed: String?

    var body: some View {
        Panel(title: tr("Deleted chats", "Удалённые чаты")) {
            if let rows {
                Text(tr("A chat comes back with its messages, tasks and folder.", "Чат возвращается с перепиской, задачами и папкой."))
                    .font(.ui(15)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
                LazyVStack(spacing: 0) {
                    ForEach(rows) { r in
                        if r.id != rows.first?.id { Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 16) }
                        row(r)
                    }
                }
                .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
            } else if let failed {
                Text(failed).font(.ui(15)).foregroundStyle(Theme.muted)
            } else {
                ProgressView().tint(Theme.accent).frame(maxWidth: .infinity)
            }
        }
        .task {
            do { rows = try await store.deletedChats() } catch { failed = error.localizedDescription }
        }
        .alert(tr("Couldn't restore it", "Не удалось вернуть"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    private func row(_ r: DeletedChat) -> some View {
        HStack(spacing: 12) {
            VStack(alignment: .leading, spacing: 2) {
                Text(r.name).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text).lineLimit(2)
                Text(r.note).font(.ui(13)).foregroundStyle(Theme.muted)
            }
            .fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 8)
            if back.contains(r.id) {
                Label(tr("Restored", "Возвращён"), systemImage: "checkmark").font(.ui(14, .medium)).foregroundStyle(Theme.green)
            } else if busy == r.id {
                ProgressView().tint(Theme.accent)
            } else {
                Button(tr("Restore", "Вернуть")) {
                    Haptics.tap()
                    busy = r.id
                    Task {
                        error = await store.restoreDeleted(r.id)
                        if error == nil { back.insert(r.id) }
                        busy = nil
                    }
                }
                .font(.ui(14.5, .medium)).foregroundStyle(Theme.accent)
                .frame(minHeight: 44).contentShape(Rectangle())
                .buttonStyle(.plain)
                .disabled(busy != nil)
                .accessibilityIdentifier("deleted.restore")
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 8)
        .frame(minHeight: 60)
    }
}
