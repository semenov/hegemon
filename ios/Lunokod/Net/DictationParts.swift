import Foundation

/// A long dictation goes to the computer in parts: it keeps one's sound in memory, an hour of it at most (backend/hearing.go, hearMost). After
/// `most` a part ends at the first pause, or `slack` later in any case, and the next begins, so the person never comes to the limit.
struct DictationParts {
    static let second = 32000 // 16 kHz mono, 16 bit
    var most = 50 * 60 * second, slack = 5 * 60 * second

    /// What the parts before this one came to.
    private(set) var text = ""
    /// Where the part now going ends; nil: not yet.
    private(set) var cut: Int?
    private var looked = 0

    /// `all` is the sound of this part and what has been said since; `handed`: so much of it the computer has, so it can't end before that.
    mutating func look(_ all: Data, handed: Int = 0) {
        let piece = Self.second * 3 / 10
        guard cut == nil, all.count >= most + piece else { return }
        looked = max(looked, most)
        while looked + piece <= min(all.count, most + slack) {
            if Self.quiet(all, looked, piece) { cut = max(looked + piece / 4 * 2, handed); return } // even: a sample is two bytes
            looked += piece
        }
        if all.count >= most + slack { cut = max(most + slack, handed) }
    }

    /// The part is over, with this text; its sound isn't needed any more.
    mutating func next(_ heard: String, _ all: inout Data) {
        text = with(heard)
        if let cut { all = Data(all.dropFirst(cut)) }
        cut = nil; looked = 0
    }

    func with(_ heard: String) -> String { text.isEmpty ? heard : heard.isEmpty ? text : text + " " + heard }

    private static func quiet(_ all: Data, _ from: Int, _ count: Int) -> Bool {
        let sum = all[(all.startIndex + from)..<(all.startIndex + from + count)].withUnsafeBytes { p in
            (0..<count / 2).reduce(0) { $0 + abs(Int(p.loadUnaligned(fromByteOffset: $1 * 2, as: Int16.self))) }
        }
        return sum / (count / 2) < 200
    }
}
