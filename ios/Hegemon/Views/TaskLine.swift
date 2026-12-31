import SwiftUI

/// A thing there's only one of (`hegemon use`) that a task's command holds or waits for, while anybody waits (backend/line_move.go).
struct ThingLine: Codable, Equatable, Sendable, Identifiable {
    var name: String
    /// Who has it, then who waits, in their order.
    var rows: [Row]
    /// It's room on the computer itself, for something heavy (backend/load.go), and what there isn't enough of.
    var room: Bool?
    var lacks: Lacks?
    var id: String { name }

    struct Lacks: Codable, Equatable, Sendable {
        /// memory, disk, cpu
        var what: String
        var need: Double?
        /// In bytes; for the processors how loaded they are, in percent.
        var free: Double?

        var words: String {
            switch what {
            case "memory": tr("Waits for memory: needs \(Self.size(need)), \(Self.size(free)) free", "Ждёт памяти: нужно \(Self.size(need)), свободно \(Self.size(free))")
            case "disk": tr("Waits for disk space: needs \(Self.size(need)), \(Self.size(free)) free", "Ждёт места на диске: нужно \(Self.size(need)), свободно \(Self.size(free))")
            case "cpu": tr("Waits: the processors are overloaded", "Ждёт: процессор перегружен")
            default: ThingLine.forRoom
            }
        }
        static func size(_ n: Double?) -> String {
            let gb = (n ?? 0) / 1_073_741_824
            let s = gb >= 10 || gb == gb.rounded() ? String(Int(gb.rounded())) : String(format: "%.1f", locale: Locale(identifier: tr("en_US", "ru_RU")), gb)
            return s + tr(" GB", " ГБ")
        }
    }

    static var forRoom: String { tr("Waits for room on the computer", "Ждёт, пока на компьютере освободится место") }

    struct Row: Codable, Equatable, Sendable, Identifiable {
        var id: String
        /// This task's own.
        var me: Bool?
        var holds: Bool?
        var since: Double?
        /// Another project.
        var project: String?
        /// A task's; else it's the project's chat, or somebody's terminal.
        var key: String?
        var title: String?
        var cmd: String?
        /// A manager has moved it: "chat" the project's, "hq" the chat over all, and why; "merge", "deploy": the app, for its task merges or it installs what's finished.
        var by: String?
        var why: String?

        var who: String {
            if let title, !title.isEmpty { return title }
            return cmd.map { $0.isEmpty ? tr("A command", "Команда") : $0 } ?? tr("A command", "Команда")
        }
        var moved: String? {
            guard let by else { return nil }
            if by == "merge" { return tr("Goes first: the other tasks can't merge until it's done", "Идёт первой: пока она не закончит, другие задачи не могут слиться") }
            if by == "deploy" { return tr("Goes first: the others can't install theirs until it's done", "Идёт первой: пока она не закончит, другие не могут установить своё") }
            let who = by == "hq" ? tr("Moved from the general chat", "Место изменил общий чат") : tr("Moved by the project chat", "Место изменил чат проекта")
            return why.map { $0.isEmpty ? who : who + ": " + MD.plain($0) } ?? who
        }
    }

    var holder: Row? { rows.first { $0.holds == true } }
    var waiting: [Row] { rows.filter { $0.holds != true } }
    /// The place of this task's first command there, from 1; nil if it only holds the thing.
    var place: Int? { holder?.me == true ? nil : waiting.firstIndex { $0.me == true }.map { $0 + 1 } }
}

/// On a task's card: its place in the line, or how many wait for it.
struct LineNote: View {
    let task: Todo

    var body: some View {
        if let l = task.waitsInLine ?? task.things?.first {
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline, spacing: 6) {
                    Image(systemName: l.room == true ? "memorychip" : "list.number").font(.ui(11, .semibold)).frame(width: 14).foregroundStyle(l.place == nil ? Theme.accent : Theme.muted)
                    Text(words(l)).lineLimit(2).fixedSize(horizontal: false, vertical: true)
                }
                if l.place != nil, let m = l.waiting.first(where: { $0.me == true })?.moved {
                    Text(m).foregroundStyle(Theme.violet).lineLimit(2).padding(.leading, 20)
                }
            }
            .font(.ui(13)).foregroundStyle(Theme.muted)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("task.lineNote")
        }
    }

    private func words(_ l: ThingLine) -> String {
        if l.room == true { return l.lacks?.words ?? ThingLine.forRoom }
        guard let place = l.place else {
            return tr("Uses \(l.name), \(l.waiting.count) waiting", "Занимает \(l.name), в очереди: \(l.waiting.count)")
        }
        let s = tr("In line for \(l.name): \(place) of \(l.waiting.count)", "Очередь на \(l.name): \(place)-е место из \(l.waiting.count)")
        return l.holder.map { s + tr(", now “\($0.who)”", ", сейчас «\($0.who)»") } ?? s
    }
}

/// On its page: the whole line, with who has moved whom.
struct ThingLines: View {
    let lines: [ThingLine]

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            ForEach(lines) { l in
                VStack(alignment: .leading, spacing: 11) {
                    Text(l.room == true ? l.lacks?.words ?? ThingLine.forRoom : tr("In line for \(l.name)", "Очередь на \(l.name)")).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                    ForEach(l.rows.filter { $0.holds == true }) { row($0, nil) }
                    ForEach(Array(l.waiting.enumerated()), id: \.element.id) { i, r in row(r, i + 1) }
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("line.\(l.name)")
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private func row(_ r: ThingLine.Row, _ place: Int?) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            Group {
                if let place { Text("\(place)").monospacedDigit().foregroundStyle(Theme.faint) } else { Image(systemName: "play.fill").font(.ui(10)).foregroundStyle(Theme.accent) }
            }
            .font(.ui(14)).frame(width: 20)
            VStack(alignment: .leading, spacing: 2) {
                LinkedText(r.me == true ? tr("This task", "Эта задача") : r.who, size: 15).foregroundStyle(r.me == true ? Theme.accent : Theme.text)
                    .lineLimit(2).fixedSize(horizontal: false, vertical: true)
                TimelineView(.periodic(from: .now, by: 30)) { _ in
                    Text([r.project, state(r)].compactMap { $0 }.joined(separator: " · ")).font(.ui(12.5)).foregroundStyle(Theme.faint)
                }
                if let m = r.moved {
                    Text(m).font(.ui(13.5)).foregroundStyle(Theme.violet).fixedSize(horizontal: false, vertical: true)
                }
            }
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("line.row")
    }

    private func state(_ r: ThingLine.Row) -> String {
        let s = r.holds == true ? tr("at work", "работает") : tr("waits", "ждёт")
        guard let since = r.since else { return s }
        let min = Int(max(0, Date().timeIntervalSince1970 - since / 1000) / 60)
        if min < 1 { return s }
        return s + " " + (min < 60 ? tr("\(min) min", "\(min) мин") : tr("\(min / 60) h \(min % 60) min", "\(min / 60) ч \(min % 60) мин"))
    }
}
