import SwiftUI

// What the chat's scroll needs beside its own modifiers in ChatView.

final class ScrollGeo {
    var offset: CGFloat = 0
    var height: CGFloat = 0
}

extension View {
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
