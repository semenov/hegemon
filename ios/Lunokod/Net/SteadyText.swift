import Foundation

/// Gives Whisper a memory. It reads the last seconds anew every time and doesn't know what it
/// wrote before, so a full stop turns into a comma and back, a word goes from Russian to English
/// and back. Here each reading is laid over the text on the screen, word by word:
/// - new words, and anything among the last few, are taken at once: nothing waits;
/// - further back, a change of only case or punctuation is ignored;
/// - further back, another word is taken when several readings in a row bring it;
/// - further back, a word only left out stays: a short "So." at the start came and went for
///   seconds at a time, moving the whole text.
/// The final text, after Stop, doesn't pass here.
struct SteadyText {
    private(set) var words: [String] = []
    /// Changes waiting to be confirmed: how many readings in a row brought each.
    private var votes: [String: Int] = [:]

    var text: String { words.joined(separator: " ") }

    /// So many last words are still being heard.
    static let loose = 3

    /// The same word whatever its case and punctuation.
    static func key(_ s: String) -> String {
        let k = s.lowercased().replacingOccurrences(of: "ё", with: "е").filter { $0.isLetter || $0.isNumber }
        return k.isEmpty ? s : k
    }

    private static func endsSentence(_ s: String) -> Bool {
        s.last { !"\"»”)".contains($0) }.map { ".!?…".contains($0) } ?? false
    }

    mutating func read(_ reading: String) {
        let old = words, new = reading.split(whereSeparator: \.isWhitespace).map(String.init)
        let diff = new.map(Self.key).difference(from: old.map(Self.key))
        var removed = Set<Int>(), inserted = Set<Int>()
        for c in diff {
            switch c {
            case .remove(let i, _, _): removed.insert(i)
            case .insert(let i, _, _): inserted.insert(i)
            }
        }
        var out: [String] = []
        var seen: [String: Int] = [:]
        var i = 0, j = 0
        /// The end of the last word as the reading has it, when the screen keeps another.
        var readEnds: Bool?

        func take(_ w: String) {
            var w = w
            // After a word that kept its own full stop or comma, the capital goes with that.
            if let r = readEnds, let last = out.last, r != Self.endsSentence(last), let f = w.first {
                if !r { w = f.uppercased() + w.dropFirst() }
                else if w.dropFirst().allSatisfy({ !$0.isUppercase }) { w = f.lowercased() + w.dropFirst() }
            }
            out.append(w)
            readEnds = nil
        }

        while i < old.count || j < new.count {
            let a = i, c = j
            while i < old.count, removed.contains(i) { i += 1 }
            while j < new.count, inserted.contains(j) { j += 1 }
            if i > a || j > c {
                let was = old[a..<i], now = new[c..<j]
                let atEnd = i == old.count
                var accept = a >= old.count - Self.loose || atEnd && !now.isEmpty
                if !accept, !now.isEmpty {
                    let sign = "\(a)|" + was.map(Self.key).joined(separator: " ") + "|" + now.map(Self.key).joined(separator: " ")
                    let n = (votes[sign] ?? 0) + 1
                    seen[sign] = n
                    // The older, the surer it has to be.
                    accept = n >= (old.count - i < 12 ? 3 : 5)
                }
                if accept {
                    now.forEach { take($0) }
                } else {
                    out += was
                    readEnds = now.last.map(Self.endsSentence)
                }
                continue
            }
            // The same word in both.
            if i >= old.count - Self.loose {
                take(new[j])
            } else {
                out.append(old[i])
                readEnds = Self.endsSentence(new[j])
            }
            i += 1; j += 1
        }
        votes = seen
        words = out
    }
}
