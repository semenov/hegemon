import SwiftUI

// What the chat's scroll needs beside its own modifiers in ChatView.

final class ScrollGeo {
    var offset: CGFloat = 0
    var height: CGFloat = 0
}

extension View {
    /// Tells when a row's height changes: where the row begins, how high it was and is.
    func onHeightChange(in space: String, _ action: @escaping (_ y: CGFloat, _ was: CGFloat, _ now: CGFloat) -> Void) -> some View {
        onGeometryChange(for: CGRect.self) { $0.frame(in: .named(space)) } action: { old, new in
            if new.height != old.height, old.height > 0 { action(new.minY, old.height, new.height) }
        }
    }

    /// The end of the conversation stays above the composer as it grows. The scroll holds its bottom by
    /// itself once there's something to scroll; a conversation that fitted the screen it leaves
    /// under the box.
    func staysAbove(_ follow: Bool, _ position: Binding<ScrollPosition>) -> some View {
        onScrollGeometryChange(for: CGPoint.self) { g in
            // The box's height, and how much of the end is under it (`visibleRect` reaches under it too).
            CGPoint(x: g.contentInsets.bottom, y: g.contentSize.height - g.visibleRect.maxY + g.contentInsets.bottom)
        } action: { old, new in
            guard follow, new.x > old.x, new.y > 2 else { return }
            // At once: the box is what's moving, frame by frame; from here the scroll holds on by itself.
            var t = Transaction()
            t.disablesAnimations = true
            withTransaction(t) { position.wrappedValue.scrollTo(edge: .bottom) }
        }
    }
}

/// Turns off the status bar tap that scrolls the chat to its first message (the user: never
/// wanted, and touched by accident). SwiftUI has no modifier for it: this finds the UIScrollView
/// it sits in.
struct NoScrollToTop: UIViewRepresentable {
    func makeUIView(context: Context) -> Probe { Probe() }
    func updateUIView(_ view: Probe, context: Context) {}

    final class Probe: UIView {
        override func didMoveToWindow() {
            super.didMoveToWindow()
            var v = superview
            while let s = v, !(s is UIScrollView) { v = s.superview }
            (v as? UIScrollView)?.scrollsToTop = false
        }
    }
}

/// A row of the conversation, exactly as wide as the column whatever is in it. A card's parts are rounded up to whole pixels, so
/// some cards came out a third of a point wider than the column. The stack then took their width and offered it to all its rows, a
/// card went over that one too, and with three widths going round SwiftUI's size cache missed each time: every text of the
/// chat was measured again on every change, 0.2 to 1 s a frame. It came and went with a card's label ("22m", "23m"; the user, Dec 25).
struct ColumnRow: Layout {
    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let v = subviews.first else { return .zero }
        let s = v.sizeThatFits(proposal)
        guard let w = proposal.width, w.isFinite, w > 0 else { return s }
        return CGSize(width: w, height: s.height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        subviews.first?.place(at: bounds.origin, proposal: ProposedViewSize(width: bounds.width, height: proposal.height))
    }
}
