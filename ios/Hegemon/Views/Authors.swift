import SwiftUI

// Who wrote it, said the same way everywhere: the inbox, comments, a task's text, letters in a chat (hgm-bhm8v2; the user, Dec 27: "it has to be
// seen everywhere who wrote what, so that nothing gets mixed up"). The server tells it (backend/author.go), never the text itself.

extension Author {
    var who: Engine? { engine.map { Engine(by: $0) ?? .claude } }

    /// "You", "Claude", "Manager of hegemon"; `here`: the project whose page it is, not to be named again.
    func words(here: String? = nil) -> String {
        let there = name.flatMap { $0.isEmpty || $0 == here ? nil : $0 }
        switch kind {
        case "user": return tr("You", "Вы")
        case "agent": return tr("\(agent), does the task", "\(agent), исполнитель")
        case "topic": return agent
        case "chat": return there.map { tr("Manager of \($0)", "Менеджер \($0)") } ?? tr("Project manager", "Менеджер проекта")
        case "hq": return ChatMeta.planning
        case "task": return key.map { tr("Task \($0)", "Задача \($0)") } ?? tr("Another task", "Другая задача")
        case "project": return there.map { tr("Agent of \($0)", "Агент из \($0)") } ?? tr("Another project", "Другой проект")
        case "program": return there.map { tr("Program \($0)", "Программа \($0)") } ?? tr("A program", "Программа")
        case "app": return "Hegemon"
        default: return tr("Author not known", "Автор неизвестен")
        }
    }
    var words: String { words() }
    private var agent: String { (who ?? .claude).name }

    var icon: String {
        switch kind {
        case "user": "person.fill"
        case "agent": "hammer.fill"
        case "topic": "sparkle"
        case "chat": "person.wave.2.fill"
        case "hq": "building.columns.fill"
        case "task": "checklist"
        case "project": "folder.fill"
        case "program": "terminal.fill"
        case "app": "gearshape.fill"
        default: "questionmark"
        }
    }
    /// Yours blue, the doer's mint, those who manage violet; the rest grey.
    var color: Color {
        switch kind {
        case "user": Theme.link
        case "agent", "topic": Theme.accent
        case "chat", "hq", "task", "project": Theme.violet
        default: Theme.muted
        }
    }
}

struct AuthorIcon: View {
    let by: Author
    var size: CGFloat = 28

    var body: some View {
        Image(systemName: by.icon).font(.ui(size * 0.4, .semibold)).foregroundStyle(by.color)
            .frame(width: size, height: size)
            .background(by.color.opacity(0.16), in: Circle())
            .accessibilityHidden(true)
    }
}

/// The small icon and the name in a line, with the time after it.
struct AuthorLine: View {
    let by: Author
    var here: String? = nil
    var at: Date? = nil
    /// Before the name: "Set by".
    var what: String? = nil

    var body: some View {
        HStack(spacing: 7) {
            AuthorIcon(by: by, size: 21)
            (Text(what.map { $0 + " " } ?? "").foregroundStyle(Theme.muted) + Text(by.words(here: here)).foregroundStyle(by.color).font(.ui(13.5, .semibold)))
                .font(.ui(13.5)).lineLimit(2).multilineTextAlignment(.leading)
            if let at { Text(TimeStamp.moment(at)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint).fixedSize() }
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("author." + by.kind)
    }
}

extension TimeStamp {
    /// "14:05" today, else with the day: "27 Dec, 14:05".
    static func moment(_ d: Date) -> String {
        Calendar.current.isDateInToday(d) ? clock(d) : Language.shared.dates("dMMM").string(from: d) + ", " + clock(d)
    }
}
