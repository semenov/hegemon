#if targetEnvironment(macCatalyst)
import Foundation

/// Installs the server on this very Mac, or updates it, by the same command a person would paste into a terminal, told to ask nothing and
/// to print a line of JSON for each step (relay/install.sh, docs/release.md). Afterwards `ThisMac.link()` ties the app to it.
enum InstallHere {
    struct Done: Decodable {
        struct Note: Decodable { let code, text: String }
        let done: String // the version
        let was: String? // before: "" for none
        let later: Bool? // the server was at work: it goes over to the new version by itself
        let signedIn: Bool?
        let notes: [Note]? // what's left to do, "git" for one
    }

    struct Failed: Error {
        let code: String // system, root, network, damaged, write, built, service, start, other
        let detail: String // English, for the details
        var text: String {
            switch code {
            case "network": tr("The download didn't work. Check the internet and try again.", "Не удалось скачать. Проверьте интернет и попробуйте ещё раз.")
            case "damaged": tr("The file came damaged. Try again.", "Файл скачался с ошибкой. Попробуйте ещё раз.")
            case "system": tr("Hegemon doesn't run on this version of macOS: it needs 13 or later.", "Hegemon не работает на этой версии macOS: нужна 13 или новее.")
            case "built": tr("A Hegemon built from the sources is installed here already.", "Здесь уже стоит Hegemon, собранный из исходников.")
            default: tr("The installation didn't work.", "Установить не получилось.")
            }
        }
    }

    /// step: download, check, place, service, running.
    static func run(from: String = "https://hegemon.semenov.ai", step: @escaping @Sendable (String) -> Void) async throws -> Done {
        try await Task.detached { try spawn(from, step) }.value
    }

    /// Catalyst has no Process, but posix_spawn is there, and the app isn't in a sandbox.
    private static func spawn(_ from: String, _ step: (String) -> Void) throws -> Done {
        // The script is fetched whole first: with "curl | sh" a failed download looks like a success that said nothing.
        let command = #"s=$(curl -fsSL --connect-timeout 15 "$0/install" 2>&1) || { echo "$s" >&2; exit 7; }; printf '%s\n' "$s" | HEGEMON_FROM="$0" sh -s -- --json"#
        var out: [Int32] = [0, 0], err: [Int32] = [0, 0]
        guard pipe(&out) == 0, pipe(&err) == 0 else { throw Failed(code: "other", detail: "no pipe") }
        var files: posix_spawn_file_actions_t?, how: posix_spawnattr_t?
        posix_spawn_file_actions_init(&files)
        posix_spawnattr_init(&how)
        defer { posix_spawn_file_actions_destroy(&files); posix_spawnattr_destroy(&how) }
        posix_spawn_file_actions_addopen(&files, 0, "/dev/null", O_RDONLY, 0)
        posix_spawn_file_actions_adddup2(&files, out[1], 1)
        posix_spawn_file_actions_adddup2(&files, err[1], 2)
        posix_spawnattr_setflags(&how, Int16(POSIX_SPAWN_CLOEXEC_DEFAULT | POSIX_SPAWN_SETSID)) // none of the app's own files go along
        var args: [UnsafeMutablePointer<CChar>?] = ["/bin/sh", "-c", command, from].map { strdup($0) } + [nil]
        defer { args.forEach { free($0) } }
        var pid: pid_t = 0
        let failed = posix_spawn(&pid, "/bin/sh", &files, &how, &args, environ)
        close(out[1]); close(err[1])
        guard failed == 0 else {
            close(out[0]); close(err[0])
            throw Failed(code: "other", detail: String(cString: strerror(failed)))
        }
        // Read aside, or a long complaint would fill its pipe and stop the command.
        let complaint = Pieces()
        let reader = Thread { complaint.set((try? FileHandle(fileDescriptor: err[0], closeOnDealloc: true).readToEnd()) ?? Data()) }
        reader.start()

        struct Line: Decodable { let step, error, text: String? }
        var done: Done?, trouble: Failed?
        let decoder = JSONDecoder()
        decoder.keyDecodingStrategy = .convertFromSnakeCase
        let lines = fdopen(out[0], "r")
        var buffer: UnsafeMutablePointer<CChar>?, size = 0
        while getline(&buffer, &size, lines) > 0, let buffer {
            let data = Data(bytes: buffer, count: strlen(buffer))
            if let d = try? decoder.decode(Done.self, from: data) { done = d; continue }
            guard let l = try? decoder.decode(Line.self, from: data) else { continue }
            if let e = l.error { trouble = Failed(code: e, detail: l.text ?? "") } else if let s = l.step { step(s) }
        }
        free(buffer)
        fclose(lines)
        var status: Int32 = 0
        while waitpid(pid, &status, 0) == -1, errno == EINTR {}
        if let done, status == 0 { return done }
        throw trouble ?? Failed(code: (status >> 8) & 0xFF == 7 ? "network" : "other", detail: String(decoding: complaint.get(), as: UTF8.self))
    }

    /// What one thread reads for another.
    private final class Pieces: @unchecked Sendable {
        private let ready = DispatchSemaphore(value: 0)
        private var data = Data()
        func set(_ d: Data) { data = d; ready.signal() }
        func get() -> Data { _ = ready.wait(timeout: .now() + 2); return data }
    }

    #if DEBUG
    /// -installHere <address>: runs it at the start, without the screen; what came of it goes to the file -installLog and to the log.
    static func trial() {
        guard let from = UserDefaults.standard.string(forKey: "installHere") else { return }
        let path = UserDefaults.standard.string(forKey: "installLog") ?? "/dev/null"
        Task.detached {
            var said: [String] = []
            do {
                let d = try await run(from: from) { s in Log.add("install: \(s)") }
                said.append("done \(d.done), before \(d.was ?? "-"), signed in \(d.signedIn ?? false), notes \((d.notes ?? []).map(\.code))")
            } catch let e as Failed {
                said.append("failed \(e.code): \(e.text) | \(e.detail)")
            } catch { said.append("\(error)") }
            said.append(await ThisMac.link().map { "linked to \($0.macID)" } ?? "no link")
            said.forEach { Log.add("install: \($0)") }
            try? said.joined(separator: "\n").write(toFile: path, atomically: true, encoding: .utf8)
        }
    }
    #endif
}
#endif
