import Foundation

/// Whisper reads the last seconds again and again and changes its mind: a half-heard last word
/// is a guess ("telescope", then "telephone"), commas and capitals come and go. This lets through
/// only what two readings in a row agree on, so what's on the screen rarely changes. The final
/// text on Stop doesn't pass here.
struct SteadyText {
    private(set) var shown: [String] = []
    private var last: [String] = []
    private var movedAt: Double = 0

    /// Words this close to the end may still get their comma or capital; earlier ones keep
    /// what they have, or a comma there wraps every line after it anew.
    static let loose = 3
    /// With readings that keep disagreeing, show the newest one after this long.
    static let patience = 2.5

    /// The same word whatever its case and punctuation.
    static func key(_ s: String) -> String {
        let k = s.lowercased().filter { $0.isLetter || $0.isNumber }
        return k.isEmpty ? s : k
    }

    /// A new reading, at `now` seconds; true if `shown` changed.
    mutating func read(_ words: [String], now: Double) -> Bool {
        let agreed = zip(last, words).prefix { Self.key($0) == Self.key($1) }.count
        last = words
        if agreed >= shown.count { return show(Array(words.prefix(agreed)), now: now) }
        if now - movedAt > Self.patience { return show(Array(words.dropLast()), now: now) }
        return false
    }

    /// No new reading for a moment: the last one is settled, its last word too.
    mutating func settle(now: Double) -> Bool { show(last, now: now) }

    private mutating func show(_ words: [String], now: Double) -> Bool {
        var next = words
        for i in next.indices.dropLast(Self.loose) where i < shown.count && Self.key(shown[i]) == Self.key(next[i]) {
            next[i] = shown[i]
        }
        movedAt = now
        guard next != shown else { return false }
        shown = next
        return true
    }
}
