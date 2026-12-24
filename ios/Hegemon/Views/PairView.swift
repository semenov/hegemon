import AVFoundation
import SwiftUI
import VisionKit

/// No computer yet: says to install Hegemon on one, then the code it shows is scanned or typed (`hegemon pair`, or "Add a
/// device" on a device tied already). The app on the Mac where the server runs ties itself (ThisMac).
struct PairView: View {
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    var link: PairLink?
    /// A computer this device was taken off: a panel over the list then, about a new code only.
    var again: PairedMac?
    /// One more computer: a panel over the list too.
    var adding = false
    @State private var typed = ""
    @State private var connecting: String? // the computer's name, "" while it isn't known
    @State private var error: String?
    @State private var scanning = false
    @State private var thisMac: PairLink?
    @FocusState private var typing: Bool

    private var code: PairCode? { PairCode(typed) }
    private var canStart: Bool { code != nil || PairLink(typed) != nil }

    var body: some View {
        GeometryReader { g in
          ScrollViewReader { reader in
          ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                Beacon(mode: connecting != nil ? .working : .idle, size: 16)
                if let again {
                    Text(tr("Connect again", "Подключить заново"))
                        .font(.ui(28, .bold)).foregroundStyle(Theme.text)
                    Text(LocalizedStringKey(newCode(again.name)))
                        .font(.ui(16)).foregroundStyle(Theme.muted).lineSpacing(3)
                        .fixedSize(horizontal: false, vertical: true)
                } else if adding {
                    Text(tr("Add a computer", "Добавить компьютер"))
                        .font(.ui(28, .bold)).foregroundStyle(Theme.text)
                    steps
                } else {
                    Text("Hegemon")
                        .font(.ui(40, .bold))
                        .foregroundStyle(Theme.text)
                    Text(tr("Chat with the agents on your computer: Claude Code, Codex, OpenCode, Antigravity.",
                            "Чат с агентами на вашем компьютере: Claude Code, Codex, OpenCode, Antigravity."))
                        .font(.ui(17)).foregroundStyle(Theme.muted).lineSpacing(3)
                    steps
                }

                #if targetEnvironment(macCatalyst)
                if thisMac != nil, connecting == nil {
                    Button { if let l = thisMac { start(l) } } label: {
                        Text(tr("Connect to this Mac", "Подключиться к этому Маку")).frame(maxWidth: .infinity)
                    }
                    .buttonStyle(AmberButton())
                    .accessibilityIdentifier("pair.thisMac")
                }
                #else
                if scanning, DataScannerViewController.isSupported {
                    QRScanner { code in
                        if let l = PairLink(code) { scanning = false; start(l) }
                    }
                    .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
                    .frame(height: 300)
                } else if connecting == nil {
                    Button {
                        Haptics.tap()
                        typing = false
                        scanning = true
                    } label: {
                        Label(tr("Scan the code", "Сканировать код"), systemImage: "qrcode.viewfinder").frame(maxWidth: .infinity)
                    }
                    .buttonStyle(AmberButton())
                    .accessibilityIdentifier("pair.scan")
                }
                #endif

                if let connecting {
                    HStack(spacing: 10) {
                        ProgressView().tint(Theme.accent)
                        Text(connecting.isEmpty ? tr("Connecting…", "Подключаюсь…") : tr("Connecting to \(connecting)…", "Подключаюсь к \(connecting)…")).foregroundStyle(Theme.text)
                    }
                    .font(.ui(16))
                    .frame(minHeight: 48)
                }
                field.padding(.bottom, typing ? 14 : 0).id("field").disabled(connecting != nil) // stays where it is: taken away and put back it lost what was typed next
                if let error {
                    Text(error).font(.ui(14)).foregroundStyle(Theme.red)
                        .fixedSize(horizontal: false, vertical: true)
                        .accessibilityIdentifier("pair.error")
                }
            }
            .padding(24)
            .padding(.top, 24)
            .readable(560) // a column on the iPad and the Mac, not the whole width
            .frame(minHeight: g.size.height) // in the middle while there's room
          }
          .scrollBounceBehavior(.basedOnSize)
          .scrollDismissesKeyboard(.interactively)
          .onChange(of: g.size.height) { // the keyboard came: the whole field over it, not only the line being typed
              if typing { withAnimation(.snappy) { reader.scrollTo("field", anchor: .bottom) } }
          }
          }
        }
        .background(Theme.ground)
        .onAppear {
            if let link { start(link) }
            #if DEBUG
            if let t = UserDefaults.standard.string(forKey: "demoPaste") { typed = t } // -demoPaste <text>: the field filled
            #endif
        }
        .onChange(of: link) { if let link { start(link) } }
        #if targetEnvironment(macCatalyst)
        .task {
            // Until there's one: the server may be installed while the app is open.
            while !Task.isCancelled {
                if adding { // only offered, and only if it isn't there yet
                    if thisMac == nil, let l = await ThisMac.link(), !Computers.shared.all.contains(where: { $0.id == l.macID }) { thisMac = l }
                    return
                }
                if connecting == nil, thisMac == nil || !ThisMac.forgotten, let l = await ThisMac.link() {
                    thisMac = l
                    if !ThisMac.forgotten, link == nil, error == nil, again == nil || again?.id == l.macID { start(l) }
                }
                try? await Task.sleep(for: .seconds(4))
            }
        }
        #endif
    }

    private var steps: some View {
        VStack(alignment: .leading, spacing: 14) {
            step(1, install)
            step(2, point)
        }
        .padding(.vertical, 4)
        .fixedSize(horizontal: false, vertical: true)
    }

    private var install: String {
        let site = "[hegemon.semenov.ai](https://hegemon.semenov.ai)"
        if adding { return tr("Install Hegemon on that computer, a Mac or Linux. How: \(site)", "Поставьте Hegemon на тот компьютер, Мак или Linux. Как: \(site)") }
        #if targetEnvironment(macCatalyst)
        return tr("Install Hegemon's server on this Mac, and the app connects by itself. How: \(site). Or on another computer, a Mac or Linux.",
                  "Поставьте сервер Hegemon на этот Мак, и приложение подключится само. Как: \(site). Или на другой компьютер, Мак или Linux.")
        #else
        return tr("Install Hegemon on your computer, a Mac or Linux. How: \(site)", "Поставьте Hegemon на компьютер, Мак или Linux. Как: \(site)")
        #endif
    }

    private var point: String {
        #if targetEnvironment(macCatalyst)
        tr("For another computer type the digits it shows. `hegemon pair` there gives a new code.",
           "Для другого компьютера введите цифры, которые он покажет. Новый код на нём даёт `hegemon pair`.")
        #else
        tr("Point the camera at the code it shows, or type its digits. `hegemon pair` there gives a new one, and so does a device that's connected already: Settings, Devices.",
           "Наведите камеру на код, который он покажет, или введите цифры. Новый код даёт `hegemon pair` на нём или уже подключённое устройство: «Настройки», «Устройства».")
        #endif
    }

    private func newCode(_ name: String) -> String {
        #if targetEnvironment(macCatalyst)
        tr("Run `hegemon pair` on \(name) and type the digits it shows. A device that's connected gives a code too: Settings, Devices.",
           "Запустите `hegemon pair` на \(name) и введите цифры, которые он покажет. Код даёт и подключённое устройство: «Настройки», «Устройства».")
        #else
        tr("Run `hegemon pair` on \(name), then point the camera at the code it shows or type its digits. A device that's connected gives a code too: Settings, Devices.",
           "Запустите `hegemon pair` на \(name), затем наведите камеру на код, который он покажет, или введите цифры. Код даёт и подключённое устройство: «Настройки», «Устройства».")
        #endif
    }

    private func step(_ n: Int, _ text: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 12) {
            Text("\(n)").font(.ui(16, .bold)).foregroundStyle(Theme.accent)
            Text(LocalizedStringKey(text)).font(.ui(16)).foregroundStyle(Theme.text).lineSpacing(3)
                .tint(Theme.link)
        }
    }

    private var field: some View {
        HStack(spacing: 8) {
            TextField(tr("Digits, 000 000 000", "Цифры, 000 000 000"), text: $typed)
                // A link can be pasted all the same. On the iPad the pad of digits is a bubble by the field, and the first tap
                // on the button only closed it.
                .keyboardType(UIDevice.current.userInterfaceIdiom == .phone ? .numberPad : .numbersAndPunctuation)
                .submitLabel(.go)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .font(.code(18))
                .padding(.horizontal, 14).padding(.vertical, 13)
                .background(Theme.surface, in: .rect(cornerRadius: 12, style: .continuous))
                .focused($typing)
                .contentShape(Rectangle()).onTapGesture { typing = true } // the room around the text isn't the field's own
                .onChange(of: typed) { old, now in type(now, after: old) }
                .onSubmit(go)
                .accessibilityIdentifier("pair.digits")
            if canStart {
                // As tall as the field, with room around the word (the style's background
                // hugged the text inside a wider frame).
                Button(action: go) {
                    Text(tr("Connect", "Подключить"))
                        .font(.ui(16, .semibold))
                        .foregroundStyle(Theme.ground)
                        .padding(.horizontal, 18)
                        .frame(maxHeight: .infinity)
                        .background(Theme.aurora, in: .rect(cornerRadius: 12, style: .continuous))
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("pair.go")
            }
        }
        .fixedSize(horizontal: false, vertical: true)
    }

    /// Groups only as digits are added: put back at once, a space that was erased couldn't be got past.
    private func type(_ now: String, after old: String) {
        let count = { (s: String) in s.filter { !$0.isWhitespace }.count }
        if count(now) > count(old), Self.grouped(now) != now { typed = Self.grouped(now) }
        if error != nil { error = nil }
    }

    /// "481052937" as the computer shows it; anything else, a link, stays as it is.
    static func grouped(_ s: String) -> String {
        let digits = s.filter { !$0.isWhitespace }
        guard !digits.isEmpty, digits.count <= 12, digits.allSatisfy({ $0.isASCII && $0.isNumber }) else { return s }
        return stride(from: 0, to: digits.count, by: 3).map { i in String(digits.dropFirst(i).prefix(3)) }.joined(separator: " ")
    }

    private func go() {
        if let l = PairLink(typed) {
            start(l)
        } else if let code {
            run("") { try await store.pair(try await code.link()) }
        } else {
            error = tr("That isn't a code: it has nine digits.", "Это не код: в нём девять цифр.")
        }
    }

    private func start(_ l: PairLink) { run(l.name) { try await store.pair(l) } }

    private func run(_ name: String, _ work: @escaping () async throws -> Void) {
        guard connecting == nil else { return }
        connecting = name
        error = nil
        typing = false
        Task {
            do {
                try await work()
                Haptics.done()
                if again != nil || adding { dismiss() }
            } catch {
                self.error = error.localizedDescription
            }
            connecting = nil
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
