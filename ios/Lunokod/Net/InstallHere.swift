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
            case "system": tr("Lunokod doesn't run on this version of macOS: it needs 13 or later.", "Lunokod не работает на этой версии macOS: нужна 13 или новее.")
            case "built": tr("A Lunokod built from the sources is installed here already.", "Здесь уже стоит Lunokod, собранный из исходников.")
            case "remove": tr("The server couldn't be removed.", "Убрать сервер не получилось.")
            default: tr("The installation didn't work.", "Установить не получилось.")
            }
        }
    }

    private static var source: String {
        #if DEBUG
        if let s = UserDefaults.standard.string(forKey: "installFrom") { return s } // -installFrom <address>: a trial relay
        #endif
        return "https://lunokod.semenov.ai"
    }

    /// step: download, check, place, service, running.
    static func run(from: String = source, step: @escaping @Sendable (String) -> Void) async throws -> Done {
        try await Task.detached { try spawn(from, step) }.value
    }

    private static func spawn(_ from: String, _ step: (String) -> Void) throws -> Done {
        // The script is fetched whole first: with "curl | sh" a failed download looks like a success that said nothing.
        let command = #"s=$(curl -fsSL --connect-timeout 15 "$0/install" 2>&1) || { echo "$s" >&2; exit 7; }; printf '%s\n' "$s" | LUNOKOD_FROM="$0" HEGEMON_FROM="$0" sh -s -- --json"#
        struct Line: Decodable { let step, error, text: String? }
        var done: Done?, trouble: Failed?
        let decoder = JSONDecoder()
        decoder.keyDecodingStrategy = .convertFromSnakeCase
        let r = RunHere.run(["/bin/sh", "-c", command, from]) { data in
            if let d = try? decoder.decode(Done.self, from: data) { done = d; return }
            guard let l = try? decoder.decode(Line.self, from: data) else { return }
            if let e = l.error { trouble = Failed(code: e, detail: l.text ?? "") } else if let s = l.step { step(s) }
        }
        if let done, r.code == 0 { return done }
        throw trouble ?? Failed(code: r.code == 7 ? "network" : "other", detail: r.complaint)
    }

    // MARK: What's here

    enum Here: Equatable { case none, built, released(String) }

    static var program: String { OldName.place(NSHomeDirectory() + "/.local/bin/lunokod") }

    /// The server's program on this Mac: none, one built from the sources, which the app leaves alone, or a released one.
    static func here() async -> Here {
        guard FileManager.default.isExecutableFile(atPath: program) else { return .none }
        return await Task.detached {
            var said = ""
            _ = RunHere.run([program, "version"]) { said += String(decoding: $0, as: UTF8.self) }
            let v = said.trimmingCharacters(in: .whitespacesAndNewlines)
            return v.wholeMatch(of: /(?:lunokod|hegemon) (\d[\d.]*)/).map { .released(String($0.1)) } ?? .built
        }.value
    }

    /// Takes the service and the program away; the chats and the projects stay.
    static func remove() async throws {
        let r = await Task.detached { RunHere.run([program, "uninstall", "--keep-chats"]) { _ in } }.value
        if r.code != 0 { throw Failed(code: "remove", detail: r.complaint) }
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
