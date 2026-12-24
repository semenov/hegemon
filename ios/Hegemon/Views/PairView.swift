import AVFoundation
import SwiftUI
import VisionKit

/// First run: pair with a Mac by scanning `hegemon pair`'s code or pasting its link.
struct PairView: View {
    @Environment(AppStore.self) private var store
    var link: PairLink?
    @State private var pasted = ""
    @State private var pairing: PairLink?
    @State private var error: String?
    @State private var scanning = false

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            Spacer(minLength: 20)
            Beacon(mode: pairing != nil && error == nil ? .working : .idle, size: 16)
            Text("Hegemon")
                .font(.ui(40, .bold))
                .foregroundStyle(Theme.text)
            #if targetEnvironment(macCatalyst)
            Text(LocalizedStringKey(tr("Chat with the agents on your Mac: Claude Code, Codex, OpenCode, Antigravity. Run `hegemon pair` in a terminal and paste the link it shows.",
                                       "Чат с агентами на вашем Маке: Claude Code, Codex, OpenCode, Antigravity. Запустите `hegemon pair` в терминале и вставьте ссылку, которую он покажет.")))
                .font(.ui(17))
                .foregroundStyle(Theme.muted)
                .lineSpacing(3)
            #else
            Text(LocalizedStringKey(tr("Chat with the agents on your Mac: Claude Code, Codex, OpenCode, Antigravity. On the Mac, run `hegemon pair` and scan the code it shows.",
                                       "Чат с агентами на вашем Маке: Claude Code, Codex, OpenCode, Antigravity. Запустите на Маке `hegemon pair` и отсканируйте код, который он покажет.")))
                .font(.ui(17))
                .foregroundStyle(Theme.muted)
                .lineSpacing(3)
            #endif

            #if !targetEnvironment(macCatalyst)
            if scanning, DataScannerViewController.isSupported {
                QRScanner { code in
                    if let l = PairLink(code) { scanning = false; start(l) }
                }
                .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
                .frame(height: 300)
            } else if pairing == nil || error != nil {
                Button {
                    Haptics.tap()
                    scanning = true
                } label: {
                    Label(tr("Scan the code", "Сканировать код"), systemImage: "qrcode.viewfinder").frame(maxWidth: .infinity)
                }
                .buttonStyle(AmberButton())
                .padding(.top, 8)
            }
            #endif

            if let pairing, error == nil {
                HStack(spacing: 10) {
                    ProgressView().tint(Theme.accent)
                    Text(tr("Connecting to \(pairing.name)…", "Подключаюсь к \(pairing.name)…")).foregroundStyle(Theme.text)
                }
            }

            HStack(spacing: 8) {
                TextField(tr("Or paste the hegemon:// link", "Или вставьте ссылку hegemon://"), text: $pasted)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .font(.code(14))
                    .padding(12)
                    .background(Theme.surface, in: .rect(cornerRadius: 12, style: .continuous))
                    .onSubmit(pastePair)
                if !pasted.isEmpty {
                    // As tall as the field, with room around the word (the style's background
                    // hugged the text inside a wider frame).
                    Button(action: pastePair) {
                        Text(tr("Pair", "Подключить"))
                            .font(.ui(16, .semibold))
                            .foregroundStyle(Theme.ground)
                            .padding(.horizontal, 20)
                            .frame(maxHeight: .infinity)
                            .background(Theme.aurora, in: .rect(cornerRadius: 12, style: .continuous))
                    }
                    .buttonStyle(.plain)
                }
            }
            .fixedSize(horizontal: false, vertical: true)
            if let error {
                Text(error).font(.ui(14)).foregroundStyle(Theme.red)
            }
            Spacer()
        }
        .padding(24)
        .readable(560) // a column on the iPad and the Mac, not the whole width
        .background(Theme.ground)
        .onAppear {
            if let link { start(link) }
            #if DEBUG
            if let t = UserDefaults.standard.string(forKey: "demoPaste") { pasted = t } // -demoPaste <text>: the field filled
            #endif
        }
        .onChange(of: link?.macID) { if let link { start(link) } }
    }

    private func pastePair() {
        if let l = PairLink(pasted) { start(l) } else { error = tr("That isn't a link from `hegemon pair`.", "Это не ссылка из `hegemon pair`.") }
    }

    private func start(_ l: PairLink) {
        pairing = l
        error = nil
        Task {
            do {
                try await store.pair(l)
                Haptics.done()
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

#if !targetEnvironment(macCatalyst)
struct QRScanner: UIViewControllerRepresentable {
    let onCode: (String) -> Void

    func makeUIViewController(context: Context) -> DataScannerViewController {
        let vc = DataScannerViewController(recognizedDataTypes: [.barcode(symbologies: [.qr])],
                                           qualityLevel: .balanced, isHighlightingEnabled: true)
        vc.delegate = context.coordinator
        try? vc.startScanning()
        return vc
    }

    func updateUIViewController(_ vc: DataScannerViewController, context: Context) {}
    func makeCoordinator() -> Coordinator { Coordinator(onCode: onCode) }

    final class Coordinator: NSObject, DataScannerViewControllerDelegate {
        let onCode: (String) -> Void
        init(onCode: @escaping (String) -> Void) { self.onCode = onCode }
        func dataScanner(_ scanner: DataScannerViewController, didAdd items: [RecognizedItem], allItems: [RecognizedItem]) {
            for case .barcode(let b) in items { if let s = b.payloadStringValue { onCode(s) } }
        }
    }
}
#endif
