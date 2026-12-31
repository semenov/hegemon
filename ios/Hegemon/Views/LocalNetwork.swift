import SwiftUI

/// Why the app wants the local network, before the system asks for it (the user, Dec 30: first some words of ours on the screen, then the
/// question). On the list for who's connected already, once; a part of connecting for who's new (PairView).
struct LocalNetworkWords: View {
    /// A page's size, else a card's.
    var large = false
    let go: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: large ? 18 : 6) {
            Text(tr("Work directly at home", "Дома напрямую"))
                .font(.ui(large ? 28 : 15.5, large ? .bold : .semibold)).foregroundStyle(Theme.text)
            Text(tr("In the same network \(ProcessInfo.processInfo.isMacCatalystApp ? "this Mac" : "the app") can talk to your computer without a server in between: faster, and without the internet too. For that it needs access to the local network. Tap Continue, then Allow.",
                    "В одной сети \(ProcessInfo.processInfo.isMacCatalystApp ? "этот Мак" : "приложение") может работать с компьютером без сервера посередине: быстрее и даже без интернета. Для этого нужен доступ к локальной сети. Нажмите «Продолжить», затем «Разрешить»."))
                .font(.ui(large ? 16 : 14)).foregroundStyle(Theme.muted).lineSpacing(large ? 3 : 2)
            Button { Haptics.tap(); go() } label: { Text(tr("Continue", "Продолжить")).frame(maxWidth: .infinity) }
                .buttonStyle(AmberButton())
                .padding(.top, 8)
                .accessibilityIdentifier("direct.continue")
        }
        .multilineTextAlignment(.leading)
        .fixedSize(horizontal: false, vertical: true)
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// Over the list.
struct LocalNetworkCard: View {
    @Environment(AppStore.self) private var store

    var body: some View {
        LocalNetworkWords {
            guard let mac = store.mac else { return }
            Task {
                await Direct.shared.ask(mac.id, store.server?.direct)
                store.tryDirect()
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 13)
    }
}

/// In the settings: which way the computer is reached now, and what's to be done if the system doesn't let us go directly.
struct WayRow: View {
    @Environment(AppStore.self) private var store

    private var here: Bool { store.mac.map { Direct.isHere($0.id) } ?? false }
    private var refused: Bool { Direct.shared.denied && Direct.shared.asked && !here && store.way != .direct }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 12) {
                Text(tr("Connection", "Связь")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                Text(now).font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(1)
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("settings.way")
            if refused {
                Text(ProcessInfo.processInfo.isMacCatalystApp
                    ? tr("In one network it could go directly, but macOS doesn't let Hegemon into the local network. Allow it in System Settings, Privacy & Security, Local Network.",
                         "В одной сети можно напрямую, но macOS не пускает Hegemon в локальную сеть. Разрешите в Системных настройках: «Конфиденциальность и безопасность», «Локальная сеть».")
                    : tr("In one network it could go directly, but Hegemon has no access to the local network. Turn on Local Network in its settings.",
                         "В одной сети можно напрямую, но у Hegemon нет доступа к локальной сети. Включите «Локальная сеть» в его настройках."))
                    .font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                Button { Haptics.tap(); Direct.openSettings() } label: { Text(tr("Open the settings", "Открыть настройки")).font(.ui(14.5, .medium)).foregroundStyle(Theme.accent) }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("settings.localNetwork")
            }
        }
        .frame(maxWidth: .infinity, minHeight: 50, alignment: .leading)
        .padding(.horizontal, 16).padding(.vertical, refused ? 12 : 0)
    }

    private var now: String {
        if store.isExample { return tr("None, it's the example", "Нет, это пример") }
        guard store.connection == .online, let way = store.way else { return tr("None now", "Сейчас нет") }
        if way == .relay { return tr("Through Hegemon's server", "Через сервер Hegemon") }
        return here ? tr("On this Mac", "На этом Маке") : tr("Directly, in one network", "Напрямую, в одной сети")
    }
}
