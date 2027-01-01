import UIKit

/// What's typed or pasted stays as it is: the system makes "--" a dash and straight quotes curly, and a command
/// in a message no longer runs. SwiftUI has no word for these two, so every field turns them off itself right before it
/// takes the keyboard, which is when the system asks. Autocorrection stays as it was.
enum PlainTyping {
    static func install() {
        let take = #selector(UIResponder.becomeFirstResponder)
        PasteImages.swap(UITextView.self, take, #selector(UITextView.lunokodTakeKeyboard))
        PasteImages.swap(UITextField.self, take, #selector(UITextField.lunokodTakeKeyboard))
    }
}

extension UITextView {
    @objc fileprivate func lunokodTakeKeyboard() -> Bool {
        if isEditable {
            smartDashesType = .no
            smartQuotesType = .no
        }
        return lunokodTakeKeyboard() // the original
    }
}

extension UITextField {
    @objc fileprivate func lunokodTakeKeyboard() -> Bool {
        smartDashesType = .no
        smartQuotesType = .no
        return lunokodTakeKeyboard() // the original
    }
}
