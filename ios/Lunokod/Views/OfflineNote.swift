import SwiftUI

/// Why there's no connection and what to do, under the list's badge and in the settings. A device taken off the computer's list gets
/// a button to connect it again; everything else passes by itself.
struct OfflineNote: View {
    let trouble: Trouble
    let name: String
    /// It's this very Mac's server: how it is, and Restart, right here (docs/control.md).
    var here = false
    let again: () -> Void

    var body: some View {
        VStack(spacing: 0) {
            words
            #if targetEnvironment(macCatalyst)
            if here, trouble != .removed {
                Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 16)
                ServerRow().task { await ServerHere.shared.watch() }
            }
            #endif
        }
    }

    private var words: some View {
        VStack(alignment: .leading, spacing: 5) {
            VStack(alignment: .leading, spacing: 5) {
                Text(trouble.title(name)).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                if !(here && [.computer, .silent].contains(trouble)) { // "check that it's on" isn't for the Mac one sits at: its row below says what's wrong
                    Text(LocalizedStringKey(trouble.advice)).font(.ui(14)).foregroundStyle(Theme.muted).lineSpacing(2)
                }
            }
            .multilineTextAlignment(.leading)
            .fixedSize(horizontal: false, vertical: true)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("offline.note")
            if trouble == .removed {
                Button { Haptics.tap(); again() } label: {
                    Text(tr("Connect again", "Подключить заново")).frame(maxWidth: .infinity)
                }
                .buttonStyle(AmberButton())
                .padding(.top, 8)
                .accessibilityIdentifier("offline.again")
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 16).padding(.vertical, 13)
    }
}

/// In a chat, or a list of tasks, that isn't here yet: it's coming, or why it can't.
struct ChatComes: View {
    let store: AppStore
    @State private var again = false

    var body: some View {
        Group {
            if case .offline(let trouble) = store.connection {
                OfflineNote(trouble: trouble, name: store.mac?.name ?? "", here: store.isThisMac) { again = true }
                    .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
            } else {
                ProgressView().tint(Theme.muted).frame(maxWidth: .infinity)
            }
        }
        .padding(.top, 60).padding(.bottom, 8)
        .connectAgain($again, store)
    }
}

extension View {
    /// The panel to connect a removed device again, by a new code.
    func connectAgain(_ open: Binding<Bool>, _ store: AppStore) -> some View {
        panel(isPresented: open, height: 700) {
            PairView(again: store.mac)
                .panelLook(ground: Theme.ground)
                .environment(store)
        }
        // Connected in another way meanwhile: the code's link opened from the camera.
        .onChange(of: store.connection) { if store.connection == .online { open.wrappedValue = false } }
    }
}
