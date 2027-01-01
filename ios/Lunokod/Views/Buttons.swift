import SwiftUI

struct AmberButton: ButtonStyle {
    @Environment(\.isEnabled) private var enabled
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(.ui(16, .semibold))
            .foregroundStyle(enabled ? Theme.ground : Theme.muted) // dark on a dimmed gradient couldn't be read
            .padding(.vertical, 12)
            .background(enabled ? AnyShapeStyle(Theme.aurora) : AnyShapeStyle(Theme.raised), in: .rect(cornerRadius: 12, style: .continuous))
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
            .animation(.snappy(duration: 0.15), value: configuration.isPressed)
    }
}

struct QuietButton: ButtonStyle {
    var ground = Theme.raised
    var ink = Theme.text
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(.ui(16, .semibold))
            .foregroundStyle(ink)
            .padding(.vertical, 12)
            .background(ground, in: .rect(cornerRadius: 12, style: .continuous))
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
            .animation(.snappy(duration: 0.15), value: configuration.isPressed)
    }
}

struct AmberCircle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .foregroundStyle(Theme.ground)
            .frame(width: 34, height: 34)
            .background(Theme.aurora, in: Circle())
            .scaleEffect(configuration.isPressed ? 0.9 : 1)
            .animation(.snappy(duration: 0.15), value: configuration.isPressed)
    }
}
