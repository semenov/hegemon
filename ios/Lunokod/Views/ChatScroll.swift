import SwiftUI

// What the chat's scroll needs beside its own modifiers in ChatView.

final class ScrollGeo {
    private(set) var offset: CGFloat = 0
    private(set) var height: CGFloat = 0
    /// The height of the part of it one sees: under the bar, over the field and what stands on it.
    var view: CGFloat = 0
    /// What's below the screen's end.
    var below: CGFloat { height - offset - view }
    /// By how much what's above the screen grew since `offset` was read.
    private var added: CGFloat = 0

    func at(_ offset: CGFloat, of height: CGFloat) { (self.offset, self.height, added) = (offset, height, 0) }

    /// A row that ended at `end` changed its height: where to scroll for what's on screen to stay, if the row is above it.
    /// `atEnd`: the chat is at its end and held there: then it's the end that stays, whichever row on the screen changed.
    func grew(_ end: CGFloat, by d: CGFloat, atEnd: Bool = false) -> CGFloat? {
        guard end <= offset + (atEnd ? view : 0) else { return nil }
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
    /// `led`: by `ChatEnd`, which then does it, when the box shrinks too.
    func staysAbove(_ follow: Bool, _ position: Binding<ScrollPosition>, led: ChatEnd? = nil) -> some View {
        onScrollGeometryChange(for: CGPoint.self) { g in
            // The box's height, and how much of the end is under it (`visibleRect` reaches under it too).
            CGPoint(x: g.contentInsets.bottom, y: g.contentSize.height - g.visibleRect.maxY + g.contentInsets.bottom)
        } action: { old, new in
            if follow, let led { if new.x != old.x { led.lift(new.x - old.x) }; return }
            guard follow, new.x > old.x, new.y > 2 else { return }
            // At once: the box is what's moving, frame by frame; from here the scroll holds on by itself.
            var t = Transaction()
            t.disablesAnimations = true
            withTransaction(t) { position.wrappedValue.scrollTo(edge: .bottom) }
        }
    }
}

/// Takes the chat to its end as it grows: a spring that picks up from the current motion, so line after line reads as one glide.
/// It moves the scroll view itself, on the display's clock. SwiftUI's own (`withAnimation { position.scrollTo(edge: .bottom) }`) now and then
/// got stuck when it began while the chat was opening: it stayed "animating", and each line then came with a jump of its height (hgm-ktk8y3).
/// While this one leads, the anchor for changes of size has to be the top (`leads`), or SwiftUI puts the chat at its end at once.
@MainActor @Observable
final class ChatEnd {
    @ObservationIgnored fileprivate(set) weak var view: UIScrollView?
    private(set) var moving = false
    @ObservationIgnored private var ticker: FrameTicker?
    @ObservationIgnored private var x = 0.0
    @ObservationIgnored private var speed = 0.0
    private static let pull = 2 * Double.pi / 0.7

    private func end(_ v: UIScrollView) -> Double {
        max(-v.adjustedContentInset.top, v.contentSize.height + v.adjustedContentInset.bottom - v.bounds.height)
    }

    func go() {
        guard ticker == nil, let view else { return }
        (x, speed, moving) = (view.contentOffset.y, 0, true)
        #if DEBUG
        Frames.shared.start()
        #endif
        ticker = FrameTicker { [weak self] dt in self?.step(dt) ?? false }
    }

    /// The finger has it now, or something else takes the chat elsewhere.
    func stop() {
        guard ticker != nil else { return }
        ticker?.stop()
        done()
    }

    private func done() {
        ticker = nil
        moving = false
        #if DEBUG
        Frames.shared.stop("following")
        #endif
    }

    /// The field or the keyboard under the chat has grown by `d`: the chat goes along, at once.
    func lift(_ d: CGFloat) {
        guard let v = view, !v.isTracking else { return }
        x = min(v.contentOffset.y + d, end(v))
        v.contentOffset.y = x
        go()
    }

    private func step(_ dt: Double) -> Bool {
        guard let v = view, !v.isTracking, !v.isDecelerating else { done(); return false }
        if abs(v.contentOffset.y - x) > 1 { x = v.contentOffset.y } // moved by something else meanwhile
        let end = end(v), off = x - end
        // A critically damped spring, exact for any length of a frame. Never past the end: it may come nearer, when something goes away.
        let j = speed + Self.pull * off, e = exp(-Self.pull * dt)
        x = min(end, end + (off + j * dt) * e)
        speed = off >= 0 ? 0 : (speed - Self.pull * j * dt) * e
        if end - x < 0.3, abs(speed) < 3 { x = end }
        if v.contentOffset.y != x { v.contentOffset.y = x }
        if x == end { done(); return false }
        return true
    }
}

/// Turns off the status bar tap that scrolls the chat to its first message (the user: never
/// wanted, and touched by accident). SwiftUI has no modifier for it: this finds the UIScrollView
/// it sits in.
struct NoScrollToTop: UIViewRepresentable {
    /// Gets the scroll view too.
    var end: ChatEnd?
    /// Only gives it to `end`: the tap scrolls as everywhere.
    var taps = false
    func makeUIView(context: Context) -> Probe { let p = Probe(); (p.end, p.taps) = (end, taps); return p }
    func updateUIView(_ view: Probe, context: Context) {}

    final class Probe: UIView {
        weak var end: ChatEnd?
        var taps = false
        override func didMoveToWindow() {
            super.didMoveToWindow()
            var v = superview
            while let s = v, !(s is UIScrollView) { v = s.superview }
            guard let v = v as? UIScrollView else { return }
            if !taps { v.scrollsToTop = false }
            end?.view = v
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
    /// The chat is taken to its end by `ChatEnd`.
    let led: Bool
    let settle: () async -> Void
    /// The end is on the screen.
    let atEnd: () -> Void

    func body(content: Content) -> some View {
        content
            // Not nil: that is the chat's own anchor again, and it went along with what came.
            .defaultScrollAnchor(follow && chat.hold == nil && !led ? .bottom : .top, for: .sizeChanges)
            .task(id: chat.hold?.n) { await settle() }
            .onScrollGeometryChange(for: Bool.self) { g in
                g.visibleRect.maxY - g.contentInsets.bottom >= g.contentSize.height - 4
            } action: { _, end in
                guard end else { return }
                atEnd()
            }
            .onScrollGeometryChange(for: CGFloat.self) { $0.containerSize.height } action: { _, h in chat.place.view = h } // without the insets
            .onDisappear { (chat.hold, chat.pad, chat.place.view, chat.gone) = (nil, ChatPad(), 0, [:]) }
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
