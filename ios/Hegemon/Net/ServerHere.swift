#if targetEnvironment(macCatalyst)
import Foundation
import Observation

/// The server on this very Mac, run by commands of its own program (docs/control.md): they need no relay and no internet, and work when
/// it hangs, ends at its start or isn't started. The settings and the note about no connection show the same one.
@MainActor @Observable
final class ServerHere {
    static let shared = ServerHere()

    enum Life: String, Decodable { case none, stopped, failing, starting, silent, running }

    struct Status: Decodable, Equatable {
        struct Server: Decodable, Equatable {
            let version: String   // "": from the sources
            let online: Bool      // the relay
            let working: [String] // what a restart would interrupt
            let until: Double?    // a new version waits: it restarts by itself by then, unix ms
            let newer, newerWhy: String?
        }
        let state: Life
        let version: String
        let built: Bool
        let folder, log: String
        let latest: String?
        let update: Bool
        let server: Server?
    }

    enum Doing: Equatable { case restarting(String), updating(String), folder, log }

    private(set) var status: Status?
    /// Looked, and the program there is none or doesn't know `status`: `InstallHere.here` says what's known.
    private(set) var here: InstallHere.Here?
    private(set) var latest: String? // what's out and newer than the installed one
    private(set) var doing: Doing?
    private(set) var trouble: (text: String, detail: String)?
    @ObservationIgnored private var checked = Date.distantPast

    private nonisolated static var program: String { InstallHere.program }
    private nonisolated static func decoder() -> JSONDecoder { let d = JSONDecoder(); d.keyDecodingStrategy = .convertFromSnakeCase; return d }

    /// While something of it is on the screen. What's out is asked apart, it takes the network.
    func watch() async {
        while !Task.isCancelled {
            await look()
            if doing == nil, status?.built == false, Date.now.timeIntervalSince(checked) > 600 {
                checked = .now
                if let s = await Self.ask(["--check"]) { latest = s.update ? s.latest : nil }
            }
            try? await Task.sleep(for: .seconds(3))
        }
    }

    func look() async {
        guard doing == nil else { return }
        let now = await Self.ask([])
        let known = now == nil ? await InstallHere.here() : nil
        guard doing == nil, !Task.isCancelled else { return }
        if status != now { status = now }
        if here != known { here = known }
        if now?.version == latest { latest = nil }
    }

    private nonisolated static func ask(_ more: [String]) async -> Status? {
        await Task.detached {
            guard FileManager.default.isExecutableFile(atPath: program) else { return nil }
            var s: Status?
            _ = RunHere.run([program, "status", "--json"] + more) { if let x = try? decoder().decode(Status.self, from: $0) { s = x } }
            return s
        }.value
    }

    private struct Line: Decodable, Sendable { let step, error, text, folder: String?; let kept: Int? }

    /// Its last line that isn't a step.
    private nonisolated static func run(_ words: [String], step: @escaping @Sendable (String) -> Void = { _ in }) async -> (Line?, RunHere.Result) {
        await Task.detached {
            var last: Line?
            let r = RunHere.run([program] + words) {
                guard let l = try? decoder().decode(Line.self, from: $0) else { return }
                if let s = l.step { step(s) } else { last = l }
            }
            return (last, r)
        }.value
    }

    func restart() async {
        guard doing == nil else { return }
        doing = .restarting("")
        trouble = nil
        let (said, r) = await Self.run(["restart", "--json"]) { s in Task { @MainActor in if case .restarting = self.doing { self.doing = .restarting(s) } } }
        doing = nil
        if r.code != 0 { trouble = (Self.words(said?.error), said?.text ?? r.complaint) }
        await look()
    }

    private static func words(_ code: String?) -> String {
        switch code {
        case "back": tr("The new version doesn't start here, so the one before is back.", "Новая версия здесь не запускается, поэтому вернулась прежняя.")
        case "start": tr("The server ends as soon as it's started. Its log says why.", "Сервер падает сразу после запуска. Причина в журнале.")
        case "service": tr("macOS doesn't start the server. See System Settings, General, Login Items: hegemon has to be allowed in the background.",
                           "macOS не запускает сервер. Проверьте Системные настройки, «Основные», «Объекты входа»: hegemon должно быть разрешено работать в фоне.")
        default: tr("The restart didn't work.", "Перезапустить не получилось.")
        }
    }

    /// Puts the newer version there. With nobody at work the server goes over to it at once, else by itself in ten minutes.
    func update() async {
        guard doing == nil else { return }
        doing = .updating("")
        trouble = nil
        do {
            let d = try await InstallHere.run { s in Task { @MainActor in if case .updating = self.doing { self.doing = .updating(s) } } }
            latest = nil
            doing = nil
            await look()
            if d.later == true, status?.server?.working.isEmpty == true { await restart() }
        } catch {
            doing = nil
            let f = error as? InstallHere.Failed
            trouble = (f?.text ?? tr("The update didn't work.", "Обновить не получилось."), f?.detail ?? error.localizedDescription)
            await look()
        }
    }

    struct Refused: Error { let text: String }

    /// Whether new projects could go there, and how many of those there are would stay where they lie.
    func tryFolder(_ path: String) async throws -> (name: String, kept: Int) { try await folder(path, ["--check"]) }
    func setFolder(_ path: String) async throws { _ = try await folder(path, []) }

    private func folder(_ path: String, _ more: [String]) async throws -> (name: String, kept: Int) {
        guard doing == nil else { throw Refused(text: tr("Something else is being done. Try again in a moment.", "Сейчас делается другое. Попробуйте чуть позже.")) }
        doing = .folder
        let (said, _) = await Self.run(["folder", path, "--json"] + more)
        doing = nil
        await look()
        guard let name = said?.folder else { throw Refused(text: said?.text.map(ServerText.show) ?? tr("The folder couldn't be changed.", "Сменить папку не получилось.")) }
        return (name, said?.kept ?? 0)
    }

    /// The log as it can be given to somebody: no names, paths, commands or messages in it.
    func cleanLog() async -> String? {
        guard doing == nil else { return nil }
        doing = .log
        defer { doing = nil }
        let to = FileManager.default.temporaryDirectory.appendingPathComponent("hegemon-\(UUID().uuidString).txt")
        defer { try? FileManager.default.removeItem(at: to) }
        let (_, r) = await Self.run(["log", "--share", to.path])
        return r.code == 0 ? try? String(contentsOf: to, encoding: .utf8) : nil
    }

    func openLog() {
        guard let path = status?.log else { return }
        Task.detached { _ = RunHere.run(["/usr/bin/open", path]) { _ in } } // Console, unless the person chose another
    }

    func forgetTrouble() { trouble = nil }
}
#endif
