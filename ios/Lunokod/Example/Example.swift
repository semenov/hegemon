import SwiftUI

/// The app with no computer: made-up projects, talks and tasks, for somebody who wants to see it before installing anything, and for Apple's
/// review (docs/example.md). A computer of its own kind, which answers inside the app (ExampleComputer): nothing of it goes into the network, and it's never
/// among the real ones. It's on the first screen only, and over it always stands that it's an example.
@MainActor enum Example {
    nonisolated static var name: String { tr("Example", "Пример") }

    /// What screens keep on the device by the computer: drafts, open folders, what was seen. Nothing of the example's stays.
    static func clean() {
        let d = UserDefaults.standard, id = PairedMac.example.id
        for (k, v) in d.dictionaryRepresentation() {
            if k.hasSuffix("." + id) || k.contains("." + id + ".") { d.removeObject(forKey: k); continue }
            guard let all = v as? [String: Any] else { continue }
            let rest = all.filter { $0.key != id && !$0.key.hasPrefix(id + "|") }
            if rest.count != all.count { d.set(rest, forKey: k) }
        }
        FirstTask.shared.forget(id)
        Outbox.shared.forget(computer: id)
    }
}

extension AppStore {
    var isExample: Bool { mac?.kind == .demo }
}

/// On the first screen, quietly under the ways to connect.
struct ExampleButton: View {
    var body: some View {
        Button {
            Haptics.tap()
            withAnimation(.snappy) { Computers.shared.showExample() }
        } label: {
            HStack(spacing: 6) {
                Text(tr("Look at an example, without a computer", "Посмотреть пример без компьютера"))
                Image(systemName: "chevron.right").font(.ui(11, .semibold))
            }
            .font(.ui(15.5, .medium)).foregroundStyle(Theme.accent)
            .frame(maxWidth: .infinity, minHeight: 32, alignment: .leading)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("pair.example")
    }
}

/// Over everything while the example is open.
private struct ExampleBar: View {
    var body: some View {
        HStack(spacing: 10) {
            Text(tr("Example", "Пример")).font(.ui(13, .bold)).foregroundStyle(Theme.ground)
                .padding(.horizontal, 8).padding(.vertical, 3)
                .background(Theme.accent, in: .capsule)
            Text(tr("made-up projects", "проекты выдуманы")).font(.ui(13.5)).foregroundStyle(Theme.muted).lineLimit(1).minimumScaleFactor(0.8)
            Spacer(minLength: 4)
            Button { Haptics.tap(); withAnimation(.snappy) { Computers.shared.leaveExample() } } label: {
                Text(tr("Close", "Закрыть")).font(.ui(14, .semibold)).foregroundStyle(Theme.accent)
                    .padding(.horizontal, 6).frame(minHeight: 36).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("example.close")
        }
        .padding(.horizontal, 16)
        .frame(maxWidth: .infinity)
        .background { Theme.surface.ignoresSafeArea(edges: .top) }
        .overlay(alignment: .bottom) { Rectangle().fill(Theme.line).frame(height: 1) }
    }
}

extension View {
    /// Beside a real computer nothing is put around the screens at all.
    @ViewBuilder func exampleBar(_ on: Bool) -> some View {
        if on { VStack(spacing: 0) { ExampleBar(); self } } else { self }
    }
}

extension PairedMac {
    static var example: PairedMac { PairedMac(id: "example", name: Example.name, kind: .demo) }
}
