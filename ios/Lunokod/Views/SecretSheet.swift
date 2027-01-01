import SwiftUI

/// A token or a password to go with a message: pasted, it's attached at once; typed, with Add. It
/// goes to the Mac beside the text, and the agent never gets the value (backend/secrets.go).
struct SecretSheet: View {
    /// The chat over all projects: what's given there is for all of them anyway.
    var everywhere = false
    /// One the agent asked for, on its card (SecretCards.swift): only to type it here.
    var name: String?
    let add: (String, _ shared: Bool) -> Void
    @Environment(AppStore.self) private var store
    @State private var shared = false
    @State private var value = ""
    @State private var height: CGFloat = 280

    private var trimmed: String { value.trimmingCharacters(in: .whitespacesAndNewlines) }

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            Text(name ?? tr("Secret", "Секрет")).font(.ui(20, .semibold)).foregroundStyle(Theme.text)
            Text(name != nil ? tr("The agent can use it but doesn't see it.", "Агент может им пользоваться, но не видит его.") : tr("The agent can use it but doesn't see it. Say in your message what it is, like \u{201C}the token from Telegram\u{201D}.",
                    "Агент может им пользоваться, но не видит его. Напишите в сообщении, что это, например «токен из Телеграма»."))
                .font(.ui(14.5)).foregroundStyle(Theme.muted)
                .fixedSize(horizontal: false, vertical: true)
            if store.keepsSecrets, !everywhere, name == nil { SharedSwitch(on: $shared) }
            SecretField(value: $value, focus: true, pasted: done, done: done)
            Button(action: done) {
                Text(name != nil ? tr("Done", "Готово") : tr("Add", "Добавить"))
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
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        .panelLook([.height(height)])
    }

    private func done() {
        guard !trimmed.isEmpty else { return }
        Haptics.tap()
        let given = trimmed
        value = "" // see NewSecretSheet.add: or iOS offers to keep it in Passwords
        Task {
            try? await Task.sleep(for: .milliseconds(60))
            add(given, shared)
        }
    }
}

/// Whether a secret is for every project: agents everywhere can use it then.
struct SharedSwitch: View {
    @Binding var on: Bool

    var body: some View {
        Toggle(isOn: $on) {
            VStack(alignment: .leading, spacing: 3) {
                Text(tr("For all projects", "Для всех проектов")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Text(on ? tr("Agents in every project can use it.", "Им смогут пользоваться агенты во всех проектах.") : tr("Now only here.", "Сейчас только здесь."))
                    .font(.ui(13)).foregroundStyle(Theme.muted)
            }
            .fixedSize(horizontal: false, vertical: true)
        }
        .tint(Theme.accent.opacity(0.7))
        .padding(.horizontal, 16).padding(.vertical, 10)
        .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
        .accessibilityIdentifier("secret.shared")
    }
}

/// Where a token is pasted or typed, as dots.
struct SecretField: View {
    @Binding var value: String
    let focus: Bool
    let pasted: () -> Void
    let done: () -> Void
    @FocusState private var focused: Bool

    init(value: Binding<String>, focus: Bool = false, pasted: (() -> Void)? = nil, done: @escaping () -> Void) {
        (_value, self.focus, self.pasted, self.done) = (value, focus, pasted ?? done, done)
    }

    var body: some View {
        HStack(spacing: 10) {
            SecureField(tr("Token, key or password", "Токен, ключ или пароль"), text: $value)
                .font(.ui(16))
                .foregroundStyle(Theme.text)
                .tint(Theme.accent)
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
                    pasted()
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
        .onAppear { if focus { focused = true } }
    }
}
