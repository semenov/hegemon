import AppIntents
import Observation

// "Dictate" for the Action button, the Control Center, the lock screen, Siri and Shortcuts (docs/dictation.md, From outside the app).
// In the app and in the widget's extension: the system runs it in the app, which it opens for that.

struct DictateIntent: AppIntent {
    static let title: LocalizedStringResource = "Dictate"
    static let description = IntentDescription("Opens Lunokod with the microphone on.")
    static let openAppWhenRun = true

    @MainActor func perform() async throws -> some IntentResult {
        DictateAsk.shared.times += 1
        return .result()
    }
}

/// How often it was asked for since the start; RootView opens the page.
@MainActor @Observable final class DictateAsk {
    static let shared = DictateAsk()
    var times = 0
}
