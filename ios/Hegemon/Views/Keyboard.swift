import SwiftUI

#if targetEnvironment(macCatalyst)
import GameController

enum MacKeys {
    /// Shift or Option is held on the keyboard: Return makes a new line instead of sending. Read
    /// from the hardware, since the text view takes the Return press before the app sees it
    /// (UI tests' synthetic Shift doesn't show here).
    static var newlineHeld: Bool {
        guard let k = GCKeyboard.coalesced?.keyboardInput else { return false }
        let codes: [GCKeyCode] = [.leftShift, .rightShift, .leftAlt, .rightAlt]
        return codes.contains { k.button(forKeyCode: $0)?.isPressed == true }
    }
}
#endif

/// Tapping outside the text field puts the keyboard away.
@MainActor func hideKeyboard(_ file: String = #fileID, _ line: Int = #line) {
    #if DEBUG
    Log.probe("hideKeyboard from \(file):\(line)")
    #endif
    UIApplication.shared.sendAction(#selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
}

extension Animation {
    /// Fitted to the keyboard sliding up on an iPhone (recorded frame by frame).
    static let keyboardOpen = Animation.timingCurve(0.25, 1, 0.2, 1, duration: 0.5)
    /// The same curve reversed in time.
    static let keyboardClose = Animation.timingCurve(0.8, 0, 0.75, 0, duration: 0.5)
}
