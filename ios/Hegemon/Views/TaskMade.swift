import SwiftUI

/// What a task has made outside its project: a container, a simulator, a server left running (backend/made.go).
struct MadeThing: Codable, Equatable, Sendable, Identifiable {
    var kind: String
    var id: String
    var name: String?
    /// Nil, it's there; "gone", "removed" by the server; "kept" on purpose, "used" since by somebody, "unsure": it can't tell whether it was, "other": there's something else under its name.
    var state: String?
    var why: String?
    /// Why it couldn't be removed, in the words of the program that said so.
    var trouble: String?
    /// Turned off by the server after the task, unix ms: removed a week later, if nobody starts it.
    var stopped: Int64?

    var isGone: Bool { state == "gone" || state == "removed" }

    var kindName: String {
        switch kind {
        case "container": tr("container", "контейнер")
        case "image": tr("image", "образ")
        case "volume": tr("volume", "том")
        case "network": tr("network", "сеть")
        case "simulator": tr("simulator", "симулятор")
        case "vm": tr("virtual machine", "виртуальная машина")
        case "process": tr("process", "процесс")
        default: ""
        }
    }
    var title: String {
        let own = name.map { $0.isEmpty ? id : $0 } ?? id
        return kindName.isEmpty ? own : kindName + " " + own
    }
    var icon: String {
        switch kind {
        case "simulator": "iphone"
        case "vm": "desktopcomputer"
        case "process": "gearshape"
        case "elsewhere": "cloud"
        default: "shippingbox"
        }
    }

    /// Why it's still there, or what becomes of it.
    func stands(over: Bool) -> String {
        if kind == "elsewhere" { return tr("Not on this computer: Lunokod doesn't remove it", "Не на этом компьютере: Lunokod сам не удаляет") }
        switch state {
        case "kept": return tr("Stays: ", "Оставлено: ") + MD.plain(why ?? "")
        case "used": return tr("Stays: it was used after the task", "Оставлено: им пользовались после задачи")
        case "unsure": return tr("Stays: it can't be told whether anybody has used it since", "Оставлено: не узнать, пользовались ли ею после задачи")
        case "other": return tr("There's something else under this name now, it stays", "Под этим именем теперь другое, его не трогаем")
        case nil: break
        default: return tr("Stays", "Оставлено") // from a newer server
        }
        if let trouble { return tr("Couldn't be removed yet: ", "Пока не удалось убрать: ") + trouble }
        if stopped != nil { return tr("Turned off. Will be removed in a week if nobody starts it", "Остановлено. Уберётся через неделю, если никто не запустит") }
        return over ? tr("Will be removed by itself once nobody needs it", "Уберётся само, когда станет не нужно") : tr("There while the task goes on", "Есть, пока задача идёт")
    }
}

/// On its page: what's still there, each with why; what's removed, in one line.
struct MadeThings: View {
    let task: Todo

    var body: some View {
        let made = task.made ?? [], gone = made.filter(\.isGone)
        VStack(alignment: .leading, spacing: 11) {
            Text(tr("Made outside the project", "Создано вне проекта")).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
            ForEach(made.filter { !$0.isGone }, id: \.key) { m in
                row(m.icon, Theme.muted, m.title.firstUp, m.stands(over: task.done != nil))
                    .accessibilityIdentifier("made.left")
            }
            if !gone.isEmpty {
                row("checkmark", Theme.accent, tr("Removed", "Убрано"), gone.map(\.title).joined(separator: ", "))
                    .accessibilityIdentifier("made.gone")
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private func row(_ icon: String, _ color: Color, _ title: String, _ note: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            Image(systemName: icon).font(.ui(12.5, .medium)).foregroundStyle(color).frame(width: 20)
            VStack(alignment: .leading, spacing: 2) {
                Text(title).font(.ui(15)).foregroundStyle(Theme.text).lineLimit(2).truncationMode(.middle)
                Text(note).font(.ui(13)).foregroundStyle(Theme.muted).lineLimit(4)
            }
            .fixedSize(horizontal: false, vertical: true)
        }
        .accessibilityElement(children: .combine)
    }
}

private extension MadeThing { var key: String { kind + " " + id } }
private extension String { var firstUp: String { prefix(1).uppercased() + dropFirst() } }
