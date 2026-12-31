import CryptoKit
import UIKit

/// "Report a problem" (docs/control.md, A report of a problem): the person's words, and with them versions and logs without names, paths and words of
/// theirs. It goes straight to the relay over HTTPS, `POST /v1/report`, so it needs no computer; from there as a letter to us.
struct ProblemReport: Encodable {
    let id: String, words: String, mail: String, attached: String

    static let mostWords = 8000
    /// Of each log: the end. The relay takes 256 KB in all. More than the server sends (`reportLog` in backend/sharelog.go), or its first lines were cut off.
    private static let mostLog = 56 << 10

    /// The same report has the same ID, so one that's sent again after a lost answer comes once. `salt`: this opening of the sheet.
    init(words: String, mail: String, attached: String, salt: UUID) {
        self.words = String(words.trimmingCharacters(in: .whitespacesAndNewlines).prefix(Self.mostWords))
        self.mail = mail.trimmingCharacters(in: .whitespacesAndNewlines)
        self.attached = attached
        let sum = SHA256.hash(data: Data((salt.uuidString + "\n" + self.mail + "\n" + self.words).utf8))
        id = sum.prefix(16).map { String(format: "%02x", $0) }.joined()
    }

    /// For the clipboard, when it can't be sent.
    var whole: String { words + (mail.isEmpty ? "" : "\n\n" + mail) + "\n\n" + attached }

    // MARK: What goes along

    /// English, as the logs are: it's for us to read, and the sheet shows all of it.
    @MainActor static func attached(_ store: AppStore, computerLog: String?) -> String {
        let f = DateFormatter()
        f.locale = Locale(identifier: "en_US_POSIX")
        f.dateFormat = "yyyy-MM-dd HH:mm ZZZZZ"
        let d = UIDevice.current, build = Bundle.main.object(forInfoDictionaryKey: "CFBundleVersion") as? String ?? "?"
        var out = ["App: Lunokod \(AppVersion.number) (\(build)), \(AppVersion.client), language \(Language.shared.code)",
                   "Device: \(ProcessInfo.processInfo.environment["SIMULATOR_MODEL_IDENTIFIER"] ?? Device.machine), \(d.systemName) \(d.systemVersion)",
                   "Time: \(f.string(from: .now))",
                   "Computer: " + (store.mac == nil ? "none connected yet" : state(store.connection) + (store.connection == .online ? ", \(store.way.map { "\($0.rawValue)" } ?? "?")" : ""))]
        if let s = store.server {
            out.append("Its Lunokod: \(s.version.flatMap { $0.isEmpty ? nil : $0 } ?? "from the sources"), api \(s.api ?? 1), \(Computer.shared.linux ? "Linux" : "Mac")")
        }
        let log = end(Log.clean)
        out += ["", "=== The app's log ===", log.isEmpty ? "(empty)" : log, "", "=== The computer's log ===", computerLog.map { end($0) } ?? "(not there: no connection, or its Lunokod is older)"]
        return out.joined(separator: "\n")
    }

    private static func state(_ c: AppStore.Connection) -> String {
        switch c {
        case .online: "connected"
        case .connecting: "connecting"
        case .offline(.other): "no connection" // its text may be anybody's
        case .offline(let t): "no connection, \(t)"
        }
    }

    /// The last whole lines of it.
    static func end(_ s: String, most: Int = mostLog) -> String {
        guard s.utf8.count > most else { return s }
        var left = most
        var lines: [Substring] = []
        for l in s.split(separator: "\n", omittingEmptySubsequences: false).reversed() {
            left -= l.utf8.count + 1
            if left < 0 { break }
            lines.append(l)
        }
        return "(only the end)\n" + lines.reversed().joined(separator: "\n")
    }

    /// The computer's own log, cleaned there: over the connection or, on the Mac itself, by its program when the server doesn't answer.
    @MainActor static func computerLog(_ store: AppStore) async -> String? {
        struct Answer: Decodable { let log: String }
        if store.connection == .online, store.server?.can("log") == true, let data = try? await store.call("GET", "/api/log", timeout: 8),
           let a = try? JSONDecoder().decode(Answer.self, from: data) { return a.log }
        #if targetEnvironment(macCatalyst)
        if store.isThisMac || store.mac == nil { return await ServerHere.shared.cleanLog() }
        #endif
        return nil
    }

    // MARK: Sending

    enum Failed: Error, Equatable {
        case noInternet, notYet, tooMany, mail, other

        /// What the relay answered; nil: it has it.
        init?(status: Int) {
            switch status {
            case 200..<300: return nil
            case 404: self = .notYet
            case 429, 507: self = .tooMany
            case 400: self = .mail
            default: self = .other
            }
        }

        var text: String {
            switch self {
            case .noInternet: tr("There's no internet on this device. What you wrote stays here.", "На этом устройстве нет интернета. Написанное останется здесь.")
            case .notYet: tr("Lunokod's server doesn't take reports yet. You can copy this one and send it to us in any other way.", "Сервер Lunokod пока не принимает такие сообщения. Можно скопировать всё и прислать нам любым другим способом.")
            case .tooMany: tr("Too many reports at the moment. Try again in ten minutes, what you wrote stays here.", "Сейчас слишком много сообщений. Попробуйте через десять минут, написанное останется здесь.")
            case .mail: tr("The server didn't take it. Check the email address.", "Сервер не принял сообщение. Проверьте адрес почты.")
            case .other: tr("Lunokod's server didn't take it. Try again a little later, what you wrote stays here.", "Сервер Lunokod не принял сообщение. Попробуйте чуть позже, написанное останется здесь.")
            }
        }
    }

    func send() async throws(Failed) {
        let base = Macs.newRelay.replacingOccurrences(of: "ws", with: "http", options: .anchored)
        guard let url = URL(string: base + "/v1/report"), let body = try? JSONEncoder().encode(self) else { throw .other }
        var r = URLRequest(url: url, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 30)
        r.httpMethod = "POST"
        r.setValue("application/json", forHTTPHeaderField: "Content-Type")
        let status: Int
        do {
            status = (try await URLSession.shared.upload(for: r, from: body).1 as? HTTPURLResponse)?.statusCode ?? 0
        } catch {
            Log.add("report: \(error)")
            throw [.notConnectedToInternet, .dataNotAllowed, .internationalRoamingOff].contains((error as? URLError)?.code) ? .noInternet : .other
        }
        Log.add("report: \(status)")
        if let f = Failed(status: status) { throw f }
    }
}
