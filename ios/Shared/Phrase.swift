import Foundation

// The interface in more than two languages (docs/language.md). In the code every text is still tr("English", "Русский"); the rest lie in
// backend/words/app-<language>.json by the English text, one set of files for this app and Android's. No translation: the English one is shown.

/// The languages the interface speaks, by their codes; `name` is its own word for itself.
enum Tongue: String, CaseIterable, Sendable {
    case english = "en", russian = "ru", german = "de", french = "fr", spanish = "es", portuguese = "pt-BR", japanese = "ja", korean = "ko"

    var name: String {
        switch self {
        case .english: "English"
        case .russian: "Русский"
        case .german: "Deutsch"
        case .french: "Français"
        case .spanish: "Español"
        case .portuguese: "Português (Brasil)"
        case .japanese: "日本語"
        case .korean: "한국어"
        }
    }

    /// Those whose words are here: English, Russian, and each with a file of them.
    static let ready: [Tongue] = allCases.filter { $0 == .english || $0 == .russian || Bundle.main.url(forResource: "app-" + $0.rawValue, withExtension: "json") != nil }

    /// Of the languages one has picked, in their order, the first that we speak.
    static func first(of languages: [String]) -> Tongue {
        Bundle.preferredLocalizations(from: ready.map(\.rawValue), forPreferences: languages).first.flatMap(Tongue.init) ?? .english
    }

    /// "1 file" or "2 files": in French and Portuguese nothing at all is one too.
    func isOne(_ n: Double) -> Bool { self == .french || self == .portuguese ? abs(n) < 2 : abs(n) == 1 }
    var decimalComma: Bool { switch self { case .russian, .german, .french, .spanish, .portuguese: true; default: false } }
}

/// The name of the app as the translations say it, "{app}" there. The one place for them.
let appName = "Lunokod"

/// A text as the code has it, with what's put into it kept apart: "\(n) files" is "{1} files" and "3". So it's found among the translations as it is.
struct Phrase: ExpressibleByStringInterpolation {
    let text: String, key: String, parts: [String]

    init(stringLiteral s: String) { (text, key, parts) = (s, s, []) }
    init(stringInterpolation i: Interpolation) { (text, key, parts) = (i.text, i.key, i.parts) }

    struct Interpolation: StringInterpolationProtocol {
        var text = "", key = "", parts: [String] = []
        init(literalCapacity: Int, interpolationCount: Int) { text.reserveCapacity(literalCapacity + 8 * interpolationCount) }
        mutating func appendLiteral(_ s: String) { text += s; key += s }
        mutating func appendInterpolation<T>(_ v: T) {
            let s = String(describing: v)
            text += s
            parts.append(s)
            key += "{\(parts.count)}"
        }
    }
}

/// The translations of the app's own texts into one language.
struct Wordbook: Sendable {
    let tongue: Tongue
    private var said: [String: String] = [:]
    /// The same English for two different things: by the Russian, which has two words for them. "Closed ‹Закрытые›" in the file.
    private var apart: [String: [String: String]] = [:]

    private static let lock = NSLock()
    nonisolated(unsafe) private static var kept: [Tongue: Wordbook] = [:]
    static func of(_ t: Tongue) -> Wordbook {
        lock.lock(); defer { lock.unlock() }
        if let w = kept[t] { return w }
        let w = Wordbook(t, Self.read("app-" + t.rawValue))
        kept[t] = w
        return w
    }

    static func read(_ name: String) -> [String: String] {
        guard let url = Bundle.main.url(forResource: name, withExtension: "json"), let data = try? Data(contentsOf: url) else { return [:] }
        return (try? JSONDecoder().decode([String: String].self, from: data)) ?? [:]
    }

    init(_ t: Tongue, _ all: [String: String]) {
        tongue = t
        for (k, v) in all {
            let k = k.replacingOccurrences(of: "{app}", with: appName), v = v.replacingOccurrences(of: "{app}", with: appName)
            if k.hasSuffix("›"), let r = k.range(of: " ‹", options: .backwards) {
                apart[String(k[..<r.lowerBound]), default: [:]][String(k[r.upperBound...].dropLast())] = v
            } else { said[k] = v }
        }
    }

    func say(_ p: Phrase, _ russian: () -> String) -> String {
        let key = p.key.contains("\n") ? Self.flat(p.key) : p.key
        if let a = apart[key], let s = a[russian()] { return s }
        guard let s = said[key] else { return p.text }
        return Self.fill(s, p.parts, tongue)
    }

    /// Lines of a long text as the files have them in their keys: without the empty ones and the indents.
    static func flat(_ s: String) -> String {
        s.split(separator: "\n").map { $0.trimmingCharacters(in: .whitespaces) }.filter { !$0.isEmpty }.joined(separator: "\n")
    }

    /// "{2} von {1}": what's put in by its number; "{1|Datei|Dateien}": a word in its number, by what stands in {1}.
    static func fill(_ s: String, _ parts: [String], _ t: Tongue) -> String {
        guard !parts.isEmpty, s.contains("{") else { return s }
        var out = "", rest = Substring(s)
        while let open = rest.firstIndex(of: "{") {
            out += rest[..<open]
            guard let end = rest[open...].firstIndex(of: "}") else { break }
            let hole = rest[rest.index(after: open)..<end].split(separator: "|", omittingEmptySubsequences: false)
            if let n = Int(hole[0]), n > 0, n <= parts.count, hole.count == 1 || hole.count == 3 {
                out += hole.count == 1 ? Substring(parts[n - 1]) : t.isOne(number(parts[n - 1])) ? hole[1] : hole[2]
            } else { out += rest[open...end] }
            rest = rest[rest.index(after: end)...]
        }
        return out + rest
    }

    private static func number(_ s: String) -> Double { Double(s.replacingOccurrences(of: ",", with: ".")) ?? 2 }
}
