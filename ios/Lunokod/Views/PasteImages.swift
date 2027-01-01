import UIKit

/// Pictures pasted into the composer (the user asked, Dec 18): SwiftUI's TextField is a
/// UITextView that pastes text only, and offers no Paste at all when the clipboard holds just a
/// picture. Its paste and canPerformAction are swapped once, for every editable UITextView:
/// with pictures on the clipboard, Paste is offered, and taking it posts them (`note`, the text
/// view as the object) instead of inserting text; the focused `Composer` adds them. Cmd-V on the
/// Mac goes the same way.
enum PasteImages {
    static let note = Notification.Name("lunokod.pasteImages")

    static func install() {
        swap(UITextView.self, #selector(UIResponder.paste(_:)), #selector(UITextView.lunokodPaste(_:)))
        swap(UITextView.self, #selector(UIResponder.canPerformAction(_:withSender:)),
             #selector(UITextView.lunokodCanPerform(_:withSender:)))
    }

    /// Swaps two methods on `cls` only: an inherited original is first copied onto it, so
    /// UIResponder itself stays as it was.
    static func swap(_ cls: AnyClass, _ original: Selector, _ replacement: Selector) {
        guard let o = class_getInstanceMethod(cls, original),
              let r = class_getInstanceMethod(cls, replacement) else { return }
        if class_addMethod(cls, original, method_getImplementation(r), method_getTypeEncoding(r)) {
            class_replaceMethod(cls, replacement, method_getImplementation(o), method_getTypeEncoding(o))
        } else {
            method_exchangeImplementations(o, r)
        }
    }

    /// Files copied in the Finder. They come before pictures: a file has its icon on the clipboard beside it, and that was attached instead.
    static var files: [URL] {
        #if targetEnvironment(macCatalyst)
        guard UIPasteboard.general.hasURLs else { return [] }
        return (UIPasteboard.general.urls ?? []).filter(\.isFileURL)
        #else
        return []
        #endif
    }

    /// The clipboard's pictures, if it has any (reading them is the paste the user asked for,
    /// so iOS doesn't ask).
    static var clipboard: [UIImage] {
        let pb = UIPasteboard.general
        guard pb.hasImages else { return [] }
        return pb.images ?? []
    }
}

extension UITextView {
    @objc func lunokodPaste(_ sender: Any?) {
        let files = isEditable ? PasteImages.files : []
        if !files.isEmpty {
            NotificationCenter.default.post(name: PasteImages.note, object: self, userInfo: ["files": files])
            return
        }
        if isEditable, UIPasteboard.general.hasImages {
            let images = PasteImages.clipboard
            if !images.isEmpty {
                NotificationCenter.default.post(name: PasteImages.note, object: self, userInfo: ["images": images])
                return
            }
        }
        lunokodPaste(sender) // the original
    }

    @objc func lunokodCanPerform(_ action: Selector, withSender sender: Any?) -> Bool {
        if action == #selector(UIResponder.paste(_:)), isEditable, UIPasteboard.general.hasImages || !PasteImages.files.isEmpty { return true }
        return lunokodCanPerform(action, withSender: sender) // the original
    }
}
