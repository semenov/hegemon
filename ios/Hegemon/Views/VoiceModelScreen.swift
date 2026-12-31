import SwiftUI

/// The speech model on its way to this device, over the whole screen (the user, Dec 27: "a beautiful screen, all of it, with a progress
/// bar and some beautiful spinning things"). It can be left: the loading goes on, and a tap on the microphone brings it back.
struct VoiceModelScreen: View {
    /// The user wants to speak now that it's here.
    let speak: () -> Void
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    private var model: Loading { SpeechPlace.shared.place == .computer ? .there(store) : .here }

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Spacer()
                Button { Haptics.tap(); dismiss() } label: {
                    Image(systemName: "xmark").font(.ui(15, .semibold)).foregroundStyle(Theme.muted)
                        .frame(width: 40, height: 40).background(Theme.raised, in: Circle())
                }
                .buttonStyle(.plain)
                .keyboardShortcut(.cancelAction) // Escape on the Mac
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
        .task { if SpeechPlace.shared.place == .computer { ComputerVoice.shared.watch(store) } }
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
        case .loading where model.there: tr("The computer downloads it. You can close this screen, it goes on there.", "Скачивает компьютер. Этот экран можно закрыть, загрузка там продолжится.")
        case .loading: tr("You can close this screen or go to another app, the download goes on.", "Можно закрыть этот экран или уйти в другое приложение, загрузка продолжится.")
        case .checking, .preparing: tr("A few seconds more.", "Ещё несколько секунд.")
        case .ready where model.there: tr("Your voice turns into text on your computer. The sound isn't kept.", "Голос превращается в текст на вашем компьютере. Звук не сохраняется.")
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
                    Text(tr("\(mb(model.done)) of \(mb(model.size)) MB", "\(mb(model.done)) из \(mb(model.size)) МБ"))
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
        let s = Double(model.size - model.done) / model.speed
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
            Button { Haptics.tap(); model.stop(store); dismiss() } label: { Text(tr("Stop the download", "Остановить загрузку")).frame(maxWidth: .infinity) }
                .buttonStyle(QuietButton(ground: .clear, ink: Theme.muted))
                .accessibilityIdentifier("speech.stop")
        }
    }
}

/// The loading that the screen shows: this device's, or the computer's.
@MainActor private struct Loading {
    let there: Bool
    let state: VoiceModel.State
    let done: Int64, size: Int64, speed: Double, lastByte: Date
    var ready: Bool { state == .ready }
    var going: Bool { [.loading, .checking, .preparing].contains(state) }
    var progress: Double { size > 0 ? min(1, Double(done) / Double(size)) : 0 }

    static var here: Loading {
        let m = VoiceModel.shared
        return Loading(there: false, state: m.state, done: m.done, size: VoiceModel.size, speed: m.speed, lastByte: m.lastByte)
    }

    static func there(_ store: AppStore) -> Loading {
        let v = ComputerVoice.shared, s = v.state(store), size = s?.size ?? 0
        let state: VoiceModel.State = switch s?.state {
        case "loading": .loading
        case "preparing": .preparing
        case "ready": .ready
        case "failed", "cannot": .failed(s?.why.map(ServerText.show) ?? "")
        default: .absent
        }
        let done = state == .loading ? s?.done ?? 0 : [.preparing, .ready].contains(state) ? size : 0
        return Loading(there: true, state: state, done: done, size: size, speed: v.speed, lastByte: v.lastByte)
    }

    func load(_ store: AppStore) { if there { ComputerVoice.shared.load(store) } else { VoiceModel.shared.load(store) } }
    func stop(_ store: AppStore) { if there { ComputerVoice.shared.remove(store) } else { VoiceModel.shared.stop() } }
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

/// In the settings: where speech is recognized, what's with the model there, and removing it.
struct VoiceModelRow: View {
    @Environment(AppStore.self) private var store
    @State private var confirm: SpeechPlace.Place?
    @State private var toComputer = false
    @State private var showing = false
    @State private var ask: SpeechAsk?
    private var model: VoiceModel { .shared }
    private var there: Bool { SpeechPlace.shared.place == .computer }
    private var computer: ComputerVoice { .shared }
    private var chooses: Bool {
        #if targetEnvironment(macCatalyst)
        false
        #else
        there || computer.can(store)
        #endif
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 3) {
            HStack(alignment: .firstTextBaseline, spacing: 12) {
                Text(tr("Dictation", "Диктовка")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                if chooses { place }
                else { here }
            }
            Text(note).font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            if chooses {
                HStack(spacing: 18) {
                    if there { its } else { here }
                    // Chosen for the computer, the model here is only for when there's no connection.
                    if there, model.ready { button(tr("Remove from this device", "Удалить с этого устройства"), Theme.red, "settings.speech.here") { confirm = .device } }
                }
                .padding(.top, 5)
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 12)
        .asks($confirm, title: { _ in tr("Remove speech recognition?", "Удалить распознавание речи?") }, yes: tr("Remove", "Удалить"), note: { p in
            p == .computer ? tr("It's deleted from the computer, for all your devices that use it there.", "Оно удалится с компьютера, для всех ваших устройств, которые распознают там.")
                : there ? tr("\(VoiceModel.size / 1_000_000) MB come free. Without a connection to the computer, dictation won't work.", "Освободится \(VoiceModel.size / 1_000_000) МБ. Без связи с компьютером диктовка работать не будет.")
                : tr("To dictate again, it has to be downloaded anew.", "Чтобы снова диктовать, его придётся скачать заново.")
        }) { p in if p == .computer { computer.remove(store) } else { model.remove() } }
        .asks(tr("Recognize speech on the computer?", "Распознавать речь на компьютере?"), $toComputer, yes: tr("Yes", "Да"), role: nil, note: SpeechPlace.goes) {
            SpeechPlace.shared.choose(.computer)
            askComputer()
        }
        .speechModel(asks: $ask, shows: $showing, store) {}
        .task(id: store.connection == .online && chooses) { if store.connection == .online, chooses { _ = try? await computer.refresh(store) } }
    }

    private func askComputer() { Task { ask = await SpeechAsk.ofComputer(store, shows: $showing) {} } }

    private var note: String {
        let mb = VoiceModel.size / 1_000_000
        if there {
            let s = computer.state(store)
            if let s, ["failed", "cannot"].contains(s.state), let why = s.why { return ServerText.show(why) }
            return computer.ready(store) ? tr("The sound goes to the computer encrypted and isn't kept there.", "Звук уходит на компьютер в зашифрованном виде и там не сохраняется.")
                : tr("The computer has to download speech recognition once.", "Компьютеру нужно один раз скачать распознавание речи.")
        }
        if SpeechPlace.shared.trouble != nil, chooses { return SpeechPlace.shared.troubleText }
        return model.ready ? tr("Recognized on this device, without the network. Takes \(mb) MB.", "Распознаётся на самом устройстве, без сети. Занимает \(mb) МБ.")
            : tr("For Russian speech, on the device itself. Downloaded once, \(mb) MB.", "Для русской речи, на самом устройстве. Скачивается один раз, \(mb) МБ.")
    }

    private var place: some View {
        Menu {
            Toggle(SpeechPlace.here, isOn: Binding(get: { !there }, set: { _ in if there { Haptics.tap(); SpeechPlace.shared.choose(.device) } }))
            Toggle(SpeechPlace.there, isOn: Binding(get: { there }, set: { _ in if !there { Haptics.tap(); toComputer = true } }))
        } label: {
            HStack(spacing: 5) {
                Text(there ? SpeechPlace.there : SpeechPlace.here)
                Image(systemName: "chevron.up.chevron.down").font(.ui(10.5, .semibold))
            }
            .font(.ui(14.5, .medium)).foregroundStyle(Theme.accent).fixedSize()
        }
        .accessibilityIdentifier("settings.speech.place")
    }

    @ViewBuilder private var here: some View {
        if model.ready { button(tr("Remove", "Удалить"), Theme.red) { confirm = .device } }
        else if model.going { button("\(Int(model.progress * 100)) %", Theme.accent) { showing = true } }
        else { button(tr("Download", "Скачать"), Theme.accent) { model.load(store); showing = true } }
    }

    @ViewBuilder private var its: some View {
        let s = computer.state(store)
        if computer.ready(store) { button(tr("Remove from the computer", "Удалить с компьютера"), Theme.red) { confirm = .computer } }
        else if ["loading", "preparing"].contains(s?.state) { button(tr("Downloading", "Скачивается"), Theme.accent) { showing = true } }
        else if s?.state != "cannot" { button(tr("Download", "Скачать"), Theme.accent) { askComputer() } }
    }

    private func button(_ s: String, _ c: Color, _ id: String = "settings.speech", _ act: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); act() } label: { Text(s).font(.ui(14.5, .medium)).monospacedDigit().foregroundStyle(c).contentShape(Rectangle()) }
            .buttonStyle(.plain).accessibilityIdentifier(id)
    }
}

/// What has to be asked or said before a dictation can begin.
enum SpeechAsk: Equatable {
    /// No model anywhere yet, and nobody has chosen.
    case download
    /// This device doesn't manage, by measure.
    case weak
    /// Chosen for the computer, which has no model: so many bytes.
    case computer(Int64)
    /// Chosen for the computer, and there's no connection.
    case away
    case say(String)

    /// The computer is to do it: what stands in the way, by its own word. Nil: nothing, `speak` has begun, or the loading's screen has come.
    @MainActor static func ofComputer(_ store: AppStore, shows: Binding<Bool>, speak: () -> Void) async -> SpeechAsk? {
        guard store.connection == .online else { return .away }
        guard ComputerVoice.shared.can(store) else { return .say(Update.cannot(store.server)) }
        do {
            let s = try await ComputerVoice.shared.refresh(store)
            switch s.state {
            case "ready": speak(); return nil
            case "loading", "preparing": shows.wrappedValue = true; return nil
            case "cannot": return .say(s.why.map(ServerText.show) ?? "")
            default: return .computer(s.size)
            }
        } catch { return .say(error.localizedDescription) }
    }
}

/// What a composer needs of the speech model.
extension View {
    /// The questions before a dictation, and the screen of the loading. `speak` begins the dictation.
    func speechModel(asks: Binding<SpeechAsk?>, shows: Binding<Bool>, _ store: AppStore, speak: @escaping () -> Void) -> some View {
        modifier(SpeechModel(ask: asks, shows: shows, store: store, speak: speak))
    }
}

private struct SpeechModel: ViewModifier {
    @Binding var ask: SpeechAsk?
    @Binding var shows: Bool
    let store: AppStore
    let speak: () -> Void
    @State private var speaks = false
    /// Its words stay while the window goes away.
    @State private var last: SpeechAsk?
    private var now: SpeechAsk? { ask ?? last }

    func body(content: Content) -> some View {
        content
            .alert(title, isPresented: Binding(get: { ask != nil }, set: { if !$0 { ask = nil } })) { buttons } message: { Text(message) }
            .onChange(of: ask) { if let ask { last = ask } }
            .fullScreenCover(isPresented: $shows, onDismiss: { if speaks { speaks = false; speak() } }) {
                VoiceModelScreen { speaks = true }.environment(store)
            }
    }

    private var title: String {
        switch now {
        case .weak: tr("Recognize speech on the computer?", "Распознавать речь на компьютере?")
        case .computer: tr("Download speech recognition to the computer?", "Скачать распознавание речи на компьютер?")
        case .away, .say: tr("Dictation", "Диктовка")
        default: tr("Download speech recognition?", "Скачать распознавание речи?")
        }
    }

    private var other: Bool {
        #if targetEnvironment(macCatalyst)
        false
        #else
        ComputerVoice.shared.can(store)
        #endif
    }

    private var message: String {
        let mb = VoiceModel.size / 1_000_000
        switch now {
        case .weak: return SpeechPlace.shared.troubleText + " " + SpeechPlace.goes
        case .computer(let size): return tr("\(size / 1_000_000) MB, once. Then your devices can dictate through it.", "\(size / 1_000_000) МБ, один раз. После этого ваши устройства смогут диктовать через него.")
        case .away: return tr("Speech is recognized on the computer, and there's no connection to it now.", "Речь распознаётся на компьютере, а связи с ним сейчас нет.")
        case .say(let s): return s
        default:
            let one = tr("To dictate, the app needs a speech model for Russian: \(mb) MB, once. Then it works on this device, without the network.",
                         "Для диктовки нужна модель русской речи: \(mb) МБ, один раз. Дальше всё работает на самом устройстве, без сети.")
            return other ? one + "\n\n" + tr("Or your computer can do it: nothing to download here. ", "Или это может делать компьютер: сюда ничего скачивать не нужно. ") + SpeechPlace.goes : one
        }
    }

    @ViewBuilder private var buttons: some View {
        switch now {
        case .weak:
            Button(SpeechPlace.there) { computer() }
            Button(SpeechPlace.here) {
                SpeechPlace.shared.choose(.device)
                if VoiceModel.shared.ready { speak() } else { VoiceModel.shared.load(store); shows = true }
            }
            Button(tr("Cancel", "Отмена"), role: .cancel) {}
        case .computer:
            Button(tr("Download", "Скачать")) { ComputerVoice.shared.load(store); shows = true }
            Button(tr("No", "Нет"), role: .cancel) {}
        case .away, .say:
            Button("OK", role: .cancel) {}
        default:
            Button(tr("Download", "Скачать")) { VoiceModel.shared.load(store); shows = true }
            if other { Button(SpeechPlace.there) { computer() } }
            Button(tr("No", "Нет"), role: .cancel) {}
        }
    }

    private func computer() {
        SpeechPlace.shared.choose(.computer)
        Task {
            let next = await SpeechAsk.ofComputer(store, shows: $shows, speak: speak)
            try? await Task.sleep(for: .seconds(0.4)) // one alert after another
            ask = next
        }
    }
}
