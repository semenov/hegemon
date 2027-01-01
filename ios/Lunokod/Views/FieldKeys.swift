import SwiftUI

/// The numbers of tasks that exist are violet right in the composer's field (the user asked, Dec 24):
/// only the color, no diamond, and the text itself stays as typed. A mistyped number stays plain.
extension View {
    /// On a vertical TextField holding this text.
    func taskKeysColored(_ text: String) -> some View { modifier(FieldKeys(text: text)) }
}

private struct FieldKeys: ViewModifier {
    let text: String
    @Environment(AppStore.self) private var store

    private struct Wants: Equatable { let keys: Set<String>, online: Bool }

    func body(content: Content) -> some View {
        let keys = TaskKey.keys(in: text)
        content
            .background { KeyPainter(keys: keys.filter(store.knowsTask), store: store).accessibilityHidden(true) }
            // Those the app hasn't seen are asked of the Mac; again once it's back.
            .task(id: Wants(keys: keys, online: store.connection == .online)) { await store.lookUpTasks(keys) }
    }
}

/// Sits behind the field, finds its text view and has it draw the keys in color. The color is the layout's
/// (rendering attributes), not the text's: SwiftUI and the system set the text's own anew while typing, what's
/// typed after a key would take its color, and undo would have it too.
private struct KeyPainter: UIViewRepresentable {
    /// Those in the text to be colored: a change of them repaints it.
    let keys: Set<String>
    let store: AppStore

    func makeUIView(context: Context) -> Marker {
        let v = Marker()
        v.isUserInteractionEnabled = false
        return v
    }

    func updateUIView(_ v: Marker, context: Context) {
        v.store = store
        v.keys = keys
    }

    final class Marker: UIView {
        var keys: Set<String> = [] { didSet { if keys != oldValue { paint() } } }
        weak var store: AppStore?
        private weak var field: UITextView?

        override func didMoveToWindow() {
            super.didMoveToWindow()
            if window != nil { DispatchQueue.main.async { [weak self] in self?.paint() } } // the field may come after
        }

        override func layoutSubviews() {
            super.layoutSubviews()
            if field?.window == nil { paint() }
        }

        private func paint() {
            guard window != nil else { return }
            if field?.window == nil { field = find(); attach() }
            guard let field, let layout = field.textLayoutManager else { return }
            layout.invalidateRenderingAttributes(for: layout.documentRange)
            // Invalidated, they're gone, and what's laid out already isn't asked about again: put here.
            layout.enumerateTextLayoutFragments(from: nil, options: []) { [weak self] in self?.color($0, layout); return true }
            // Each paragraph is drawn by a view of its own inside, which the text view's setNeedsDisplay doesn't reach.
            func redraw(_ v: UIView) {
                v.setNeedsDisplay()
                v.subviews.forEach(redraw)
            }
            redraw(field)
        }

        /// The editable text view over this one: the nearest up the tree.
        private func find() -> UITextView? {
            let here = convert(CGPoint(x: bounds.midX, y: bounds.midY), to: nil)
            func look(_ v: UIView) -> UITextView? {
                if let t = v as? UITextView { return t.isEditable && t.convert(t.bounds, to: nil).insetBy(dx: -2, dy: -2).contains(here) ? t : nil }
                for s in v.subviews { if let t = look(s) { return t } }
                return nil
            }
            var up = superview
            while let v = up {
                if let t = look(v) { return t }
                up = v.superview
            }
            return nil
        }

        /// Asked for each paragraph whenever it's laid out, so typing needs no repainting. It asks the store itself:
        /// `keys` come after the letter is drawn, and a number got its color only with the next one.
        private func attach() {
            #if DEBUG
            Log.probe("field keys: \(field.map { "\(type(of: $0)) tk2 \($0.textLayoutManager != nil) validator \($0.textLayoutManager?.renderingAttributesValidator != nil)" } ?? "no field")")
            #endif
            field?.textLayoutManager?.renderingAttributesValidator = { [weak self] layout, fragment in self?.color(fragment, layout) }
        }

        private func color(_ fragment: NSTextLayoutFragment, _ layout: NSTextLayoutManager) {
            guard let store, let text = (fragment.textElement as? NSTextParagraph)?.attributedString.string,
                  let content = layout.textContentManager else { return }
            let start = fragment.rangeInElement.location
            for r in TaskKey.ranges(in: text) where store.knowsTask((text as NSString).substring(with: r).lowercased()) {
                guard let from = content.location(start, offsetBy: r.location), let to = content.location(from, offsetBy: r.length),
                      let range = NSTextRange(location: from, end: to) else { continue }
                layout.addRenderingAttribute(.foregroundColor, value: UIColor(TaskKey.color), for: range)
            }
        }
    }
}
