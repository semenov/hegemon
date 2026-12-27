import SwiftUI

// What the chat's scroll needs beside its own modifiers in ChatView.

final class ScrollGeo {
    private(set) var offset: CGFloat = 0
    private(set) var height: CGFloat = 0
    /// The height of the part of it one sees: under the bar, over the field and what stands on it.
    var view: CGFloat = 0
    /// How tall the question's card was the last time.
    var card: CGFloat = 0
    /// What's below the screen's end.
    var below: CGFloat { height - offset - view }
    /// By how much what's above the screen grew since `offset` was read.
    private var added: CGFloat = 0

    func at(_ offset: CGFloat, of height: CGFloat) { (self.offset, self.height, added) = (offset, height, 0) }

    /// A row that ended at `end` changed its height: where to scroll for what's on screen to stay, if the row is above it.
    func grew(_ end: CGFloat, by d: CGFloat) -> CGFloat? {
        guard end <= offset else { return nil }
        added += d
        return offset + added
    }
}

extension View {
    /// Tells when a row's height changes: where the row ended, and by how much. Where it ended before, not where it is now:
    /// several pictures often come in one frame, and by then the rows above have already moved this one down, past the screen's top.
    func onHeightChange(in space: String, _ action: @escaping (_ end: CGFloat, _ by: CGFloat) -> Void) -> some View {
        onGeometryChange(for: CGRect.self) { $0.frame(in: .named(space)) } action: { old, new in
            if new.height != old.height, old.height > 0 { action(old.maxY, new.height - old.height) }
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

/// What the chat's scroll does for its place to be kept (ChatHold.swift).
struct KeepsPlace: ViewModifier {
    let chat: ChatModel
    let follow: Bool
    let settle: () async -> Void
    /// The end is on the screen.
    let atEnd: () -> Void

    func body(content: Content) -> some View {
        content
            // Not nil: that is the chat's own anchor again, and it went along with what came.
            .defaultScrollAnchor(follow && chat.hold == nil ? .bottom : .top, for: .sizeChanges)
            .task(id: chat.hold?.n) { await settle() }
            .onScrollGeometryChange(for: Bool.self) { g in
                g.visibleRect.maxY - g.contentInsets.bottom >= g.contentSize.height - 4
            } action: { _, end in
                guard end else { return }
                atEnd()
                if chat.hold == nil { chat.sight.keep(false) }
            }
            .onScrollGeometryChange(for: CGFloat.self) { $0.containerSize.height } action: { _, h in chat.place.view = h } // without the insets
            .onDisappear { (chat.hold, chat.pad, chat.place.view) = (nil, ChatPad(), 0) }
    }
}

/// The arrow to the chat's end, with a mark once something has come there.
struct DownArrow: View {
    let mark: Bool

    var body: some View {
        Image(systemName: "arrow.down")
            .font(.ui(15, .semibold))
            .foregroundStyle(Theme.text)
            .frame(width: 38, height: 38)
            .background(.ultraThinMaterial, in: Circle())
            .overlay(Circle().strokeBorder(Theme.line))
            .overlay(alignment: .topTrailing) {
                if mark {
                    Circle().fill(Theme.accent).frame(width: 11, height: 11)
                        .overlay(Circle().strokeBorder(Theme.ground, lineWidth: 1.5)).transition(.scale)
                }
            }
    }
}
