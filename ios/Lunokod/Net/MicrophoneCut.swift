import Foundation

/// The microphone was taken away in the middle of a dictation: when to open it again, and when to give up. Only the rule, without the sound
/// and by a clock from outside, so it can be tested (CutTests); `Microphone` goes by it on the iPhone and iPad (docs/dictation.md, Cut off).
struct MicrophoneCut {
    enum Step: Equatable { case wait, open, giveUp }

    /// A call that lasts longer: nobody expects to be recorded again after it.
    static let patience: TimeInterval = 120
    /// Nothing holds the microphone any more as far as is known, and still it doesn't open.
    static let effort: TimeInterval = 10

    private var held: Bool          // the system said who has it (a call, Siri, an alarm) and not yet that it's over
    private var until: TimeInterval
    private var next: TimeInterval? // when to try; none while it's held
    private var failed = false

    /// To be told to the user. A headset pulled out isn't: the microphone is back before one could read it.
    var shows: Bool { held || failed }

    init(held: Bool, at now: TimeInterval) {
        self.held = held
        until = now + (held ? Self.patience : Self.effort)
        next = held ? nil : now
    }

    /// Taken once more, before the sound was back.
    mutating func taken(at now: TimeInterval) { held = true; until = now + Self.patience; next = nil }

    /// Given back. The iPhone doesn't always say so.
    mutating func over(at now: TimeInterval) {
        if held { held = false; until = now + Self.effort }
        next = now
    }

    /// The app is in front again (Siri went away): one try, though nobody said it's over. Not one after another: each could cut off an alarm or somebody's sound.
    mutating func back(at now: TimeInterval) { next = now }

    /// It didn't open, or opened and gave no sound.
    mutating func didNotOpen(at now: TimeInterval) { failed = true; next = held ? nil : now + 1 }

    func step(at now: TimeInterval) -> Step {
        if now >= until { return .giveUp }
        guard let next, now >= next else { return .wait }
        return .open
    }
}
