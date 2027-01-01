import UIKit

/// The cursor of the text view being typed in: SwiftUI's own (`TextSelection`) keeps indices
/// into a text that may have changed since, and crashes on them.
@MainActor
enum FieldCursor {
    fileprivate static weak var found: UIResponder?

    /// What has the focus.
    static var first: UIResponder? {
        found = nil
        UIApplication.shared.sendAction(#selector(UIResponder.lunokodFindFirst(_:)), to: nil, from: nil, for: nil)
        return found
    }

    /// The selection, if the view being typed in holds this very text.
    static func range(in text: String) -> NSRange? {
        guard let v = first as? UITextView, v.isEditable, v.text == text else { return nil }
        return v.selectedRange
    }

    private static let checker = UITextChecker()
    private static let russian = UITextChecker.availableLanguages.first { $0.hasPrefix("ru") }

    /// Whether Russian has this word, written so.
    static func isWord(_ w: String) -> Bool {
        guard let russian else { return true }
        return checker.rangeOfMisspelledWord(in: w, range: NSRange(location: 0, length: w.utf16.count), startingAt: 0,
                                             wrap: false, language: russian).location == NSNotFound
    }
}

extension UIResponder {
    @objc fileprivate func lunokodFindFirst(_ sender: Any?) { FieldCursor.found = self }
}
