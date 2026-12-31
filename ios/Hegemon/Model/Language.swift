import Foundation
import Observation

/// The interface's language (the user asked, Dec 24): the system's unless another is picked in the
/// settings. The choice is kept where iOS keeps its own per-app one (Settings › Hegemon ›
/// Language), the app's "AppleLanguages", so the two never disagree, and what the system draws
/// itself (Copy, Paste, its questions) follows from the next launch on.
///
/// Every text in the app is `tr("Tasks", "Задачи")`, both languages side by side: read in a view's
/// body it is observed, so a switch redraws at once. Don't keep one in a `static let`.
@Observable final class Language {
    nonisolated(unsafe) static let shared = Language()

    enum Choice: String { case system, english = "en", russian = "ru" }

    private(set) var russian: Bool
    private(set) var choice: Choice

    private static let key = "AppleLanguages"
    private static var defaults: UserDefaults { .standard }

    private init() {
        // Launch arguments (-AppleLanguages, UI tests), then the app's choice, then the system's.
        russian = Self.isRussian(Self.defaults.stringArray(forKey: Self.key) ?? [])
        let own = Bundle.main.bundleIdentifier.flatMap { Self.defaults.persistentDomain(forName: $0)?[Self.key] as? [String] }
        choice = own.map { Self.isRussian($0) ? .russian : .english } ?? .system
    }

    func pick(_ c: Choice) {
        choice = c
        if c == .system { Self.defaults.removeObject(forKey: Self.key) } else { Self.defaults.set([c.rawValue], forKey: Self.key) }
        russian = c == .system ? Self.systemRussian : c == .russian
    }

    var code: String { russian ? "ru" : "en" }

    /// What the system's own language comes to here.
    static var systemRussian: Bool {
        isRussian(defaults.persistentDomain(forName: UserDefaults.globalDomain)?[key] as? [String] ?? Locale.preferredLanguages)
    }

    /// The languages of the system itself, two letters each, the first one first, whatever is chosen for the app.
    static var spoken: [String] {
        #if DEBUG
        if let l = defaults.string(forKey: "speechSpoken") { return [l] } // -speechSpoken de
        #endif
        let all = defaults.persistentDomain(forName: UserDefaults.globalDomain)?[key] as? [String] ?? Locale.preferredLanguages
        return all.compactMap { Locale(identifier: $0).language.languageCode?.identifier }.map { $0 == "no" || $0 == "nn" ? "nb" : $0 }
    }

    private static func isRussian(_ languages: [String]) -> Bool {
        Bundle.preferredLocalizations(from: ["en", "ru"], forPreferences: languages).first == "ru"
    }

    // MARK: Dates

    /// The user's region and clock, in the interface's language.
    var locale: Locale { russian ? Self.ru : Self.en }
    private static let en = make("en"), ru = make("ru")
    private static func make(_ language: String) -> Locale {
        var c = Locale.Components(locale: .current)
        c.languageComponents = .init(languageCode: .init(language), region: Locale.current.language.region)
        c.hourCycle = Locale.current.hourCycle
        return Locale(components: c)
    }

    /// Formatters are costly to make: kept, one a language.
    private static let lock = NSLock()
    nonisolated(unsafe) private static var formatters: [String: DateFormatter] = [:]
    func dates(_ template: String) -> DateFormatter {
        Self.lock.lock(); defer { Self.lock.unlock() }
        if let f = Self.formatters[code + template] { return f }
        let f = DateFormatter()
        f.locale = locale
        f.setLocalizedDateFormatFromTemplate(template)
        Self.formatters[code + template] = f
        return f
    }
}

/// A text of the interface, in its language now.
func tr(_ english: @autoclosure () -> String, _ russian: @autoclosure () -> String) -> String {
    Language.shared.russian ? russian() : english()
}

/// The kind of computer the app is tied to, as its server says it (`system` in the list, "mac" from one that doesn't):
/// kept for the start without a connection.
@Observable final class Computer {
    nonisolated(unsafe) static let shared = Computer()
    private(set) var linux: Bool
    private static func key(_ mac: String) -> String { "system." + mac }

    private init() { linux = Macs.current.map { Self.isLinux($0.id) } ?? false }
    private static func isLinux(_ mac: String) -> Bool { UserDefaults.standard.string(forKey: key(mac)) == "linux" }

    func turn(to mac: PairedMac?) { set(mac.map { Self.isLinux($0.id) } ?? false) }
    func learn(_ system: String, of mac: PairedMac?) {
        guard let mac else { return }
        UserDefaults.standard.set(system, forKey: Self.key(mac.id))
        if mac.id == Macs.current?.id { set(system == "linux") } // the last word of one that has just left the screen isn't about this one
    }
    private func set(_ l: Bool) { if linux != l { linux = l } }

    static func word(_ s: String) -> String {
        [("Маке", "компьютере"), ("Мака", "компьютера"), ("Маку", "компьютеру"), ("Мак", "компьютер"), ("Mac", "computer")].reduce(s) { s, w in
            let r = s.replacingOccurrences(of: "\\b\(w.0)\\b", with: w.1, options: .regularExpression)
            return s.hasPrefix(w.0) ? r.prefix(1).uppercased() + r.dropFirst() : r
        }
    }
}

/// `tr` for a text that names the Mac: tied to a Linux machine it says "computer".
func trc(_ english: @autoclosure () -> String, _ russian: @autoclosure () -> String) -> String {
    let s = tr(english(), russian())
    return Computer.shared.linux ? Computer.word(s) : s
}

/// "3 задачи": the number with the noun in its form.
func many(_ n: Int, _ one: String, _ few: String, _ many: String) -> String {
    let d = abs(n) % 10, h = abs(n) % 100
    return "\(n) " + (h > 10 && h < 20 ? many : d == 1 ? one : d > 1 && d < 5 ? few : many)
}

// MARK: The server's texts

/// The Mac's own words (errors, notices, why the tasks stopped) come in English, some from chats
/// saved long ago; `backend/russian.json`, which the server uses for its pushes too, has them in
/// Russian. What isn't there (Claude's words, a program's error) stays as it is.
enum ServerText {
    private struct Pattern { let parts: [String], russian: [String] }
    private static let table: (exact: [String: String], patterns: [Pattern]) = {
        guard let url = Bundle.main.url(forResource: "russian", withExtension: "json"), let data = try? Data(contentsOf: url),
              let all = try? JSONDecoder().decode([String: String].self, from: data) else { return ([:], []) }
        let ps = all.filter { $0.key.contains("*") }.map { Pattern(parts: $0.key.components(separatedBy: "*"), russian: $0.value.components(separatedBy: "*")) }
        // The most said first: "Renamed to *, in *" before "Renamed to *".
        return (all.filter { !$0.key.contains("*") }, ps.sorted { ($0.parts.joined().count, $0.parts[0]) > ($1.parts.joined().count, $1.parts[0]) })
    }()
    nonisolated(unsafe) private static let cache = NSCache<NSString, NSString>()

    static func show(_ s: String) -> String { Language.shared.russian ? russian(s) : s }

    /// One of the server's own texts, whatever the language.
    static func knows(_ s: String) -> Bool { table.exact[s] != nil }

    /// A message in the chat from the app itself ("Go on."): only a text known whole, since the user's and
    /// Claude's words come the same way.
    static func message(_ s: String) -> String { Language.shared.russian ? table.exact[s] ?? s : s }

    static func russian(_ s: String) -> String {
        if let r = table.exact[s] { return r }
        guard s.count < 2000 else { return s }
        if let c = cache.object(forKey: s as NSString) { return c as String }
        let r = matched(s) ?? s
        cache.setObject(r as NSString, forKey: s as NSString)
        return r
    }

    /// Each "*" is what stands there, put into Russian too if it's known. As ruPattern in russian.go.
    private static func matched(_ s: String) -> String? {
        next: for p in table.patterns {
            guard s.hasPrefix(p.parts[0]) else { continue }
            var rest = s.dropFirst(p.parts[0].count), out = p.russian[0]
            for i in 1..<p.parts.count {
                let part = p.parts[i], end: Substring.Index
                if i == p.parts.count - 1 {
                    guard rest.hasSuffix(part) else { continue next }
                    end = rest.index(rest.endIndex, offsetBy: -part.count)
                } else {
                    guard let r = rest.range(of: part) else { continue next }
                    end = r.lowerBound
                }
                guard end > rest.startIndex else { continue next }
                out += russian(String(rest[..<end])) + p.russian[i]
                rest = rest[rest.index(end, offsetBy: part.count)...]
            }
            return out
        }
        return nil
    }
}
