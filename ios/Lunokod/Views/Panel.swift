import SwiftUI

// A panel: something small over the screen (the settings, the model, a session's). On the phone and the iPad it's the system's sheet. On the
// Mac that was a window of one size for everything, 580 wide, at the list's edge, half of it empty or cut; there it's a card in
// the middle of the app's window, as wide as it's asked and as high as what's in it, closed by its cross, Escape or a click beside it.
// Every new panel is `.panel`, never `.sheet`, with `panelLook` on what's in it (docs/mac-ipad.md, Pages and panels).

extension View {
    /// `width`, `height`: the Mac's. No height: as high as the content, as far as the window lets it. `closes`: with a cross and Escape; false
    /// for one with its own Cancel or Done. Escape closes one without any
    /// button for it too: the hidden one the model's had for that left Escape dead on the page under it, once the panel had closed.
    @ViewBuilder func panel<C: View>(isPresented: Binding<Bool>, width: CGFloat = 640, height: CGFloat? = nil, closes: Bool = true,
                                     onDismiss: (() -> Void)? = nil, @ViewBuilder content: @escaping () -> C) -> some View {
        #if targetEnvironment(macCatalyst)
        fullScreenCover(isPresented: isPresented, onDismiss: onDismiss) { MacPanel(width: width, height: height, closes: closes, content: content) }
            .transaction(value: isPresented.wrappedValue) { $0.disablesAnimations = true } // it came up from below, the dimming with it
        #else
        sheet(isPresented: isPresented, onDismiss: onDismiss, content: content)
        #endif
    }

    @ViewBuilder func panel<T: Identifiable, C: View>(item: Binding<T?>, width: CGFloat = 640, height: CGFloat? = nil, closes: Bool = true,
                                                      @ViewBuilder content: @escaping (T) -> C) -> some View {
        #if targetEnvironment(macCatalyst)
        fullScreenCover(item: item) { x in MacPanel(width: width, height: height, closes: closes) { content(x) } }
            .transaction(value: item.wrappedValue?.id) { $0.disablesAnimations = true }
        #else
        sheet(item: item, content: content)
        #endif
    }

    /// The panel's own look. `corners`, `grabber`: the sheet's.
    @ViewBuilder func panelLook(_ detents: Set<PresentationDetent> = [.large], ground: Color = Theme.surface, corners: CGFloat? = 28,
                                grabber: Visibility = .visible) -> some View {
        #if targetEnvironment(macCatalyst)
        background(ground)
        #else
        presentationDetents(detents)
            .presentationDragIndicator(grabber)
            .presentationBackground(ground)
            .presentationCornerRadius(corners)
        #endif
    }

    /// A panel's first line, where the Mac's cross is at its end.
    @ViewBuilder func besideCross() -> some View {
        #if targetEnvironment(macCatalyst)
        padding(.trailing, 40)
        #else
        self
        #endif
    }
}

#if targetEnvironment(macCatalyst)
struct MacPanel<Content: View>: View {
    var width: CGFloat = 640
    var height: CGFloat?
    var closes = true
    @ViewBuilder let content: () -> Content
    @Environment(\.dismiss) private var dismiss
    @State private var shown = false

    var body: some View {
        ZStack {
            Color.black.opacity(0.5).ignoresSafeArea()
                .onTapGesture { dismiss() }
                .accessibilityHidden(true)
            card
                .padding(.horizontal, 30).padding(.vertical, 24)
                .scaleEffect(shown ? 1 : 0.98)
        }
        .opacity(shown ? 1 : 0)
        .background(Dissolves())
        .presentationBackground(.clear)
        .onAppear { withAnimation(.easeOut(duration: 0.16)) { shown = true } }
        .onDisappear { BoxFocus.panelGone() }
    }

    private var card: some View {
        let shape = RoundedRectangle(cornerRadius: 22, style: .continuous)
        return Hug(height: height) { content() }
            .frame(maxWidth: width)
            .overlay(alignment: .topTrailing) { if closes { cross } }
            .background(Theme.surface)
            .clipShape(shape)
            .overlay(shape.strokeBorder(Color.white.opacity(0.12)))
            .shadow(color: .black.opacity(0.5), radius: 40, y: 14)
            .contentShape(shape)
    }

    private var cross: some View {
        Button { dismiss() } label: {
            Image(systemName: "xmark")
                .font(.ui(13, .bold)).foregroundStyle(Theme.muted)
                .frame(width: 32, height: 32)
                .background(Theme.raised, in: Circle())
                .overlay(Circle().strokeBorder(Theme.line)) // over what's scrolled up under it
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .keyboardShortcut(.cancelAction)
        .accessibilityLabel(tr("Close", "Закрыть"))
        .accessibilityIdentifier("sheet.close")
        .padding(16)
    }
}

/// As high as what's in it wants to be (a scroll view: all of its content), but no higher than there's room.
private struct Hug: Layout {
    let height: CGFloat?

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let v = subviews.first else { return .zero }
        let own = v.sizeThatFits(.init(width: proposal.width, height: nil))
        return CGSize(width: proposal.width ?? own.width, height: min(height ?? own.height, proposal.height ?? .infinity))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        subviews.first?.place(at: bounds.origin, proposal: .init(bounds.size))
    }
}

/// Goes away where it is, not down past the window's edge.
private struct Dissolves: UIViewControllerRepresentable {
    func makeUIViewController(context: Context) -> Finder { Finder() }
    func updateUIViewController(_ c: Finder, context: Context) {}

    final class Finder: UIViewController {
        override func viewWillAppear(_ animated: Bool) {
            super.viewWillAppear(animated)
            var top: UIViewController = self
            while let p = top.parent { top = p }
            top.modalTransitionStyle = .crossDissolve
        }
    }
}
#endif
