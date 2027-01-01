#if targetEnvironment(macCatalyst)
import Foundation
import Observation

/// Speech recognition on this very Mac: installs, watches and removes steno, a program of its own (its docs/install.md), by the command
/// it gives for that. The server finds it by the key steno puts beside the config (docs/dictation.md). Since Dec 28 the app recognizes by
/// itself and installs it no more: only what it put here before is looked for and removed.
@MainActor @Observable
final class VoiceHere {
    static let shared = VoiceHere()

    enum State: Equatable {
        case unknown, absent
        case ready(shared: Bool) // shared: other apps use it too
        case own                 // set up by hand, or older than its `status`: the app leaves it alone
        case installing(String, done: Int64, total: Int64) // steno's step
        case removing
        case failed(String, detail: String)
    }
    private(set) var state = State.unknown
    @ObservationIgnored private var running: RunHere.Handle?

    /// What it takes, as steno measured it (its docs/install.md, Dec 24).
    static var takes: String {
        tr("Downloads 660 MB, takes 1.2 GB of disk, and about 2 GB of memory while you dictate. For Russian; the sound stays on this Mac.",
           "Скачает 660 МБ, займёт 1,2 ГБ на диске и около 2 ГБ памяти, пока вы диктуете. Для русского языка; звук не уходит с Мака.")
    }

    /// Why it can't work on this Mac; nil if it can. steno checks the same again, and the free disk too.
    static let cannot: String? = {
        var arm: Int32 = 0, size = MemoryLayout<Int32>.size
        sysctlbyname("hw.optional.arm64", &arm, &size, nil, 0)
        if arm != 1 { return tr("Needs a Mac with Apple's chip, M1 or later.", "Нужен Мак с процессором Apple, M1 или новее.") }
        if ProcessInfo.processInfo.physicalMemory < 8 << 30 { return tr("Needs 8 GB of memory.", "Нужно 8 ГБ памяти.") }
        var v = [CChar](repeating: 0, count: 64), n = 64 // ProcessInfo gives iOS's number here
        sysctlbyname("kern.osproductversion", &v, &n, nil, 0)
        if let major = Int(String(cString: v).prefix { $0 != "." }), major < 14 { return tr("Needs macOS 14 or later.", "Нужна macOS 14 или новее.") }
        return nil
    }()

    var busy: Bool {
        switch state { case .installing, .removing: true; default: false }
    }

    /// Put here by the app, and nobody else's: a removal that failed too.
    var leftover: Bool {
        switch state { case .ready(shared: false), .removing, .failed: true; default: false }
    }

    private nonisolated static let ours = ["lunokod", "hegemon"] // the name it was given under, until Jan 1, 2027 the second
    private nonisolated static var key: String { OldName.place(NSHomeDirectory() + "/.config/lunokod") + "/steno.key" }
    private nonisolated static var program: String {
        #if DEBUG
        if let s = getenv("STENO_STATE") { return String(cString: s) + "/bin/steno" } // a scratch steno
        #endif
        return NSHomeDirectory() + "/.local/bin/steno"
    }
    private static var source: String {
        #if DEBUG
        if let s = UserDefaults.standard.string(forKey: "voiceFrom") { return s } // -voiceFrom <address>: another install.sh
        #endif
        return "https://github.com/semenov/steno/releases/latest/download/install.sh"
    }

    private struct Line: Decodable {
        let event, step, code, error: String?
        let done, total: Int64?
        private enum Keys: String, CodingKey { case event, step, code, error, done, total }
        init(from d: Decoder) throws {
            let c = try d.container(keyedBy: Keys.self)
            func get<T: Decodable>(_ k: Keys) -> T? { try? c.decodeIfPresent(T.self, forKey: k) }
            event = get(.event); step = get(.step); code = get(.code); error = get(.error); done = get(.done); total = get(.total)
        }
    }
    private struct Status: Decodable { let installed, running: Bool; let runtime: String?; let apps: [String]? }

    private nonisolated static func status() -> Status? {
        var s: Status?
        _ = RunHere.run([program, "status", "--json"]) { if let x = try? JSONDecoder().decode(Status.self, from: $0) { s = x } }
        return s
    }

    /// Looks at what's here now.
    func look() async {
        guard !busy else { return }
        let now = await Task.detached { () -> State in
            guard FileManager.default.isExecutableFile(atPath: Self.program) else { return .absent }
            guard let s = Self.status() else { return .own }
            guard s.installed, FileManager.default.fileExists(atPath: Self.key), s.apps?.contains(where: Self.ours.contains) == true else { return .absent }
            if s.runtime == "by hand" { return .own }
            guard s.running else { return .absent } // stopped on the way: installing again finishes it
            return .ready(shared: s.apps?.contains { !Self.ours.contains($0) } == true)
        }.value
        guard !busy else { return }
        if case .failed = state, now == .absent { return } // says why until it's tried again
        state = now
    }

    /// Goes on in the background, whatever screen is open. Stopped or cut off, it goes on from the same byte the next time.
    func install() {
        guard !busy else { return }
        state = .installing("check", done: 0, total: 0)
        let handle = RunHere.Handle(), from = Self.source
        running = handle
        Task {
            let failed = await Task.detached { () -> State? in
                let command = #"s=$(curl -fsSL --connect-timeout 15 "$0" 2>&1) || { echo "$s" >&2; exit 7; }; printf '%s\n' "$s" | sh -s -- --json --app lunokod --key-file "$1""#
                var last: Line?
                let r = RunHere.run(["/bin/sh", "-c", command, from, Self.key], handle) { data in
                    guard let l = try? JSONDecoder().decode(Line.self, from: data) else { return }
                    switch l.event {
                    case "step", "progress":
                        let now = State.installing(l.step ?? "", done: l.done ?? 0, total: l.total ?? 0)
                        Task { @MainActor in if self.running === handle { self.state = now } }
                    case "done", "error": last = l
                    default: break
                    }
                }
                if r.code == 0, last?.event == "done" { return nil }
                if handle.wasStopped { return .absent }
                return .failed(Self.words(last?.code ?? (r.code == 7 ? "offline" : "")), detail: last?.error ?? r.complaint)
            }.value
            running = nil
            state = failed ?? .absent
            if failed == nil { await look() }
            tell()
        }
    }

    func stop() { running?.stop() }

    /// Others may use it too: then only Lunokod is put out.
    func remove() async {
        guard case .ready = state else { return }
        state = .removing
        let failed = await Task.detached { () -> State? in
            // Asked again: another app may have come meanwhile.
            guard let apps = Self.status()?.apps else { return .failed(tr("Voice input couldn't be removed.", "Убрать голосовой ввод не получилось."), detail: "") }
            let others = apps.contains { !Self.ours.contains($0) }, name = apps.first(where: Self.ours.contains) ?? "lunokod"
            var said: Line?
            let r = RunHere.run([Self.program] + (others ? ["app", "revoke", name] : ["remove", "--yes", "--json"])) {
                if let l = try? JSONDecoder().decode(Line.self, from: $0), l.event == "error" { said = l }
            }
            guard r.code == 0 else { return .failed(tr("Voice input couldn't be removed.", "Убрать голосовой ввод не получилось."), detail: said?.error ?? r.complaint) }
            try? FileManager.default.removeItem(atPath: Self.key)
            return nil
        }.value
        state = failed ?? .absent
        tell()
    }

    /// The server says in its list whether there's recognition: asks for the list again, and the microphone comes or goes.
    private func tell() {
        guard let id = ThisMac.id, let mac = Computers.shared.all.first(where: { $0.id == id }) else { return }
        Computers.shared.store(mac).askList()
    }

    private nonisolated static func words(_ code: String) -> String {
        switch code {
        case "offline": tr("The download stopped. Check the internet and try again: it goes on from the same place.", "Скачивание прервалось. Проверьте интернет и попробуйте ещё раз: оно продолжится с того же места.")
        case "checksum": tr("A file came damaged. Try again.", "Файл скачался с ошибкой. Попробуйте ещё раз.")
        case "disk": tr("Not enough free disk: 1.7 GB is needed while installing.", "Мало места на диске: на время установки нужно 1,7 ГБ.")
        case "memory": tr("Needs 8 GB of memory.", "Нужно 8 ГБ памяти.")
        case "macos": tr("Needs macOS 14 or later.", "Нужна macOS 14 или новее.")
        case "intel": tr("Needs a Mac with Apple's chip, M1 or later.", "Нужен Мак с процессором Apple, M1 или новее.")
        case "busy": tr("It's being installed already. Try again in a minute.", "Он уже устанавливается. Попробуйте через минуту.")
        default: tr("Voice input couldn't be installed.", "Установить голосовой ввод не получилось.")
        }
    }
}
#endif
