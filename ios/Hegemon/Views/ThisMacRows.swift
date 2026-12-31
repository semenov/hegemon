#if targetEnvironment(macCatalyst)
import SwiftUI
import UniformTypeIdentifiers

/// This Mac in the settings, whichever computer is on the screen (docs/control.md; the user picked the first of tools/server-drafts): the
/// server here, its log, the voice input of before if the app put it here. On a Mac that's only a screen there's one row, to install it.
struct ThisMacRows: View {
    let close: () -> Void
    @State private var server = ServerHere.shared
    @State private var voice = VoiceHere.shared

    var body: some View {
        VStack(spacing: 0) {
            ServerRow(install: { close(); FirstLaunch.shared.addHere() })
            if let s = server.status, s.state != .none {
                HereLine()
                LogRow()
            }
            if voice.leftover {
                HereLine()
                OldVoiceRow()
            }
            if released {
                HereLine()
                RemoveRow(close: close)
            }
        }
        .task { await server.watch() }
        .task { await voice.look() }
    }

    private var released: Bool {
        if let s = server.status { return s.state != .none && !s.built }
        if case .released = server.here { return true }
        return false
    }
}

private struct HereLine: View {
    var body: some View { Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 16) }
}

/// A row's title, what can be done, and a note under them.
private struct HereRow<Actions: View>: View {
    let title: String
    let note: String
    var dot: Color?
    var failed: (text: String, detail: String)?
    @ViewBuilder let actions: Actions

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline, spacing: 14) {
                HStack(spacing: 8) {
                    if let dot { Circle().fill(dot).frame(width: 8, height: 8) }
                    Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                }
                Spacer(minLength: 0)
                actions
            }
            Text(note).font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            if let failed {
                Text(failed.text).font(.ui(13)).foregroundStyle(Theme.red).fixedSize(horizontal: false, vertical: true)
                if !failed.detail.isEmpty {
                    Text(failed.detail).font(.code(12)).foregroundStyle(Theme.faint).lineLimit(5).textSelection(.enabled)
                }
            }
        }
        .multilineTextAlignment(.leading)
        .padding(.horizontal, 16).padding(.vertical, 12)
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

private struct HereButton: View {
    let title: String
    var color = Theme.accent
    let act: () -> Void
    var body: some View {
        Button(action: act) { Text(title).font(.ui(14.5, .medium)).foregroundStyle(color).lineLimit(1).fixedSize().contentShape(Rectangle()) }.buttonStyle(.plain)
    }
}

private struct HereSpinner: View {
    var body: some View { ProgressView().controlSize(.small).tint(Theme.muted) }
}

/// Whether the server works, and Restart. Also under "No connection" when it's this Mac's.
struct ServerRow: View {
    var install: (() -> Void)?
    @State private var server = ServerHere.shared
    @State private var asking: [String]?

    var body: some View {
        HereRow(title: title, note: note, dot: dot, failed: server.trouble) {
            switch server.doing {
            case .restarting, .updating: HereSpinner()
            default:
                if let s = server.status { actions(s) }
                else if server.here == InstallHere.Here.none { if let install { HereButton(title: tr("Install", "Установить"), act: install) } }
                else if server.here == nil { HereSpinner() }
            }
        }
        .asks($asking, title: { _ in tr("Restart the server?", "Перезапустить сервер?") }, yes: tr("Restart", "Перезапустить"), role: nil, note: { names in
            let who = names.prefix(5).joined(separator: ", ") + (names.count > 5 ? tr(" and \(names.count - 5) more", " и ещё \(names.count - 5)") : "")
            return tr("At work now: \(who). The server waits for a good moment, a minute at most. What it interrupts goes on by itself.",
                      "Сейчас работают: \(who). Сервер подождёт удобного момента, не дольше минуты. Прерванное продолжится само.")
        }) { _ in Task { await server.restart() } }
    }

    @ViewBuilder private func actions(_ s: ServerHere.Status) -> some View {
        if s.state == .none {
            if let install { HereButton(title: tr("Install", "Установить"), act: install) }
        } else {
            if server.latest != nil, !s.built { HereButton(title: tr("Update", "Обновить")) { Task { await server.update() } } }
            switch s.state {
            case .stopped: HereButton(title: tr("Start", "Запустить")) { Task { await server.restart() } }
            case .failing: HereButton(title: tr("Try again", "Попробовать снова")) { Task { await server.restart() } }
            case .starting: HereSpinner()
            default: HereButton(title: tr("Restart", "Перезапустить"), act: restart)
            }
        }
    }

    /// Asks only when somebody is at work, as of this moment.
    private func restart() {
        Task {
            await server.look()
            if let w = server.status?.server?.working, !w.isEmpty { asking = w } else { await server.restart() }
        }
    }

    private var dot: Color? {
        switch server.status?.state {
        case .running: server.status?.server?.online == false ? Theme.yellow : Theme.green
        case .silent, .failing: Theme.red
        case .stopped, .starting: Theme.faint
        case Life.none?, nil: nil
        }
    }
    private typealias Life = ServerHere.Life

    private var title: String {
        switch server.status?.state {
        case .running: tr("The server works", "Сервер работает")
        case .silent: tr("The server doesn't answer", "Сервер не отвечает")
        case .failing: tr("The server doesn't start", "Сервер не запускается")
        case .stopped: tr("The server is stopped", "Сервер остановлен")
        case .starting: tr("The server is starting", "Сервер запускается")
        case Life.none?: tr("No server here", "Сервера здесь нет")
        case nil: server.here == InstallHere.Here.none ? tr("No server here", "Сервера здесь нет") : tr("Hegemon's server", "Сервер Hegemon")
        }
    }

    private var note: String {
        switch server.doing {
        case .restarting(let step):
            switch step {
            case "ending": return tr("Ending the one that hangs", "Завершаю зависший")
            case "starting": return tr("Starting", "Запускаю")
            default: return tr("Waiting for a good moment, a minute at most", "Жду удобного момента, не дольше минуты")
            }
        case .updating(let step): return step == "" || step == "download" ? tr("Downloading the new version", "Скачиваю новую версию") : tr("Putting the new version in place", "Ставлю новую версию")
        default: break
        }
        guard let s = server.status else {
            switch server.here {
            case nil: return " "
            case InstallHere.Here.none?: return Self.nowhere
            case .built?: return tr("Built from the sources, so it's updated and removed by hand.", "Собран из исходников, поэтому обновляется и убирается вручную.")
            case .released(let v)?: return tr("Version \(v), works in the background. It updates by itself.", "Версия \(v), работает в фоне. Обновляется сам.")
            }
        }
        switch s.state {
        case .none: return Self.nowhere
        case .stopped: return tr("The agents here don't work, and the phone doesn't reach this Mac.", "Агенты здесь не работают, с телефона сюда не попасть.")
        case .failing: return tr("It's started and ends at once. The log says why.", "Запускается и сразу останавливается. Причина в журнале.")
        case .starting: return tr("It reads the chats. That takes some seconds.", "Читает чаты, это занимает несколько секунд.")
        case .silent: return tr("It runs, but keeps quiet. A restart usually helps.", "Запущен, но молчит. Перезапуск обычно помогает.")
        case .running: return works(s)
        }
    }

    private static var nowhere: String {
        tr("The agents work on another computer. The server can be put here too.", "Агенты работают на другом компьютере. Можно поставить сервер и сюда.")
    }

    private func works(_ s: ServerHere.Status) -> String {
        var out: [String] = []
        let now = s.server?.version ?? s.version
        if s.built { out.append(tr("Built from the sources: `make install` updates it.", "Собран из исходников: обновляется через make install.").replacingOccurrences(of: "`", with: "")) }
        else if let v = server.latest { out.append(tr("Version \(now). \(v) is out.", "Версия \(now). Вышла \(v).")) }
        else if s.server?.until == nil { out.append(tr("Version \(now). It updates by itself.", "Версия \(now). Обновляется сам.")) }
        if let t = s.server?.until {
            let at = Date(timeIntervalSince1970: t / 1000).formatted(Date.FormatStyle(date: .omitted, time: .shortened, locale: Language.shared.locale))
            out.append(tr("A new version is in place: the server goes over to it by itself by \(at).", "Новая версия уже на месте: сервер перейдёт на неё сам до \(at)."))
        }
        if s.server?.online == false { out.append(tr("It has no connection to the internet: the phone doesn't reach it now.", "У него нет связи с интернетом: с телефона сюда сейчас не попасть.")) }
        return out.joined(separator: " ")
    }
}

private struct LogRow: View {
    @State private var server = ServerHere.shared
    @State private var file: TextFile?
    @State private var failed = false

    var body: some View {
        HereRow(title: tr("Log", "Журнал"), note: tr("If something doesn't work. Saved to be sent, it has no names, paths or messages in it.", "Если что-то не работает. Для отправки сохраняется без имён, путей и переписки."),
                failed: failed ? (tr("The log couldn't be saved.", "Сохранить журнал не получилось."), "") : nil) {
            if server.doing == .log { HereSpinner() } else {
                HereButton(title: tr("Open", "Открыть")) { server.openLog() }
                HereButton(title: tr("Save", "Сохранить")) {
                    Task {
                        let text = await server.cleanLog()
                        failed = text == nil
                        file = text.map(TextFile.init)
                    }
                }
            }
        }
        .fileExporter(isPresented: Binding(get: { file != nil }, set: { if !$0 { file = nil } }), document: file, contentType: .plainText, defaultFilename: "hegemon-log") { r in
            if case .failure = r { failed = true }
        }
    }
}

private struct TextFile: FileDocument {
    static let readableContentTypes = [UTType.plainText]
    let text: String
    init(_ text: String) { self.text = text }
    init(configuration: ReadConfiguration) throws { text = String(decoding: configuration.file.regularFileContents ?? Data(), as: UTF8.self) }
    func fileWrapper(configuration: WriteConfiguration) throws -> FileWrapper { FileWrapper(regularFileWithContents: Data(text.utf8)) }
}

/// steno, which the app put here for dictation until Dec 28: the app recognizes by itself now (docs/dictation.md), so it can go. Not
/// shown for one set up by hand, nor for one that other apps use too.
private struct OldVoiceRow: View {
    @State private var voice = VoiceHere.shared
    @State private var confirm = false

    var body: some View {
        HereRow(title: tr("The old voice input", "Прежний голосовой ввод"),
                note: tr("Dictation doesn't need it any more: the app has a model of its own. Removing it frees 1.2 GB.", "Для диктовки больше не нужен: у приложения своя модель. Если убрать, освободится 1,2 ГБ."), failed: failed) {
            if voice.busy { HereSpinner() } else { HereButton(title: tr("Remove", "Убрать"), color: Theme.red) { confirm = true } }
        }
        .asks(tr("Remove the old voice input?", "Убрать прежний голосовой ввод?"), $confirm, yes: tr("Remove", "Убрать"),
              note: tr("1.2 GB are deleted from this Mac. Dictation in the app stays.", "С этого Мака удалится 1,2 ГБ. Диктовка в приложении останется.")) {
            Task {
                await voice.look() // after a failure, whether it's still here
                await voice.remove()
            }
        }
    }

    private var failed: (text: String, detail: String)? {
        if case .failed(let why, let detail) = voice.state { (why, detail) } else { nil }
    }
}

private struct RemoveRow: View {
    let close: () -> Void
    @State private var confirm = false
    @State private var removing = false
    @State private var failed: InstallHere.Failed?

    var body: some View {
        HereRow(title: tr("Remove the server", "Убрать сервер"), note: tr("The projects and the chats stay on the disk.", "Проекты и чаты останутся на диске."), failed: failed.map { ($0.text, $0.detail) }) {
            if removing { HereSpinner() } else { HereButton(title: tr("Remove", "Убрать"), color: Theme.red) { confirm = true } }
        }
        .asks(tr("Remove the server from this Mac?", "Убрать сервер с этого Мака?"), $confirm, yes: tr("Remove", "Убрать"),
              note: tr("The agents here stop, and this Mac disconnects from all your devices. The projects and the chats stay on the disk: install it again and they're back.",
                       "Агенты здесь остановятся, и этот Мак отключится от всех ваших устройств. Проекты и чаты останутся на диске: поставите снова, и они вернутся."), remove)
    }

    private func remove() {
        removing = true
        failed = nil
        Task {
            defer { removing = false }
            await VoiceHere.shared.look()
            await VoiceHere.shared.remove()
            do {
                try await InstallHere.remove()
                await ServerHere.shared.look()
                guard let id = ThisMac.id else { return }
                close()
                try? await Task.sleep(for: .seconds(0.45)) // the panel goes first, as with Forget
                Computers.shared.forget(id)
            } catch { failed = error as? InstallHere.Failed ?? .init(code: "remove", detail: error.localizedDescription) }
        }
    }
}
#endif
