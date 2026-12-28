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

/// Escape for one text field while it's typed in: UIKit's own command at the screen the field is in. The field takes the key before
/// onKeyPress, and a hidden button with `.cancelAction` took Escape from the panels and pages when it went away.
@MainActor enum EscapeKey {
    fileprivate static var action: (() -> Void)?
    private static weak var at: UIViewController?
    private static let command: UIKeyCommand = {
        let c = UIKeyCommand(input: UIKeyCommand.inputEscape, modifierFlags: [], action: #selector(UIViewController.hegemonEscape))
        c.wantsPriorityOverSystemBehavior = true
        return c
    }()

    static func take(_ field: UIView, _ action: @escaping () -> Void) {
        drop()
        var r: UIResponder? = field
        while let x = r, !(x is UIViewController) { r = x.next }
        guard let c = r as? UIViewController else { return }
        c.addKeyCommand(command)
        at = c
        self.action = action
    }

    static func drop() {
        at?.removeKeyCommand(command)
        at = nil
        action = nil
    }
}

extension UIViewController {
    @objc fileprivate func hegemonEscape() { EscapeKey.action?() }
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
