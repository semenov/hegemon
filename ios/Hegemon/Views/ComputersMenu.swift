import SwiftUI

/// The computers this device is tied to, when there are several: their button on the main screen is the name of the one that's open, and
/// under it, on a tap, are all of them (the user picked it from three, Dec 24, and asked for a plain button: no arrows on it and no mark for the other computers).
struct ComputersMenu: View {
    /// The button's frame on the screen.
    let under: CGRect
    let close: () -> Void
    let add: () -> Void
    @State private var open = false

    var body: some View {
        GeometryReader { g in
            let at = g.frame(in: .global).origin
            ZStack(alignment: .topLeading) {
                Button(action: shut) { Color.black.opacity(open ? 0.45 : 0).contentShape(Rectangle()) }
                    .buttonStyle(.plain)
                    .keyboardShortcut(.cancelAction)
                    .accessibilityLabel(tr("Close", "Закрыть"))
                    .accessibilityIdentifier("computers.close")
                panel
                    .frame(maxWidth: 420)
                    .scaleEffect(open ? 1 : 0.85, anchor: .topLeading)
                    .opacity(open ? 1 : 0)
                    .padding(.horizontal, 16)
                    .offset(y: under.maxY - at.y + 8)
            }
        }
        .ignoresSafeArea()
        .accessibilityAddTraits(.isModal)
        .onAppear {
            withAnimation(.snappy(duration: 0.25)) { open = true }
            Computers.shared.watch(true)
        }
        .onDisappear { Computers.shared.watch(false) }
    }

    private func shut() {
        withAnimation(.snappy(duration: 0.2)) { open = false } completion: { close() }
    }

    private var panel: some View {
        VStack(alignment: .leading, spacing: 0) {
            ForEach(Computers.shared.all) { mac in
                Row(store: Computers.shared.store(mac), here: mac.id == Computers.shared.current.mac?.id) {
                    Haptics.tap()
                    if mac.id == Computers.shared.current.mac?.id { return shut() }
                    close()
                    Computers.shared.show(mac.id)
                }
                Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 38)
            }
            Button {
                Haptics.tap()
                close()
                add()
            } label: {
                HStack(spacing: 12) {
                    Image(systemName: "plus").font(.ui(13, .bold)).frame(width: 10)
                    Text(tr("Add a computer", "Добавить компьютер")).font(.ui(16, .medium))
                    Spacer(minLength: 0)
                }
                .foregroundStyle(Theme.muted)
                .padding(.horizontal, 16).frame(minHeight: 54)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("computers.add")
        }
        .background(Theme.raised, in: .rect(cornerRadius: 22, style: .continuous))
        .overlay { RoundedRectangle(cornerRadius: 22, style: .continuous).strokeBorder(Color.white.opacity(0.1)).allowsHitTesting(false) }
        .shadow(color: .black.opacity(0.5), radius: 30, y: 10)
    }

    private struct Row: View {
        let store: AppStore
        let here: Bool
        let tap: () -> Void

        var body: some View {
            let (words, color) = says
            Button(action: tap) {
                HStack(spacing: 12) {
                    ConnectionDot(state: here ? store.connection : store.asked == false ? .connecting : store.attention == nil ? .offline(.computer) : .online)
                        .frame(width: 10)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(store.mac?.name ?? "").font(.ui(16.5, .semibold)).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
                        Text(words).font(.ui(13.5)).foregroundStyle(color).lineLimit(1)
                    }
                    Spacer(minLength: 8)
                    if here { Image(systemName: "checkmark").font(.ui(15, .bold)).foregroundStyle(Theme.accent) }
                }
                .padding(.horizontal, 16).frame(minHeight: 66)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityAddTraits(here ? .isSelected : [])
            .accessibilityIdentifier("computers." + (store.mac?.name ?? ""))
        }

        private var says: (String, Color) {
            if here {
                if store.connection == .connecting { return (tr("Connecting", "Подключение"), Theme.muted) }
                if store.connection != .online { return (tr("Offline", "Не в сети"), Theme.muted) }
            } else if store.asked == false {
                return (tr("Connecting", "Подключение"), Theme.muted)
            }
            guard let a = here ? store.own : store.attention else { return (tr("Offline", "Не в сети"), Theme.muted) }
            if let n = a.waiting, n > 0 { return (tr("Waiting for you: \(n)", "Ждут вас: \(n)"), Theme.attention) }
            if let n = a.unread, n > 0 { return (tr("New answers: \(n)", "Новых ответов: \(n)"), Theme.accent) }
            if let n = a.working, n > 0 { return (tr("Working: \(n)", "Работают: \(n)"), Theme.muted) }
            return (tr("Connected", "На связи"), Theme.muted)
        }
    }
}

/// How it's with the connection: a green light, a red one, or a wheel while it's being made.
struct ConnectionDot: View {
    let state: AppStore.Connection
    var body: some View {
        switch state {
        case .online: Circle().fill(Theme.green).frame(width: 7, height: 7)
        case .connecting: ProgressView().controlSize(.mini).tint(Theme.muted)
        case .offline: Circle().fill(Theme.red).frame(width: 7, height: 7)
        }
    }
}

extension View {
    /// The panel that ties one more computer; the ones there are stay.
    func addComputer(_ open: Binding<Bool>, _ store: AppStore) -> some View {
        sheet(isPresented: open) {
            PairView(adding: true)
                .macCloseButton(over: Theme.ground)
                .presentationDragIndicator(.visible)
                .presentationBackground(Theme.ground)
                .presentationCornerRadius(28)
                .environment(store)
        }
    }
}
