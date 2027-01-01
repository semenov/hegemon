import Foundation

// A new task from the screen of all tasks: a message to the project's agent, who makes the task of it, as in the project's chat
// (docs/task-screens.md, A new task there; backend/new_task.go).

/// One that was sent, until its task is there: the agent needs some seconds to write it.
struct AskedTask: Identifiable, Equatable {
    enum State: Equatable {
        case sent
        /// The agent is at it.
        case writing
        /// It has ended its turn, and there's no new task: it said something in the chat instead.
        case answered
    }
    let id: String
    let project: String
    let chat: String
    let text: String
    /// When the latest task of that chat was made, as it was sent, by the computer's clock: a later one is this one's.
    let after: Double
    var state = State.sent

    /// What the list says now; nil: its task is there.
    func now(_ row: ChatSummary?, _ tasks: [TaskRow]) -> AskedTask? {
        if AskedTask.latest(in: chat, tasks) > after { return nil }
        guard let row else { return nil } // the chat was deleted
        var a = self
        if row.busy { a.state = .writing } else if state == .writing { a.state = .answered }
        return a
    }

    static func latest(in chat: String?, _ tasks: [TaskRow]) -> Double { tasks.lazy.filter { $0.chat == chat }.compactMap(\.todo.created).max() ?? 0 }
}

extension AppStore {
    /// The projects a task can be given to, those lately used first.
    var taskPlaces: [SharePlace] { sharePlaces.filter { $0.kind == .project } }

    func followAsked() {
        guard !askedTasks.isEmpty else { return }
        askedTasks = askedTasks.compactMap { a in a.now(chats.first { $0.id == a.chat }, allTasks) }
    }

    /// Gives it to the project's chat, made for it if there's none yet.
    func newTask(_ text: String, _ with: Enclosed, project: String, clientID: String) async throws {
        let after = AskedTask.latest(in: chats.first { $0.project == project }?.id, allTasks)
        var refs: [[String: Any]] = []
        for f in with.files { refs.append(try await upload(f)) }
        let body: [String: Any] = ["project": project, "text": text, "client_id": clientID, "task": true, "images": with.images.map(\.json), "files": refs, "secrets": with.secrets.map(\.value), "shared_secrets": with.sharedSecrets]
        let row = try Coding.decoder.decode(ChatSummary.self, from: try await call("POST", "/api/chats", body: body, timeout: refs.isEmpty ? 40 : 300))
        let asked = AskedTask(id: clientID, project: project, chat: row.id, text: text, after: after)
        // The list may have been faster than the answer.
        if let a = asked.now(chats.first { $0.id == row.id } ?? row, allTasks), !askedTasks.contains(where: { $0.id == clientID }) { askedTasks.append(a) }
    }
}
