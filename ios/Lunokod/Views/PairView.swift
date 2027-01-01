import AVFoundation
import SwiftUI
import VisionKit

/// How to connect a computer: the command that puts Lunokod there, then the code it shows is scanned or typed (`~/.local/bin/lunokod pair`, or "Add a
/// device" on a device tied already). At the first launch (FirstLaunchView), for one more, or for one this device was taken off.
struct PairView: View {
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    var link: PairLink?
    /// A computer this device was taken off: a panel over the list then, about a new code only.
    var again: PairedMac?
    /// One more computer: a panel over the list too.
    var adding = false
    /// To the choice before it, at the Mac's first launch.
    var back: (() -> Void)?
    @State private var typed = ""
    @State private var connecting: String? // the computer's name, "" while it isn't known
    @State private var error: String?
    @State private var scanning = false
    /// What the camera's screen was left for, done once it's gone: this page may have to close too, or bring the keyboard.
    @State private var left: (() -> Void)?
    /// The camera was refused: the scanner would be an empty box.
    @State private var blind = false
    @State private var byHand = false
    @State private var copied = false
    @State private var thisMac: PairLink?
    /// A computer in this very network, and the user hasn't been told yet why the system will ask about it.
    @State private var tells: PairLink?
    @State private var report = false
    @FocusState private var typing: Bool

    private var code: PairCode? { PairCode(typed) }
    private var canStart: Bool { code != nil || PairLink(typed) != nil }
    private var mac: Bool { ProcessInfo.processInfo.isMacCatalystApp }

    var body: some View {
        content
            #if !targetEnvironment(macCatalyst)
            .fullScreenCover(isPresented: $scanning, onDismiss: { left?(); left = nil }) {
                ScanScreen { l in left = { start(l) }; scanning = false } digits: { left = { type() }; scanning = false }
            }
            #endif
    }

    @ViewBuilder private var content: some View {
        if let l = tells {
            LaunchPage {
                Beacon(mode: .unread, size: 16)
                LocalNetworkWords(large: true) {
                    run(l.name) { await Direct.shared.ask(l.macID, l.direct); tells = nil; try await store.pair(l) }
                }
                .disabled(connecting != nil)
            }
        } else { page }
    }

    private var page: some View {
        GeometryReader { g in
          ScrollViewReader { reader in
          ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                if let back { LaunchBack(action: back).disabled(connecting != nil) } else { Beacon(mode: connecting != nil ? .working : .unread, size: 16) }
                Text(title).font(.ui(28, .bold)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
                if let again {
                    Text(LocalizedStringKey(newCode(again.name)))
                        .font(.ui(16)).foregroundStyle(Theme.muted).lineSpacing(3)
                        .fixedSize(horizontal: false, vertical: true)
                } else {
                    if !mac, !adding {
                        Text(tr("You say what to do, and agents such as Claude or Codex do it on your Mac or a computer with Linux. Keep it on and awake.",
                                "Вы говорите, что сделать, а агенты, например Claude или Codex, делают это на вашем Маке или компьютере с Linux. Он должен быть включён и не спать."))
                            .font(.ui(16)).foregroundStyle(Theme.muted).lineSpacing(3).fixedSize(horizontal: false, vertical: true)
                        if connecting == nil { ExampleButton() } // up here: it has to be seen without scrolling
                    }
                    step(1, tr("Run this command on the computer", "Выполните команду на компьютере"),
                         tr("In a terminal, on a Mac or Linux. It installs Lunokod and shows a code.", "В терминале, на Маке или Linux. Она поставит Lunokod и покажет код."))
                        .padding(.top, 6)
                    command
                    step(2, mac ? tr("Type the digits it shows", "Введите цифры, которые она покажет") : tr("Connect this device", "Подключите это устройство"),
                         mac ? tr("Lunokod is there already? `~/.local/bin/lunokod pair` gives new ones.", "Lunokod там уже стоит? Новые цифры даёт `~/.local/bin/lunokod pair`.")
                         : tr("Point the camera at the code, or type the digits under it.",
                              "Наведите камеру на код или введите цифры под ним."))
                        .padding(.top, 10)
                }
                if UIDevice.current.userInterfaceIdiom == .phone { Spacer(minLength: 8) } // on the phone the buttons are below, by the thumb

                #if targetEnvironment(macCatalyst)
                if thisMac != nil, connecting == nil {
                    Button { if let l = thisMac { start(l) } } label: {
                        Text(tr("Connect to this Mac", "Подключиться к этому Маку")).frame(maxWidth: .infinity)
                    }
                    .buttonStyle(QuietButton())
                    .accessibilityIdentifier("pair.thisMac")
                }
                #else
                if connecting == nil, !byHand {
                    Button {
                        Haptics.tap()
                        typing = false
                        scan()
                    } label: {
                        Label(tr("Scan the code", "Сканировать код"), systemImage: "qrcode.viewfinder").frame(maxWidth: .infinity)
                    }
                    .buttonStyle(AmberButton())
                    .accessibilityIdentifier("pair.scan")
                }
                if blind, connecting == nil {
                    VStack(alignment: .leading, spacing: 4) {
                        Text(tr("Lunokod isn't allowed to use the camera. Allow it in the settings, or type the digits.", "У Lunokod нет доступа к камере. Разрешите его в настройках или введите цифры."))
                            .font(.ui(14)).foregroundStyle(Theme.attention).fixedSize(horizontal: false, vertical: true)
                            .accessibilityIdentifier("pair.blind")
                        Button { Haptics.tap(); if let u = URL(string: UIApplication.openSettingsURLString) { UIApplication.shared.open(u) } } label: {
                            Text(tr("Open the settings", "Открыть настройки")).font(.ui(14.5, .medium)).foregroundStyle(Theme.accent).frame(minHeight: 36).contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("pair.settings")
                    }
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
                if mac || byHand {
                    digits.padding(.bottom, typing ? 14 : 0).id("field").disabled(connecting != nil) // stays where it is: taken away and put back it lost what was typed next
                } else if connecting == nil {
                    Button { Haptics.tap(); type() } label: {
                        Text(tr("Type the digits", "Ввести цифры")).frame(maxWidth: .infinity)
                    }
                    .buttonStyle(QuietButton())
                    .accessibilityIdentifier("pair.byHand")
                }
                if let error {
                    Text(error).font(.ui(14)).foregroundStyle(Theme.red)
                        .fixedSize(horizontal: false, vertical: true)
                        .accessibilityIdentifier("pair.error")
                }
                if again == nil, !mac { // not in the way of the first time
                    Text(LocalizedStringKey(tr("Lunokod is on the computer already? `~/.local/bin/lunokod pair` shows a new code.", "Lunokod на компьютере уже стоит? Новый код покажет `~/.local/bin/lunokod pair`.")))
                        .font(.ui(13.5)).foregroundStyle(Theme.muted).lineSpacing(2).fixedSize(horizontal: false, vertical: true)
                }
                if again == nil, !adding { // elsewhere there are the settings
                    Button { Haptics.tap(); typing = false; report = true } label: {
                        Text(ReportSheet.title).font(.ui(14.5, .medium)).foregroundStyle(Theme.muted).frame(maxWidth: .infinity, minHeight: 36).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("pair.report")
                    .panel(isPresented: $report) { ReportSheet().environment(store) }
                    Link(destination: Privacy.url) {
                        Text(Privacy.title).font(.ui(13.5)).foregroundStyle(Theme.faint).frame(maxWidth: .infinity, minHeight: 32).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("pair.privacy")
                }
            }
            .padding(24)
            .padding(.top, mac || again != nil || adding ? 24 : 0)
            .readable(mac ? 820 : 560) // a column on the iPad and the Mac, not the whole width
            .frame(minHeight: g.size.height) // in the middle while there's room
          }
          .scrollBounceBehavior(.basedOnSize)
          .scrollDismissesKeyboard(.interactively)
          .mask { Rectangle().ignoresSafeArea(edges: .bottom) } // not under the clock
          .onChange(of: g.size.height) { // the keyboard came: the digits and the button over it
              if typing { withAnimation(.snappy) { reader.scrollTo("field", anchor: .bottom) } }
          }
          }
        }
        .background(Theme.ground)
        .onAppear {
            if let link { start(link) }
            #if DEBUG
            if let t = UserDefaults.standard.string(forKey: "demoPaste") { typed = t; byHand = true } // -demoPaste <text>: the field filled
            #endif
        }
        .onChange(of: link) { if let link { scanning = false; start(link) } }
        #if targetEnvironment(macCatalyst)
        .task {
            // Only offered, and only if it isn't there yet. At the first launch the choice before this page looks for it.
            if again?.id == ThisMac.id || adding, let l = await ThisMac.link(), again?.id == l.macID || !Computers.shared.all.contains(where: { $0.id == l.macID }) { thisMac = l }
        }
        #endif
    }

    private var title: String {
        if again != nil { return tr("Connect again", "Подключить заново") }
        if adding { return tr("Add a computer", "Добавить компьютер") }
        return mac ? tr("Connect another computer", "Подключите другой компьютер") : UIDevice.current.userInterfaceIdiom == .phone ? tr("Your computer does the work, your phone directs it", "Работает компьютер, телефон им управляет")
            : tr("Your computer does the work, your iPad directs it", "Работает компьютер, iPad им управляет")
    }

    private func newCode(_ name: String) -> String {
        #if targetEnvironment(macCatalyst)
        tr("Run `~/.local/bin/lunokod pair` on \(name) and type the digits it shows. A device that's connected gives a code too: Settings, Devices.",
           "Запустите `~/.local/bin/lunokod pair` на \(name) и введите цифры, которые он покажет. Код даёт и подключённое устройство: «Настройки», «Устройства».")
        #else
        tr("Run `~/.local/bin/lunokod pair` on \(name), then point the camera at the code it shows or type its digits. A device that's connected gives a code too: Settings, Devices.",
           "Запустите `~/.local/bin/lunokod pair` на \(name), затем наведите камеру на код, который он покажет, или введите цифры. Код даёт и подключённое устройство: «Настройки», «Устройства».")
        #endif
    }

    private func step(_ n: Int, _ title: String, _ text: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 14) {
            Text("\(n)").font(.ui(17, .bold)).foregroundStyle(Theme.accent)
            VStack(alignment: .leading, spacing: 4) {
                Text(title).font(.ui(17, .semibold)).foregroundStyle(Theme.text)
                Text(LocalizedStringKey(text)).font(.ui(14.5)).foregroundStyle(Theme.muted).lineSpacing(2)
            }
        }
        .fixedSize(horizontal: false, vertical: true)
    }

    // MARK: The command

    private var copy: some View {
        Button {
            UIPasteboard.general.string = FirstLaunch.command
            Haptics.done()
            withAnimation(.snappy) { copied = true }
            Task { try? await Task.sleep(for: .seconds(2)); withAnimation(.snappy) { copied = false } }
        } label: {
            Label(copied ? tr("Copied", "Скопировано") : tr("Copy", "Скопировать"), systemImage: copied ? "checkmark" : "doc.on.doc").frame(maxWidth: .infinity).lineLimit(1).minimumScaleFactor(0.8)
        }
        .buttonStyle(QuietButton())
        .accessibilityIdentifier("pair.copy")
    }

    private var command: some View {
        let line = mac ? AnyLayout(HStackLayout(spacing: 10)) : AnyLayout(VStackLayout(spacing: 10))
        return line {
            Text(FirstLaunch.command).font(.code(mac ? 12.5 : 13.5)).foregroundStyle(Theme.text).textSelection(.enabled)
                .fixedSize(horizontal: false, vertical: true)
                .padding(16).frame(maxWidth: .infinity, alignment: .leading)
                .background(Theme.codeBg, in: .rect(cornerRadius: 14, style: .continuous))
            HStack(spacing: 10) {
                copy.frame(width: mac ? 190 : nil)
                if !mac {
                    ShareLink(item: FirstLaunch.command) { Label(tr("Send", "Отправить"), systemImage: "square.and.arrow.up").frame(maxWidth: .infinity).lineLimit(1).minimumScaleFactor(0.8) }
                        .buttonStyle(QuietButton())
                }
            }
        }
    }

    // MARK: The digits

    private var digits: some View {
        VStack(spacing: 14) {
            boxes
            Button(action: go) { Text(tr("Connect", "Подключить")).frame(maxWidth: .infinity) }
                .buttonStyle(AmberButton())
                .disabled(!canStart)
                .accessibilityIdentifier("pair.go")
        }
    }

    /// Nine boxes over the real field, which takes the keys and what's pasted but isn't seen. A pasted link is shown as it is.
    private var boxes: some View {
        let shown = Array(typed.filter { !$0.isWhitespace })
        let link = shown.count > 9 || shown.contains { !($0.isASCII && $0.isNumber) }
        return ZStack {
            TextField("", text: $typed)
                // A link can be pasted all the same. On the iPad the pad of digits is a bubble by the field, and the first tap
                // on the button only closed it.
                .keyboardType(UIDevice.current.userInterfaceIdiom == .phone ? .numberPad : .numbersAndPunctuation)
                .submitLabel(.go)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .font(.code(18))
                .foregroundStyle(link ? Theme.text : .clear)
                .tint(link ? Theme.accent : .clear)
                .padding(.horizontal, 14).frame(height: 52)
                .background(link ? Theme.surface : .clear, in: .rect(cornerRadius: 12, style: .continuous))
                .focused($typing)
                .onChange(of: typed) { _, now in type(now) }
                .onSubmit(go)
                .accessibilityLabel(tr("Digits, 000 000 000", "Цифры, 000 000 000"))
                .accessibilityIdentifier("pair.digits")
            if !link {
                HStack(spacing: 12) {
                    ForEach(0..<3, id: \.self) { g in
                        HStack(spacing: 5) {
                            ForEach(g * 3..<g * 3 + 3, id: \.self) { i in
                                Text(i < shown.count ? String(shown[i]) : " ").font(.code(20)).foregroundStyle(Theme.text)
                                    .frame(maxWidth: .infinity).frame(height: 52)
                                    .background(Theme.surface, in: .rect(cornerRadius: 10, style: .continuous))
                                    .overlay { if typing, i == shown.count { RoundedRectangle(cornerRadius: 10, style: .continuous).strokeBorder(Theme.accent, lineWidth: 1.5) } }
                            }
                        }
                    }
                }
                // The field under them would put the unseen cursor in the middle.
                .contentShape(Rectangle())
                .onTapGesture { typing = true }
                .contextMenu { Button(tr("Paste", "Вставить"), systemImage: "doc.on.clipboard") { if let s = UIPasteboard.general.string { typed = s; typing = true } } }
                .accessibilityHidden(true)
            }
        }
    }

    /// Only what's pasted with spaces is put anew, without them: the boxes don't show one, so erasing it would seem to do nothing.
    /// What's typed is never touched: put back between two quick keys, the second one was lost.
    private func type(_ now: String) {
        let digits = now.filter { !$0.isWhitespace }
        if digits.count < now.count, digits.allSatisfy({ $0.isASCII && $0.isNumber }) { typed = digits }
        if error != nil { error = nil }
    }

    /// "481052937" as the computer shows it; anything else, a link, stays as it is.
    static func grouped(_ s: String) -> String {
        let digits = s.filter { !$0.isWhitespace }
        guard !digits.isEmpty, digits.count <= 12, digits.allSatisfy({ $0.isASCII && $0.isNumber }) else { return s }
        return stride(from: 0, to: digits.count, by: 3).map { i in String(digits.dropFirst(i).prefix(3)) }.joined(separator: " ")
    }

    private func type() { byHand = true; typing = true }

    private func scan() {
        error = nil
        Task {
            let may = await AVCaptureDevice.requestAccess(for: .video) // asks once, then answers by itself
            scanning = may
            withAnimation(.snappy) { blind = !may }
        }
    }

    private func go() {
        if let l = PairLink(typed) {
            start(l)
        } else if let code {
            run("") {
                let l = try await code.link()
                if Direct.shared.offers(l.mac, l.direct) { tells = l; throw CancellationError() }
                try await store.pair(l)
            }
        } else {
            error = tr("That isn't a code: it has nine digits.", "Это не код: в нём девять цифр.")
        }
    }

    private func start(_ l: PairLink) {
        if Direct.shared.offers(l.mac, l.direct) { return withAnimation(.snappy) { tells = l } }
        run(l.name) { try await store.pair(l) }
    }

    private func run(_ name: String, _ work: @escaping () async throws -> Void) {
        guard connecting == nil else { return }
        connecting = name
        error = nil
        typing = false
        let first = again == nil && !adding
        Task {
            if first { FirstLaunch.shared.going = true } // before there's a computer, or its list would show for a moment
            do {
                try await work()
                Haptics.done()
                if first { FirstLaunch.shared.tied() } else { dismiss() }
            } catch {
                if first { FirstLaunch.shared.going = false }
                if !(error is CancellationError) { self.error = error.localizedDescription } // they said no themselves (LinkOpened.sure)
            }
            connecting = nil
        }
    }
}

#if !targetEnvironment(macCatalyst)
/// The camera on the whole screen: within the page it came up below the edge, out of sight (the user, Jan 1).
private struct ScanScreen: View {
    @Environment(\.dismiss) private var dismiss
    let found: (PairLink) -> Void
    let digits: () -> Void
    @State private var done = false // the camera goes on reading while the screen goes away

    var body: some View {
        ZStack {
            Color.black.ignoresSafeArea()
            if DataScannerViewController.isSupported { // not in the simulator
                QRScanner { code in
                    if !done, let l = PairLink(code) { done = true; found(l) }
                }
                .ignoresSafeArea()
            }
            RoundedRectangle(cornerRadius: 28, style: .continuous).strokeBorder(.white.opacity(0.75), lineWidth: 3)
                .frame(width: 250, height: 250).allowsHitTesting(false).accessibilityHidden(true)
            VStack(spacing: 18) {
                HStack {
                    Spacer()
                    Button { Haptics.tap(); dismiss() } label: {
                        Image(systemName: "xmark").font(.ui(15, .bold)).foregroundStyle(.white).modifier(GlassCircle())
                            .frame(width: 48, height: 48).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .keyboardShortcut(.cancelAction)
                    .accessibilityLabel(tr("Close", "Закрыть"))
                    .accessibilityIdentifier("scan.close")
                }
                Spacer()
                Text(tr("Point the camera at the code, or type the digits under it.", "Наведите камеру на код или введите цифры под ним."))
                    .font(.ui(16, .medium)).foregroundStyle(.white).multilineTextAlignment(.center)
                    .fixedSize(horizontal: false, vertical: true)
                    .padding(.horizontal, 16).padding(.vertical, 10)
                    .background(.black.opacity(0.55), in: .rect(cornerRadius: 14, style: .continuous))
                Button { Haptics.tap(); digits() } label: { Text(tr("Type the digits", "Ввести цифры")).frame(maxWidth: .infinity) }
                    .buttonStyle(QuietButton())
                    .frame(maxWidth: 420)
                    .accessibilityIdentifier("scan.byHand")
            }
            .padding(.horizontal, 16).padding(.bottom, 16)
        }
    }
}

private struct QRScanner: UIViewControllerRepresentable {
    let onCode: (String) -> Void

    func makeUIViewController(context: Context) -> DataScannerViewController {
        let vc = DataScannerViewController(recognizedDataTypes: [.barcode(symbologies: [.qr])],
                                           qualityLevel: .balanced, isGuidanceEnabled: false, isHighlightingEnabled: true) // the words on the screen are ours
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
