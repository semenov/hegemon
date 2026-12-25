import SwiftUI

// Glass, the bars' and sheets' small differences between the phone, the iPad and the Mac.

extension View {
    /// On the Mac and the iPad a chat is a centered column of reading width, not the whole
    /// window; the phone is narrower than that anyway.
    func readable(_ width: CGFloat = 820) -> some View {
        frame(maxWidth: width).frame(maxWidth: .infinity)
    }
}

extension View {
    /// Liquid glass in a capsule where the system has it (iOS 26), else a raised one.
    @ViewBuilder func titleGlass() -> some View {
        if #available(iOS 26, *) {
            glassEffect(.regular, in: .capsule)
        } else {
            background(Theme.raised.opacity(0.9), in: Capsule())
        }
    }
}

extension View {
    /// The iPad's status bar is short (24 pt, the phone's 62), and the bar's 44-pt items sat
    /// right under the battery (the user saw the ring crowd it): a little lower there.
    func padBarDrop() -> some View {
        offset(y: UIDevice.current.userInterfaceIdiom == .pad ? 6 : 0)
    }

    @ViewBuilder func circleGlass() -> some View {
        if #available(iOS 26, *) {
            glassEffect(.regular.interactive(), in: .circle)
        } else {
            background(Theme.raised.opacity(0.9), in: Circle())
        }
    }
}

extension ToolbarContent {
    /// Without the bar's shared glass behind it (iOS 26), for an item that draws its own.
    @ToolbarContentBuilder func ownGlass() -> some ToolbarContent {
        if #available(iOS 26, *) {
            sharedBackgroundVisibility(.hidden)
        } else {
            self
        }
    }
}

#if targetEnvironment(macCatalyst)
extension View {
    func macHeader<H: View>(@ViewBuilder _ header: () -> H) -> some View {
        VStack(spacing: 0) {
            header()
            self
        }
    }
}
#endif

extension View {
    /// Mac sheets don't close with a swipe: a close button at the top right, and Escape.
    @ViewBuilder func macCloseButton(over ground: Color = Theme.surface) -> some View {
        #if targetEnvironment(macCatalyst)
        modifier(MacClose(ground: ground))
        #else
        self
        #endif
    }
}

#if targetEnvironment(macCatalyst)
private struct MacClose: ViewModifier {
    let ground: Color // the sheet's own: what's scrolled up went on beside the button, cut by it
    @Environment(\.dismiss) private var dismiss

    func body(content: Content) -> some View {
        content.safeAreaInset(edge: .top, spacing: 0) {
            HStack {
                Spacer()
                Button { dismiss() } label: {
                    Image(systemName: "xmark")
                        .font(.ui(13, .bold))
                        .foregroundStyle(Theme.muted)
                        .frame(width: 30, height: 30)
                        .background(Theme.raised, in: Circle())
                }
                .buttonStyle(.plain)
                .keyboardShortcut(.cancelAction)
                .accessibilityIdentifier("sheet.close")
            }
            .padding(.top, 12)
            .padding(.trailing, 14)
            .padding(.bottom, 6)
            .background(ground)
        }
    }
}
#endif
