import SwiftUI

/// A token or a password to go with a message: pasted, it's attached at once; typed, with Add. It
/// goes to the Mac beside the text, and the agent never gets the value (backend/secrets.go).
struct SecretSheet: View {
    let add: (String) -> Void
    @State private var value = ""
    @State private var height: CGFloat = 280
    @FocusState private var focused: Bool

    private var trimmed: String { value.trimmingCharacters(in: .whitespacesAndNewlines) }

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            Text(tr("Secret", "Секрет")).font(.ui(20, .semibold)).foregroundStyle(Theme.text)
            Text(tr("The agent can use it but doesn't see it. Say in your message what it is, like \u{201C}the token from Telegram\u{201D}.",
                    "Агент может им пользоваться, но не видит его. Напишите в сообщении, что это, например «токен из Телеграма»."))
                .font(.ui(14.5)).foregroundStyle(Theme.muted)
                .fixedSize(horizontal: false, vertical: true)
            HStack(spacing: 10) {
                SecureField(tr("Token, key or password", "Токен, ключ или пароль"), text: $value)
                    .font(.ui(16))
                    .foregroundStyle(Theme.text)
                    .tint(Theme.accent)
                    .textContentType(.oneTimeCode) // not a login: no offer to save or fill one
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .focused($focused)
                    .submitLabel(.done)
                    .onSubmit(done)
                    .accessibilityIdentifier("secret.field")
                // The system's button: no question about reading the clipboard. Its color must be
                // solid: with too little contrast iOS dims it and it does nothing.
                PasteButton(payloadType: String.self) { s in
                    Task { @MainActor in
                        value = s.first ?? ""
                        done()
                    }
                }
                .labelStyle(.titleAndIcon)
                .buttonBorderShape(.capsule)
                .tint(Theme.violet)
                .accessibilityIdentifier("secret.paste")
            }
            .padding(.leading, 16)
            .padding(.trailing, 8)
            .frame(height: 54)
            .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
            Button(action: done) {
                Text(tr("Add", "Добавить"))
                    .font(.ui(16, .semibold))
                    .foregroundStyle(trimmed.isEmpty ? Theme.faint : Theme.ground)
                    .frame(maxWidth: .infinity)
                    .frame(height: 50)
                    .background(trimmed.isEmpty ? AnyShapeStyle(Theme.raised) : AnyShapeStyle(Theme.aurora), in: .rect(cornerRadius: 15, style: .continuous))
            }
            .buttonStyle(.plain)
            .disabled(trimmed.isEmpty)
            .accessibilityIdentifier("secret.add")
        }
        .padding(.horizontal, 22)
        .padding(.top, 26)
        .padding(.bottom, 12)
        .macCloseButton()
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        .presentationDetents([.height(height)])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .onAppear { focused = true }
    }

    private func done() {
        guard !trimmed.isEmpty else { return }
        Haptics.tap()
        add(trimmed)
    }
}
