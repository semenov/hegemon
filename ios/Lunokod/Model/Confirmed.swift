import SwiftUI
import UIKit

// What the user decides about an agent's work: an answer to its request, Stop, another model. The app shows it as done only once the computer
// has said so (hgm-ftvwsn): till Dec 31 a permission given without a connection stood as "Allowed" while the agent waited on.

/// An answer on its way to a request (AskCard).
enum Answering: Equatable {
    case sending
    /// The computer has it; how the request ended comes as its item.
    case taken
    /// It isn't known to have got there: said on the card, and it can be sent again. One that had got there after all isn't applied twice
    /// (backend/api.go, answer), and its item says how it ended.
    case failed(String)
}

extension ChatModel {
    /// Whether the computer has taken it.
    @discardableResult
    func answer(_ ask: Item, allow: Bool, answers: [String: String]? = nil) async -> Bool {
        guard let rid = ask.requestId, answering[ask.id] != .sending, answering[ask.id] != .taken else { return false }
        if answers != nil { guard await Consent.shared.ask(hears) else { return false } } // Allow and Deny say nothing of the user's own
        Haptics.tap()
        var body: [String: Any] = ["request_id": rid, "allow": allow]
        if let answers { body["answers"] = answers }
        answering[ask.id] = .sending
        let problem = await tell("POST", "answer", body)
        // Its item was there first, here or in the whole chat: nothing is awaited any more.
        guard answering[ask.id] == .sending else { return problem == nil }
        answering[ask.id] = problem.map { .failed($0) } ?? .taken
        return problem == nil
    }

    func interrupt() {
        guard !stopping else { return }
        Haptics.tap()
        stopping = true
        let worked = state.works
        Task {
            let problem = await tell("POST", "interrupt")
            stopping = false
            if let problem, !worked || state.works { say(tr("Couldn't stop it", "Не удалось остановить"), problem) }
        }
    }

    /// Not by itself once the limit is back (LimitWait). The answer's item says so when the computer has taken it.
    func dontGoOn() async {
        if let problem = await tell("POST", "dontgoon") { say(tr("It still goes on by itself", "Чат всё ещё продолжит сам"), problem) }
    }

    /// Takes up the answer that the server's end broke off (GoOnButton).
    func goOnCut() async {
        guard await Consent.shared.ask(hears) else { return }
        if let problem = await tell("POST", "goon") { say(tr("It didn't go on", "Не удалось продолжить"), problem) }
    }

    /// Stops one of what runs in the background (backend/background.go). Whether the computer has taken it.
    func stopTask(_ task: String) async -> Bool {
        Haptics.tap()
        guard let problem = await tell("POST", "stoptask", ["task": task]) else { return true }
        if state.background?.contains(where: { $0.task == task }) == true { say(tr("Couldn't stop it", "Не удалось остановить"), problem) }
        return false
    }

    /// Another agent takes up at once what's under way, or what an error broke off; the project's tasks that go by the
    /// chat go along (backend/switching.go).
    func setModel(_ p: ModelPick) {
        guard Consent.shared.has(Engine(p.model)) else { // it gets the whole conversation
            Task { if await Consent.shared.ask(Engine(p.model)) { setModel(p) } }
            return
        }
        Haptics.tap()
        let list = store?.models ?? []
        // Only another level: what an error broke off isn't taken up for that.
        let other = p.model != meta.model ?? "" && (list.of(p.model) == nil || list.of(p.model) != list.of(meta.model ?? ""))
        if Engine(p.model) != meta.engine { switchedAt = .now }
        comingModel = p
        Task {
            let problem = await tell("PATCH", nil, ["model": p.model, "effort": p.effort, "go_on": other])
            guard comingModel == p else { return } // another was picked since
            comingModel = nil
            if let problem {
                guard pick != p else { return } // only the answer was lost
                switchedAt = .distantPast
                say(tr("The model wasn't changed", "Модель не сменилась"), problem)
                return
            }
            store?.switched.note(from: meta.model ?? "", to: p.model, chat: true)
            if p.model != meta.model ?? "" { meta.modelId = nil } // the old model's; the composer shows the choice until Claude names the new one
            (meta.model, meta.engineName) = (p.model, Engine(p.model).tag)
            meta.effort = p.effort
        }
    }

    /// Nil if the computer did it, or why not.
    private func tell(_ method: String, _ what: String?, _ body: [String: Any]? = nil) async -> String? {
        guard let store else { return tr("Not connected", "Нет соединения") }
        do {
            try await store.call(method, "/api/chats/\(id)" + (what.map { "/" + $0 } ?? ""), body: body, timeout: 40)
            return nil
        } catch {
            return error.localizedDescription
        }
    }

    /// Over whatever is on the screen: Stop and the model are on the chat, its panel and a task's page alike.
    private func say(_ title: String, _ why: String) {
        problem = title + ": " + why
        guard let top = MacFiles.topController(), !(top is UIAlertController) else { return }
        let alert = UIAlertController(title: title, message: why, preferredStyle: .alert)
        alert.addAction(UIAlertAction(title: "OK", style: .cancel))
        top.present(alert, animated: true)
    }
}
