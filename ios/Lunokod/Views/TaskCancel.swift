import SwiftUI

// Cancelling a task (hgm-4cb2f4, backend/cancel.go): it isn't done any more, and stays with when, by whom and why.

extension Todo {
    /// Anything not finished yet: waiting for its turn or for the user, being done, put aside.
    var canCancel: Bool { done == nil && key != nil }

    /// Why it was cancelled, if that was said.
    var reason: String? { result.flatMap { $0.isEmpty ? nil : $0 } }

    /// Who cancelled it: nobody named is the user, in the app; the project's chat, HQ, or the task it was being done for.
    static func cancelled(by who: String?) -> String {
        switch who {
        case nil, "": tr("You cancelled it", "Вы отменили")
        case "chat": tr("Cancelled from the project chat", "Отменена из чата проекта")
        case "hq": tr("Cancelled from the general chat", "Отменена из общего чата")
        case let key?: tr("Cancelled along with \(key), which had asked for it", "Отменена вместе с \(key), которая о ней просила")
        }
    }

    func cancelledBy(_ who: String?) -> String { Self.cancelled(by: who) }

    /// Stopped by the project's chat, its manager, or from HQ (backend/manage.go).
    static func stopped(by who: String?, _ why: String) -> String {
        who == "hq" ? tr("Stopped from the general chat: \(why)", "Остановлена из общего чата: \(why)")
            : tr("Stopped by the project chat: \(why)", "Остановил чат проекта: \(why)")
    }

    /// Put elsewhere in the list by the project's chat, its manager, or from HQ (backend/order.go). `whole`: with the other task's number.
    static func moved(by who: String?, to place: String?, whole: Bool = false) -> String {
        let parts = (place ?? "").split(separator: " ").map(String.init), key = whole && parts.count > 1 ? parts[1] : nil
        let hq = who == "hq"
        switch (parts.first, key) {
        case ("first", _): return hq ? tr("Put first from the general chat", "Поставлена первой из общего чата") : tr("The project chat put it first", "Чат проекта поставил первой")
        case ("last", _): return hq ? tr("Put last from the general chat", "Поставлена в конец из общего чата") : tr("The project chat put it last", "Чат проекта поставил в конец")
        case ("before", let k?): return hq ? tr("Put before \(k) from the general chat", "Поставлена перед \(k) из общего чата") : tr("The project chat put it before \(k)", "Чат проекта поставил перед \(k)")
        case ("after", let k?): return hq ? tr("Put after \(k) from the general chat", "Поставлена после \(k) из общего чата") : tr("The project chat put it after \(k)", "Чат проекта поставил после \(k)")
        default: return hq ? tr("Moved from the general chat", "Передвинута из общего чата") : tr("The project chat moved it", "Чат проекта передвинул")
        }
    }

    func restoredBy(_ who: String?) -> String {
        switch who {
        case nil, "": tr("You returned it to work", "Вы вернули в работу")
        case "hq": tr("Returned to work from the general chat", "Возвращена в работу из общего чата")
        default: tr("Returned to work from the project chat", "Возвращена в работу из чата проекта")
        }
    }

    /// What has become of its work: one sentence for each place it's in.
    var leftWords: [String] {
        let parts = work?.parts ?? []
        var out: [String] = []
        if parts.contains(where: { $0.branch != nil }) { out.append(tr("What it hadn't merged stays on its branch, outside the project.", "Что она не успела влить, осталось в её ветке, в проект это не попало.")) }
        if left == "folder" {
            out.append(tr("It worked in the project's folder itself, so what it changed there stays.", "Она работала в самой папке проекта, поэтому всё, что она успела там изменить, осталось."))
        } else if parts.contains(where: { $0.branch == nil }) {
            out.append(tr("What it had merged stays in the project.", "Что она уже влила, осталось в проекте."))
        }
        return out
    }
}

/// The agent's place on a cancelled one's page: why, by whom and when, and what is left of its work.
struct CancelledWords: View {
    let task: Todo

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            if let r = task.reason {
                LinkedText(r, size: 16.5).lineSpacing(3).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("cancel.reason")
            }
            VStack(alignment: .leading, spacing: 6) {
                LinkedText(who, size: 15).foregroundStyle(Theme.muted)
                    .accessibilityIdentifier("cancel.who")
                ForEach(task.leftWords, id: \.self) { LinkedText($0, size: 15).foregroundStyle(Theme.muted).accessibilityIdentifier("cancel.left") }
            }
            .fixedSize(horizontal: false, vertical: true)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .contain)
    }

    private var who: String {
        let e = task.events?.last { $0.kind == "cancelled" }
        let at = Date(timeIntervalSince1970: (e?.at ?? task.done ?? 0) / 1000)
        let day = Calendar.current.isDateInToday(at) ? "" : Language.shared.dates("dMMM").string(from: at) + ", "
        return Todo.cancelled(by: e?.who) + ", " + day + TimeStamp.clock(at) + fullStop
    }
}

private struct CancelsTask: ViewModifier {
    @Binding var task: Todo?
    let cancel: (Todo, String) -> Void
    @State private var why = ""

    func body(content: Content) -> some View {
        content.alert(tr("Cancel the task?", "Отменить задачу?"), isPresented: Binding(get: { task != nil }, set: { if !$0 { task = nil } }), presenting: task) { t in
            TextField(tr("Why (optional)", "Почему (необязательно)"), text: $why)
            Button(tr("Cancel the task", "Отменить задачу"), role: .destructive) {
                cancel(t, why.trimmingCharacters(in: .whitespacesAndNewlines))
                why = ""
            }
            Button(tr("Keep it", "Не отменять"), role: .cancel) { why = "" }
        } message: { t in
            Text(says(t))
        }
    }

    private func says(_ t: Todo) -> String {
        let back = tr("It stays in the list, and you can return it to work.", "Она останется в списке, и её можно будет вернуть в работу.")
        return t.status == .running ? tr("\(t.agent) stops, with all it's running. ", "\(t.agent) остановится вместе со всем, что запустил. ") + back
            : tr("It won't be done. ", "Она не будет выполняться. ") + back
    }
}

extension View {
    /// Asks before a task is cancelled, and for the reason, which may be left out.
    func cancelsTask(_ task: Binding<Todo?>, _ cancel: @escaping (Todo, String) -> Void) -> some View {
        modifier(CancelsTask(task: task, cancel: cancel))
    }
}
