import Foundation
import Observation

/// The interface's language (the user asked, Dec 24; more than two, Dec 31): the system's unless another is picked in the
/// settings. The choice is kept where iOS keeps its own per-app one (Settings › Lunokod ›
/// Language), the app's "AppleLanguages", so the two never disagree, and what the system draws
/// itself (Copy, Paste, its questions) follows from the next launch on.
///
/// Every text in the app is `tr("Tasks", "Задачи")`, both languages side by side, and the others by the English one
/// (Shared/Phrase.swift): read in a view's body it is observed, so a switch redraws at once. Don't keep one in a `static let`.
@Observable final class Language {
    nonisolated(unsafe) static let shared = Language()

    private(set) var tongue: Tongue
    /// What's picked for the app; nil: as the system.
    private(set) var choice: Tongue?

    private static let key = "AppleLanguages"
    private static var defaults: UserDefaults { .standard }

    private init() {
        // Launch arguments (-AppleLanguages, UI tests), then the app's choice, then the system's.
        tongue = Tongue.first(of: Self.defaults.stringArray(forKey: Self.key) ?? [])
        let own = Bundle.main.bundleIdentifier.flatMap { Self.defaults.persistentDomain(forName: $0)?[Self.key] as? [String] }
        choice = own.map(Tongue.first)
    }

    func pick(_ c: Tongue?) {
        choice = c
        if let c { Self.defaults.set([c.rawValue], forKey: Self.key) } else { Self.defaults.removeObject(forKey: Self.key) }
        tongue = c ?? Self.system
    }

    var russian: Bool { tongue == .russian }
    var code: String { tongue.rawValue }

    /// What the system's own language comes to here.
    static var system: Tongue {
        Tongue.first(of: defaults.persistentDomain(forName: UserDefaults.globalDomain)?[key] as? [String] ?? Locale.preferredLanguages)
    }

    /// The languages of the system itself, two letters each, the first one first, whatever is chosen for the app.
    static var spoken: [String] {
        #if DEBUG
        if let l = defaults.string(forKey: "speechSpoken") { return [l] } // -speechSpoken de
        #endif
        let all = defaults.persistentDomain(forName: UserDefaults.globalDomain)?[key] as? [String] ?? Locale.preferredLanguages
        return all.compactMap { Locale(identifier: $0).language.languageCode?.identifier }.map { $0 == "no" || $0 == "nn" ? "nb" : $0 }
    }

    // MARK: Dates

    /// The user's region and clock, in the interface's language.
    var locale: Locale { Self.locales[tongue] ?? .current }
    private static let locales = Dictionary(uniqueKeysWithValues: Tongue.allCases.map { ($0, make($0.rawValue)) })
    private static func make(_ language: String) -> Locale {
        var c = Locale.Components(locale: .current)
        c.languageComponents = .init(languageCode: .init(String(language.prefix(2))), region: Locale.current.language.region)
        c.hourCycle = Locale.current.hourCycle
        return Locale(components: c)
    }

    /// "1.5" as it's written in this language.
    func decimal(_ s: String) -> String { tongue.decimalComma ? s.replacingOccurrences(of: ".", with: ",") : s }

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

/// The mark after a sentence that is put together of parts.
var fullStop: String { Language.shared.tongue == .japanese ? "。" : "." }

/// A text of the interface, in its language now.
func tr(_ english: @autoclosure () -> Phrase, _ russian: @autoclosure () -> String) -> String {
    switch Language.shared.tongue {
    case .english: english().text
    case .russian: russian()
    case let t: Wordbook.of(t).say(english(), russian)
    }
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

    static func word(_ s: String) -> String { word(s, Language.shared.tongue) }

    /// What stands for "Mac" there, with what goes before or after it and changes with it. As in Language.kt.
    static let words: [Tongue: [(String, String)]] = [
        .english: [("Mac", "computer")],
        .russian: [("Маке", "компьютере"), ("Мака", "компьютера"), ("Маку", "компьютеру"), ("Мак", "компьютер")],
        .german: [("Macs", "Computers"), ("Mac", "Computer")],
        .french: [("le Mac", "l’ordinateur"), ("Le Mac", "L’ordinateur"), ("du Mac", "de l’ordinateur"), ("au Mac", "à l’ordinateur"), ("ce Mac", "cet ordinateur"), ("Ce Mac", "Cet ordinateur"), ("Mac", "ordinateur")],
        .spanish: [("Mac", "ordenador")],
        .portuguese: [("Mac", "computador")],
        .japanese: [("Mac", "コンピュータ")],
        .korean: [("Mac은", "컴퓨터는"), ("Mac이", "컴퓨터가"), ("Mac을", "컴퓨터를"), ("Mac과", "컴퓨터와"), ("Mac으로", "컴퓨터로"), ("Mac", "컴퓨터")],
    ]
    static func word(_ s: String, _ t: Tongue) -> String {
        // Japanese and Korean write what follows a word right after it, so there's no end of it to look for.
        let whole = t != .japanese && t != .korean
        return (words[t] ?? []).reduce(s) { s, w in
            let r = s.replacingOccurrences(of: whole ? "\\b\(w.0)\\b" : w.0, with: w.1, options: .regularExpression)
            return s.hasPrefix(w.0) ? r.prefix(1).uppercased() + r.dropFirst() : r
        }
    }
}

/// `tr` for a text that names the Mac: tied to a Linux machine it says "computer".
func trc(_ english: @autoclosure () -> Phrase, _ russian: @autoclosure () -> String) -> String {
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
/// Russian, `backend/words/server-<language>.json` in the others. What isn't there (Claude's words, a program's error) stays as it is.
enum ServerText {
    private struct Pattern { let parts: [String], said: String }
    private struct Table {
        var exact: [String: String] = [:], patterns: [Pattern] = []
        /// Names of commands, put together from pieces: only for `title`.
        var pieces: [String: String] = [:], shapes: [Pattern] = []
    }
    private static let lock = NSLock()
    nonisolated(unsafe) private static var tables: [Tongue: Table] = [:]
    nonisolated(unsafe) private static let cache = NSCache<NSString, NSString>()

    /// In the files of the other languages a command's name begins with this.
    static let piece = "▸ "

    private static func table(_ t: Tongue) -> Table {
        lock.lock(); defer { lock.unlock() }
        if let known = tables[t] { return known }
        var out = Table()
        for (k, v) in Wordbook.read(t == .russian ? "russian" : "server-" + t.rawValue) {
            var said = v.replacingOccurrences(of: "{app}", with: appName)
            if t == .russian { // its "*" are in the same order as in English
                let p = v.components(separatedBy: "*")
                said = p[0] + p.dropFirst().enumerated().map { "{\($0 + 1)}" + $1 }.joined()
            }
            let of = k.hasPrefix(piece), k = (of ? String(k.dropFirst(piece.count)) : k).replacingOccurrences(of: "{app}", with: appName)
            let p = Pattern(parts: k.components(separatedBy: "*"), said: said)
            switch (of, k.contains("*")) {
            case (false, false): out.exact[k] = v.replacingOccurrences(of: "{app}", with: appName)
            case (false, true): out.patterns.append(p)
            case (true, false): out.pieces[k] = said
            case (true, true): out.shapes.append(p)
            }
        }
        // The most said first: "Renamed to *, in *" before "Renamed to *".
        func most(_ a: Pattern, _ b: Pattern) -> Bool { (a.parts.joined().count, a.parts[0]) > (b.parts.joined().count, b.parts[0]) }
        out.patterns.sort(by: most)
        out.shapes.sort(by: most)
        tables[t] = out
        return out
    }

    static func show(_ s: String) -> String { let t = Language.shared.tongue; return t == .english ? s : say(s, t) }

    /// One of the server's own texts, whatever the language.
    static func knows(_ s: String) -> Bool { table(.russian).exact[s] != nil }

    /// A message in the chat from the app itself ("Go on."): only a text known whole, since the user's and
    /// Claude's words come the same way.
    static func message(_ s: String) -> String { let t = Language.shared.tongue; return t == .english ? s : table(t).exact[s] ?? s }

    static func russian(_ s: String) -> String { say(s, .russian) }

    static func say(_ s: String, _ t: Tongue) -> String {
        let all = table(t)
        if let r = all.exact[s] { return r }
        guard s.count < 2000 else { return s }
        let key = (t.rawValue + s) as NSString
        if let c = cache.object(forKey: key) { return c as String }
        var r = matched(s, all.patterns, t) { say($0, t) } ?? s
        if r == s, s.contains("Hegemon") { // the app's name until Dec 31, in what was saved then
            let now = s.replacingOccurrences(of: "Hegemon", with: appName), said = say(now, t)
            if said != now { r = said }
        }
        cache.setObject(r as NSString, forKey: key)
        return r
    }

    /// What the server has put into Russian by itself (`title_ru`, `activity_ru`): its Russian, or the same in another language by the English. No
    /// Russian: they're the agent's words, or the same in every language.
    static func own(_ s: String, _ russian: String?) -> String {
        guard let russian, !russian.isEmpty else { return s }
        switch Language.shared.tongue {
        case .english: return s
        case .russian: return russian
        case let t:
            let said = say(s, t)
            return said == s ? title(s, t) : said
        }
    }

    /// The name of a command, "Edit chat.go with a script, run tests" (command_title.go), put together again from its pieces. As in ServerText.kt.
    static func title(_ s: String, _ t: Tongue) -> String {
        let all = table(t)
        func one(_ s: String) -> String {
            let big = s.prefix(1).uppercased() + s.dropFirst()
            if let p = all.pieces[big] ?? matched(big, all.shapes, t, one) { return p }
            // What's done, and to what: "Read a.go" is "Lesen: a.go", in every language alike.
            var verb = big[...]
            while let r = verb.range(of: " ", options: .backwards) {
                verb = verb[..<r.lowerBound]
                if let p = all.pieces[String(verb)] { return p + (t == .french ? "\u{00A0}: " : ": ") + big[r.upperBound...] }
            }
            return s
        }
        // A comma stands between two commands, and between the objects of one: "Read a.go, b.go".
        guard let r = s.range(of: #", (?=[a-z]+( |$))"#, options: .regularExpression) else { return one(s) }
        let second = String(s[r.upperBound...]), said = one(second)
        guard said != second else { return one(s) }
        let small = t == .french || t == .spanish || t == .portuguese
        return one(String(s[..<r.lowerBound])) + (t == .japanese ? "、" : ", ") + (small ? said.prefix(1).lowercased() + said.dropFirst() : said)
    }

    /// Each "*" is what stands there, translated too if it's known. As in languages.go.
    private static func matched(_ s: String, _ patterns: [Pattern], _ t: Tongue, _ inside: (String) -> String) -> String? {
        next: for p in patterns {
            guard s.hasPrefix(p.parts[0]) else { continue }
            var rest = s.dropFirst(p.parts[0].count), found: [String] = []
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
                found.append(inside(String(rest[..<end])))
                rest = rest[rest.index(end, offsetBy: part.count)...]
            }
            return Wordbook.fill(p.said, found, t)
        }
        return nil
    }
}
