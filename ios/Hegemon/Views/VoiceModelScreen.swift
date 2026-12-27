import SwiftUI

#if !targetEnvironment(macCatalyst)

/// The speech model on its way to this device, over the whole screen (the user, Dec 27: "a beautiful screen, all of it, with a progress
/// bar and some beautiful spinning things"). It can be left: the loading goes on, and a tap on the microphone brings it back.
struct VoiceModelScreen: View {
    /// The user wants to speak now that it's here.
    let speak: () -> Void
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    private var model: VoiceModel { .shared }

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Spacer()
                Button { Haptics.tap(); dismiss() } label: {
                    Image(systemName: "xmark").font(.ui(15, .semibold)).foregroundStyle(Theme.muted)
                        .frame(width: 40, height: 40).background(Theme.raised, in: Circle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(tr("Close", "Закрыть"))
                .accessibilityIdentifier("speech.close")
            }
            .padding(.top, 8)
            Spacer(minLength: 12)
            VoiceOrb(progress: model.ready ? 1 : model.progress, ready: model.ready, moving: model.going || model.ready)
                .frame(maxWidth: 330, maxHeight: 330)
                .aspectRatio(1, contentMode: .fit)
            Spacer(minLength: 20)
            VStack(spacing: 10) {
                Text(title).font(.ui(25, .bold)).foregroundStyle(Theme.text)
                    .contentTransition(.opacity)
                    .accessibilityIdentifier("speech.title")
                Text(note).font(.ui(15.5)).foregroundStyle(failed ? Theme.text : Theme.muted)
                    .frame(minHeight: 44, alignment: .top)
                    .accessibilityIdentifier("speech.note")
            }
            .multilineTextAlignment(.center)
            .fixedSize(horizontal: false, vertical: true)
            bar.padding(.top, 22).opacity(model.ready ? 0 : 1)
            Spacer(minLength: 20)
            button.frame(minHeight: 50).padding(.bottom, 14)
        }
        .padding(.horizontal, 24)
        .frame(maxWidth: 560)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background {
            ZStack {
                Theme.ground
                RadialGradient(colors: [Theme.violet.opacity(0.2), .clear], center: .init(x: 0.5, y: 0.36), startRadius: 0, endRadius: 420)
            }
            .ignoresSafeArea()
        }
        .animation(.smooth(duration: 0.4), value: model.state)
        .preferredColorScheme(.dark)
        .interactiveDismissDisabled()
    }

    private var failed: Bool { if case .failed = model.state { true } else { false } }

    private var title: String {
        switch model.state {
        case .loading: tr("Downloading speech recognition", "Скачиваю распознавание речи")
        case .checking: tr("Checking the download", "Проверяю загрузку")
        case .preparing: tr("Getting it ready", "Готовлю к работе")
        case .ready: tr("Ready", "Всё готово")
        case .failed: tr("It didn't work out", "Не получилось")
        case .absent: tr("Speech recognition", "Распознавание речи")
        }
    }

    private var note: String {
        switch model.state {
        case .loading: tr("You can close this screen or go to another app, the download goes on.", "Можно закрыть этот экран или уйти в другое приложение, загрузка продолжится.")
        case .checking, .preparing: tr("A few seconds more.", "Ещё несколько секунд.")
        case .ready: tr("Your voice turns into text on this device, without the network.", "Голос превращается в текст прямо на устройстве, без сети.")
        case .failed(let why): why
        case .absent: ""
        }
    }

    private var bar: some View {
        VStack(spacing: 10) {
            GeometryReader { g in
                Capsule().fill(Theme.raised).overlay(alignment: .leading) {
                    Capsule().fill(LinearGradient(colors: [Theme.accent, Theme.violet], startPoint: .leading, endPoint: .trailing))
                        .frame(width: max(8, g.size.width * model.progress))
                        .shadow(color: Theme.accent.opacity(0.45), radius: 8)
                }
            }
            .frame(height: 8)
            .animation(.linear(duration: 0.25), value: model.progress)
            TimelineView(.periodic(from: .now, by: 1)) { ctx in
                HStack {
                    Text(tr("\(mb(model.done)) of \(mb(VoiceModel.size)) MB", "\(mb(model.done)) из \(mb(VoiceModel.size)) МБ"))
                    Spacer()
                    Text(left(ctx.date))
                }
                .font(.ui(13.5, .medium)).monospacedDigit().foregroundStyle(Theme.muted)
            }
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("speech.progress")
    }

    private func mb(_ n: Int64) -> String { "\(n / 1_000_000)" }

    private func left(_ now: Date) -> String {
        guard model.state == .loading else { return "" }
        if now.timeIntervalSince(model.lastByte) > 8 { return tr("Waiting for the network", "Жду сеть") }
        guard model.speed > 20_000 else { return "" }
        let s = Double(VoiceModel.size - model.done) / model.speed
        return s < 60 ? tr("less than a minute", "меньше минуты") : tr("about \(Int((s / 60).rounded(.up))) min", "около \(Int((s / 60).rounded(.up))) мин")
    }

    @ViewBuilder private var button: some View {
        if model.ready {
            Button { Haptics.tap(); speak(); dismiss() } label: {
                Label(tr("Dictate", "Диктовать"), systemImage: "mic.fill").frame(maxWidth: .infinity)
            }
            .buttonStyle(AmberButton())
            .accessibilityIdentifier("speech.speak")
        } else if failed || model.state == .absent {
            Button { Haptics.tap(); model.load(store) } label: { Text(tr("Try again", "Попробовать снова")).frame(maxWidth: .infinity) }
                .buttonStyle(AmberButton())
                .accessibilityIdentifier("speech.again")
        } else if model.state == .loading {
            Button { Haptics.tap(); model.stop(); dismiss() } label: { Text(tr("Stop the download", "Остановить загрузку")).frame(maxWidth: .infinity) }
                .buttonStyle(QuietButton(ground: .clear, ink: Theme.muted))
                .accessibilityIdentifier("speech.stop")
        }
    }
}

/// A voice in a ring: the ring fills as the model comes, three arcs go round it and sparks fly in. All drawn, on the clock.
private struct VoiceOrb: View {
    let progress: Double
    let ready: Bool
    let moving: Bool
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var began = Date()

    var body: some View {
        ZStack {
            TimelineView(.animation(paused: reduceMotion || !moving)) { ctx in
                let t = ctx.date.timeIntervalSince(began)
                Canvas { g, size in draw(&g, size, t) }
            }
            Circle().inset(by: 34).trim(from: 0, to: max(0.004, progress))
                .stroke(AngularGradient(colors: [Theme.accent, Theme.violet, Theme.accent], center: .center), style: .init(lineWidth: 7, lineCap: .round))
                .rotationEffect(.degrees(-90))
                .shadow(color: Theme.accent.opacity(0.5), radius: 12)
                .animation(.linear(duration: 0.25), value: progress)
            if ready {
                Image(systemName: "checkmark").font(.ui(64, .bold)).foregroundStyle(Theme.aurora)
                    .transition(.scale(scale: 0.4).combined(with: .opacity))
            }
        }
        .animation(.spring(duration: 0.5, bounce: 0.35), value: ready)
        .accessibilityHidden(true)
    }

    private func draw(_ g: inout GraphicsContext, _ size: CGSize, _ t: Double) {
        let c = CGPoint(x: size.width / 2, y: size.height / 2), full = min(size.width, size.height) / 2, r = full - 34
        let colors = Gradient(colors: [Theme.accent, Theme.violet])
        let across = GraphicsContext.Shading.linearGradient(colors, startPoint: CGPoint(x: c.x - r, y: c.y - r), endPoint: CGPoint(x: c.x + r, y: c.y + r))
        // The glow breathes.
        let breath = 0.5 + 0.5 * sin(t * 1.6)
        g.fill(Path(ellipseIn: CGRect(x: c.x - r, y: c.y - r, width: r * 2, height: r * 2)),
               with: .radialGradient(Gradient(colors: [Theme.violet.opacity(0.22 + 0.1 * breath), .clear]), center: c, startRadius: 0, endRadius: r))
        g.stroke(Path(ellipseIn: CGRect(x: c.x - r, y: c.y - r, width: r * 2, height: r * 2)), with: .color(Theme.raised), lineWidth: 7)
        // Arcs round the ring, each at its own pace.
        for (i, a) in [(16.0, 0.5, 0.42), (24.0, -0.33, 0.28), (31.0, 0.21, 0.18)].enumerated() {
            for half in 0..<2 {
                let from = t * a.1 * 2 + Double(half) * .pi + Double(i)
                var p = Path()
                p.addArc(center: c, radius: r + a.0, startAngle: .radians(from), endAngle: .radians(from + 1.1 - Double(i) * 0.2), clockwise: false)
                g.stroke(p, with: .color((i == 1 ? Theme.accent : Theme.violet).opacity(a.2)), style: .init(lineWidth: 2, lineCap: .round))
            }
        }
        guard !ready else { return }
        // Sparks from the arcs into the middle: what's being loaded.
        for i in 0..<22 {
            let seed = Double(i) * 2.399963, life = (t * 0.34 + Double(i) * 0.6180339).truncatingRemainder(dividingBy: 1)
            let far = (r - 8) * (1 - life * life * 0.72), angle = seed + life * 1.4
            let at = CGPoint(x: c.x + cos(angle) * far, y: c.y + sin(angle) * far), s = 1.3 + 1.7 * (1 - life)
            g.fill(Path(ellipseIn: CGRect(x: at.x - s, y: at.y - s, width: s * 2, height: s * 2)),
                   with: .color((i % 3 == 0 ? Theme.violet : Theme.accent).opacity(sin(life * .pi) * 0.75)))
        }
        // The voice: bars in a wave, higher the more of it is here.
        let n = 15, step = r * 1.02 / Double(n)
        for i in 0..<n {
            let x = Double(i) - Double(n - 1) / 2, hill = exp(-x * x / 22)
            let wave = 0.55 + 0.45 * sin(t * 3.1 + Double(i) * 0.75) * cos(t * 1.3 - Double(i) * 0.4)
            let h = 5 + r * (0.3 + 0.5 * progress) * hill * wave
            g.fill(Path(roundedRect: CGRect(x: c.x + x * step - 2.5, y: c.y - h / 2, width: 5, height: h), cornerRadius: 2.5), with: across)
        }
    }
}

/// In the settings: what's with the model on this device, and removing it.
struct VoiceModelRow: View {
    @Environment(AppStore.self) private var store
    @State private var confirm = false
    @State private var showing = false
    private var model: VoiceModel { .shared }

    var body: some View {
        VStack(alignment: .leading, spacing: 3) {
            HStack(alignment: .firstTextBaseline, spacing: 12) {
                Text(tr("Dictation", "Диктовка")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                if model.ready { button(tr("Remove", "Удалить"), Theme.red) { confirm = true } }
                else if model.going { button("\(Int(model.progress * 100)) %", Theme.accent) { showing = true } }
                else { button(tr("Download", "Скачать"), Theme.accent) { model.load(store); showing = true } }
            }
            Text(model.ready ? tr("Recognized on this device, without the network. Takes \(VoiceModel.size / 1_000_000) MB.", "Распознаётся на самом устройстве, без сети. Занимает \(VoiceModel.size / 1_000_000) МБ.")
                 : tr("For Russian speech, on the device itself. Downloaded once, \(VoiceModel.size / 1_000_000) MB.", "Для русской речи, на самом устройстве. Скачивается один раз, \(VoiceModel.size / 1_000_000) МБ."))
                .font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
        }
        .padding(.horizontal, 16).padding(.vertical, 12)
        .confirmationDialog(tr("Remove speech recognition?", "Удалить распознавание речи?"), isPresented: $confirm, titleVisibility: .visible) {
            Button(tr("Remove", "Удалить"), role: .destructive) { model.remove() }
        } message: { Text(tr("To dictate again, it has to be downloaded anew.", "Чтобы снова диктовать, его придётся скачать заново.")) }
        .fullScreenCover(isPresented: $showing) { VoiceModelScreen {} }
    }

    private func button(_ s: String, _ c: Color, _ act: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); act() } label: { Text(s).font(.ui(14.5, .medium)).monospacedDigit().foregroundStyle(c).contentShape(Rectangle()) }
            .buttonStyle(.plain).accessibilityIdentifier("settings.speech")
    }
}
#endif

/// What a composer needs of the model on this device; the Mac app has none and dictates through the computer.
extension View {
    /// The question before the first dictation, and the screen of the loading. `speak` begins the dictation.
    @ViewBuilder func speechModel(asks: Binding<Bool>, shows: Binding<Bool>, _ store: AppStore, speak: @escaping () -> Void) -> some View {
        #if targetEnvironment(macCatalyst)
        self
        #else
        modifier(SpeechModel(asks: asks, shows: shows, store: store, speak: speak))
        #endif
    }
}

#if !targetEnvironment(macCatalyst)
private struct SpeechModel: ViewModifier {
    @Binding var asks: Bool
    @Binding var shows: Bool
    let store: AppStore
    let speak: () -> Void
    @State private var speaks = false

    func body(content: Content) -> some View {
        content
            .alert(tr("Download speech recognition?", "Скачать распознавание речи?"), isPresented: $asks) {
                Button(tr("Download", "Скачать")) { VoiceModel.shared.load(store); shows = true }
                Button(tr("No", "Нет"), role: .cancel) {}
            } message: {
                Text(tr("To dictate, the app needs a speech model for Russian: \(VoiceModel.size / 1_000_000) MB, once. Then it works on this device, without the network.",
                        "Для диктовки нужна модель русской речи: \(VoiceModel.size / 1_000_000) МБ, один раз. Дальше всё работает на самом устройстве, без сети."))
            }
            .fullScreenCover(isPresented: $shows, onDismiss: { if speaks { speaks = false; speak() } }) {
                VoiceModelScreen { speaks = true }.environment(store)
            }
    }
}
#endif
