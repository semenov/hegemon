import Foundation

/// Whether this device manages speech recognition: what was measured here, never guessed by the model's name (docs/dictation.md, The measure).
/// Only what speaks of the memory itself counts against it, and a dictation that got to its end takes that back.
struct SpeechFit {
    enum Trouble: String { case slow, memory }
    private(set) var trouble: Trouble?

    /// A step of the model is 640 ms of sound. One that takes longer than this leaves too little for the rest of the phone, and warm it gets slower.
    static let slow = 400.0
    /// What the app may still take, MB, by iOS's word, before the model: it takes some 200 MB, and its weights go through memory too.
    static let room = 350
    /// The same with the model in memory: under this, iOS may end the app any moment.
    static let tight = 150

    private let d: UserDefaults, troubleKey: String
    private static let tryingKey = "speechTrying", pressedKey = "speechPressed", endsKey = "speechEnds"
    /// Dictations in a row that iOS ended for want of memory.
    private var ends: Int { d.integer(forKey: Self.endsKey) }

    init(_ d: UserDefaults, version: String) {
        self.d = d
        troubleKey = "speechTrouble." + version
        trouble = d.string(forKey: troubleKey).flatMap(Trouble.init)
        // Until Dec 31 any end of the app during a dictation counted, a new version being installed too, and for good.
        if d.object(forKey: "speechStrain") != nil {
            d.removeObject(forKey: "speechStrain")
            d.removeObject(forKey: Self.tryingKey)
            if trouble == .memory { found(nil) }
        }
    }

    /// At the app's start. True: the last one ended in the middle of a dictation. That alone says nothing: a new version, a crash. With memory short just then, it does;
    /// once may still be another app's doing.
    mutating func started() -> (cut: Bool, pressed: Bool) {
        guard d.bool(forKey: Self.tryingKey) else { return (false, false) }
        let pressed = d.bool(forKey: Self.pressedKey)
        trying(false)
        if pressed {
            d.set(ends + 1, forKey: Self.endsKey)
            if ends >= 2 { found(.memory) }
        }
        return (true, pressed)
    }

    /// The model is at work here, or no more.
    func trying(_ on: Bool) {
        d.set(on, forKey: Self.tryingKey)
        d.set(false, forKey: Self.pressedKey)
    }

    /// During a dictation: so much is left, or iOS has warned. By itself no trouble, the dictation may well get to its end.
    func pressed(left: Int, warned: Bool = false) {
        guard warned || left < Self.tight, d.bool(forKey: Self.tryingKey), !d.bool(forKey: Self.pressedKey) else { return }
        d.set(true, forKey: Self.pressedKey)
    }

    /// Before the download: 483 MB for nothing would be a poor way to find out. Measured anew each time, it may have been a bad moment.
    /// With the model `here` it can only be taken back: some of the memory may be the model's.
    mutating func look(left: Int, here: Bool) {
        if left < Self.room { if !here, trouble == nil { found(.memory) } } else if trouble == .memory, ends < 2 { found(nil) }
    }

    /// So long a step took, on the graphics chip. Every dictation says it: a phone may get slower with a new iOS, or faster.
    mutating func measured(_ ms: Double) {
        if ms > Self.slow { found(.slow) } else if trouble == .slow { found(nil) }
    }

    /// A dictation has got to its end here, so there's memory enough.
    mutating func finished(_ ms: Double) {
        d.removeObject(forKey: Self.endsKey)
        if trouble == .memory { found(nil) }
        measured(ms)
    }

    private mutating func found(_ t: Trouble?) {
        guard t != trouble else { return }
        trouble = t
        d.set(t?.rawValue, forKey: troubleKey)
    }
}
